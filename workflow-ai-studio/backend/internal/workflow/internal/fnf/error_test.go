package fnf

import (
	"errors"
	"fmt"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/stretchr/testify/assert"
)

func TestExtractErrorDetails_Nil(t *testing.T) {
	d := ExtractErrorDetails(nil)
	assert.False(t, d.HasSDKError)
	assert.Empty(t, d.Code)
	assert.Equal(t, 0, d.StatusCode)
	assert.Empty(t, d.Message)
}

func TestExtractErrorDetails_NonSDKError(t *testing.T) {
	d := ExtractErrorDetails(errors.New("connection refused"))
	assert.False(t, d.HasSDKError,
		"plain errors must surface HasSDKError=false so callers can fall back to substring matching")
}

func TestExtractErrorDetails_DirectSDKError(t *testing.T) {
	status := 403
	sdkErr := &tea.SDKError{
		Code:       tea.String("AccessDenied"),
		StatusCode: &status,
		Message:    tea.String("cross-account pass role is not allowed"),
	}
	d := ExtractErrorDetails(sdkErr)
	assert.True(t, d.HasSDKError)
	assert.Equal(t, "AccessDenied", d.Code)
	assert.Equal(t, 403, d.StatusCode)
	assert.Equal(t, "cross-account pass role is not allowed", d.Message)
}

func TestExtractErrorDetails_WrappedSDKError(t *testing.T) {
	// pkg/fnf wraps SDK errors with fmt.Errorf("...: %w", err); make sure
	// the chain is still walkable via errors.As.
	status := 412
	sdkErr := &tea.SDKError{
		Code:       tea.String("FlowAlreadyPublished"),
		StatusCode: &status,
		Message:    tea.String("already published"),
	}
	wrapped := fmt.Errorf("failed to publish flow version: %w", sdkErr)

	d := ExtractErrorDetails(wrapped)
	assert.True(t, d.HasSDKError)
	assert.Equal(t, "FlowAlreadyPublished", d.Code)
	assert.Equal(t, 412, d.StatusCode)
}

func TestExtractErrorDetails_SDKErrorWithNilStatusCode(t *testing.T) {
	sdkErr := &tea.SDKError{
		Code:    tea.String("InvalidArgument"),
		Message: tea.String("bad input"),
		// StatusCode intentionally nil
	}
	d := ExtractErrorDetails(sdkErr)
	assert.True(t, d.HasSDKError)
	assert.Equal(t, "InvalidArgument", d.Code)
	assert.Equal(t, 0, d.StatusCode,
		"StatusCode must be 0 when SDKError leaves the pointer nil; callers can detect this via the zero value")
}

func TestExtractErrorDetails_SDKErrorEmpty(t *testing.T) {
	// Edge case: a zero-value SDKError. Should still flag HasSDKError=true
	// so callers don't mistake it for a non-SDK error.
	d := ExtractErrorDetails(&tea.SDKError{})
	assert.True(t, d.HasSDKError)
	assert.Empty(t, d.Code)
	assert.Equal(t, 0, d.StatusCode)
}
