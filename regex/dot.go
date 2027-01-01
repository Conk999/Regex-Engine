package regex

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// ASTDOT renders an AST as a deterministic Graphviz DOT digraph.
// Invalid trees render as a single <nil> node.
func ASTDOT(n Node) string {
	var b strings.Builder
	b.WriteString("digraph AST {\n")
	b.WriteString("  node [shape=box];\n")
	nextID := 0
	var emit func(Node) int
	emit = func(cur Node) int {
		id := nextID
		nextID++
		fmt.Fprintf(&b, "  n%d [label=\"%s\"];\n", id, escapeDOT(astNodeLabel(cur)))
		switch v := cur.(type) {
		case Concat:
			leftID := emit(v.Left)
			fmt.Fprintf(&b, "  n%d -> n%d;\n", id, leftID)
			rightID := emit(v.Right)
			fmt.Fprintf(&b, "  n%d -> n%d;\n", id, rightID)
		case Alternate:
			leftID := emit(v.Left)
			fmt.Fprintf(&b, "  n%d -> n%d;\n", id, leftID)
			rightID := emit(v.Right)
			fmt.Fprintf(&b, "  n%d -> n%d;\n", id, rightID)
		case Repeat:
			subID := emit(v.Sub)
			fmt.Fprintf(&b, "  n%d -> n%d;\n", id, subID)
		}
		return id
	}
	emit(normalizeAST(n))
	b.WriteString("}")
	return b.String()
}

func astNodeLabel(n Node) string {
	switch v := n.(type) {
	case nil:
		return "<nil>"
	case Literal:
		return fmt.Sprintf("Literal(%s)", strconv.QuoteRune(v.R))
	case AnyChar:
		return "AnyChar"
	case Empty:
		return "Empty"
	case Concat:
		return "Concat"
	case Alternate:
		return "Alternate"
	case Repeat:
		return fmt.Sprintf("Repeat(%s)", strconv.QuoteRune(v.Op))
	default:
		return "<unknown>"
	}
}

