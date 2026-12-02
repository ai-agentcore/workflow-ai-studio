package fnf

import (
	"context"
	"fmt"
	"net/http"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	fnf20190315 "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/utils"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

// FnFClient represents the FunctionFlow client interface.
// All operations are synchronous, matching FnF's metadata-oriented API design.
type FnFClient interface {
	// Flow CRUD
	CreateFlow(ctx context.Context, req *flowapi.CreateFlowRequest) (*flowapi.Response[flowapi.CreateFlowResponseBody], error)
	UpdateFlow(ctx context.Context, req *flowapi.UpdateFlowRequest) (*flowapi.Response[flowapi.UpdateFlowResponseBody], error)
	DescribeFlow(ctx context.Context, req *fnf20190315.DescribeFlowRequest) (*flowapi.Response[flowapi.DescribeFlowResponseBody], error)
	ListFlows(ctx context.Context, req *fnf20190315.ListFlowsRequest) (*flowapi.Response[flowapi.ListFlowsResponseBody], error)
	DeleteFlow(ctx context.Context, req *fnf20190315.DeleteFlowRequest) (*fnf20190315.DeleteFlowResponse, error)

	// Flow Draft
	UpdateFlowDraft(ctx context.Context, req *flowapi.UpdateFlowDraftRequest) (*flowapi.Response[flowapi.FlowDraft], error)
	DescribeFlowDraft(ctx context.Context, req *flowapi.DescribeFlowDraftRequest) (*flowapi.Response[flowapi.FlowDraft], error)

	// Resource Group
	ChangeResourceGroup(ctx context.Context, req *flowapi.ChangeResourceGroupRequest) (*flowapi.Response[flowapi.ChangeResourceGroupResponseBody], error)

	// Flow Version
	PublishFlowVersion(ctx context.Context, req *fnf20190315.PublishFlowVersionRequest) (*fnf20190315.PublishFlowVersionResponse, error)
	ListFlowVersions(ctx context.Context, req *fnf20190315.ListFlowVersionsRequest) (*fnf20190315.ListFlowVersionsResponse, error)
	DeleteFlowVersion(ctx context.Context, req *fnf20190315.DeleteFlowVersionRequest) (*fnf20190315.DeleteFlowVersionResponse, error)

	// Flow Alias (mapped to FlowEndpoint in funagent)
	CreateFlowAlias(ctx context.Context, req *fnf20190315.CreateFlowAliasRequest) (*fnf20190315.CreateFlowAliasResponse, error)
	UpdateFlowAlias(ctx context.Context, req *fnf20190315.UpdateFlowAliasRequest) (*fnf20190315.UpdateFlowAliasResponse, error)
	DescribeFlowAlias(ctx context.Context, req *fnf20190315.DescribeFlowAliasRequest) (*fnf20190315.DescribeFlowAliasResponse, error)
	ListFlowAliases(ctx context.Context, req *fnf20190315.ListFlowAliasesRequest) (*fnf20190315.ListFlowAliasesResponse, error)
	DeleteFlowAlias(ctx context.Context, req *fnf20190315.DeleteFlowAliasRequest) (*fnf20190315.DeleteFlowAliasResponse, error)
}

// FnFConfig holds the configuration for creating a FnF client.
type FnFConfig struct {
	Endpoint        string
	Protocol        string
	HTTPClient      *http.Client
	Region          string
	AccessKeyID     string
	AccessKeySecret string
	SecurityToken   string
	TenantID        string
	IsDevEnv        bool
	IsPreEnv        bool
}

// FnFClientImpl is the production implementation of FnFClient.
type FnFClientImpl struct {
	httpClient  *http.Client
	client      *fnf20190315.Client
	config      *FnFConfig
	retryConfig *utils.RetryConfig
	logger      zlogger.Logger
}

func buildEndpoint(cfg *FnFConfig) string {
	if cfg.Endpoint != "" {
		return cfg.Endpoint
	}
	if cfg.IsDevEnv {
		return "cn-hangzhou-staging.fnf.aliyuncs.com"
	}
	if cfg.IsPreEnv {
		return fmt.Sprintf("%s-staging.fnf.aliyuncs.com", cfg.Region)
	}
	return fmt.Sprintf("%s-internal.fnf.aliyuncs.com", cfg.Region)
}

// NewFnFClient creates a new FnF client with the given configuration.
func NewFnFClient(cfg *FnFConfig, logger zlogger.Logger) (FnFClient, error) {
	if cfg == nil {
		return nil, fmt.Errorf("missing required FnF configuration")
	}
	if cfg.Region == "" || cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		return nil, fmt.Errorf("missing required FnF configuration: region, accessKeyID, accessKeySecret")
	}

	openapiCfg := &openapi.Config{
		AccessKeyId:     tea.String(cfg.AccessKeyID),
		AccessKeySecret: tea.String(cfg.AccessKeySecret),
		RegionId:        tea.String(cfg.Region),
		Endpoint:        tea.String(buildEndpoint(cfg)),
		Protocol:        tea.String("https"),
	}
	if cfg.Protocol != "" {
		openapiCfg.Protocol = tea.String(cfg.Protocol)
	}
	if cfg.SecurityToken != "" {
		openapiCfg.SecurityToken = tea.String(cfg.SecurityToken)
	}

	client, err := fnf20190315.NewClient(openapiCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create FnF client: %w", err)
	}

	return &FnFClientImpl{
		client:      client,
		httpClient:  cfg.HTTPClient,
		config:      cfg,
		retryConfig: utils.DefaultRetryConfig(),
		logger:      logger,
	}, nil
}

