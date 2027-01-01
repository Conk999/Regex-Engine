package regex

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// Known valid patterns must compile even though fuzzing also generates invalid syntax.
func TestCompileValidPatterns(t *testing.T) {
	long := strings.Repeat("a", 1000)
	for _, tc := range []struct{ pattern, match, reject string }{
		{"(|)*", "", "a"},
		{"(\\||\\*)+", "|*", ""},
		{long, long, long[:999]},
	} {
		re, err := Compile(tc.pattern)
		if err != nil {
			t.Fatalf("Compile(%q): %v", tc.pattern, err)
		}
		if !re.Match(tc.match) || re.Match(tc.reject) {
			t.Errorf("pattern %q should accept %q and reject %q", tc.pattern, tc.match, tc.reject)
		}
	}
}

func TestCompileUnbalancedParentheses(t *testing.T) {
	// The full-match wrapper would turn this into a valid expression.
	_, err := Compile("a)(b")
	var parseErr *ParseError
	if !errors.As(err, &parseErr) || parseErr.Pos != 1 {
		t.Fatalf("Compile returned %v, want *ParseError at rune 1", err)
	}
}

func FuzzMatch(f *testing.F) {
	seeds := []struct {
		pattern string
		input   string
	}{
		{"", ""},
		{"", "a"},
		{"()", ""},
		{"()*", ""},
		{"(a*)*", "aaa"},
		{"(a|b)*abb", "aabb"},
		{"(a|b)*abb", "abab"},
		{"a|", ""},
		{"|a", "a"},
		{".", "a"},
		{".", "\n"},
		{".*", "hello\nworld"},
		{".*", "a\xffb"},
		{"a+", "aaa"},
		{"a?", ""},
		{`a\.b`, "a.b"},
		{`\(a\|b\)\*`, "(a|b)*"},
		{`\[a\]\^b\$`, "[a]^b$"},
		{"α(β|🎉)+", "αβ🎉β"},
		{"α(β|🎉)+", "α\xfe\xff"},
		{"a**", "a"},
		{"(a", "a"},
		{"a)(b", "ab"},
		{"\xff", ""},
		{"[a]", "a"},
		{`\`, ""},
	}
	for _, s := range seeds {
		f.Add(s.pattern, s.input)
	}

	f.Fuzz(func(t *testing.T, pattern, input string) {
		re, err := Compile(pattern)
		var parseErr *ParseError
		if errors.As(err, &parseErr) {
			return
		}
		if !utf8.ValidString(pattern) {
			t.Fatalf("Compile(%q) returned %v, want *ParseError for invalid UTF-8", pattern, err)
		}
		if err != nil {
			// BuildDFA currently reports the state limit as an untyped error.
			if err.Error() == "DFA state limit exceeded (max 10000 states)" {
				return
			}
			t.Fatalf("unexpected Compile(%q) error: %v", pattern, err)
		}

		// Unmatched parentheses can pair with the wrapper, as in a)(b.
		if _, err := regexp.Compile(pattern); err != nil {
			t.Fatalf("rex accepted %q but regexp rejected the unwrapped pattern: %v", pattern, err)
		}
		std, err := regexp.Compile(`\A(?:` + pattern + `)\z`)
		if err != nil {
			t.Fatalf("rex Compile(%q) succeeded, but stdlib regexp.Compile failed: %v", pattern, err)
		}

		ast, err := Parse(pattern)
		if err != nil {
			t.Fatalf("Parse(%q) failed after Compile succeeded: %v", pattern, err)
		}
		nfa := BuildNFA(ast)
		dfa, err := BuildDFA(nfa)
		if err != nil {
			t.Fatalf("BuildDFA(%q) failed after Compile succeeded: %v", pattern, err)
		}

		gotMin := re.Match(input)
		gotDFA := dfa.Match(input)
		gotNFA := nfa.Match(input)
		wantStd := std.MatchString(input)

		if gotMin != wantStd || gotMin != gotDFA || gotMin != gotNFA {
			t.Fatalf("mismatch pattern=%q input=%q: min=%v dfa=%v nfa=%v regexp=%v",
				pattern, input, gotMin, gotDFA, gotNFA, wantStd)
		}
	})
}
