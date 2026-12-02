package conversion

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fc"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/policy"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/util/errors"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

// defaultFlowName is the fallback name used when FC does not return a flowName.
const defaultFlowName = "dify-flow"

// conversionServiceImpl implements ConversionService.
type conversionServiceImpl struct {
	fcClient dslConverterFCClient
	logger   zlogger.Logger
}

// disabledConversionService is a placeholder when DSL conversion cannot be initialized.
// It allows the control plane to start normally; ConvertFlowDSL returns a clear error.
type disabledConversionService struct{}

func NewDisabledConversionService() ConversionService {
	return &disabledConversionService{}
}

func (s *disabledConversionService) ConvertFlowDSL(_ context.Context, _ *ConvertFlowDSLInput) (*ConvertFlowDSLData, error) {
	return nil, errors.NewServiceUnavailableError("DSL conversion feature is not available")
}

// NewConversionService 创建新的转换服务（用于测试）
func NewConversionService(
	fcClient dslConverterFCClient,
) (ConversionService, error) {
	return &conversionServiceImpl{
		fcClient: fcClient,
		logger:   zlogger.Global(),
	}, nil
}

// NewConversionServiceWithInvoker 使用 SystemFunctionInvoker 创建转换服务（生产环境使用）
func NewConversionServiceWithInvoker(
	invoker fc.SystemFunctionInvoker,
	functionName string,
	logger zlogger.Logger,
) (ConversionService, error) {
	// 创建 FC 客户端
	fcClient, err := newDSLConverterFCClient(invoker, functionName, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create DSL converter FC client: %w", err)
	}

	return &conversionServiceImpl{
		fcClient: fcClient,
		logger:   logger,
	}, nil
}

