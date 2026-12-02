package workflow_test

import (
	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
	"fmt"
)

func ExampleNewClient() {
	// Supply values read from your application's configuration or environment.
	// Construction does not send any requests to FnF.
	client, err := workflow.NewClient(workflow.Config{
		Region:          "cn-hangzhou",
		Endpoint:        "fnf.example.invalid",
		AccessKeyID:     "example-ak",
		AccessKeySecret: "example-sk",
		// SecurityToken: "...", // Only for temporary STS credentials.
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(client != nil)
	// Output: true
}

func ExampleNewConverter() {
	converter, err := workflow.NewConverter(workflow.ConverterConfig{
		Endpoint: "http://127.0.0.1:9000/invoke",
	})
	if err != nil {
		panic(err)
	}
	// Construction validates configuration without sending an HTTP request.
	fmt.Println(converter != nil)
	// Output: true
}
