package main

import (
	"errors"
	"strings"
	"testing"
)

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestRunOracleReportsOutputErrors(t *testing.T) {
	const line = "{\"id\":\"parse\",\"op\":\"parse\",\"a\":\"1\"}\n"
	writeErr := errors.New("output unavailable")
	for _, tc := range []struct {
		name  string
		input string
		want  string
	}{
		{"flush", line, "flush oracle results"},
		{"write", strings.Repeat(line, 100), "write result for line"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := runOracle(strings.NewReader(tc.input), failingWriter{writeErr})
			if !errors.Is(err, writeErr) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %q wrapping %v", err, tc.want, writeErr)
			}
		})
	}
}
