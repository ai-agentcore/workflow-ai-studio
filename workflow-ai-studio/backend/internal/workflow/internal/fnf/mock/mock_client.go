package mock

import (
	"context"

	fnf20190315 "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/stretchr/testify/mock"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
)

// MockFnFClient is a mock implementation of fnf.FnFClient.
type MockFnFClient struct {
	mock.Mock
}

func (m *MockFnFClient) CreateFlow(ctx context.Context, req *flowapi.CreateFlowRequest) (*flowapi.Response[flowapi.CreateFlowResponseBody], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.CreateFlowResponseBody]), args.Error(1)
}

func (m *MockFnFClient) UpdateFlow(ctx context.Context, req *flowapi.UpdateFlowRequest) (*flowapi.Response[flowapi.UpdateFlowResponseBody], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.UpdateFlowResponseBody]), args.Error(1)
}

func (m *MockFnFClient) DescribeFlow(ctx context.Context, req *fnf20190315.DescribeFlowRequest) (*flowapi.Response[flowapi.DescribeFlowResponseBody], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.DescribeFlowResponseBody]), args.Error(1)
}

func (m *MockFnFClient) ListFlows(ctx context.Context, req *fnf20190315.ListFlowsRequest) (*flowapi.Response[flowapi.ListFlowsResponseBody], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.ListFlowsResponseBody]), args.Error(1)
}

func (m *MockFnFClient) DeleteFlow(ctx context.Context, req *fnf20190315.DeleteFlowRequest) (*fnf20190315.DeleteFlowResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.DeleteFlowResponse), args.Error(1)
}

func (m *MockFnFClient) UpdateFlowDraft(ctx context.Context, req *flowapi.UpdateFlowDraftRequest) (*flowapi.Response[flowapi.FlowDraft], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.FlowDraft]), args.Error(1)
}

func (m *MockFnFClient) DescribeFlowDraft(ctx context.Context, req *flowapi.DescribeFlowDraftRequest) (*flowapi.Response[flowapi.FlowDraft], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.FlowDraft]), args.Error(1)
}

func (m *MockFnFClient) ChangeResourceGroup(ctx context.Context, req *flowapi.ChangeResourceGroupRequest) (*flowapi.Response[flowapi.ChangeResourceGroupResponseBody], error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*flowapi.Response[flowapi.ChangeResourceGroupResponseBody]), args.Error(1)
}

func (m *MockFnFClient) PublishFlowVersion(ctx context.Context, req *fnf20190315.PublishFlowVersionRequest) (*fnf20190315.PublishFlowVersionResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.PublishFlowVersionResponse), args.Error(1)
}

func (m *MockFnFClient) ListFlowVersions(ctx context.Context, req *fnf20190315.ListFlowVersionsRequest) (*fnf20190315.ListFlowVersionsResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.ListFlowVersionsResponse), args.Error(1)
}

func (m *MockFnFClient) DeleteFlowVersion(ctx context.Context, req *fnf20190315.DeleteFlowVersionRequest) (*fnf20190315.DeleteFlowVersionResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.DeleteFlowVersionResponse), args.Error(1)
}

func (m *MockFnFClient) CreateFlowAlias(ctx context.Context, req *fnf20190315.CreateFlowAliasRequest) (*fnf20190315.CreateFlowAliasResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.CreateFlowAliasResponse), args.Error(1)
}

func (m *MockFnFClient) UpdateFlowAlias(ctx context.Context, req *fnf20190315.UpdateFlowAliasRequest) (*fnf20190315.UpdateFlowAliasResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.UpdateFlowAliasResponse), args.Error(1)
}

func (m *MockFnFClient) DescribeFlowAlias(ctx context.Context, req *fnf20190315.DescribeFlowAliasRequest) (*fnf20190315.DescribeFlowAliasResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.DescribeFlowAliasResponse), args.Error(1)
}

func (m *MockFnFClient) ListFlowAliases(ctx context.Context, req *fnf20190315.ListFlowAliasesRequest) (*fnf20190315.ListFlowAliasesResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.ListFlowAliasesResponse), args.Error(1)
}

func (m *MockFnFClient) DeleteFlowAlias(ctx context.Context, req *fnf20190315.DeleteFlowAliasRequest) (*fnf20190315.DeleteFlowAliasResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fnf20190315.DeleteFlowAliasResponse), args.Error(1)
}
