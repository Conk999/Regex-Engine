package regex

import (
	"context"
	"errors"
)

// ErrWorkLimit indicates that subset construction or minimization needed
// more work than the caller allowed. Check it with errors.Is.
var ErrWorkLimit = errors.New("regex: compilation work limit exceeded")

// CompileOptions configures a single compilation. Its zero value matches Compile.
type CompileOptions struct {
	// MaxWork limits deterministic work units in subset construction and
	// Moore minimization. Zero disables the budget. Units count table cells,
	// state visits and transitions, not bytes or elapsed time. Accounting
	// may change between versions.
	MaxWork uint64
}

// A nil control is the unmetered path. A compilation never shares counters
// with another call or retains its context in the resulting Regexp.
type compileControl struct {
	ctx       context.Context
	limited   bool
	remaining uint64
}

func (c *compileControl) charge(units int) error {
	if c == nil {
		return nil
	}
	if c.ctx != nil {
		if err := c.ctx.Err(); err != nil {
			return err
		}
	}
	if c.limited {
		if uint64(units) > c.remaining {
			return ErrWorkLimit
		}
		c.remaining -= uint64(units)
	}
	return nil
}

// Regexp is a compiled regular expression. It is immutable after compilation
// and safe for concurrent use by multiple goroutines. The zero value matches nothing.
type Regexp struct {
	dfa *DFA
}

// Compile parses pattern and compiles it through AST -> NFA -> DFA -> MinimizeDFA.
func Compile(pattern string) (*Regexp, error) {
	return compile(pattern, nil)
}

// CompileContext is like Compile but stops cooperatively when ctx is canceled.
// It returns nil and ctx.Err() on cancellation. Pass a non-nil context.
func CompileContext(ctx context.Context, pattern string) (*Regexp, error) {
	return CompileOptions{}.Compile(ctx, pattern)
}

// Compile checks ctx before parsing, between stages and during DFA construction
// and minimization. It never returns a partial Regexp on error.
func (opts CompileOptions) Compile(ctx context.Context, pattern string) (*Regexp, error) {
	if ctx == nil {
		return nil, errors.New("regex: nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c := compileControl{limited: opts.MaxWork != 0, remaining: opts.MaxWork}
	if ctx.Done() != nil {
		c.ctx = ctx
	}
	if !c.limited && c.ctx == nil {
		return Compile(pattern)
	}
	return compile(pattern, &c)
}

func compile(pattern string, c *compileControl) (*Regexp, error) {
	ast, err := Parse(pattern)
	if err != nil {
		return nil, err
	}
	if err := c.charge(0); err != nil {
		return nil, err
	}
	dfa, err := constructDFA(buildNFA(ast), maxDFAStates, c)
	if err != nil {
		return nil, err
	}
	minimal, err := minimizeDFA(dfa, c)
	if err != nil {
		return nil, err
	}
	if err := c.charge(0); err != nil {
		return nil, err
	}
	return &Regexp{dfa: minimal}, nil
}

// Match reports whether the entire string s matches the compiled pattern.
func (r *Regexp) Match(s string) bool {
	return r != nil && r.dfa.Match(s)
}
