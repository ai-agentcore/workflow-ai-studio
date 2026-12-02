// This executable exercises the public workflow SDK against a user-selected
// FnF environment. It is not run by go test and never selects an account itself.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
)

type configuration struct {
	Region           string `json:"region"`
	Endpoint         string `json:"endpoint"`
	AccessKeyID      string `json:"accessKeyId"`
	AccessKeySecret  string `json:"accessKeySecret"`
	SecurityToken    string `json:"securityToken"`
	ExecutionRoleArn string `json:"executionRoleArn"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		os.Exit(1)
	}
}

func run() error {
	path := flag.String("config", "examples/smoke/config.json", "local JSON configuration")
	mode := flag.String("mode", "list", "list (read-only), lifecycle (temporary resources), or invoke (existing flow)")
	keep := flag.Bool("keep", false, "keep lifecycle resources for inspection")
	name := flag.String("flow", "", "existing workflow name for invoke mode")
	qualifier := flag.String("qualifier", "Default", "current definition or FnF alias for invoke mode")
	input := flag.String("input", `{"query":"SDK smoke test"}`, "JSON input for invoke mode")
	stream := flag.Bool("stream", false, "print raw streaming response in invoke mode")
	timeout := flag.Duration("timeout", 2*time.Minute, "overall operation deadline (cleanup has its own deadline)")
	flag.Parse()
	if *mode != "list" && *mode != "lifecycle" && *mode != "invoke" {
		return fmt.Errorf("unsupported mode %q", *mode)
	}
	if *timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}
	if *mode == "invoke" && *name == "" {
		return fmt.Errorf("invoke requires -flow")
	}
	cfg, err := readConfig(*path)
	if err != nil {
		return err
	}
	client, err := workflow.NewClient(workflow.Config{
		Region: cfg.Region, Endpoint: cfg.Endpoint,
		AccessKeyID: cfg.AccessKeyID, AccessKeySecret: cfg.AccessKeySecret,
		SecurityToken: cfg.SecurityToken,
	})
	if err != nil {
		return err
	}
	parent, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(parent, *timeout)
	defer cancel()
	fmt.Printf("FnF region=%s endpoint=%s mode=%s\n", cfg.Region, cfg.Endpoint, *mode)
	switch *mode {
	case "list":
		flows, page, err := client.ListFlows(ctx, workflow.ListFlowsInput{Limit: 20})
		if err != nil {
			return fmt.Errorf("ListFlows: %w", err)
		}
		for _, f := range flows {
			fmt.Printf("  %s  type=%s  id=%s\n", f.FlowName, f.Type, f.FlowID)
		}
		fmt.Printf("PASS ListFlows: first page has %d FDL-AI flows; hasMore=%t\n", len(flows), page.HasMore)
		return nil
	case "lifecycle":
		return lifecycle(ctx, client, cfg.ExecutionRoleArn, *keep)
	default:
		resp, err := client.InvokeFlow(ctx, *name, workflow.InvokeOptions{
			Qualifier: *qualifier, Protocol: workflow.ProtocolNative,
			Input: json.RawMessage(*input), Stream: *stream,
		})
		if err != nil {
			return fmt.Errorf("InvokeFlow: %w", err)
		}
		defer resp.Body.Close()
		fmt.Printf("HTTP %d Content-Type=%s\n", resp.StatusCode, resp.Header.Get("Content-Type"))
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("unexpected execution HTTP status %d", resp.StatusCode)
		}
		if *stream {
			// Forward chunks without buffering the entire answer. Terminal
			// event interpretation belongs to the selected streaming protocol.
			_, err = io.Copy(os.Stdout, resp.Body)
			return err
		}
		result, err := decodeExecution(resp.Body)
		if err != nil {
			return err
		}
		fmt.Printf("PASS InvokeFlow: execution=%s requestId=%s output=%s\n", result.Name, result.RequestID, result.Output)
		return nil
	}
}

func readConfig(path string) (configuration, error) {
	f, err := os.Open(path)
	if err != nil {
		return configuration{}, fmt.Errorf("open configuration (copy config.example.json to config.json and fill it): %w", err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	var cfg configuration
	if err := d.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("parse configuration: %w", err)
	}
	var extra interface{}
	if err := d.Decode(&extra); err != io.EOF {
		return cfg, fmt.Errorf("configuration must contain one JSON object")
	}
	return cfg, nil
}

func lifecycle(ctx context.Context, client *workflow.Client, role string, keep bool) (resultErr error) {
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	name := "sdk-smoke-" + hex.EncodeToString(suffix)
	fmt.Printf("Temporary flow: %s (keep=%t)\n", name, keep)
	var versions []string
	aliasCreated := false
	live := definition(name, "live")
	var roleArn *string
	if role != "" {
		roleArn = &role
	}
	_, err := client.CreateFlow(ctx, workflow.CreateFlowInput{FlowName: name, Definition: live, ExecutionRoleArn: roleArn})
	if err != nil {
		return fmt.Errorf("CreateFlow %s (if the request timed out, check whether it was created): %w", name, err)
	}
	defer func() {
		if keep {
			fmt.Printf("Kept resources under flow %s\n", name)
			return
		}
		// A canceled test still attempts to clean its own successfully created
		// resources. Failures are reported, never silently treated as success.
		cleanupCtx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		cleanup := func(label string, err error) {
			if err != nil {
				resultErr = errors.Join(resultErr, fmt.Errorf("cleanup %s for %s: %w", label, name, err))
			} else {
				fmt.Println("CLEAN", label)
			}
		}
		if aliasCreated {
			cleanup("alias smoke", client.DeleteFlowEndpoint(cleanupCtx, name, "smoke"))
		}
		for i := len(versions) - 1; i >= 0; i-- {
			cleanup("version "+versions[i], client.DeleteFlowVersion(cleanupCtx, name, versions[i]))
		}
		cleanup("flow "+name, client.DeleteFlow(cleanupCtx, name))
	}()
	fmt.Println("PASS CreateFlow")
	got, err := client.GetFlow(ctx, name)
	if err != nil {
		return fmt.Errorf("GetFlow: %w", err)
	}
	if got.Type != "FDL-AI" || strings.TrimSpace(got.Definition) != strings.TrimSpace(live) {
		return fmt.Errorf("GetFlow returned unexpected type or definition")
	}
	fmt.Println("PASS GetFlow")

	draft := definition(name, "draft")
	_, err = client.UpdateFlowDraft(ctx, name, workflow.UpdateFlowDraftInput{Definition: draft, Description: "SDK draft", ExecutionRoleArn: role})
	if err != nil {
		return fmt.Errorf("UpdateFlowDraft: %w", err)
	}
	saved, err := client.GetFlowDraft(ctx, name)
	if err != nil {
		return fmt.Errorf("GetFlowDraft: %w", err)
	}
	if strings.TrimSpace(saved.Definition) != strings.TrimSpace(draft) {
		return fmt.Errorf("draft did not round-trip")
	}
	fmt.Println("PASS UpdateFlowDraft/GetFlowDraft")

	version, err := client.PublishFlowVersion(ctx, name, workflow.PublishFlowVersionInput{})
	if err != nil {
		return fmt.Errorf("PublishFlowVersion: %w", err)
	}
	versions = append(versions, version.Version)
	snapshot, err := client.GetFlowVersion(ctx, name, version.Version)
	if err != nil {
		return fmt.Errorf("GetFlowVersion: %w", err)
	}
	if snapshot.Definition == nil || strings.TrimSpace(*snapshot.Definition) != strings.TrimSpace(live) {
		return fmt.Errorf("publishing current flow unexpectedly used the draft")
	}
	if _, _, err := client.ListFlowVersions(ctx, name, workflow.ListFlowVersionsInput{}); err != nil {
		return fmt.Errorf("ListFlowVersions: %w", err)
	}
	fmt.Println("PASS PublishFlowVersion/GetFlowVersion/ListFlowVersions (current, not draft)")

	_, err = client.CreateFlowEndpoint(ctx, name, workflow.CreateFlowEndpointInput{FlowEndpointName: "smoke", TargetVersion: &version.Version})
	if err != nil {
		return fmt.Errorf("CreateFlowEndpoint: %w", err)
	}
	aliasCreated = true
	ep, err := client.GetFlowEndpoint(ctx, name, "smoke")
	if err != nil {
		return fmt.Errorf("GetFlowEndpoint: %w", err)
	}
	if ep.TargetVersion != version.Version {
		return fmt.Errorf("alias version mismatch")
	}
	if _, _, err := client.ListFlowEndpoints(ctx, name, workflow.ListFlowEndpointsInput{}); err != nil {
		return fmt.Errorf("ListFlowEndpoints: %w", err)
	}
	if err := executeMarker(ctx, client, name, "smoke", "live"); err != nil {
		return err
	}
	fmt.Println("PASS Create/Get/ListFlowEndpoint and alias execution")

	_, err = client.UpdateFlow(ctx, name, workflow.UpdateFlowInput{Definition: &draft})
	if err != nil {
		return fmt.Errorf("UpdateFlow: %w", err)
	}
	if err := executeMarker(ctx, client, name, "Default", "draft"); err != nil {
		return err
	}
	if err := executeMarker(ctx, client, name, "smoke", "live"); err != nil {
		return err
	}
	next, err := client.PublishFlowVersion(ctx, name, workflow.PublishFlowVersionInput{})
	if err != nil {
		return fmt.Errorf("PublishFlowVersion after update: %w", err)
	}
	versions = append(versions, next.Version)
	if _, err := client.UpdateFlowEndpoint(ctx, name, "smoke", workflow.UpdateFlowEndpointInput{TargetVersion: &next.Version}); err != nil {
		return fmt.Errorf("UpdateFlowEndpoint: %w", err)
	}
	if err := executeMarker(ctx, client, name, "smoke", "draft"); err != nil {
		return err
	}
	fmt.Println("PASS UpdateFlow, current/version isolation, UpdateFlowEndpoint and execution")
	return nil
}

func definition(name, marker string) string {
	return fmt.Sprintf("Type: StateMachine\nName: %s\nSpecVersion: v1\nStartAt: Echo\nStates:\n  - Name: Echo\n    Type: Pass\n    OutputConstructor:\n      marker: %s\n    End: true\n", name, marker)
}

type executionResult struct {
	Status       string `json:"Status"`
	Output       string `json:"Output"`
	Name         string `json:"Name"`
	RequestID    string `json:"RequestId"`
	ErrorCode    string `json:"ErrorCode"`
	ErrorMessage string `json:"ErrorMessage"`
}

func decodeExecution(r io.Reader) (*executionResult, error) {
	var result executionResult
	if err := json.NewDecoder(r).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode execution response: %w", err)
	}
	// HTTP 200 does not imply successful workflow execution.
	if result.Status != "Succeeded" || result.ErrorCode != "" {
		return nil, fmt.Errorf("execution status=%q code=%s message=%s requestId=%s", result.Status, result.ErrorCode, result.ErrorMessage, result.RequestID)
	}
	return &result, nil
}

func executeMarker(ctx context.Context, client *workflow.Client, name, qualifier, marker string) error {
	resp, err := client.InvokeFlow(ctx, name, workflow.InvokeOptions{Qualifier: qualifier, Protocol: workflow.ProtocolNative, Input: json.RawMessage(`{}`)})
	if err != nil {
		return fmt.Errorf("InvokeFlow qualifier=%s: %w", qualifier, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("execution HTTP status %d", resp.StatusCode)
	}
	result, err := decodeExecution(resp.Body)
	if err != nil {
		return err
	}
	var output struct {
		Marker string `json:"marker"`
	}
	if err := json.Unmarshal([]byte(result.Output), &output); err != nil {
		return fmt.Errorf("decode flow output: %w", err)
	}
	if output.Marker != marker {
		return fmt.Errorf("qualifier=%s output marker=%q, expected=%q", qualifier, output.Marker, marker)
	}
	fmt.Printf("PASS InvokeFlow qualifier=%s marker=%s requestId=%s\n", qualifier, marker, result.RequestID)
	return nil
}
