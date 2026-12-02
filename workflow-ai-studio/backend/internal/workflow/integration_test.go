package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

type fixtureCall struct {
	action string
	form   url.Values
	header http.Header
}
type fnfFixture struct {
	t              *testing.T
	mu             sync.Mutex
	current, draft map[string]interface{}
	versions       map[string]map[string]interface{}
	aliases        map[string]map[string]interface{}
	calls          []fixtureCall
	listPages      map[string]map[string]interface{}
	failAction     string
	stream         bool
}

func copyObject(v map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(v))
	for k, x := range v {
		out[k] = x
	}
	return out
}
func applyForm(dst map[string]interface{}, form url.Values) error {
	// This SDK uses flattened RPC fields for tracing, JSON strings for the
	// other nested models.
	if v, ok := form["TracingConfiguration.Enabled"]; ok {
		enabled, err := strconv.ParseBool(v[0])
		if err != nil {
			return err
		}
		dst["TracingConfiguration"] = map[string]interface{}{"Enabled": enabled}
	}
	for _, k := range []string{"Name", "Definition", "Description", "RoleArn", "ResourceGroupId", "ExternalStorageLocation", "ExecutionMode", "Type"} {
		if v, ok := form[k]; ok {
			dst[k] = v[0]
		}
	}
	for _, k := range []string{"Environment", "LoggingConfiguration", "TracingConfiguration", "RoutingConfigurations"} {
		if v, ok := form[k]; ok {
			var value interface{}
			if err := json.Unmarshal([]byte(v[0]), &value); err != nil {
				return err
			}
			dst[k] = value
		}
	}
	return nil
}

