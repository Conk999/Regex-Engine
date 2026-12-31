package regex

import (
	"fmt"
	"unicode/utf8"
)

const maxPatternRunes = 1000

// ParseError reports a syntax error at a 0-based rune position in the pattern.
type ParseError struct {
	Pos int
	Msg string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("parse error at position %d: %s", e.Pos, e.Msg)
}

// Parse parses a regular expression pattern into an AST using recursive descent.
func Parse(pattern string) (Node, error) {
	runes, err := decodePattern(pattern)
	if err != nil {
		return nil, err
	}

	p := &parser{runes: runes}
	node, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if !p.eof() {
		return nil, &ParseError{
			Pos: p.pos,
			Msg: fmt.Sprintf("unexpected %q", p.peek()),
		}
	}
	return node, nil
}

func decodePattern(pattern string) ([]rune, error) {
	runes := make([]rune, 0, min(len(pattern), maxPatternRunes))
	for i := 0; i < len(pattern); {
		if len(runes) >= maxPatternRunes {
			return nil, &ParseError{
				Pos: maxPatternRunes,
				Msg: fmt.Sprintf("pattern exceeds maximum length of %d runes", maxPatternRunes),
			}
		}
		r, size := utf8.DecodeRuneInString(pattern[i:])
		if r == utf8.RuneError && size == 1 {
			return nil, &ParseError{
				Pos: len(runes),
				Msg: "invalid UTF-8 encoding",
			}
		}
		runes = append(runes, r)
		i += size
	}
	return runes, nil
}

type parser struct {
	runes []rune
	pos   int
}

func (p *parser) eof() bool {
	return p.pos >= len(p.runes)
}

func (p *parser) peek() rune {
	return p.runes[p.pos]
}

// expr = term { "|" term } ;
func (p *parser) parseExpr() (Node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}
	for !p.eof() && p.peek() == '|' {
		p.pos++
		right, err := p.parseTerm()
		if err != nil {
			return nil, err
		}
		left = Alternate{Left: left, Right: right}
	}
	return left, nil
}

// term = { factor } ;
func (p *parser) parseTerm() (Node, error) {
	var node Node
	for !p.eof() {
		r := p.peek()
		if r == '|' || r == ')' {
			break
		}
		f, err := p.parseFactor()
		if err != nil {
			return nil, err
		}
		if node == nil {
			node = f
		} else {
			node = Concat{Left: node, Right: f}
		}
	}
	if node == nil {
		return Empty{}, nil
	}
	return node, nil
}

// factor = atom [ "*" | "+" | "?" ] ;
func (p *parser) parseFactor() (Node, error) {
	atom, err := p.parseAtom()
	if err != nil {
		return nil, err
	}
	if !p.eof() && isQuantifier(p.peek()) {
		op := p.peek()
		p.pos++
		if !p.eof() && isQuantifier(p.peek()) {
			return nil, &ParseError{
				Pos: p.pos,
				Msg: fmt.Sprintf("duplicate quantifier %q", p.peek()),
			}
		}
		return Repeat{Sub: atom, Op: op}, nil
	}
	return atom, nil
}

// atom = literal | "." | "\" meta | "(" expr ")" ;
func (p *parser) parseAtom() (Node, error) {
	if p.eof() {
		return nil, &ParseError{Pos: p.pos, Msg: "unexpected end of pattern"}
	}
	pos := p.pos
	r := p.peek()
	switch r {
	case '(':
		p.pos++
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.eof() || p.peek() != ')' {
			return nil, &ParseError{Pos: p.pos, Msg: "expected ')'"}
		}
		p.pos++
		return expr, nil
	case '.':
		p.pos++
		return AnyChar{}, nil
	case '\\':
		p.pos++
		if p.eof() {
			return nil, &ParseError{Pos: pos, Msg: "trailing backslash"}
		}
		escaped := p.peek()
		if !isMeta(escaped) {
			return nil, &ParseError{
				Pos: p.pos,
				Msg: fmt.Sprintf("invalid escape sequence '\\%c'", escaped),
			}
		}
		p.pos++
		return Literal{R: escaped}, nil
	case '*', '+', '?':
		return nil, &ParseError{
			Pos: pos,
			Msg: fmt.Sprintf("unexpected quantifier %q", r),
		}
	case '[', ']', '{', '}', '^', '$':
		return nil, &ParseError{
			Pos: pos,
			Msg: fmt.Sprintf("unescaped metacharacter %q", r),
		}
	default:
		p.pos++
		return Literal{R: r}, nil
	}
}

func isQuantifier(r rune) bool {
	return r == '*' || r == '+' || r == '?'
}

func isMeta(r rune) bool {
	switch r {
	case '|', '*', '+', '?', '(', ')', '.', '\\', '[', ']', '{', '}', '^', '$':
		return true
	default:
		return false
	}
}
