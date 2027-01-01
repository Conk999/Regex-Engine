package regex

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Node represents a node in a parsed regular expression AST.
type Node interface{ isNode() }

// Literal matches a single rune.
type Literal struct{ R rune }

// AnyChar matches any rune except newline.
type AnyChar struct{}

// Empty matches the empty string.
type Empty struct{}

// Concat matches Left followed by Right.
type Concat struct{ Left, Right Node }

// Alternate matches either Left or Right.
type Alternate struct{ Left, Right Node }

// Repeat applies quantifier Op ('*', '+', or '?') to Sub.
type Repeat struct {
	Sub Node
	Op  rune // '*', '+', '?'
}

func (Literal) isNode()   {}
func (AnyChar) isNode()   {}
func (Empty) isNode()     {}
func (Concat) isNode()    {}
func (Alternate) isNode() {}
func (Repeat) isNode()    {}

// normalizeAST copies pointer nodes into values. Charge each occurrence so
// shared subtrees cannot expand without bound. Parsed trees always fit.
func normalizeAST(root Node) Node {
	remaining := 4096
	path := make(map[Node]bool)
	var visit func(Node) Node
	visit = func(n Node) Node {
		remaining--
		if n == nil || remaining < 0 {
			return nil
		}
		if p := reflect.ValueOf(n); p.Kind() == reflect.Pointer {
			if p.IsNil() || path[n] {
				return nil
			}
			path[n] = true
			defer delete(path, n)
			n, _ = p.Elem().Interface().(Node)
		}
		switch v := n.(type) {
		case Empty, AnyChar:
			return v
		case Literal:
			if utf8.ValidRune(v.R) {
				return v
			}
		case Repeat:
			if v.Op == '*' || v.Op == '+' || v.Op == '?' {
				v.Sub = visit(v.Sub)
				if v.Sub != nil {
					return v
				}
			}
		case Concat:
			v.Left, v.Right = visit(v.Left), visit(v.Right)
			if v.Left != nil && v.Right != nil {
				return v
			}
		case Alternate:
			v.Left, v.Right = visit(v.Left), visit(v.Right)
			if v.Left != nil && v.Right != nil {
				return v
			}
		}
		return nil
	}
	return visit(root)
}

// FormatAST renders an AST as an indented tree. Invalid trees render as <nil>.
func FormatAST(n Node) string {
	var b strings.Builder
	writeAST(&b, normalizeAST(n), 0)
	return b.String()
}

func writeAST(b *strings.Builder, n Node, depth int) {
	if b.Len() > 0 {
		b.WriteByte('\n')
	}
	for range depth {
		b.WriteString("  ")
	}

	switch v := n.(type) {
	case nil:
		b.WriteString("<nil>")
	case Literal:
		fmt.Fprintf(b, "Literal(%s)", strconv.QuoteRune(v.R))
	case AnyChar:
		b.WriteString("AnyChar")
	case Empty:
		b.WriteString("Empty")
	case Concat:
		b.WriteString("Concat")
		writeAST(b, v.Left, depth+1)
		writeAST(b, v.Right, depth+1)
	case Alternate:
		b.WriteString("Alternate")
		writeAST(b, v.Left, depth+1)
		writeAST(b, v.Right, depth+1)
	case Repeat:
		fmt.Fprintf(b, "Repeat(%s)", strconv.QuoteRune(v.Op))
		writeAST(b, v.Sub, depth+1)
	}
}
