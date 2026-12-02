package fnf

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	fnf20190315 "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/utils"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/zlogger"
)

func fnfFastRetryConfig() *utils.RetryConfig {
	cfg := utils.DefaultRetryConfig()
	cfg.Delay = time.Millisecond
	return cfg
}

func fnfActionFromRequest(r *http.Request) string {
	return r.URL.Query().Get("Action")
}

func mustNewFnFClientForHTTPTest(t *testing.T, srv *httptest.Server) *FnFClientImpl {
	t.Helper()
	host := strings.TrimPrefix(srv.URL, "http://")
	rawClient, err := fnf20190315.NewClient(&openapi.Config{
		AccessKeyId:     tea.String("test-ak"),
		AccessKeySecret: tea.String("test-sk"),
		RegionId:        tea.String("cn-hangzhou"),
		Endpoint:        tea.String(host),
		Protocol:        tea.String("http"),
	})
	require.NoError(t, err)
	logger := zlogger.NewTestLogger(t)
	return &FnFClientImpl{
		client:      rawClient,
		config:      &FnFConfig{Region: "cn-hangzhou", AccessKeyID: "test-ak", AccessKeySecret: "test-sk"},
		retryConfig: fnfFastRetryConfig(),
		logger:      logger,
	}
}

func fnfErrorHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write([]byte(`{"Code":"InvalidArgument","Message":"bad request","RequestId":"req-err"}`))
}

func TestFnFClientImpl_CreateFlow_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "CreateFlow", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Name":"test-flow","RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		req := &flowapi.CreateFlowRequest{CreateFlowRequest: fnf20190315.CreateFlowRequest{Name: tea.String("test-flow")}}
		resp, err := client.CreateFlow(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		assert.Equal(t, "test-flow", tea.StringValue(resp.Body.Name))
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.CreateFlow(ctx, &flowapi.CreateFlowRequest{CreateFlowRequest: fnf20190315.CreateFlowRequest{Name: tea.String("test-flow")}})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create flow")
	})
}

func TestFnFClientImpl_UpdateFlow_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "UpdateFlow", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Name":"test-flow","RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.UpdateFlow(ctx, &flowapi.UpdateFlowRequest{UpdateFlowRequest: fnf20190315.UpdateFlowRequest{Name: tea.String("test-flow")}})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.UpdateFlow(ctx, &flowapi.UpdateFlowRequest{UpdateFlowRequest: fnf20190315.UpdateFlowRequest{Name: tea.String("test-flow")}})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update flow")
	})
}

func TestFnFClientImpl_DescribeFlow_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodGet, r.Method)
			assert.Equal(t, "DescribeFlow", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Name":"test-flow","RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.DescribeFlow(ctx, &fnf20190315.DescribeFlowRequest{Name: tea.String("test-flow")})
		require.NoError(t, err)
		assert.Equal(t, "test-flow", tea.StringValue(resp.Body.Name))
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.DescribeFlow(ctx, &fnf20190315.DescribeFlowRequest{Name: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to describe flow")
	})
}

func TestFnFClientImpl_ListFlows_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "ListFlows", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Flows":[{"Name":"flow1"}],"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.ListFlows(ctx, &fnf20190315.ListFlowsRequest{})
		require.NoError(t, err)
		require.Len(t, resp.Body.Flows, 1)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.ListFlows(ctx, &fnf20190315.ListFlowsRequest{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to list flows")
	})
}

func TestFnFClientImpl_DeleteFlow_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DeleteFlow", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.DeleteFlow(ctx, &fnf20190315.DeleteFlowRequest{Name: tea.String("test-flow")})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.DeleteFlow(ctx, &fnf20190315.DeleteFlowRequest{Name: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to delete flow")
	})
}

func TestFnFClientImpl_UpdateFlowDraft_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "UpdateFlowDraft", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.UpdateFlowDraft(ctx, &flowapi.UpdateFlowDraftRequest{Name: tea.String("test-flow")})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.UpdateFlowDraft(ctx, &flowapi.UpdateFlowDraftRequest{Name: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update flow draft")
	})
}

func TestFnFClientImpl_DescribeFlowDraft_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DescribeFlowDraft", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Name":"test-flow","RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.DescribeFlowDraft(ctx, &flowapi.DescribeFlowDraftRequest{Name: tea.String("test-flow")})
		require.NoError(t, err)
		assert.Equal(t, "test-flow", tea.StringValue(resp.Body.Name))
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.DescribeFlowDraft(ctx, &flowapi.DescribeFlowDraftRequest{Name: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to describe flow draft")
	})
}