// CreateFnFClientWithCredentials creates a FnF client using host-supplied credentials.
func CreateFnFClientWithCredentials(region, accessKeyID, accessKeySecret, securityToken, tenantID string, isDevEnv bool, isPreEnv bool) (FnFClient, error) {
	if region == "" || accessKeyID == "" || accessKeySecret == "" {
		return nil, fmt.Errorf("missing required credential parameters: region, accessKeyID, accessKeySecret are all required")
	}

	cfg := &FnFConfig{
		Region:          region,
		AccessKeyID:     accessKeyID,
		AccessKeySecret: accessKeySecret,
		SecurityToken:   securityToken,
		TenantID:        tenantID,
		IsDevEnv:        isDevEnv,
		IsPreEnv:        isPreEnv,
	}

	return NewFnFClient(cfg, zlogger.Global())
}

// GetConfig returns the FnF configuration.
func (c *FnFClientImpl) GetConfig() *FnFConfig {
	return c.config
}

// GetRawClient returns the underlying FnF client.
func (c *FnFClientImpl) GetRawClient() *fnf20190315.Client {
	return c.client
}

// --- Flow CRUD ---

func (c *FnFClientImpl) CreateFlow(ctx context.Context, req *flowapi.CreateFlowRequest) (result *flowapi.Response[flowapi.CreateFlowResponseBody], err error) {
	flowName := tea.StringValue(req.Name)
	_, finishSpan := startFnFSpan(ctx, "CreateFlow", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Creating FnF flow")

	err = runOnce(ctx, func() error {
		res, opErr := flowapi.Post[flowapi.CreateFlowResponseBody](c.clientForContext(ctx), "CreateFlow", req)
		if opErr != nil {
			return fmt.Errorf("failed to create flow: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("CreateFlow(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Successfully created FnF flow")
	return result, nil
}

func (c *FnFClientImpl) UpdateFlow(ctx context.Context, req *flowapi.UpdateFlowRequest) (result *flowapi.Response[flowapi.UpdateFlowResponseBody], err error) {
	flowName := tea.StringValue(req.Name)
	_, finishSpan := startFnFSpan(ctx, "UpdateFlow", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Updating FnF flow")

	err = runOnce(ctx, func() error {
		res, opErr := flowapi.Post[flowapi.UpdateFlowResponseBody](c.clientForContext(ctx), "UpdateFlow", req)
		if opErr != nil {
			return fmt.Errorf("failed to update flow: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("UpdateFlow(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Successfully updated FnF flow")
	return result, nil
}

func (c *FnFClientImpl) DescribeFlow(ctx context.Context, req *fnf20190315.DescribeFlowRequest) (result *flowapi.Response[flowapi.DescribeFlowResponseBody], err error) {
	flowName := tea.StringValue(req.Name)
	_, finishSpan := startFnFSpan(ctx, "DescribeFlow", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()

	err = utils.RetryableOperationContext(ctx, func() error {
		res, opErr := flowapi.Get[flowapi.DescribeFlowResponseBody](c.clientForContext(ctx), "DescribeFlow", req)
		if opErr != nil {
			return fmt.Errorf("failed to describe flow: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("DescribeFlow(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *FnFClientImpl) ListFlows(ctx context.Context, req *fnf20190315.ListFlowsRequest) (result *flowapi.Response[flowapi.ListFlowsResponseBody], err error) {
	_, finishSpan := startFnFSpan(ctx, "ListFlows", "")
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()

	err = utils.RetryableOperationContext(ctx, func() error {
		res, opErr := flowapi.Get[flowapi.ListFlowsResponseBody](c.clientForContext(ctx), "ListFlows", req)
		if opErr != nil {
			return fmt.Errorf("failed to list flows: %w", opErr)
		}
		result = res
		return nil
	}, "ListFlows", c.retryConfig)

	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *FnFClientImpl) DeleteFlow(ctx context.Context, req *fnf20190315.DeleteFlowRequest) (result *fnf20190315.DeleteFlowResponse, err error) {
	flowName := tea.StringValue(req.Name)
	_, finishSpan := startFnFSpan(ctx, "DeleteFlow", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Deleting FnF flow")

	err = runOnce(ctx, func() error {
		res, opErr := c.clientForContext(ctx).DeleteFlow(req)
		if opErr != nil {
			return fmt.Errorf("failed to delete flow: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("DeleteFlow(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Successfully deleted FnF flow")
	return result, nil
}

// --- Flow Draft ---

func (c *FnFClientImpl) UpdateFlowDraft(ctx context.Context, req *flowapi.UpdateFlowDraftRequest) (result *flowapi.Response[flowapi.FlowDraft], err error) {
	flowName := tea.StringValue(req.Name)
	_, finishSpan := startFnFSpan(ctx, "UpdateFlowDraft", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Updating FnF flow draft")

	err = runOnce(ctx, func() error {
		res, opErr := flowapi.Post[flowapi.FlowDraft](c.clientForContext(ctx), "UpdateFlowDraft", req)
		if opErr != nil {
			return fmt.Errorf("failed to update flow draft: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("UpdateFlowDraft(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Successfully updated FnF flow draft")
	return result, nil
}

func (c *FnFClientImpl) DescribeFlowDraft(ctx context.Context, req *flowapi.DescribeFlowDraftRequest) (result *flowapi.Response[flowapi.FlowDraft], err error) {
	flowName := tea.StringValue(req.Name)
	_, finishSpan := startFnFSpan(ctx, "DescribeFlowDraft", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Describing FnF flow draft")

	err = utils.RetryableOperationContext(ctx, func() error {
		res, opErr := flowapi.Get[flowapi.FlowDraft](c.clientForContext(ctx), "DescribeFlowDraft", req)
		if opErr != nil {
			return fmt.Errorf("failed to describe flow draft: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("DescribeFlowDraft(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	return result, nil
}

// --- Flow Version ---

func (c *FnFClientImpl) PublishFlowVersion(ctx context.Context, req *fnf20190315.PublishFlowVersionRequest) (result *fnf20190315.PublishFlowVersionResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "PublishFlowVersion", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Msg("Publishing FnF flow version")

	err = runOnce(ctx, func() error {
		res, opErr := c.clientForContext(ctx).PublishFlowVersion(req)
		if opErr != nil {
			return fmt.Errorf("failed to publish flow version: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("PublishFlowVersion(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	version := tea.StringValue(result.Body.Version)
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("version", version).Msg("Successfully published FnF flow version")
	return result, nil
}

func (c *FnFClientImpl) ListFlowVersions(ctx context.Context, req *fnf20190315.ListFlowVersionsRequest) (result *fnf20190315.ListFlowVersionsResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "ListFlowVersions", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()

	err = utils.RetryableOperationContext(ctx, func() error {
		res, opErr := c.clientForContext(ctx).ListFlowVersions(req)
		if opErr != nil {
			return fmt.Errorf("failed to list flow versions: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("ListFlowVersions(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *FnFClientImpl) DeleteFlowVersion(ctx context.Context, req *fnf20190315.DeleteFlowVersionRequest) (result *fnf20190315.DeleteFlowVersionResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "DeleteFlowVersion", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	version := tea.StringValue(req.FlowVersion)
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("version", version).Msg("Deleting FnF flow version")

	err = runOnce(ctx, func() error {
		res, opErr := c.clientForContext(ctx).DeleteFlowVersion(req)
		if opErr != nil {
			return fmt.Errorf("failed to delete flow version: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("DeleteFlowVersion(%s, %s)", flowName, version), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("version", version).Msg("Successfully deleted FnF flow version")
	return result, nil
}

// --- Flow Alias ---

func (c *FnFClientImpl) CreateFlowAlias(ctx context.Context, req *fnf20190315.CreateFlowAliasRequest) (result *fnf20190315.CreateFlowAliasResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "CreateFlowAlias", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	aliasName := tea.StringValue(req.Name)
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("aliasName", aliasName).Msg("Creating FnF flow alias")

	err = runOnce(ctx, func() error {
		res, opErr := c.clientForContext(ctx).CreateFlowAlias(req)
		if opErr != nil {
			return fmt.Errorf("failed to create flow alias: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("CreateFlowAlias(%s, %s)", flowName, aliasName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("aliasName", aliasName).Msg("Successfully created FnF flow alias")
	return result, nil
}

func (c *FnFClientImpl) UpdateFlowAlias(ctx context.Context, req *fnf20190315.UpdateFlowAliasRequest) (result *fnf20190315.UpdateFlowAliasResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "UpdateFlowAlias", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	aliasName := tea.StringValue(req.Name)
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("aliasName", aliasName).Msg("Updating FnF flow alias")

	err = runOnce(ctx, func() error {
		res, opErr := c.clientForContext(ctx).UpdateFlowAlias(req)
		if opErr != nil {
			return fmt.Errorf("failed to update flow alias: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("UpdateFlowAlias(%s, %s)", flowName, aliasName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("aliasName", aliasName).Msg("Successfully updated FnF flow alias")
	return result, nil
}

func (c *FnFClientImpl) DescribeFlowAlias(ctx context.Context, req *fnf20190315.DescribeFlowAliasRequest) (result *fnf20190315.DescribeFlowAliasResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "DescribeFlowAlias", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	aliasName := tea.StringValue(req.Name)

	err = utils.RetryableOperationContext(ctx, func() error {
		res, opErr := c.clientForContext(ctx).DescribeFlowAlias(req)
		if opErr != nil {
			return fmt.Errorf("failed to describe flow alias: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("DescribeFlowAlias(%s, %s)", flowName, aliasName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *FnFClientImpl) ListFlowAliases(ctx context.Context, req *fnf20190315.ListFlowAliasesRequest) (result *fnf20190315.ListFlowAliasesResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "ListFlowAliases", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()

	err = utils.RetryableOperationContext(ctx, func() error {
		res, opErr := c.clientForContext(ctx).ListFlowAliases(req)
		if opErr != nil {
			return fmt.Errorf("failed to list flow aliases: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("ListFlowAliases(%s)", flowName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *FnFClientImpl) DeleteFlowAlias(ctx context.Context, req *fnf20190315.DeleteFlowAliasRequest) (result *fnf20190315.DeleteFlowAliasResponse, err error) {
	flowName := tea.StringValue(req.FlowName)
	_, finishSpan := startFnFSpan(ctx, "DeleteFlowAlias", flowName)
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	aliasName := tea.StringValue(req.Name)
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("aliasName", aliasName).Msg("Deleting FnF flow alias")

	err = runOnce(ctx, func() error {
		res, opErr := c.clientForContext(ctx).DeleteFlowAlias(req)
		if opErr != nil {
			return fmt.Errorf("failed to delete flow alias: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("DeleteFlowAlias(%s, %s)", flowName, aliasName), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("flowName", flowName).Str("aliasName", aliasName).Msg("Successfully deleted FnF flow alias")
	return result, nil
}

func (c *FnFClientImpl) ChangeResourceGroup(ctx context.Context, req *flowapi.ChangeResourceGroupRequest) (result *flowapi.Response[flowapi.ChangeResourceGroupResponseBody], err error) {
	resourceID := tea.StringValue(req.ResourceId)
	_, finishSpan := startFnFSpan(ctx, "ChangeResourceGroup", "")
	defer func() {
		var rid string
		if result != nil && result.Body != nil && result.Body.RequestId != nil {
			rid = tea.StringValue(result.Body.RequestId)
		}
		finishSpan(rid, err)
	}()
	newRGID := tea.StringValue(req.NewResourceGroupId)
	c.logger.Info().Ctx(ctx).Str("resourceId", resourceID).Str("newResourceGroupId", newRGID).Msg("Changing FnF flow resource group")

	err = runOnce(ctx, func() error {
		res, opErr := flowapi.Post[flowapi.ChangeResourceGroupResponseBody](c.clientForContext(ctx), "ChangeResourceGroup", req)
		if opErr != nil {
			return fmt.Errorf("failed to change resource group: %w", opErr)
		}
		result = res
		return nil
	}, fmt.Sprintf("ChangeResourceGroup(%s, %s)", resourceID, newRGID), c.retryConfig)

	if err != nil {
		return nil, err
	}
	c.logger.Info().Ctx(ctx).Str("resourceId", resourceID).Str("newResourceGroupId", newRGID).Msg("Successfully changed FnF flow resource group")
	return result, nil
}

// Write operations are not automatically retried: a timeout may follow a successful mutation.
func runOnce(ctx context.Context, op func() error, _ string, _ *utils.RetryConfig) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return op()
}
