package lab

// Resource discovery belongs to the HTTP host, not the workflow package.
// AgentCore uses its compatible generated SDK; only ListAllAgents needs a
// generic fallback. Other resource descriptors follow their generated ROA SDKs.
import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	api "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"
)

type resourceAPI struct{ version, path, query string }

var resourceAPIs = map[string]map[string]resourceAPI{
	"agentcore": {
		"ListAllAgents": {"2026-08-04", "/workspaces/{workspaceId}/agents", "maxResults nextToken"},
	},
	"agentrun": {
		"ListAgentRuntimes":         {"2025-09-10", "/2025-09-10/agents/runtimes", "agentRuntimeName pageNumber pageSize searchMode status workspaceId workspaceIds"},
		"ListAgentRuntimeEndpoints": {"2025-09-10", "/2025-09-10/agents/runtimes/{agentRuntimeId}/endpoints", "endpointName pageNumber pageSize searchMode"},
		"ListModelServices":         {"2025-09-10", "/2025-09-10/agents/model-services", "modelType pageNumber pageSize provider providerType workspaceId workspaceIds"},
		"ListTools":                 {"2025-09-10", "/2025-09-10/agents/tools", "pageNumber pageSize toolName toolType workspaceId workspaceIds"},
		"GetTool":                   {"2025-09-10", "/2025-09-10/agents/tools/{toolName}", ""},
		"GetCredential":             {"2025-09-10", "/2025-09-10/agents/credentials/{credentialName}", ""},
		"ListKnowledgeBases":        {"2025-09-10", "/2025-09-10/agents/knowledgebases", "pageNumber pageSize provider workspaceId workspaceIds"},
		"ListTemplates":             {"2025-09-10", "/2025-09-10/templates", "pageNumber pageSize status templateName templateType workspaceId workspaceIds"},
	},
	"fc3-api": {
		"ListFunctions":        {"2023-03-30", "/2023-03-30/functions", "limit nextToken prefix"},
		"ListAliases":          {"2023-03-30", "/2023-03-30/functions/{functionName}/aliases", "limit nextToken prefix"},
		"ListFunctionVersions": {"2023-03-30", "/2023-03-30/functions/{functionName}/versions", "direction limit nextToken"},
		"GetFunction":          {"2023-03-30", "/2023-03-30/functions/{functionName}", "qualifier"},
	},
	"devs": {
		"ListModelSets":             {"2023-07-14", "/2023-07-14/modelsets", "keyword labelSelector pageNumber pageSize"},
		"ListToolsets":              {"2023-07-14", "/2023-07-14/toolsets", "keyword labelSelector pageNumber pageSize"},
		"GetModelSet":               {"2023-07-14", "/2023-07-14/modelsets/{name}", ""},
		"GetToolset":                {"2023-07-14", "/2023-07-14/toolsets/{name}", ""},
		"FetchToolsetAuthorization": {"2023-07-14", "/2023-07-14/toolsets/{name}/fetchAuthorization", ""},
	},
	"sts": {"GetCallerIdentity": {"2015-04-01", "/", ""}},
	"ram": {"ListRoles": {"2015-05-01", "/", "Marker MaxItems"}},
}

type ResourceBridge struct {
	config    Config
	http      *http.Client
	mu        sync.Mutex
	accountID string
}

func NewResourceBridge(cfg Config) (*ResourceBridge, error) {
	if !regexp.MustCompile(`^[a-z]+-[a-z]+(?:-[0-9]+)?$`).MatchString(cfg.Region) {
		return nil, fmt.Errorf("invalid resource region: %s", cfg.Region)
	}
	return &ResourceBridge{config: cfg, http: &http.Client{Timeout: 30 * time.Second}}, nil
}

type resourceError struct {
	status  int
	message string
}

func (e *resourceError) Error() string { return e.message }

func (b *ResourceBridge) Call(ctx context.Context, product, action string, params map[string]interface{}) (interface{}, error) {
	product = strings.ToLower(product)
	if product == "agentcore" && action != "ListAllAgents" {
		return b.callAgentCore(ctx, action, params)
	}
	desc, ok := resourceAPIs[product][action]
	if !ok {
		return nil, &resourceError{501, "未接入资源接口: " + product + "/" + action}
	}
	path := desc.path
	for strings.Contains(path, "{") {
		start := strings.Index(path, "{")
		end := strings.Index(path[start:], "}") + start
		key := path[start+1 : end]
		value, err := resourcePathValue(params, key)
		if err != nil {
			return nil, err
		}
		path = path[:start] + url.PathEscape(value) + path[end+1:]
	}
	query := map[string]*string{}
	for _, key := range strings.Fields(desc.query) {
		if value, ok := params[key]; ok && value != nil && fmt.Sprint(value) != "" {
			query[key] = tea.String(fmt.Sprint(value))
		}
	}
	endpoint := product + "." + b.config.Region + ".aliyuncs.com"
	style, signature := "ROA", "ACS3-HMAC-SHA256"
	if product == "ram" {
		endpoint = "ram.aliyuncs.com"
	}
	if product == "ram" || product == "sts" {
		style, signature = "RPC", "v2"
	}
	if product == "fc3-api" {
		accountID, err := b.account(ctx)
		if err != nil {
			return nil, err
		}
		endpoint = accountID + "." + b.config.Region + ".fc.aliyuncs.com"
	}
	c, err := openapi.NewClient(&api.Config{Endpoint: tea.String(endpoint), RegionId: tea.String(b.config.Region), AccessKeyId: tea.String(b.config.AccessKeyID), AccessKeySecret: tea.String(b.config.AccessKeySecret), SecurityToken: tea.String(b.config.SecurityToken), SignatureAlgorithm: tea.String(signature), Protocol: tea.String("HTTPS")})
	if err != nil {
		return nil, err
	}
	c.HttpClient = contextHTTP{ctx, b.http}
	out, err := c.CallApi(&api.Params{Action: tea.String(action), Version: tea.String(desc.version), Protocol: tea.String("HTTPS"), Pathname: tea.String(path), Method: tea.String("GET"), AuthType: tea.String("AK"), Style: tea.String(style), ReqBodyType: tea.String("json"), BodyType: tea.String("json")}, &api.OpenApiRequest{Query: query}, &dara.RuntimeOptions{Autoretry: tea.Bool(false)})
	if err != nil {
		return nil, fmt.Errorf("%s/%s: %w", product, action, err)
	}
	if out["body"] == nil {
		return nil, fmt.Errorf("%s/%s returned no response body", product, action)
	}
	return out["body"], nil
}

