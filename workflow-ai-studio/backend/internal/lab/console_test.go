package lab

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestConsoleWidgetUsesSDKAndLocalSSE(t *testing.T) {
	fixture, server := setup(t)
	create(t, server)
	call := func(path, product, action string, params interface{}, status int) map[string]interface{} {
		t.Helper()
		encoded, _ := json.Marshal(params)
		form := url.Values{"product": {product}, "action": {action}, "params": {string(encoded)}}
		res, err := server.Client().PostForm(server.URL+path, form)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		if res.StatusCode != status {
			t.Fatalf("status %d: %s", res.StatusCode, body)
		}
		for _, secret := range []string{"test-access-key", "test-secret", "test-token"} {
			if bytes.Contains(body, []byte(secret)) {
				t.Fatal("console response exposed credentials")
			}
		}
		var out map[string]interface{}
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	got := call("/data/api.json", "fnf", "DescribeFlow", map[string]interface{}{"Name": "lab"}, 200)
	if got["code"] != "200" || got["data"].(map[string]interface{})["Definition"] != definition {
		t.Fatalf("wrong console flow response: %v", got)
	}
	call("/data/api.json", "fnf", "ListExecutions", map[string]interface{}{"FlowName": "lab"}, 200)
	call("/data/api.json", "fnf", "DeleteFlow", map[string]interface{}{"Name": "lab"}, 501)
	call("/data/api.json", "AgentRun", "GetCredential", map[string]interface{}{}, 501)
	before := len(fixture.Calls())
	for product, action := range map[string]string{"AgentRun": "ListAgentRuntimes", "AgentCore": "ListWorkspaces"} {
		call("/data/api.json", product, action, map[string]interface{}{}, 501)
	}
	if len(fixture.Calls()) != before {
		t.Fatal("resource selector unexpectedly called FnF")
	}
	options := call("/tool/sse/get.json", "fnf", "StartDebugExecution", map[string]interface{}{"FlowName": "lab", "FlowDefinition": definition, "Stream": true, "Input": map[string]string{"sys.query": "hello"}, "Endpoint": "untrusted.example"}, 200)["data"].(map[string]interface{})
	if options["uri"] != server.URL || options["path"] != "/api/console/debug" {
		t.Fatalf("SSE destination is not local: %v", options)
	}
	// The published console library passes the returned body directly to fetch.
	stream := request(t, server, "POST", options["path"].(string), json.RawMessage(options["body"].(string)), 200)
	if !bytes.Contains(stream, []byte("ExecutionSucceeded")) {
		t.Fatalf("missing terminal event: %s", stream)
	}
	if bytes.Contains(stream, []byte("data: [DONE]")) {
		t.Fatal("console parser would parse [DONE] as JSON")
	}
	if fixture.LastForm().Get("Endpoint") != "" {
		t.Fatal("browser endpoint was forwarded")
	}
	call("/tool/sse/get.json", "AgentRun", "StartDebugExecution", map[string]interface{}{}, 501)
}

func TestConsoleStreamPreservesLargeEvents(t *testing.T) {
	content := "data: {\"Answer\":\"" + strings.Repeat("hello", 2000) + "[DONE]\"}\n\n"
	reader := newConsoleStream(io.NopCloser(strings.NewReader(content + "data: [DONE]\r\n\r\n")))
	var got bytes.Buffer
	buffer := make([]byte, 7)
	for {
		n, err := reader.Read(buffer)
		got.Write(buffer[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if got.String() != content {
		t.Fatal("console adapter changed event contents")
	}
}

func TestConsoleMultiPreservesIndividualFailures(t *testing.T) {
	_, server := setup(t)
	create(t, server)
	actions := `[{"action":"DescribeFlow","params":{"Name":"lab"}},{"action":"DeleteFlow","params":{"Name":"lab"}}]`
	res, err := server.Client().PostForm(server.URL+"/data/v2/multiApi.json", url.Values{"product": {"fnf"}, "actions": {actions}})
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out struct {
		Code string
		Data map[string]struct {
			Code string
			Data map[string]interface{}
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if out.Code != "200" || out.Data["0"].Code != "200" || out.Data["0"].Data["Name"] != "lab" || out.Data["1"].Code != "LocalAdapterError" {
		t.Fatalf("unexpected multi response: %+v", out)
	}
	request(t, server, "GET", "/api/flows/lab", nil, 200)
	req, _ := http.NewRequest("POST", server.URL+"/tool/sse/get.json", strings.NewReader(`{"product":"fnf","action":"StartDebugExecution","params":{}}`))
	req.Header.Set("Content-Type", "application/json")
	req.Host = "external.example"
	invalid, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	invalid.Body.Close()
	if invalid.StatusCode != 400 {
		t.Fatalf("non-loopback Host accepted: %d", invalid.StatusCode)
	}
}
