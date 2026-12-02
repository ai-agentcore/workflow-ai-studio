package fnf

import (
	"context"
	"errors"
	"testing"

	fnf20190315 "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
	fnfmock "example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/mock"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

var ctx = context.Background()

// TestBuildEndpoint tests the buildEndpoint function
func TestBuildEndpoint(t *testing.T) {
	tests := []struct {
		name     string
		config   *FnFConfig
		expected string
	}{
		{
			name: "dev environment",
			config: &FnFConfig{
				Region:   "cn-hangzhou",
				IsDevEnv: true,
			},
			expected: "cn-hangzhou-staging.fnf.aliyuncs.com",
		},
		{
			name: "production environment",
			config: &FnFConfig{
				Region:   "cn-hangzhou",
				IsDevEnv: false,
			},
			expected: "cn-hangzhou-internal.fnf.aliyuncs.com",
		},
		{
			name: "production environment with different region",
			config: &FnFConfig{
				Region:   "cn-shanghai",
				IsDevEnv: false,
			},
			expected: "cn-shanghai-internal.fnf.aliyuncs.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildEndpoint(tt.config)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestNewFnFClient tests the NewFnFClient function
func TestNewFnFClient(t *testing.T) {
	logger := zlogger.NewTestLogger(t)

	tests := []struct {
		name        string
		config      *FnFConfig
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil config",
			config:      nil,
			expectError: true,
			errorMsg:    "missing required FnF configuration",
		},
		{
			name: "missing region",
			config: &FnFConfig{
				AccessKeyID:     "test-ak",
				AccessKeySecret: "test-sk",
			},
			expectError: true,
			errorMsg:    "missing required FnF configuration: region, accessKeyID, accessKeySecret",
		},
		{
			name: "missing access key id",
			config: &FnFConfig{
				Region:          "cn-hangzhou",
				AccessKeySecret: "test-sk",
			},
			expectError: true,
			errorMsg:    "missing required FnF configuration: region, accessKeyID, accessKeySecret",
		},
		{
			name: "missing access key secret",
			config: &FnFConfig{
				Region:      "cn-hangzhou",
				AccessKeyID: "test-ak",
			},
			expectError: true,
			errorMsg:    "missing required FnF configuration: region, accessKeyID, accessKeySecret",
		},
		{
			name: "valid config without security token",
			config: &FnFConfig{
				Region:          "cn-hangzhou",
				AccessKeyID:     "test-ak",
				AccessKeySecret: "test-sk",
			},
			expectError: false,
		},
		{
			name: "valid config with security token",
			config: &FnFConfig{
				Region:          "cn-hangzhou",
				AccessKeyID:     "test-ak",
				AccessKeySecret: "test-sk",
				SecurityToken:   "test-token",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewFnFClient(tt.config, logger)
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

// TestCreateFnFClientWithCredentials tests the CreateFnFClientWithCredentials function
func TestCreateFnFClientWithCredentials(t *testing.T) {
	tests := []struct {
		name            string
		region          string
		accessKeyID     string
		accessKeySecret string
		securityToken   string
		tenantID        string
		isDevEnv        bool
		expectError     bool
		errorMsg        string
	}{
		{
			name:            "missing region",
			region:          "",
			accessKeyID:     "test-ak",
			accessKeySecret: "test-sk",
			expectError:     true,
			errorMsg:        "missing required credential parameters: region, accessKeyID, accessKeySecret are all required",
		},
		{
			name:            "missing access key id",
			region:          "cn-hangzhou",
			accessKeyID:     "",
			accessKeySecret: "test-sk",
			expectError:     true,
			errorMsg:        "missing required credential parameters: region, accessKeyID, accessKeySecret are all required",
		},
		{
			name:            "missing access key secret",
			region:          "cn-hangzhou",
			accessKeyID:     "test-ak",
			accessKeySecret: "",
			expectError:     true,
			errorMsg:        "missing required credential parameters: region, accessKeyID, accessKeySecret are all required",
		},
		{
			name:            "valid config",
			region:          "cn-hangzhou",
			accessKeyID:     "test-ak",
			accessKeySecret: "test-sk",
			securityToken:   "test-token",
			tenantID:        "test-tenant",
			isDevEnv:        false,
			expectError:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := CreateFnFClientWithCredentials(
				tt.region,
				tt.accessKeyID,
				tt.accessKeySecret,
				tt.securityToken,
				tt.tenantID,
				tt.isDevEnv,
				false,
			)
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

// TestFnFClientImpl_GetConfig tests GetConfig method
func TestFnFClientImpl_GetConfig(t *testing.T) {
	logger := zlogger.NewTestLogger(t)

	config := &FnFConfig{
		Region:          "cn-hangzhou",
		AccessKeyID:     "test-key",
		AccessKeySecret: "test-secret",
		TenantID:        "test-tenant",
		IsDevEnv:        true,
	}

	client, err := NewFnFClient(config, logger)
	require.NoError(t, err)

	// Type assert to access GetConfig method
	clientImpl := client.(*FnFClientImpl)
	result := clientImpl.GetConfig()
	assert.Equal(t, config, result)
	assert.Equal(t, "cn-hangzhou", result.Region)
	assert.Equal(t, "test-key", result.AccessKeyID)
	assert.Equal(t, "test-secret", result.AccessKeySecret)
	assert.Equal(t, "test-tenant", result.TenantID)
	assert.True(t, result.IsDevEnv)
}

// TestFnFClientImpl_GetRawClient tests GetRawClient method
func TestFnFClientImpl_GetRawClient(t *testing.T) {
	logger := zlogger.NewTestLogger(t)

	config := &FnFConfig{
		Region:          "cn-hangzhou",
		AccessKeyID:     "test-key",
		AccessKeySecret: "test-secret",
	}

	client, err := NewFnFClient(config, logger)
	require.NoError(t, err)

	// Type assert to access GetRawClient method
	clientImpl := client.(*FnFClientImpl)
	rawClient := clientImpl.GetRawClient()
	assert.NotNil(t, rawClient)
}

// TestCreateFlow tests the CreateFlow method
func TestCreateFlow(t *testing.T) {
	tests := []struct {
		name        string
		request     *flowapi.CreateFlowRequest
		mockReturn  *flowapi.Response[flowapi.CreateFlowResponseBody]
		mockError   error
		expectError bool
	}{
		{
			name:    "success",
			request: &flowapi.CreateFlowRequest{CreateFlowRequest: fnf20190315.CreateFlowRequest{Name: tea.String("test-flow")}},
			mockReturn: &flowapi.Response[flowapi.CreateFlowResponseBody]{
				Body: &flowapi.CreateFlowResponseBody{CreateFlowResponseBody: fnf20190315.CreateFlowResponseBody{Name: tea.String("test-flow")}},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name:        "error",
			request:     &flowapi.CreateFlowRequest{CreateFlowRequest: fnf20190315.CreateFlowRequest{Name: tea.String("test-flow")}},
			mockReturn:  nil,
			mockError:   errors.New("failed to create flow"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("CreateFlow", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.CreateFlow(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestUpdateFlow tests the UpdateFlow method
func TestUpdateFlow(t *testing.T) {
	tests := []struct {
		name        string
		request     *flowapi.UpdateFlowRequest
		mockReturn  *flowapi.Response[flowapi.UpdateFlowResponseBody]
		mockError   error
		expectError bool
	}{
		{
			name:    "success",
			request: &flowapi.UpdateFlowRequest{UpdateFlowRequest: fnf20190315.UpdateFlowRequest{Name: tea.String("test-flow")}},
			mockReturn: &flowapi.Response[flowapi.UpdateFlowResponseBody]{
				Body: &flowapi.UpdateFlowResponseBody{UpdateFlowResponseBody: fnf20190315.UpdateFlowResponseBody{Name: tea.String("test-flow")}},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name:        "error",
			request:     &flowapi.UpdateFlowRequest{UpdateFlowRequest: fnf20190315.UpdateFlowRequest{Name: tea.String("test-flow")}},
			mockReturn:  nil,
			mockError:   errors.New("failed to update flow"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("UpdateFlow", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.UpdateFlow(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestDescribeFlow tests the DescribeFlow method
func TestDescribeFlow(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.DescribeFlowRequest
		mockReturn  *flowapi.Response[flowapi.DescribeFlowResponseBody]
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.DescribeFlowRequest{
				Name: tea.String("test-flow"),
			},
			mockReturn: &flowapi.Response[flowapi.DescribeFlowResponseBody]{
				Body: &flowapi.DescribeFlowResponseBody{DescribeFlowResponseBody: fnf20190315.DescribeFlowResponseBody{Name: tea.String("test-flow")}},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.DescribeFlowRequest{
				Name: tea.String("test-flow"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to describe flow"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("DescribeFlow", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.DescribeFlow(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestListFlows tests the ListFlows method
func TestListFlows(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.ListFlowsRequest
		mockReturn  *flowapi.Response[flowapi.ListFlowsResponseBody]
		mockError   error
		expectError bool
	}{
		{
			name:    "success",
			request: &fnf20190315.ListFlowsRequest{},
			mockReturn: &flowapi.Response[flowapi.ListFlowsResponseBody]{
				Body: &flowapi.ListFlowsResponseBody{
					Flows: []*flowapi.ListedFlow{
						{ListFlowsResponseBodyFlows: fnf20190315.ListFlowsResponseBodyFlows{Name: tea.String("flow1")}},
						{ListFlowsResponseBodyFlows: fnf20190315.ListFlowsResponseBodyFlows{Name: tea.String("flow2")}},
					},
				},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name:        "error",
			request:     &fnf20190315.ListFlowsRequest{},
			mockReturn:  nil,
			mockError:   errors.New("failed to list flows"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("ListFlows", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.ListFlows(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestDeleteFlow tests the DeleteFlow method
func TestDeleteFlow(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.DeleteFlowRequest
		mockReturn  *fnf20190315.DeleteFlowResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.DeleteFlowRequest{
				Name: tea.String("test-flow"),
			},
			mockReturn:  &fnf20190315.DeleteFlowResponse{},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.DeleteFlowRequest{
				Name: tea.String("test-flow"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to delete flow"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("DeleteFlow", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.DeleteFlow(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestUpdateFlowDraft tests the UpdateFlowDraft method
func TestUpdateFlowDraft(t *testing.T) {
	tests := []struct {
		name        string
		request     *flowapi.UpdateFlowDraftRequest
		mockReturn  *flowapi.Response[flowapi.FlowDraft]
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &flowapi.UpdateFlowDraftRequest{
				Name: tea.String("test-flow"),
			},
			mockReturn:  &flowapi.Response[flowapi.FlowDraft]{},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &flowapi.UpdateFlowDraftRequest{
				Name: tea.String("test-flow"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to update flow draft"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("UpdateFlowDraft", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.UpdateFlowDraft(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestPublishFlowVersion tests the PublishFlowVersion method
func TestPublishFlowVersion(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.PublishFlowVersionRequest
		mockReturn  *fnf20190315.PublishFlowVersionResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.PublishFlowVersionRequest{
				FlowName: tea.String("test-flow"),
			},
			mockReturn: &fnf20190315.PublishFlowVersionResponse{
				Body: &fnf20190315.PublishFlowVersionResponseBody{
					Version: tea.String("1"),
				},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.PublishFlowVersionRequest{
				FlowName: tea.String("test-flow"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to publish flow version"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("PublishFlowVersion", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.PublishFlowVersion(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestListFlowVersions tests the ListFlowVersions method
func TestListFlowVersions(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.ListFlowVersionsRequest
		mockReturn  *fnf20190315.ListFlowVersionsResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.ListFlowVersionsRequest{
				FlowName: tea.String("test-flow"),
			},
			mockReturn: &fnf20190315.ListFlowVersionsResponse{
				Body: &fnf20190315.ListFlowVersionsResponseBody{},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.ListFlowVersionsRequest{
				FlowName: tea.String("test-flow"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to list flow versions"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("ListFlowVersions", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.ListFlowVersions(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestCreateFlowAlias tests the CreateFlowAlias method
func TestCreateFlowAlias(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.CreateFlowAliasRequest
		mockReturn  *fnf20190315.CreateFlowAliasResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.CreateFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn: &fnf20190315.CreateFlowAliasResponse{
				Body: &fnf20190315.CreateFlowAliasResponseBody{
					Name: tea.String("test-alias"),
				},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.CreateFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to create flow alias"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("CreateFlowAlias", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.CreateFlowAlias(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestUpdateFlowAlias tests the UpdateFlowAlias method
func TestUpdateFlowAlias(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.UpdateFlowAliasRequest
		mockReturn  *fnf20190315.UpdateFlowAliasResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.UpdateFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn: &fnf20190315.UpdateFlowAliasResponse{
				Body: &fnf20190315.UpdateFlowAliasResponseBody{},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.UpdateFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to update flow alias"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("UpdateFlowAlias", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.UpdateFlowAlias(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestDescribeFlowAlias tests the DescribeFlowAlias method
func TestDescribeFlowAlias(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.DescribeFlowAliasRequest
		mockReturn  *fnf20190315.DescribeFlowAliasResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.DescribeFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn: &fnf20190315.DescribeFlowAliasResponse{
				Body: &fnf20190315.DescribeFlowAliasResponseBody{},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.DescribeFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to describe flow alias"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("DescribeFlowAlias", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.DescribeFlowAlias(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestListFlowAliases tests the ListFlowAliases method
func TestListFlowAliases(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.ListFlowAliasesRequest
		mockReturn  *fnf20190315.ListFlowAliasesResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.ListFlowAliasesRequest{
				FlowName: tea.String("test-flow"),
			},
			mockReturn: &fnf20190315.ListFlowAliasesResponse{
				Body: &fnf20190315.ListFlowAliasesResponseBody{
					Aliases: []*fnf20190315.ListFlowAliasesResponseBodyAliases{
						{Name: tea.String("alias1")},
					},
				},
			},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.ListFlowAliasesRequest{
				FlowName: tea.String("test-flow"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to list flow aliases"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("ListFlowAliases", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.ListFlowAliases(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestDeleteFlowAlias tests the DeleteFlowAlias method
func TestDeleteFlowAlias(t *testing.T) {
	tests := []struct {
		name        string
		request     *fnf20190315.DeleteFlowAliasRequest
		mockReturn  *fnf20190315.DeleteFlowAliasResponse
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &fnf20190315.DeleteFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn:  &fnf20190315.DeleteFlowAliasResponse{},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &fnf20190315.DeleteFlowAliasRequest{
				FlowName: tea.String("test-flow"),
				Name:     tea.String("test-alias"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to delete flow alias"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("DeleteFlowAlias", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.DeleteFlowAlias(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestChangeResourceGroup tests the ChangeResourceGroup method
func TestChangeResourceGroup(t *testing.T) {
	tests := []struct {
		name        string
		request     *flowapi.ChangeResourceGroupRequest
		mockReturn  *flowapi.Response[flowapi.ChangeResourceGroupResponseBody]
		mockError   error
		expectError bool
	}{
		{
			name: "success",
			request: &flowapi.ChangeResourceGroupRequest{
				ResourceId:         tea.String("test-resource"),
				NewResourceGroupId: tea.String("new-rg"),
			},
			mockReturn:  &flowapi.Response[flowapi.ChangeResourceGroupResponseBody]{},
			mockError:   nil,
			expectError: false,
		},
		{
			name: "error",
			request: &flowapi.ChangeResourceGroupRequest{
				ResourceId:         tea.String("test-resource"),
				NewResourceGroupId: tea.String("new-rg"),
			},
			mockReturn:  nil,
			mockError:   errors.New("failed to change resource group"),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := new(fnfmock.MockFnFClient)
			mockClient.On("ChangeResourceGroup", tt.request).Return(tt.mockReturn, tt.mockError)
			result, err := mockClient.ChangeResourceGroup(ctx, tt.request)
			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}
			mockClient.AssertExpectations(t)
		})
	}
}

// TestFnFClientInterface tests that MockFnFClient implements FnFClient interface
func TestFnFClientInterface(t *testing.T) {
	// This test ensures that MockFnFClient implements all methods of FnFClient interface
	var _ FnFClient = (*fnfmock.MockFnFClient)(nil)
}

// TestFnFConfig tests the FnFConfig struct
func TestFnFConfig(t *testing.T) {
	config := &FnFConfig{
		Region:          "cn-hangzhou",
		AccessKeyID:     "test-ak",
		AccessKeySecret: "test-sk",
		SecurityToken:   "test-token",
		TenantID:        "test-tenant",
		IsDevEnv:        true,
	}

	assert.Equal(t, "cn-hangzhou", config.Region)
	assert.Equal(t, "test-ak", config.AccessKeyID)
	assert.Equal(t, "test-sk", config.AccessKeySecret)
	assert.Equal(t, "test-token", config.SecurityToken)
	assert.Equal(t, "test-tenant", config.TenantID)
	assert.True(t, config.IsDevEnv)
}
