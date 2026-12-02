package workflow

import (
	"context"
	"fmt"
	"strconv"

	fnfapi "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
)

func (c *Client) CreateFlow(ctx context.Context, req CreateFlowInput) (FlowOutput, error) {
	if err := ctx.Err(); err != nil {
		return FlowOutput{}, err
	}
	if err := validateName("flow name", req.FlowName); err != nil {
		return FlowOutput{}, err
	}
	if err := ValidateDefinition(req.Definition); err != nil {
		return FlowOutput{}, err
	}
	if err := validateDescription(req.Description); err != nil {
		return FlowOutput{}, err
	}
	client, err := c.client(ctx)
	if err != nil {
		return FlowOutput{}, err
	}
	resp, err := client.CreateFlow(ctx, &flowapi.CreateFlowRequest{
		CreateFlowRequest: fnfapi.CreateFlowRequest{
			Name: tea.String(req.FlowName), Definition: tea.String(req.Definition),
			Type: tea.String("FDL-AI"), ExecutionMode: tea.String("Express"),
			Description: req.Description, RoleArn: req.ExecutionRoleArn,
			ResourceGroupId: req.ResourceGroupID, ExternalStorageLocation: req.ExternalStorageLocation,
			Environment: createEnvironment(req.EnvironmentConfiguration),
		},
		LoggingConfiguration: toFnFLoggingConfiguration(req.LoggingConfiguration),
		TracingConfiguration: toFnFTracingConfiguration(req.TracingConfiguration),
	})
	if err != nil {
		return FlowOutput{}, err
	}
	if resp == nil || resp.Body == nil {
		return FlowOutput{}, missingBody("CreateFlow")
	}
	return fromCreateFlow(resp.Body), nil
}

// ListFlows returns one FnF page, filtered to FDL-AI. Continue with NextToken
// even when the filtered page is empty. Limit is not a requested match count.
func (c *Client) ListFlows(ctx context.Context, req ListFlowsInput) ([]FlowOutput, *PageInfo, error) {
	if err := validateLimit(req.Limit); err != nil {
		return nil, nil, err
	}
	client, err := c.client(ctx)
	if err != nil {
		return nil, nil, err
	}
	resp, err := client.ListFlows(ctx, &fnfapi.ListFlowsRequest{Limit: pageLimit(req.Limit), NextToken: token(req.NextToken), ResourceGroupId: req.ResourceGroupID})
	if err != nil {
		return nil, nil, err
	}
	if resp == nil || resp.Body == nil {
		return nil, nil, missingBody("ListFlows")
	}
	out := make([]FlowOutput, 0, len(resp.Body.Flows))
	for _, f := range resp.Body.Flows {
		if f != nil && tea.StringValue(f.Type) == "FDL-AI" {
			out = append(out, fromListedFlow(f))
		}
	}
	return out, pageInfo(resp.Body.NextToken), nil
}

func (c *Client) GetFlow(ctx context.Context, name string) (*FlowOutput, error) {
	_, body, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, err
	}
	out := fromDescribeFlow(body)
	return &out, nil
}

func (c *Client) UpdateFlow(ctx context.Context, name string, req UpdateFlowInput) (FlowOutput, error) {
	if err := ctx.Err(); err != nil {
		return FlowOutput{}, err
	}
	if err := validateDescription(req.Description); err != nil {
		return FlowOutput{}, err
	}
	if req.Definition != nil {
		if err := ValidateDefinition(*req.Definition); err != nil {
			return FlowOutput{}, err
		}
	}
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return FlowOutput{}, err
	}
	resp, err := client.UpdateFlow(ctx, &flowapi.UpdateFlowRequest{
		UpdateFlowRequest: fnfapi.UpdateFlowRequest{
			Name: tea.String(name), Definition: req.Definition, Description: req.Description,
			RoleArn: req.ExecutionRoleArn, Environment: updateEnvironment(req.EnvironmentConfiguration),
		},
		ExternalStorageLocation: req.ExternalStorageLocation,
		LoggingConfiguration:    toFnFLoggingConfiguration(req.LoggingConfiguration),
		TracingConfiguration:    toFnFTracingConfiguration(req.TracingConfiguration),
	})
	if err != nil {
		return FlowOutput{}, err
	}
	if resp == nil || resp.Body == nil {
		return FlowOutput{}, missingBody("UpdateFlow")
	}
	return fromUpdateFlow(resp.Body), nil
}

