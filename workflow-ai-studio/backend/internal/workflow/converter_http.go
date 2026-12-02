package workflow

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultConverterMaxResponseBytes int64 = 64 << 20

// ErrConverterResponseTooLarge indicates that the HTTP response exceeded
// ConverterConfig.MaxResponseBytes. It can be checked with errors.Is.
var ErrConverterResponseTooLarge = errors.New("converter HTTP response exceeds size limit")

// ConverterHTTPError reports a non-2xx response, including redirects.
// It can be recovered with errors.As through the SDK's error wrappers.
// The error omits the URL, credentials and response body.
type ConverterHTTPError struct {
	StatusCode int
	RequestID  string
}

func (e *ConverterHTTPError) Error() string {
	message := fmt.Sprintf("converter HTTP status %d (%s)", e.StatusCode, http.StatusText(e.StatusCode))
	if e.RequestID != "" {
		message += ", request ID: " + e.RequestID
	}
	return message
}

type httpConverterInvoker struct {
	endpoint         string
	client           *http.Client
	headers          http.Header
	maxResponseBytes int64
}

func newHTTPConverterInvoker(cfg ConverterConfig) (*httpConverterInvoker, error) {
	endpoint, err := url.Parse(strings.TrimSpace(cfg.Endpoint))
	if err != nil {
		return nil, fmt.Errorf("converter Endpoint must be a valid absolute HTTP(S) URL")
	}
	if (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Hostname() == "" || endpoint.Opaque != "" {
		return nil, fmt.Errorf("converter Endpoint must be an absolute HTTP(S) URL")
	}
	if endpoint.User != nil || strings.Contains(cfg.Endpoint, "#") {
		return nil, fmt.Errorf("converter Endpoint must not contain user credentials or a fragment; use Headers for authentication")
	}
	limit := cfg.MaxResponseBytes
	if limit < 0 || limit == math.MaxInt64 {
		return nil, fmt.Errorf("converter MaxResponseBytes must be zero or a positive value less than math.MaxInt64")
	}
	if limit == 0 {
		limit = defaultConverterMaxResponseBytes
	}
	client := http.Client{Timeout: 120 * time.Second}
	if cfg.HTTPClient != nil {
		client = *cfg.HTTPClient
	}
	// A redirect can send both the DSL and authentication headers to another
	// destination, or turn a POST into a GET. Require the exact configured URL.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	headers := make(http.Header, len(cfg.Headers))
	for key, values := range cfg.Headers {
		for _, value := range values {
			headers.Add(key, value)
		}
	}
	headers.Set("Content-Type", "application/json")
	headers.Set("Accept", "application/json")
	return &httpConverterInvoker{
		endpoint: endpoint.String(), client: &client,
		headers: headers, maxResponseBytes: limit,
	}, nil
}

func (c *httpConverterInvoker) InvokeFunctionSync(ctx context.Context, _ string, payload interface{}) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("encode converter HTTP request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create converter HTTP request: %w", err)
	}
	req.Header = c.headers.Clone()
	response, err := c.client.Do(req)
	if err != nil {
		// Keep cancellation/transport error chains without logging a signed URL's query.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			redacted := *urlErr
			redacted.URL = "[converter endpoint]"
			err = &redacted
		}
		return nil, fmt.Errorf("send converter HTTP request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		requestID := response.Header.Get("X-Fc-Request-Id")
		if requestID == "" {
			requestID = response.Header.Get("X-Acs-Request-Id")
		}
		return nil, &ConverterHTTPError{StatusCode: response.StatusCode, RequestID: requestID}
	}
	if response.ContentLength > c.maxResponseBytes {
		return nil, ErrConverterResponseTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, c.maxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read converter HTTP response: %w", err)
	}
	if int64(len(data)) > c.maxResponseBytes {
		return nil, ErrConverterResponseTooLarge
	}
	return data, nil
}
