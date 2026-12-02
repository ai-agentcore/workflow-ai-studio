package fnf

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	fnf20190315 "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
)

func setupFnFTestTracer(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithSyncer(exporter),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
	})
	return exporter
}

func fnfSpanByName(spans tracetest.SpanStubs, name string) *tracetest.SpanStub {
	for i := range spans {
		if spans[i].Name == name {
			return &spans[i]
		}
	}
	return nil
}

func fnfAttrValue(span *tracetest.SpanStub, key string) string {
	for _, a := range span.Attributes {
		if string(a.Key) == key {
			return a.Value.AsString()
		}
	}
	return ""
}

func fnfHasAttr(span *tracetest.SpanStub, key string) bool {
	for _, a := range span.Attributes {
		if string(a.Key) == key {
			return true
		}
	}
	return false
}

func TestFnFSpan_CreateFlow_Success(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"RequestId":"fnf-req-1","Name":"test-flow"}`))
	}))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.CreateFlow(context.Background(), &flowapi.CreateFlowRequest{CreateFlowRequest: fnf20190315.CreateFlowRequest{Name: tea.String("test-flow")}})
	require.NoError(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.CreateFlow")
	require.NotNil(t, span, "expected fnf.CreateFlow span")
	assert.Equal(t, "test-flow", fnfAttrValue(span, "fnf.flow_name"))
	assert.Equal(t, "fnf-req-1", fnfAttrValue(span, "fnf.request_id"))
}

func TestFnFSpan_CreateFlow_Error(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.CreateFlow(context.Background(), &flowapi.CreateFlowRequest{CreateFlowRequest: fnf20190315.CreateFlowRequest{Name: tea.String("fail-flow")}})
	require.Error(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.CreateFlow")
	require.NotNil(t, span)
	assert.Equal(t, codes.Error, span.Status.Code)
	assert.Equal(t, "fail-flow", fnfAttrValue(span, "fnf.flow_name"))
}

func TestFnFSpan_DeleteFlow(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"RequestId":"fnf-del-1"}`))
	}))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.DeleteFlow(context.Background(), &fnf20190315.DeleteFlowRequest{
		Name: tea.String("del-flow"),
	})
	require.NoError(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.DeleteFlow")
	require.NotNil(t, span)
	assert.Equal(t, "del-flow", fnfAttrValue(span, "fnf.flow_name"))
	assert.Equal(t, "fnf-del-1", fnfAttrValue(span, "fnf.request_id"))
}

func TestFnFSpan_ListFlows(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"RequestId":"fnf-list-1","Flows":[]}`))
	}))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.ListFlows(context.Background(), &fnf20190315.ListFlowsRequest{})
	require.NoError(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.ListFlows")
	require.NotNil(t, span)
	assert.Equal(t, "fnf-list-1", fnfAttrValue(span, "fnf.request_id"))
}

func TestFnFSpan_CreateFlowAlias(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"RequestId":"fnf-alias-1","Name":"prod"}`))
	}))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.CreateFlowAlias(context.Background(), &fnf20190315.CreateFlowAliasRequest{
		FlowName: tea.String("my-flow"),
		Name:     tea.String("prod"),
	})
	require.NoError(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.CreateFlowAlias")
	require.NotNil(t, span)
	assert.Equal(t, "my-flow", fnfAttrValue(span, "fnf.flow_name"))
	assert.Equal(t, "fnf-alias-1", fnfAttrValue(span, "fnf.request_id"))
}

// --- startFnFSpan helper tests ---

func TestStartFnFSpan_EmptyFlowName(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	ctx, finish := startFnFSpan(context.Background(), "TestOp", "")
	require.NotNil(t, ctx)
	finish("req-1", nil)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.TestOp")
	require.NotNil(t, span)
	assert.Equal(t, "", fnfAttrValue(span, "fnf.flow_name"))
}

func TestStartFnFSpan_EmptyOperation(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	ctx, finish := startFnFSpan(context.Background(), "", "my-flow")
	require.NotNil(t, ctx)
	finish("", nil)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.")
	require.NotNil(t, span, "expected span with name 'fnf.'")
	assert.Equal(t, "my-flow", fnfAttrValue(span, "fnf.flow_name"))
}

func TestStartFnFSpan_ConcurrentCalls(t *testing.T) {
	_ = setupFnFTestTracer(t)

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, finish := startFnFSpan(context.Background(), "ConcurrentOp", "flow")
			finish("req", nil)
		}()
	}
	wg.Wait()
	// No panic or race detected = pass
}

