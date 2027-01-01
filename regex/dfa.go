package regex

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"
)

const maxDFAStates = 10000

// ErrDFAStateLimit indicates that subset construction exceeded its state cap.
// Use errors.Is to distinguish this from a syntax or work limit error.
var ErrDFAStateLimit = errors.New("DFA state limit exceeded")

// DFA is a deterministic finite automaton produced by subset construction.
// Symbols holds sorted literal runes from the pattern plus '\n'.
// Trans[state][len(Symbols)] is the OTHER column for any rune not in Symbols.
// Manual DFAs must have strictly increasing valid symbols, a valid Start,
// one Accept entry per state and complete rows with in-range destinations.
// Rendering and minimization treat malformed tables as empty.
type DFA struct {
	Symbols []rune
	Trans   [][]int
	Start   int
	Accept  []bool
}

// BuildDFA converts an NFA into an equivalent DFA using BFS subset construction.
// It returns an error if the resulting DFA exceeds 10,000 states (including any
// reachable dead state).
func BuildDFA(nfa *NFA) (*DFA, error) {
	return buildDFA(nfa, maxDFAStates)
}

func buildDFA(nfa *NFA, maxStates int) (*DFA, error) {
	if nfa == nil || len(nfa.Edges) == 0 {
		return nil, fmt.Errorf("cannot build DFA from empty NFA")
	}
	if !nfa.validIndices() {
		return nil, fmt.Errorf("cannot build DFA from NFA with invalid state indices")
	}
	return constructDFA(nfa, maxStates, nil)
}

func constructDFA(nfa *NFA, maxStates int, c *compileControl) (*DFA, error) {
	if err := c.charge(0); err != nil {
		return nil, err
	}
	if maxStates < 1 {
		return nil, fmt.Errorf("%w (max %d states)", ErrDFAStateLimit, maxStates)
	}

	symbols, symToCol, nlCol := collectAlphabet(nfa)
	numCols := len(symbols) + 1

	numNFA := len(nfa.Edges)
	seen := make([]int, numNFA)
	gen := 0
	stack := make([]int, 0, numNFA)
	scratch := make([]int, 0, numNFA)
	keyBuf := make([]byte, 0, numNFA*2)

	closure := func(seeds ...[]int) ([]int, bool, error) {
		gen++
		scratch = scratch[:0]
		for _, list := range seeds {
			for _, s := range list {
				if seen[s] != gen {
					seen[s] = gen
					stack = append(stack[:0], s)
					for len(stack) > 0 {
						st := stack[len(stack)-1]
						stack = stack[:len(stack)-1]
						scratch = append(scratch, st)
						for _, e := range nfa.Edges[st] {
							if e.Epsilon && seen[e.To] != gen {
								seen[e.To] = gen
								stack = append(stack, e.To)
							}
						}
					}
				}
			}
		}
		// A closure visits each NFA state at most once. Charge the batch
		// before sorting, encoding or retaining the subset.
		if err := c.charge(len(scratch)); err != nil {
			return nil, false, err
		}
		slices.Sort(scratch)
		return scratch, seen[nfa.Accept] == gen, nil
	}

	encodeKey := func(states []int) string {
		keyBuf = keyBuf[:0]
		for _, s := range states {
			keyBuf = binary.AppendUvarint(keyBuf, uint64(s))
		}
		return string(keyBuf)
	}

	stateMap := make(map[string]int)
	var queue [][]int
	var trans [][]int
	var accept []bool

	getOrCreate := func(states []int, isAccept bool) (int, error) {
		key := encodeKey(states)
		if id, ok := stateMap[key]; ok {
			return id, nil
		}
		if len(trans) >= maxStates {
			return -1, fmt.Errorf("%w (max %d states)", ErrDFAStateLimit, maxStates)
		}
		if err := c.charge(numCols); err != nil {
			return -1, err
		}
		id := len(trans)
		stateMap[key] = id
		queue = append(queue, slices.Clone(states))
		trans = append(trans, make([]int, numCols))
		accept = append(accept, isAccept)
		return id, nil
	}

	startSet, startAccept, err := closure([]int{nfa.Start})
	if err != nil {
		return nil, err
	}
	if _, err := getOrCreate(startSet, startAccept); err != nil {
		return nil, err
	}

	colTargets := make([][]int, len(symbols))
	colGen := make([]int, len(symbols))
	touchGen := 0
	var anyTargets []int

	for currID := 0; currID < len(queue); currID++ {
		set := queue[currID]
		if c != nil {
			units := len(set)
			for _, st := range set {
				units += len(nfa.Edges[st])
			}
			if err := c.charge(units); err != nil {
				return nil, err
			}
		}
		touchGen++
		anyTargets = anyTargets[:0]

		for _, st := range set {
			for _, e := range nfa.Edges[st] {
				if e.Epsilon {
					continue
				}
				if e.Any {
					anyTargets = append(anyTargets, e.To)
					continue
				}
				col := symToCol[e.R]
				if colGen[col] != touchGen {
					colGen[col] = touchGen
					colTargets[col] = colTargets[col][:0]
				}
				colTargets[col] = append(colTargets[col], e.To)
			}
		}

		row := trans[currID]
		for col := 0; col < numCols; col++ {
			var lit []int
			if col < len(symbols) && colGen[col] == touchGen {
				lit = colTargets[col]
			}
			var any []int
			if col != nlCol {
				any = anyTargets
			}

			var nextID int
			var err error
			if len(lit) == 0 && len(any) == 0 {
				nextID, err = getOrCreate(nil, false)
			} else {
				nextSet, isAccept, closureErr := closure(lit, any)
				if closureErr != nil {
					return nil, closureErr
				}
				nextID, err = getOrCreate(nextSet, isAccept)
			}
			if err != nil {
				return nil, err
			}
			row[col] = nextID
		}
	}

	return &DFA{
		Symbols: symbols,
		Trans:   trans,
		Start:   0,
		Accept:  accept,
	}, nil
}

