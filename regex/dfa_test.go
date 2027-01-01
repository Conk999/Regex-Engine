package regex

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBuildDFAInvariantsAndDeterminism(t *testing.T) {
	patterns := []string{
		"",
		"()",
		"()*",
		"(a*)*",
		"a",
		".",
		"ab",
		"a|b",
		"(a|b)*abb",
		`a\.b`,
		"α(β|🎉)+",
		"a*\nb*",
	}

	for _, pat := range patterns {
		t.Run(pat, func(t *testing.T) {
			ast, err := Parse(pat)
			if err != nil {
				t.Fatalf("Parse(%q) failed: %v", pat, err)
			}
			nfa := BuildNFA(ast)
			dfa, err := BuildDFA(nfa)
			if err != nil {
				t.Fatalf("BuildDFA(%q) failed: %v", pat, err)
			}

			// Symbols must be strictly sorted and always include '\n'.
			if !slices.IsSorted(dfa.Symbols) {
				t.Fatalf("Symbols not sorted: %v", dfa.Symbols)
			}
			for i := 1; i < len(dfa.Symbols); i++ {
				if dfa.Symbols[i] == dfa.Symbols[i-1] {
					t.Fatalf("duplicate symbol %q in %v", dfa.Symbols[i], dfa.Symbols)
				}
			}
			if _, ok := slices.BinarySearch(dfa.Symbols, '\n'); !ok {
				t.Fatalf("Symbols missing '\\n': %v", dfa.Symbols)
			}

			nStates := len(dfa.Trans)
			if nStates == 0 {
				t.Fatalf("BuildDFA(%q) produced 0 states", pat)
			}
			if len(dfa.Accept) != nStates {
				t.Fatalf("len(Accept)=%d != len(Trans)=%d", len(dfa.Accept), nStates)
			}
			if dfa.Start != 0 {
				t.Fatalf("Start=%d, want 0", dfa.Start)
			}
			wantCols := len(dfa.Symbols) + 1
			for s, row := range dfa.Trans {
				if len(row) != wantCols {
					t.Fatalf("state %d has %d columns, want %d", s, len(row), wantCols)
				}
				for col, next := range row {
					if next < 0 || next >= nStates {
						t.Fatalf("state %d col %d has out-of-range target %d (states=%d)", s, col, next, nStates)
					}
				}
			}

			// Determinism: building twice must yield identical DFA.
			dfa2, err := BuildDFA(nfa)
			if err != nil {
				t.Fatalf("second BuildDFA(%q) failed: %v", pat, err)
			}
			if !reflect.DeepEqual(dfa, dfa2) {
				t.Fatalf("BuildDFA(%q) is not deterministic", pat)
			}
		})
	}
}

func TestDFASymbolSemantics(t *testing.T) {
	// '.' matches OTHER and non-newline literals, never '\n'.
	ast, err := Parse("a|.")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	dfa, err := BuildDFA(BuildNFA(ast))
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}
	if !dfa.Match("a") || !dfa.Match("z") || !dfa.Match("🎉") {
		t.Fatal("a|. should match 'a', 'z', and '🎉'")
	}
	if dfa.Match("\n") {
		t.Fatal("a|. must not match '\\n'")
	}

	// Literal '\n' matches '\n', not OTHER.
	astNL, err := Parse("\n")
	if err != nil {
		t.Fatalf("Parse newline failed: %v", err)
	}
	dfaNL, err := BuildDFA(BuildNFA(astNL))
	if err != nil {
		t.Fatalf("BuildDFA newline failed: %v", err)
	}
	if !dfaNL.Match("\n") {
		t.Fatal("literal newline must match '\\n'")
	}
	if dfaNL.Match("a") || dfaNL.Match("") {
		t.Fatal("literal newline must not match 'a' or empty string")
	}
}

func TestDFAStateLimitBoundary(t *testing.T) {
	// Pattern "a" has exactly 3 DFA states: start, accept, and dead.
	ast, err := Parse("a")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	nfa := BuildNFA(ast)

	dfaExact, err := buildDFA(nfa, 3)
	if err != nil {
		t.Fatalf("buildDFA at exact limit (3) failed: %v", err)
	}
	if len(dfaExact.Trans) != 3 {
		t.Fatalf("len(Trans) = %d, want 3 (start, accept, dead)", len(dfaExact.Trans))
	}

	if _, err := buildDFA(nfa, 2); err == nil {
		t.Fatal("buildDFA at limit 2 (below 3 states including dead state) expected error, got nil")
	}

	// Larger exact-boundary check: (a|b)*a(a|b)^4 has 2^5 = 32 states (+1 dead = 33).
	pat5 := "(a|b)*a" + strings.Repeat("(a|b)", 4)
	ast5, err := Parse(pat5)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	nfa5 := BuildNFA(ast5)
	dfa5, err := BuildDFA(nfa5)
	if err != nil {
		t.Fatalf("BuildDFA(%q) failed: %v", pat5, err)
	}
	exact := len(dfa5.Trans)
	if _, err := buildDFA(nfa5, exact); err != nil {
		t.Fatalf("buildDFA at exact limit %d failed: %v", exact, err)
	}
	if _, err := buildDFA(nfa5, exact-1); err == nil {
		t.Fatalf("buildDFA at limit %d (exact-1) expected error, got nil", exact-1)
	}
}

