package logger

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Level is a log severity modeled directly on the OpenTelemetry Logs
// SeverityNumber (1..24, four sub-steps per band) so the level survives an
// OTEL bridge without a lossy remap. 0 means "unspecified".
//
//	TRACE 1-4 · DEBUG 5-8 · INFO 9-12 · WARN 13-16 · ERROR 17-20 · FATAL 21-24
//
// Any SeverityNumber >= 17 (ERROR) denotes an erroneous record.
type Level int

// Canonical band anchors. Custom levels are just other ints in a band, e.g.
// LevelDebug+1 for "DEBUG2".
const (
	LevelTrace Level = 1
	LevelDebug Level = 5
	LevelInfo  Level = 9
	LevelWarn  Level = 13
	LevelError Level = 17
	LevelFatal Level = 21
)

// SeverityText returns the OTEL severity band name for the level.
func (l Level) String() string {
	switch {
	case l <= 0:
		return "UNSPECIFIED"
	case l < LevelDebug:
		return "TRACE"
	case l < LevelInfo:
		return "DEBUG"
	case l < LevelWarn:
		return "INFO"
	case l < LevelError:
		return "WARN"
	case l < LevelFatal:
		return "ERROR"
	default:
		return "FATAL"
	}
}

// SeverityNumber returns the raw OTEL SeverityNumber.
func (l Level) SeverityNumber() int { return int(l) }

// lower returns the lowercase band name as a constant string — zero
// allocation, for the encoder hot path (MarshalText must allocate a []byte to
// satisfy the interface; encoders must not use it per-record).
func (l Level) lower() string {
	switch {
	case l <= 0:
		return "unspecified"
	case l < LevelDebug:
		return "trace"
	case l < LevelInfo:
		return "debug"
	case l < LevelWarn:
		return "info"
	case l < LevelError:
		return "warn"
	case l < LevelFatal:
		return "error"
	default:
		return "fatal"
	}
}

// MarshalText implements encoding.TextMarshaler (lowercase band name).
func (l Level) MarshalText() ([]byte, error) {
	s := l.String()
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b[i] = c
	}
	return b, nil
}

// ErrUnknownLevel is the error ParseLevel wraps for text that names no
// level.
var ErrUnknownLevel = errors.New("logger: unknown level")

// ParseLevel reads a level from configuration text: a band name (trace,
// debug, info, warn or warning, error, fatal), case-insensitive and trimmed,
// or a raw OTEL SeverityNumber 1..24 ("17" is LevelError). It exists so an
// app reading a level from an environment variable, a flag or a config file
// uses the logger's own names instead of keeping a copy of the mapping;
// LevelHandler and WatchConfigFile read their levels with it.
//
// It reads every name MarshalText writes, so a band anchor (LevelInfo, ...)
// reads back as itself; a level between anchors is written as its band
// name, so keep its SeverityNumber when the exact step matters.
//
// Anything else (an empty string included) is an error wrapping
// ErrUnknownLevel and LevelInfo is not assumed: the caller picks its own
// fallback.
func ParseLevel(s string) (Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "trace":
		return LevelTrace, nil
	case "debug":
		return LevelDebug, nil
	case "info":
		return LevelInfo, nil
	case "warn", "warning":
		return LevelWarn, nil
	case "error":
		return LevelError, nil
	case "fatal":
		return LevelFatal, nil
	}
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil && n >= 1 && n <= 24 {
		return Level(n), nil
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownLevel, s)
}

func (l Level) appendNumeric(b []byte) []byte {
	return strconv.AppendInt(b, int64(l), 10)
}

// Leveler reports the minimum level a logger currently emits. Implementations
// may change the returned value at runtime (see LevelVar) so callers must call
// Level() per-decision, never cache it.
type Leveler interface {
	Level() Level
}

// LevelVar is a Leveler whose value can be swapped atomically at runtime —
// the basis for dynamic per-module level control without a restart.
type LevelVar struct {
	v atomicInt64
}

// NewLevelVar returns a LevelVar set to l.
func NewLevelVar(l Level) *LevelVar {
	lv := &LevelVar{}
	lv.v.Store(int64(l))
	return lv
}

// Level implements Leveler.
func (lv *LevelVar) Level() Level { return Level(lv.v.Load()) }

// Set atomically changes the minimum level.
func (lv *LevelVar) Set(l Level) { lv.v.Store(int64(l)) }

// staticLevel adapts a constant Level to the Leveler interface.
type staticLevel Level

func (s staticLevel) Level() Level { return Level(s) }
