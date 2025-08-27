package observability

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

func Init(serviceName, serviceVersion, jaegerURL, logLevel string) (*trace.TracerProvider, *metric.MeterProvider, func(), error) {
	InitLogging(logLevel)

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(serviceVersion),
		),
	)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create resource: %w", err)
	}

	tracerProvider, tracerCleanup, err := InitTracing(res, jaegerURL)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to init tracing: %w", err)
	}

	meterProvider, metricsCleanup, err := InitMetrics(res)
	if err != nil {
		tracerCleanup()
		return nil, nil, nil, fmt.Errorf("failed to init metrics: %w", err)
	}

	otel.SetTracerProvider(tracerProvider)
	otel.SetMeterProvider(meterProvider)

	cleanup := func() {
		if tracerCleanup != nil {
			tracerCleanup()
		}
		if metricsCleanup != nil {
			metricsCleanup()
		}
	}

	return tracerProvider, meterProvider, cleanup, nil
}
