package regex

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"
	"sync"
	"testing"
)

func TestBuildNFAInvariants(t *testing.T) {
	patterns := []string{
		"",
		"()",
		"()*",
		"(a*)*",
		"a",
		".",
		"ab",
		"a|b",
		"a|",
		"|a",
		"a*",
		"a+",
		"a?",
		"(a|b)*abb",
		`\*+\.\?`,
		"α(β|🎉)+",
	}

	for _, pat := range patterns {
		t.Run(pat, func(t *testing.T) {
			ast, err := Parse(pat)
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", pat, err)
			}
			nfa := BuildNFA(ast)
			if nfa == nil {
				t.Fatalf("BuildNFA(%q) returned nil", pat)
			}
			nStates := len(nfa.Edges)
			if nStates < 2 {
				t.Fatalf("BuildNFA(%q) has %d states, want >= 2", pat, nStates)
			}
			if nfa.Start < 0 || nfa.Start >= nStates {
				t.Fatalf("BuildNFA(%q) invalid Start=%d (states=%d)", pat, nfa.Start, nStates)
			}
			if nfa.Accept < 0 || nfa.Accept >= nStates {
				t.Fatalf("BuildNFA(%q) invalid Accept=%d (states=%d)", pat, nfa.Accept, nStates)
			}
			if nfa.Start == nfa.Accept {
				t.Fatalf("BuildNFA(%q) Start == Accept (%d)", pat, nfa.Start)
			}
			if len(nfa.Edges[nfa.Accept]) != 0 {
				t.Fatalf("BuildNFA(%q) Accept state %d has %d outgoing edges, want 0", pat, nfa.Accept, len(nfa.Edges[nfa.Accept]))
			}
			for s, edges := range nfa.Edges {
				for _, e := range edges {
					if e.To < 0 || e.To >= nStates {
						t.Fatalf("BuildNFA(%q) state %d has out-of-range edge To=%d (states=%d)", pat, s, e.To, nStates)
					}
					if e.Epsilon && e.Any {
						t.Fatalf("BuildNFA(%q) state %d has edge with both Epsilon and Any", pat, s)
					}
				}
			}

			// Deterministic state numbering: building twice must produce identical graph.
			nfa2 := BuildNFA(ast)
			if nfa.Start != nfa2.Start || nfa.Accept != nfa2.Accept || len(nfa.Edges) != len(nfa2.Edges) {
				t.Fatalf("BuildNFA(%q) non-deterministic structure", pat)
			}
			for s := range nfa.Edges {
				if len(nfa.Edges[s]) != len(nfa2.Edges[s]) {
					t.Fatalf("BuildNFA(%q) state %d non-deterministic edge count", pat, s)
				}
				for i := range nfa.Edges[s] {
					if nfa.Edges[s][i] != nfa2.Edges[s][i] {
						t.Fatalf("BuildNFA(%q) state %d edge %d differs: %+v vs %+v", pat, s, i, nfa.Edges[s][i], nfa2.Edges[s][i])
					}
				}
			}
		})
	}
}