// ConvertFlowDSL 将第三方工作流 DSL 转换为 CloudFlow 配置（支持多种 DSL 提供商）
func (s *conversionServiceImpl) ConvertFlowDSL(ctx context.Context, input *ConvertFlowDSLInput) (*ConvertFlowDSLData, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if input == nil {
		return nil, errors.NewValidationError("conversion input is required")
	}
	if len(input.DSLSource.Content) > policy.MaxDefinitionBytes {
		return nil, errors.NewValidationError("DSL content exceeds size limit")
	}
	s.logger.Info().
		Str("dslProvider", input.DSLSource.Provider).
		Str("dslEncoding", input.DSLSource.Encoding).
		Msg("Starting Flow DSL conversion")

	// 1. 处理 DSL 来源，将内容统一转为 base64 格式透传给 FC
	var dslBase64 string
	var compressed bool

	encoding := strings.ToLower(input.DSLSource.Encoding)
	switch encoding {
	case "", "none":
		// 无编码：内容必须为有效的 JSON object（Dify DSL 的顶层结构）
		var tempMap map[string]interface{}
		if err := json.Unmarshal([]byte(input.DSLSource.Content), &tempMap); err != nil {
			return nil, errors.NewValidationError(fmt.Sprintf("DSL content must be a valid JSON object: %v", err))
		}
		if tempMap == nil {
			return nil, errors.NewValidationError("DSL content must be a non-null JSON object")
		}
		dslBase64 = base64.StdEncoding.EncodeToString([]byte(input.DSLSource.Content))
		compressed = false

	case "base64":
		// base64 编码：直接透传给 FC
		dslBase64 = input.DSLSource.Content
		compressed = false
		if _, err := base64.StdEncoding.DecodeString(dslBase64); err != nil {
			return nil, errors.NewBadRequestError(fmt.Sprintf("invalid base64 DSL content: %v", err))
		}

	case "base64+gzip":
		// base64+gzip 编码：直接透传给 FC，由 FC 负责解压
		dslBase64 = input.DSLSource.Content
		compressed = true
		if _, err := base64.StdEncoding.DecodeString(dslBase64); err != nil {
			return nil, errors.NewBadRequestError(fmt.Sprintf("invalid base64+gzip DSL content: %v", err))
		}

	default:
		return nil, errors.NewBadRequestError(fmt.Sprintf("unsupported dslSource.encoding: %s (supported: \"\", \"base64\", \"base64+gzip\")", encoding))
	}

	// 2. 验证 provider 并调用对应的转换器
	provider := strings.ToLower(input.DSLSource.Provider)
	if provider != "dify" {
		return nil, errors.NewBadRequestError(fmt.Sprintf("unsupported DSL provider: %s (currently only 'dify' is supported)", provider))
	}

	// 3. 调用 FC 转换器（FC 负责解压和 DSL → AIStudio DSL 转换）
	compatibilityCheck := true // 默认启用
	if input.Options.CompatibilityCheck != nil {
		compatibilityCheck = *input.Options.CompatibilityCheck
	}

	fcReq := &fcConvertRequest{
		DifyDSLBase64:      dslBase64,
		Compressed:         compressed,
		CompatibilityCheck: compatibilityCheck,
	}
	if input.Options.VpcEndpointName != nil {
		fcReq.VpcEndpointName = *input.Options.VpcEndpointName
	}
	if len(input.Options.VpcEndpoints) > 0 {
		fcReq.VpcEndpoints = input.Options.VpcEndpoints
	}

	fcResp, err := s.fcClient.convertDifyDSL(ctx, fcReq)
	if err != nil {
		if stderrors.Is(err, context.Canceled) || stderrors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		// 完整错误已在 fcClient 层记录日志，这里只记录 provider 上下文
		s.logger.Error().
			Err(err).
			Str("provider", provider).
			Msg("DSL conversion service failed")
		// Keep converter validation codes and the underlying cause. Hosts decide
		// which diagnostic details to expose in their HTTP responses.
		var appErr *errors.AppError
		if stderrors.As(err, &appErr) {
			return nil, err
		}
		return nil, errors.NewServiceUnavailableError("DSL conversion service is temporarily unavailable, please try again later").Wrap(err)
	}

	// 4. 检查 Flow Definition 转换是否成功
	if fcResp == nil {
		return nil, errors.NewInternalServerError("converter returned an empty response")
	}
	if fcResp.FlowDefinition == "" {
		s.logger.Error().
			Str("conversionError", fcResp.ConversionError).
			Msg("FC did not return flow definition (full error logged for ops)")
		return nil, errors.NewInternalServerError(
			"Flow definition conversion failed, please verify your DSL format is valid",
		)
	}

	s.logger.Info().
		Int("definitionSize", len(fcResp.FlowDefinition)).
		Int("conversionDurationMs", fcResp.ConversionDurationMs).
		Msg("Flow definition received from FC")

	// Only override the flow name. Model configuration and compatibility issues
	// remain as returned by the converter; the caller supplies any missing values.
	definition := fcResp.FlowDefinition
	flowName := s.resolveFlowName(fcResp.FlowName)
	if input.Options.FlowName != nil && *input.Options.FlowName != "" {
		var postProcessErr error
		definition, flowName, postProcessErr = s.postProcessDefinition(definition, input.Options, flowName)
		if postProcessErr != nil {
			s.logger.Error().Err(postProcessErr).
				Msg("Failed to override flow name, falling back to original definition")
			definition = fcResp.FlowDefinition
		}
	}

	if err := policy.ValidateDefinition(definition); err != nil {
		return nil, errors.NewValidationError("invalid converted definition: " + err.Error()).Wrap(err)
	}

	// 构建返回结果
	flow := &ConvertedFlow{
		FlowName:                 flowName,
		Description:              fcResp.FlowDescription,
		Definition:               definition,
		EnvironmentConfiguration: buildEnvironmentConfiguration(fcResp.FlowEnvironmentVars),
		Tags:                     buildTags(fcResp.FlowMode),
	}

	// 返回结果（FC 响应类型已经是 control 包类型，无需转换）
	output := &ConvertFlowDSLData{
		Flow:                 flow,
		ConversionPlan:       fcResp.ConversionPlan,
		ToolsetInstallations: fcResp.ToolsetInstallations,
		PluginErrors:         fcResp.PluginErrors,
	}

	s.logger.Info().
		Str("provider", provider).
		Str("flowName", flow.FlowName).
		Int("toolsetCount", len(output.ToolsetInstallations)).
		Int("pluginErrorCount", len(output.PluginErrors)).
		Msg("Successfully converted Flow DSL to CloudFlow")

	return output, nil
}

