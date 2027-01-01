package visual

import (
	"slices"
	"strings"
	"testing"

	"github.com/Conk999/Regex-Engine/regex"
)

func TestSteps(t *testing.T) {
	for _, tc := range []struct{ pat, input string }{
		{"(a|b)*abb", "aabb"}, {"(a|b)*abb", "abbc"}, {"(a|b)*abb", "abab"}, {"(a|b)*abb", ""},
		{"(a*)*", "aaa"}, {"()*", ""}, {"a|", ""}, {".", "😀"}, {".", "\n"}, {"é", "e\u0301"}, {"ε", ""}, {"()", ""},
		{"(.|\n)*", "a\nb"}, {"a?b+", "abb"}, {"\\.", "."}, {"", "x"}, {"α|β", "β"},
	} {
		v, err := Build(tc.pat, tc.input)
		if err != nil {
			t.Fatal(err)
		}
		re, _ := regex.Compile(tc.pat)
		if v.Match != re.Match(tc.input) {
			t.Fatal(tc)
		}
		for i, active := range v.NFA.Trace {
			state := v.DFA.Trace[i][0]
			group := v.Min.Trace[i][0]
			if !slices.Equal(active, v.DFA.Nodes[state].Members) ||
				!slices.Contains(v.Min.Nodes[group].Members, state) {
				t.Fatalf("%q step %d: inconsistent state origins", tc, i)
			}
			if i == 0 {
				continue
			}
			for _, g := range []Graph{v.NFA, v.DFA, v.Min} {
				for _, edge := range g.Moves[i-1] {
					e := g.Edges[edge]
					if !slices.Contains(g.Trace[i-1], e.From) || !slices.Contains(g.Trace[i], e.To) {
						t.Fatalf("%q step %d: bad transition %+v", tc, i, e)
					}
				}
			}
		}
		for _, g := range []Graph{v.NFA, v.DFA, v.Min} {
			if len(g.Trace) != len([]rune(tc.input))+1 {
				t.Fatal(tc)
			}
			for i, set := range g.Trace {
				accept := false
				for _, q := range set {
					accept = accept || g.Nodes[q].Accept
				}
				if accept != re.Match(string([]rune(tc.input)[:i])) {
					t.Fatalf("%q step %d: %v", tc, i, set)
				}
			}
		}
	}
}

func TestOrigins(t *testing.T) {
	v, err := Build("(a|b)*abb", "abbc")
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Min.Nodes) != 5 || !slices.Equal(v.Min.Nodes[0].Members, []int{0, 3}) || !slices.Equal(v.DFA.Nodes[0].Members, []int{0, 1, 2, 4, 7, 8}) {
		t.Fatalf("bad origins: %+v", v)
	}
	if !v.Min.Nodes[v.Min.Trace[4][0]].Dead || v.Match || !v.Min.Nodes[v.Min.Trace[3][0]].Accept {
		t.Fatal("full match")
	}
	if v.AST.Nodes[0].Label != "Concat" {
		t.Fatal("missing syntax tree")
	}
}

func TestErrors(t *testing.T) {
	for _, tc := range [][2]string{{"a**", ""}, {strings.Repeat("a", 65), ""}, {"a", strings.Repeat("a", 129)}} {
		if _, err := Build(tc[0], tc[1]); err == nil {
			t.Fatal(tc)
		}
	}
}
