package lab

// This adapter provides debug/history APIs alongside the workflow package.
// All requests here go to FnF, never AgentRun.
import (
	"context"
	"fmt"
	"io"
	"net/http"

	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	api "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	openapiutil "github.com/alibabacloud-go/openapi-util/service"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
)

type DebugBridge struct {
	client *openapi.Client
	http   *http.Client
}

func NewDebugBridge(cfg workflow.Config) (*DebugBridge, error) {
	c, err := openapi.NewClient(&api.Config{Endpoint: tea.String(cfg.Endpoint), RegionId: tea.String(cfg.Region), AccessKeyId: tea.String(cfg.AccessKeyID), AccessKeySecret: tea.String(cfg.AccessKeySecret), SecurityToken: tea.String(cfg.SecurityToken), SignatureAlgorithm: tea.String("v2"), Protocol: tea.String("HTTPS")})
	return &DebugBridge{client: c, http: cfg.HTTPClient}, err
}

type contextHTTP struct {
	ctx    context.Context
	client *http.Client
}

func (c contextHTTP) Call(r *http.Request, t *http.Transport) (*http.Response, error) {
	client := c.client
	if client == nil {
		client = &http.Client{Transport: t}
	}
	return client.Do(r.Clone(c.ctx))
}
func (b *DebugBridge) Call(ctx context.Context, action string, body map[string]interface{}) (*workflow.InvokeResponse, error) {
	switch action {
	case "StartDebugExecution", "ListExecutions", "DescribeExecution", "GetExecutionHistory":
	default:
		return nil, fmt.Errorf("unsupported FnF debug action: %s", action)
	}
	c := *b.client
	c.HttpClient = contextHTTP{ctx, b.http}
	res, err := c.CallApi(&api.Params{Action: tea.String(action), Version: tea.String("2019-03-15"), Protocol: tea.String("HTTPS"), Pathname: tea.String("/"), Method: tea.String("POST"), AuthType: tea.String("AK"), Style: tea.String("RPC"), ReqBodyType: tea.String("formData"), BodyType: tea.String("binary")}, &api.OpenApiRequest{Body: openapiutil.ParseToMap(body)}, &dara.RuntimeOptions{Autoretry: tea.Bool(false)})
	if err != nil {
		return nil, err
	}
	reader, ok := res["body"].(io.ReadCloser)
	if !ok {
		return nil, fmt.Errorf("FnF returned no body")
	}
	status, ok := res["statusCode"].(int)
	if !ok {
		reader.Close()
		return nil, fmt.Errorf("FnF returned no status")
	}
	out := &workflow.InvokeResponse{StatusCode: status, Header: make(http.Header), Body: reader}
	if h, ok := res["headers"].(map[string]*string); ok {
		for k, v := range h {
			if v != nil {
				out.Header.Set(k, *v)
			}
		}
	}
	return out, nil
}
