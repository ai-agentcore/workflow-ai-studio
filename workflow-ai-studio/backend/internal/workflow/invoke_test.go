package workflow

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// Assert wire fields against FnF's native and protocol-adapter contracts. The
// generic fixture does not emulate session normalization, so successful HTTP
// alone cannot detect use of the deprecated SessionID form field.
func TestInvokeSessionWireContract(t *testing.T) {
	for _, tc := range []struct {
		name     string
		protocol Protocol
		input    string
		session  string
		wantErr  string
	}{
		{"native", ProtocolNative, `{"query":"hello"}`, "stable-session", ""},
		{"native unset", ProtocolNative, `{}`, "", ""},
		{"chatflow inject", ProtocolDifyChatflow, `{"query":"hello"}`, "stable-session", ""},
		{"chatflow same", ProtocolDifyChatflow, `{"conversation_id":"stable-session"}`, "stable-session", ""},
		{"chatflow empty", ProtocolDifyChatflow, `{"conversation_id":""}`, "stable-session", ""},
		{"chatflow null", ProtocolDifyChatflow, `{"conversation_id":null}`, "stable-session", ""},
		{"chatflow input only", ProtocolDifyChatflow, `{"conversation_id":"input-session"}`, "", ""},
		{"chatflow conflict", ProtocolDifyChatflow, `{"conversation_id":"other-session"}`, "stable-session", "must match SessionID"},
		{"chatflow invalid", ProtocolDifyChatflow, `{"conversation_id":123}`, "stable-session", "must be a string"},
		{"openai", ProtocolOpenAI, `{"messages":[]}`, "stable-session", ""},
		{"openai unset", ProtocolOpenAI, `{"messages":[]}`, "", ""},
		{"workflow", ProtocolDifyWorkflow, `{"inputs":{}}`, "", ""},
		{"workflow session unsupported", ProtocolDifyWorkflow, `{"inputs":{}}`, "stable-session", "does not support SessionID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, f := setupSDK(t)
			seedFlow(t, c)
			input := json.RawMessage(tc.input)
			resp, err := c.InvokeFlow(context.Background(), "demo", InvokeOptions{Protocol: tc.protocol, SessionID: tc.session, Input: input})
			require.Equal(t, tc.input, string(input), "caller-owned input must not change")
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, resp)
				require.Empty(t, f.callsFor("StartSyncExecution"))
				require.Empty(t, f.callsFor("DescribeFlow"))
				return
			}
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			calls := f.callsFor("StartSyncExecution")
			require.Len(t, calls, 1)
			call := calls[0]
			require.NotContains(t, call.form, "SessionID", "deprecated field must never be sent")
			if tc.protocol == ProtocolNative {
				require.Equal(t, tc.session, call.form.Get("SessionId"))
			} else {
				require.NotContains(t, call.form, "SessionId", "compatible adapters overwrite this field")
			}
			if tc.protocol == ProtocolOpenAI {
				require.Equal(t, tc.session, call.header.Get("x-fnf-openai-chat-completion-compatible-session-id"))
			}
			if tc.protocol == ProtocolDifyChatflow {
				var got map[string]interface{}
				require.NoError(t, json.Unmarshal([]byte(call.form.Get("Input")), &got))
				want := tc.session
				if want == "" {
					want = "input-session"
				}
				require.Equal(t, want, got["conversation_id"])
			}
		})
	}
}

