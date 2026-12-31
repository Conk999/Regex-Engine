package regex

import (
	"fmt"
	"strconv"
	"strings"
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

// FormatAST renders an AST node as a deterministic indented tree.
func FormatAST(n Node) string {
	var b strings.Builder
	writeAST(&b, n, 0)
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
