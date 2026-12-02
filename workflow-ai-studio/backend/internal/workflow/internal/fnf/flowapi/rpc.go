package flowapi

import (
	"net/http"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	sdk "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/dara"
)

// Get sends the generated RPC query parameters and decodes the extended response.
func Get[T any](client *sdk.Client, action string, input any) (*Response[T], error) {
	req := &openapi.OpenApiRequest{Query: openapiutil.Query(openapiutil.ParseToMap(input))}
	return call[T](client, action, http.MethodGet, req)
}

func Post[T any](client *sdk.Client, action string, input any) (*Response[T], error) {
	body := openapiutil.ParseToMap(input)
	// FnF accepts these two structures as JSON strings inside the form.
	// TracingConfiguration follows normal RPC flattening (TracingConfiguration.Enabled).
	for _, name := range []string{"Environment", "LoggingConfiguration"} {
		if value, ok := body[name]; ok {
			body[name] = dara.Stringify(value)
		}
	}
	return call[T](client, action, http.MethodPost, &openapi.OpenApiRequest{Body: body})
}

func call[T any](client *sdk.Client, action, method string, req *openapi.OpenApiRequest) (*Response[T], error) {
	params := &openapi.Params{
		Action: dara.String(action), Version: dara.String("2019-03-15"),
		Protocol: dara.String("HTTPS"), Pathname: dara.String("/"), Method: dara.String(method),
		AuthType: dara.String("AK"), Style: dara.String("RPC"),
		ReqBodyType: dara.String("formData"), BodyType: dara.String("json"),
	}
	raw, err := client.CallApi(params, req, &dara.RuntimeOptions{})
	if err != nil {
		return nil, err
	}
	var out Response[T]
	if err := dara.Convert(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
