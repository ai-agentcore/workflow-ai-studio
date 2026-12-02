package conversion

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	yamlv3 "gopkg.in/yaml.v3"

	ferrors "example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/util/errors"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

// MockDSLConverterFCClient is a mock implementation of dslConverterFCClient
type MockDSLConverterFCClient struct {
	mock.Mock
}

func (m *MockDSLConverterFCClient) convertDifyDSL(ctx context.Context, req *fcConvertRequest) (*fcConvertResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fcConvertResponse), args.Error(1)
}

// TestNewConversionService tests service creation with FC client
func TestNewConversionService(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)

	service, err := NewConversionService(mockFCClient)

	require.NoError(t, err)
	require.NotNil(t, service)
	impl, ok := service.(*conversionServiceImpl)
	require.True(t, ok)
	assert.NotNil(t, impl.fcClient)
	assert.NotNil(t, impl.logger)
}

// TestNewConversionServiceWithInvoker tests service creation with SystemFunctionInvoker
func TestNewConversionServiceWithInvoker(t *testing.T) {
	mockInvoker := new(MockSystemFunctionInvoker)
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())

	service, err := NewConversionServiceWithInvoker(mockInvoker, "test-function", logger)

	require.NoError(t, err)
	require.NotNil(t, service)
}

// TestNewConversionServiceWithInvoker_InvalidParams tests error handling for invalid parameters
func TestNewConversionServiceWithInvoker_InvalidParams(t *testing.T) {
	logger, _ := zlogger.NewZerologLogger(zlogger.DefaultConfig())

	t.Run("NilInvoker_ReturnsError", func(t *testing.T) {
		_, err := NewConversionServiceWithInvoker(nil, "test-function", logger)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invoker is required")
	})

	t.Run("EmptyFunctionName_ReturnsError", func(t *testing.T) {
		mockInvoker := new(MockSystemFunctionInvoker)
		_, err := NewConversionServiceWithInvoker(mockInvoker, "", logger)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "functionName is required")
	})
}

// ---- ConvertFlowDSL tests ----

func TestConvertFlowDSL_EncodingNone(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)

	rawDSL := `{"app": {"name": "Test Workflow"}}`
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{
			Provider: "dify",
			Content:  rawDSL,
			Encoding: "",
		},
	}

	expectedBase64 := base64.StdEncoding.EncodeToString([]byte(rawDSL))
	desc := "Test description"
	mode := "chat"
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.MatchedBy(func(req *fcConvertRequest) bool {
		return req.DifyDSLBase64 == expectedBase64 && !req.Compressed
	})).Return(&fcConvertResponse{
		FlowName:        "test-workflow",
		FlowDescription: &desc,
		FlowMode:        &mode,
		FlowDefinition:  "Type: StateMachine\nName: test-workflow\nSpecVersion: v1\nStates: []",
	}, nil)

	result, err := service.ConvertFlowDSL(context.Background(), input)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "test-workflow", result.Flow.FlowName)
	assert.Equal(t, "Test description", *result.Flow.Description)
	assert.Contains(t, result.Flow.Tags, "source:dify")
	assert.Contains(t, result.Flow.Tags, "mode:chat")
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_EncodingBase64(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)

	rawDSL := `{"app": {"name": "Test"}}`
	base64DSL := base64.StdEncoding.EncodeToString([]byte(rawDSL))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{
			Provider: "dify",
			Content:  base64DSL,
			Encoding: "base64",
		},
	}

	mockFCClient.On("convertDifyDSL", mock.Anything, mock.MatchedBy(func(req *fcConvertRequest) bool {
		return req.DifyDSLBase64 == base64DSL && !req.Compressed
	})).Return(&fcConvertResponse{
		AIStudioDSL:    map[string]interface{}{},
		FlowDefinition: "version: v1",
	}, nil)

	result, err := service.ConvertFlowDSL(context.Background(), input)

	require.NoError(t, err)
	require.NotNil(t, result)
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_EncodingBase64Gzip(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)

	compressedDSL := "H4sIAAAAAAAA"
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{
			Provider: "dify",
			Content:  compressedDSL,
			Encoding: "base64+gzip",
		},
	}

	mockFCClient.On("convertDifyDSL", mock.Anything, mock.MatchedBy(func(req *fcConvertRequest) bool {
		return req.DifyDSLBase64 == compressedDSL && req.Compressed
	})).Return(&fcConvertResponse{
		AIStudioDSL:    map[string]interface{}{},
		FlowDefinition: "version: v1",
	}, nil)

	result, err := service.ConvertFlowDSL(context.Background(), input)

	require.NoError(t, err)
	require.NotNil(t, result)
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_InvalidBase64(t *testing.T) {
	service, _ := NewConversionService(new(MockDSLConverterFCClient))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: "!!!invalid-base64!!!", Encoding: "base64"},
	}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "invalid base64 DSL content")
}