// UpdateFlowDraft is a complete save, not a patch: FnF merges omitted fields
// with the current flow, not the previous draft. Send every editable field.
func (c *Client) UpdateFlowDraft(ctx context.Context, name string, req UpdateFlowDraftInput) (FlowOutput, error) {
	if err := ctx.Err(); err != nil {
		return FlowOutput{}, err
	}
	if err := ValidateDefinition(req.Definition); err != nil {
		return FlowOutput{}, err
	}
	if err := validateDescription(&req.Description); err != nil {
		return FlowOutput{}, err
	}
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return FlowOutput{}, err
	}
	resp, err := client.UpdateFlowDraft(ctx, &flowapi.UpdateFlowDraftRequest{
		Name: tea.String(name), Definition: tea.String(req.Definition),
		Description: tea.String(req.Description), RoleArn: tea.String(req.ExecutionRoleArn),
		Environment: updateEnvironment(&req.EnvironmentConfiguration),
	})
	if err != nil {
		return FlowOutput{}, err
	}
	if resp == nil || resp.Body == nil {
		return FlowOutput{}, missingBody("UpdateFlowDraft")
	}
	return fromUpdateDraft(resp.Body), nil
}

func (c *Client) GetFlowDraft(ctx context.Context, name string) (*FlowOutput, error) {
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, err
	}
	resp, err := client.DescribeFlowDraft(ctx, &flowapi.DescribeFlowDraftRequest{Name: tea.String(name)})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil {
		return nil, missingBody("DescribeFlowDraft")
	}
	if err := validateFlowType(resp.Body.Type); err != nil {
		return nil, err
	}
	out := fromDescribeDraft(resp.Body)
	return &out, nil
}

func (c *Client) DeleteFlow(ctx context.Context, name string) error {
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return err
	}
	_, err = client.DeleteFlow(ctx, &fnfapi.DeleteFlowRequest{Name: tea.String(name)})
	return err
}

// ChangeFlowResourceGroup is separate from UpdateFlow because these are two
// independent FnF writes and cannot be committed atomically.
func (c *Client) ChangeFlowResourceGroup(ctx context.Context, name, groupID string) error {
	if groupID == "" {
		return invalid("resource group ID is required")
	}
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return err
	}
	// FnF's ResourceId parameter is the flow name, not DescribeFlow.Id.
	_, err = client.ChangeResourceGroup(ctx, &flowapi.ChangeResourceGroupRequest{ResourceId: tea.String(name), NewResourceGroupId: tea.String(groupID)})
	return err
}

// PublishFlowVersion snapshots FnF's current flow, never the draft.
func (c *Client) PublishFlowVersion(ctx context.Context, name string, req PublishFlowVersionInput) (*FlowVersionOutput, error) {
	if err := validateDescription(req.Description); err != nil {
		return nil, err
	}
	client, flow, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, err
	}
	resp, err := client.PublishFlowVersion(ctx, &fnfapi.PublishFlowVersionRequest{FlowName: tea.String(name), Description: req.Description})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil || tea.StringValue(resp.Body.Version) == "" {
		return nil, missingBody("PublishFlowVersion")
	}
	return &FlowVersionOutput{FlowID: tea.StringValue(flow.Id), FlowName: name, Version: tea.StringValue(resp.Body.Version), Description: tea.StringValue(resp.Body.Description), CreatedAt: tea.StringValue(resp.Body.CreatedTime)}, nil
}

