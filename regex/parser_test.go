package regex

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		want    Node
	}{
		{
			name:    "empty pattern",
			pattern: "",
			want:    Empty{},
		},
		{
			name:    "empty group",
			pattern: "()",
			want:    Empty{},
		},
		{
			name:    "empty group star",
			pattern: "()*",
			want:    Repeat{Sub: Empty{}, Op: '*'},
		},
		{
			name:    "nested star group",
			pattern: "(a*)*",
			want:    Repeat{Sub: Repeat{Sub: Literal{R: 'a'}, Op: '*'}, Op: '*'},
		},
		{
			name:    "trailing alternation",
			pattern: "a|",
			want:    Alternate{Left: Literal{R: 'a'}, Right: Empty{}},
		},
		{
			name:    "leading alternation",
			pattern: "|a",
			want:    Alternate{Left: Empty{}, Right: Literal{R: 'a'}},
		},
		{
			name:    "bare alternation",
			pattern: "|",
			want:    Alternate{Left: Empty{}, Right: Empty{}},
		},
		{
			name:    "single literal",
			pattern: "a",
			want:    Literal{R: 'a'},
		},
		{
			name:    "any char",
			pattern: ".",
			want:    AnyChar{},
		},
		{
			name:    "concat left-associative",
			pattern: "abc",
			want: Concat{
				Left:  Concat{Left: Literal{R: 'a'}, Right: Literal{R: 'b'}},
				Right: Literal{R: 'c'},
			},
		},
		{
			name:    "alternate left-associative",
			pattern: "a|b|c",
			want: Alternate{
				Left:  Alternate{Left: Literal{R: 'a'}, Right: Literal{R: 'b'}},
				Right: Literal{R: 'c'},
			},
		},
		{
			name:    "quantifiers star plus optional",
			pattern: "a*b+c?",
			want: Concat{
				Left: Concat{
					Left:  Repeat{Sub: Literal{R: 'a'}, Op: '*'},
					Right: Repeat{Sub: Literal{R: 'b'}, Op: '+'},
				},
				Right: Repeat{Sub: Literal{R: 'c'}, Op: '?'},
			},
		},
		{
			name:    "precedence concat over alternate",
			pattern: "ab|cd",
			want: Alternate{
				Left:  Concat{Left: Literal{R: 'a'}, Right: Literal{R: 'b'}},
				Right: Concat{Left: Literal{R: 'c'}, Right: Literal{R: 'd'}},
			},
		},
		{
			name:    "precedence quantifier over concat and alternate",
			pattern: "a|bc*",
			want: Alternate{
				Left: Literal{R: 'a'},
				Right: Concat{
					Left:  Literal{R: 'b'},
					Right: Repeat{Sub: Literal{R: 'c'}, Op: '*'},
				},
			},
		},
		{
			name:    "prd classic pattern",
			pattern: "(a|b)*abb",
			want: Concat{
				Left: Concat{
					Left: Concat{
						Left: Repeat{
							Sub: Alternate{Left: Literal{R: 'a'}, Right: Literal{R: 'b'}},
							Op:  '*',
						},
						Right: Literal{R: 'a'},
					},
					Right: Literal{R: 'b'},
				},
				Right: Literal{R: 'b'},
			},
		},
		{
			name:    "nested groups",
			pattern: "((a))",
			want:    Literal{R: 'a'},
		},
		{
			name:    "escaped meta with quantifier",
			pattern: `\*+`,
			want:    Repeat{Sub: Literal{R: '*'}, Op: '+'},
		},
		{
			name:    "unicode literals and quantifier",
			pattern: "αβ*",
			want: Concat{
				Left:  Literal{R: 'α'},
				Right: Repeat{Sub: Literal{R: 'β'}, Op: '*'},
			},
		},
		{
			name:    "emoji quantifier",
			pattern: "🎉+",
			want:    Repeat{Sub: Literal{R: '🎉'}, Op: '+'},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.pattern)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tc.pattern, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Parse(%q)\ngot:  %#v\nwant: %#v", tc.pattern, got, tc.want)
			}
		})
	}
}