func TestConvertFlowDSL_UnsupportedEncoding(t *testing.T) {
	service, _ := NewConversionService(new(MockDSLConverterFCClient))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: "test", Encoding: "unsupported"},
	}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unsupported dslSource.encoding")
}

func TestConvertFlowDSL_UnsupportedProvider(t *testing.T) {
	service, _ := NewConversionService(new(MockDSLConverterFCClient))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "n8n", Content: `{"app": {"name": "Test"}}`},
	}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "unsupported DSL provider")
}

func TestConvertFlowDSL_FCInvocationError(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {}}`},
	}
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(nil, assert.AnError)
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *ferrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, ferrors.ErrorCodeServiceUnavailable.Code, appErr.ErrCode.Code)
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_EmptyFlowDefinition(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {}}`},
	}
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
		FlowDefinition: "", ConversionError: "conversion failed",
	}, nil)
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "Flow definition conversion failed")
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_SuccessWithCompatibilityCheckDisabled(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)
	disabled := false
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
		Options:   ConversionOptions{CompatibilityCheck: &disabled},
	}
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.MatchedBy(func(req *fcConvertRequest) bool {
		return !req.CompatibilityCheck
	})).Return(&fcConvertResponse{FlowDefinition: "version: v1"}, nil)
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, result)
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_EncodingNone_InvalidJSON(t *testing.T) {
	service, _ := NewConversionService(new(MockDSLConverterFCClient))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: "this is not valid json", Encoding: ""},
	}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *ferrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, ferrors.ErrorCodeValidationFailed.Code, appErr.ErrCode.Code)
}

func TestConvertFlowDSL_EncodingNone_NullJSON(t *testing.T) {
	service, _ := NewConversionService(new(MockDSLConverterFCClient))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: "null", Encoding: ""},
	}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *ferrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, ferrors.ErrorCodeValidationFailed.Code, appErr.ErrCode.Code)
}

func TestConvertFlowDSL_InvalidBase64Gzip(t *testing.T) {
	service, _ := NewConversionService(new(MockDSLConverterFCClient))
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: "!!!invalid-base64!!!", Encoding: "base64+gzip"},
	}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	var appErr *ferrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, ferrors.ErrorCodeBadRequest.Code, appErr.ErrCode.Code)
}

func TestConvertFlowDSL_WithToolsetInstallations(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
	}
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
		FlowDefinition:       "version: v1",
		ToolsetInstallations: []ToolsetInstallation{{Name: "google", Spec: map[string]interface{}{"type": "DifyPlugin"}}},
		PluginErrors:         []PluginError{{ProviderName: "langgenius/google", Reason: "not installed"}},
	}, nil)
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.NoError(t, err)
	assert.Len(t, result.ToolsetInstallations, 1)
	assert.Len(t, result.PluginErrors, 1)
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_WithConversionPlan(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
	}
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
		FlowDefinition: "version: v1",
		ConversionPlan: &ConversionPlan{Summary: ConversionSummary{TotalNodes: 5, CompatibleNodes: 3}},
	}, nil)
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, result.ConversionPlan)
	assert.Equal(t, 5, result.ConversionPlan.Summary.TotalNodes)
	mockFCClient.AssertExpectations(t)
}

func TestNewDisabledConversionService(t *testing.T) {
	service := NewDisabledConversionService()
	assert.NotNil(t, service)
	_, ok := service.(*disabledConversionService)
	require.True(t, ok)
}

func TestDisabledConversionService_ConvertFlowDSL(t *testing.T) {
	service := NewDisabledConversionService()
	input := &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: "test"}}
	result, err := service.ConvertFlowDSL(context.Background(), input)
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "DSL conversion feature is not available")
}

// ---- Utility function tests ----