func TestInvokeDifyInputPassthrough(t *testing.T) {
	for _, tc := range []struct {
		name      string
		protocol  Protocol
		qualifier string
		session   string
		input     string
		wantInput string
		wantErr   string
	}{
		{name: "workflow", protocol: ProtocolDifyWorkflow, input: ` { "inputs": {}, "workflow_id": "prod" } `},
		{name: "workflow explicit alias", protocol: ProtocolDifyWorkflow, qualifier: "prod", input: ` { "inputs": {} } `},
		{name: "chatflow input alias", protocol: ProtocolDifyChatflow, input: ` { "query": "hello", "workflow_id": "prod", "conversation_id": "input-session", "extra": [1, 2] } `},
		{name: "chatflow input default", protocol: ProtocolDifyChatflow, input: ` { "workflow_id": "Default" } `},
		{name: "chatflow input empty alias", protocol: ProtocolDifyChatflow, input: ` { "workflow_id": "" } `},
		{name: "chatflow no overrides", protocol: ProtocolDifyChatflow, input: ` { "query": "hello" } `},
		{name: "chatflow upstream validates alias", protocol: ProtocolDifyChatflow, input: ` { "workflow_id": 123 } `},
		{name: "chatflow explicit alias", protocol: ProtocolDifyChatflow, qualifier: "prod", input: `{"query":"hello","conversation_id":"input-session"}`, wantInput: `{"query":"hello","workflow_id":"prod","conversation_id":"input-session"}`},
		{name: "chatflow explicit default", protocol: ProtocolDifyChatflow, qualifier: "Default", input: `{"query":"hello"}`, wantInput: `{"query":"hello"}`},
		{name: "chatflow explicit default matching input", protocol: ProtocolDifyChatflow, qualifier: "Default", input: `{"query":"hello","workflow_id":"Default"}`, wantInput: `{"query":"hello"}`},
		{name: "chatflow explicit default empty input", protocol: ProtocolDifyChatflow, qualifier: "Default", input: `{"query":"hello","workflow_id":""}`, wantInput: `{"query":"hello"}`},
		{name: "chatflow explicit default null input", protocol: ProtocolDifyChatflow, qualifier: "Default", input: `{"query":"hello","workflow_id":null}`, wantInput: `{"query":"hello"}`},
		{name: "chatflow explicit default and session", protocol: ProtocolDifyChatflow, qualifier: "Default", session: "stable-session", input: `{"query":"hello","workflow_id":"Default","extra":[1,2]}`, wantInput: `{"query":"hello","conversation_id":"stable-session","extra":[1,2]}`},
		{name: "chatflow explicit default invalid input", protocol: ProtocolDifyChatflow, qualifier: "Default", input: `{"workflow_id":123}`, wantErr: "workflow_id must be a string"},
		{name: "chatflow matching alias", protocol: ProtocolDifyChatflow, qualifier: "prod", input: `{"workflow_id":"prod"}`, wantInput: `{"workflow_id":"prod"}`},
		{name: "chatflow conflicting alias", protocol: ProtocolDifyChatflow, qualifier: "prod", input: `{"workflow_id":"other"}`, wantErr: "workflow_id must match"},
		{name: "chatflow conflicting default", protocol: ProtocolDifyChatflow, qualifier: "Default", input: `{"workflow_id":"prod"}`, wantErr: "workflow_id must match"},
		{name: "chatflow session preserves input alias", protocol: ProtocolDifyChatflow, session: "stable-session", input: `{"workflow_id":"prod","query":"hello"}`, wantInput: `{"workflow_id":"prod","query":"hello","conversation_id":"stable-session"}`},
		{name: "chatflow explicit alias and session", protocol: ProtocolDifyChatflow, qualifier: "prod", session: "stable-session", input: `{"query":"hello"}`, wantInput: `{"query":"hello","workflow_id":"prod","conversation_id":"stable-session"}`},
		{name: "chatflow explicit alias requires object", protocol: ProtocolDifyChatflow, qualifier: "prod", input: `null`, wantErr: "Dify input must be an object"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, f := setupSDK(t)
			seedFlow(t, c)
			input := json.RawMessage(tc.input)
			resp, err := c.InvokeFlow(context.Background(), "demo", InvokeOptions{Protocol: tc.protocol, Qualifier: tc.qualifier, SessionID: tc.session, Input: input})
			require.Equal(t, tc.input, string(input))
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				require.Nil(t, resp)
				require.Empty(t, f.callsFor("DescribeFlow"))
				require.Empty(t, f.callsFor("StartSyncExecution"))
				return
			}
			require.NoError(t, err)
			require.NoError(t, resp.Body.Close())
			calls := f.callsFor("StartSyncExecution")
			require.Len(t, calls, 1)
			if tc.wantInput == "" {
				require.Equal(t, tc.input, calls[0].form.Get("Input"))
			} else {
				require.JSONEq(t, tc.wantInput, calls[0].form.Get("Input"))
			}
			if tc.protocol == ProtocolDifyChatflow && tc.qualifier == "Default" {
				var got map[string]json.RawMessage
				require.NoError(t, json.Unmarshal([]byte(calls[0].form.Get("Input")), &got))
				require.NotContains(t, got, "workflow_id", "FnF requires a nil qualifier to select the current definition")
				require.NotContains(t, calls[0].form, "Qualifier")
			}
			if tc.protocol == ProtocolDifyWorkflow {
				require.Equal(t, tc.qualifier, calls[0].header.Get("x-fnf-dify-compatible-workflow-id"))
			}
		})
	}
}
