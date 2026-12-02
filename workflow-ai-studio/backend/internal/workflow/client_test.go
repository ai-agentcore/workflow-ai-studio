package workflow

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewClientValidatesConfigurationWithoutCallingProvider(t *testing.T) {
	var calls atomic.Int32
	provider := CredentialProviderFunc(func(context.Context) (Credentials, error) {
		calls.Add(1)
		return Credentials{AccessKeyID: "test-ak", AccessKeySecret: "test-sk"}, nil
	})
	base := Config{Region: "cn-hangzhou", Endpoint: "example.invalid", AccessKeyID: "test-ak", AccessKeySecret: "test-sk"}
	for _, tc := range []struct {
		name      string
		configure func(*Config)
		wantError bool
	}{
		{"AK SK", func(*Config) {}, false},
		{"STS", func(c *Config) { c.SecurityToken = "test-token" }, false},
		{"provider", func(c *Config) { c.AccessKeyID, c.AccessKeySecret = "", ""; c.CredentialProvider = provider }, false},
		{"missing region", func(c *Config) { c.Region = " " }, true},
		{"missing endpoint", func(c *Config) { c.Endpoint = "" }, true},
		{"missing AK", func(c *Config) { c.AccessKeyID = "" }, true},
		{"missing SK", func(c *Config) { c.AccessKeySecret = " " }, true},
		{"mixed credentials", func(c *Config) { c.CredentialProvider = provider }, true},
		{"mixed token", func(c *Config) {
			c.AccessKeyID, c.AccessKeySecret = "", ""
			c.SecurityToken = "test-token"
			c.CredentialProvider = provider
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			tc.configure(&cfg)
			client, err := NewClient(cfg)
			if tc.wantError {
				require.Error(t, err)
				require.Nil(t, client)
			} else {
				require.NoError(t, err)
				require.NotNil(t, client)
			}
		})
	}
	require.Zero(t, calls.Load())
}

func TestDirectAKSKWithoutSTSToken(t *testing.T) {
	c, f := setupSDK(t)
	cfg := c.config
	cfg.SecurityToken = ""
	client, err := NewClient(cfg)
	require.NoError(t, err)
	_, _, err = client.ListFlows(context.Background(), ListFlowsInput{})
	require.NoError(t, err)
	calls := f.callsFor("ListFlows")
	require.Len(t, calls, 1)
	require.Empty(t, calls[0].form.Get("SecurityToken"))
	require.Empty(t, calls[0].header.Get("x-acs-security-token"))
}

func TestCredentialProviderRefreshesSignedRequests(t *testing.T) {
	c, f := setupSDK(t)
	cfg := c.config
	cfg.AccessKeyID, cfg.AccessKeySecret, cfg.SecurityToken = "", "", ""
	var count atomic.Int32
	cfg.CredentialProvider = CredentialProviderFunc(func(context.Context) (Credentials, error) {
		n := count.Add(1)
		return Credentials{AccessKeyID: fmt.Sprintf("ak-%d", n), AccessKeySecret: "test-sk", SecurityToken: fmt.Sprintf("token-%d", n)}, nil
	})
	client, err := NewClient(cfg)
	require.NoError(t, err)
	require.Zero(t, count.Load())
	for i := 0; i < 2; i++ {
		_, _, err := client.ListFlows(context.Background(), ListFlowsInput{})
		require.NoError(t, err)
	}
	calls := f.callsFor("ListFlows")
	require.Len(t, calls, 2)
	for i, call := range calls {
		ak, token := fmt.Sprintf("ak-%d", i+1), fmt.Sprintf("token-%d", i+1)
		require.True(t, call.form.Get("AccessKeyId") == ak || strings.Contains(call.header.Get("Authorization"), ak))
		require.True(t, call.form.Get("SecurityToken") == token || call.header.Get("x-acs-security-token") == token)
	}
}

func TestCredentialProviderFailuresNeverReachFnF(t *testing.T) {
	c, f := setupSDK(t)
	cfg := c.config
	cfg.AccessKeyID, cfg.AccessKeySecret, cfg.SecurityToken = "", "", ""
	unavailable := errors.New("credential source unavailable")
	cfg.CredentialProvider = CredentialProviderFunc(func(context.Context) (Credentials, error) { return Credentials{}, unavailable })
	client, err := NewClient(cfg)
	require.NoError(t, err)
	_, _, err = client.ListFlows(context.Background(), ListFlowsInput{})
	require.ErrorIs(t, err, unavailable)
	cfg.CredentialProvider = CredentialProviderFunc(func(context.Context) (Credentials, error) { return Credentials{SecurityToken: "token-only"}, nil })
	client, err = NewClient(cfg)
	require.NoError(t, err)
	_, _, err = client.ListFlows(context.Background(), ListFlowsInput{})
	require.ErrorContains(t, err, "AccessKeyID")
	require.Empty(t, f.callsFor("ListFlows"))
}

func TestClientSupportsConcurrentReads(t *testing.T) {
	c, f := setupSDK(t)
	const requests = 8
	errors := make(chan error, requests)
	for i := 0; i < requests; i++ {
		go func() {
			_, _, err := c.ListFlows(context.Background(), ListFlowsInput{})
			errors <- err
		}()
	}
	for i := 0; i < requests; i++ {
		require.NoError(t, <-errors)
	}
	require.Len(t, f.callsFor("ListFlows"), requests)
}
