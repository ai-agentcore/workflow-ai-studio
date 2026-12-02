package conversion

import "context"

// ConversionService 定义 DSL 转换服务接口
type ConversionService interface {
	// ConvertFlowDSL 将第三方工作流 DSL 转换为 CloudFlow 配置（支持多种 DSL 提供商）
	ConvertFlowDSL(ctx context.Context, input *ConvertFlowDSLInput) (*ConvertFlowDSLData, error)
}
