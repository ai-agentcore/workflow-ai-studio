package workflow

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/conversion"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fc"
	"github.com/rs/zerolog"
)

const DefaultConverterFunction = "FunFlow_DSLConverter"

type FunctionInvoker = fc.SystemFunctionInvoker
type InvokeFunc = fc.InvokeFunc

type ConverterConfig struct {
	// Endpoint is the complete HTTP(S) conversion URL, including the path
	// (for example http://127.0.0.1:9000/invoke). No path is appended.
	// Specify either Endpoint or Invoker.
	Endpoint string
	// HTTPClient is optional. The default client has a 120-second timeout.
	// A supplied client is copied; its transport and timeout are preserved.
	// Redirects are disabled for all HTTP clients. Conversion requests are not retried.
	HTTPClient *http.Client
	// Headers are copied on construction. Content-Type and Accept are set to
	// application/json. The SDK does not fetch credentials or sign FC requests.
	Headers http.Header
	// MaxResponseBytes limits the HTTP response after transport decompression.
	// Zero uses 64 MiB. Values must be positive and less than math.MaxInt64.
	MaxResponseBytes int64
	// Invoker and FunctionName retain the existing host-provided invocation path.
	// FunctionName is only valid with Invoker; it defaults to DefaultConverterFunction.
	Invoker      FunctionInvoker
	FunctionName string
	Logger       *zerolog.Logger
}

type Converter struct{ service conversion.ConversionService }

// NewConverter creates a wrapper for the separately deployed DSL converter.
// No database is needed; it does not create flows or install returned toolsets.
// Model endpoints and API keys are preserved from the converter output, not resolved here.
func NewConverter(cfg ConverterConfig) (*Converter, error) {
	invoker := cfg.Invoker
	if strings.TrimSpace(cfg.Endpoint) != "" {
		if invoker != nil || cfg.FunctionName != "" {
			return nil, fmt.Errorf("converter Endpoint cannot be combined with Invoker or FunctionName")
		}
		var err error
		invoker, err = newHTTPConverterInvoker(cfg)
		if err != nil {
			return nil, err
		}
	} else if cfg.HTTPClient != nil || len(cfg.Headers) != 0 || cfg.MaxResponseBytes != 0 {
		return nil, fmt.Errorf("converter HTTPClient, Headers and MaxResponseBytes require Endpoint")
	}
	name := cfg.FunctionName
	if name == "" {
		name = DefaultConverterFunction
	}
	logger := zerolog.Nop()
	if cfg.Logger != nil {
		logger = *cfg.Logger
	}
	s, err := conversion.NewConversionServiceWithInvoker(invoker, name, logger)
	if err != nil {
		return nil, err
	}
	return &Converter{service: s}, nil
}
func (c *Converter) ConvertFlowDSL(ctx context.Context, input *ConvertFlowDSLInput) (*ConvertFlowDSLData, error) {
	return c.service.ConvertFlowDSL(ctx, input)
}
