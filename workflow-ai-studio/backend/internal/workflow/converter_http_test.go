package workflow

import (
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func httpConversionInput() *ConvertFlowDSLInput {
	return &ConvertFlowDSLInput{DSLSource: DSLSource{Provider: "dify", Content: `{"app":{"name":"demo"}}`}}
}

func converterSuccess(t *testing.T) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]interface{}{
		"success": true, "data": map[string]interface{}{
			"flowName": "demo", "flowDefinition": agentRunDefinition,
			"conversionPlan": map[string]interface{}{"summary": map[string]interface{}{"totalNodes": 2, "nodesNeedConfig": 1}},
		},
	})
	require.NoError(t, err)
	return body
}

func TestHTTPConverterConfiguration(t *testing.T) {
	for _, endpoint := range []string{"/invoke", "localhost:19000", "ftp://example.com/invoke", "https:///invoke", "http://%zz", "https://user:password@example.com/invoke", "https://example.com/invoke#fragment", "https://example.com/invoke#"} {
		t.Run(endpoint, func(t *testing.T) {
			_, err := NewConverter(ConverterConfig{Endpoint: endpoint})
			require.Error(t, err)
			require.NotContains(t, err.Error(), "password")
		})
	}
	unused := InvokeFunc(func(context.Context, string, interface{}) ([]byte, error) {
		t.Fatal("construction must not invoke the service")
		return nil, nil
	})
	for _, cfg := range []ConverterConfig{
		{Endpoint: "https://example.com/invoke", Invoker: unused},
		{Endpoint: "https://example.com/invoke", FunctionName: "ignored"},
		{Endpoint: "https://example.com/invoke", MaxResponseBytes: -1},
		{Endpoint: "https://example.com/invoke", MaxResponseBytes: math.MaxInt64},
		{Invoker: unused, HTTPClient: &http.Client{}},
		{Headers: http.Header{"Authorization": {"test"}}},
		{MaxResponseBytes: 1},
	} {
		_, err := NewConverter(cfg)
		require.Error(t, err)
	}
	_, err := NewConverter(ConverterConfig{Endpoint: "https://example.invalid/invoke"})
	require.NoError(t, err, "construction must not make network requests")
}

func TestHTTPConverterPostAndConfigurationPreservation(t *testing.T) {
	body := converterSuccess(t)
	type received struct {
		method, uri string
		headers     http.Header
		body        []byte
	}
	requests := make(chan received, 1)
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		requests <- received{r.Method, r.URL.RequestURI(), r.Header.Clone(), data}
		_, _ = w.Write(body)
	}))
	defer server.Close()
	headers := http.Header{"authorization": {"Bearer original"}, "content-type": {"text/plain"}}
	client := server.Client()
	client.Timeout = 2 * time.Second
	converter, err := NewConverter(ConverterConfig{
		Endpoint: server.URL + "/tenant/convert?version=1", HTTPClient: client, Headers: headers,
	})
	require.NoError(t, err)
	headers["authorization"][0] = "Bearer modified"
	input := httpConversionInput()
	vpc := "default-vpc"
	input.Options.VpcEndpointName = &vpc
	input.Options.VpcEndpoints = map[string]string{"Agent": "agent-vpc"}
	out, err := converter.ConvertFlowDSL(context.Background(), input)
	require.NoError(t, err)
	require.Equal(t, agentRunDefinition, out.Flow.Definition)
	require.Equal(t, 1, out.ConversionPlan.Summary.NodesNeedConfig)
	require.Nil(t, client.CheckRedirect, "the caller's client must not be modified")
	require.Equal(t, 2*time.Second, client.Timeout)
	request := <-requests
	require.Equal(t, http.MethodPost, request.method)
	require.Equal(t, "/tenant/convert?version=1", request.uri)
	require.Equal(t, "Bearer original", request.headers.Get("Authorization"))
	require.Equal(t, []string{"application/json"}, request.headers.Values("Content-Type"))
	var payload struct {
		Function string `json:"function"`
		Params   struct {
			DSL        string            `json:"difyDslBase64"`
			Include    bool              `json:"includeAiStudioDsl"`
			Check      bool              `json:"compatibilityCheck"`
			VPC        string            `json:"vpcEndpoint"`
			VPCByTitle map[string]string `json:"vpcEndpoints"`
		} `json:"params"`
	}
	require.NoError(t, json.Unmarshal(request.body, &payload))
	require.Equal(t, "convert", payload.Function)
	decoded, err := base64.StdEncoding.DecodeString(payload.Params.DSL)
	require.NoError(t, err)
	require.JSONEq(t, input.DSLSource.Content, string(decoded))
	require.False(t, payload.Params.Include)
	require.True(t, payload.Params.Check)
	require.Equal(t, vpc, payload.Params.VPC)
	require.Equal(t, input.Options.VpcEndpoints, payload.Params.VPCByTitle)
}

