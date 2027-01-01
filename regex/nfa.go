package regex

// Edge represents a transition in an NFA.
// If Epsilon is true, the transition consumes no input.
// If Any is true, the transition consumes any rune except '\n'.
// Otherwise, the transition consumes the literal rune R.
type Edge struct {
	Epsilon bool
	Any     bool
	R       rune
	To      int
}

// NFA is a Thompson nondeterministic finite automaton with a single Start state
// and a single Accept state that has no outgoing edges.
type NFA struct {
	Edges         [][]Edge
	Start, Accept int
}

// BuildNFA constructs a Thompson NFA from an AST root node with deterministic
// sequential state numbering. It accepts values and pointers. A nil root
// denotes the empty pattern. Typed nils, missing children, invalid runes or
// operators, cycles and trees exceeding 4096 expanded nodes return nil.
func BuildNFA(root Node) *NFA {
	if root != nil {
		root = normalizeAST(root)
		if root == nil {
			return nil
		}
	}
	return buildNFA(root)
}

func buildNFA(root Node) *NFA {
	var b nfaBuilder
	start, accept := b.build(root)
	return &NFA{
		Edges:  b.edges,
		Start:  start,
		Accept: accept,
	}
}

type nfaBuilder struct {
	edges [][]Edge
}

func (b *nfaBuilder) newState() int {
	id := len(b.edges)
	b.edges = append(b.edges, nil)
	return id
}

func (b *nfaBuilder) addEdge(from int, e Edge) {
	b.edges[from] = append(b.edges[from], e)
}

func (b *nfaBuilder) build(n Node) (int, int) {
	switch v := n.(type) {
	case nil, Empty:
		s := b.newState()
		f := b.newState()
		b.addEdge(s, Edge{Epsilon: true, To: f})
		return s, f

	case Literal:
		s := b.newState()
		f := b.newState()
		b.addEdge(s, Edge{R: v.R, To: f})
		return s, f

	case AnyChar:
		s := b.newState()
		f := b.newState()
		b.addEdge(s, Edge{Any: true, To: f})
		return s, f

	case Concat:
		ls, la := b.build(v.Left)
		rs, ra := b.build(v.Right)
		b.addEdge(la, Edge{Epsilon: true, To: rs})
		return ls, ra

	case Alternate:
		s := b.newState()
		ls, la := b.build(v.Left)
		rs, ra := b.build(v.Right)
		f := b.newState()
		b.addEdge(s, Edge{Epsilon: true, To: ls})
		b.addEdge(s, Edge{Epsilon: true, To: rs})
		b.addEdge(la, Edge{Epsilon: true, To: f})
		b.addEdge(ra, Edge{Epsilon: true, To: f})
		return s, f

	case Repeat:
		s := b.newState()
		subS, subA := b.build(v.Sub)
		f := b.newState()
		b.addEdge(s, Edge{Epsilon: true, To: subS})
		b.addEdge(subA, Edge{Epsilon: true, To: f})
		if v.Op == '*' || v.Op == '?' {
			b.addEdge(s, Edge{Epsilon: true, To: f})
		}
		if v.Op == '*' || v.Op == '+' {
			b.addEdge(subA, Edge{Epsilon: true, To: subS})
		}
		return s, f

	default:
		panic("regex: unknown AST node type")
	}
}

func (n *NFA) validIndices() bool {
	if n == nil || n.Start < 0 || n.Start >= len(n.Edges) || n.Accept < 0 || n.Accept >= len(n.Edges) {
		return false
	}
	for _, edges := range n.Edges {
		for _, edge := range edges {
			if edge.To < 0 || edge.To >= len(n.Edges) {
				return false
			}
		}
	}
	return true
}

// Match reports whether the entire string s is accepted by the NFA using
// active-set simulation without backtracking. Invalid state indices reject input.
func (n *NFA) Match(s string) bool {
	if !n.validIndices() {
		return false
	}
	numStates := len(n.Edges)

	seen := make([]int, numStates)
	gen := 1
	curr := make([]int, 0, numStates)
	next := make([]int, 0, numStates)
	stack := make([]int, 0, numStates)

	addClosure := func(dst []int, start int, g int) []int {
		if seen[start] == g {
			return dst
		}
		seen[start] = g
		stack = append(stack[:0], start)
		for len(stack) > 0 {
			st := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			dst = append(dst, st)
			for _, e := range n.Edges[st] {
				if e.Epsilon && seen[e.To] != g {
					seen[e.To] = g
					stack = append(stack, e.To)
				}
			}
		}
		return dst
	}

	curr = addClosure(curr, n.Start, gen)

	for _, r := range s {
		if len(curr) == 0 {
			return false
		}
		gen++
		next = next[:0]
		for _, st := range curr {
			for _, e := range n.Edges[st] {
				if e.Epsilon {
					continue
				}
				if (e.Any && r != '\n') || (!e.Any && e.R == r) {
					next = addClosure(next, e.To, gen)
				}
			}
		}
		curr, next = next, curr
	}

	for _, st := range curr {
		if st == n.Accept {
			return true
		}
	}
	return false
}
