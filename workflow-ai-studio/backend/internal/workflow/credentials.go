package workflow

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf"
)

type Credentials struct{ AccessKeyID, AccessKeySecret, SecurityToken string }
type CredentialProvider interface {
	Credentials(context.Context) (Credentials, error)
}
type CredentialProviderFunc func(context.Context) (Credentials, error)

func (f CredentialProviderFunc) Credentials(ctx context.Context) (Credentials, error) {
	if f == nil {
		return Credentials{}, fmt.Errorf("credential provider function is nil")
	}
	return f(ctx)
}

func newFnFClient(cfg Config, creds Credentials) (fnf.FnFClient, error) {
	if strings.TrimSpace(creds.AccessKeyID) == "" || strings.TrimSpace(creds.AccessKeySecret) == "" {
		return nil, fmt.Errorf("FnF AccessKeyID and AccessKeySecret are required")
	}
	logger := zerolog.Nop()
	if cfg.Logger != nil {
		logger = *cfg.Logger
	}
	return fnf.NewFnFClient(&fnf.FnFConfig{Region: cfg.Region, Endpoint: cfg.Endpoint, AccessKeyID: creds.AccessKeyID, AccessKeySecret: creds.AccessKeySecret, SecurityToken: creds.SecurityToken, HTTPClient: cfg.HTTPClient}, logger)
}
