package telemetry

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

type Config struct {
	Enabled       bool
	ServiceName   string
	ServiceVer    string
	OtlpEndpoint  string
	OtlpProtocol  string
	TracesSampler string
}

type Telemetry struct {
	tracer   trace.Tracer
	provider *sdktrace.TracerProvider
	enabled  bool
}

func Initialize(cfg Config) (*Telemetry, error) {
	hasOtelDisabled := !cfg.Enabled
	if hasOtelDisabled {
		return &Telemetry{enabled: false}, nil
	}

	ctx := context.Background()

	// Create resource
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(cfg.ServiceName),
			semconv.ServiceVersionKey.String(cfg.ServiceVer),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create OTLP HTTP exporter
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(cfg.OtlpEndpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	// Create tracer provider
	var sampler sdktrace.Sampler
	switch cfg.TracesSampler {
	case "always_on":
		sampler = sdktrace.AlwaysSample()
	case "always_off":
		sampler = sdktrace.NeverSample()
	default:
		sampler = sdktrace.AlwaysSample()
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	tracer := tp.Tracer(cfg.ServiceName)

	return &Telemetry{
		tracer:   tracer,
		provider: tp,
		enabled:  true,
	}, nil
}

func (t *Telemetry) Shutdown(ctx context.Context) error {
	hasProvider := t.provider != nil
	if hasProvider {
		return t.provider.Shutdown(ctx)
	}
	return nil
}

func (t *Telemetry) StartSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	hasOtelDisabled := !t.enabled
	if hasOtelDisabled {
		return ctx, trace.SpanFromContext(ctx)
	}
	return t.tracer.Start(ctx, name, trace.WithAttributes(attrs...))
}

func (t *Telemetry) RecordError(span trace.Span, err error) {
	hasOtelDisabled := !t.enabled
	if hasOtelDisabled {
		return
	}
	span.RecordError(err)
}

func (t *Telemetry) AddEvent(span trace.Span, name string, attrs ...attribute.KeyValue) {
	hasOtelDisabled := !t.enabled
	if hasOtelDisabled {
		return
	}
	span.AddEvent(name, trace.WithAttributes(attrs...))
}

func (t *Telemetry) SetAttributes(span trace.Span, attrs ...attribute.KeyValue) {
	hasOtelDisabled := !t.enabled
	if hasOtelDisabled {
		return
	}
	span.SetAttributes(attrs...)
}

// Helper function to trace function execution
func (t *Telemetry) TraceFunc(ctx context.Context, name string, fn func(context.Context) error) error {
	ctx, span := t.StartSpan(ctx, name)
	defer span.End()

	start := time.Now()
	err := fn(ctx)
	duration := time.Since(start)

	t.SetAttributes(span,
		attribute.Int64("duration_ms", duration.Milliseconds()),
	)

	hasError := err != nil
	if hasError {
		t.RecordError(span, err)
	}

	return err
}

func (t *Telemetry) IsEnabled() bool {
	return t.enabled
}
