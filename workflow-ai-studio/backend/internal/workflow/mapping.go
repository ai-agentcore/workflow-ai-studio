package workflow

import (
	"fmt"
	"strconv"

	fnfapi "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
)

func fromCreateFlow(b *flowapi.CreateFlowResponseBody) FlowOutput {
	out := FlowOutput{
		FlowID:                  tea.StringValue(b.Id),
		FlowName:                tea.StringValue(b.Name),
		Definition:              tea.StringValue(b.Definition),
		Description:             tea.StringValue(b.Description),
		ExecutionRoleArn:        tea.StringValue(b.RoleArn),
		ExternalStorageLocation: tea.StringValue(b.ExternalStorageLocation),
		ResourceGroupID:         tea.StringValue(b.ResourceGroupId),
		Type:                    tea.StringValue(b.Type),
		ExecutionMode:           tea.StringValue(b.ExecutionMode),
		CreatedAt:               tea.StringValue(b.CreatedTime),
		LastUpdatedAt:           tea.StringValue(b.LastModifiedTime),
	}
	if b.Environment != nil {
		out.EnvironmentConfiguration = &EnvironmentConfiguration{Variables: make([]EnvironmentVariable, 0, len(b.Environment.Variables))}
		for _, v := range b.Environment.Variables {
			if v != nil {
				out.EnvironmentConfiguration.Variables = append(out.EnvironmentConfiguration.Variables, EnvironmentVariable{Name: tea.StringValue(v.Name), Value: tea.StringValue(v.Value), Description: tea.StringValue(v.Description)})
			}
		}
	}
	out.LoggingConfiguration = fromLogging(b.LoggingConfiguration)
	if b.TracingConfiguration != nil {
		out.TracingConfiguration = &TracingConfiguration{Enabled: tea.BoolValue(b.TracingConfiguration.Enabled)}
	}
	return out
}

func fromUpdateFlow(b *flowapi.UpdateFlowResponseBody) FlowOutput {
	out := FlowOutput{
		FlowID:                  tea.StringValue(b.Id),
		FlowName:                tea.StringValue(b.Name),
		Definition:              tea.StringValue(b.Definition),
		Description:             tea.StringValue(b.Description),
		ExecutionRoleArn:        tea.StringValue(b.RoleArn),
		ExternalStorageLocation: tea.StringValue(b.ExternalStorageLocation),
		ResourceGroupID:         tea.StringValue(b.ResourceGroupId),
		Type:                    tea.StringValue(b.Type),
		CreatedAt:               tea.StringValue(b.CreatedTime),
		LastUpdatedAt:           tea.StringValue(b.LastModifiedTime),
	}
	if b.Environment != nil {
		out.EnvironmentConfiguration = &EnvironmentConfiguration{Variables: make([]EnvironmentVariable, 0, len(b.Environment.Variables))}
		for _, v := range b.Environment.Variables {
			if v != nil {
				out.EnvironmentConfiguration.Variables = append(out.EnvironmentConfiguration.Variables, EnvironmentVariable{Name: tea.StringValue(v.Name), Value: tea.StringValue(v.Value), Description: tea.StringValue(v.Description)})
			}
		}
	}
	out.LoggingConfiguration = fromLogging(b.LoggingConfiguration)
	if b.TracingConfiguration != nil {
		out.TracingConfiguration = &TracingConfiguration{Enabled: tea.BoolValue(b.TracingConfiguration.Enabled)}
	}
	return out
}