func TestBuildEnvironmentConfiguration(t *testing.T) {
	t.Run("EmptyVars_ReturnsNil", func(t *testing.T) {
		assert.Nil(t, buildEnvironmentConfiguration([]fcEnvVar{}))
	})
	t.Run("NilVars_ReturnsNil", func(t *testing.T) {
		assert.Nil(t, buildEnvironmentConfiguration(nil))
	})
	t.Run("ValidVars_ReturnsConfiguration", func(t *testing.T) {
		result := buildEnvironmentConfiguration([]fcEnvVar{
			{Key: "API_KEY", Value: "secret123"},
			{Key: "REGION", Value: "cn-hangzhou"},
		})
		require.NotNil(t, result)
		assert.Len(t, result.Variables, 2)
		assert.Equal(t, "API_KEY", result.Variables[0].Name)
	})
	t.Run("EmptyKey_SkipsEntry", func(t *testing.T) {
		result := buildEnvironmentConfiguration([]fcEnvVar{
			{Key: "VALID", Value: "v"}, {Key: "", Value: "ignored"},
		})
		require.NotNil(t, result)
		assert.Len(t, result.Variables, 1)
	})
}

func TestBuildTags(t *testing.T) {
	t.Run("WithMode", func(t *testing.T) {
		mode := "chat"
		result := buildTags(&mode)
		assert.Contains(t, result, "source:dify")
		assert.Contains(t, result, "mode:chat")
	})
	t.Run("NilMode", func(t *testing.T) {
		assert.Equal(t, []string{"source:dify"}, buildTags(nil))
	})
	t.Run("EmptyMode", func(t *testing.T) {
		mode := ""
		assert.Equal(t, []string{"source:dify"}, buildTags(&mode))
	})
}

// ---- postProcessDefinition flowName replacement tests ----

func TestPostProcessDefinition_FlowNameReplacement(t *testing.T) {
	base := "Type: StateMachine\nName: original-flow\nSpecVersion: v1\nStates:\n  - Name: Start\n    Type: Pass\n    End: true\nStartAt: Start\n"
	svc := &conversionServiceImpl{logger: zlogger.Global()}

	t.Run("ReplacesTopLevelName", func(t *testing.T) {
		flowName := "my-new-flow"
		opts := ConversionOptions{FlowName: &flowName}
		result, resultFlowName, err := svc.postProcessDefinition(base, opts, "original-flow")
		require.NoError(t, err)
		assert.Equal(t, "my-new-flow", resultFlowName)
		assert.Contains(t, result, "Name: my-new-flow\n")
		assert.NotContains(t, result, "Name: original-flow")
		assert.Contains(t, result, "Type: StateMachine")
		assert.Contains(t, result, "Name: Start")
	})

	t.Run("ChineseFlowName", func(t *testing.T) {
		flowName := "我的工作流"
		opts := ConversionOptions{FlowName: &flowName}
		result, resultFlowName, err := svc.postProcessDefinition(base, opts, "original-flow")
		require.NoError(t, err)
		assert.Equal(t, "我的工作流", resultFlowName)
		assert.Contains(t, result, "Name: 我的工作流\n")
	})

	t.Run("NameWithHyphensAndNumbers", func(t *testing.T) {
		flowName := "flow-v2-20260101"
		opts := ConversionOptions{FlowName: &flowName}
		result, resultFlowName, err := svc.postProcessDefinition(base, opts, "original-flow")
		require.NoError(t, err)
		assert.Equal(t, "flow-v2-20260101", resultFlowName)
		assert.Contains(t, result, "Name: flow-v2-20260101\n")
	})

	t.Run("NoFlowNameOption_UsesOriginal", func(t *testing.T) {
		result, resultFlowName, err := svc.postProcessDefinition(base, ConversionOptions{}, "original-flow")
		require.NoError(t, err)
		assert.Equal(t, "original-flow", resultFlowName)
		assert.Contains(t, result, "Name: original-flow")
	})

	t.Run("InvalidYAML_ReturnsError", func(t *testing.T) {
		invalidDef := "invalid YAML: [unclosed"
		flowName := "new-name"
		opts := ConversionOptions{FlowName: &flowName}
		result, resultFlowName, err := svc.postProcessDefinition(invalidDef, opts, "original")
		require.Error(t, err)
		assert.Equal(t, invalidDef, result)
		assert.Equal(t, "original", resultFlowName)
		assert.Contains(t, err.Error(), "failed to parse definition as YAML")
	})

	t.Run("NestedNameNotReplaced", func(t *testing.T) {
		flowName := "replaced"
		opts := ConversionOptions{FlowName: &flowName}
		result, _, err := svc.postProcessDefinition(base, opts, "original-flow")
		require.NoError(t, err)
		// State-level "Name: Start" should remain
		assert.Contains(t, result, "Name: Start")
		// Only the top-level Name should be "replaced"
		lines := strings.Split(result, "\n")
		topNameCount := 0
		for _, line := range lines {
			if line == "Name: replaced" {
				topNameCount++
			}
		}
		assert.Equal(t, 1, topNameCount)
	})

	t.Run("RootIsSequence_LogsWarnButNoError", func(t *testing.T) {
		// YAML 合法但根节点是 sequence（非 mapping），yamlDocRoot 返回 nil。
		// postProcessDefinition 应记录 Warn 日志，不返回错误，flowName 保持原值不变。
		sequenceDef := "- foo\n- bar\n"
		flowName := "new-name"
		opts := ConversionOptions{FlowName: &flowName}
		result, resultFlowName, err := svc.postProcessDefinition(sequenceDef, opts, "original")
		require.NoError(t, err)
		assert.Equal(t, "original", resultFlowName, "flowName should remain original when root is not a mapping")
		assert.Equal(t, sequenceDef, result, "definition should be unchanged (round-trip only)")
	})
}

