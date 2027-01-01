package regex

import (
	"strings"
	"testing"
)

func TestASTDOTGolden(t *testing.T) {
	node, err := Parse("ab")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	want := strings.Join([]string{
		"digraph AST {",
		"  node [shape=box];",
		`  n0 [label="Concat"];`,
		`  n1 [label="Literal('a')"];`,
		"  n0 -> n1;",
		`  n2 [label="Literal('b')"];`,
		"  n0 -> n2;",
		"}",
	}, "\n")
	if got := ASTDOT(node); got != want {
		t.Fatalf("ASTDOT mismatch\ngot:\n%s\n\nwant:\n%s", got, want)
	}

	if got := ASTDOT(nil); !strings.Contains(got, `n0 [label="<nil>"];`) {
		t.Fatalf("ASTDOT(nil) unexpected: %s", got)
	}
}

func TestNFADOTAndStringGolden(t *testing.T) {
	node, err := Parse("ab")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	nfa := BuildNFA(node)

	wantDOT := strings.Join([]string{
		"digraph NFA {",
		"  rankdir=LR;",
		"  node [shape=circle];",
		`  __start [shape=none, label=""];`,
		"  q3 [shape=doublecircle];",
		"  __start -> q0;",
		`  q0 -> q1 [label="a"];`,
		`  q1 -> q2 [label="ε"];`,
		`  q2 -> q3 [label="b"];`,
		"}",
	}, "\n")
	if got := nfa.DOT(); got != wantDOT {
		t.Fatalf("NFA.DOT mismatch\ngot:\n%s\n\nwant:\n%s", got, wantDOT)
	}

	wantText := strings.Join([]string{
		"NFA (start=q0, accept=q3)",
		"→ q0: --a--> q1",
		"  q1: --ε--> q2",
		"  q2: --b--> q3",
		"* q3:",
	}, "\n")
	if got := nfa.String(); got != wantText {
		t.Fatalf("NFA.String mismatch\ngot:\n%s\n\nwant:\n%s", got, wantText)
	}
}

func TestNFALiteralLabels(t *testing.T) {
	for _, tc := range []struct{ pattern, label string }{
		{"\\.", "'.'"},
		{".", "."},
		{"ε", "'ε'"},
		{"()", "ε"},
	} {
		t.Run(tc.pattern, func(t *testing.T) {
			node, err := Parse(tc.pattern)
			if err != nil {
				t.Fatal(err)
			}
			nfa := BuildNFA(node)
			if got := nfa.String(); !strings.Contains(got, "--"+tc.label+"-->") {
				t.Errorf("want label %q in text:\n%s", tc.label, got)
			}
			if got := nfa.DOT(); !strings.Contains(got, "[label=\""+tc.label+"\"]") {
				t.Errorf("want label %q in DOT:\n%s", tc.label, got)
			}
		})
	}
}

func TestDFATablePipe(t *testing.T) {
	for _, tc := range []struct {
		pattern  string
		minimize bool
		want     string
	}{
		{"\\|", false, "| State | \\| |\n| --- | --- |\n| → q0 | q2 |\n| * q2 | - |"},
		{"\\|", true, "| State | \\| |\n| --- | --- |\n| → q0 | q1 |\n| * q1 | - |"},
		{"\\\\|\\|", false, "| State | \\ | \\| |\n| --- | --- | --- |\n| → q0 | q2 | q3 |\n| * q2 | - | - |\n| * q3 | - | - |"},
	} {
		node, err := Parse(tc.pattern)
		if err != nil {
			t.Fatal(err)
		}
		dfa, err := BuildDFA(BuildNFA(node))
		if err != nil {
			t.Fatal(err)
		}
		if tc.minimize {
			dfa = MinimizeDFA(dfa)
		}
		if got := dfa.Table(); got != tc.want {
			t.Errorf("pattern %q minimize=%t: got\n%s\nwant\n%s", tc.pattern, tc.minimize, got, tc.want)
		}
		if got := dfa.DOT(); !strings.Contains(got, "[label=\"|\"]") {
			t.Errorf("expected literal pipe in DOT:\n%s", got)
		}
	}
}