func TestMatchTableDriven(t *testing.T) {
	tests := []struct {
		pattern string
		input   string
		want    bool
	}{
		// PRD FR-4
		{"(a|b)*abb", "aabb", true},
		{"(a|b)*abb", "abb", true},
		{"(a|b)*abb", "bababb", true},
		{"(a|b)*abb", "abab", false},
		{"(a|b)*abb", "aabbc", false},
		{"(a|b)*abb", "", false},

		// Empty & epsilon-loop edge cases
		{"", "", true},
		{"", "a", false},
		{"()", "", true},
		{"()", "a", false},
		{"()*", "", true},
		{"()*", "a", false},
		{"(a*)*", "", true},
		{"(a*)*", "aaaa", true},
		{"(a*)*", "aaab", false},
		{"((a*)*)+", "", true},
		{"((a*)*)+", "aa", true},
		{"a|", "", true},
		{"a|", "a", true},
		{"a|", "aa", false},
		{"|a", "", true},
		{"|a", "a", true},

		// Quantifiers +, ?, *
		{"a+", "", false},
		{"a+", "a", true},
		{"a+", "aaa", true},
		{"a+", "aab", false},
		{"a?", "", true},
		{"a?", "a", true},
		{"a?", "aa", false},

		// Dot (any char except newline)
		{".", "a", true},
		{".", "α", true},
		{".", "🎉", true},
		{".", "\n", false},
		{".", "", false},
		{".*", "hello world", true},
		{".*", "hello\nworld", false},
		{".*\n.*", "hello\nworld", true},

		// Escaped metacharacters
		{`a\.b`, "a.b", true},
		{`a\.b`, "axb", false},
		{`\(a\|b\)\*`, "(a|b)*", true},
		{`\[a\]\^b\$`, "[a]^b$", true},
		{`\\+`, `\\\`, true},

		// Unicode
		{"α(β|γ)*δ", "αδ", true},
		{"α(β|γ)*δ", "αβγβδ", true},
		{"α(β|γ)*δ", "αβxδ", false},
		{"🎉+", "🎉🎉🎉", true},
		{"🎉+", "", false},

		// Full match only (no substring matching)
		{"abc", "xabcy", false},
		{"abc", "abc", true},
	}

	for _, tc := range tests {
		name := fmt.Sprintf("%q_vs_%q", tc.pattern, tc.input)
		t.Run(name, func(t *testing.T) {
			re, err := Compile(tc.pattern)
			if err != nil {
				t.Fatalf("Compile(%q) error: %v", tc.pattern, err)
			}
			if got := re.Match(tc.input); got != tc.want {
				t.Fatalf("Compile(%q).Match(%q) = %v, want %v", tc.pattern, tc.input, got, tc.want)
			}
		})
	}
}

func TestCompileInvalidPattern(t *testing.T) {
	if _, err := Compile("a**"); err == nil {
		t.Fatal("Compile(\"a**\") expected error, got nil")
	}
}

func TestAntiBacktrackingPathological(t *testing.T) {
	// n=300 stays within the 1000-rune pattern limit (900 runes total)
	// and would hang any naive backtracking engine.
	const n = 300
	pat := strings.Repeat("a?", n) + strings.Repeat("a", n)
	re, err := Compile(pat)
	if err != nil {
		t.Fatalf("Compile pathological pattern failed: %v", err)
	}
	if !re.Match(strings.Repeat("a", n)) {
		t.Fatal("expected match for a^n")
	}
	if re.Match(strings.Repeat("a", n-1)) {
		t.Fatal("expected non-match for a^(n-1)")
	}
	if re.Match(strings.Repeat("a", n) + "b") {
		t.Fatal("expected non-match for a^n + b")
	}
}

func TestDifferentialAgainstStdlibRegexp(t *testing.T) {
	tablePatterns := []string{
		"",
		"()",
		"()*",
		"(a*)*",
		"a",
		"ab",
		"a|b",
		"a|",
		"|a",
		"|",
		"a*",
		"a+",
		"a?",
		"(a|b)*abb",
		".",
		".*",
		".+",
		"a.b",
		`a\.b`,
		`\(a\|b\)\*\+\?`,
		`\[x\]\{y\}\^z\$`,
		"α|β*",
		"(α|🎉)+",
		"(a?)+(b*)*",
		"a*\nb*",
	}

	inputs := []string{
		"",
		"a",
		"b",
		"ab",
		"abb",
		"aabb",
		"abab",
		"aaa",
		"a.b",
		"axb",
		"a\nb",
		"\n",
		"\n\n",
		"aa\nbb",
		"(a|b)*+?",
		"[x]{y}^z$",
		"α",
		"ββ",
		"α🎉α",
		"🎉",
		"\xff",
		"a\xffb",
		"α\xfe\xff",
		"\x80\n",
	}

	checkPattern := func(t *testing.T, pat string) {
		t.Helper()
		re, err := Compile(pat)
		if err != nil {
			t.Fatalf("Compile(%q) failed: %v", pat, err)
		}
		std := regexp.MustCompile(`\A(?:` + pat + `)\z`)
		for _, in := range inputs {
			got := re.Match(in)
			want := std.MatchString(in)
			if got != want {
				t.Fatalf("mismatch for pattern=%q input=%q: rex=%v regexp=%v", pat, in, got, want)
			}
		}
	}

	for _, pat := range tablePatterns {
		t.Run("table/"+pat, func(t *testing.T) {
			checkPattern(t, pat)
		})
	}

	// Deterministic random valid patterns generated from supported syntax.
	rng := rand.New(rand.NewSource(42))
	for i := range 80 {
		pat := genRandomPattern(rng, 4)
		t.Run(fmt.Sprintf("rand/%d", i), func(t *testing.T) {
			checkPattern(t, pat)
		})
	}
}

func genRandomPattern(rng *rand.Rand, depth int) string {
	atoms := []string{"a", "b", ".", "α", "🎉", `\.`, `\*`, `\(`, "\n"}
	quantifiers := []string{"", "", "*", "+", "?"}

	if depth <= 0 {
		return atoms[rng.Intn(len(atoms))] + quantifiers[rng.Intn(len(quantifiers))]
	}

	switch rng.Intn(5) {
	case 0:
		// Empty or simple atom
		if rng.Intn(4) == 0 {
			return ""
		}
		return atoms[rng.Intn(len(atoms))] + quantifiers[rng.Intn(len(quantifiers))]
	case 1:
		// Concatenation
		return genRandomPattern(rng, depth-1) + genRandomPattern(rng, depth-1)
	case 2:
		// Alternation
		return genRandomPattern(rng, depth-1) + "|" + genRandomPattern(rng, depth-1)
	case 3:
		// Grouped with optional quantifier
		return "(" + genRandomPattern(rng, depth-1) + ")" + quantifiers[rng.Intn(len(quantifiers))]
	default:
		// Literal sequence
		a := atoms[rng.Intn(len(atoms))]
		b := atoms[rng.Intn(len(atoms))]
		return a + quantifiers[rng.Intn(len(quantifiers))] + b
	}
}

func TestRegexpConcurrentMatch(t *testing.T) {
	re, err := Compile("(a|b)*abb")
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}

	cases := []struct {
		in   string
		want bool
	}{
		{"aabb", true},
		{"abab", false},
		{"bbabb", true},
		{"", false},
		{"abbb", false},
		{"aaaaabb", true},
	}

	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 200 {
				tc := cases[(id+i)%len(cases)]
				if got := re.Match(tc.in); got != tc.want {
					t.Errorf("goroutine %d: Match(%q) = %v, want %v", id, tc.in, got, tc.want)
					return
				}
			}
		}(g)
	}
	wg.Wait()
}
