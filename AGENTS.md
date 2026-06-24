# AGENTS.md — codebase map for AI agents

Read this first. Orientation map for `ubgo/logger` so a fresh agent knows the architecture and where to change things, without reading all 40 files.

## What this repo is

`ubgo/logger` is a **pluggable, adapter-based, `log/slog`-native structured logging library** for Go: zero-allocation on the hot path, and a drop-in upgrade from zap/zerolog/logrus/slog/logr. It *is* a correct `slog.Handler` (passes `testing/slogtest`) but ships a `zapcore`-quality composable backend: a processor pipeline (enrich/redact/sample/dedup), per-sink level + encoder + failure isolation, off-hot-path transports with explicit backpressure, plus FingersCrossed debug-on-error, spans-as-context, tamper-evident audit, runtime level control, and an OTEL log bridge. See `README.md` (469 lines) and `docs/`.

## Modules

| Path | Module | Role |
|---|---|---|
| `.` | `github.com/ubgo/logger` | The whole logger: API, slog handler, processors, encoders, sinks, transports. |
| `contrib/{otel,zap,zerolog,logrus,logr,phuslu,sentry}` | each own module | Adapters: `otel` = OTEL log-bridge sink; the rest are backend adapters / migration shims. |
| `logtest/` | package | Assertion kit + a test sink for verifying your logs. |
| `internal/` | — | Internal helpers. |

Go 1.24. Heavy adapters are isolated modules.

## Architecture — the layers (read in this order)

1. **API** (`logger.go`, `field.go`, `level.go`) — `Logger` with `Info/Error/…` and `*Context` variants, `With`, typed `Field` constructors (`String`, `Int[T]`, `Err`, `Any`, …), and `Level`. `New(opts...)` wires the config; `presets.go` has `Development()`/`Production()`/`Test()`.
2. **slog handler** (`handler.go`, `shim_std.go`) — the library *is* a `slog.Handler`; `NewSlog()` exposes a `*slog.Logger`. This is the ecosystem-compatibility seam.
3. **Record** (`record.go`, `anyval.go`, `buffer.go`, `caller.go`) — the internal log record + zero-alloc value handling + caller capture.
4. **Processor pipeline** (`processor.go`, `enrich.go`, `redact_path.go`, `dedup.go`, `fingerscrossed.go`) — the one extension seam: enrichment (ctx/MDC), compiled path-DSL redaction, dedup, and FingersCrossed (buffer DEBUG/TRACE per request, flush only if WARN/ERROR fires).
5. **Encoders** (`encoder.go`, `encoder_console.go`, `encoder_json.go`, `encoder_logfmt.go`) — console (TTY-aware), JSON, logfmt.
6. **Sinks** (`sink.go`, `sink_file.go`, `sink_http.go`, `sink_net.go`, `sink_syslog_unix.go`) — terminal layers, each with its own level + encoder + failure isolation. `NewWriterSink`, `NewFileSink` (owned rotation), `NewFanout`. The OTEL log-bridge sink is `contrib/otel`.
7. **Transports** (`transport.go`, `transport_ring.go`, `transport_disruptor.go`) — sync / bounded-channel / lock-free Disruptor ring, with explicit `Block`/`DropNewest`/`DropOldest` backpressure + a dropped-count metric.

## Differentiators (where the special features live)

- `fingerscrossed.go` — debug-on-error buffering.
- `redact_path.go` — compiled path-DSL secret/PII redaction.
- `span.go` — spans-as-scoped-context causal log trees.
- `audit.go` — tamper-evident audit chain (`VerifyAudit`).
- `metrics.go` — self-metrics.
- `config_reload.go`, `level.go`, `signal.go` — runtime level control (file watch / signal).
- `recover.go` — panic-recovery helpers. `template.go` — message templates.

## Conventions

- **slog-native facade** — never expose `*zap.Logger`/`*zerolog.Logger` in public signatures; backends are adapters behind the `Sink`/processor seams.
- **Zero-allocation typed hot path is CI-gated** (`alloc_test.go`, `bench_test.go`).
- **Correct `slog.Handler`** — `conformance_test.go` runs `testing/slogtest`.
- Heavy deps live in `contrib/`.

## Where to look for X

- "Construct a logger / fields" → `logger.go`, `field.go`, `presets.go`.
- "Ship logs to OTEL" → `contrib/otel` (sink) — consumes a `log.LoggerProvider` (e.g. from `ubgo/otelkit`).
- "Add redaction / sampling / enrichment" → the processor pipeline (`processor.go` + siblings).
- "Write to a file / network / syslog" → the `sink_*.go` files.
- "Backpressure / async delivery" → the `transport_*.go` files.
- "Migrate from zap/zerolog/logrus" → `contrib/<lib>`.
