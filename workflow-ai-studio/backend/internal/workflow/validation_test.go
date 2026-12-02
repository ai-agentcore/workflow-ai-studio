package workflow

import (
	"context"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

const validDefinition = `Type: StateMachine
Name: demo
StartAt: Answer
States:
  - Name: Answer
    Type: Pass
    End: true
`
const agentRunDefinition = `Type: StateMachine
Name: demo
SpecVersion: v1
StartAt: Agent
Annotations:
  RegisterAgentRunService: "true"
  CredentialName: existing-registration-credential
States:
  - Name: Agent
    Type: Task
    Action: Extensions:Agent
    End: true
    Parameters:
      query: hello
      model: {agentRunCredentialName: existing-model-credential}
      agentRunTools: [{toolSetName: existing-toolset}]
      agentStrategy:
        type: agentrun
        config: {agentID: a, endpointID: e, protocol: openai}
`

func TestDefinitionFormatAndFnFOwnedSemantics(t *testing.T) {
	for _, tc := range []struct {
		name, definition string
		reject           bool
	}{
		{"pass", validDefinition, false},
		{"function calling", `States: [{Action: "Extensions:Agent", Parameters: {model: {apiKey: key}, mcpServerConfigs: []}}]`, false},
		{"agentcore", `States: [{Action: "Extensions:Agent", Parameters: {agentStrategy: {type: agentcore, config: {protocol: agui, workspaceId: ws, serviceEndpointId: se}}}}]`, false},
		{"FnF validates AgentCore protocol", `States: [{Parameters: {agentStrategy: {type: agentcore, config: {protocol: openai}}}}]`, false},
		{"agentRun strategy", agentRunDefinition, false},
		{"agentRun action", `States: [{Action: "AgentRun:InvokeAgent"}]`, false},
		{"agentRun resource", `States: [{Action: "acs:fnf:::connector/AgentRun/action/InvokeAgent"}]`, false},
		{"nested loop", `States: [{Type: Loop, Processor: {States: [{Action: "AgentRun:InvokeAgent"}]}}]`, false},
		{"parallel map", `States: [{Branches: [{States: [{ItemProcessor: {States: [{Action: "AgentRun:InvokeAgent"}]}}]}]}]`, false},
		{"model credential", `States: [{Action: "Extensions:QuestionClassifier", Parameters: {model: {agentRunCredentialName: secret}}}]`, false},
		{"openai credential", `States: [{Action: "OpenAI:ChatCompletions", Parameters: {agentRunCredentialName: secret}}]`, false},
		{"dynamic credential", `States: [{Parameters: {"agentRunCredentialName.$": "$.name"}}]`, false},
		{"dynamic strategy", `States: [{Parameters: {"agentStrategy.$": "$.strategy"}}]`, false},
		{"dynamic model", `States: [{Parameters: {"model.$": "$.config"}}]`, false},
		{"dynamic parameters", `States: [{Action: "Extensions:Agent", "Parameters.$": "$.params"}]`, false},
		{"dynamic type", `States: [{Parameters: {agentStrategy: {"type.$": "$.type"}}}]`, false},
		{"tools", `States: [{Parameters: {agentRunTools: [{toolSetName: my-tools}]}}]`, false},
		{"empty tools", `States: [{Parameters: {agentRunTools: []}}]`, false},
		{"register", `Annotations: {RegisterAgentRunService: "true"}`, false},
		{"no register", `Annotations: {RegisterAgentRunService: "false"}`, false},
		{"yaml merge", "base: &bad {agentRunCredentialName: secret}\nStates: [{Parameters: {model: {<<: *bad}}}]", false},
		{"state aliases", "base: &bad {Action: 'AgentRun:InvokeAgent'}\nStates: [*bad]", false},
		{"lowercase parameters", strings.Replace(agentRunDefinition, "Parameters:", "parameters:", 1), false},
		{"lowercase states", strings.Replace(agentRunDefinition, "States:", "states:", 1), false},
		{"empty", "", true},
		{"not an object", "[]", true},
		{"duplicate keys", "Name: a\nName: b", true},
		{"size limit", strings.Repeat(" ", (10<<20)+1), true},
		{"depth limit", "deep: " + strings.Repeat("[", 130) + "0" + strings.Repeat("]", 130), true},
		{"cyclic alias", `a: &a [*a]`, true},
		{"multi document", "States: []\n---\n" + agentRunDefinition, true},
		{"invalid yaml", "States: [", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateDefinition(tc.definition)
			if tc.reject {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestRejectedWritesNeverReachDependencies(t *testing.T) {
	c := &Client{} // malformed input must fail before obtaining credentials
	ctx := context.Background()
	_, err := c.CreateFlow(ctx, CreateFlowInput{FlowName: "demo", Definition: "States: ["})
	require.ErrorContains(t, err, "invalid definition")
	_, err = c.UpdateFlow(ctx, "demo", UpdateFlowInput{Definition: &invalidDefinition})
	require.Error(t, err)
	_, err = c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{Definition: invalidDefinition})
	require.Error(t, err)
	_, err = c.CreateFlowEndpoint(ctx, "demo", CreateFlowEndpointInput{FlowEndpointName: "endpoint"})
	require.ErrorContains(t, err, "requires")
	_, err = c.InvokeFlow(ctx, "demo", InvokeOptions{Input: json.RawMessage(strings.Repeat(" ", 1<<20+1))})
	require.Error(t, err)
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = c.CreateFlow(canceled, CreateFlowInput{})
	require.ErrorIs(t, err, context.Canceled)
}

var invalidDefinition = "States: ["

func TestDifyChatflowExplicitQualifierMatchesInput(t *testing.T) {
	_, err := invokeInput(InvokeOptions{Protocol: ProtocolDifyChatflow, Qualifier: "prod", Input: json.RawMessage(`{"workflow_id":"other"}`)})
	require.Error(t, err)
	b, err := invokeInput(InvokeOptions{Protocol: ProtocolDifyChatflow, Qualifier: "prod", Input: json.RawMessage(`{"query":"hello"}`)})
	require.NoError(t, err)
	require.JSONEq(t, `{"query":"hello","workflow_id":"prod"}`, string(b))
}
