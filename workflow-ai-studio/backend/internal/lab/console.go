package lab

// The published FnF widget speaks the OneConsole wire protocol. Adapt its
// small, explicit API set locally; this is not a generic OpenAPI proxy.
import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

type consoleRequest struct {
	Product string                 `json:"product"`
	Action  string                 `json:"action"`
	Params  map[string]interface{} `json:"params"`
}

func readConsole(r *http.Request) (consoleRequest, error) {
	var in consoleRequest
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		err := decode(r, &in)
		return in, err
	}
	if err := r.ParseForm(); err != nil {
		return in, err
	}
	in.Product, in.Action = r.PostForm.Get("product"), r.PostForm.Get("action")
	if err := json.Unmarshal([]byte(r.PostForm.Get("params")), &in.Params); err != nil {
		return in, fmt.Errorf("invalid console params: %w", err)
	}
	return in, nil
}

func consoleResult(w http.ResponseWriter, data interface{}) {
	writeJSON(w, 200, map[string]interface{}{"code": "200", "success": true, "data": data})
}

func consoleError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]interface{}{"code": "LocalAdapterError", "success": false, "message": message})
}

func (s *Server) consoleAPI(w http.ResponseWriter, r *http.Request) {
	in, err := readConsole(r)
	if err != nil {
		consoleError(w, 400, err.Error())
		return
	}
	product := strings.ToLower(in.Product)
	if product != "fnf" {
		out, err := s.resourceCall(r, product, in.Action, in.Params)
		if err != nil {
			s.resourceFailure(w, err)
			return
		}
		consoleResult(w, out)
		return
	}
	var handler http.HandlerFunc
	clone := r.Clone(r.Context())
	switch in.Action {
	case "DescribeFlow":
		handler = s.widgetGet
		name, _ := in.Params["Name"].(string)
		clone.SetPathValue("name", name)
	case "ListExecutions", "DescribeExecution", "GetExecutionHistory":
		handler = s.debug
		clone.SetPathValue("operation", map[string]string{"ListExecutions": "", "DescribeExecution": "describe", "GetExecutionHistory": "history"}[in.Action])
	default:
		consoleError(w, 501, "未接入画布接口: "+in.Action+"；请使用宿主的工作流管理和保存按钮")
		return
	}
	body, _ := json.Marshal(in.Params)
	clone.Body = io.NopCloser(bytes.NewReader(body))
	response := &consoleJSONResponse{header: make(http.Header), status: 200}
	handler(response, clone)
	if response.status >= 400 {
		var failure struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(response.Bytes(), &failure)
		consoleError(w, response.status, failure.Message)
		return
	}
	if !json.Valid(response.Bytes()) {
		consoleError(w, 502, "FnF 返回了无效 JSON")
		return
	}
	consoleResult(w, json.RawMessage(response.Bytes()))
}

func (s *Server) consoleMultiAPI(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		consoleError(w, 400, err.Error())
		return
	}
	var actions []consoleRequest
	if err := json.Unmarshal([]byte(r.PostForm.Get("actions")), &actions); err != nil || len(actions) == 0 || len(actions) > 100 {
		consoleError(w, 400, "actions 必须包含 1 至 100 个请求")
		return
	}
	results := map[string]json.RawMessage{}
	for i, action := range actions {
		action.Product = r.PostForm.Get("product")
		body, _ := json.Marshal(action)
		clone := r.Clone(r.Context())
		clone.Header.Set("Content-Type", "application/json")
		clone.Body = io.NopCloser(bytes.NewReader(body))
		response := &consoleJSONResponse{header: make(http.Header), status: 200}
		s.consoleAPI(response, clone)
		results[fmt.Sprint(i)] = json.RawMessage(response.Bytes())
	}
	consoleResult(w, results)
}

// JSON-only wrapper for the existing local handlers. SSE uses the direct
// streaming route below, so it is never accumulated here.
type consoleJSONResponse struct {
	bytes.Buffer
	header http.Header
	status int
}

func (w *consoleJSONResponse) Header() http.Header    { return w.header }
func (w *consoleJSONResponse) WriteHeader(status int) { w.status = status }

func (s *Server) consoleSSE(w http.ResponseWriter, r *http.Request) {
	in, err := readConsole(r)
	if err != nil {
		consoleError(w, 400, err.Error())
		return
	}
	if !strings.EqualFold(in.Product, "fnf") || in.Action != "StartDebugExecution" {
		consoleError(w, 501, "仅支持 FnF StartDebugExecution")
		return
	}
	u, err := url.Parse("http://" + r.Host)
	if err != nil || !(u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()) {
		consoleError(w, 400, "SSE 适配仅支持本地地址")
		return
	}
	// Return a local route, not a signed cloud request. Credentials stay in Go.
	body, _ := json.Marshal(in.Params)
	consoleResult(w, map[string]interface{}{
		"uri": u.String(), "path": "/api/console/debug",
		"method": "POST", "query": map[string]string{},
		"headers": map[string]string{"Content-Type": "application/json"}, "body": string(body),
	})
}

// 0.0.221 parses each SSE data value as JSON, including FnF's non-JSON
// [DONE] marker. Treat that terminal marker as EOF on this adapter only.
// ReadSlice keeps memory bounded even for very large content lines.
type consoleStream struct {
	io.ReadCloser
	reader    *bufio.Reader
	pending   []byte
	lineStart bool
	err       error
}

func newConsoleStream(body io.ReadCloser) *consoleStream {
	return &consoleStream{ReadCloser: body, reader: bufio.NewReader(body), lineStart: true}
}

func (s *consoleStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for len(s.pending) == 0 {
		if s.err != nil {
			return 0, s.err
		}
		line, err := s.reader.ReadSlice('\n')
		if s.lineStart && strings.TrimSpace(string(line)) == "data: [DONE]" {
			s.err = io.EOF
			return 0, io.EOF
		}
		s.lineStart = err != bufio.ErrBufferFull
		if err != bufio.ErrBufferFull {
			s.err = err
		}
		s.pending = line
	}
	n := copy(p, s.pending)
	s.pending = s.pending[n:]
	return n, nil
}