func (c *Client) ListFlowVersions(ctx context.Context, name string, req ListFlowVersionsInput) ([]FlowVersionOutput, *PageInfo, error) {
	if err := validateLimit(req.Limit); err != nil {
		return nil, nil, err
	}
	client, flow, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	limit := strconv.Itoa(int(*pageLimit(req.Limit)))
	resp, err := client.ListFlowVersions(ctx, &fnfapi.ListFlowVersionsRequest{FlowName: tea.String(name), Limit: &limit, NextToken: token(req.NextToken)})
	if err != nil {
		return nil, nil, err
	}
	if resp == nil || resp.Body == nil {
		return nil, nil, missingBody("ListFlowVersions")
	}
	out := make([]FlowVersionOutput, 0, len(resp.Body.FlowVersions))
	for _, v := range resp.Body.FlowVersions {
		if v != nil {
			out = append(out, FlowVersionOutput{FlowID: tea.StringValue(flow.Id), FlowName: name, Version: tea.StringValue(v.Version), Description: tea.StringValue(v.Description), CreatedAt: tea.StringValue(v.CreatedTime)})
		}
	}
	return out, pageInfo(resp.Body.NextToken), nil
}

func (c *Client) GetFlowVersion(ctx context.Context, name, version string) (*FlowVersionOutput, error) {
	if err := validateVersion(version); err != nil {
		return nil, err
	}
	if err := validateName("flow name", name); err != nil {
		return nil, err
	}
	client, err := c.client(ctx)
	if err != nil {
		return nil, err
	}
	body, err := describeAIFlow(ctx, client, name, version)
	if err != nil {
		return nil, err
	}
	f := fromDescribeFlow(body)
	// FnF DescribeFlow(version) exposes the historical flow description, not
	// the version publication note; only list/publish return the latter.
	return &FlowVersionOutput{FlowID: f.FlowID, FlowName: f.FlowName, Version: version, FlowDescription: body.Description, CreatedAt: f.CreatedAt, Definition: body.Definition, ExecutionRoleArn: body.RoleArn, EnvironmentConfiguration: f.EnvironmentConfiguration, LoggingConfiguration: f.LoggingConfiguration}, nil
}

func (c *Client) DeleteFlowVersion(ctx context.Context, name, version string) error {
	if err := validateVersion(version); err != nil {
		return err
	}
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return err
	}
	// FnF enforces alias references; there is no local reference index.
	_, err = client.DeleteFlowVersion(ctx, &fnfapi.DeleteFlowVersionRequest{FlowName: tea.String(name), FlowVersion: tea.String(version)})
	return err
}

func (c *Client) CreateFlowEndpoint(ctx context.Context, name string, req CreateFlowEndpointInput) (FlowEndpointOutput, error) {
	if err := validateEndpointName(req.FlowEndpointName); err != nil {
		return FlowEndpointOutput{}, err
	}
	if err := validateDescription(req.Description); err != nil {
		return FlowEndpointOutput{}, err
	}
	weights, err := routingWeights(req.TargetVersion, req.RoutingConfiguration, true)
	if err != nil {
		return FlowEndpointOutput{}, err
	}
	client, flow, err := c.flowClient(ctx, name)
	if err != nil {
		return FlowEndpointOutput{}, err
	}
	routes := make([]*fnfapi.CreateFlowAliasRequestRoutingConfigurations, 0, len(weights))
	for _, w := range weights {
		routes = append(routes, &fnfapi.CreateFlowAliasRequestRoutingConfigurations{Version: tea.String(w.Version), Weight: tea.Int32(w.Weight)})
	}
	resp, err := client.CreateFlowAlias(ctx, &fnfapi.CreateFlowAliasRequest{FlowName: tea.String(name), Name: tea.String(req.FlowEndpointName), Description: req.Description, RoutingConfigurations: routes})
	if err != nil {
		return FlowEndpointOutput{}, err
	}
	if resp == nil || resp.Body == nil {
		return FlowEndpointOutput{}, missingBody("CreateFlowAlias")
	}
	return fromCreatedAlias(tea.StringValue(flow.Id), resp.Body), nil
}

func (c *Client) ListFlowEndpoints(ctx context.Context, name string, req ListFlowEndpointsInput) ([]FlowEndpointOutput, *PageInfo, error) {
	if err := validateLimit(req.Limit); err != nil {
		return nil, nil, err
	}
	client, flow, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	resp, err := client.ListFlowAliases(ctx, &fnfapi.ListFlowAliasesRequest{FlowName: tea.String(name), Limit: pageLimit(req.Limit), NextToken: token(req.NextToken)})
	if err != nil {
		return nil, nil, err
	}
	if resp == nil || resp.Body == nil {
		return nil, nil, missingBody("ListFlowAliases")
	}
	out := make([]FlowEndpointOutput, 0, len(resp.Body.Aliases))
	for _, a := range resp.Body.Aliases {
		if a == nil {
			continue
		}
		ep, err := fromListedAlias(tea.StringValue(flow.Id), a)
		if err != nil {
			return nil, nil, err
		}
		out = append(out, ep)
	}
	return out, pageInfo(resp.Body.NextToken), nil
}