func fromDescribeFlow(b *flowapi.DescribeFlowResponseBody) FlowOutput {
	out := FlowOutput{
		FlowID:                  tea.StringValue(b.Id),
		FlowName:                tea.StringValue(b.Name),
		Definition:              tea.StringValue(b.Definition),
		Description:             tea.StringValue(b.Description),
		ExecutionRoleArn:        tea.StringValue(b.RoleArn),
		ExternalStorageLocation: tea.StringValue(b.ExternalStorageLocation),
		ResourceGroupID:         tea.StringValue(b.ResourceGroupId),
		Type:                    tea.StringValue(b.Type),
		ExecutionMode:           tea.StringValue(b.ExecutionMode),
		CreatedAt:               tea.StringValue(b.CreatedTime),
		LastUpdatedAt:           tea.StringValue(b.LastModifiedTime),
	}
	if b.Environment != nil {
		out.EnvironmentConfiguration = &EnvironmentConfiguration{Variables: make([]EnvironmentVariable, 0, len(b.Environment.Variables))}
		for _, v := range b.Environment.Variables {
			if v != nil {
				out.EnvironmentConfiguration.Variables = append(out.EnvironmentConfiguration.Variables, EnvironmentVariable{Name: tea.StringValue(v.Name), Value: tea.StringValue(v.Value), Description: tea.StringValue(v.Description)})
			}
		}
	}
	out.LoggingConfiguration = fromLogging(b.LoggingConfiguration)
	if b.TracingConfiguration != nil {
		out.TracingConfiguration = &TracingConfiguration{Enabled: tea.BoolValue(b.TracingConfiguration.Enabled)}
	}
	return out
}

func fromDescribeDraft(b *flowapi.FlowDraft) FlowOutput {
	out := FlowOutput{
		FlowID:                  tea.StringValue(b.Id),
		FlowName:                tea.StringValue(b.Name),
		Definition:              tea.StringValue(b.Definition),
		Description:             tea.StringValue(b.Description),
		ExecutionRoleArn:        tea.StringValue(b.RoleArn),
		ExternalStorageLocation: tea.StringValue(b.ExternalStorageLocation),
		Type:                    tea.StringValue(b.Type),
		ExecutionMode:           tea.StringValue(b.ExecutionMode),
		CreatedAt:               tea.StringValue(b.CreatedTime),
		LastUpdatedAt:           tea.StringValue(b.LastModifiedTime),
	}
	if b.Environment != nil {
		out.EnvironmentConfiguration = &EnvironmentConfiguration{Variables: make([]EnvironmentVariable, 0, len(b.Environment.Variables))}
		for _, v := range b.Environment.Variables {
			if v != nil {
				out.EnvironmentConfiguration.Variables = append(out.EnvironmentConfiguration.Variables, EnvironmentVariable{Name: tea.StringValue(v.Name), Value: tea.StringValue(v.Value), Description: tea.StringValue(v.Description)})
			}
		}
	}
	return out
}

func fromUpdateDraft(b *flowapi.FlowDraft) FlowOutput {
	out := FlowOutput{
		FlowID:                  tea.StringValue(b.Id),
		FlowName:                tea.StringValue(b.Name),
		Definition:              tea.StringValue(b.Definition),
		Description:             tea.StringValue(b.Description),
		ExecutionRoleArn:        tea.StringValue(b.RoleArn),
		ExternalStorageLocation: tea.StringValue(b.ExternalStorageLocation),
		Type:                    tea.StringValue(b.Type),
		CreatedAt:               tea.StringValue(b.CreatedTime),
		LastUpdatedAt:           tea.StringValue(b.LastModifiedTime),
	}
	if b.Environment != nil {
		out.EnvironmentConfiguration = &EnvironmentConfiguration{Variables: make([]EnvironmentVariable, 0, len(b.Environment.Variables))}
		for _, v := range b.Environment.Variables {
			if v != nil {
				out.EnvironmentConfiguration.Variables = append(out.EnvironmentConfiguration.Variables, EnvironmentVariable{Name: tea.StringValue(v.Name), Value: tea.StringValue(v.Value), Description: tea.StringValue(v.Description)})
			}
		}
	}
	return out
}