func TestDFADOTStringAndTableGolden(t *testing.T) {
	node, err := Parse("ab")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	dfa, err := BuildDFA(BuildNFA(node))
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}

	wantTable := strings.Join([]string{
		"| State | a | b |",
		"| --- | --- | --- |",
		"| → q0 | q2 | - |",
		"| q2 | - | q3 |",
		"| * q3 | - | - |",
	}, "\n")
	if got := dfa.Table(); got != wantTable {
		t.Fatalf("DFA.Table mismatch\ngot:\n%s\n\nwant:\n%s", got, wantTable)
	}

	wantDOT := strings.Join([]string{
		"digraph DFA {",
		"  rankdir=LR;",
		"  node [shape=circle];",
		`  __start [shape=none, label=""];`,
		"  q3 [shape=doublecircle];",
		"  __start -> q0;",
		`  q0 -> q2 [label="a"];`,
		`  q2 -> q3 [label="b"];`,
		"}",
	}, "\n")
	if got := dfa.DOT(); got != wantDOT {
		t.Fatalf("DFA.DOT mismatch\ngot:\n%s\n\nwant:\n%s", got, wantDOT)
	}

	wantText := strings.Join([]string{
		"DFA (start=q0, states=3)",
		"→ q0: a->q2",
		"  q2: b->q3",
		"* q3:",
	}, "\n")
	if got := dfa.String(); got != wantText {
		t.Fatalf("DFA.String mismatch\ngot:\n%s\n\nwant:\n%s", got, wantText)
	}
}

func TestDOTLabelEscaping(t *testing.T) {
	// Newline must appear as literal \\n in DOT (renders as \n text, not a line break).
	// Space must be visibly rendered as ' '.
	// Backslash and double-quote must be properly escaped.
	node, err := Parse("\n " + `\\` + `"`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	nfa := BuildNFA(node)
	dot := nfa.DOT()

	if !strings.Contains(dot, `[label="\\n"];`) {
		t.Fatalf("expected escaped newline label \\\\n in DOT:\n%s", dot)
	}
	if !strings.Contains(dot, `[label="' '"];`) {
		t.Fatalf("expected visible space label ' ' in DOT:\n%s", dot)
	}
	if !strings.Contains(dot, `[label="\\"];`) {
		t.Fatalf("expected escaped backslash label \\\\ in DOT:\n%s", dot)
	}
	if !strings.Contains(dot, `[label="\""];`) {
		t.Fatalf("expected escaped quote label \\\" in DOT:\n%s", dot)
	}

	astDot := ASTDOT(node)
	if !strings.Contains(astDot, `Literal('\\n')`) {
		t.Fatalf("expected escaped newline in ASTDOT:\n%s", astDot)
	}

	dfa, err := BuildDFA(nfa)
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}
	table := dfa.Table()
	if !strings.Contains(table, `| \n |`) {
		t.Fatalf("expected \\n column header in table:\n%s", table)
	}
	if !strings.Contains(table, `| ' ' |`) {
		t.Fatalf("expected visible space column header in table:\n%s", table)
	}
}

func TestDFATableOtherAndNewlineColumns(t *testing.T) {
	// "a." transitions to live state on OTHER, not on '\n'.
	astDot, err := Parse("a.")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	dfaDot, err := BuildDFA(BuildNFA(astDot))
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}
	tableDot := dfaDot.Table()
	if !strings.Contains(tableDot, "| OTHER |") {
		t.Fatalf("expected OTHER column for 'a.':\n%s", tableDot)
	}
	if strings.Contains(tableDot, `| \n |`) {
		t.Fatalf("did not expect \\n column for 'a.':\n%s", tableDot)
	}
	if !strings.Contains(tableDot, "| - |") {
		t.Fatalf("expected '-' for dead-state transitions:\n%s", tableDot)
	}

	// Empty pattern: start state is also accept state ('→ * q0').
	astEmpty, err := Parse("")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	dfaEmpty, err := BuildDFA(BuildNFA(astEmpty))
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}
	if got := dfaEmpty.Table(); !strings.Contains(got, "| → * q0 |") {
		t.Fatalf("expected start+accept marker '→ * q0' for empty pattern:\n%s", got)
	}
}

func TestVisualizationsDeterministic(t *testing.T) {
	pat := "(a|b)*abb"
	ast, err := Parse(pat)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	nfa := BuildNFA(ast)
	dfa, err := BuildDFA(nfa)
	if err != nil {
		t.Fatalf("BuildDFA failed: %v", err)
	}

	for range 5 {
		if ASTDOT(ast) != ASTDOT(ast) {
			t.Fatal("ASTDOT is not deterministic")
		}
		if nfa.DOT() != nfa.DOT() || nfa.String() != nfa.String() {
			t.Fatal("NFA visualization is not deterministic")
		}
		if dfa.DOT() != dfa.DOT() || dfa.String() != dfa.String() || dfa.Table() != dfa.Table() {
			t.Fatal("DFA visualization is not deterministic")
		}
	}

	// (a|b)*abb table must show only columns a and b (no \n or OTHER).
	table := dfa.Table()
	lines := strings.Split(table, "\n")
	if lines[0] != "| State | a | b |" {
		t.Fatalf("unexpected header for (a|b)*abb: %q\nfull table:\n%s", lines[0], table)
	}
}