func TestHTTPConverterStatusAndBusinessErrors(t *testing.T) {
	for _, tc := range []struct {
		name, body, code string
		status           int
	}{
		{"forbidden", "private diagnostic", "ERR_SERVICE_UNAVAILABLE", 403},
		{"throttled", "private diagnostic", "ERR_SERVICE_UNAVAILABLE", 429},
		{"unavailable", "not JSON", "ERR_SERVICE_UNAVAILABLE", 503},
		{"invalid JSON", "not JSON", "ERR_SERVICE_UNAVAILABLE", 200},
		{"business validation", `{"success":false,"errorType":"validation_error","errorMsg":"invalid graph"}`, "ERR_DSL_CONVERSION_ERROR", 200},
		{"partial conversion", `{"success":true,"data":{"flowDefinition":null,"conversionError":"node failed"}}`, "ERR_INTERNAL_SERVER_ERROR", 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				w.Header().Set("X-Fc-Request-Id", "request-123")
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			c, err := NewConverter(ConverterConfig{Endpoint: server.URL})
			require.NoError(t, err)
			_, err = c.ConvertFlowDSL(context.Background(), httpConversionInput())
			var appErr *Error
			require.ErrorAs(t, err, &appErr)
			require.Equal(t, tc.code, appErr.ErrCode.Code)
			require.EqualValues(t, 1, calls.Load(), "SDK must not retry conversion failures")
			if tc.status != 200 {
				var httpErr *ConverterHTTPError
				require.ErrorAs(t, err, &httpErr)
				require.Equal(t, tc.status, httpErr.StatusCode)
				require.Equal(t, "request-123", httpErr.RequestID)
				require.NotContains(t, httpErr.Error(), tc.body)
			}
		})
	}
}

func TestHTTPConverterDoesNotFollowRedirects(t *testing.T) {
	var destinationCalls atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationCalls.Add(1)
	}))
	defer destination.Close()
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, destination.URL, status)
			}))
			defer server.Close()
			c, err := NewConverter(ConverterConfig{Endpoint: server.URL,
				Headers: http.Header{"Authorization": {"Bearer secret"}},
				HTTPClient: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
					t.Error("converter must disable redirects even on a supplied client")
					return nil
				}},
			})
			require.NoError(t, err)
			_, err = c.ConvertFlowDSL(context.Background(), httpConversionInput())
			var httpErr *ConverterHTTPError
			require.ErrorAs(t, err, &httpErr)
			require.Equal(t, status, httpErr.StatusCode)
		})
	}
	require.Zero(t, destinationCalls.Load())
}

func TestHTTPConverterResponseSizeLimit(t *testing.T) {
	for _, mode := range []string{"content length", "chunked", "gzip"} {
		t.Run(mode, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if mode == "chunked" {
					w.(http.Flusher).Flush()
				}
				if mode == "gzip" {
					w.Header().Set("Content-Encoding", "gzip")
					writer := gzip.NewWriter(w)
					_, _ = io.WriteString(writer, strings.Repeat("x", 1024))
					_ = writer.Close()
					return
				}
				_, _ = io.WriteString(w, strings.Repeat("x", 1024))
			}))
			defer server.Close()
			c, err := NewConverter(ConverterConfig{Endpoint: server.URL, MaxResponseBytes: 64})
			require.NoError(t, err)
			_, err = c.ConvertFlowDSL(context.Background(), httpConversionInput())
			require.ErrorIs(t, err, ErrConverterResponseTooLarge)
		})
	}
	body := converterSuccess(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
	defer server.Close()
	c, err := NewConverter(ConverterConfig{Endpoint: server.URL, MaxResponseBytes: int64(len(body))})
	require.NoError(t, err)
	_, err = c.ConvertFlowDSL(context.Background(), httpConversionInput())
	require.NoError(t, err, "a response at the exact limit should succeed")
}

func TestHTTPConverterCancellationAndTimeout(t *testing.T) {
	for _, mode := range []string{"before headers", "during body", "client timeout"} {
		t.Run(mode, func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				if mode == "during body" {
					_, _ = io.WriteString(w, `{"success":`)
					w.(http.Flusher).Flush()
				}
				close(started)
				select {
				case <-r.Context().Done():
				case <-release:
				}
			}))
			defer server.Close()
			defer close(release)
			client := server.Client()
			if mode == "client timeout" {
				client.Timeout = 100 * time.Millisecond
			}
			c, err := NewConverter(ConverterConfig{Endpoint: server.URL, HTTPClient: client})
			require.NoError(t, err)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := make(chan error, 1)
			go func() {
				_, err := c.ConvertFlowDSL(ctx, httpConversionInput())
				done <- err
			}()
			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("request did not start")
			}
			want := context.DeadlineExceeded
			if mode != "client timeout" {
				want = context.Canceled
				cancel()
			}
			select {
			case err := <-done:
				require.ErrorIs(t, err, want)
				var appErr *Error
				require.False(t, errors.As(err, &appErr))
			case <-time.After(5 * time.Second):
				t.Fatal("HTTP conversion did not stop")
			}
		})
	}
}

type converterRoundTripFunc func(*http.Request) (*http.Response, error)

func (f converterRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestHTTPConverterTransportErrorsAndURLRedaction(t *testing.T) {
	cause := errors.New("transport offline")
	var calls atomic.Int32
	c, err := NewConverter(ConverterConfig{
		Endpoint: "https://converter.example.test/invoke?token=secret-token",
		HTTPClient: &http.Client{Transport: converterRoundTripFunc(func(*http.Request) (*http.Response, error) {
			calls.Add(1)
			return nil, cause
		})},
	})
	require.NoError(t, err)
	_, err = c.ConvertFlowDSL(context.Background(), httpConversionInput())
	require.ErrorIs(t, err, cause)
	var urlErr *url.Error
	require.ErrorAs(t, err, &urlErr)
	require.NotContains(t, urlErr.Error(), "secret-token")
	require.EqualValues(t, 1, calls.Load())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = c.ConvertFlowDSL(ctx, httpConversionInput())
	require.ErrorIs(t, err, context.Canceled)
	require.EqualValues(t, 1, calls.Load(), "already-cancelled calls must not send a request")
}

func TestHTTPConverterConcurrentReuse(t *testing.T) {
	body := converterSuccess(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(body) }))
	defer server.Close()
	c, err := NewConverter(ConverterConfig{Endpoint: server.URL})
	require.NoError(t, err)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.ConvertFlowDSL(context.Background(), httpConversionInput()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}
