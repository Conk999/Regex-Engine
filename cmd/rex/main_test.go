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

func TestRunMatch(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		wantCode       int
		wantStdout     string
		wantStderrPart string
	}{
		{
			name:       "match succeeds",
			args:       []string{"match", "(a|b)*abb", "aabb"},
			wantCode:   0,
			wantStdout: "cocok\n",
		},
		{
			name:       "match fails",
			args:       []string{"match", "(a|b)*abb", "abab"},
			wantCode:   1,
			wantStdout: "tidak cocok\n",
		},
		{
			name:       "empty pattern and empty input",
			args:       []string{"match", "", ""},
			wantCode:   0,
			wantStdout: "cocok\n",
		},
		{
			name:       "dash-prefixed pattern and input",
			args:       []string{"match", "-a+", "-aaa"},
			wantCode:   0,
			wantStdout: "cocok\n",
		},
		{
			name:       "double-dash string treated as literal input",
			args:       []string{"match", "--help", "--help"},
			wantCode:   0,
			wantStdout: "cocok\n",
		},
		{
			name:           "invalid pattern",
			args:           []string{"match", "a**", "a"},
			wantCode:       2,
			wantStderrPart: "position 2",
		},
		{
			name:           "too few arguments",
			args:           []string{"match", "a"},
			wantCode:       2,
			wantStderrPart: "usage:",
		},
		{
			name:           "too many arguments",
			args:           []string{"match", "a", "b", "c"},
			wantCode:       2,
			wantStderrPart: "usage:",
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
				t.Fatalf("run(%v) stdout = %q, want %q", tc.args, stdout.String(), tc.wantStdout)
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

func TestRunVisualizationSubcommands(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		wantCode       int
		wantStdoutPart string
		wantStderrPart string
	}{
		{
			name:           "ast dot format",
			args:           []string{"ast", "--format=dot", "ab"},
			wantCode:       0,
			wantStdoutPart: "digraph AST {",
		},
		{
			name:           "ast text format explicit",
			args:           []string{"ast", "--format=text", "ab"},
			wantCode:       0,
			wantStdoutPart: "Concat\n",
		},
		{
			name:           "ast dash-prefixed pattern via double dash",
			args:           []string{"ast", "--", "-a+"},
			wantCode:       0,
			wantStdoutPart: "Literal('-')",
		},
		{
			name:           "nfa text default",
			args:           []string{"nfa", "ab"},
			wantCode:       0,
			wantStdoutPart: "NFA (start=q0, accept=q3)",
		},
		{
			name:           "nfa dot format",
			args:           []string{"nfa", "--format=dot", "ab"},
			wantCode:       0,
			wantStdoutPart: "digraph NFA {",
		},
		{
			name:           "nfa dash-prefixed pattern via double dash",
			args:           []string{"nfa", "--format=dot", "--", "-a"},
			wantCode:       0,
			wantStdoutPart: `[label="-"];`,
		},
		{
			name:           "dfa text default",
			args:           []string{"dfa", "ab"},
			wantCode:       0,
			wantStdoutPart: "DFA (start=q0",
		},
		{
			name:           "dfa dot format",
			args:           []string{"dfa", "--format=dot", "(a|b)*abb"},
			wantCode:       0,
			wantStdoutPart: "digraph DFA {",
		},
		{
			name:           "dfa minimized dot format",
			args:           []string{"dfa", "--minimize", "--format=dot", "(a|b)*abb"},
			wantCode:       0,
			wantStdoutPart: "q3 [shape=doublecircle];",
		},
		{
			name:           "dfa unminimized preserves original states",
			args:           []string{"dfa", "(a|b)*abb"},
			wantCode:       0,
			wantStdoutPart: "DFA (start=q0, states=5)",
		},
		{
			name:           "dfa minimized text has 4 states",
			args:           []string{"dfa", "--minimize", "(a|b)*abb"},
			wantCode:       0,
			wantStdoutPart: "DFA (start=q0, states=4)",
		},
		{
			name:           "table subcommand unminimized default",
			args:           []string{"table", "(a|b)*abb"},
			wantCode:       0,
			wantStdoutPart: "| * q5 |",
		},
		{
			name:           "table subcommand minimized",
			args:           []string{"table", "--minimize", "(a|b)*abb"},
			wantCode:       0,
			wantStdoutPart: "| * q3 | q1 | q0 |",
		},
		{
			name:           "table dash-prefixed pattern via double dash",
			args:           []string{"table", "--", "-a"},
			wantCode:       0,
			wantStdoutPart: "| - |",
		},
		{
			name:           "unknown format value",
			args:           []string{"dfa", "--format=xml", "ab"},
			wantCode:       2,
			wantStderrPart: "unknown format",
		},
		{
			name:           "invalid pattern in nfa",
			args:           []string{"nfa", "a**"},
			wantCode:       2,
			wantStderrPart: "position 2",
		},
		{
			name:           "missing pattern in table",
			args:           []string{"table"},
			wantCode:       2,
			wantStderrPart: "usage:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			gotCode := run(tc.args, &stdout, &stderr)
			if gotCode != tc.wantCode {
				t.Fatalf("run(%v) code = %d, want %d (stderr=%q)", tc.args, gotCode, tc.wantCode, stderr.String())
			}
			if tc.wantStdoutPart != "" && !strings.Contains(stdout.String(), tc.wantStdoutPart) {
				t.Fatalf("run(%v) stdout = %q, want substring %q", tc.args, stdout.String(), tc.wantStdoutPart)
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
