package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/alibabacloud-go/tea/tea"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestConverterIndependentOfAgentRun(t *testing.T) {
	for _, definition := range []string{validDefinition, agentRunDefinition} {
		t.Run(definition[:5]+string(rune(len(definition))), func(t *testing.T) {
			converter, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(ctx context.Context, name string, payload interface{}) ([]byte, error) {
				require.Equal(t, DefaultConverterFunction, name)
				p := payload.(map[string]interface{})
				require.Equal(t, "convert", p["function"])
				params := p["params"].(map[string]interface{})
				require.NotContains(t, params, "agentrunCredentialName")
				require.Equal(t, false, params["includeAiStudioDsl"])
				return json.Marshal(map[string]interface{}{"success": true, "data": map[string]interface{}{"flowDefinition": definition, "flowName": "demo"}})
			})})
			require.NoError(t, err)
			out, err := converter.ConvertFlowDSL(context.Background(), &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: `{"app":{}}`}})
			require.NoError(t, err)
			require.Equal(t, definition, out.Flow.Definition)
		})
	}
}

func TestConverterRequiresInvokerAndRejectsNilInput(t *testing.T) {
	_, err := NewConverter(ConverterConfig{})
	require.Error(t, err)
	c, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(context.Context, string, interface{}) ([]byte, error) {
		t.Fatal("must not call converter")
		return nil, nil
	})})
	require.NoError(t, err)
	_, err = c.ConvertFlowDSL(context.Background(), nil)
	require.Error(t, err)
}

func TestConverterCanceledBeforeInvocation(t *testing.T) {
	for _, expired := range []bool{false, true} {
		t.Run(map[bool]string{false: "canceled", true: "deadline"}[expired], func(t *testing.T) {
			var ctx context.Context
			var cancel context.CancelFunc
			want := context.Canceled
			if expired {
				ctx, cancel = context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
				want = context.DeadlineExceeded
			} else {
				ctx, cancel = context.WithCancel(context.Background())
			}
			cancel()
			c, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(context.Context, string, interface{}) ([]byte, error) {
				t.Fatal("canceled conversion must not invoke FC")
				return nil, nil
			})})
			require.NoError(t, err)
			_, err = c.ConvertFlowDSL(ctx, &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: `{"app":{}}`}})
			require.ErrorIs(t, err, want)
		})
	}
}

func TestConverterPreservesInvokerErrorChain(t *testing.T) {
	fcError := tea.NewSDKError(map[string]interface{}{
		"code": "AccessDenied", "message": "conversion permission denied",
		"data": map[string]interface{}{"RequestId": "fixture-fc-request"},
	})
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded, fcError} {
		t.Run(cause.Error(), func(t *testing.T) {
			calls := 0
			c, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(context.Context, string, interface{}) ([]byte, error) {
				calls++
				return nil, cause
			})})
			require.NoError(t, err)
			_, err = c.ConvertFlowDSL(context.Background(), &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: `{"app":{}}`}})
			require.Equal(t, 1, calls)
			require.ErrorIs(t, err, cause)
			var appErr *Error
			if cause == fcError {
				require.ErrorAs(t, err, &appErr)
				require.Equal(t, "ERR_SERVICE_UNAVAILABLE", appErr.ErrCode.Code)
				var sdkErr *tea.SDKError
				require.ErrorAs(t, err, &sdkErr)
				require.Same(t, fcError, sdkErr)
			} else {
				require.False(t, errors.As(err, &appErr), "cancellation must not become a service outage")
			}
		})
	}
}

func TestConverterCancellationDuringInvocation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	started := make(chan struct{})
	c, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(ctx context.Context, _ string, _ interface{}) ([]byte, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	})})
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() {
		_, err := c.ConvertFlowDSL(ctx, &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: `{"app":{}}`}})
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("converter was not invoked")
	}
	cancel()
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("conversion did not stop after cancellation")
	}
}

