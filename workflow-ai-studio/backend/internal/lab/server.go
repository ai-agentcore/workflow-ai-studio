package lab

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"

	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
)

type Server struct {
	SDK       *workflow.Client
	Debug     *DebugBridge
	Resources *ResourceBridge
	Config    Config
	Mock      bool
	// Serializes current/draft writes from this local host. This is not a
	// cross-process optimistic-lock protocol; use one editor for a flow.
	writes sync.Mutex
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		role, err := s.defaultExecutionRole(r.Context())
		cfg := map[string]interface{}{"region": s.Config.Region, "endpoint": s.Config.Endpoint, "executionRoleArn": role, "widgetVersion": s.Config.WidgetVersion, "mock": s.Mock, "debugBridge": true}
		if err != nil {
			cfg["executionRoleWarning"] = "暂时无法通过 STS 获取当前账号，可手动填写执行角色。"
		}
		writeJSON(w, 200, cfg)
	})
	mux.HandleFunc("GET /api/flows", s.list)
	mux.HandleFunc("POST /api/flows", s.create)
	mux.HandleFunc("GET /api/flows/{name}", s.get)
	mux.HandleFunc("PATCH /api/flows/{name}", s.updateMetadata)
	mux.HandleFunc("DELETE /api/flows/{name}", s.remove)
	mux.HandleFunc("GET /api/flows/{name}/draft", s.getDraft)
	mux.HandleFunc("PUT /api/flows/{name}/draft", s.saveDraft)
	mux.HandleFunc("PUT /api/flows/{name}/current", s.apply)
	mux.HandleFunc("POST /api/flows/{name}/invoke", s.invoke)
	mux.HandleFunc("GET /api/developer/ai-studio/flows/{name}", s.widgetGet)
	mux.HandleFunc("PUT /api/developer/ai-studio/flows/{name}/draft", s.widgetSave)
	mux.HandleFunc("POST /api/developer/ai-studio/executions", s.debug)
	mux.HandleFunc("POST /api/developer/ai-studio/executions/{operation}", s.debug)
	mux.HandleFunc("POST /data/api.json", s.consoleAPI)
	mux.HandleFunc("POST /data/v2/multiApi.json", s.consoleMultiAPI)
	mux.HandleFunc("POST /tool/sse/get.json", s.consoleSSE)
	mux.HandleFunc("POST /api/console/debug", func(w http.ResponseWriter, r *http.Request) {
		r.SetPathValue("operation", "debug")
		s.debug(w, r)
	})
	mux.HandleFunc("/api/developer/resources/", s.resources)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 404, map[string]string{"message": "接口不存在: " + r.URL.Path})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			localHost := err == nil && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback())
			allowed := localHost && (u.Scheme == "http" || u.Scheme == "https") && (u.Host == r.Host || u.Host == "127.0.0.1:5174" || u.Host == "localhost:5174")
			if !allowed {
				writeJSON(w, 403, map[string]string{"message": "origin is not allowed"})
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		}
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 12<<20)
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decode(r *http.Request, v interface{}) error {
	d := json.NewDecoder(r.Body)
	if err := d.Decode(v); err != nil {
		return err
	}
	var extra interface{}
	if err := d.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected one JSON value")
	}
	return nil
}
func (s *Server) fail(w http.ResponseWriter, err error) {
	msg := err.Error()
	for _, secret := range []string{s.Config.AccessKeyID, s.Config.AccessKeySecret, s.Config.SecurityToken} {
		if secret != "" {
			msg = strings.ReplaceAll(msg, secret, "[redacted]")
		}
	}
	writeJSON(w, 502, map[string]string{"message": msg})
}
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	flows, page, err := s.SDK.ListFlows(r.Context(), workflow.ListFlowsInput{Limit: 100, NextToken: r.URL.Query().Get("nextToken")})
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, map[string]interface{}{"flows": flows, "page": page})
}

