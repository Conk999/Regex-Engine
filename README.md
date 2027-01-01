# rex

Compile a regular expression into a minimal DFA, inspect each step, and match full strings without backtracking. The engine uses only the Go standard library.

[Live visualizer](https://conk999.github.io/Regex-Engine/) · [Latest release](https://github.com/Conk999/Regex-Engine/releases/latest) · [Panduan TBA dalam bahasa Indonesia](docs/TBA.md) · [Benchmarks](#benchmarks)

## Interactive visualizer

Try it online at [conk999.github.io/Regex-Engine](https://conk999.github.io/Regex-Engine/), or build the standalone website from the repository root with Go 1.25.1 or newer.

```sh
go run ./cmd/rexweb
```

Open `dist/index.html` in a browser. The single-file bundle (~1.23 MB) embeds the gzip-compressed Go engine as WebAssembly, keeps the worker warm across runs, and works offline. To choose a different output file, run `go run ./cmd/rexweb -o rex.html`.

![Rex visualizer stepping through aababb with suggested DFA examples, glowing minimized DFA, sound toggle, and transition table](docs/visualizer.png)

Try `(a|b)*abb` with `abbc` or click any auto-suggested `Try:` chip generated from the minimized DFA (`✓` accepted and `✕` rejected). Step through `abb`, then read the final `c` to see the graph, progress bar, and status banner switch to red when a matching prefix hits the dead state. The site also includes a bilingual EN/ID Guide, state-aware Web Audio feedback, NFA subset inspection, and SVG export.

The visualizer limits patterns to 64 runes, inputs to 128 runes, and DFAs to 256 states. It switches to a table for diagrams above 55 nodes or 170 edges. These limits apply only to the website.

## Architecture

```text
pattern ──▶ Recursive-Descent Parser ──▶ AST
                                          │
                                          ▼
                                 Thompson's Construction
                                          │
                                          ▼
                                         NFA
                                          │
                                          ▼
                                  Subset Construction
                                          │
                                          ▼
                                         DFA
                                          │
                                          ▼
                                  Moore Minimization
                                          │
                                          ▼
                                   O(n) Full Match
```

Every stage can be inspected as text or Graphviz DOT, making `rex` useful both as a lightweight Go library and as a Theory of Languages and Automata study tool.

## Library Usage

```go
package main

import (
	"fmt"
	"log"

	"github.com/Conk999/Regex-Engine/regex"
)

func main() {
	re, err := regex.Compile("(a|b)*abb")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(re.Match("aabb")) // true
	fmt.Println(re.Match("abab")) // false
}
```

`*regex.Regexp` is immutable after `Compile` and safe for concurrent use by multiple goroutines. A zero-value `Regexp` rejects every input, including the empty string. Compile `""` to match only the empty string.

### Compilation controls in v1.1

Use `regex.CompileContext(ctx, pattern)` to cancel a compilation. To also cap DFA work, pass a budget as shown below. The example uses the standard `context` and `errors` packages alongside `regex`.

```go
opts := regex.CompileOptions{MaxWork: 100_000}
re, err := opts.Compile(context.Background(), "(a|b)*abb")
switch {
case errors.Is(err, regex.ErrWorkLimit):
    fmt.Println("work budget exceeded")
case errors.Is(err, regex.ErrDFAStateLimit):
    fmt.Println("too many DFA states")
case err != nil:
    fmt.Println(err)
default:
    fmt.Println(re.Match("aabb")) // true
}
```

Each call gets a fresh budget. Zero leaves the work budget disabled. The same pattern and budget produce the same work-limit decision within a version unless canceled. Work units account for subsets, transitions and Moore refinement. They do not measure elapsed time or memory. See [v1.1 contracts and measurements](docs/compile-controls.md) for cancellation, limits and manual automata.

## CLI Usage

```bash
# Install
go install github.com/Conk999/Regex-Engine/cmd/rex@latest

# Full-string match (exit 0 = match, 1 = no match, 2 = invalid pattern/args)
rex match '(a|b)*abb' aabb
rex match '(a|b)*abb' abab

# Inspect AST, NFA, DFA (text or Graphviz DOT)
rex ast '(a|b)*abb'
rex ast --format=dot '(a|b)*abb' | dot -Tpng -o ast.png
rex nfa --format=dot '(a|b)*abb' | dot -Tpng -o nfa.png
rex dfa --format=dot '(a|b)*abb' | dot -Tpng -o dfa.png
rex dfa --minimize --format=dot '(a|b)*abb' | dot -Tpng -o dfa_min.png

# Inspect transition table (use --minimize for canonical minimal DFA)
rex table '(a|b)*abb'
rex table --minimize '(a|b)*abb'

# Patterns starting with '-' can be passed after '--'
rex dfa --minimize -- -a+
```

In NFA text and diagrams, `.` matches any rune except newline and `ε` consumes no input. The quoted labels `'.'` and `'ε'` each consume that literal character. In DFA output, `OTHER` covers any rune that is neither a literal in the pattern nor a newline.

### Minimal DFA for `(a|b)*abb`

![Four live DFA states with start state q0 and accepting state q3](docs/dfa_min.png)

Each state tracks the longest suffix of the input so far that is also a prefix of `abb`. The states `q0`, `q1`, `q2`, and `q3` correspond to the empty string, `a`, `ab`, and `abb`. Any character outside `a` and `b` leads to the dead state, which the diagram and table omit.

Run `rex table --minimize '(a|b)*abb'` to see the transitions.

| State | a | b |
| --- | --- | --- |
| → q0 | q1 | q0 |
| q1 | q1 | q2 |
| q2 | q1 | q3 |
| \* q3 | q1 | q0 |

Run `rex dfa --minimize --format=dot '(a|b)*abb'` to generate the Graphviz source for the diagram.

```dot
digraph DFA {
  rankdir=LR;
  node [shape=circle];
  __start [shape=none, label=""];
  q3 [shape=doublecircle];
  __start -> q0;
  q0 -> q0 [label="b"];
  q0 -> q1 [label="a"];
  q1 -> q1 [label="a"];
  q1 -> q2 [label="b"];
  q2 -> q1 [label="a"];
  q2 -> q3 [label="b"];
  q3 -> q0 [label="b"];
  q3 -> q1 [label="a"];
}
```

CI automatically renders `ast.png`, `nfa.png`, `dfa.png`, `dfa_min.png`, and edge-case label PNGs via Graphviz (`dot -Tpng`) and uploads them as the `automata-pngs` workflow artifact.

> Note (Windows PowerShell 5.1): Piping or redirecting `rex nfa` / `rex table` output can corrupt UTF-8 characters such as `ε` and `→`. Set UTF-8 encoding first (`[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()`) or use a UTF-8 shell/PowerShell 7+.

## Supported Syntax (v1.0)

| Syntax | Meaning |
| --- | --- |
| `a` | Literal rune (full Unicode support) |
| `ab` | Concatenation |
| `a\|b` | Alternation |
| `a*` | Zero or more |
| `a+` | One or more |
| `a?` | Optional |
| `(ab)` | Grouping |
| `.` | Any rune except `\n` |
| `\*` | Escaped metacharacter (`\| * + ? ( ) . \ [ ] { } ^ $`) |

### Out of Scope / Limitations (v1.0)

- Full-string matching only (no substring search, capture groups, or backreferences).
- No character classes (`[a-z]`, `\d`), anchors (`^`, `$`), or counted repetitions (`{n,m}`); `[ ] { } ^ $` must be escaped so behavior never diverges silently from Go's `regexp`.
- `Parse` and `Compile` reject patterns longer than 1,000 runes.
- Subset construction returns an error if it needs more than 10,000 DFA states before minimization, counting any reachable dead state. These limits do not cap compilation time or memory use. The CLI and `Compile` use the default limits.
- Duplicate quantifiers (`a**`, `a+?`) are syntax errors; wrap in parentheses (`(a*)*`) if nesting is intended.

## Benchmarks

The benchmarks measure compilation and matching separately. The Bytes / op column reports the total bytes allocated per operation. Peak memory usage can differ.

The following v1.0 baseline was measured with Go `1.25.1` (`windows/amd64`) on `13th Gen Intel(R) Core(TM) i7-13650HX` after Moore minimization (`go test -run=^$ -bench=. -benchmem ./regex`). See [v1.1 measurements](docs/compile-controls.md#measurements) for the compilation controls.

| Benchmark | Time / op | Throughput | Bytes / op | Allocs / op |
| --- | --- | --- | --- | --- |
| `Compile/simple` (`(a\|b)*abb`) | 6.36 µs | — | 6,008 B | 141 |
| `Compile/medium` (`(a\|b)*a(a\|b)^5`) | 85.9 µs | — | 82.6 KB | 1,325 |
| `Compile/unique_1000_literals` (1,000 unique runes) | 40.6 ms | — | 92.3 MB | 30,450 |
| `Compile/near_limit_large_subsets` (987 runes, ~8.2k DFA states) | 462 ms | — | 108 MB | 224,306 |
| `Match/rex/1KB` (`(a\|b)*abb`, live states) | 3.72 µs | 275.22 MB/s | 0 B | 0 |
| `Match/stdlib_regexp/1KB` | 10.2 µs | 100.16 MB/s | 0 B | 0 |
| `Match/rex/100KB` (`(a\|b)*abb`, live states) | 390 µs | 262.88 MB/s | 0 B | 0 |
| `Match/stdlib_regexp/100KB` | 3.92 ms | 26.12 MB/s | 29 B | 0 |
| `Match/rex/1MB` (`(a\|b)*abb`, live states) | 4.11 ms | 255.34 MB/s | 0 B | 0 |
| `Match/stdlib_regexp/1MB` | 41.0 ms | 25.56 MB/s | 297 B | 0 |

> Note: The benchmark comparison with Go's standard `regexp` applies only to this specific full-match pattern (`(a|b)*abb` over inputs that stay in live DFA states). Go's `regexp` supports a much larger regex feature set (submatch captures, Unicode classes, anchors, substring search, streaming readers, and bounded memory without eager full-DFA construction).

## Project Layout

- `regex/` — Core library (`ast.go`, `parser.go`, `nfa.go`, `dfa.go`, `minimize.go`, `dot.go`, `regex.go`)
- `cmd/rex/` — CLI entrypoint (`match`, `ast`, `nfa`, `dfa`, `table`)
- `cmd/rexweb/` — Standalone offline visualizer builder (embeds gzipped Go WebAssembly)
- `internal/visual/` — Automata graph traces, subset origins, and per-rune simulation data
- `web/` — Visualizer frontend (`index.html`, `style.css`, `app.js`, `graph.js`, `worker.js`, `wasm/`)
- `docs/` — [PRD](docs/PRD.md), [Indonesian TBA guide](docs/TBA.md), [v1.1 compilation controls](docs/compile-controls.md), and diagrams

## Verification

```bash
gofmt -l .
go vet ./...
go test -race -cover ./...
go test -fuzz=FuzzMatch -fuzztime=60s ./regex
go test -run=^$ -bench=. -benchmem ./regex
```

## License

See [LICENSE](LICENSE).