// ---- FlowName options in ConvertFlowDSL ----

func TestConvertFlowDSL_WithFlowNameOptions(t *testing.T) {
	t.Run("FlowNameNil_UsesFCFlowName", func(t *testing.T) {
		mockFCClient := new(MockDSLConverterFCClient)
		service, _ := NewConversionService(mockFCClient)
		input := &ConvertFlowDSLInput{
			DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
			Options:   ConversionOptions{FlowName: nil},
		}
		mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
			FlowDefinition: "Type: StateMachine\nName: fc-flow-name\nSpecVersion: v1\nStates:\n  - Name: Start\n    Type: Pass\n    End: true\nStartAt: Start\n",
			FlowName:       "fc-flow-name",
		}, nil)
		result, err := service.ConvertFlowDSL(context.Background(), input)
		require.NoError(t, err)
		assert.Equal(t, "fc-flow-name", result.Flow.FlowName)
		assert.Contains(t, result.Flow.Definition, "Name: fc-flow-name")
	})

	t.Run("FlowNameEmpty_UsesFCFlowName", func(t *testing.T) {
		mockFCClient := new(MockDSLConverterFCClient)
		service, _ := NewConversionService(mockFCClient)
		emptyFlowName := ""
		input := &ConvertFlowDSLInput{
			DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
			Options:   ConversionOptions{FlowName: &emptyFlowName},
		}
		mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
			FlowDefinition: "Type: StateMachine\nName: fc-flow-name\nSpecVersion: v1\nStates:\n  - Name: Start\n    Type: Pass\n    End: true\nStartAt: Start\n",
			FlowName:       "fc-flow-name",
		}, nil)
		result, err := service.ConvertFlowDSL(context.Background(), input)
		require.NoError(t, err)
		assert.Equal(t, "fc-flow-name", result.Flow.FlowName)
	})

	t.Run("FlowNameValid_OverridesFCFlowName", func(t *testing.T) {
		mockFCClient := new(MockDSLConverterFCClient)
		service, _ := NewConversionService(mockFCClient)
		customFlowName := "my-custom-flow"
		input := &ConvertFlowDSLInput{
			DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
			Options:   ConversionOptions{FlowName: &customFlowName},
		}
		mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
			FlowDefinition: "Type: StateMachine\nName: fc-flow-name\nSpecVersion: v1\nStates:\n  - Name: Start\n    Type: Pass\n    End: true\nStartAt: Start\n",
			FlowName:       "fc-flow-name",
		}, nil)
		result, err := service.ConvertFlowDSL(context.Background(), input)
		require.NoError(t, err)
		assert.Equal(t, "my-custom-flow", result.Flow.FlowName)
		assert.Contains(t, result.Flow.Definition, "Name: my-custom-flow")
		assert.NotContains(t, result.Flow.Definition, "Name: fc-flow-name")
	})

	t.Run("FlowNameChinese_OverridesFCFlowName", func(t *testing.T) {
		mockFCClient := new(MockDSLConverterFCClient)
		service, _ := NewConversionService(mockFCClient)
		chineseFlowName := "我的工作流"
		input := &ConvertFlowDSLInput{
			DSLSource: DSLSource{Provider: "dify", Content: `{"app": {"name": "Test"}}`},
			Options:   ConversionOptions{FlowName: &chineseFlowName},
		}
		mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
			FlowDefinition: "Type: StateMachine\nName: fc-flow-name\nSpecVersion: v1\nStates:\n  - Name: Start\n    Type: Pass\n    End: true\nStartAt: Start\n",
			FlowName:       "fc-flow-name",
		}, nil)
		result, err := service.ConvertFlowDSL(context.Background(), input)
		require.NoError(t, err)
		assert.Equal(t, "我的工作流", result.Flow.FlowName)
		assert.Contains(t, result.Flow.Definition, "Name: 我的工作流")
	})
}

