package workflow

import (
	"context"
	"encoding/json"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf"
	"fmt"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	openapiutil "github.com/alibabacloud-go/openapi-util/service"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
	"io"
	"net/http"
	"regexp"
)

type Protocol int

const (
	ProtocolNative Protocol = iota
	ProtocolDifyWorkflow
	ProtocolDifyChatflow
	ProtocolOpenAI
)

type InvokeOptions struct {
	Qualifier     string // empty: protocol default; Default: current definition; otherwise a FnF alias
	Protocol      Protocol
	ExecutionName string
	SessionID     string // Native, Dify Chatflow and OpenAI; Dify Workflow has no session parameter
	Stream        bool   // Native only; compatible protocols use response_mode / stream in Input
	Input         json.RawMessage
}

type InvokeResponse struct {
	StatusCode int
	Header     http.Header
	// Caller must close Body. Context cancellation aborts the HTTP stream.
	Body io.ReadCloser
}

var executionNamePattern = regexp.MustCompile(`^[_a-zA-Z0-9][-_a-zA-Z0-9:]{0,127}$`)
var sessionIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,127}$`)

// InvokeFlow preserves the upstream response stream without accumulating it.
// It never retries StartSyncExecution automatically. Closing a stream does not
// imply that FnF has stopped the execution.
func (c *Client) InvokeFlow(ctx context.Context, name string, opts InvokeOptions) (*InvokeResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateName("flow name", name); err != nil {
		return nil, err
	}
	if len(opts.Input) > 1<<20 || !json.Valid(opts.Input) {
		return nil, invalid("input must be valid JSON of at most 1 MiB")
	}
	if opts.Protocol < ProtocolNative || opts.Protocol > ProtocolOpenAI {
		return nil, invalid("unsupported protocol")
	}
	if opts.ExecutionName != "" && !executionNamePattern.MatchString(opts.ExecutionName) {
		return nil, invalid("invalid execution name")
	}
	if opts.SessionID != "" && !sessionIDPattern.MatchString(opts.SessionID) {
		return nil, invalid("invalid session ID")
	}
	if opts.Protocol == ProtocolDifyWorkflow && opts.SessionID != "" {
		return nil, invalid("Dify Workflow does not support SessionID; use Dify Chatflow for conversations")
	}
	qualifier := opts.Qualifier
	if qualifier == "" {
		qualifier = "Default"
	}
	if qualifier != "Default" {
		if err := validateEndpointName(qualifier); err != nil {
			return nil, err
		}
	}
	input, err := invokeInput(opts)
	if err != nil {
		return nil, err
	}
	// Only operate on FDL-AI. FnF resolves aliases and validates node semantics;
	// this client does not inspect or resolve AgentRun references in the definition.
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, err
	}
	params := &openapi.Params{Action: tea.String("StartSyncExecution"), Version: tea.String("2019-03-15"), Protocol: tea.String("HTTPS"), Pathname: tea.String("/"), Method: tea.String("POST"), AuthType: tea.String("AK"), Style: tea.String("RPC"), ReqBodyType: tea.String("formData"), BodyType: tea.String("binary")}
	body := map[string]interface{}{"FlowName": name, "Input": string(input)}
	if opts.ExecutionName != "" {
		body["ExecutionName"] = opts.ExecutionName
	}
	headers := map[string]*string{}
	switch opts.Protocol {
	case ProtocolDifyWorkflow:
		headers["x-fnf-flow-agent-protocol"] = tea.String("dify-workflow-compatible")
		if qualifier != "Default" {
			headers["x-fnf-dify-compatible-workflow-id"] = tea.String(qualifier)
		}
	case ProtocolDifyChatflow:
		headers["x-fnf-flow-agent-protocol"] = tea.String("dify-chatflow-compatible")
	case ProtocolOpenAI:
		headers["x-fnf-flow-agent-protocol"] = tea.String("openai-chat-completion-compatible")
		if opts.SessionID != "" {
			headers["x-fnf-openai-chat-completion-compatible-session-id"] = tea.String(opts.SessionID)
		}
		if qualifier != "Default" {
			headers["x-fnf-openai-chat-completion-compatible-qualifier"] = tea.String(qualifier)
		}
	default:
		if opts.SessionID != "" {
			body["SessionId"] = opts.SessionID
		}
		if qualifier != "Default" {
			body["Qualifier"] = qualifier
		}
		body["Stream"] = opts.Stream
	}
	runtimeClient, ok := client.(fnf.RuntimeClient)
	if !ok {
		return nil, fmt.Errorf("FnF factory must provide fnf.RuntimeClient for invocation")
	}
	raw := runtimeClient.GetRawClient()
	if raw == nil {
		return nil, fmt.Errorf("FnF factory returned no runtime client")
	}
	clone := *raw
	clone.SignatureAlgorithm = tea.String("v2")
	var httpClient *http.Client
	if cfg := runtimeClient.GetConfig(); cfg != nil {
		httpClient = cfg.HTTPClient
	}
	clone.HttpClient = fnf.ContextHTTPClient{Context: ctx, Client: httpClient, Base: raw.HttpClient}
	resp, err := clone.CallApi(params, &openapi.OpenApiRequest{Body: openapiutil.ParseToMap(body), Headers: headers}, &dara.RuntimeOptions{Autoretry: tea.Bool(false)})
	if err != nil {
		return nil, err
	}
	reader, ok := resp["body"].(io.ReadCloser)
	if !ok {
		return nil, fmt.Errorf("FnF returned no response stream")
	}
	status, ok := resp["statusCode"].(int)
	if !ok {
		reader.Close()
		return nil, fmt.Errorf("FnF returned no status code")
	}
	result := &InvokeResponse{StatusCode: status, Header: make(http.Header), Body: reader}
	if h, ok := resp["headers"].(map[string]*string); ok {
		for k, v := range h {
			if v != nil {
				result.Header.Set(k, *v)
			}
		}
	}
	return result, nil
}

func invokeInput(opts InvokeOptions) ([]byte, error) {
	if opts.Protocol != ProtocolDifyChatflow || (opts.Qualifier == "" && opts.SessionID == "") {
		return opts.Input, nil
	}
	var input map[string]json.RawMessage
	if err := json.Unmarshal(opts.Input, &input); err != nil || input == nil {
		return nil, invalid("Dify input must be an object")
	}
	if opts.Qualifier != "" {
		if v, ok := input["workflow_id"]; ok {
			var id string
			if err := json.Unmarshal(v, &id); err != nil {
				return nil, invalid("workflow_id must be a string")
			}
			if id != "" && id != opts.Qualifier {
				return nil, invalid("workflow_id must match the requested qualifier")
			}
		}
		if opts.Qualifier == "Default" {
			delete(input, "workflow_id")
		} else {
			input["workflow_id"], _ = json.Marshal(opts.Qualifier)
		}
	}
	if opts.SessionID != "" {
		var conversationID string
		if v, ok := input["conversation_id"]; ok {
			if err := json.Unmarshal(v, &conversationID); err != nil {
				return nil, invalid("conversation_id must be a string")
			}
			if conversationID != "" && conversationID != opts.SessionID {
				return nil, invalid("conversation_id must match SessionID when both are specified")
			}
		}
		input["conversation_id"], _ = json.Marshal(opts.SessionID)
	}
	return json.Marshal(input)
}
