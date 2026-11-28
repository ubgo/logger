// Package otellogger bridges ubgo/logger into the OpenTelemetry Logs SDK: a
// Sink that emits each record through an otel log.Logger, so logs land in the
// same OTLP pipeline as traces/metrics with trace correlation from ctx.
package otellogger

import (
	"context"
	"fmt"

	logger "github.com/ubgo/logger"
	"go.opentelemetry.io/otel/attribute"
	otellog "go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
)

// Sink implements logger.Sink by emitting OTEL LogRecords.
type Sink struct {
	lg     otellog.Logger
	minLvl logger.Level
}

// New builds a Sink from an otel LoggerProvider scope name.
func New(name string, minLevel logger.Level) *Sink {
	return &Sink{lg: global.GetLoggerProvider().Logger(name), minLvl: minLevel}
}

// NewWithLogger wires an explicit otel log.Logger (e.g. from an SDK provider).
func NewWithLogger(lg otellog.Logger, minLevel logger.Level) *Sink {
	return &Sink{lg: lg, minLvl: minLevel}
}

func severity(l logger.Level) otellog.Severity {
	// ubgo Level IS the OTEL SeverityNumber (1..24) by design.
	return otellog.Severity(l)
}

// Emit implements logger.Sink. r.Ctx carries the active span so the SDK's
// processor attaches TraceId/SpanId/TraceFlags automatically.
func (s *Sink) Emit(r *logger.Record) error {
	if r.Level < s.minLvl {
		return nil
	}
	var rec otellog.Record
	rec.SetTimestamp(r.Time)
	rec.SetSeverity(severity(r.Level))
	rec.SetSeverityText(r.Level.String())
	rec.SetBody(attribute.StringValue(r.Message))
	for _, f := range r.Fields {
		rec.AddAttributes(toKV(f))
	}
	ctx := r.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	s.lg.Emit(ctx, rec)
	return nil
}

// Sync implements logger.Sink (the SDK processor owns flushing).
func (s *Sink) Sync() error { return nil }

// Close implements logger.Sink.
func (s *Sink) Close() error { return nil }

// toKV maps a ubgo Field to an OTEL attribute.KeyValue, the type the OTEL
// log API uses for record attributes since otel/log v0.21.0 (OpenTelemetry Go
// v1.45.0). Scalars stay typed; composites fall back to their fmt rendering.
func toKV(f logger.Field) attribute.KeyValue {
	switch v := f.Value().(type) {
	case string:
		return attribute.String(f.Key, v)
	case bool:
		return attribute.Bool(f.Key, v)
	case int64:
		return attribute.Int64(f.Key, v)
	case float64:
		return attribute.Float64(f.Key, v)
	default:
		return attribute.String(f.Key, fmt.Sprint(v))
	}
}
