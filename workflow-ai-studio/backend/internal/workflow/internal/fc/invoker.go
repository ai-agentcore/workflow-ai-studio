// Package fc contains only the converter invocation contract. The host supplies
// the implementation and credentials; no AgentRun system account is assumed.
package fc

import "context"

type SystemFunctionInvoker interface {
	InvokeFunctionSync(context.Context, string, interface{}) ([]byte, error)
}
type InvokeFunc func(context.Context, string, interface{}) ([]byte, error)

func (f InvokeFunc) InvokeFunctionSync(ctx context.Context, name string, payload interface{}) ([]byte, error) {
	return f(ctx, name, payload)
}