// String renders the NFA in a deterministic human-readable text format.
func (n *NFA) String() string {
	if n == nil || len(n.Edges) == 0 {
		return "NFA (empty)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "NFA (start=q%d, accept=q%d)", n.Start, n.Accept)
	for s, edges := range n.Edges {
		b.WriteByte('\n')
		b.WriteString(statePrefix(s == n.Start, s == n.Accept))
		fmt.Fprintf(&b, "q%d:", s)
		if len(edges) > 0 {
			b.WriteByte(' ')
			for i, e := range edges {
				if i > 0 {
					b.WriteString(", ")
				}
				fmt.Fprintf(&b, "--%s--> q%d", edgeLabel(e), e.To)
			}
		}
	}
	return b.String()
}

// DOT renders the NFA as a deterministic Graphviz DOT digraph.
func (n *NFA) DOT() string {
	var b strings.Builder
	b.WriteString("digraph NFA {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  node [shape=circle];\n")
	if n != nil && len(n.Edges) > 0 {
		b.WriteString("  __start [shape=none, label=\"\"];\n")
		fmt.Fprintf(&b, "  q%d [shape=doublecircle];\n", n.Accept)
		fmt.Fprintf(&b, "  __start -> q%d;\n", n.Start)
		for s, edges := range n.Edges {
			for _, e := range edges {
				fmt.Fprintf(&b, "  q%d -> q%d [label=\"%s\"];\n", s, e.To, escapeDOT(edgeLabel(e)))
			}
		}
	}
	b.WriteString("}")
	return b.String()
}

// String renders the DFA's live states and transitions in deterministic text format.
func (d *DFA) String() string {
	if !d.valid() {
		return "DFA (empty)"
	}
	isDead, live := d.liveStates()
	var b strings.Builder
	fmt.Fprintf(&b, "DFA (start=q%d, states=%d)", d.Start, len(live))
	for _, s := range live {
		b.WriteByte('\n')
		b.WriteString(statePrefix(s == d.Start, d.Accept[s]))
		fmt.Fprintf(&b, "q%d:", s)
		first := true
		for col, next := range d.Trans[s] {
			if isDead[next] {
				continue
			}
			if first {
				b.WriteByte(' ')
				first = false
			} else {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "%s->q%d", d.colLabel(col), next)
		}
	}
	return b.String()
}

// DOT renders the DFA as a deterministic Graphviz DOT digraph, omitting dead states.
func (d *DFA) DOT() string {
	var b strings.Builder
	b.WriteString("digraph DFA {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  node [shape=circle];\n")
	if d.valid() {
		isDead, live := d.liveStates()
		b.WriteString("  __start [shape=none, label=\"\"];\n")
		for _, s := range live {
			if d.Accept[s] {
				fmt.Fprintf(&b, "  q%d [shape=doublecircle];\n", s)
			}
		}
		fmt.Fprintf(&b, "  __start -> q%d;\n", d.Start)
		for _, s := range live {
			grouped := make(map[int][]string)
			var targets []int
			for col, next := range d.Trans[s] {
				if isDead[next] {
					continue
				}
				if _, exists := grouped[next]; !exists {
					targets = append(targets, next)
				}
				grouped[next] = append(grouped[next], d.colLabel(col))
			}
			slices.Sort(targets)
			for _, next := range targets {
				label := strings.Join(grouped[next], ", ")
				fmt.Fprintf(&b, "  q%d -> q%d [label=\"%s\"];\n", s, next, escapeDOT(label))
			}
		}
	}
	b.WriteString("}")
	return b.String()
}

// Table renders the DFA transition table with start (→) and accept (*) markers.
// Dead states are omitted; transitions to dead states in displayed columns are "-".
func (d *DFA) Table() string {
	if !d.valid() {
		return ""
	}
	isDead, live := d.liveStates()
	cols := d.liveColumns(live, isDead)

	var b strings.Builder
	b.WriteString("| State |")
	for _, col := range cols {
		label := d.colLabel(col)
		if label == "|" {
			label = `\|`
		}
		fmt.Fprintf(&b, " %s |", label)
	}
	b.WriteString("\n| --- |")
	for range cols {
		b.WriteString(" --- |")
	}
	for _, s := range live {
		b.WriteString("\n| ")
		b.WriteString(tableStateLabel(s, s == d.Start, d.Accept[s]))
		b.WriteString(" |")
		for _, col := range cols {
			next := d.Trans[s][col]
			if isDead[next] {
				b.WriteString(" - |")
			} else {
				fmt.Fprintf(&b, " q%d |", next)
			}
		}
	}
	return b.String()
}

func (d *DFA) liveStates() ([]bool, []int) {
	isDead := make([]bool, len(d.Trans))
	var live []int
	for s, row := range d.Trans {
		dead := !d.Accept[s]
		if dead {
			for _, next := range row {
				if next != s {
					dead = false
					break
				}
			}
		}
		isDead[s] = dead
		if !dead {
			live = append(live, s)
		}
	}
	if len(live) == 0 && len(d.Trans) > 0 {
		isDead[d.Start] = false
		live = []int{d.Start}
	}
	return isDead, live
}

func (d *DFA) liveColumns(live []int, isDead []bool) []int {
	numCols := len(d.Symbols) + 1
	var cols []int
	for col := 0; col < numCols; col++ {
		for _, s := range live {
			if !isDead[d.Trans[s][col]] {
				cols = append(cols, col)
				break
			}
		}
	}
	return cols
}

func (d *DFA) colLabel(col int) string {
	if col == len(d.Symbols) {
		return "OTHER"
	}
	return formatSymbol(d.Symbols[col])
}

func edgeLabel(e Edge) string {
	if e.Epsilon {
		return "ε"
	}
	if e.Any {
		return "."
	}
	if e.R == '.' || e.R == 'ε' {
		return strconv.QuoteRune(e.R)
	}
	return formatSymbol(e.R)
}

func formatSymbol(r rune) string {
	switch r {
	case '\n':
		return `\n`
	case '\t':
		return `\t`
	case '\r':
		return `\r`
	case ' ':
		return "' '"
	default:
		if unicode.IsControl(r) {
			return strconv.QuoteRune(r)
		}
		return string(r)
	}
}

func escapeDOT(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\\n`)
		case '\r':
			b.WriteString(`\\r`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func statePrefix(isStart, isAccept bool) string {
	switch {
	case isStart && isAccept:
		return "→ * "
	case isStart:
		return "→ "
	case isAccept:
		return "* "
	default:
		return "  "
	}
}

func tableStateLabel(id int, isStart, isAccept bool) string {
	switch {
	case isStart && isAccept:
		return fmt.Sprintf("→ * q%d", id)
	case isStart:
		return fmt.Sprintf("→ q%d", id)
	case isAccept:
		return fmt.Sprintf("* q%d", id)
	default:
		return fmt.Sprintf("q%d", id)
	}
}