// Real generated FnF SDK requests go through this TLS fixture. No DB, cloud
// credentials or external services are needed. FnF auth itself is not emulated.
func (f *fnfFixture) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	action := r.Form.Get("Action")
	if action == "" {
		action = r.Header.Get("x-acs-action")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, fixtureCall{action: action, form: r.Form, header: r.Header.Clone()})
	w.Header().Set("Content-Type", "application/json")
	failure := func(status int, code string) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]interface{}{"Code": code, "Message": "fixture failure", "RequestId": "fixture-request"})
	}
	if action == f.failAction {
		failure(403, "NoPermission")
		return
	}
	result := map[string]interface{}{"RequestId": "fixture-request"}
	switch action {
	case "CreateFlow":
		f.current = map[string]interface{}{"Id": "fnf-id", "Name": "demo", "CreatedTime": "created", "LastModifiedTime": "updated"}
		if err := applyForm(f.current, r.Form); err != nil {
			f.t.Error(err)
		}
		result = copyObject(f.current)
	case "DescribeFlow":
		data := f.current
		if v := r.Form.Get("FlowVersion"); v != "" {
			data = f.versions[v]
		}
		if data == nil {
			failure(404, "FlowNotExists")
			return
		}
		result = copyObject(data)
	case "UpdateFlow":
		if err := applyForm(f.current, r.Form); err != nil {
			f.t.Error(err)
		}
		// Like FnF, an update invalidates the old draft.
		f.draft = nil
		result = copyObject(f.current)
	case "ListFlows":
		if f.listPages != nil {
			result = f.listPages[r.Form.Get("NextToken")]
		} else {
			flows := []interface{}{}
			if f.current != nil {
				flows = append(flows, f.current)
			}
			result["Flows"] = flows
		}
	case "UpdateFlowDraft":
		// Preserve FnF's potentially surprising base: current flow, not draft.
		f.draft = copyObject(f.current)
		if err := applyForm(f.draft, r.Form); err != nil {
			f.t.Error(err)
		}
		result = copyObject(f.draft)
	case "DescribeFlowDraft":
		if f.draft == nil {
			result = copyObject(f.current)
		} else {
			result = copyObject(f.draft)
		}
	case "PublishFlowVersion":
		v := strconv.Itoa(len(f.versions) + 1)
		f.versions[v] = copyObject(f.current)
		result["Version"], result["FlowName"], result["CreatedTime"], result["Description"] = v, "demo", "published", r.Form.Get("Description")
	case "ListFlowVersions":
		result["FlowVersions"] = []interface{}{map[string]interface{}{"Version": "1", "CreatedTime": "published", "Description": "release note"}}
		result["NextToken"] = "versions-next"
	case "DeleteFlowVersion":
		version := r.Form.Get("FlowVersion")
		for _, a := range f.aliases {
			for _, raw := range a["RoutingConfigurations"].([]interface{}) {
				if raw.(map[string]interface{})["Version"] == version {
					failure(409, "FlowVersionInUse")
					return
				}
			}
		}
		delete(f.versions, version)
	case "CreateFlowAlias":
		a := map[string]interface{}{"CreatedTime": "alias-created"}
		if err := applyForm(a, r.Form); err != nil {
			f.t.Error(err)
		}
		f.aliases[r.Form.Get("Name")] = a
		result = copyObject(a) // Create returns a flat alias, Update/Describe wrap it.
	case "UpdateFlowAlias":
		a := f.aliases[r.Form.Get("Name")]
		if a == nil {
			failure(404, "FlowAliasNotExists")
			return
		}
		if err := applyForm(a, r.Form); err != nil {
			f.t.Error(err)
		}
		result["Alias"] = a
	case "DescribeFlowAlias":
		a := f.aliases[r.Form.Get("Name")]
		if a == nil {
			failure(404, "FlowAliasNotExists")
			return
		}
		result["Alias"] = a
	case "ListFlowAliases":
		aliases := []interface{}{}
		for _, a := range f.aliases {
			aliases = append(aliases, a)
		}
		result["Aliases"], result["NextToken"] = aliases, "aliases-next"
	case "DeleteFlowAlias":
		delete(f.aliases, r.Form.Get("Name"))
	case "DeleteFlow":
		f.current, f.draft = nil, nil
	case "ChangeResourceGroup":
		if r.Form.Get("ResourceId") != "demo" {
			failure(404, "EntityNotExist.ResourceId")
			return
		}
		f.current["ResourceGroupId"] = r.Form.Get("NewResourceGroupId")
	case "StartSyncExecution":
		if f.stream {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: first\n\n")
			w.(http.Flusher).Flush()
			f.mu.Unlock()
			<-r.Context().Done()
			f.mu.Lock()
			return
		}
		result["output"] = "ok"
	default:
		f.t.Errorf("unexpected FnF action %q", action)
		failure(400, "UnknownAction")
		return
	}
	json.NewEncoder(w).Encode(result)
}

func setupSDK(t *testing.T) (*Client, *fnfFixture) {
	t.Helper()
	f := &fnfFixture{t: t, versions: map[string]map[string]interface{}{}, aliases: map[string]map[string]interface{}{}}
	server := httptest.NewTLSServer(f)
	t.Cleanup(server.Close)
	c, err := NewClient(Config{
		Region: "cn-hangzhou", Endpoint: strings.TrimPrefix(server.URL, "https://"),
		AccessKeyID: "test-ak", AccessKeySecret: "test-sk", SecurityToken: "test-sts",
		HTTPClient: server.Client(),
	})
	require.NoError(t, err)
	return c, f
}
func (f *fnfFixture) callsFor(action string) []fixtureCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []fixtureCall
	for _, c := range f.calls {
		if c.action == action {
			out = append(out, c)
		}
	}
	return out
}
func (f *fnfFixture) modify(fn func()) { f.mu.Lock(); defer f.mu.Unlock(); fn() }
func seedFlow(t *testing.T, c *Client) {
	t.Helper()
	_, err := c.CreateFlow(context.Background(), CreateFlowInput{FlowName: "demo", Definition: validDefinition})
	require.NoError(t, err)
}

