// Package flowapi describes the FnF management fields and actions used by
// the workflow package that the public FnF v3.0.1 client does not model.
package flowapi

import sdk "github.com/alibabacloud-go/fnf-20190315/v3/client"

type LoggingConfiguration struct {
	Destinations []*LogDestination `json:"Destinations,omitempty"`
}

type LogDestination struct {
	SLSLogDestination *SLSLogDestination `json:"SLSLogDestination,omitempty"`
}

type SLSLogDestination struct {
	Project  *string `json:"Project,omitempty"`
	LogStore *string `json:"LogStore,omitempty"`
}

type TracingConfiguration struct {
	Enabled *bool `json:"Enabled,omitempty"`
}

type CreateFlowRequest struct {
	sdk.CreateFlowRequest
	LoggingConfiguration *LoggingConfiguration `json:"LoggingConfiguration,omitempty"`
	TracingConfiguration *TracingConfiguration `json:"TracingConfiguration,omitempty"`
}

type UpdateFlowRequest struct {
	sdk.UpdateFlowRequest
	ExternalStorageLocation *string               `json:"ExternalStorageLocation,omitempty"`
	LoggingConfiguration    *LoggingConfiguration `json:"LoggingConfiguration,omitempty"`
	TracingConfiguration    *TracingConfiguration `json:"TracingConfiguration,omitempty"`
}

type UpdateFlowDraftRequest struct {
	Name        *string                           `json:"Name,omitempty"`
	Definition  *string                           `json:"Definition,omitempty"`
	Description *string                           `json:"Description,omitempty"`
	RoleArn     *string                           `json:"RoleArn,omitempty"`
	Environment *sdk.UpdateFlowRequestEnvironment `json:"Environment,omitempty"`
}

type DescribeFlowDraftRequest struct {
	Name *string `json:"Name,omitempty"`
}

type ChangeResourceGroupRequest struct {
	ResourceId         *string `json:"ResourceId,omitempty"`
	NewResourceGroupId *string `json:"NewResourceGroupId,omitempty"`
}

// Response is the envelope returned by OpenAPI CallApi.
type Response[T any] struct {
	Body *T `json:"body"`
}

type CreateFlowResponseBody struct {
	sdk.CreateFlowResponseBody
	ExternalStorageLocation *string
	LoggingConfiguration    *LoggingConfiguration
	TracingConfiguration    *TracingConfiguration
}

type UpdateFlowResponseBody struct {
	sdk.UpdateFlowResponseBody
	LoggingConfiguration *LoggingConfiguration
	TracingConfiguration *TracingConfiguration
}

type DescribeFlowResponseBody struct {
	sdk.DescribeFlowResponseBody
	ExternalStorageLocation *string
	LoggingConfiguration    *LoggingConfiguration
	TracingConfiguration    *TracingConfiguration
}

// Both draft actions return the flow definition and its environment. Only
// DescribeFlowDraft exposes ExecutionMode to callers.
type FlowDraft struct {
	sdk.DescribeFlowResponseBody
	ExternalStorageLocation *string
}

type ListedFlow struct {
	sdk.ListFlowsResponseBodyFlows
	ExternalStorageLocation *string
	TracingConfiguration    *TracingConfiguration
}

type ListFlowsResponseBody struct {
	RequestId *string
	NextToken *string
	Flows     []*ListedFlow
}

type ChangeResourceGroupResponseBody struct {
	RequestId *string
}
