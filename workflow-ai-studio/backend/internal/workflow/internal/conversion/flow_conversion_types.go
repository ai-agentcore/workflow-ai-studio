package conversion

// DSLSource 定义 DSL 的来源
type DSLSource struct {
	Provider string `json:"provider" validate:"required"` // DSL 提供商：dify, n8n, zapier 等
	Content  string `json:"content" validate:"required"`
	Encoding string `json:"encoding,omitempty"` // 内容编码方式：""(原始字符串)、"base64"、"base64+gzip"
}

// ConversionOptions 定义转换选项
type ConversionOptions struct {
	CompatibilityCheck *bool   `json:"compatibilityCheck,omitempty"` // 是否启用兼容性检查，默认 true
	FlowName           *string `json:"flowName,omitempty"`           // 覆盖 Dify DSL 中提取的流程名称（同步写入 definition 的顶层 Name 字段）

	VpcEndpointName *string           `json:"vpcEndpointName,omitempty"` // VPC 访问端点名称（全局），指定后覆盖所有模型节点的 vpcAccessEndpoint（优先级低于 VpcEndpoints 映射）
	VpcEndpoints    map[string]string `json:"vpcEndpoints,omitempty"`    // VPC 访问端点映射（按节点名称），key 为节点名称（stateName），value 为该节点使用的 VPC 端点名称（优先级高于 VpcEndpointName）
}

// ConvertFlowDSLInput 定义工作流 DSL 转换请求（支持多种 DSL 提供商）
type ConvertFlowDSLInput struct {
	DSLSource DSLSource         `json:"dslSource" validate:"required"`
	Options   ConversionOptions `json:"options,omitempty"`
}

// ConvertFlowDSLData 定义工作流 DSL 转换的业务数据
type ConvertFlowDSLData struct {
	Flow                 *ConvertedFlow        `json:"flow"`
	ConversionPlan       *ConversionPlan       `json:"conversionPlan,omitempty"`
	ToolsetInstallations []ToolsetInstallation `json:"toolsetInstallations,omitempty"`
	PluginErrors         []PluginError         `json:"pluginErrors,omitempty"`
}

// ConvertFlowDSLResult 定义工作流 DSL 转换的标准响应格式
type ConvertFlowDSLResult struct {
	Code      string              `json:"code"`
	RequestID string              `json:"requestId"`
	Data      *ConvertFlowDSLData `json:"data"`
}

// ConvertedFlow 定义转换后的 Flow 配置（匹配 CreateFlowInput 结构）
type ConvertedFlow struct {
	FlowName                 string                    `json:"flowName"`
	Description              *string                   `json:"description,omitempty"`
	Definition               string                    `json:"definition"`
	EnvironmentConfiguration *EnvironmentConfiguration `json:"environmentConfiguration,omitempty"`
	ExternalStorageLocation  *string                   `json:"externalStorageLocation,omitempty"`
	TracingConfiguration     *TracingConfiguration     `json:"tracingConfiguration,omitempty"`
	LoggingConfiguration     *LoggingConfiguration     `json:"loggingConfiguration,omitempty"`
	// Conversion metadata only; the SDK does not persist or manage tags.
	Tags []string `json:"tags,omitempty"`
}

// ConversionPlan 定义兼容性检查和转换计划
type ConversionPlan struct {
	Summary         ConversionSummary `json:"summary"`
	Issues          []NodeIssue       `json:"issues"`
	Recommendations []string          `json:"recommendations,omitempty"`
}

// ConversionSummary 定义转换摘要
type ConversionSummary struct {
	TotalNodes          int `json:"totalNodes"`
	CompatibleNodes     int `json:"compatibleNodes"`
	NodesNeedConfig     int `json:"nodesNeedConfig"`
	NodesNeedConversion int `json:"nodesNeedConversion"`
	UnsupportedNodes    int `json:"unsupportedNodes"`
}

// NodeIssue 定义节点兼容性问题
type NodeIssue struct {
	NodeID      string                 `json:"nodeId"`
	NodeType    string                 `json:"nodeType"`
	NodeTitle   string                 `json:"nodeTitle"`
	Level       string                 `json:"level"` // "compatible", "needs_config", "needs_conversion", "not_supported"
	IssueType   string                 `json:"issueType"`
	Description string                 `json:"description"`
	Suggestion  string                 `json:"suggestion"`
	Details     map[string]interface{} `json:"details,omitempty"`
}

// ToolsetInstallation 定义需要安装的 Toolset 配置
type ToolsetInstallation struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Spec        map[string]interface{} `json:"spec"`
}

// PluginError 定义插件相关的错误
type PluginError struct {
	NodeID       string `json:"nodeId,omitempty"`
	ProviderName string `json:"providerName"`
	ToolName     string `json:"toolName,omitempty"`
	Reason       string `json:"reason"`
}
