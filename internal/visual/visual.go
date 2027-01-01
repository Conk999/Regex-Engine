// Package visual projects the rex pipeline into diagrams and per-rune traces.
package visual

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/Conk999/Regex-Engine/regex"
)

type Node struct {
	Label        string
	Accept, Dead bool
	Members      []int
}

type Edge struct {
	From, To int
	Label    string
}
type Graph struct {
	Nodes []Node
	Edges []Edge
	Trace [][]int
	// Moves contains consuming edge indices per step, before epsilon closure.
	Moves [][]int
}
type View struct {
	AST, NFA, DFA, Min Graph
	Match              bool
}

func symbol(r rune) string {
	switch r {
	case '\n':
		return "\\n"
	case '\r':
		return "\\r"
	case '\t':
		return "\\t"
	case ' ':
		return "␣"
	}
	if !unicode.IsPrint(r) {
		return fmt.Sprintf("U+%04X", r)
	}
	return string(r)
}

func (g *Graph) tree(n regex.Node) int {
	id := len(g.Nodes)
	g.Nodes = append(g.Nodes, Node{})
	var children []regex.Node
	var label string
	switch x := n.(type) {
	case regex.Concat:
		label = "Concat"
		children = []regex.Node{x.Left, x.Right}
	case regex.Alternate:
		label = "Or |"
		children = []regex.Node{x.Left, x.Right}
	case regex.Repeat:
		label = "Repeat " + string(x.Op)
		children = []regex.Node{x.Sub}
	case regex.AnyChar:
		label = "Any ."
	case regex.Empty:
		label = "Empty ε"
	case regex.Literal:
		label = strconv.QuoteRune(x.R)
	}
	g.Nodes[id].Label = label
	for _, ch := range children {
		to := g.tree(ch)
		g.Edges = append(g.Edges, Edge{id, to, ""})
	}
	return id
}

func closure(n *regex.NFA, seeds []int) []int {
	seen := make([]bool, len(n.Edges))
	var out []int
	for len(seeds) > 0 {
		s := seeds[0]
		seeds = seeds[1:]
		if seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
		for _, e := range n.Edges[s] {
			if e.Epsilon {
				seeds = append(seeds, e.To)
			}
		}
	}
	slices.Sort(out)
	return out
}

func step(n *regex.NFA, set []int, r rune, offset []int) ([]int, []int) {
	var targets, moves []int
	for _, s := range set {
		for i, e := range n.Edges[s] {
			if !e.Epsilon && ((e.Any && r != '\n') || (!e.Any && e.R == r)) {
				targets = append(targets, e.To)
				moves = append(moves, offset[s]+i)
			}
		}
	}
	return closure(n, targets), moves
}

func machine(d *regex.DFA, input string) Graph {
	var g Graph
	for i, row := range d.Trans {
		dead := !d.Accept[i]
		for col, to := range row {
			dead = dead && to == i
			label := "OTHER"
			if col < len(d.Symbols) {
				label = symbol(d.Symbols[col])
			}
			g.Edges = append(g.Edges, Edge{i, to, label})
		}
		g.Nodes = append(g.Nodes, Node{Label: fmt.Sprintf("q%d", i), Accept: d.Accept[i], Dead: dead})
	}
	state := d.Start
	g.Trace = [][]int{{state}}
	for _, r := range input {
		col, ok := slices.BinarySearch(d.Symbols, r)
		if !ok {
			col = len(d.Symbols)
		}
		g.Moves = append(g.Moves, []int{state*(len(d.Symbols)+1) + col})
		state = d.Trans[state][col]
		g.Trace = append(g.Trace, []int{state})
	}
	return g
}

func Build(pattern, input string) (*View, error) {
	if utf8.RuneCountInString(pattern) > 64 || utf8.RuneCountInString(input) > 128 {
		return nil, fmt.Errorf("Visualizer limits: 64 pattern and 128 input characters")
	}
	// Bound work before requesting the individual, unmetered public stages.
	re, err := (regex.CompileOptions{MaxWork: 2_000_000}).Compile(context.Background(), pattern)
	if err != nil {
		return nil, err
	}
	root, err := regex.Parse(pattern)
	if err != nil {
		return nil, err
	}
	n := regex.BuildNFA(root)
	d, err := regex.BuildDFA(n)
	if err != nil {
		return nil, err
	}
	if len(d.Trans) > 256 {
		return nil, fmt.Errorf("Diagram exceeds 256 DFA states. Try a shorter pattern.")
	}
	m := regex.MinimizeDFA(d)
	v := &View{Match: re.Match(input), DFA: machine(d, input), Min: machine(m, input)}
	v.AST.tree(root)
	offset := make([]int, len(n.Edges))
	for s, row := range n.Edges {
		offset[s] = len(v.NFA.Edges)
		v.NFA.Nodes = append(v.NFA.Nodes, Node{Label: fmt.Sprintf("q%d", s), Accept: s == n.Accept})
		for _, e := range row {
			label := symbol(e.R)
			switch {
			case e.Epsilon:
				label = "ε"
			case e.Any:
				label = "."
			case e.R == '.' || e.R == 'ε':
				label = strconv.QuoteRune(e.R)
			}
			v.NFA.Edges = append(v.NFA.Edges, Edge{s, e.To, label})
		}
	}
	start := closure(n, []int{n.Start})
	v.NFA.Trace = [][]int{start}
	for _, r := range input {
		next, moves := step(n, v.NFA.Trace[len(v.NFA.Trace)-1], r, offset)
		if next == nil {
			next = []int{}
		}
		v.NFA.Trace = append(v.NFA.Trace, next)
		v.NFA.Moves = append(v.NFA.Moves, moves)
	}
	// Walk corresponding transitions once per reachable DFA state. A rune
	// outside the alphabet represents OTHER in both automata.
	other := rune(0)
	for slices.Contains(d.Symbols, other) {
		other++
	}
	origin := map[int]int{d.Start: m.Start}
	queue := []int{d.Start}
	v.DFA.Nodes[d.Start].Members = start
	for i := 0; i < len(queue); i++ {
		s := queue[i]
		group := origin[s]
		v.Min.Nodes[group].Members = append(v.Min.Nodes[group].Members, s)
		for col, to := range d.Trans[s] {
			if _, ok := origin[to]; ok {
				continue
			}
			r := other
			if col < len(d.Symbols) {
				r = d.Symbols[col]
			}
			v.DFA.Nodes[to].Members, _ = step(n, v.DFA.Nodes[s].Members, r, offset)
			origin[to] = m.Trans[group][col]
			queue = append(queue, to)
		}
	}
	return v, nil
}
