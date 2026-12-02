package conversion

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

// MockSystemFunctionInvoker is a mock implementation of SystemFunctionInvoker
type MockSystemFunctionInvoker struct {
	mock.Mock
}

func (m *MockSystemFunctionInvoker) InvokeFunctionSync(ctx context.Context, functionName string, payload interface{}) ([]byte, error) {
	args := m.Called(ctx, functionName, payload)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]byte), args.Error(1)
}

// TestTruncateString tests the string truncation helper
func TestTruncateString(t *testing.T) {
	t.Run("ShortString_NotTruncated", func(t *testing.T) {
		input := "short"
		result := truncateString(input, 100)
		assert.Equal(t, "short", result)
	})

	t.Run("LongString_Truncated", func(t *testing.T) {
		input := strings.Repeat("a", 300)
		result := truncateString(input, 200)
		assert.Equal(t, 215, len(result)) // 200 + "... (truncated)" (15 chars)
		assert.True(t, strings.HasSuffix(result, "... (truncated)"))
	})

	t.Run("ExactLength_NotTruncated", func(t *testing.T) {
		input := strings.Repeat("a", 200)
		result := truncateString(input, 200)
		assert.Equal(t, input, result)
	})
}

// TestNewDSLConverterFCClient tests FC client creation
func TestNewDSLConverterFCClient(t *testing.T) {
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	mockInvoker := new(MockSystemFunctionInvoker)

	client, err := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	require.NoError(t, err)
	require.NotNil(t, client)
	impl, ok := client.(*dslConverterFCClientImpl)
	require.True(t, ok)
	assert.Equal(t, "test-function", impl.functionName)
}

// TestNewDSLConverterFCClient_InvalidParams tests error handling for invalid parameters
func TestNewDSLConverterFCClient_InvalidParams(t *testing.T) {
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())

	t.Run("NilInvoker_ReturnsError", func(t *testing.T) {
		_, err := newDSLConverterFCClient(nil, "test-function", logger)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invoker is required")
	})

	t.Run("EmptyFunctionName_ReturnsError", func(t *testing.T) {
		mockInvoker := new(MockSystemFunctionInvoker)
		_, err := newDSLConverterFCClient(mockInvoker, "", logger)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "functionName is required")
	})
}

// TestConvertDifyDSL_Success tests successful DSL conversion
func TestConvertDifyDSL_Success(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	client, _ := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	req := &fcConvertRequest{
		DifyDSLBase64:      "dGVzdA==",
		Compressed:         false,
		CompatibilityCheck: true,
	}

	expectedResponse := fcFunctionResponse{
		Success: true,
		Data: &fcConvertResponse{
			AIStudioDSL:    map[string]interface{}{},
			FlowDefinition: "version: v1",
		},
	}
	responseBytes, _ := json.Marshal(expectedResponse)

	mockInvoker.On("InvokeFunctionSync", mock.Anything, "test-function", mock.MatchedBy(func(payload interface{}) bool {
		payloadMap := payload.(map[string]interface{})
		return payloadMap["function"] == "convert"
	})).Return(responseBytes, nil)

	result, err := client.convertDifyDSL(context.Background(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "version: v1", result.FlowDefinition)
	mockInvoker.AssertExpectations(t)
}

// TestConvertDifyDSL_FCInvocationError tests error handling when FC invocation fails
func TestConvertDifyDSL_FCInvocationError(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	client, _ := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	req := &fcConvertRequest{
		DifyDSLBase64: "dGVzdA==",
	}

	mockInvoker.On("InvokeFunctionSync", mock.Anything, "test-function", mock.Anything).
		Return(nil, assert.AnError)

	result, err := client.convertDifyDSL(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "DSL converter service invocation failed")
	mockInvoker.AssertExpectations(t)
}

// TestConvertDifyDSL_FCReturnsError tests error handling when FC function returns error
func TestConvertDifyDSL_FCReturnsError(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	client, _ := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	req := &fcConvertRequest{
		DifyDSLBase64: "dGVzdA==",
	}

	errorResponse := fcFunctionResponse{
		Success:  false,
		ErrorMsg: "Conversion failed: invalid DSL",
	}
	responseBytes, _ := json.Marshal(errorResponse)

	mockInvoker.On("InvokeFunctionSync", mock.Anything, "test-function", mock.Anything).
		Return(responseBytes, nil)

	result, err := client.convertDifyDSL(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "DSL conversion failed")
	mockInvoker.AssertExpectations(t)
}

// TestConvertDifyDSL_EmptyData tests error handling when FC returns empty data
func TestConvertDifyDSL_EmptyData(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	client, _ := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	req := &fcConvertRequest{
		DifyDSLBase64: "dGVzdA==",
	}

	emptyResponse := fcFunctionResponse{
		Success: true,
		Data:    nil,
	}
	responseBytes, _ := json.Marshal(emptyResponse)

	mockInvoker.On("InvokeFunctionSync", mock.Anything, "test-function", mock.Anything).
		Return(responseBytes, nil)

	result, err := client.convertDifyDSL(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "empty result")
	mockInvoker.AssertExpectations(t)
}

// TestConvertDifyDSL_InvalidJSONResponse tests error handling for invalid JSON response
func TestConvertDifyDSL_InvalidJSONResponse(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	client, _ := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	req := &fcConvertRequest{
		DifyDSLBase64: "dGVzdA==",
	}

	mockInvoker.On("InvokeFunctionSync", mock.Anything, "test-function", mock.Anything).
		Return([]byte("{invalid json"), nil)

	result, err := client.convertDifyDSL(context.Background(), req)

	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid response format")
	mockInvoker.AssertExpectations(t)
}

// TestConvertDifyDSL_WithIncludeAiStudioDslFalse verifies that includeAiStudioDsl is set to false
func TestConvertDifyDSL_WithIncludeAiStudioDslFalse(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())
	client, _ := newDSLConverterFCClient(mockInvoker, "test-function", logger)

	req := &fcConvertRequest{
		DifyDSLBase64: "dGVzdA==",
	}

	mockInvoker.On("InvokeFunctionSync", mock.Anything, "test-function", mock.MatchedBy(func(payload interface{}) bool {
		payloadMap := payload.(map[string]interface{})
		params := payloadMap["params"].(map[string]interface{})
		return params["includeAiStudioDsl"] == false
	})).Return([]byte(`{"success":true,"data":{"flowDefinition":"v1"}}`), nil)

	result, err := client.convertDifyDSL(context.Background(), req)

	require.NoError(t, err)
	require.NotNil(t, result)
	mockInvoker.AssertExpectations(t)
}
