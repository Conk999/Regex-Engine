# rex

Regular expression engine in Go using finite automata (no backtracking), built with only the Go standard library.

## Pipeline

```text
pattern -> Parser -> AST -> Thompson NFA -> Subset DFA -> Moore Minimization -> O(n) Match
```

## Project Layout

- `cmd/rex/` — CLI entrypoint (`match`, `ast`, `nfa`, `dfa`, `table`)
- `regex/` — Core library package (`github.com/Conk999/Regex-Engine/regex`)
- `docs/PRD.md` — Product Requirements Document

## Roadmap

- **M0 Setup** — Repository layout, `go.mod`, CI workflow, initial README
- **M1 Parser** — AST, recursive-descent parser, position errors, `rex ast`
- **M2 NFA** — Thompson construction, NFA simulation, differential tests vs `regexp`
- **M3 DFA** — Epsilon-closure, subset construction, state limit (10,000)
- **M4 Visualization** — Deterministic Graphviz DOT, transition tables, CLI subcommands
- **M5 Quality** — Fuzzing, benchmarks, >=85% coverage
- **M6 Release** — Moore DFA minimization, final docs, `v1.0.0`

## Verification

```bash
gofmt -l .
go vet ./...
go test -race -cover ./...
```

> Note (Windows PowerShell 5.1): Piping or redirecting `rex nfa` / `rex table` output can corrupt UTF-8 characters such as `ε` and `→`. Set UTF-8 encoding first (`[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new()`) or use a UTF-8 shell/PowerShell 7+.

## License

See [LICENSE](LICENSE).
