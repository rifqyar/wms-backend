// Package tracing configures OpenTelemetry distributed tracing for the WMS platform.
package tracing

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
)

// Provider wraps the OpenTelemetry TracerProvider.
type Provider struct {
	provider *sdktrace.TracerProvider
}

// Setup initializes the OpenTelemetry tracer. In production, replace
// the stdout exporter with an OTLP exporter pointing to your collector.
func Setup(serviceName string) (*Provider, error) {
	// TODO: Replace with OTLP HTTP exporter for production:
	// exporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpoint(endpoint))
	exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		return nil, fmt.Errorf("tracing: create exporter: %w", err)
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("1.0.0"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("tracing: create resource: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)

	otel.SetTracerProvider(tp)

	return &Provider{provider: tp}, nil
}

// Tracer returns a named tracer for the specified component.
func (p *Provider) Tracer(component string) trace.Tracer {
	return p.provider.Tracer(component)
}

// Shutdown flushes and stops the tracer provider. Call in graceful shutdown.
func (p *Provider) Shutdown(ctx context.Context) error {
	return p.provider.Shutdown(ctx)
}