func TestStatelessLifecycleAndRemoteSourceOfTruth(t *testing.T) {
	c, f := setupSDK(t)
	ctx := context.Background()
	desc, role, group, storage := "current description", "role-a", "rg-a", "oss://initial"
	env := &EnvironmentConfiguration{Variables: []EnvironmentVariable{{Name: "GREETING", Value: "hello", Description: "demo"}}}
	out, err := c.CreateFlow(ctx, CreateFlowInput{FlowName: "demo", Definition: validDefinition, Description: &desc, ExecutionRoleArn: &role, ResourceGroupID: &group, ExternalStorageLocation: &storage, EnvironmentConfiguration: env, TracingConfiguration: &TracingConfiguration{Enabled: true}, LoggingConfiguration: &LoggingConfiguration{Destinations: []LogDestination{{SLSLogDestination: &SLSLogDestination{Project: "p", LogStore: "l"}}}}})
	require.NoError(t, err)
	require.Equal(t, "fnf-id", out.FlowID)
	require.Equal(t, "FDL-AI", out.Type)
	require.Equal(t, "Express", out.ExecutionMode)
	require.Equal(t, env, out.EnvironmentConfiguration)
	require.Equal(t, storage, out.ExternalStorageLocation)
	require.Equal(t, "p", out.LoggingConfiguration.Destinations[0].SLSLogDestination.Project)
	require.True(t, out.TracingConfiguration.Enabled)
	calls := f.callsFor("CreateFlow")
	require.Len(t, calls, 1)
	require.JSONEq(t, `{"Destinations":[{"SLSLogDestination":{"Project":"p","LogStore":"l"}}]}`, calls[0].form.Get("LoggingConfiguration"))
	require.JSONEq(t, `{"Variables":[{"Name":"GREETING","Value":"hello","Description":"demo"}]}`, calls[0].form.Get("Environment"))
	require.Equal(t, "true", calls[0].form.Get("TracingConfiguration.Enabled"))
	require.NotContains(t, calls[0].form, "TracingConfiguration")
	require.True(t, calls[0].form.Get("SecurityToken") == "test-sts" || calls[0].header.Get("x-acs-security-token") == "test-sts")

	// A new SDK client can see an existing FnF resource without importing it.
	fresh, err := NewClient(c.config)
	require.NoError(t, err)
	got, err := fresh.GetFlow(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, out, *got)
	list, page, err := fresh.ListFlows(ctx, ListFlowsInput{})
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, storage, list[0].ExternalStorageLocation)
	require.Equal(t, out.TracingConfiguration, list[0].TracingConfiguration)
	require.Nil(t, list[0].LoggingConfiguration)
	require.False(t, page.HasMore)

	draft := strings.Replace(validDefinition, "Name: demo", "Name: draft", 1)
	_, err = c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{Definition: draft, Description: "draft description", ExecutionRoleArn: "role-b", EnvironmentConfiguration: *env})
	require.NoError(t, err)
	d, err := fresh.GetFlowDraft(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, draft, d.Definition)
	require.Equal(t, "draft description", d.Description)
	require.Equal(t, "role-b", d.ExecutionRoleArn)
	version, err := c.PublishFlowVersion(ctx, "demo", PublishFlowVersionInput{Description: &desc})
	require.NoError(t, err)
	require.Equal(t, "1", version.Version)
	require.Nil(t, version.Definition) // FnF publish returns a summary.
	snapshot, err := c.GetFlowVersion(ctx, "demo", "1")
	require.NoError(t, err)
	require.Equal(t, validDefinition, *snapshot.Definition) // never published draft
	require.Equal(t, desc, *snapshot.FlowDescription)
	require.Equal(t, env, snapshot.EnvironmentConfiguration)
	require.Equal(t, out.LoggingConfiguration, snapshot.LoggingConfiguration)
	versions, vp, err := c.ListFlowVersions(ctx, "demo", ListFlowVersionsInput{Limit: 3, NextToken: "v-start"})
	require.NoError(t, err)
	require.Len(t, versions, 1)
	require.Nil(t, versions[0].Definition)
	require.Equal(t, "versions-next", vp.NextToken)
	require.Equal(t, "v-start", f.callsFor("ListFlowVersions")[0].form.Get("NextToken"))

	storage = "oss://changed"
	updated, err := c.UpdateFlow(ctx, "demo", UpdateFlowInput{Definition: &draft, ExternalStorageLocation: &storage, EnvironmentConfiguration: &EnvironmentConfiguration{}, LoggingConfiguration: &LoggingConfiguration{}, TracingConfiguration: &TracingConfiguration{}})
	require.NoError(t, err)
	require.Equal(t, storage, updated.ExternalStorageLocation)
	require.NotNil(t, updated.LoggingConfiguration)
	require.Empty(t, updated.LoggingConfiguration.Destinations)
	require.Equal(t, &TracingConfiguration{Enabled: false}, updated.TracingConfiguration)
	got, err = c.GetFlow(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, storage, got.ExternalStorageLocation)
	require.Empty(t, got.EnvironmentConfiguration.Variables)
	require.Empty(t, got.LoggingConfiguration.Destinations)
	require.False(t, got.TracingConfiguration.Enabled)
	require.NoError(t, c.ChangeFlowResourceGroup(ctx, "demo", "rg-b"))
	got, err = c.GetFlow(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, "rg-b", got.ResourceGroupID)

	v := "1"
	ep, err := c.CreateFlowEndpoint(ctx, "demo", CreateFlowEndpointInput{FlowEndpointName: "prod", TargetVersion: &v, Description: &desc})
	require.NoError(t, err)
	require.Equal(t, "prod", ep.FlowEndpointName)
	require.Equal(t, "1", ep.TargetVersion)
	fetched, err := fresh.GetFlowEndpoint(ctx, "demo", "prod")
	require.NoError(t, err)
	require.Equal(t, ep, *fetched)
	eps, ap, err := c.ListFlowEndpoints(ctx, "demo", ListFlowEndpointsInput{Limit: 2, NextToken: "a-start"})
	require.NoError(t, err)
	require.Equal(t, []FlowEndpointOutput{ep}, eps)
	require.Equal(t, "aliases-next", ap.NextToken)
	require.Equal(t, "a-start", f.callsFor("ListFlowAliases")[0].form.Get("NextToken"))
	desc = "updated alias description"
	ep, err = c.UpdateFlowEndpoint(ctx, "demo", "prod", UpdateFlowEndpointInput{Description: &desc})
	require.NoError(t, err)
	require.Equal(t, desc, ep.Description)
	require.Equal(t, "1", ep.TargetVersion)
	require.Error(t, c.DeleteFlowVersion(ctx, "demo", "1")) // FnF prevents deletion

	for _, protocol := range []Protocol{ProtocolNative, ProtocolDifyWorkflow, ProtocolDifyChatflow, ProtocolOpenAI} {
		sessionID := "session-1"
		if protocol == ProtocolDifyWorkflow {
			sessionID = ""
		}
		resp, err := fresh.InvokeFlow(ctx, "demo", InvokeOptions{Qualifier: "prod", Protocol: protocol, Input: json.RawMessage(`{"query":"hello"}`), ExecutionName: "test-run", SessionID: sessionID})
		require.NoError(t, err)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
		require.Contains(t, string(body), `"output":"ok"`)
	}
	starts := f.callsFor("StartSyncExecution")
	require.Len(t, starts, 4)
	require.Equal(t, "prod", starts[0].form.Get("Qualifier"))
	require.Equal(t, "dify-workflow-compatible", starts[1].header.Get("x-fnf-flow-agent-protocol"))
	require.Equal(t, "prod", starts[1].header.Get("x-fnf-dify-compatible-workflow-id"))
	require.Contains(t, starts[2].form.Get("Input"), `"workflow_id":"prod"`)
	require.Equal(t, "prod", starts[3].header.Get("x-fnf-openai-chat-completion-compatible-qualifier"))
	require.NoError(t, c.DeleteFlowEndpoint(ctx, "demo", "prod"))
	require.NoError(t, c.DeleteFlowVersion(ctx, "demo", "1"))
	require.NoError(t, c.DeleteFlow(ctx, "demo"))
	_, err = fresh.GetFlow(ctx, "demo")
	require.Error(t, err)
}

