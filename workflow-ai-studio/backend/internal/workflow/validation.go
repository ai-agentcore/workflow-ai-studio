package workflow

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/fnf/flowapi"
	"example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/policy"
	ferrors "example.com/ai-studio-sdk-lab/backend/internal/workflow/internal/util/errors"
	fnfapi "github.com/alibabacloud-go/fnf-20190315/v3/client"
	"github.com/alibabacloud-go/tea/tea"
)

var namePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,127}$`)

func invalid(message string) error { return ferrors.NewValidationError(message) }
func validateName(kind, name string) error {
	if !namePattern.MatchString(name) {
		return invalid(kind + " must match " + namePattern.String())
	}
	return nil
}
func validateEndpointName(name string) error {
	if name == "Default" {
		return invalid("Default is reserved for the current flow")
	}
	return validateName("endpoint name", name)
}
func validateVersion(version string) error {
	v, err := strconv.ParseUint(version, 10, 64)
	if err != nil || v == 0 {
		return invalid("version must be a positive integer")
	}
	return nil
}
func validateLimit(limit int32) error {
	if limit < 0 || limit > 100 {
		return invalid("limit must be 0..100; zero uses the default")
	}
	return nil
}
func validateDescription(s *string) error {
	if s != nil && len(*s) > 1024 {
		return invalid("description exceeds 1024 bytes")
	}
	return nil
}

// ValidateDefinition checks the document format and parsing limits. FnF owns
// node, strategy, credential and annotation validation and execution.
func ValidateDefinition(definition string) error {
	if err := policy.ValidateDefinition(definition); err != nil {
		return invalid(err.Error())
	}
	return nil
}

func validateFlowType(t *string) error {
	if tea.StringValue(t) != "FDL-AI" {
		return invalid("only FDL-AI workflows are supported")
	}
	return nil
}

func describeAIFlow(ctx context.Context, client fnf.FnFClient, name, version string) (*flowapi.DescribeFlowResponseBody, error) {
	req := &fnfapi.DescribeFlowRequest{Name: tea.String(name)}
	if version != "" {
		req.FlowVersion = tea.String(version)
	}
	resp, err := client.DescribeFlow(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("read FnF flow: %w", err)
	}
	if resp == nil || resp.Body == nil {
		return nil, missingBody("DescribeFlow")
	}
	if err := validateFlowType(resp.Body.Type); err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func routingWeights(target *string, weights []VersionWeight, creating bool) ([]VersionWeight, error) {
	if target != nil && len(weights) > 0 {
		return nil, invalid("specify targetVersion or routingConfiguration, not both")
	}
	if target != nil {
		weights = []VersionWeight{{Version: *target, Weight: 100}}
	}
	if len(weights) == 0 {
		if creating {
			return nil, invalid("endpoint requires targetVersion or routingConfiguration")
		}
		return nil, nil
	}
	if len(weights) > 2 {
		return nil, invalid("FnF supports at most two routing versions")
	}
	seen := map[string]bool{}
	total := int64(0)
	for _, w := range weights {
		if err := validateVersion(w.Version); err != nil {
			return nil, err
		}
		if seen[w.Version] || w.Weight < 0 || w.Weight > 100 {
			return nil, invalid("routing versions must be unique and weights in 0..100")
		}
		seen[w.Version] = true
		total += int64(w.Weight)
	}
	if total != 100 {
		return nil, invalid("routing weights must sum to 100")
	}
	return weights, nil
}
