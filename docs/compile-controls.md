# Controlling compilation in rex v1.1

Use `Compile` for the original behavior. Use `CompileContext` when the caller owns a deadline. Use `CompileOptions.Compile` to add a repeatable work limit. The syntax and full-match behavior are unchanged.

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "time"

    "github.com/Conk999/Regex-Engine/regex"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()
    opts := regex.CompileOptions{MaxWork: 100_000}
    re, err := opts.Compile(ctx, "(a|b)*abb")
    switch {
    case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
        fmt.Println("caller stopped compilation")
    case errors.Is(err, regex.ErrWorkLimit):
        fmt.Println("work limit reached")
    case errors.Is(err, regex.ErrDFAStateLimit):
        fmt.Println("DFA state limit reached")
    case err != nil:
        fmt.Println(err)
    default:
        fmt.Println(re.Match("aabb")) // true
    }
}
```

## Choosing limits

- All entry points keep the 1,000-rune pattern limit and the 10,000-state subset construction limit, including any reachable dead state. Syntax errors still support `errors.As` with `*regex.ParseError`.
- Cancellation is cooperative. The compiler checks the context before parsing, between stages, inside subset construction and Moore refinement, and before returning a compiled expression. Pass a non-nil context. After success, the expression holds no context or counter. Canceling the context has no effect on matching.
- Each call starts with a fresh budget. Zero disables metering. Exceeding the budget returns `nil, regex.ErrWorkLimit`. A failed call never returns a partially built expression.
- Subset construction charges for closure members, new table cells, and source states and edges scanned. Minimization charges for rows traversed or rebuilt, partition members, and sparse signature columns. Checks happen in batches. Parsing and Thompson construction are outside this counter.
- A budget is reproducible for a fixed version and pattern in the absence of cancellation. Choose it by testing representative patterns. The example value is illustrative. It does not bound memory or wall time. Work accounting may change in future versions.

## Manual automata

The normal `Parse` and `Compile` paths produce valid inputs. These contracts matter when building structures directly.

| Input | Behavior |
| --- | --- |
| Zero or nil `*Regexp` | Rejects all strings. Compile the empty pattern to accept only empty input. |
| AST nodes | Values and pointers are accepted. Shared subtrees count once per occurrence. The limit is 4,096 expanded nodes. |
| Invalid AST | Typed nils, missing children, cycles, invalid runes, unknown repeat operators and oversized trees yield nil from `BuildNFA`. Text and DOT render the nil marker. A bare nil root retains the legacy empty-pattern behavior in `BuildNFA`. |
| Manual NFA | Start, accept and every destination must be valid indices. Invalid indices cause `BuildDFA` to return an error and `NFA.Match` to return false. |
| Manual DFA | Supply strictly increasing valid rune symbols and one final OTHER column, one acceptance flag per state and valid indices throughout. `MinimizeDFA` returns nil for invalid inputs, including an empty DFA. Renderers treat them as empty. `DFA.Match` assumes a valid alphabet and checks the traversed path only. |

Callers that previously passed an empty DFA to `MinimizeDFA` should check for nil before reading fields. The 4,096-node limit is new for manually constructed ASTs. No parser-generated AST reaches that limit.

## Measurements

Local medians of three 250 ms benchmark runs on Go 1.25.1, Windows/amd64, Intel Core i7-13650HX. The baseline is commit `5d460d4`. The simple pattern is `(a|b)*abb`. Controlled runs use a reusable cancelable context. The budgeted run adds 100,000 units per call.

| Operation | Median ns/op | B/op | Allocs/op |
| --- | ---: | ---: | ---: |
| Baseline Compile, simple | 7,246 | 6,008 | 141 |
| v1.1 Compile, simple | 6,017 | 6,032 | 142 |
| v1.1 CompileContext, simple | 5,935 | 6,032 | 142 |
| v1.1 context and budget, simple | 5,946 | 6,032 | 142 |
| Baseline Match, 1 KiB | 5,182 | 0 | 0 |
| v1.1 Match, 1 KiB | 4,988 | 0 | 0 |

The short runs vary with machine load. They establish no general speedup. The measured simple compilation allocated 24 more bytes per call than the baseline. Matching reused the compiled DFA with zero allocations.

```sh
go test -run='^$' -bench='^BenchmarkCompile(Controls)?$/(simple|medium|context|context_and_budget)$' -benchtime=250ms -benchmem -count=3 ./regex
go test -run='^$' -bench='^BenchmarkMatch$/rex/1KB$' -benchtime=250ms -benchmem -count=3 ./regex
```
