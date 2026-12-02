package lab

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func jsonResponse(r *http.Request, status int, body string) *http.Response {
	return &http.Response{Request: r, StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestCloudResourceRoutesSignAndPreserveData(t *testing.T) {
	cfg := Config{Region: "cn-shenzhen", AccessKeyID: "test-ak", AccessKeySecret: "test-secret", SecurityToken: "test-sts"}
	bridge, err := NewResourceBridge(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	bridge.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || headerValue(r.Header, "Authorization") == "" || headerValue(r.Header, "x-acs-security-token") != "test-sts" {
			t.Fatal("unsigned resource request")
		}
		calls = append(calls, r.URL.Host+r.URL.Path)
		if r.URL.Host != "agentcore.cn-shenzhen.aliyuncs.com" {
			t.Fatal("browser overrode resource destination")
		}
		if r.URL.Path == "/workspaces" {
			if r.URL.Query().Get("nextToken") != "page+2" {
				t.Fatal("lost page token")
			}
			return jsonResponse(r, 200, `{"items":[{"workspaceId":"ws-live","name":"Cloud"}],"nextToken":"page3"}`), nil
		}
		if r.URL.Path == "/workspaces/ws-live/service-endpoints" {
			if r.URL.Query().Get("agentId") != "agent-live" || r.URL.Query().Get("status") != "READY" {
				t.Fatal("lost endpoint filters")
			}
			return jsonResponse(r, 200, `{"items":[{"serviceEndpointId":"se-live"}]}`), nil
		}
		t.Fatal("unexpected path", r.URL.Path)
		return nil, nil
	})}
	server := httptest.NewServer((&Server{Config: cfg, Resources: bridge}).Handler())
	defer server.Close()
	body := request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListWorkspaces", "params": map[string]interface{}{"nextToken": "page+2", "Endpoint": "evil.example", "AccessKeyId": "evil"}}, 200)
	if !strings.Contains(string(body), "ws-live") || !strings.Contains(string(body), "page3") || strings.Contains(string(body), "providerConfigured") {
		t.Fatalf("lost cloud response: %s", body)
	}
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListServiceEndpoints", "params": map[string]interface{}{"workspaceId": "ws-live", "agentId": "agent-live", "status": "READY"}}, 200)
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListAllAgents", "params": map[string]interface{}{"workspaceId": "../escape"}}, 400)
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "DeleteWorkspace"}, 501)
	if len(calls) != 2 {
		t.Fatalf("unexpected upstream calls: %v", calls)
	}
}

func TestResourceFailuresAreNotEmptyLists(t *testing.T) {
	cfg := Config{Region: "cn-shenzhen", AccessKeyID: "test-ak", AccessKeySecret: "test-secret"}
	bridge, _ := NewResourceBridge(cfg)
	bridge.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(r, 403, `{"Code":"NoPermission","Message":"denied test-secret","RequestId":"real-request-id"}`), nil
	})}
	server := httptest.NewServer((&Server{Config: cfg, Resources: bridge}).Handler())
	defer server.Close()
	for _, path := range []string{"models", "tools", "agent-runtimes", "knowledgebases", "templates", "credentials/credential-one"} {
		body := request(t, server, "GET", "/api/developer/resources/"+path, nil, 403)
		if !strings.Contains(string(body), "NoPermission") || !strings.Contains(string(body), "real-request-id") || strings.Contains(string(body), "test-secret") || strings.Contains(string(body), `"items"`) {
			t.Fatalf("failure masked or secret leaked: %s", body)
		}
	}
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListWorkspaces"}, 403)
	mock := httptest.NewServer((&Server{Config: cfg, Resources: bridge, Mock: true}).Handler())
	defer mock.Close()
	request(t, mock, "GET", "/api/developer/resources/models", nil, 501)
}

