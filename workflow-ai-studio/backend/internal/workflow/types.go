package workflow

import (
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/conversion"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/model"
)

type PageInfo = model.PageInfo
type EnvironmentVariable = model.EnvironmentVariable
type EnvironmentConfiguration = model.EnvironmentConfiguration
type TracingConfiguration = model.TracingConfiguration
type SLSLogDestination = model.SLSLogDestination
type LogDestination = model.LogDestination
type LoggingConfiguration = model.LoggingConfiguration
type CreateFlowInput = model.CreateFlowInput
type UpdateFlowInput = model.UpdateFlowInput
type UpdateFlowDraftInput = model.UpdateFlowDraftInput
type ListFlowsInput = model.ListFlowsInput
type PublishFlowVersionInput = model.PublishFlowVersionInput
type ListFlowVersionsInput = model.ListFlowVersionsInput
type CreateFlowEndpointInput = model.CreateFlowEndpointInput
type UpdateFlowEndpointInput = model.UpdateFlowEndpointInput
type ListFlowEndpointsInput = model.ListFlowEndpointsInput
type VersionWeight = model.VersionWeight
type FlowOutput = model.FlowOutput
type FlowVersionOutput = model.FlowVersionOutput
type FlowEndpointOutput = model.FlowEndpointOutput
type DSLSource = conversion.DSLSource
type ConversionOptions = conversion.ConversionOptions
type ConvertFlowDSLInput = conversion.ConvertFlowDSLInput
type ConvertFlowDSLData = conversion.ConvertFlowDSLData
type ConvertFlowDSLResult = conversion.ConvertFlowDSLResult
type ConvertedFlow = conversion.ConvertedFlow
type ConversionPlan = conversion.ConversionPlan
type ConversionSummary = conversion.ConversionSummary
type NodeIssue = conversion.NodeIssue
type ToolsetInstallation = conversion.ToolsetInstallation
type PluginError = conversion.PluginError