func (b *ResourceBridge) account(ctx context.Context) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.accountID != "" {
		return b.accountID, nil
	}
	out, err := b.Call(ctx, "sts", "GetCallerIdentity", nil)
	if err != nil {
		return "", err
	}
	body, _ := out.(map[string]interface{})
	id, _ := body["AccountId"].(string)
	if !regexp.MustCompile(`^[0-9]+$`).MatchString(id) {
		return "", fmt.Errorf("STS GetCallerIdentity returned no valid AccountId")
	}
	b.accountID = id
	return id, nil
}

func (s *Server) resourceCall(r *http.Request, product, action string, params map[string]interface{}) (interface{}, error) {
	if s.Resources == nil || s.Mock {
		return nil, &resourceError{501, "模拟模式未连接云资源目录；请使用 cloud 模式"}
	}
	return s.Resources.Call(r.Context(), product, action, params)
}

func (s *Server) resourceFailure(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	var local *resourceError
	var cloud *tea.SDKError
	if errors.As(err, &local) {
		status = local.status
	}
	if errors.As(err, &cloud) && tea.IntValue(cloud.StatusCode) >= 400 && tea.IntValue(cloud.StatusCode) <= 599 {
		status = tea.IntValue(cloud.StatusCode)
	}
	message := err.Error()
	for _, secret := range []string{s.Config.AccessKeyID, s.Config.AccessKeySecret, s.Config.SecurityToken} {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[redacted]")
		}
	}
	consoleError(w, status, message)
}

func (s *Server) resources(w http.ResponseWriter, r *http.Request) {
	params := map[string]interface{}{}
	for key, values := range r.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		}
	}
	product, action := "agentrun", ""
	path := strings.TrimPrefix(r.URL.Path, "/api/developer/resources/")
	if r.Method == "POST" && path == "agent-endpoints" {
		if err := decode(r, &params); err != nil {
			s.resourceFailure(w, &resourceError{400, err.Error()})
			return
		}
		action = "ListAgentRuntimeEndpoints"
	} else if r.Method == "GET" {
		action = map[string]string{"tools": "ListTools", "models": "ListModelServices", "agent-runtimes": "ListAgentRuntimes", "knowledgebases": "ListKnowledgeBases", "templates": "ListTemplates"}[path]
		parts := strings.Split(path, "/")
		if len(parts) == 2 && parts[0] == "credentials" {
			action, params["credentialName"] = "GetCredential", parts[1]
		}
		if len(parts) == 2 && parts[0] == "tools" {
			action, params["toolName"] = "GetTool", parts[1]
		}
		if parts[0] == "functions" {
			product = "fc3-api"
			if len(parts) == 1 {
				action = "ListFunctions"
				if params["functionName"] != nil {
					params["prefix"] = params["functionName"]
				}
			}
			if len(parts) >= 2 {
				params["functionName"] = parts[1]
			}
			if len(parts) == 3 {
				action = map[string]string{"aliases": "ListAliases", "versions": "ListFunctionVersions"}[parts[2]]
			}
		}
	}
	if action == "" {
		s.resourceFailure(w, &resourceError{501, "未接入资源接口: " + r.Method + " " + path})
		return
	}
	if action == "ListTools" && params["keyword"] != nil {
		params["toolName"] = params["keyword"]
	}
	if action == "ListTemplates" && params["keyword"] != nil {
		params["templateName"] = params["keyword"]
	}
	if action == "ListModelServices" && params["modelType"] == nil {
		params["modelType"] = "llm"
	}
	out, err := s.resourceCall(r, product, action, params)
	if err != nil {
		s.resourceFailure(w, err)
		return
	}
	if product == "fc3-api" && (action == "ListAliases" || action == "ListFunctionVersions") {
		body := resourceData(out)
		field := "aliases"
		if action == "ListFunctionVersions" {
			field = "versions"
		}
		items, _ := body[field].([]interface{})
		seen := map[string]bool{}
		for {
			token, _ := body["nextToken"].(string)
			if token == "" {
				break
			}
			if seen[token] {
				s.resourceFailure(w, fmt.Errorf("FC repeated nextToken"))
				return
			}
			seen[token] = true
			params["nextToken"] = token
			next, err := s.resourceCall(r, product, action, params)
			if err != nil {
				s.resourceFailure(w, err)
				return
			}
			body = resourceData(next)
			page, _ := body[field].([]interface{})
			items = append(items, page...)
		}
		out = map[string]interface{}{field: items}
	}
	writeJSON(w, 200, out)
}

func resourceData(out interface{}) map[string]interface{} {
	body, _ := out.(map[string]interface{})
	if data, ok := body["data"].(map[string]interface{}); ok {
		return data
	}
	return body
}
