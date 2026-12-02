package main

import (
	"strings"
	"testing"

	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
	"github.com/stretchr/testify/require"
)

func TestSmokeDefinitionMatchesSDKPolicy(t *testing.T) {
	require.NoError(t, workflow.ValidateDefinition(definition("sdk-smoke-example", "live")))
}

func TestExecutionFailuresCannotBeReportedAsSuccess(t *testing.T) {
	for _, body := range []string{
		`{"Status":"Failed","ErrorCode":"INTEGRATION_ERROR","RequestId":"r1"}`,
		`{"Status":"TimedOut","RequestId":"r2"}`,
		`{"Status":"Succeeded","ErrorCode":"UnexpectedError"}`,
		`{"Output":"{}"}`, `not-json`,
	} {
		_, err := decodeExecution(strings.NewReader(body))
		require.Error(t, err)
	}
	out, err := decodeExecution(strings.NewReader(`{"Status":"Succeeded","Output":"{\"marker\":\"live\"}","RequestId":"ok"}`))
	require.NoError(t, err)
	require.Equal(t, "ok", out.RequestID)
}