func fromListedFlow(b *flowapi.ListedFlow) FlowOutput {
	out := FlowOutput{
		FlowID:                  tea.StringValue(b.Id),
		FlowName:                tea.StringValue(b.Name),
		Definition:              tea.StringValue(b.Definition),
		Description:             tea.StringValue(b.Description),
		ExecutionRoleArn:        tea.StringValue(b.RoleArn),
		ExternalStorageLocation: tea.StringValue(b.ExternalStorageLocation),
		ResourceGroupID:         tea.StringValue(b.ResourceGroupId),
		Type:                    tea.StringValue(b.Type),
		ExecutionMode:           tea.StringValue(b.ExecutionMode),
		CreatedAt:               tea.StringValue(b.CreatedTime),
		LastUpdatedAt:           tea.StringValue(b.LastModifiedTime),
	}
	if b.Environment != nil {
		out.EnvironmentConfiguration = &EnvironmentConfiguration{Variables: make([]EnvironmentVariable, 0, len(b.Environment.Variables))}
		for _, v := range b.Environment.Variables {
			if v != nil {
				out.EnvironmentConfiguration.Variables = append(out.EnvironmentConfiguration.Variables, EnvironmentVariable{Name: tea.StringValue(v.Name), Value: tea.StringValue(v.Value), Description: tea.StringValue(v.Description)})
			}
		}
	}
	if b.TracingConfiguration != nil {
		out.TracingConfiguration = &TracingConfiguration{Enabled: tea.BoolValue(b.TracingConfiguration.Enabled)}
	}
	return out
}

func createEnvironment(env *EnvironmentConfiguration) *fnfapi.CreateFlowRequestEnvironment {
	if env == nil {
		return nil
	}
	out := &fnfapi.CreateFlowRequestEnvironment{Variables: make([]*fnfapi.CreateFlowRequestEnvironmentVariables, 0, len(env.Variables))}
	for _, v := range env.Variables {
		out.Variables = append(out.Variables, &fnfapi.CreateFlowRequestEnvironmentVariables{Name: tea.String(v.Name), Value: tea.String(v.Value), Description: tea.String(v.Description)})
	}
	return out
}

func updateEnvironment(env *EnvironmentConfiguration) *fnfapi.UpdateFlowRequestEnvironment {
	if env == nil {
		return nil
	}
	out := &fnfapi.UpdateFlowRequestEnvironment{Variables: make([]*fnfapi.UpdateFlowRequestEnvironmentVariables, 0, len(env.Variables))}
	for _, v := range env.Variables {
		out.Variables = append(out.Variables, &fnfapi.UpdateFlowRequestEnvironmentVariables{Name: tea.String(v.Name), Value: tea.String(v.Value), Description: tea.String(v.Description)})
	}
	return out
}

func toFnFTracingConfiguration(c *TracingConfiguration) *flowapi.TracingConfiguration {
	if c == nil {
		return nil
	}
	return &flowapi.TracingConfiguration{Enabled: tea.Bool(c.Enabled)}
}
func toFnFLoggingConfiguration(c *LoggingConfiguration) *flowapi.LoggingConfiguration {
	if c == nil {
		return nil
	}
	out := &flowapi.LoggingConfiguration{Destinations: make([]*flowapi.LogDestination, 0, len(c.Destinations))}
	for _, d := range c.Destinations {
		if d.SLSLogDestination != nil {
			out.Destinations = append(out.Destinations, &flowapi.LogDestination{SLSLogDestination: &flowapi.SLSLogDestination{Project: tea.String(d.SLSLogDestination.Project), LogStore: tea.String(d.SLSLogDestination.LogStore)}})
		}
	}
	return out
}
func fromLogging(c *flowapi.LoggingConfiguration) *LoggingConfiguration {
	if c == nil {
		return nil
	}
	out := &LoggingConfiguration{Destinations: make([]LogDestination, 0, len(c.Destinations))}
	for _, d := range c.Destinations {
		if d != nil && d.SLSLogDestination != nil {
			out.Destinations = append(out.Destinations, LogDestination{SLSLogDestination: &SLSLogDestination{Project: tea.StringValue(d.SLSLogDestination.Project), LogStore: tea.StringValue(d.SLSLogDestination.LogStore)}})
		}
	}
	return out
}

