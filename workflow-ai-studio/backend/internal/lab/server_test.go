package lab

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/ai-studio-sdk-lab/backend/internal/mockfnf"
	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
)

func setup(t *testing.T) (*mockfnf.Server, *httptest.Server) {
	t.Helper()
	fixture, upstream := mockfnf.New()
	t.Cleanup(upstream.Close)
	cfg := workflow.Config{Region: "cn-hangzhou", Endpoint: mockfnf.Host(upstream), AccessKeyID: "test-access-key", AccessKeySecret: "test-secret", SecurityToken: "test-token", HTTPClient: upstream.Client()}
	sdk, err := workflow.NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	bridge, err := NewDebugBridge(cfg)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer((&Server{SDK: sdk, Debug: bridge, Mock: true, Config: Config{Region: cfg.Region, Endpoint: cfg.Endpoint, AccessKeyID: cfg.AccessKeyID, AccessKeySecret: cfg.AccessKeySecret, SecurityToken: cfg.SecurityToken, ExecutionRoleARN: "acs:ram::123:role/test"}}).Handler())
	t.Cleanup(server.Close)
	return fixture, server
}
func request(t *testing.T, s *httptest.Server, method, path string, body interface{}, want int) []byte {
	t.Helper()
	var data []byte
	if body != nil {
		data, _ = json.Marshal(body)
	}
	req, _ := http.NewRequest(method, s.URL+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	res, err := s.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != want {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.StatusCode, want, out)
	}
	return out
}

const definition = "Type: StateMachine\nName: lab\nSpecVersion: v1\nStartAt: End\nStates:\n  - Name: End\n    Type: Succeed\n    End: true\n"

func create(t *testing.T, s *httptest.Server) {
	request(t, s, "POST", "/api/flows", map[string]interface{}{"flowName": "lab", "definition": definition, "description": "preserve description", "environmentConfiguration": map[string]interface{}{"variables": []map[string]string{{"name": "MODEL", "value": "\"demo\""}}}}, 201)
}

func TestDefaultExecutionRoleFollowsCredentials(t *testing.T) {
	const configured = "acs:ram::111:role/custom"
	for _, tc := range []struct{ name, account, want string }{
		{"configured account", "111", configured},
		{"changed account", "222", "acs:ram::222:role/aliyunfnfexecutionrole"},
		{"identity unavailable", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, upstream := mockfnf.New()
			t.Cleanup(upstream.Close)
			cfg := Config{Region: "cn-hangzhou", Endpoint: mockfnf.Host(upstream), AccessKeyID: "test-key-" + tc.account, AccessKeySecret: "test-secret", ExecutionRoleARN: configured}
			sdkCfg := cfg.SDKConfig()
			sdkCfg.HTTPClient = upstream.Client()
			sdk, err := workflow.NewClient(sdkCfg)
			if err != nil {
				t.Fatal(err)
			}
			bridge, err := NewResourceBridge(cfg)
			if err != nil {
				t.Fatal(err)
			}
			bridge.http = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Query().Get("AccessKeyId") != cfg.AccessKeyID || r.URL.Query().Get("Action") != "GetCallerIdentity" {
					t.Error("expected STS request signed by the current credentials")
				}
				if tc.account == "" {
					return jsonResponse(r, 403, `{"Code":"NoPermission","Message":"denied"}`), nil
				}
				return jsonResponse(r, 200, `{"AccountId":"`+tc.account+`"}`), nil
			})}
			s := httptest.NewServer((&Server{SDK: sdk, Config: cfg, Resources: bridge}).Handler())
			t.Cleanup(s.Close)
			var ui struct{ ExecutionRoleArn, ExecutionRoleWarning string }
			if err := json.Unmarshal(request(t, s, "GET", "/api/config", nil, 200), &ui); err != nil {
				t.Fatal(err)
			}
			if ui.ExecutionRoleArn != tc.want || (ui.ExecutionRoleWarning != "") != (tc.account == "") {
				t.Fatalf("unexpected create-page defaults: %+v", ui)
			}
			input := map[string]string{"flowName": "lab", "definition": definition}
			if tc.account == "" {
				request(t, s, "POST", "/api/flows", input, 502)
				input["executionRoleArn"] = "acs:ram::333:role/manual"
			}
			created := flow(t, request(t, s, "POST", "/api/flows", input, 201))
			want := tc.want
			if tc.account == "" {
				want = input["executionRoleArn"]
			}
			if created.ExecutionRoleArn != want {
				t.Fatalf("stored role = %q, want %q", created.ExecutionRoleArn, want)
			}
		})
	}
}

