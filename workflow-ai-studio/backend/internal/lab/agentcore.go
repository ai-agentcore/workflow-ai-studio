package lab

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	agentcore "github.com/alibabacloud-go/agentcore-20260804/v3/client"
	api "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
)

// The HTTP host owns resource discovery. Keep AgentCore out of the workflow package.
// ListAllAgents is the only generic OpenAPI fallback: the generated
// SDK does not expose it yet. Its descriptor lives in resources.go.
func (b *ResourceBridge) callAgentCore(ctx context.Context, action string, params map[string]interface{}) (interface{}, error) {
	switch action {
	case "ListWorkspaces", "ListServiceEndpoints", "GetServiceEndpoint":
	default:
		return nil, &resourceError{501, "未接入资源接口: agentcore/" + action}
	}
	c, err := agentcore.NewClient(&api.Config{
		Endpoint: tea.String("agentcore." + b.config.Region + ".aliyuncs.com"),
		RegionId: tea.String(b.config.Region), Protocol: tea.String("HTTPS"),
		AccessKeyId: tea.String(b.config.AccessKeyID), AccessKeySecret: tea.String(b.config.AccessKeySecret),
		SecurityToken: tea.String(b.config.SecurityToken),
	})
	if err != nil {
		return nil, err
	}
	c.HttpClient = contextHTTP{ctx, b.http}
	runtime := &dara.RuntimeOptions{Autoretry: tea.Bool(false)}
	switch action {
	case "ListWorkspaces":
		var request agentcore.ListWorkspacesRequest
		if err := agentCoreRequest(params, &request); err != nil {
			return nil, err
		}
		out, err := c.ListWorkspacesWithOptions(&request, nil, runtime)
		if err != nil {
			return nil, fmt.Errorf("agentcore/%s: %w", action, err)
		}
		if out == nil || out.Body == nil {
			return nil, fmt.Errorf("agentcore/%s returned no body", action)
		}
		return out.Body, nil
	case "ListServiceEndpoints":
		workspace, err := resourcePathValue(params, "workspaceId")
		if err != nil {
			return nil, err
		}
		var request agentcore.ListServiceEndpointsRequest
		if err := agentCoreRequest(params, &request); err != nil {
			return nil, err
		}
		out, err := c.ListServiceEndpointsWithOptions(tea.String(workspace), &request, nil, runtime)
		if err != nil {
			return nil, fmt.Errorf("agentcore/%s: %w", action, err)
		}
		if out == nil || out.Body == nil {
			return nil, fmt.Errorf("agentcore/%s returned no body", action)
		}
		return out.Body, nil
	default: // GetServiceEndpoint
		workspace, err := resourcePathValue(params, "workspaceId")
		if err != nil {
			return nil, err
		}
		endpoint, err := resourcePathValue(params, "serviceEndpointId")
		if err != nil {
			return nil, err
		}
		out, err := c.GetServiceEndpointWithOptions(tea.String(workspace), tea.String(endpoint), &agentcore.GetServiceEndpointRequest{}, nil, runtime)
		if err != nil {
			return nil, fmt.Errorf("agentcore/%s: %w", action, err)
		}
		if out == nil || out.Body == nil {
			return nil, fmt.Errorf("agentcore/%s returned no body", action)
		}
		return out.Body, nil
	}
}

func agentCoreRequest(params map[string]interface{}, request interface{}) error {
	data, err := json.Marshal(params)
	if err != nil {
		return &resourceError{400, "invalid AgentCore parameters"}
	}
	if err := json.Unmarshal(data, request); err != nil {
		return &resourceError{400, "invalid AgentCore parameter types"}
	}
	return nil
}

func resourcePathValue(params map[string]interface{}, key string) (string, error) {
	value, _ := params[key].(string)
	if value == "" || value == "." || value == ".." || strings.ContainsAny(value, "/\\\x00") {
		return "", &resourceError{400, key + " is required and must be one path segment"}
	}
	return value, nil
}