// ---------------------------------------------------------------------------
// yaml.Node-based definition post-processing
// ---------------------------------------------------------------------------

// postProcessDefinition overrides only the top-level Name, preserving model
// fields and the remaining YAML structure.
func (s *conversionServiceImpl) postProcessDefinition(
	definition string,
	opts ConversionOptions,
	originalFlowName string,
) (string, string, error) {
	// 解析 definition 为 yaml.Node AST，保留原有结构。
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(definition), &doc); err != nil {
		return definition, originalFlowName, fmt.Errorf("failed to parse definition as YAML: %w", err)
	}

	// 若指定 flowName，替换顶层 Name 字段。
	finalFlowName := originalFlowName
	if opts.FlowName != nil && *opts.FlowName != "" {
		root := yamlDocRoot(&doc)
		if root != nil && root.Kind == yaml.MappingNode {
			yamlMapSetScalar(root, "Name", *opts.FlowName)
			finalFlowName = *opts.FlowName
		} else {
			s.logger.Warn().Msg("Failed to locate root mapping for flowName replacement")
		}
	}

	// 将修改后的 AST 序列化回字符串。
	result, err := yamlNodeToString(&doc)
	if err != nil {
		return definition, originalFlowName, fmt.Errorf("failed to serialize definition: %w", err)
	}

	return result, finalFlowName, nil
}

// resolveFlowName 将 FC 返回的 flowName 规范化：若为空则使用默认值并记录警告。
// 所有需要 defaulting 的地方统一调用此方法，避免重复逻辑。
func (s *conversionServiceImpl) resolveFlowName(rawFlowName string) string {
	if rawFlowName == "" {
		s.logger.Warn().Msg("FC did not return flowName, falling back to default")
		return defaultFlowName
	}
	return rawFlowName
}

// ---------------------------------------------------------------------------
// yaml.Node AST helpers
// ---------------------------------------------------------------------------

// yamlDocRoot returns the root mapping node from a document node.
func yamlDocRoot(doc *yaml.Node) *yaml.Node {
	if doc.Kind == yaml.DocumentNode && len(doc.Content) > 0 {
		return doc.Content[0]
	}
	if doc.Kind == yaml.MappingNode {
		return doc
	}
	return nil
}

// yamlMapSetScalar sets a scalar value for an existing key in a mapping node.
func yamlMapSetScalar(m *yaml.Node, key, value string) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1].Value = value
			m.Content[i+1].Tag = "!!str"
			m.Content[i+1].Style = 0
			return
		}
	}
}

// yamlNodeToString serializes a yaml.Node back to string with indent=2 (matching FnF definition convention).
func yamlNodeToString(doc *yaml.Node) (string, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return "", fmt.Errorf("failed to serialize YAML: %w", err)
	}
	if err := enc.Close(); err != nil {
		return "", fmt.Errorf("failed to close YAML encoder: %w", err)
	}
	return buf.String(), nil
}

// ---------------------------------------------------------------------------
// Utility functions
// ---------------------------------------------------------------------------

// buildEnvironmentConfiguration 从 FC 直接返回的环境变量列表构建配置对象。
func buildEnvironmentConfiguration(envVars []fcEnvVar) *EnvironmentConfiguration {
	if len(envVars) == 0 {
		return nil
	}
	variables := make([]EnvironmentVariable, 0, len(envVars))
	for _, v := range envVars {
		if v.Key != "" {
			variables = append(variables, EnvironmentVariable{
				Name:        v.Key,
				Value:       v.Value,
				Description: v.Description,
			})
		}
	}
	if len(variables) == 0 {
		return nil
	}
	return &EnvironmentConfiguration{Variables: variables}
}

// buildTags 根据 FC 直接返回的 mode 字段生成标签列表。
func buildTags(mode *string) []string {
	tags := []string{"source:dify"}
	if mode != nil && *mode != "" {
		tags = append(tags, fmt.Sprintf("mode:%s", *mode))
	}
	return tags
}
