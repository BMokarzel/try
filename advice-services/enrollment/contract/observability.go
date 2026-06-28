package contract

import "context"

// Observability ports are minimal interfaces the application layer can
// optionally consume. The kernel defines the shape; the BFF plugs in
// concrete adapters (OTel, zap, Prometheus, etc.). All fields holding these
// interfaces in use cases are optional — a nil value means "no-op".

// Logger emits structured log events. Keep the surface tiny on purpose; richer
// logging is a BFF concern.
type Logger interface {
	Info(ctx context.Context, msg string, fields ...any)
	Error(ctx context.Context, msg string, err error, fields ...any)
}

// Tracer creates spans for cross-cutting tracing. Span is intentionally
// minimal — adapters can wrap richer OTel spans behind it.
type Tracer interface {
	Start(ctx context.Context, name string) (context.Context, Span)
}

// Span represents an in-progress trace span.
type Span interface {
	End()
	RecordError(err error)
}

// Metrics emits counters/gauges for the use case layer. Labels are passed as
// key/value pairs (even index = key) to avoid pulling a metric vendor type
// into the kernel.
type Metrics interface {
	Counter(name string, labels ...string)
}