func (s *Server) defaultExecutionRole(ctx context.Context) (string, error) {
	if s.Mock {
		return s.Config.ExecutionRoleARN, nil
	}
	if s.Resources == nil {
		return "", fmt.Errorf("STS client is unavailable")
	}
	account, err := s.Resources.account(ctx)
	if err != nil {
		return "", err
	}
	prefix := "acs:ram::" + account + ":role/"
	if role := s.Config.ExecutionRoleARN; strings.HasPrefix(role, prefix) && len(role) > len(prefix) {
		return role, nil
	}
	return prefix + "aliyunfnfexecutionrole", nil
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var in workflow.CreateFlowInput
	if err := decode(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	if in.ExecutionRoleArn == nil {
		role, err := s.defaultExecutionRole(r.Context())
		if err != nil {
			s.fail(w, fmt.Errorf("获取默认执行角色失败: %w", err))
			return
		}
		if role != "" {
			in.ExecutionRoleArn = &role
		}
	}
	out, err := s.SDK.CreateFlow(r.Context(), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 201, out)
}
func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	out, err := s.SDK.GetFlow(r.Context(), r.PathValue("name"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}

// Management-page updates are deliberately metadata-only: do not resubmit a
// possibly stale DSL snapshot just to change a description or execution role.
func (s *Server) updateMetadata(w http.ResponseWriter, r *http.Request) {
	var raw map[string]json.RawMessage
	if err := decode(r, &raw); err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	var in workflow.UpdateFlowInput
	for key, value := range raw {
		if key != "description" && key != "executionRoleArn" {
			writeJSON(w, 400, map[string]string{"message": "只允许修改 description 和 executionRoleArn"})
			return
		}
		var text string
		if string(value) == "null" || json.Unmarshal(value, &text) != nil {
			writeJSON(w, 400, map[string]string{"message": key + " 必须为字符串"})
			return
		}
		if key == "description" {
			in.Description = &text
		} else {
			in.ExecutionRoleArn = &text
		}
	}
	if in.Description == nil && in.ExecutionRoleArn == nil {
		writeJSON(w, 400, map[string]string{"message": "请提供需要修改的基本信息"})
		return
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	out, err := s.SDK.UpdateFlow(r.Context(), r.PathValue("name"), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) getDraft(w http.ResponseWriter, r *http.Request) {
	out, err := s.SDK.GetFlowDraft(r.Context(), r.PathValue("name"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	s.writes.Lock()
	defer s.writes.Unlock()
	if err := s.SDK.DeleteFlow(r.Context(), r.PathValue("name")); err != nil {
		s.fail(w, err)
		return
	}
	w.WriteHeader(204)
}

// The host sends a complete draft, preserving description, role and variables.
func readDraft(r *http.Request) (workflow.UpdateFlowDraftInput, error) {
	var raw map[string]json.RawMessage
	var in workflow.UpdateFlowDraftInput
	if err := decode(r, &raw); err != nil {
		return in, err
	}
	for _, key := range []string{"definition", "description", "executionRoleArn", "environmentConfiguration"} {
		if v, ok := raw[key]; !ok || string(v) == "null" {
			return in, fmt.Errorf("full draft required: missing %s", key)
		}
	}
	b, _ := json.Marshal(raw)
	err := json.Unmarshal(b, &in)
	return in, err
}
func (s *Server) saveDraft(w http.ResponseWriter, r *http.Request) {
	in, err := readDraft(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	out, err := s.SDK.UpdateFlowDraft(r.Context(), r.PathValue("name"), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) apply(w http.ResponseWriter, r *http.Request) {
	in, err := readDraft(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	out, err := s.SDK.UpdateFlow(r.Context(), r.PathValue("name"), workflow.UpdateFlowInput{Definition: &in.Definition, Description: &in.Description, ExecutionRoleArn: &in.ExecutionRoleArn, EnvironmentConfiguration: &in.EnvironmentConfiguration})
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, out)
}
func (s *Server) invoke(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Input     json.RawMessage `json:"input"`
		Stream    bool            `json:"stream"`
		SessionID string          `json:"sessionId"`
	}
	if err := decode(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	out, err := s.SDK.InvokeFlow(r.Context(), r.PathValue("name"), workflow.InvokeOptions{Input: in.Input, Stream: in.Stream, SessionID: in.SessionID})
	if err != nil {
		s.fail(w, err)
		return
	}
	forward(w, out)
}
func forward(w http.ResponseWriter, res *workflow.InvokeResponse) {
	defer res.Body.Close()
	for _, k := range []string{"Content-Type", "x-acs-request-id", "x-fnf-execution-name", "executionName"} {
		if v := res.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(res.StatusCode)
	// Flush each upstream read; do not accumulate an SSE response in memory.
	buf := make([]byte, 16*1024)
	for {
		n, err := res.Body.Read(buf)
		if n > 0 {
			if _, e := w.Write(buf[:n]); e != nil {
				return
			}
			_ = http.NewResponseController(w).Flush()
		}
		if err != nil {
			return
		}
	}
}
func widgetFlow(f *workflow.FlowOutput) map[string]interface{} {
	vars := []map[string]string{}
	if f.EnvironmentConfiguration != nil {
		for _, v := range f.EnvironmentConfiguration.Variables {
			vars = append(vars, map[string]string{"Name": v.Name, "Value": v.Value, "Description": v.Description})
		}
	}
	return map[string]interface{}{"Name": f.FlowName, "Definition": f.Definition, "Description": f.Description, "RoleArn": f.ExecutionRoleArn, "Type": f.Type, "ExecutionMode": f.ExecutionMode, "Environment": map[string]interface{}{"Variables": vars}, "CreatedTime": f.CreatedAt, "LastModifiedTime": f.LastUpdatedAt}
}
func (s *Server) widgetGet(w http.ResponseWriter, r *http.Request) {
	out, err := s.SDK.GetFlow(r.Context(), r.PathValue("name"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, widgetFlow(out))
}
func (s *Server) widgetSave(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Definition  string
		Description *string
		RoleArn     *string
		Environment *struct {
			Variables []struct{ Name, Value, Description string }
		}
	}
	if err := decode(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	s.writes.Lock()
	defer s.writes.Unlock()
	old, err := s.SDK.GetFlowDraft(r.Context(), r.PathValue("name"))
	if err != nil {
		s.fail(w, err)
		return
	}
	draft := workflow.UpdateFlowDraftInput{Definition: in.Definition, Description: old.Description, ExecutionRoleArn: old.ExecutionRoleArn}
	if old.EnvironmentConfiguration != nil {
		draft.EnvironmentConfiguration = *old.EnvironmentConfiguration
	}
	if in.Description != nil {
		draft.Description = *in.Description
	}
	if in.RoleArn != nil {
		draft.ExecutionRoleArn = *in.RoleArn
	}
	if in.Environment != nil {
		draft.EnvironmentConfiguration.Variables = []workflow.EnvironmentVariable{}
		for _, v := range in.Environment.Variables {
			draft.EnvironmentConfiguration.Variables = append(draft.EnvironmentConfiguration.Variables, workflow.EnvironmentVariable{Name: v.Name, Value: v.Value, Description: v.Description})
		}
	}
	out, err := s.SDK.UpdateFlowDraft(r.Context(), r.PathValue("name"), draft)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, 200, widgetFlow(&out))
}
func (s *Server) debug(w http.ResponseWriter, r *http.Request) {
	op := r.PathValue("operation")
	if op == "stop" {
		writeJSON(w, 501, map[string]string{"message": "FnF StopExecution 不支持 Express；断开响应流不代表停止执行。"})
		return
	}
	actions := map[string]string{"": "ListExecutions", "debug": "StartDebugExecution", "describe": "DescribeExecution", "history": "GetExecutionHistory"}
	action, ok := actions[op]
	if !ok {
		writeJSON(w, 501, map[string]string{"message": "暂不支持此调试操作，请使用“执行工作流”功能"})
		return
	}
	var in map[string]interface{}
	if err := decode(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"message": err.Error()})
		return
	}
	name, _ := in["FlowName"].(string)
	if _, err := s.SDK.GetFlow(r.Context(), name); err != nil {
		s.fail(w, err)
		return
	}
	// Only forward fields belonging to these FnF APIs; never accept Endpoint or credentials.
	body := map[string]interface{}{"FlowName": name}
	keys := []string{"ExecutionName", "NextToken", "Limit"}
	if op == "debug" {
		keys = append(keys, "FlowDefinition", "TargetNode", "TargetNodeOnly", "SessionID", "RoleArn", "Stream", "ExecutionSessionID", "Environment", "UseDraft")
		if in["ExecutionName"] == nil {
			body["ExecutionName"] = in["Name"]
		}
	}
	for _, k := range keys {
		if v, ok := in[k]; ok {
			body[k] = v
		}
	}
	// FnF expects this struct as one JSON-encoded form value, not flattened
	// Environment.Variables.N.* keys (same convention as generated draft SDK).
	if env, ok := body["Environment"]; ok {
		if _, ok := env.(string); !ok {
			data, err := json.Marshal(env)
			if err != nil {
				writeJSON(w, 400, map[string]string{"message": err.Error()})
				return
			}
			body["Environment"] = string(data)
		}
	}
	if v, ok := in["Input"]; ok && op == "debug" {
		if str, ok := v.(string); ok {
			body["Input"] = str
		} else {
			data, _ := json.Marshal(v)
			body["Input"] = string(data)
		}
	}
	if s.Debug == nil {
		writeJSON(w, 501, map[string]string{"message": "debug bridge is disabled"})
		return
	}
	out, err := s.Debug.Call(r.Context(), action, body)
	if err != nil {
		s.fail(w, err)
		return
	}
	if r.URL.Path == "/api/console/debug" && strings.HasPrefix(out.Header.Get("Content-Type"), "text/event-stream") {
		out.Body = newConsoleStream(out.Body)
	}
	forward(w, out)
}
