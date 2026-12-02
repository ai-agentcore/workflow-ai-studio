package fnf

import (
	"context"
	fnfclient "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/dara"
	"net/http"
)

// RuntimeClient is required by InvokeFlow. NewFnFClient implements it.
type RuntimeClient interface {
	FnFClient
	GetRawClient() *fnfclient.Client
	GetConfig() *FnFConfig
}

// ContextHTTPClient binds a request context without mutating the shared SDK
// client. It also lets hosts reuse their own connection pool.
type ContextHTTPClient struct {
	Context context.Context
	Client  *http.Client
	Base    dara.HttpClient
}

func (c ContextHTTPClient) Call(req *http.Request, transport *http.Transport) (*http.Response, error) {
	req = req.Clone(c.Context)
	if c.Client != nil {
		return c.Client.Do(req)
	}
	if c.Base != nil {
		return c.Base.Call(req, transport)
	}
	return http.DefaultClient.Do(req)
}
func (c *FnFClientImpl) clientForContext(ctx context.Context) *fnfclient.Client {
	clone := *c.client
	clone.HttpClient = ContextHTTPClient{Context: ctx, Client: c.httpClient, Base: c.client.HttpClient}
	return &clone
}