func TestParseEscapedMetacharacters(t *testing.T) {
	metas := []rune{'|', '*', '+', '?', '(', ')', '.', '\\', '[', ']', '{', '}', '^', '$'}
	for _, r := range metas {
		pattern := `\` + string(r)
		t.Run(pattern, func(t *testing.T) {
			got, err := Parse(pattern)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", pattern, err)
			}
			want := Literal{R: r}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Parse(%q) = %#v, want %#v", pattern, got, want)
			}
		})
	}
}

func TestParseMaxLengthBoundary(t *testing.T) {
	// Exactly 1000 ASCII runes and 1000 multi-byte runes (2000 bytes) must succeed.
	for _, tc := range []struct {
		name    string
		pattern string
	}{
		{name: "1000 ascii runes", pattern: strings.Repeat("a", 1000)},
		{name: "1000 multibyte runes", pattern: strings.Repeat("α", 1000)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node, err := Parse(tc.pattern)
			if err != nil {
				t.Fatalf("Parse(%s) unexpected error: %v", tc.name, err)
			}
			if node == nil {
				t.Fatalf("Parse(%s) returned nil node", tc.name)
			}
		})
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		wantPos int
	}{
		{name: "double star", pattern: "a**", wantPos: 2},
		{name: "plus then optional", pattern: "a+?", wantPos: 2},
		{name: "star then plus", pattern: "a*+", wantPos: 2},
		{name: "empty group double star", pattern: "()**", wantPos: 3},
		{name: "unclosed paren", pattern: "(a", wantPos: 2},
		{name: "nested unclosed paren", pattern: "((a)", wantPos: 4},
		{name: "unmatched closing paren", pattern: "a)", wantPos: 1},
		{name: "leading closing paren", pattern: ")", wantPos: 0},
		{name: "leading star", pattern: "*a", wantPos: 0},
		{name: "leading plus", pattern: "+a", wantPos: 0},
		{name: "leading optional", pattern: "?a", wantPos: 0},
		{name: "quantifier after open paren", pattern: "(*a)", wantPos: 1},
		{name: "quantifier after alternation", pattern: "a|*", wantPos: 2},
		{name: "trailing backslash", pattern: `\`, wantPos: 0},
		{name: "trailing backslash after literal", pattern: `a\`, wantPos: 1},
		{name: "invalid escape digit class", pattern: `\d`, wantPos: 1},
		{name: "invalid escape letter", pattern: `\a`, wantPos: 1},
		{name: "unescaped left bracket", pattern: "[a]", wantPos: 0},
		{name: "unescaped right bracket", pattern: "a]", wantPos: 1},
		{name: "unescaped left brace", pattern: "a{1}", wantPos: 1},
		{name: "unescaped right brace", pattern: "a}", wantPos: 1},
		{name: "unescaped caret", pattern: "^a", wantPos: 0},
		{name: "unescaped dollar", pattern: "a$", wantPos: 1},
		{name: "unicode rune pos bracket", pattern: "α[a]", wantPos: 1},
		{name: "unicode rune pos double star", pattern: "αβ**", wantPos: 3},
		{name: "emoji rune pos unmatched paren", pattern: "🎉)", wantPos: 1},
		{name: "cjk rune pos invalid escape", pattern: `日本語\d`, wantPos: 4},
		{name: "unicode rune pos trailing backslash", pattern: `α\`, wantPos: 1},
		{name: "exceeds 1000 ascii runes", pattern: strings.Repeat("a", 1001), wantPos: 1000},
		{name: "exceeds 1000 multibyte runes", pattern: strings.Repeat("α", 1001), wantPos: 1000},
		{name: "invalid utf8 after multibyte rune", pattern: "α\xffa", wantPos: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node, err := Parse(tc.pattern)
			if err == nil {
				t.Fatalf("Parse(%q) expected error, got node %#v", tc.pattern, node)
			}
			var pe *ParseError
			if !errors.As(err, &pe) {
				t.Fatalf("Parse(%q) error = %T (%v), want *ParseError", tc.pattern, err, err)
			}
			if pe.Pos != tc.wantPos {
				t.Fatalf("Parse(%q) error pos = %d, want %d (err: %v)", tc.pattern, pe.Pos, tc.wantPos, err)
			}
			wantPosText := fmt.Sprintf("position %d", tc.wantPos)
			if !strings.Contains(err.Error(), wantPosText) {
				t.Fatalf("Parse(%q) error %q does not mention %q", tc.pattern, err.Error(), wantPosText)
			}
		})
	}
}

func TestFormatAST(t *testing.T) {
	node, err := Parse("(a|b)*abb")
	if err != nil {
		t.Fatalf("Parse unexpected error: %v", err)
	}

	got := FormatAST(node)
	want := strings.Join([]string{
		"Concat",
		"  Concat",
		"    Concat",
		"      Repeat('*')",
		"        Alternate",
		"          Literal('a')",
		"          Literal('b')",
		"      Literal('a')",
		"    Literal('b')",
		"  Literal('b')",
	}, "\n")
	if got != want {
		t.Fatalf("FormatAST mismatch\ngot:\n%s\n\nwant:\n%s", got, want)
	}

	if got := FormatAST(Empty{}); got != "Empty" {
		t.Fatalf("FormatAST(Empty) = %q, want %q", got, "Empty")
	}
	if got := FormatAST(AnyChar{}); got != "AnyChar" {
		t.Fatalf("FormatAST(AnyChar) = %q, want %q", got, "AnyChar")
	}
	if got := FormatAST(nil); got != "<nil>" {
		t.Fatalf("FormatAST(nil) = %q, want %q", got, "<nil>")
	}
}
