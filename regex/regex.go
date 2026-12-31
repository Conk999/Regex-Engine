package regex

// Regexp is a compiled regular expression. It is immutable after compilation
// and safe for concurrent use by multiple goroutines.
type Regexp struct {
	nfa *NFA
}

// Compile parses pattern and compiles it into a Regexp.
func Compile(pattern string) (*Regexp, error) {
	ast, err := Parse(pattern)
	if err != nil {
		return nil, err
	}
	return &Regexp{nfa: BuildNFA(ast)}, nil
}

// Match reports whether the entire string s matches the compiled pattern.
func (r *Regexp) Match(s string) bool {
	return r.nfa.Match(s)
}