func flow(t *testing.T, b []byte) workflow.FlowOutput {
	t.Helper()
	var f workflow.FlowOutput
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestCRUDDraftAndApplyUseRealSDK(t *testing.T) {
	fixture, s := setup(t)
	create(t, s)
	current := flow(t, request(t, s, "GET", "/api/flows/lab", nil, 200))
	if current.Type != "FDL-AI" || current.ExecutionMode != "Express" {
		t.Fatalf("wrong type/mode: %+v", current)
	}
	draft := workflow.UpdateFlowDraftInput{Definition: definition + "# canvas edit\n", Description: current.Description, ExecutionRoleArn: current.ExecutionRoleArn, EnvironmentConfiguration: *current.EnvironmentConfiguration}
	request(t, s, "PUT", "/api/flows/lab/draft", draft, 200)
	if got := flow(t, request(t, s, "GET", "/api/flows/lab", nil, 200)); got.Definition != definition {
		t.Fatal("draft incorrectly updated current")
	}
	saved := flow(t, request(t, s, "GET", "/api/flows/lab/draft", nil, 200))
	if saved.Definition != draft.Definition || saved.Description != current.Description || saved.ExecutionRoleArn != current.ExecutionRoleArn || saved.EnvironmentConfiguration.Variables[0].Name != "MODEL" {
		t.Fatalf("draft lost metadata: %+v", saved)
	}
	request(t, s, "PUT", "/api/flows/lab/draft", map[string]string{"definition": definition}, 400)
	request(t, s, "PUT", "/api/flows/lab/current", draft, 200)
	if got := flow(t, request(t, s, "GET", "/api/flows/lab", nil, 200)); got.Definition != draft.Definition {
		t.Fatal("current was not applied")
	}
	request(t, s, "DELETE", "/api/flows/lab", nil, 204)
	listed := request(t, s, "GET", "/api/flows", nil, 200)
	if !bytes.Contains(listed, []byte(`"flows":[]`)) {
		t.Fatalf("flow was not deleted: %s", listed)
	}
	calls := strings.Join(fixture.Calls(), ",")
	for _, action := range []string{"CreateFlow", "UpdateFlowDraft", "DescribeFlowDraft", "UpdateFlow", "DeleteFlow", "ListFlows"} {
		if !strings.Contains(calls, action) {
			t.Errorf("SDK did not issue %s", action)
		}
	}
}

func TestWidgetDraftAdapterPreservesMetadata(t *testing.T) {
	_, s := setup(t)
	create(t, s)
	request(t, s, "PUT", "/api/developer/ai-studio/flows/lab/draft", map[string]interface{}{"Definition": definition + "# widget", "Environment": map[string]interface{}{"Variables": []interface{}{}}}, 200)
	got := flow(t, request(t, s, "GET", "/api/flows/lab/draft", nil, 200))
	if got.Description != "preserve description" || got.ExecutionRoleArn != "acs:ram::123:role/test" {
		t.Fatalf("widget partial save cleared metadata: %+v", got)
	}
	if got.EnvironmentConfiguration != nil && len(got.EnvironmentConfiguration.Variables) != 0 {
		t.Fatal("explicit environment clear was ignored")
	}
}

func TestManagementMetadataUpdateDoesNotResubmitDSL(t *testing.T) {
	fixture, s := setup(t)
	create(t, s)
	before := flow(t, request(t, s, "GET", "/api/flows/lab", nil, 200))
	updated := flow(t, request(t, s, "PATCH", "/api/flows/lab", map[string]string{"description": "updated from management page", "executionRoleArn": ""}, 200))
	form := fixture.LastForm()
	if _, ok := form["Definition"]; ok {
		t.Fatal("metadata update must not resubmit DSL")
	}
	if _, ok := form["Environment"]; ok {
		t.Fatal("metadata update must not resubmit environment")
	}
	if updated.Definition != before.Definition || updated.Description != "updated from management page" || updated.ExecutionRoleArn != "" {
		t.Fatalf("unexpected metadata update: %+v", updated)
	}
	if updated.EnvironmentConfiguration == nil || updated.EnvironmentConfiguration.Variables[0].Name != "MODEL" {
		t.Fatal("metadata update lost environment")
	}
	request(t, s, "PATCH", "/api/flows/lab", map[string]string{"definition": definition}, 400)
	request(t, s, "PATCH", "/api/flows/lab", map[string]interface{}{"description": nil}, 400)
}

func TestStreamingIsIncrementalAndCancelable(t *testing.T) {
	fixture, s := setup(t)
	create(t, s)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "POST", s.URL+"/api/flows/lab/invoke", strings.NewReader(`{"input":{"query":"hello"},"stream":true}`))
	req.Header.Set("Content-Type", "application/json")
	started := time.Now()
	res, err := s.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf := make([]byte, 4096)
	n, err := res.Body.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(buf[:n]), "ExecutionStarted") {
		t.Fatalf("missing first event: %s", buf[:n])
	}
	// The fixture emits its final event after 360ms. Headers and initial bytes
	// must arrive before completion, not after an io.ReadAll buffer.
	if time.Since(started) > 300*time.Millisecond {
		t.Fatal("stream was buffered")
	}
	cancel()
	_, err = io.ReadAll(res.Body)
	if err == nil {
		t.Fatal("client cancellation did not terminate read")
	}
	calls := strings.Join(fixture.Calls(), ",")
	if !strings.Contains(calls, "StartSyncExecution") {
		t.Fatal("did not invoke through SDK")
	}
}