func (c *Client) GetFlowEndpoint(ctx context.Context, name, endpoint string) (*FlowEndpointOutput, error) {
	if err := validateEndpointName(endpoint); err != nil {
		return nil, err
	}
	client, flow, err := c.flowClient(ctx, name)
	if err != nil {
		return nil, err
	}
	resp, err := client.DescribeFlowAlias(ctx, &fnfapi.DescribeFlowAliasRequest{FlowName: tea.String(name), Name: tea.String(endpoint)})
	if err != nil {
		return nil, err
	}
	if resp == nil || resp.Body == nil || resp.Body.Alias == nil {
		return nil, missingBody("DescribeFlowAlias")
	}
	ep := fromDescribedAlias(tea.StringValue(flow.Id), resp.Body.Alias)
	return &ep, nil
}

func (c *Client) UpdateFlowEndpoint(ctx context.Context, name, endpoint string, req UpdateFlowEndpointInput) (FlowEndpointOutput, error) {
	if err := validateEndpointName(endpoint); err != nil {
		return FlowEndpointOutput{}, err
	}
	if err := validateDescription(req.Description); err != nil {
		return FlowEndpointOutput{}, err
	}
	weights, err := routingWeights(req.TargetVersion, req.RoutingConfiguration, false)
	if err != nil {
		return FlowEndpointOutput{}, err
	}
	client, flow, err := c.flowClient(ctx, name)
	if err != nil {
		return FlowEndpointOutput{}, err
	}
	var routes []*fnfapi.UpdateFlowAliasRequestRoutingConfigurations
	for _, w := range weights {
		routes = append(routes, &fnfapi.UpdateFlowAliasRequestRoutingConfigurations{Version: tea.String(w.Version), Weight: tea.Int32(w.Weight)})
	}
	resp, err := client.UpdateFlowAlias(ctx, &fnfapi.UpdateFlowAliasRequest{FlowName: tea.String(name), Name: tea.String(endpoint), Description: req.Description, RoutingConfigurations: routes})
	if err != nil {
		return FlowEndpointOutput{}, err
	}
	if resp == nil || resp.Body == nil || resp.Body.Alias == nil {
		return FlowEndpointOutput{}, missingBody("UpdateFlowAlias")
	}
	return fromUpdatedAlias(tea.StringValue(flow.Id), resp.Body.Alias), nil
}

func (c *Client) DeleteFlowEndpoint(ctx context.Context, name, endpoint string) error {
	if err := validateEndpointName(endpoint); err != nil {
		return err
	}
	client, _, err := c.flowClient(ctx, name)
	if err != nil {
		return err
	}
	_, err = client.DeleteFlowAlias(ctx, &fnfapi.DeleteFlowAliasRequest{FlowName: tea.String(name), Name: tea.String(endpoint)})
	return err
}

// flowClient checks the actual resource type for every named operation. A
// replacement definition must not turn a non-AI workflow into an AI workflow.
func (c *Client) flowClient(ctx context.Context, name string) (fnf.FnFClient, *flowapi.DescribeFlowResponseBody, error) {
	if err := validateName("flow name", name); err != nil {
		return nil, nil, err
	}
	client, err := c.client(ctx)
	if err != nil {
		return nil, nil, err
	}
	body, err := describeAIFlow(ctx, client, name, "")
	return client, body, err
}

func missingBody(action string) error {
	return fmt.Errorf("FnF %s returned an incomplete response", action)
}
func token(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
func pageLimit(n int32) *int32 {
	if n == 0 {
		n = 20
	}
	return &n
}
func pageInfo(t *string) *PageInfo {
	s := tea.StringValue(t)
	return &PageInfo{NextToken: s, HasMore: s != ""}
}