func TestFnFClientImpl_PublishFlowVersion_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "PublishFlowVersion", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Version":"1","RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.PublishFlowVersion(ctx, &fnf20190315.PublishFlowVersionRequest{FlowName: tea.String("test-flow")})
		require.NoError(t, err)
		assert.Equal(t, "1", tea.StringValue(resp.Body.Version))
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.PublishFlowVersion(ctx, &fnf20190315.PublishFlowVersionRequest{FlowName: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to publish flow version")
	})
}

func TestFnFClientImpl_ListFlowVersions_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "ListFlowVersions", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"FlowVersions":[{"Version":"1"}],"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.ListFlowVersions(ctx, &fnf20190315.ListFlowVersionsRequest{FlowName: tea.String("test-flow")})
		require.NoError(t, err)
		require.Len(t, resp.Body.FlowVersions, 1)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.ListFlowVersions(ctx, &fnf20190315.ListFlowVersionsRequest{FlowName: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to list flow versions")
	})
}

func TestFnFClientImpl_DeleteFlowVersion_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DeleteFlowVersion", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.DeleteFlowVersion(ctx, &fnf20190315.DeleteFlowVersionRequest{
			FlowName:    tea.String("test-flow"),
			FlowVersion: tea.String("1"),
		})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.DeleteFlowVersion(ctx, &fnf20190315.DeleteFlowVersionRequest{
			FlowName:    tea.String("test-flow"),
			FlowVersion: tea.String("1"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to delete flow version")
	})
}

func TestFnFClientImpl_CreateFlowAlias_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "CreateFlowAlias", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Name":"test-alias","RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.CreateFlowAlias(ctx, &fnf20190315.CreateFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		require.NoError(t, err)
		assert.Equal(t, "test-alias", tea.StringValue(resp.Body.Name))
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.CreateFlowAlias(ctx, &fnf20190315.CreateFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create flow alias")
	})
}

func TestFnFClientImpl_UpdateFlowAlias_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "UpdateFlowAlias", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.UpdateFlowAlias(ctx, &fnf20190315.UpdateFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.UpdateFlowAlias(ctx, &fnf20190315.UpdateFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update flow alias")
	})
}

func TestFnFClientImpl_DescribeFlowAlias_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DescribeFlowAlias", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Alias":{"Name":"test-alias"},"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.DescribeFlowAlias(ctx, &fnf20190315.DescribeFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		require.NoError(t, err)
		require.NotNil(t, resp.Body.Alias)
		assert.Equal(t, "test-alias", tea.StringValue(resp.Body.Alias.Name))
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.DescribeFlowAlias(ctx, &fnf20190315.DescribeFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to describe flow alias")
	})
}

func TestFnFClientImpl_ListFlowAliases_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "ListFlowAliases", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"Aliases":[{"Name":"alias1"}],"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.ListFlowAliases(ctx, &fnf20190315.ListFlowAliasesRequest{FlowName: tea.String("test-flow")})
		require.NoError(t, err)
		require.Len(t, resp.Body.Aliases, 1)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.ListFlowAliases(ctx, &fnf20190315.ListFlowAliasesRequest{FlowName: tea.String("test-flow")})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to list flow aliases")
	})
}

func TestFnFClientImpl_DeleteFlowAlias_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "DeleteFlowAlias", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.DeleteFlowAlias(ctx, &fnf20190315.DeleteFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.DeleteFlowAlias(ctx, &fnf20190315.DeleteFlowAliasRequest{
			FlowName: tea.String("test-flow"),
			Name:     tea.String("test-alias"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to delete flow alias")
	})
}

func TestFnFClientImpl_ChangeResourceGroup_RealSDK(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "ChangeResourceGroup", fnfActionFromRequest(r))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"RequestId":"req-1"}`))
		}))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		resp, err := client.ChangeResourceGroup(ctx, &flowapi.ChangeResourceGroupRequest{
			ResourceId:         tea.String("test-resource"),
			NewResourceGroupId: tea.String("new-rg"),
		})
		require.NoError(t, err)
		assert.NotNil(t, resp)
	})

	t.Run("Error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
		defer srv.Close()

		client := mustNewFnFClientForHTTPTest(t, srv)
		_, err := client.ChangeResourceGroup(ctx, &flowapi.ChangeResourceGroupRequest{
			ResourceId:         tea.String("test-resource"),
			NewResourceGroupId: tea.String("new-rg"),
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to change resource group")
	})
}
