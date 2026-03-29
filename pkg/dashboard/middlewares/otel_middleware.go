package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/franszhafran/lkc-back-end/lib/telemetry"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
)

// OtelMiddleware creates an OpenTelemetry tracing middleware for Fiber
func OtelMiddleware(tel *telemetry.Telemetry) fiber.Handler {
	return func(c *fiber.Ctx) error {
		hasOtelDisabled := !tel.IsEnabled()
		if hasOtelDisabled {
			return c.Next()
		}

		// Extract trace context from headers
		ctx := c.UserContext()
		carrier := make(map[string]string)
		c.Request().Header.VisitAll(func(key, value []byte) {
			carrier[string(key)] = string(value)
		})

		// Create propagator and extract context
		propagator := propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		)
		ctx = propagator.Extract(ctx, &headerCarrier{headers: carrier})

		// Start span
		spanName := c.Method() + " " + c.Route().Path
		ctx, span := tel.StartSpan(ctx, spanName,
			attribute.String("http.method", c.Method()),
			attribute.String("http.url", c.OriginalURL()),
			attribute.String("http.route", c.Route().Path),
			attribute.String("http.user_agent", c.Get("User-Agent")),
			attribute.String("http.client_ip", c.IP()),
		)
		defer span.End()

		// Store context in Fiber context
		c.SetUserContext(ctx)

		// Process request
		err := c.Next()

		// Set response attributes
		statusCode := c.Response().StatusCode()
		tel.SetAttributes(span,
			attribute.Int("http.status_code", statusCode),
			attribute.Int64("http.response_size", int64(len(c.Response().Body()))),
		)

		// Record error if exists
		hasError := err != nil
		if hasError {
			tel.RecordError(span, err)
			span.SetStatus(codes.Error, err.Error())
		} else {
			isErrorStatus := statusCode >= 400
			if isErrorStatus {
				span.SetStatus(codes.Error, "HTTP error")
			} else {
				span.SetStatus(codes.Ok, "")
			}
		}

		return err
	}
}

// headerCarrier implements propagation.TextMapCarrier
type headerCarrier struct {
	headers map[string]string
}

func (h *headerCarrier) Get(key string) string {
	return h.headers[key]
}

func (h *headerCarrier) Set(key, value string) {
	h.headers[key] = value
}

func (h *headerCarrier) Keys() []string {
	keys := make([]string, 0, len(h.headers))
	for k := range h.headers {
		keys = append(keys, k)
	}
	return keys
}
