package fnf

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func startFnFSpan(ctx context.Context, operation, flowName string) (context.Context, func(requestID string, err error)) {
	ctx, span := otel.Tracer("pkg/fnf").Start(ctx, "fnf."+operation, trace.WithAttributes(
		attribute.String("fnf.flow_name", flowName),
	))
	return ctx, func(requestID string, err error) {
		if requestID != "" {
			span.SetAttributes(attribute.String("fnf.request_id", requestID))
		}
		if err != nil {
			span.SetStatus(codes.Error, err.Error())
			span.RecordError(err)
		}
		span.End()
	}
}
