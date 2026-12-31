package regex

import (
	"regexp"
	"testing"
	"unicode/utf8"
)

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
		{"[a]", "a"},
		{`\`, ""},
	}
	for _, s := range seeds {
		f.Add(s.pattern, s.input)
	}

	f.Fuzz(func(t *testing.T, pattern, input string) {
		if !utf8.ValidString(pattern) {
			if _, err := Compile(pattern); err == nil {
				t.Fatalf("Compile(%q) succeeded on invalid UTF-8 pattern", pattern)
			}
			return
		}

		re, err := Compile(pattern)
		if err != nil {
			// Invalid syntax or DFA state limit exceeded: skip, as long as Compile did not panic.
			return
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

		gotDFA := re.Match(input)
		gotNFA := nfa.Match(input)
		wantStd := std.MatchString(input)

		if gotDFA != wantStd || gotDFA != gotNFA {
			t.Fatalf("mismatch pattern=%q input=%q: dfa=%v nfa=%v regexp=%v",
				pattern, input, gotDFA, gotNFA, wantStd)
		}
	})
}
