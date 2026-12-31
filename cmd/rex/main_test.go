package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunAST(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		wantCode       int
		wantStdout     string
		wantStderrPart string
	}{
		{
			name:     "valid pattern",
			args:     []string{"ast", "(a|b)*abb"},
			wantCode: 0,
			wantStdout: strings.Join([]string{
				"Concat",
				"  Concat",
				"    Concat",
				"      Repeat('*')",
				"        Alternate",
				"          Literal('a')",
				"          Literal('b')",
				"      Literal('a')",
				"    Literal('b')",
				"  Literal('b')",
			}, "\n") + "\n",
		},
		{
			name:       "empty pattern",
			args:       []string{"ast", ""},
			wantCode:   0,
			wantStdout: "Empty\n",
		},
		{
			name:           "invalid pattern",
			args:           []string{"ast", "a**"},
			wantCode:       2,
			wantStderrPart: "position 2",
		},
		{
			name:           "missing pattern argument",
			args:           []string{"ast"},
			wantCode:       2,
			wantStderrPart: "usage:",
		},
		{
			name:           "no arguments",
			args:           nil,
			wantCode:       2,
			wantStderrPart: "usage:",
		},
		{
			name:           "unknown command",
			args:           []string{"nope", "a"},
			wantCode:       2,
			wantStderrPart: "unknown command",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			gotCode := run(tc.args, &stdout, &stderr)
			if gotCode != tc.wantCode {
				t.Fatalf("run(%v) code = %d, want %d (stderr=%q)", tc.args, gotCode, tc.wantCode, stderr.String())
			}
			if stdout.String() != tc.wantStdout {
				t.Fatalf("run(%v) stdout:\ngot:\n%q\nwant:\n%q", tc.args, stdout.String(), tc.wantStdout)
			}
			if tc.wantStderrPart == "" {
				if stderr.Len() != 0 {
					t.Fatalf("run(%v) unexpected stderr: %q", tc.args, stderr.String())
				}
			} else if !strings.Contains(stderr.String(), tc.wantStderrPart) {
				t.Fatalf("run(%v) stderr = %q, want substring %q", tc.args, stderr.String(), tc.wantStderrPart)
			}
		})
	}
}
