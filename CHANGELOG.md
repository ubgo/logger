# Changelog

All notable changes to this project. Format loosely follows
[Keep a Changelog](https://keepachangelog.com/); this project uses semver
once v1.0.0 is tagged.

## [v0.1.1] — 2026-12-06

### Added

- **`ParseLevel(s string) (Level, error)`** and **`ErrUnknownLevel`**. Use case: an app reads its log level from configuration (`LOG_LEVEL=debug` in a container's environment, a flag, a config file) and had to keep its own copy of the name-to-level mapping, because the logger's parser was unexported; a copy drifts (one app knew `warn` but not `warning`, `trace` or a SeverityNumber). `ParseLevel` reads the band names `trace`, `debug`, `info`, `warn`/`warning`, `error`, `fatal` (case-insensitive, trimmed) or a raw SeverityNumber 1..24; anything else, the empty string included, is an error wrapping `ErrUnknownLevel` and no fallback is assumed, so the app picks its own. It reads back every name `MarshalText` writes. `LevelHandler` and `WatchConfigFile` now use it; what they accept is unchanged. Guide: README "Runtime log level" and docs/getting-started.md section 4; `ExampleParseLevel`, `TestParseLevel`.

## [v0.1.0] — 2026-05-19

First tagged foundation. Zero-allocation typed hot path
(295 ns/op · 0 B · 0 allocs — verified by a CI alloc-regression gate),
slogtest-conformant, all four plan phases landed. See sections below.

## [Unreleased]

### Fixed

- **`contrib/otel` builds against current OpenTelemetry Go (v1.45.0 through
  v1.47.0, where the Logs API became stable).** OpenTelemetry Go v1.45.0
  (`go.opentelemetry.io/otel/log` v0.21.0) removed `log.Value`,
  `log.KeyValue` and their constructors in favour of `attribute.Value` and
  `attribute.KeyValue` (upstream #8490), so the adapter failed to compile
  (`undefined: otellog.StringValue`, `undefined: otellog.KeyValue`, ...) in
  any build that also pulled a newer OpenTelemetry. The bridge now builds
  log bodies and attributes with `go.opentelemetry.io/otel/attribute`.
  **New minimum: OpenTelemetry Go v1.45.0 / `go.opentelemetry.io/otel/log`
  v0.21.0.** v1.44.0 and older can no longer be used with this adapter:
  the old and new log APIs take different value types, so no single source
  compiles against both. No change to the adapter's own API.

- **Data race in `ConfigWatcher`**: `OnReload` set the callback while the
  watcher goroutine read it. `onReload` is now mutex-guarded. Found by
  the new coverage suite under `-race`.

### Testing

- Comprehensive coverage suite: core statement coverage 67% → **94%**,
  all under `-race`, zero-alloc gate still green. Exercises every field
  kind, encoder, level helper, transport accessor, sink (fanout/net/
  http-batch/audit/syslog), processor, template/event/span path, and
  config-reload.

### Added — network + cloud sinks (final scope item)

- `NetSink` (TCP / UDP / TLS) with lazy dial + one-shot re-dial and a
  dropped counter.
- `SyslogSink` (Unix build-tagged, RFC 3164/5424 via stdlib, severity
  mapped).
- `HTTPBatchSink` primitive + `NewLokiSink` / `NewDatadogSink` /
  `NewElasticsearchSink` — batched, off-app-path delivery, dropped
  accounting, zero extra deps.
- `contrib/sentry`: WARN+ records → Sentry events (errors become
  exceptions, fields → context).

### Added — hot config reload (last planned feature)

- `WatchConfigFile`: zero-dep mtime-poll watcher applying a JSON config's
  level to a `LevelVar` at startup and on change; missing/invalid file
  keeps the last good level (graceful, never a silent zero). `OnReload`
  hook for app-specific knobs.

### Added — docs & final adapter

- `Example_*` tests (godoc / pkg.go.dev) — compile-checked usage docs
  for the core API, FingersCrossed, redaction, spans, templates, slog.
- **contrib/phuslu**: forward records into a phuslu/log writer.

### Added — engines & adapters

- **DisruptorTransport**: lock-free async engine — Vyukov bounded MPMC
  ring (per-slot sequence + CAS, no mutex), one drain goroutine,
  explicit OverflowPolicy + dropped-count, drains on Close. Race-tested
  with 8 producers × 2000 records on a 64-slot ring, zero loss.
- **contrib/zerolog**: forward records through a `zerolog.Logger`.
- **contrib/logr**: `logr.Logger` backed by ubgo (k8s/controller-runtime
  code runs on ubgo unchanged); V-level mapping + WithName/WithValues.

### Added — v2 round 3

- **Events-not-messages** (`Event`/`EventAt`): log a named typed event
  with no prose; `Record.EventName` (maps to OTEL EventName) is the
  primary index — analytics/AI friendly.
- **Tamper-evident audit** (`AuditSink` + `VerifyAudit`): SHA-256 hash
  chain over `prev || canonical`; detects edits, deletions, and
  reordering with the failing seq + reason. For provable security/audit
  logs.

### Added — v2 (Phase: differentiators round 2)

- **Spans-as-context** (`StartSpan`/`End`/`Fail`): scoped structured
  context with an outcome; child logs inherit span identity + fields;
  Eliot-style hierarchical `span_path` (task_level) so a flat stream
  reconstructs the causal tree. Single duration+outcome `span.end`
  record; `End` idempotent.
- **Message-template preservation** (`Infot`/`Warnt`/`Errort`/`Logt`):
  Serilog-style `"processed {count} files for {user}"` keeps the
  template as a stable `msg_template` key, renders the human `msg`, and
  emits `count`/`user` as structured fields — in one call. `{{`/`}}`
  escape. Convenience tier (renders a string; typed API stays the
  zero-alloc path).

### Added — v1 foundation (Phase 1)

- slog-native core: correct `slog.Handler` passing `testing/slogtest`
  (nested + inline groups, dotted prefixes, `LogValuer` resolve,
  preformatted `WithAttrs`).
- Type-safe generic fields (`String`, `Int[T]`, `Float[T]`, `Bool`, `Dur`,
  `Time`, `Err`, `Any`); scalars stored unboxed.
- OTEL-`SeverityNumber` level model (1–24) + runtime `LevelVar`.
- Pooled `Record`; `Processor` pipeline as the single extension seam
  (`ErrDrop` = sampling).
- Pluggable `Transport`: `Sync` / `Channel` / `Ring`, explicit
  `OverflowPolicy` (`Block` / `DropNewest` / `DropOldest`) + dropped-count.
- Encoders: JSON, console (TTY/`NO_COLOR` auto-detect), logfmt.
- Per-sink level+encoder `Fanout` with failure isolation.
- Lazy caller resolution.

### Added — differentiators (Phase 2)

- `FingersCrossed` scoped debug-on-error buffering (`FCScope`).
- `PathRedactor`: compiled path-DSL redaction (`*`, `**` wildcards;
  Mask / Hash / Drop).
- `EnrichProcessor` + `ContextWith`: MDC-equivalent bound fields +
  pluggable `TraceExtractor`.
- `DedupProcessor` with honest `deduped_count`.
- Runtime ops: `LevelHandler` (HTTP), `OnSIGHUP`, `CycleLevelOnSignal`,
  self-`Metrics` (+ JSON endpoint).

### Added — adapters (Phase 3)

- `RotatingFile`: owned size rotation + age/count retention + gzip +
  `Reopen()` for logrotate.
- `shim_std`: `StdLogger` / reversible `RedirectStdLog`.
- `contrib/logrus`, `contrib/zap`, `contrib/otel` (OTEL Logs bridge +
  W3C trace extractor) — subpath modules, heavy deps isolated.

### Known follow-ups

- Hot config-file reload; per-key token-bucket; tail-based sampling.
- zerolog / phuslu backend adapters.
- True lock-free Disruptor ring (interface already swappable).
- v2: message-template preservation, causal action trees, tamper-evident
  audit mode.