func TestFCAliasesFollowAllPagesAndResolveCallerAccount(t *testing.T) {
	bridge, _ := NewResourceBridge(Config{Region: "cn-shenzhen", AccessKeyID: "test-ak", AccessKeySecret: "test-secret"})
	stsCalls, pages := 0, 0
	bridge.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "sts.cn-shenzhen.aliyuncs.com" {
			stsCalls++
			if r.URL.Query().Get("Action") != "GetCallerIdentity" || r.URL.Query().Get("Signature") == "" {
				t.Fatal("STS request not signed")
			}
			return jsonResponse(r, 200, `{"AccountId":"123456"}`), nil
		}
		if r.URL.Host != "123456.cn-shenzhen.fc.aliyuncs.com" || r.URL.Path != "/2023-03-30/functions/function-one/aliases" {
			t.Fatal("wrong FC destination")
		}
		pages++
		if r.URL.Query().Get("nextToken") == "" {
			return jsonResponse(r, 200, `{"aliases":[{"aliasName":"a"}],"nextToken":"second"}`), nil
		}
		return jsonResponse(r, 200, `{"aliases":[{"aliasName":"b"}]}`), nil
	})}
	server := httptest.NewServer((&Server{Resources: bridge}).Handler())
	defer server.Close()
	body := request(t, server, "GET", "/api/developer/resources/functions/function-one/aliases", nil, 200)
	var out struct{ Aliases []interface{} }
	if json.Unmarshal(body, &out) != nil || len(out.Aliases) != 2 || stsCalls != 1 || pages != 2 {
		t.Fatalf("incomplete FC list: %s, STS=%d pages=%d", body, stsCalls, pages)
	}
}

func TestResourceCancellationReachesHTTP(t *testing.T) {
	bridge, _ := NewResourceBridge(Config{Region: "cn-shenzhen", AccessKeyID: "test-ak", AccessKeySecret: "test-secret"})
	started := make(chan struct{})
	var once sync.Once
	bridge.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		once.Do(func() { close(started) })
		<-r.Context().Done()
		return nil, r.Context().Err()
	})}
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan error, 1)
	go func() { _, err := bridge.Call(ctx, "agentcore", "ListWorkspaces", nil); finished <- err }()
	<-started
	cancel()
	if err := <-finished; err == nil {
		t.Fatal("cancellation was swallowed")
	}
}

func TestAgentCoreEndpointSDKAndAgentListFallback(t *testing.T) {
	bridge, _ := NewResourceBridge(Config{Region: "cn-shenzhen", AccessKeyID: "test-ak", AccessKeySecret: "test-secret"})
	var calls int
	bridge.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		switch r.URL.Path {
		case "/workspaces/ws-one/service-endpoints/se-one":
			return jsonResponse(r, 200, `{"code":"SUCCESS","data":{"serviceEndpointId":"se-one","status":"READY","target":{"agentId":"agent-one","targetType":"AGENT_VERSION"},"authentication":{"type":"NONE"}}}`), nil
		case "/workspaces/ws-one/agents":
			if r.URL.Query().Get("maxResults") != "100" || r.URL.Query().Get("nextToken") != "next+page" {
				t.Fatal("generic ListAllAgents lost pagination")
			}
			return jsonResponse(r, 200, `{"items":[{"agentId":"agent-one","name":"Real shape"}],"nextToken":"last-page"}`), nil
		default:
			t.Errorf("unexpected resource path: %s", r.URL.Path)
			return jsonResponse(r, 404, `{"Code":"NotFound"}`), nil
		}
	})}
	server := httptest.NewServer((&Server{Resources: bridge}).Handler())
	defer server.Close()
	endpoint := request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "GetServiceEndpoint", "params": map[string]interface{}{"workspaceId": "ws-one", "serviceEndpointId": "se-one"}}, 200)
	for _, value := range []string{"se-one", "agent-one", "READY", "AGENT_VERSION", "NONE"} {
		if !strings.Contains(string(endpoint), value) {
			t.Fatalf("SDK dropped required field %s", value)
		}
	}
	agents := request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListAllAgents", "params": map[string]interface{}{"workspaceId": "ws-one", "maxResults": 100, "nextToken": "next+page"}}, 200)
	if !strings.Contains(string(agents), "agent-one") || !strings.Contains(string(agents), "last-page") {
		t.Fatal("ListAllAgents response was changed")
	}
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "GetServiceEndpoint", "params": map[string]interface{}{"workspaceId": "ws-one"}}, 400)
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListServiceEndpoints", "params": map[string]interface{}{"workspaceId": "../bad"}}, 400)
	request(t, server, "POST", "/data/api.json", map[string]interface{}{"product": "AgentCore", "action": "ListWorkspaces", "params": map[string]interface{}{"maxResults": "wrong-type"}}, 400)
	if calls != 2 {
		t.Fatalf("invalid parameters reached the SDK HTTP client: %d calls", calls)
	}
}

func headerValue(h http.Header, name string) string {
	for k, values := range h {
		if strings.EqualFold(k, name) && len(values) > 0 {
			return values[0]
		}
	}
	return ""
}
