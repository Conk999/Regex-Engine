package regex

import (
	"reflect"
	"testing"
)

func TestZeroMatch(t *testing.T) {
	var zero Regexp
	for _, s := range []string{"", "a"} {
		if zero.Match(s) || (*Regexp)(nil).Match(s) || (*DFA)(nil).Match(s) || (*NFA)(nil).Match(s) {
			t.Fatalf("uninitialized matcher accepted %q", s)
		}
	}
}

func TestPointerAST(t *testing.T) {
	leaf := &Literal{R: 'a'}
	root := &Concat{Left: &Alternate{Left: leaf, Right: &Empty{}}, Right: &Repeat{Sub: &Concat{Left: leaf, Right: &AnyChar{}}, Op: '+'}}
	want, err := Parse("(a|)(a.)+")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(BuildNFA(root), BuildNFA(want)) || FormatAST(root) != FormatAST(want) || ASTDOT(root) != ASTDOT(want) {
		t.Fatal("pointer tree differs from value tree")
	}
	if !BuildNFA(&Literal{}).Match("\x00") || !BuildNFA(nil).Match("") {
		t.Fatal("literal NUL or legacy empty root changed")
	}
}

func TestInvalidAST(t *testing.T) {
	cycle := &Repeat{Op: '*'}
	cycle.Sub = cycle
	var large Node = Literal{R: 'a'}
	for range 14 {
		large = &Concat{Left: large, Right: large}
	}
	for _, node := range []Node{(*Literal)(nil), &Concat{Left: Empty{}}, Repeat{Sub: Empty{}, Op: '!'}, Literal{R: -1}, cycle, large} {
		if BuildNFA(node) != nil || FormatAST(node) != FormatAST(nil) || ASTDOT(node) != ASTDOT(nil) {
			t.Errorf("invalid %T accepted", node)
		}
	}
}

func TestInvalidDFA(t *testing.T) {
	for _, d := range []*DFA{
		nil, {}, {Start: -1, Trans: [][]int{{0}}, Accept: []bool{true}},
		{Trans: [][]int{{0}}}, {Trans: [][]int{{1}}, Accept: []bool{true}},
		{Trans: [][]int{{0}, {-1}}, Accept: []bool{true, false}},
		{Symbols: []rune{'a'}, Trans: [][]int{{0}}, Accept: []bool{true}},
		{Symbols: []rune{'a', 'a'}, Trans: [][]int{{0, 0, 0}}, Accept: []bool{true}},
		{Symbols: []rune{'z', 'a'}, Trans: [][]int{{0, 0, 0}}, Accept: []bool{true}},
		{Symbols: []rune{-1}, Trans: [][]int{{0, 0}}, Accept: []bool{true}},
	} {
		if MinimizeDFA(d) != nil || d.Table() != "" || d.String() != (*DFA)(nil).String() || d.DOT() != (*DFA)(nil).DOT() {
			t.Errorf("invalid DFA accepted: %+v", d)
		}
	}
	for _, d := range []*DFA{
		{Trans: [][]int{{-1}}, Accept: []bool{true}},
		{Trans: [][]int{{1}}, Accept: []bool{true}},
		{Trans: [][]int{nil}, Accept: []bool{true}},
	} {
		if d.Match("a") {
			t.Error("invalid transition accepted input")
		}
	}
}