func TestStartFnFSpan_FinishEmptyRequestID(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	_, finish := startFnFSpan(context.Background(), "NoReqID", "flow-x")
	finish("", nil)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.NoReqID")
	require.NotNil(t, span)
	assert.False(t, fnfHasAttr(span, "fnf.request_id"), "fnf.request_id should not be set when requestID is empty")
}

func TestStartFnFSpan_FinishNonEmptyRequestID(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	_, finish := startFnFSpan(context.Background(), "WithReqID", "flow-y")
	finish("my-request-123", nil)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.WithReqID")
	require.NotNil(t, span)
	assert.Equal(t, "my-request-123", fnfAttrValue(span, "fnf.request_id"))
}

func TestStartFnFSpan_FinishNilError(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	_, finish := startFnFSpan(context.Background(), "NilErr", "flow-z")
	finish("req-ok", nil)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.NilErr")
	require.NotNil(t, span)
	assert.NotEqual(t, codes.Error, span.Status.Code, "status should not be Error when err is nil")
}

func TestStartFnFSpan_FinishWithError(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	_, finish := startFnFSpan(context.Background(), "WithErr", "flow-w")
	finish("req-fail", errors.New("something went wrong"))

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.WithErr")
	require.NotNil(t, span)
	assert.Equal(t, codes.Error, span.Status.Code)
	assert.Equal(t, "something went wrong", span.Status.Description)
	assert.Equal(t, "req-fail", fnfAttrValue(span, "fnf.request_id"))
}

// --- Method error path tests ---

func TestFnFSpan_UpdateFlow_Error(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.UpdateFlow(context.Background(), &flowapi.UpdateFlowRequest{UpdateFlowRequest: fnf20190315.UpdateFlowRequest{Name: tea.String("fail-update-flow")}})
	require.Error(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.UpdateFlow")
	require.NotNil(t, span)
	assert.Equal(t, codes.Error, span.Status.Code)
	assert.Equal(t, "fail-update-flow", fnfAttrValue(span, "fnf.flow_name"))
}

func TestFnFSpan_DescribeFlow_Error(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.DescribeFlow(context.Background(), &fnf20190315.DescribeFlowRequest{
		Name: tea.String("fail-describe-flow"),
	})
	require.Error(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.DescribeFlow")
	require.NotNil(t, span)
	assert.Equal(t, codes.Error, span.Status.Code)
	assert.Equal(t, "fail-describe-flow", fnfAttrValue(span, "fnf.flow_name"))
}

func TestFnFSpan_ListFlowVersions_Error(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(fnfErrorHandler))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.ListFlowVersions(context.Background(), &fnf20190315.ListFlowVersionsRequest{
		FlowName: tea.String("fail-list-versions-flow"),
	})
	require.Error(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.ListFlowVersions")
	require.NotNil(t, span)
	assert.Equal(t, codes.Error, span.Status.Code)
	assert.Equal(t, "fail-list-versions-flow", fnfAttrValue(span, "fnf.flow_name"))
}

// --- Method success path tests ---

func TestFnFSpan_UpdateFlow_Success(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"RequestId":"fnf-upd-1","Name":"updated-flow"}`))
	}))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.UpdateFlow(context.Background(), &flowapi.UpdateFlowRequest{UpdateFlowRequest: fnf20190315.UpdateFlowRequest{Name: tea.String("updated-flow")}})
	require.NoError(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.UpdateFlow")
	require.NotNil(t, span)
	assert.Equal(t, "updated-flow", fnfAttrValue(span, "fnf.flow_name"))
	assert.Equal(t, "fnf-upd-1", fnfAttrValue(span, "fnf.request_id"))
}

func TestFnFSpan_DescribeFlow_Success(t *testing.T) {
	exporter := setupFnFTestTracer(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"RequestId":"fnf-desc-1","Name":"described-flow"}`))
	}))
	t.Cleanup(srv.Close)

	client := mustNewFnFClientForHTTPTest(t, srv)
	_, err := client.DescribeFlow(context.Background(), &fnf20190315.DescribeFlowRequest{
		Name: tea.String("described-flow"),
	})
	require.NoError(t, err)

	spans := exporter.GetSpans()
	span := fnfSpanByName(spans, "fnf.DescribeFlow")
	require.NotNil(t, span)
	assert.Equal(t, "described-flow", fnfAttrValue(span, "fnf.flow_name"))
	assert.Equal(t, "fnf-desc-1", fnfAttrValue(span, "fnf.request_id"))
}