func TestCompileDFAStateLimit(t *testing.T) {
	// The four a-cycles repeat together after lcm(7, 8, 9, 19) = 9,576 steps.
	// The b branch adds 422 states, plus one shared start and one dead state.
	var cycles []string
	for _, n := range []int{7, 8, 9, 19} {
		cycles = append(cycles, "("+strings.Repeat("a", n)+")*")
	}
	pattern := strings.Join(cycles, "|") + "|" + strings.Repeat("b", 422)
	ast, err := Parse(pattern)
	if err != nil {
		t.Fatal(err)
	}
	dfa, err := BuildDFA(BuildNFA(ast))
	if err != nil {
		t.Fatal(err)
	}
	if got := len(dfa.Trans); got != 10_000 {
		t.Fatalf("got %d states before minimization, want 10000", got)
	}
	re, err := Compile(pattern)
	if err != nil {
		t.Fatal(err)
	}
	if !re.Match(strings.Repeat("b", 422)) || re.Match(strings.Repeat("b", 423)) {
		t.Fatal("wrong b-chain language at the state limit")
	}
	if re, err := Compile(pattern + "b"); re != nil || !errors.Is(err, ErrDFAStateLimit) || err.Error() != "DFA state limit exceeded (max 10000 states)" {
		t.Fatalf("10001 states: want DFA state limit error, got %v", err)
	}
}

func TestDFAStateExplosionRejected(t *testing.T) {
	// (a|b)*a(a|b)^14 requires 2^15 = 32768 states (> 10000 limit).
	pat := "(a|b)*a" + strings.Repeat("(a|b)", 14)
	if _, err := Compile(pat); err == nil {
		t.Fatalf("Compile(%q) expected state limit error, got nil", pat)
	}
}

func TestDFAWorstCaseNearLimitCompile(t *testing.T) {
	// Many unique literals + near-limit states:
	// (a|b)*a(a|b)^12 produces 2^13 = 8192 active states (+1 dead = 8193 <= 10000),
	// combined with 50 extra unique literals in an unreachable/alternate branch.
	var extras strings.Builder
	for r := 'c'; r <= 'z'; r++ {
		extras.WriteRune('|')
		extras.WriteRune(r)
	}
	for r := 'A'; r <= 'Z'; r++ {
		extras.WriteRune('|')
		extras.WriteRune(r)
	}
	pat := "(a|b)*a" + strings.Repeat("(a|b)", 12) + extras.String()

	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()

	ast, err := Parse(pat)
	if err != nil {
		t.Fatalf("Parse worst-case failed: %v", err)
	}
	dfa, err := BuildDFA(BuildNFA(ast))
	elapsed := time.Since(start)
	runtime.ReadMemStats(&after)

	if err != nil {
		t.Fatalf("BuildDFA worst-case failed: %v", err)
	}
	if len(dfa.Trans) > maxDFAStates {
		t.Fatalf("states=%d exceeded limit %d", len(dfa.Trans), maxDFAStates)
	}
	if !dfa.Match("a" + strings.Repeat("b", 12)) {
		t.Fatal("expected match for a + 12*b")
	}
	if !dfa.Match("Z") {
		t.Fatal("expected match for Z")
	}
	if dfa.Match(strings.Repeat("b", 13)) {
		t.Fatal("expected non-match for 13*b")
	}

	allocDelta := after.TotalAlloc - before.TotalAlloc
	t.Logf("worst-case near-limit DFA: states=%d symbols=%d cols=%d elapsed=%v totalAlloc=%.2fMB",
		len(dfa.Trans), len(dfa.Symbols), len(dfa.Symbols)+1, elapsed, float64(allocDelta)/(1024*1024))
}

func TestDFADifferentialThreeWay(t *testing.T) {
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
		"(a|b)*a(a|b)(a|b)(a|b)",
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
		ast, err := Parse(pat)
		if err != nil {
			t.Fatalf("Parse(%q) failed: %v", pat, err)
		}
		nfa := BuildNFA(ast)
		dfa, err := BuildDFA(nfa)
		if err != nil {
			t.Fatalf("BuildDFA(%q) failed: %v", pat, err)
		}
		re, err := Compile(pat)
		if err != nil {
			t.Fatalf("Compile(%q) failed: %v", pat, err)
		}
		std := regexp.MustCompile(`\A(?:` + pat + `)\z`)

		for _, in := range inputs {
			gotDFA := dfa.Match(in)
			gotNFA := nfa.Match(in)
			gotRe := re.Match(in)
			wantStd := std.MatchString(in)
			if gotDFA != gotNFA || gotDFA != gotRe || gotDFA != wantStd {
				t.Fatalf("mismatch pattern=%q input=%q: dfa=%v nfa=%v re=%v regexp=%v",
					pat, in, gotDFA, gotNFA, gotRe, wantStd)
			}
		}
	}

	for _, pat := range tablePatterns {
		t.Run("table/"+pat, func(t *testing.T) {
			checkPattern(t, pat)
		})
	}

	rng := rand.New(rand.NewSource(99))
	for i := range 80 {
		pat := genRandomPattern(rng, 4)
		t.Run(fmt.Sprintf("rand/%d", i), func(t *testing.T) {
			checkPattern(t, pat)
		})
	}
}

func TestDFAConcurrentMatch(t *testing.T) {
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
		{"abb", true},
		{"", false},
		{"bbaabb", true},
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
