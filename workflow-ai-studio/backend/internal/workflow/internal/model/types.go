package model

type EnvironmentVariable struct {
	Name        string `json:"name" validate:"required"`
	Value       string `json:"value" validate:"required"`
	Description string `json:"description,omitempty"`
}

type EnvironmentConfiguration struct {
	// Empty variables explicitly clear the environment on a full draft save.
	Variables []EnvironmentVariable `json:"variables" validate:"dive"`
}

type TracingConfiguration struct {
	Enabled bool `json:"enabled"`
}

type SLSLogDestination struct {
	Project  string `json:"project" validate:"required"`
	LogStore string `json:"logStore" validate:"required"`
}

type LogDestination struct {
	SLSLogDestination *SLSLogDestination `json:"slsLogDestination,omitempty"`
}

type LoggingConfiguration struct {
	Destinations []LogDestination `json:"destinations" validate:"omitempty,dive"`
}

type CreateFlowInput struct {
	ResourceGroupID          *string                   `json:"resourceGroupId,omitempty"`
	FlowName                 string                    `json:"flowName" validate:"required,resource_name,max=128"`
	Description              *string                   `json:"description,omitempty" validate:"omitempty,max=1024"`
	Definition               string                    `json:"definition" validate:"required"`
	ExecutionRoleArn         *string                   `json:"executionRoleArn,omitempty"`
	EnvironmentConfiguration *EnvironmentConfiguration `json:"environmentConfiguration,omitempty"`
	ExternalStorageLocation  *string                   `json:"externalStorageLocation,omitempty"`
	TracingConfiguration     *TracingConfiguration     `json:"tracingConfiguration,omitempty"`
	LoggingConfiguration     *LoggingConfiguration     `json:"loggingConfiguration,omitempty"`
}

type UpdateFlowInput struct {
	Description              *string                   `json:"description,omitempty" validate:"omitempty,max=1024"`
	Definition               *string                   `json:"definition,omitempty"`
	ExecutionRoleArn         *string                   `json:"executionRoleArn,omitempty"`
	EnvironmentConfiguration *EnvironmentConfiguration `json:"environmentConfiguration,omitempty"`
	ExternalStorageLocation  *string                   `json:"externalStorageLocation,omitempty"`
	TracingConfiguration     *TracingConfiguration     `json:"tracingConfiguration,omitempty"`
	LoggingConfiguration     *LoggingConfiguration     `json:"loggingConfiguration,omitempty"`
}

// UpdateFlowDraftInput replaces the editable draft. All fields are required:
// empty strings and an empty Variables slice explicitly clear those values.
type UpdateFlowDraftInput struct {
	Definition               string                   `json:"definition"`
	Description              string                   `json:"description"`
	ExecutionRoleArn         string                   `json:"executionRoleArn"`
	EnvironmentConfiguration EnvironmentConfiguration `json:"environmentConfiguration"`
}

// Limit applies to the upstream FnF page before the FDL-AI filter. An empty
// result with NextToken is not the end of the list.
type ListFlowsInput struct {
	NextToken       string  `json:"nextToken,omitempty"`
	Limit           int32   `json:"limit,omitempty"`
	ResourceGroupID *string `json:"resourceGroupId,omitempty"`
}

type PageInfo struct {
	NextToken string `json:"nextToken,omitempty"`
	HasMore   bool   `json:"hasMore"`
}

type PublishFlowVersionInput struct {
	Description *string `json:"description,omitempty"`
}

type ListFlowVersionsInput struct {
	NextToken string `json:"nextToken,omitempty"`
	Limit     int32  `json:"limit,omitempty"`
}

type CreateFlowEndpointInput struct {
	FlowEndpointName     string          `json:"flowEndpointName" validate:"required,resource_name,max=128"`
	Description          *string         `json:"description,omitempty" validate:"omitempty,max=1024"`
	TargetVersion        *string         `json:"targetVersion,omitempty"`
	RoutingConfiguration []VersionWeight `json:"routingConfiguration,omitempty"`
}

type UpdateFlowEndpointInput struct {
	Description          *string         `json:"description,omitempty" validate:"omitempty,max=1024"`
	TargetVersion        *string         `json:"targetVersion,omitempty"`
	RoutingConfiguration []VersionWeight `json:"routingConfiguration,omitempty"`
}

type ListFlowEndpointsInput = ListFlowVersionsInput

type VersionWeight struct {
	Version string `json:"version"`
	Weight  int32  `json:"weight"`
}

type FlowOutput struct {
	Type                     string                    `json:"type"`
	ExecutionMode            string                    `json:"executionMode"`
	FlowID                   string                    `json:"flowId"`
	FlowName                 string                    `json:"flowName"`
	Description              string                    `json:"description,omitempty"`
	Definition               string                    `json:"definition,omitempty"`
	ExecutionRoleArn         string                    `json:"executionRoleArn,omitempty"`
	EnvironmentConfiguration *EnvironmentConfiguration `json:"environmentConfiguration,omitempty"`
	ExternalStorageLocation  string                    `json:"externalStorageLocation,omitempty"`
	ResourceGroupID          string                    `json:"resourceGroupId,omitempty"`
	TracingConfiguration     *TracingConfiguration     `json:"tracingConfiguration,omitempty"`
	LoggingConfiguration     *LoggingConfiguration     `json:"loggingConfiguration,omitempty"`
	CreatedAt                string                    `json:"createdAt"`
	LastUpdatedAt            string                    `json:"lastUpdatedAt"`
}

// FlowVersionOutput is a summary on list/publish. GetFlowVersion additionally
// supplies definition, role and environment from FnF DescribeFlow(version).
type FlowVersionOutput struct {
	FlowID                   string                    `json:"flowId"`
	FlowName                 string                    `json:"flowName,omitempty"`
	Version                  string                    `json:"flowVersion"`
	Description              string                    `json:"description,omitempty"`
	FlowDescription          *string                   `json:"flowDescription,omitempty"`
	CreatedAt                string                    `json:"createdAt"`
	ExecutionRoleArn         *string                   `json:"executionRoleArn,omitempty"`
	Definition               *string                   `json:"definition,omitempty"`
	EnvironmentConfiguration *EnvironmentConfiguration `json:"environmentConfiguration,omitempty"`
	LoggingConfiguration     *LoggingConfiguration     `json:"loggingConfiguration,omitempty"`
}

type FlowEndpointOutput struct {
	FlowID               string          `json:"flowId"`
	FlowEndpointName     string          `json:"flowEndpointName"`
	Description          string          `json:"description,omitempty"`
	TargetVersion        string          `json:"targetVersion,omitempty"`
	RoutingConfiguration []VersionWeight `json:"routingConfiguration,omitempty"`
	CreatedAt            string          `json:"createdAt"`
}