func TestDebugFormShapeAndNativeSSE(t *testing.T) {
	fixture, s := setup(t)
	create(t, s)
	body := map[string]interface{}{"FlowName": "lab", "Name": "debug-name", "FlowDefinition": definition, "Input": map[string]string{"sys.query": "hi"}, "Stream": true, "Environment": map[string]interface{}{"Variables": []map[string]string{{"Name": "MODEL", "Value": "\"test\""}}}, "Endpoint": "should-not-be-forwarded"}
	result := request(t, s, "POST", "/api/developer/ai-studio/executions/debug", body, 200)
	if !bytes.Contains(result, []byte("data: [DONE]")) || !bytes.Contains(result, []byte("ExecutionSucceeded")) {
		t.Fatalf("SSE not forwarded: %s", result)
	}
	form := fixture.LastForm()
	if form.Get("ExecutionName") != "debug-name" || !json.Valid([]byte(form.Get("Environment"))) || form.Get("Endpoint") != "" {
		t.Fatalf("bad debug form: %v", form)
	}
	var input map[string]string
	if json.Unmarshal([]byte(form.Get("Input")), &input) != nil || input["sys.query"] != "hi" {
		t.Fatal("input incorrectly serialized")
	}
	request(t, s, "POST", "/api/developer/ai-studio/executions/stop", map[string]string{"FlowName": "lab"}, 501)
}

func TestConfigurationAndFailureBoundary(t *testing.T) {
	fixture, s := setup(t)
	cfg := string(request(t, s, "GET", "/api/config", nil, 200))
	for _, secret := range []string{"test-access-key", "test-secret", "test-token", "accessKeyId", "accessKeySecret", "securityToken"} {
		if strings.Contains(cfg, secret) {
			t.Fatalf("config leaks %s", secret)
		}
	}
	fixture.FailAction = "ListFlows"
	body := request(t, s, "GET", "/api/flows", nil, 502)
	if !bytes.Contains(body, []byte("NoPermission")) {
		t.Fatal("upstream failure swallowed")
	}
	req, _ := http.NewRequest("POST", s.URL+"/api/flows", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://untrusted.example")
	res, err := s.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatal("cross-origin write accepted")
	}
}