func TestListFiltersWithoutLosingRemoteCursor(t *testing.T) {
	c, f := setupSDK(t)
	f.modify(func() {
		f.listPages = map[string]map[string]interface{}{
			"":     {"Flows": []interface{}{map[string]interface{}{"Name": "standard", "Type": "FDL"}}, "NextToken": "next"},
			"next": {"Flows": []interface{}{map[string]interface{}{"Name": "outside-sdk", "Id": "existing-id", "Type": "FDL-AI"}}},
		}
	})
	group := "rg-filter"
	first, page, err := c.ListFlows(context.Background(), ListFlowsInput{Limit: 1, ResourceGroupID: &group})
	require.NoError(t, err)
	require.Empty(t, first)
	require.True(t, page.HasMore)
	second, page, err := c.ListFlows(context.Background(), ListFlowsInput{NextToken: page.NextToken, Limit: 1, ResourceGroupID: &group})
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.Equal(t, "outside-sdk", second[0].FlowName)
	require.False(t, page.HasMore)
	calls := f.callsFor("ListFlows")
	require.Equal(t, "1", calls[0].form.Get("Limit"))
	require.Equal(t, "rg-filter", calls[0].form.Get("ResourceGroupId"))
	require.Equal(t, "next", calls[1].form.Get("NextToken"))
}

