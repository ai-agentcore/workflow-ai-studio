package fnf

import (
	"errors"

	"github.com/alibabacloud-go/tea/tea"
)

// ErrorDetails captures the structured fields of an FnF/Aliyun SDK error.
//
// All fields may be zero-valued when HasSDKError is false; callers should
// branch on HasSDKError to decide whether to trust StatusCode/Code or fall
// back to substring matching against the original error string.
type ErrorDetails struct {
	// Code is the FnF error identifier (e.g. "AccessDenied",
	// "FlowAlreadyPublished"). Empty when the error chain does not carry
	// a *tea.SDKError or the SDK left it unset.
	Code string
	// StatusCode is the HTTP status FnF returned alongside the error.
	// Zero when no SDKError is present or its StatusCode pointer is nil.
	StatusCode int
	// Message is the upstream error message. Empty when no SDKError is
	// present or the SDK left it unset.
	Message string
	// HasSDKError is true when the error chain contains a non-nil
	// *tea.SDKError. Use this rather than `Code != ""` to distinguish
	// "no SDK error" from "SDK error with empty code".
	HasSDKError bool
}

// ExtractErrorDetails walks the error chain looking for a *tea.SDKError and
// pulls Code/StatusCode/Message off it.
//
// FnF (and other Aliyun services) return errors as *tea.SDKError carrying the
// upstream HTTP status. Callers should always prefer this structured data
// over substring matching on err.Error(), and only fall back to substring
// detection when HasSDKError is false (e.g. an upstream layer flattened the
// error to a string without preserving the type via %w).
func ExtractErrorDetails(err error) ErrorDetails {
	if err == nil {
		return ErrorDetails{}
	}
	var sdkErr *tea.SDKError
	if !errors.As(err, &sdkErr) || sdkErr == nil {
		return ErrorDetails{}
	}
	d := ErrorDetails{
		Code:        tea.StringValue(sdkErr.Code),
		Message:     tea.StringValue(sdkErr.Message),
		HasSDKError: true,
	}
	if sdkErr.StatusCode != nil {
		d.StatusCode = *sdkErr.StatusCode
	}
	return d
}
