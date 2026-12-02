// Package mockfnf is a local RPC fixture, not a workflow execution engine.
// The real workflow SDK signs and sends HTTP requests to this endpoint.
package mockfnf

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Server struct {
	mu            sync.Mutex
	flows, drafts map[string]map[string]interface{}
	calls         []string
	lastForm      url.Values
	FailAction    string
}

func (s *Server) LastForm() url.Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := url.Values{}
	for k, v := range s.lastForm {
		out[k] = append([]string{}, v...)
	}
	return out
}

func New() (*Server, *httptest.Server) {
	s := &Server{flows: map[string]map[string]interface{}{}, drafts: map[string]map[string]interface{}{}}
	return s, httptest.NewTLSServer(s)
}
func (s *Server) Calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string{}, s.calls...)
}
func clone(m map[string]interface{}) map[string]interface{} {
	b, _ := json.Marshal(m)
	var out map[string]interface{}
	_ = json.Unmarshal(b, &out)
	return out
}
func apply(m map[string]interface{}, form url.Values) {
	for _, k := range []string{"Name", "Definition", "Description", "RoleArn", "Type", "ExecutionMode"} {
		if v, ok := form[k]; ok {
			m[k] = v[0]
		}
	}
	if v, ok := form["Environment"]; ok {
		var env interface{}
		_ = json.Unmarshal([]byte(v[0]), &env)
		m["Environment"] = env
	}
	vars := []map[string]string{}
	for i := 1; ; i++ {
		prefix := fmt.Sprintf("Environment.Variables.%d.", i)
		if _, ok := form[prefix+"Name"]; !ok {
			break
		}
		vars = append(vars, map[string]string{"Name": form.Get(prefix + "Name"), "Value": form.Get(prefix + "Value"), "Description": form.Get(prefix + "Description")})
	}
	if len(vars) > 0 {
		m["Environment"] = map[string]interface{}{"Variables": vars}
	}
	m["LastModifiedTime"] = time.Now().UTC().Format(time.RFC3339)
}
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	action := r.Form.Get("Action")
	if action == "" {
		action = r.Header.Get("x-acs-action")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, action)
	s.lastForm = r.Form
	w.Header().Set("Content-Type", "application/json")
	fail := func(status int, code string) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"Code": code, "Message": "local mock: " + code, "RequestId": "mock-request"})
	}
	if action == s.FailAction {
		fail(403, "NoPermission")
		return
	}
	name := r.Form.Get("Name")
	if name == "" {
		name = r.Form.Get("FlowName")
	}
	out := map[string]interface{}{"RequestId": "mock-request"}
	if action != "ListFlows" && action != "CreateFlow" && s.flows[name] == nil {
		fail(404, "FlowNotExists")
		return
	}
	switch action {
	case "CreateFlow":
		if s.flows[name] != nil {
			fail(409, "FlowAlreadyExists")
			return
		}
		f := map[string]interface{}{"Id": "mock-" + name, "CreatedTime": time.Now().UTC().Format(time.RFC3339), "Environment": map[string]interface{}{"Variables": []interface{}{}}}
		apply(f, r.Form)
		s.flows[name] = f
		out = f
	case "ListFlows":
		names := []string{}
		for n := range s.flows {
			names = append(names, n)
		}
		sort.Strings(names)
		start, _ := strconv.Atoi(r.Form.Get("NextToken"))
		limit, _ := strconv.Atoi(r.Form.Get("Limit"))
		if limit < 1 {
			limit = 100
		}
		if start < 0 || start > len(names) {
			fail(400, "InvalidNextToken")
			return
		}
		end := start + limit
		if end > len(names) {
			end = len(names)
		}
		flows := []interface{}{}
		for _, n := range names[start:end] {
			flows = append(flows, s.flows[n])
		}
		out["Flows"] = flows
		if end < len(names) {
			out["NextToken"] = strconv.Itoa(end)
		}
	case "DescribeFlow":
		out = s.flows[name]
	case "UpdateFlow":
		apply(s.flows[name], r.Form)
		delete(s.drafts, name)
		out = s.flows[name]
	case "DescribeFlowDraft":
		out = s.drafts[name]
		if out == nil {
			out = s.flows[name]
		}
	case "UpdateFlowDraft":
		out = clone(s.flows[name])
		apply(out, r.Form)
		s.drafts[name] = out
	case "DeleteFlow":
		delete(s.flows, name)
		delete(s.drafts, name)
	case "ListExecutions":
		out["Executions"] = []interface{}{}
	case "StartSyncExecution", "StartDebugExecution":
		if r.Form.Get("Stream") == "true" {
			s.stream(w, r)
			return
		}
		out["Name"] = "mock-execution"
		out["Status"] = "Succeeded"
		out["Output"] = `{"message":"local mock response; no cloud execution"}`
	default:
		fail(501, "MockActionNotImplemented")
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}
func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("x-fnf-execution-name", "mock-execution")
	var input interface{}
	_ = json.Unmarshal([]byte(r.Form.Get("Input")), &input)
	send := func(v interface{}) bool {
		b, _ := json.Marshal(v)
		if _, e := fmt.Fprintf(w, "data: %s\n\n", b); e != nil {
			return false
		}
		_ = http.NewResponseController(w).Flush()
		return true
	}
	detail, _ := json.Marshal(map[string]interface{}{"input": input})
	send(map[string]interface{}{"StateMachine": map[string]interface{}{"Type": "ExecutionStarted", "EventId": 1, "Time": time.Now().UTC().Format(time.RFC3339Nano), "EventDetail": string(detail)}})
	for _, word := range []string{"本地模拟：", "AI Studio → Go server → workflow SDK → FnF RPC fixture。", "未执行云端工作流。"} {
		select {
		case <-r.Context().Done():
			return
		case <-time.After(120 * time.Millisecond):
		}
		if !send(map[string]interface{}{"Answer": map[string]interface{}{"Text": word}}) {
			return
		}
	}
	detail, _ = json.Marshal(map[string]interface{}{"output": map[string]interface{}{"message": "local mock response; no cloud execution"}})
	send(map[string]interface{}{"StateMachine": map[string]interface{}{"Type": "ExecutionSucceeded", "EventId": 2, "Time": time.Now().UTC().Format(time.RFC3339Nano), "EventDetail": string(detail)}})
	_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	_ = http.NewResponseController(w).Flush()
}
func Host(server *httptest.Server) string { return strings.TrimPrefix(server.URL, "https://") }