func TestUpdateDescriptionOmitsOptionalFlowConfiguration(t *testing.T) {
	c, f := setupSDK(t)
	seedFlow(t, c)
	description := "edited"
	_, err := c.UpdateFlow(context.Background(), "demo", UpdateFlowInput{Description: &description})
	require.NoError(t, err)
	for _, action := range []string{"CreateFlow", "UpdateFlow"} {
		calls := f.callsFor(action)
		require.Len(t, calls, 1)
		for _, field := range []string{"LoggingConfiguration", "TracingConfiguration.Enabled", "ExternalStorageLocation", "Environment"} {
			require.NotContains(t, calls[0].form, field, "%s must omit %s", action, field)
		}
	}
}

func TestDraftFullSavePreservesAndExplicitlyClearsValues(t *testing.T) {
	c, f := setupSDK(t)
	seedFlow(t, c)
	ctx := context.Background()
	_, err := c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{})
	require.Error(t, err)
	require.Empty(t, f.callsFor("UpdateFlowDraft"))
	text := strings.Replace(validDefinition, "Name: demo", "Name: draft", 1)
	input := UpdateFlowDraftInput{Definition: text, Description: "draft", ExecutionRoleArn: "draft-role", EnvironmentConfiguration: EnvironmentConfiguration{Variables: []EnvironmentVariable{{Name: "x", Value: "a"}}}}
	_, err = c.UpdateFlowDraft(ctx, "demo", input)
	require.NoError(t, err)
	got, err := c.GetFlowDraft(ctx, "demo")
	require.NoError(t, err)
	_, err = c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{Definition: got.Definition, Description: got.Description, ExecutionRoleArn: got.ExecutionRoleArn, EnvironmentConfiguration: EnvironmentConfiguration{Variables: []EnvironmentVariable{{Name: "x", Value: "b"}}}})
	require.NoError(t, err)
	got, err = c.GetFlowDraft(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, text, got.Definition)
	require.Equal(t, "draft", got.Description)
	require.Equal(t, "draft-role", got.ExecutionRoleArn)
	require.Equal(t, "b", got.EnvironmentConfiguration.Variables[0].Value)
	_, err = c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{Definition: text})
	require.NoError(t, err)
	got, err = c.GetFlowDraft(ctx, "demo")
	require.NoError(t, err)
	require.Empty(t, got.Description)
	require.Empty(t, got.ExecutionRoleArn)
	require.Empty(t, got.EnvironmentConfiguration.Variables)
	last := f.callsFor("UpdateFlowDraft")[2].form
	require.Contains(t, last, "Description")
	require.Contains(t, last, "RoleArn")
	require.Contains(t, last, "Environment")
}

