package workflow

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Definitions containing AgentRun strategy/credential/tool references and
// registration annotations go only to FnF. The local fixture accepts only FnF
// actions; it does not provide any AgentRun or database service.
func TestAgentRunDefinitionLifecycleThroughFnF(t *testing.T) {
	c, f := setupSDK(t)
	ctx := context.Background()
	created, err := c.CreateFlow(ctx, CreateFlowInput{FlowName: "demo", Definition: agentRunDefinition})
	require.NoError(t, err)
	require.Equal(t, agentRunDefinition, created.Definition)
	require.Equal(t, agentRunDefinition, f.callsFor("CreateFlow")[0].form.Get("Definition"))

	definition := agentRunDefinition + "# edited\n"
	_, err = c.UpdateFlow(ctx, "demo", UpdateFlowInput{Definition: &definition})
	require.NoError(t, err)
	require.Equal(t, definition, f.callsFor("UpdateFlow")[0].form.Get("Definition"))
	desc := "metadata only"
	_, err = c.UpdateFlow(ctx, "demo", UpdateFlowInput{Description: &desc})
	require.NoError(t, err)
	got, err := c.GetFlow(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, definition, got.Definition)
	flows, _, err := c.ListFlows(ctx, ListFlowsInput{})
	require.NoError(t, err)
	require.Len(t, flows, 1)

	_, err = c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{Definition: agentRunDefinition})
	require.NoError(t, err)
	draft, err := c.GetFlowDraft(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, agentRunDefinition, draft.Definition)
	version, err := c.PublishFlowVersion(ctx, "demo", PublishFlowVersionInput{})
	require.NoError(t, err)
	history, err := c.GetFlowVersion(ctx, "demo", version.Version)
	require.NoError(t, err)
	require.NotNil(t, history.Definition)
	require.Equal(t, definition, *history.Definition)
	_, err = c.CreateFlowEndpoint(ctx, "demo", CreateFlowEndpointInput{FlowEndpointName: "prod", TargetVersion: &version.Version})
	require.NoError(t, err)
	_, err = c.UpdateFlowEndpoint(ctx, "demo", "prod", UpdateFlowEndpointInput{TargetVersion: &version.Version})
	require.NoError(t, err)
	for _, qualifier := range []string{"Default", "prod"} {
		resp, err := c.InvokeFlow(ctx, "demo", InvokeOptions{Qualifier: qualifier, Input: json.RawMessage(`{}`)})
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
	}
	require.Len(t, f.callsFor("StartSyncExecution"), 2)
	require.NoError(t, c.DeleteFlowEndpoint(ctx, "demo", "prod"))
	require.NoError(t, c.DeleteFlowVersion(ctx, "demo", version.Version))
	require.NoError(t, c.DeleteFlow(ctx, "demo"))
}

func TestInvokeExternallyCreatedAgentRunFlow(t *testing.T) {
	c, f := setupSDK(t)
	seedFlow(t, c)
	f.modify(func() { f.current["Definition"] = agentRunDefinition })
	resp, err := c.InvokeFlow(context.Background(), "demo", InvokeOptions{Input: json.RawMessage(`{}`)})
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Len(t, f.callsFor("StartSyncExecution"), 1)
}
