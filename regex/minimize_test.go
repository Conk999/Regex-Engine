package regex

import (
	"fmt"
	"math/rand"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestMinimizePRDClassicPattern(t *testing.T) {
	ast, err := Parse("(a|b)*abb")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	dfa, err := BuildDFA(BuildNFA(ast))
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}
	min := MinimizeDFA(dfa)

	_, live := min.liveStates()
	if len(live) != 4 {
		t.Fatalf("minimized (a|b)*abb live states = %d, want 4\ntable:\n%s", len(live), min.Table())
	}

	wantTable := strings.Join([]string{
		"| State | a | b |",
		"| --- | --- | --- |",
		"| → q0 | q1 | q0 |",
		"| q1 | q1 | q2 |",
		"| q2 | q1 | q3 |",
		"| * q3 | q1 | q0 |",
	}, "\n")
	if got := min.Table(); got != wantTable {
		t.Fatalf("minimized table mismatch\ngot:\n%s\n\nwant:\n%s", got, wantTable)
	}
}

func TestMinimizeNoDeadStatePattern(t *testing.T) {
	// "(.|\n)*" accepts every rune including newline, so no dead state exists.
	pat := "(.|\n)*"
	ast, err := Parse(pat)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	dfa, err := BuildDFA(BuildNFA(ast))
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}
	min := MinimizeDFA(dfa)

	if len(min.Trans) != 1 {
		t.Fatalf("minimized (.|\\n)* states = %d, want 1 (no dead state)", len(min.Trans))
	}
	if !min.Accept[0] || min.Start != 0 {
		t.Fatalf("unexpected start/accept: start=%d accept=%v", min.Start, min.Accept)
	}
	for _, in := range []string{"", "a", "\n", "hello\nworld", "α🎉\xff"} {
		if !min.Match(in) {
			t.Fatalf("minimized (.|\\n)* should match %q", in)
		}
	}
}

func TestMinimizeUnreachableAndIdempotence(t *testing.T) {
	// Manually construct a DFA with redundant states and an unreachable state.
	raw := &DFA{
		Symbols: []rune{'\n', 'a'},
		Start:   0,
		Accept:  []bool{false, true, true, false, true},
		Trans: [][]int{
			// q0 (start): 'a'->q1, others->q3 (dead)
			{3, 1, 3},
			// q1 (accept): 'a'->q2, others->q3
			{3, 2, 3},
			// q2 (accept, equivalent to q1): 'a'->q1, others->q3
			{3, 1, 3},
			// q3 (dead): all->q3
			{3, 3, 3},
			// q4 (unreachable accept): all->q4
			{4, 4, 4},
		},
	}

	min1 := MinimizeDFA(raw)
	if len(min1.Trans) != 3 {
		t.Fatalf("minimized states = %d, want 3 (q0 start, q1 accept, q2 dead)", len(min1.Trans))
	}
	min2 := MinimizeDFA(min1)
	if !reflect.DeepEqual(min1, min2) {
		t.Fatalf("MinimizeDFA is not idempotent:\nfirst:  %+v\nsecond: %+v", min1, min2)
	}
	for _, in := range []string{"", "a", "aa", "aaa", "b", "\n"} {
		if min1.Match(in) != raw.Match(in) {
			t.Fatalf("mismatch on %q: min=%v raw=%v", in, min1.Match(in), raw.Match(in))
		}
	}
}

func TestMinimizeDifferentialFourWay(t *testing.T) {
	patterns := []string{
		"",
		"()",
		"()*",
		"(a*)*",
		"a",
		"ab",
		"a|b",
		"(a|b)*abb",
		"(a|b)*",
		"(.|\n)*",
		".*",
		"a+|a*",
		"(a|a)*",
		"(a|b)(a|b)*",
		"a*\nb*",
		"α(β|🎉)+",
	}

	inputs := []string{
		"", "a", "b", "ab", "abb", "aabb", "abab", "aaa",
		"\n", "a\nb", "α", "αβ🎉", "\xff", "a\xfe\xff",
	}

	check := func(t *testing.T, pat string) {
		t.Helper()
		ast, err := Parse(pat)
		if err != nil {
			t.Fatalf("Parse(%q) failed: %v", pat, err)
		}
		nfa := BuildNFA(ast)
		dfa, err := BuildDFA(nfa)
		if err != nil {
			t.Fatalf("BuildDFA(%q) failed: %v", pat, err)
		}
		min := MinimizeDFA(dfa)
		if len(min.Trans) > len(dfa.Trans) {
			t.Fatalf("MinimizeDFA(%q) increased states: %d > %d", pat, len(min.Trans), len(dfa.Trans))
		}
		if !reflect.DeepEqual(min, MinimizeDFA(min)) {
			t.Fatalf("MinimizeDFA(%q) is not idempotent", pat)
		}
		re, err := Compile(pat)
		if err != nil {
			t.Fatalf("Compile(%q) failed: %v", pat, err)
		}
		std := regexp.MustCompile(`\A(?:` + pat + `)\z`)

		for _, in := range inputs {
			gMin := min.Match(in)
			gRe := re.Match(in)
			gDFA := dfa.Match(in)
			gNFA := nfa.Match(in)
			wStd := std.MatchString(in)
			if gMin != gRe || gMin != gDFA || gMin != gNFA || gMin != wStd {
				t.Fatalf("4-way mismatch pattern=%q input=%q: min=%v re=%v dfa=%v nfa=%v regexp=%v",
					pat, in, gMin, gRe, gDFA, gNFA, wStd)
			}
		}
	}

	for _, pat := range patterns {
		t.Run("table/"+pat, func(t *testing.T) {
			check(t, pat)
		})
	}

	rng := rand.New(rand.NewSource(123))
	for i := range 80 {
		pat := genRandomPattern(rng, 4)
		t.Run(fmt.Sprintf("rand/%d", i), func(t *testing.T) {
			check(t, pat)
		})
	}
}
