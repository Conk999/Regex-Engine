package regex

// Regexp is a compiled regular expression. It is immutable after compilation
// and safe for concurrent use by multiple goroutines.
type Regexp struct {
	dfa *DFA
}

// Compile parses pattern and compiles it through AST -> NFA -> DFA -> MinimizeDFA.
func Compile(pattern string) (*Regexp, error) {
	ast, err := Parse(pattern)
	if err != nil {
		return nil, err
	}
	dfa, err := BuildDFA(BuildNFA(ast))
	if err != nil {
		return nil, err
	}
	return &Regexp{dfa: MinimizeDFA(dfa)}, nil
}

// Match reports whether the entire string s matches the compiled pattern.
func (r *Regexp) Match(s string) bool {
	return r.dfa.Match(s)
}
