package logger

import (
	"errors"
	"fmt"
	"testing"
)

// ParseLevel reads every band name in any case and with surrounding space,
// "warning" as warn, and SeverityNumbers 1..24; everything else, the empty
// string included, is an error wrapping ErrUnknownLevel. Every band anchor
// reads back from the name MarshalText writes for it.
func TestParseLevel(t *testing.T) {
	for in, want := range map[string]Level{
		"trace": LevelTrace, "debug": LevelDebug, "info": LevelInfo, "warn": LevelWarn,
		"warning": LevelWarn, "error": LevelError, "fatal": LevelFatal,
		"INFO": LevelInfo, " Debug\n": LevelDebug, "1": Level(1), "10": Level(10), "24": Level(24), " 17 ": LevelError,
	} {
		got, err := ParseLevel(in)
		if err != nil || got != want {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	for _, in := range []string{"", " ", "verbose", "0", "25", "-1", "9.5", "info2"} {
		if got, err := ParseLevel(in); !errors.Is(err, ErrUnknownLevel) || got != 0 {
			t.Errorf("ParseLevel(%q) = %v, %v; want ErrUnknownLevel", in, got, err)
		}
	}
	for _, l := range []Level{LevelTrace, LevelDebug, LevelInfo, LevelWarn, LevelError, LevelFatal} {
		text, _ := l.MarshalText()
		if got, err := ParseLevel(string(text)); err != nil || got != l {
			t.Errorf("%v: MarshalText %q reads back as %v, %v", l, text, got, err)
		}
	}
}

// An app reads its level from configuration with ParseLevel and picks its
// own fallback for a value that names no level.
func ExampleParseLevel() {
	for _, setting := range []string{"debug", "WARN", "17", "loud"} {
		lvl, err := ParseLevel(setting)
		if err != nil {
			lvl = LevelInfo // this app's fallback
		}
		fmt.Println(setting, "->", lvl)
	}
	// Output:
	// debug -> DEBUG
	// WARN -> WARN
	// 17 -> ERROR
	// loud -> INFO
}