func TestConverterPreservesModelConfigurationAndReport(t *testing.T) {
	for _, configured := range []bool{false, true} {
		for _, rename := range []bool{false, true} {
			name := "missing"
			if configured {
				name = "explicit"
			}
			if rename {
				name += "_renamed"
			}
			t.Run(name, func(t *testing.T) {
				// All supported model locations, including nested states, must be
				// preserved even if the external converter still emits modelReferences.
				var states []interface{}
				var refs []interface{}
				for _, action := range []string{"OpenAI:ChatCompletions", "Extensions:Agent", "Extensions:QuestionClassifier", "Extensions:ParameterExtract"} {
					model := map[string]interface{}{"model": "example-model", "baseUrl": "", "apiKey": "", "vpcAccessEndpoint": "model-vpc"}
					if configured {
						model["baseUrl"] = "https://model.example.test/v1"
						model["apiKey"] = "test-key"
					}
					params := model
					if action != "OpenAI:ChatCompletions" {
						delete(model, "model")
						model["name"] = "example-model"
						params = map[string]interface{}{"model": model}
					}
					states = append(states, map[string]interface{}{"Name": action, "Type": "Task", "Action": action, "Parameters": params, "End": true})
					refs = append(refs, map[string]interface{}{"stateName": action, "action": action, "modelName": "example-model", "modelServiceName": "old-agentrun-model"})
				}
				definition := map[string]interface{}{
					"Type": "StateMachine", "Name": "original", "SpecVersion": "v1", "StartAt": "Parallel",
					"States": []interface{}{map[string]interface{}{
						"Name": "Parallel", "Type": "Parallel", "End": true,
						"Branches": []interface{}{map[string]interface{}{"StartAt": "OpenAI:ChatCompletions", "States": states}},
					}},
					"Annotations": map[string]interface{}{"DraggableFlowSpec": `{"nodes":[],"edges":[]}`, "CheckSum": "unchanged"},
				}
				encoded, err := yaml.Marshal(definition)
				require.NoError(t, err)
				plan := &ConversionPlan{
					Summary: ConversionSummary{TotalNodes: 4, NodesNeedConfig: 4},
					Issues:  []NodeIssue{{NodeTitle: "Extensions:Agent", Level: "needs_config", IssueType: "model_config", Details: map[string]interface{}{"model_name": "example-model"}}},
				}
				toolsets := []ToolsetInstallation{{Name: "uninstalled-toolset", Spec: map[string]interface{}{"type": "mcp"}}}
				pluginErrors := []PluginError{{ProviderName: "example", Reason: "configuration needed"}}
				calls := 0
				c, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(_ context.Context, _ string, payload interface{}) ([]byte, error) {
					calls++
					params := payload.(map[string]interface{})["params"].(map[string]interface{})
					require.Equal(t, "default-vpc", params["vpcEndpoint"])
					require.Equal(t, map[string]string{"Extensions:Agent": "model-vpc"}, params["vpcEndpoints"])
					require.NotContains(t, params, "agentrunCredentialName")
					return json.Marshal(map[string]interface{}{"success": true, "data": map[string]interface{}{
						"flowName": "original", "flowDefinition": string(encoded), "modelReferences": refs,
						"conversionPlan": plan, "toolsetInstallations": toolsets, "pluginErrors": pluginErrors,
					}})
				})})
				require.NoError(t, err)
				vpc := "default-vpc"
				input := &ConvertFlowDSLInput{
					DSLSource: DSLSource{Provider: "dify", Content: `{"app":{}}`},
					Options:   ConversionOptions{VpcEndpointName: &vpc, VpcEndpoints: map[string]string{"Extensions:Agent": "model-vpc"}},
				}
				if rename {
					override := "renamed"
					input.Options.FlowName = &override
					definition["Name"] = override
				}
				out, err := c.ConvertFlowDSL(context.Background(), input)
				require.NoError(t, err)
				require.Equal(t, 1, calls)
				require.Equal(t, definition["Name"], out.Flow.FlowName)
				var actual map[string]interface{}
				require.NoError(t, yaml.Unmarshal([]byte(out.Flow.Definition), &actual))
				require.Equal(t, definition, actual)
				if !rename {
					require.Equal(t, string(encoded), out.Flow.Definition)
				}
				require.Equal(t, plan, out.ConversionPlan)
				require.Equal(t, toolsets, out.ToolsetInstallations)
				require.Equal(t, pluginErrors, out.PluginErrors)
			})
		}
	}
}

func TestConverterPreservesAgentRunCredentialReferences(t *testing.T) {
	for _, rename := range []bool{false, true} {
		c, err := NewConverter(ConverterConfig{Invoker: InvokeFunc(func(context.Context, string, interface{}) ([]byte, error) {
			return json.Marshal(map[string]interface{}{"success": true, "data": map[string]interface{}{
				"flowName":       "original",
				"flowDefinition": "Name: original\nStates:\n  - Name: LLM\n    Type: Task\n    Action: OpenAI:ChatCompletions\n    Parameters:\n      agentRunCredentialName: old-credential\n    End: true\n",
			}})
		})})
		require.NoError(t, err)
		input := &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: `{"app":{}}`}}
		if rename {
			override := "renamed"
			input.Options.FlowName = &override
		}
		out, err := c.ConvertFlowDSL(context.Background(), input)
		require.NoError(t, err)
		var definition map[string]interface{}
		require.NoError(t, yaml.Unmarshal([]byte(out.Flow.Definition), &definition))
		states := definition["States"].([]interface{})
		params := states[0].(map[string]interface{})["Parameters"].(map[string]interface{})
		require.Equal(t, "old-credential", params["agentRunCredentialName"])
		if rename {
			require.Equal(t, "renamed", definition["Name"])
		} else {
			require.Equal(t, "original", definition["Name"])
		}
	}
}