func collectAlphabet(nfa *NFA) ([]rune, map[rune]int, int) {
	seen := map[rune]struct{}{'\n': {}}
	for _, edges := range nfa.Edges {
		for _, e := range edges {
			if !e.Epsilon && !e.Any {
				seen[e.R] = struct{}{}
			}
		}
	}
	symbols := make([]rune, 0, len(seen))
	for r := range seen {
		symbols = append(symbols, r)
	}
	slices.Sort(symbols)

	symToCol := make(map[rune]int, len(symbols))
	nlCol := -1
	for i, r := range symbols {
		symToCol[r] = i
		if r == '\n' {
			nlCol = i
		}
	}
	return symbols, symToCol, nlCol
}

func (d *DFA) valid() bool {
	if d == nil || d.Start < 0 || d.Start >= len(d.Trans) || len(d.Accept) != len(d.Trans) {
		return false
	}
	for i, r := range d.Symbols {
		if !utf8.ValidRune(r) || (i > 0 && r <= d.Symbols[i-1]) {
			return false
		}
	}
	for _, row := range d.Trans {
		if len(row) != len(d.Symbols)+1 {
			return false
		}
		for _, to := range row {
			if to < 0 || to >= len(d.Trans) {
				return false
			}
		}
	}
	return true
}

// Match reports whether a well-formed DFA accepts s. It checks only the
// traversed path, so matching time stays linear for a fixed DFA.
func (d *DFA) Match(s string) bool {
	if d == nil || d.Start < 0 || d.Start >= len(d.Trans) || len(d.Accept) != len(d.Trans) {
		return false
	}
	state := d.Start
	otherCol := len(d.Symbols)
	for _, r := range s {
		col, ok := slices.BinarySearch(d.Symbols, r)
		if !ok {
			col = otherCol
		}
		if len(d.Trans[state]) != otherCol+1 {
			return false
		}
		state = d.Trans[state][col]
		if state < 0 || state >= len(d.Trans) {
			return false
		}
	}
	return d.Accept[state]
}
