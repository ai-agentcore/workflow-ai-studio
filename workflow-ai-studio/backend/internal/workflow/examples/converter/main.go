// Run against a user-selected converter HTTP endpoint. No FnF resources are created.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
)

func run() error {
	endpoint := flag.String("endpoint", "http://127.0.0.1:9000/invoke", "complete converter HTTP(S) URL")
	input := flag.String("input", "", "Dify DSL YAML or JSON file")
	output := flag.String("output", "", "result JSON file; defaults to stdout")
	timeout := flag.Duration("timeout", 120*time.Second, "conversion timeout")
	flag.Parse()
	if *input == "" || *timeout <= 0 {
		return fmt.Errorf("-input is required and -timeout must be positive")
	}
	dsl, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	converter, err := workflow.NewConverter(workflow.ConverterConfig{Endpoint: *endpoint})
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	result, err := converter.ConvertFlowDSL(ctx, &workflow.ConvertFlowDSLInput{
		DSLSource: workflow.DSLSource{
			Provider: "dify", Encoding: "base64",
			Content: base64.StdEncoding.EncodeToString(dsl),
		},
	})
	if err != nil {
		var httpErr *workflow.ConverterHTTPError
		if errors.As(err, &httpErr) {
			return httpErr
		}
		return err
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if *output != "" {
		return os.WriteFile(*output, encoded, 0o600)
	}
	_, err = os.Stdout.Write(encoded)
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