func fromCreatedAlias(flowID string, b *fnfapi.CreateFlowAliasResponseBody) FlowEndpointOutput {
	out := FlowEndpointOutput{FlowID: flowID, FlowEndpointName: tea.StringValue(b.Name), Description: tea.StringValue(b.Description), CreatedAt: tea.StringValue(b.CreatedTime)}
	for _, r := range b.RoutingConfigurations {
		if r == nil {
			continue
		}
		weight := tea.Int32Value(r.Weight)
		out.RoutingConfiguration = append(out.RoutingConfiguration, VersionWeight{Version: tea.StringValue(r.Version), Weight: int32(weight)})
	}
	if len(out.RoutingConfiguration) == 1 && out.RoutingConfiguration[0].Weight == 100 {
		out.TargetVersion = out.RoutingConfiguration[0].Version
	}
	return out
}

func fromDescribedAlias(flowID string, b *fnfapi.DescribeFlowAliasResponseBodyAlias) FlowEndpointOutput {
	out := FlowEndpointOutput{FlowID: flowID, FlowEndpointName: tea.StringValue(b.Name), Description: tea.StringValue(b.Description), CreatedAt: tea.StringValue(b.CreatedTime)}
	for _, r := range b.RoutingConfigurations {
		if r == nil {
			continue
		}
		weight := tea.Int32Value(r.Weight)
		out.RoutingConfiguration = append(out.RoutingConfiguration, VersionWeight{Version: tea.StringValue(r.Version), Weight: int32(weight)})
	}
	if len(out.RoutingConfiguration) == 1 && out.RoutingConfiguration[0].Weight == 100 {
		out.TargetVersion = out.RoutingConfiguration[0].Version
	}
	return out
}

func fromUpdatedAlias(flowID string, b *fnfapi.UpdateFlowAliasResponseBodyAlias) FlowEndpointOutput {
	out := FlowEndpointOutput{FlowID: flowID, FlowEndpointName: tea.StringValue(b.Name), Description: tea.StringValue(b.Description), CreatedAt: tea.StringValue(b.CreatedTime)}
	for _, r := range b.RoutingConfigurations {
		if r == nil {
			continue
		}
		weight := tea.Int32Value(r.Weight)
		out.RoutingConfiguration = append(out.RoutingConfiguration, VersionWeight{Version: tea.StringValue(r.Version), Weight: int32(weight)})
	}
	if len(out.RoutingConfiguration) == 1 && out.RoutingConfiguration[0].Weight == 100 {
		out.TargetVersion = out.RoutingConfiguration[0].Version
	}
	return out
}

func fromListedAlias(flowID string, b *fnfapi.ListFlowAliasesResponseBodyAliases) (FlowEndpointOutput, error) {
	out := FlowEndpointOutput{FlowID: flowID, FlowEndpointName: tea.StringValue(b.Name), Description: tea.StringValue(b.Description), CreatedAt: tea.StringValue(b.CreatedTime)}
	for _, r := range b.RoutingConfigurations {
		if r == nil {
			continue
		}
		weight, err := strconv.ParseInt(tea.StringValue(r.Weight), 10, 32)
		if err != nil || weight < 0 || weight > 100 {
			return FlowEndpointOutput{}, fmt.Errorf("FnF alias returned invalid weight %q", tea.StringValue(r.Weight))
		}
		out.RoutingConfiguration = append(out.RoutingConfiguration, VersionWeight{Version: tea.StringValue(r.Version), Weight: int32(weight)})
	}
	if len(out.RoutingConfiguration) == 1 && out.RoutingConfiguration[0].Weight == 100 {
		out.TargetVersion = out.RoutingConfiguration[0].Version
	}
	return out, nil
}
