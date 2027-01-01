package regex

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func BenchmarkCompileControls(b *testing.B) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	opts := CompileOptions{MaxWork: 100_000}
	for _, tc := range []struct {
		name    string
		compile func(context.Context, string) (*Regexp, error)
	}{
		{"context", CompileContext},
		{"context_and_budget", opts.Compile},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := tc.compile(ctx, "(a|b)*abb"); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkCompile(b *testing.B) {
	var uniq1000 strings.Builder
	for i := range 1000 {
		uniq1000.WriteRune(rune(0x0100 + i))
	}

	cases := []struct {
		name    string
		pattern string
	}{
		{name: "simple", pattern: "(a|b)*abb"},
		{name: "medium", pattern: "(a|b)*a" + strings.Repeat("(a|b)", 5)},
		{name: "near_limit_large_subsets", pattern: "(a|b)*a" + strings.Repeat("(a|b)", 12) + strings.Repeat("d*", 460)},
		{name: "unique_1000_literals", pattern: uniq1000.String()},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				re, err := Compile(tc.pattern)
				if err != nil {
					b.Fatalf("Compile(%s) failed: %v", tc.name, err)
				}
				if re == nil {
					b.Fatal("Compile returned nil")
				}
			}
		})
	}
}

func BenchmarkMatch(b *testing.B) {
	const pattern = "(a|b)*abb"
	re, err := Compile(pattern)
	if err != nil {
		b.Fatalf("Compile failed: %v", err)
	}
	std := regexp.MustCompile(`\A(?:` + pattern + `)\z`)

	sizes := []struct {
		name string
		n    int
	}{
		{name: "1KB", n: 1024},
		{name: "100KB", n: 100 * 1024},
		{name: "1MB", n: 1024 * 1024},
	}

	for _, sz := range sizes {
		// Input contains only 'a' and 'b' ending in "abb", so the DFA stays in
		// live states across the entire input and never short-circuits in a dead state.
		input := strings.Repeat("ab", (sz.n-3)/2)
		for len(input)+3 < sz.n {
			input += "a"
		}
		input += "abb"
		if len(input) != sz.n {
			b.Fatalf("input len=%d, want %d", len(input), sz.n)
		}

		b.Run(fmt.Sprintf("rex/%s", sz.name), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(input)))
			for b.Loop() {
				if !re.Match(input) {
					b.Fatal("expected match")
				}
			}
		})

		b.Run(fmt.Sprintf("stdlib_regexp/%s", sz.name), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(input)))
			for b.Loop() {
				if !std.MatchString(input) {
					b.Fatal("expected match")
				}
			}
		})
	}
}
