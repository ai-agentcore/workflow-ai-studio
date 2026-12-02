package conversion

import (
	"context"
	"encoding/json"
	"fmt"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fc"
	ferrors "example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/util/errors"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

// dslConverterFCClient 定义 DSL 转换器 FC 客户端接口（内部使用）
type dslConverterFCClient interface {
	// convertDifyDSL 调用 FC 函数将 Dify DSL 转换为 AIStudio DSL 和 Flow Definition
	convertDifyDSL(ctx context.Context, req *fcConvertRequest) (*fcConvertResponse, error)
}

// fcConvertRequest 定义 FC 转换请求
type fcConvertRequest struct {
	DifyDSLBase64      string            `json:"difyDslBase64"`
	Compressed         bool              `json:"compressed"`
	CompatibilityCheck bool              `json:"compatibilityCheck"`
	VpcEndpointName    string            `json:"vpcEndpoint,omitempty"`
	VpcEndpoints       map[string]string `json:"vpcEndpoints,omitempty"`
}

// fcEnvVar 是 FC 函数返回的单个环境变量结构，与 Dify DSL 保持一致
type fcEnvVar struct {
	Key         string `json:"key"`
	Value       string `json:"value"`
	Description string `json:"description"`
}

// fcConvertResponse 定义 FC 转换响应
type fcConvertResponse struct {
	AIStudioDSL          map[string]interface{} `json:"aiStudioDsl,omitempty"` // 可选：当 includeAiStudioDsl=false 时不返回
	FlowDefinition       string                 `json:"flowDefinition"`
	FlowName             string                 `json:"flowName"`                 // converter_wrapper.js 直接返回
	FlowDescription      *string                `json:"flowDescription"`          // 直接从 Dify DSL app.description 提取
	FlowMode             *string                `json:"flowMode"`                 // 直接从 Dify DSL app.mode 提取
	FlowEnvironmentVars  []fcEnvVar             `json:"flowEnvironmentVariables"` // 直接从 Dify DSL workflow.environment_variables 提取
	ConversionError      string                 `json:"conversionError"`
	ConversionDurationMs int                    `json:"conversionDurationMs"`
	ToolsetInstallations []ToolsetInstallation  `json:"toolsetInstallations"`
	PluginErrors         []PluginError          `json:"pluginErrors"`
	ConversionPlan       *ConversionPlan        `json:"conversionPlan"`
}

// fcFunctionResponse 是 FC 函数的外层响应包装结构
// FC server.py 的 build_success_response / build_error_response 固定使用此格式
type fcFunctionResponse struct {
	Success    bool               `json:"success"`
	ErrorMsg   string             `json:"errorMsg"`
	ErrorStack string             `json:"errorStack"`
	ErrorType  string             `json:"errorType,omitempty"` // 错误类型：client_error / encoding_error / validation_error（400）, server_error（500）
	Data       *fcConvertResponse `json:"data"`
}

// dslConverterFCClientImpl implements dslConverterFCClient
type dslConverterFCClientImpl struct {
	invoker      fc.SystemFunctionInvoker
	functionName string
	logger       zlogger.Logger
}

// newDSLConverterFCClient 创建新的 DSL 转换器 FC 客户端
func newDSLConverterFCClient(invoker fc.SystemFunctionInvoker, functionName string, logger zlogger.Logger) (dslConverterFCClient, error) {
	if invoker == nil {
		return nil, fmt.Errorf("invoker is required")
	}
	if functionName == "" {
		return nil, fmt.Errorf("functionName is required")
	}

	return &dslConverterFCClientImpl{
		invoker:      invoker,
		functionName: functionName,
		logger:       logger,
	}, nil
}

// convertDifyDSL 调用 FC 函数进行 Dify DSL 转换
func (c *dslConverterFCClientImpl) convertDifyDSL(ctx context.Context, req *fcConvertRequest) (*fcConvertResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.logger.Info().
		Str("functionName", c.functionName).
		Bool("compressed", req.Compressed).
		Bool("compatibilityCheck", req.CompatibilityCheck).
		Msg("Invoking FC DSL converter function")

	// FC server.py handler 期望格式：{"function": "convert", "params": {...}}
	fcParams := map[string]interface{}{
		"difyDslBase64":      req.DifyDSLBase64,
		"compressed":         req.Compressed,
		"compatibilityCheck": req.CompatibilityCheck,
		"includeAiStudioDsl": false, // 只需要 flowDefinition，不需要中间的 aiStudioDsl
	}
	if req.VpcEndpointName != "" {
		fcParams["vpcEndpoint"] = req.VpcEndpointName
	}
	if len(req.VpcEndpoints) > 0 {
		fcParams["vpcEndpoints"] = req.VpcEndpoints
	}

	payload := map[string]interface{}{
		"function": "convert",
		"params":   fcParams,
	}

	// 使用 SystemFunctionInvoker 的同步调用方法
	responseBody, err := c.invoker.InvokeFunctionSync(ctx, c.functionName, payload)
	if err != nil {
		// Preserve the cause for SDK callers (errors.Is/As and FC request diagnostics).
		c.logger.Error().
			Err(err).
			Str("functionName", c.functionName).
			Msg("Failed to invoke DSL converter function")
		return nil, fmt.Errorf("DSL converter service invocation failed: %w", err)
	}

	c.logger.Debug().
		Int("responseSize", len(responseBody)).
		Msg("FC response received")

	// FC 响应格式：{"success": bool, "errorMsg": "...", "data": {...}}
	var fcResp fcFunctionResponse
	if err := json.Unmarshal(responseBody, &fcResp); err != nil {
		c.logger.Error().
			Err(err).
			Str("responseBodyPreview", truncateString(string(responseBody), 200)).
			Msg("Failed to parse DSL converter response")
		return nil, fmt.Errorf("DSL converter returned invalid response format: %w", err)
	}

	if !fcResp.Success {
		// FC 函数内部错误（如 Python traceback、DSL 解析错误等），完整错误记录到日志供运维调试
		c.logger.Error().
			Str("errorMsg", fcResp.ErrorMsg).
			Str("errorStack", fcResp.ErrorStack).
			Str("errorType", fcResp.ErrorType).
			Str("functionName", c.functionName).
			Msg("DSL converter function returned error (full details logged for ops)")

		// 根据错误类型返回相应的 AppError
		switch fcResp.ErrorType {
		case "client_error":
			// 客户端错误：DSL 格式错误、编码错误等（返回 400）
			return nil, ferrors.ErrorCodeInvalidDSLFormat.ToAppError(fcResp.ErrorMsg)
		case "encoding_error":
			// 编码错误：base64 解码失败、gzip 解压失败等（返回 400）
			return nil, ferrors.ErrorCodeInvalidDSLEncoding.ToAppError(fcResp.ErrorMsg)
		case "validation_error":
			// 验证错误：DSL 结构不符合规范（返回 400）
			return nil, ferrors.ErrorCodeDSLConversionError.ToAppError(fcResp.ErrorMsg)
		default:
			// 服务端错误：未知错误类型或转换器内部错误（返回 500）
			return nil, fmt.Errorf("DSL conversion failed: %s", fcResp.ErrorMsg)
		}
	}

	if fcResp.Data == nil {
		c.logger.Error().Msg("DSL converter returned empty data")
		return nil, fmt.Errorf("DSL converter returned empty result")
	}

	c.logger.Info().
		Str("functionName", c.functionName).
		Int("toolsetCount", len(fcResp.Data.ToolsetInstallations)).
		Int("pluginErrorCount", len(fcResp.Data.PluginErrors)).
		Msg("Successfully received FC DSL converter response")

	return fcResp.Data, nil
}

// truncateString 截断字符串到指定字符数（而非字节数），用于日志记录。
// 使用 rune 遍历确保不会在 UTF-8 多字节字符中间截断（避免乱码）。
func truncateString(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "... (truncated)"
}
