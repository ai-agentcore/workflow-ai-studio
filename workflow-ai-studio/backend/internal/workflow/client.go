// Package workflow manages and invokes FDL-AI flows directly through FnF.
// The library owns no database or workspace metadata.
package workflow

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/rs/zerolog"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf"
)

// Config contains connection settings shared by all operations on a Client.
// Supply either AK/SK (optionally STS) or a CredentialProvider, not both.
type Config struct {
	Region string
	// Endpoint is an explicit FnF API hostname, without https://. The SDK
	// does not infer test/production routing from AgentRun settings.
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
	SecurityToken   string
	// Optional, for credentials that need refreshing. Called per operation;
	// providers used concurrently must be safe for concurrent calls.
	CredentialProvider CredentialProvider
	HTTPClient         *http.Client
	Logger             *zerolog.Logger
}

type Client struct {
	config Config
	static fnf.FnFClient
}

// NewClient constructs a workflow client without making network requests.
// Static credentials are validated immediately; a provider is evaluated when
// an operation is called. Environment variables are never read implicitly.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.Region) == "" || strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, fmt.Errorf("FnF region and endpoint are required")
	}
	client := &Client{config: cfg}
	if cfg.CredentialProvider != nil {
		if cfg.AccessKeyID != "" || cfg.AccessKeySecret != "" || cfg.SecurityToken != "" {
			return nil, fmt.Errorf("specify AK/SK credentials or CredentialProvider, not both")
		}
		return client, nil
	}
	var err error
	client.static, err = newFnFClient(cfg, Credentials{AccessKeyID: cfg.AccessKeyID, AccessKeySecret: cfg.AccessKeySecret, SecurityToken: cfg.SecurityToken})
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (c *Client) client(ctx context.Context) (fnf.FnFClient, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c.static != nil {
		return c.static, nil
	}
	creds, err := c.config.CredentialProvider.Credentials(ctx)
	if err != nil {
		return nil, fmt.Errorf("FnF credentials: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return newFnFClient(c.config, creds)
}