func TestNonAIResourceCannotBeChangedOrExecuted(t *testing.T) {
	c, f := setupSDK(t)
	seedFlow(t, c)
	f.modify(func() { f.current["Type"] = "FDL" })
	ctx := context.Background()
	_, err := c.GetFlow(ctx, "demo")
	require.ErrorContains(t, err, "FDL-AI")
	_, err = c.UpdateFlow(ctx, "demo", UpdateFlowInput{Definition: &validDefinitionCopy})
	require.ErrorContains(t, err, "FDL-AI")
	_, err = c.UpdateFlowDraft(ctx, "demo", UpdateFlowDraftInput{Definition: validDefinition})
	require.ErrorContains(t, err, "FDL-AI")
	_, err = c.PublishFlowVersion(ctx, "demo", PublishFlowVersionInput{})
	require.ErrorContains(t, err, "FDL-AI")
	require.ErrorContains(t, c.DeleteFlow(ctx, "demo"), "FDL-AI")
	require.ErrorContains(t, c.DeleteFlowVersion(ctx, "demo", "1"), "FDL-AI")
	require.ErrorContains(t, c.DeleteFlowEndpoint(ctx, "demo", "prod"), "FDL-AI")
	_, err = c.InvokeFlow(ctx, "demo", InvokeOptions{Input: json.RawMessage(`{}`)})
	require.ErrorContains(t, err, "FDL-AI")
	for _, action := range []string{"UpdateFlow", "UpdateFlowDraft", "PublishFlowVersion", "DeleteFlow", "DeleteFlowVersion", "DeleteFlowAlias", "StartSyncExecution"} {
		require.Empty(t, f.callsFor(action), action)
	}
}

var validDefinitionCopy = validDefinition

func TestWriteAndExecutionFailuresAreNotRetried(t *testing.T) {
	c, f := setupSDK(t)
	f.modify(func() { f.failAction = "CreateFlow" })
	_, err := c.CreateFlow(context.Background(), CreateFlowInput{FlowName: "demo", Definition: validDefinition})
	require.Error(t, err)
	require.Len(t, f.callsFor("CreateFlow"), 1)
	f.modify(func() { f.failAction = "" })
	seedFlow(t, c)
	f.modify(func() { f.failAction = "StartSyncExecution" })
	_, err = c.InvokeFlow(context.Background(), "demo", InvokeOptions{Input: json.RawMessage(`{}`)})
	require.Error(t, err)
	require.Len(t, f.callsFor("StartSyncExecution"), 1)
}

func TestStreamReturnsBeforeCompletionAndCancels(t *testing.T) {
	c, f := setupSDK(t)
	seedFlow(t, c)
	f.modify(func() { f.stream = true })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := c.InvokeFlow(ctx, "demo", InvokeOptions{Stream: true, Input: json.RawMessage(`{}`)})
	require.NoError(t, err)
	defer resp.Body.Close()
	buf := make([]byte, len("data: first\n\n"))
	_, err = io.ReadFull(resp.Body, buf)
	require.NoError(t, err)
	require.Equal(t, "data: first\n\n", string(buf))
	cancel()
	_, err = io.ReadAll(resp.Body)
	require.Error(t, err)
}

func TestCredentialRefreshAndCancellation(t *testing.T) {
	var n atomic.Int32
	client, err := NewClient(Config{Region: "cn-hangzhou", Endpoint: "example.invalid", CredentialProvider: CredentialProviderFunc(func(ctx context.Context) (Credentials, error) {
		return Credentials{AccessKeyID: fmt.Sprint(n.Add(1)), AccessKeySecret: "test-sk"}, nil
	})})
	require.NoError(t, err)
	for i := 0; i < 2; i++ {
		_, err := client.client(context.Background())
		require.NoError(t, err)
	}
	require.EqualValues(t, 2, n.Load())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = client.client(ctx)
	require.True(t, errors.Is(err, context.Canceled))
	require.EqualValues(t, 2, n.Load())
}