// ---- yaml.Node round-trip tests ----

func TestYamlNodeRoundTrip_PreservesStructure(t *testing.T) {
	def := `Type: StateMachine
Name: test-flow
SpecVersion: v1
States:
  - Name: LLM
    Type: Task
    Action: 'OpenAI:ChatCompletions'
    Parameters:
      model: qwen3.5-plus
      baseUrl: ""
      apiKey: ""
    End: true
StartAt: LLM
Annotations:
  DraggableFlowSpec: \{"nodes":[\{"id":"123","type":"custom"\}],"edges":[]\}
  CheckSum: abc123
`
	svc := &conversionServiceImpl{logger: zlogger.Global()}
	flowName := "test-flow"
	opts := ConversionOptions{FlowName: &flowName}
	result, _, err := svc.postProcessDefinition(def, opts, "test-flow")
	require.NoError(t, err)
	assert.Equal(t, def, result, "round-trip with unchanged name should preserve definition exactly")
}

func TestBuildEnvironmentConfiguration_AllEmptyKeys(t *testing.T) {
	envVars := []fcEnvVar{
		{Key: "", Value: "ignored1"},
		{Key: "", Value: "ignored2"},
	}
	result := buildEnvironmentConfiguration(envVars)
	assert.Nil(t, result, "should return nil when all keys are empty")
}

func TestConvertFlowDSL_AppErrorPropagation(t *testing.T) {
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)

	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {}}`},
	}

	// Simulate an AppError from FC client
	appErr := ferrors.NewBadRequestError("invalid DSL format")
	mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(nil, appErr)

	result, err := service.ConvertFlowDSL(context.Background(), input)

	require.Error(t, err)
	assert.Nil(t, result)
	// Should propagate the original AppError, not wrap it in 503
	var returnedAppErr *ferrors.AppError
	require.ErrorAs(t, err, &returnedAppErr)
	assert.Equal(t, ferrors.ErrorCodeBadRequest.Code, returnedAppErr.ErrCode.Code)
	mockFCClient.AssertExpectations(t)
}

func TestConvertFlowDSL_InvalidYAMLRejectedWithNameOverride(t *testing.T) {
	// 流程名覆盖失败后，仍必须校验原定义并拒绝非法 YAML。
	mockFCClient := new(MockDSLConverterFCClient)
	service, _ := NewConversionService(mockFCClient)

	mockFCClient.On("convertDifyDSL", mock.Anything, mock.Anything).Return(&fcConvertResponse{
		FlowDefinition: "invalid YAML: [unclosed",
		FlowName:       "original-flow",
	}, nil)

	overrideName := "new-flow"
	input := &ConvertFlowDSLInput{
		DSLSource: DSLSource{Provider: "dify", Content: `{"app": {}}`},
		Options:   ConversionOptions{FlowName: &overrideName},
	}

	result, err := service.ConvertFlowDSL(context.Background(), input)

	// Standalone conversion fails closed when the definition cannot be checked.
	require.ErrorContains(t, err, "invalid definition")
	require.Nil(t, result)
	mockFCClient.AssertExpectations(t)
}

func TestYamlDocRoot_DocumentNode(t *testing.T) {
	doc := &yamlv3.Node{
		Kind: yamlv3.DocumentNode,
		Content: []*yamlv3.Node{
			{Kind: yamlv3.MappingNode},
		},
	}
	result := yamlDocRoot(doc)
	require.NotNil(t, result)
	assert.Equal(t, yamlv3.MappingNode, result.Kind)
}

func TestYamlDocRoot_MappingNodeDirectly(t *testing.T) {
	doc := &yamlv3.Node{Kind: yamlv3.MappingNode}
	result := yamlDocRoot(doc)
	require.NotNil(t, result)
	assert.Equal(t, doc, result)
}

func TestYamlDocRoot_InvalidType(t *testing.T) {
	doc := &yamlv3.Node{Kind: yamlv3.ScalarNode}
	result := yamlDocRoot(doc)
	assert.Nil(t, result)
}

func TestYamlDocRoot_EmptyDocument(t *testing.T) {
	doc := &yamlv3.Node{Kind: yamlv3.DocumentNode, Content: []*yamlv3.Node{}}
	result := yamlDocRoot(doc)
	assert.Nil(t, result)
}
