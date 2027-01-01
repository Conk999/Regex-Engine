package regex

import (
	"encoding/binary"
	"slices"
)

// MinimizeDFA reduces a DFA to its canonical minimal form using Moore's
// partition-refinement algorithm and renumbers states deterministically via BFS
// with live states numbered consecutively q0..q(k-1) and any dead state last.
// It returns nil for a malformed or empty DFA.
func MinimizeDFA(d *DFA) *DFA {
	if !d.valid() {
		return nil
	}
	m, _ := minimizeDFA(d, nil)
	return m
}

func minimizeDFA(d *DFA, c *compileControl) (*DFA, error) {
	numCols := len(d.Symbols) + 1
	otherCol := len(d.Symbols)

	// 1. Keep only states reachable from Start (BFS order).
	oldToReach := make([]int, len(d.Trans))
	for i := range oldToReach {
		oldToReach[i] = -1
	}
	reachOld := make([]int, 0, len(d.Trans))
	oldToReach[d.Start] = 0
	reachOld = append(reachOld, d.Start)
	for i := 0; i < len(reachOld); i++ {
		if err := c.charge(numCols); err != nil {
			return nil, err
		}
		old := reachOld[i]
		for _, next := range d.Trans[old] {
			if oldToReach[next] == -1 {
				oldToReach[next] = len(reachOld)
				reachOld = append(reachOld, next)
			}
		}
	}

	n := len(reachOld)
	trans := make([][]int, n)
	accept := make([]bool, n)
	nonOtherCols := make([][]int, n)
	for i, old := range reachOld {
		if err := c.charge(numCols); err != nil {
			return nil, err
		}
		accept[i] = d.Accept[old]
		row := make([]int, numCols)
		for col, nextOld := range d.Trans[old] {
			row[col] = oldToReach[nextOld]
		}
		trans[i] = row
		defTarget := row[otherCol]
		var diff []int
		for col := 0; col < otherCol; col++ {
			if row[col] != defTarget {
				diff = append(diff, col)
			}
		}
		nonOtherCols[i] = diff
	}

	// 2. Initial Moore partition: non-accepting and accepting states.
	var nonAccept, acceptGrp []int
	for s := 0; s < n; s++ {
		if accept[s] {
			acceptGrp = append(acceptGrp, s)
		} else {
			nonAccept = append(nonAccept, s)
		}
	}
	groups := make([][]int, 0, 2)
	if len(nonAccept) > 0 {
		groups = append(groups, nonAccept)
	}
	if len(acceptGrp) > 0 {
		groups = append(groups, acceptGrp)
	}

	groupOf := make([]int, n)
	for gid, g := range groups {
		for _, s := range g {
			groupOf[s] = gid
		}
	}

	// 3. Moore partition refinement until stable.
	// Using sparse signatures relative to OTHER is mathematically identical to
	// comparing all columns because T[s][col]==T[s][otherCol] implies equal groups.
	var keyBuf []byte
	for {
		changed := false
		nextGroups := make([][]int, 0, len(groups))
		for _, g := range groups {
			if err := c.charge(len(g)); err != nil {
				return nil, err
			}
			if len(g) <= 1 {
				nextGroups = append(nextGroups, g)
				continue
			}
			sigMap := make(map[string]int, len(g))
			var splits [][]int
			for _, s := range g {
				if err := c.charge(len(nonOtherCols[s])); err != nil {
					return nil, err
				}
				row := trans[s]
				bg := groupOf[row[otherCol]]
				keyBuf = keyBuf[:0]
				keyBuf = binary.AppendUvarint(keyBuf, uint64(bg))
				for _, col := range nonOtherCols[s] {
					tg := groupOf[row[col]]
					if tg != bg {
						keyBuf = binary.AppendUvarint(keyBuf, uint64(col))
						keyBuf = binary.AppendUvarint(keyBuf, uint64(tg))
					}
				}
				key := string(keyBuf)
				idx, ok := sigMap[key]
				if !ok {
					idx = len(splits)
					sigMap[key] = idx
					splits = append(splits, nil)
				}
				splits[idx] = append(splits[idx], s)
			}
			if len(splits) > 1 {
				changed = true
			}
			nextGroups = append(nextGroups, splits...)
		}
		if !changed {
			break
		}
		groups = nextGroups
		for gid, g := range groups {
			for _, s := range g {
				groupOf[s] = gid
			}
		}
	}

	// 4. Identify dead equivalence class (non-accepting self-loop on all columns).
	numGroups := len(groups)
	isDeadGid := make([]bool, numGroups)
	for gid, g := range groups {
		if err := c.charge(numCols); err != nil {
			return nil, err
		}
		rep := g[0]
		if accept[rep] {
			continue
		}
		dead := true
		for _, next := range trans[rep] {
			if groupOf[next] != gid {
				dead = false
				break
			}
		}
		isDeadGid[gid] = dead
	}

	// 5. Renumber deterministically: BFS over live classes first (q0..q(k-1)),
	// placing any reachable dead class last so live states have no gaps.
	gidToNew := make([]int, numGroups)
	for i := range gidToNew {
		gidToNew[i] = -1
	}
	order := make([]int, 0, numGroups)
	startGid := groupOf[0]
	gidToNew[startGid] = 0
	order = append(order, startGid)

	deadGid := -1
	for i := 0; i < len(order); i++ {
		if err := c.charge(numCols); err != nil {
			return nil, err
		}
		gid := order[i]
		rep := groups[gid][0]
		for col := 0; col < numCols; col++ {
			nextGid := groupOf[trans[rep][col]]
			if isDeadGid[nextGid] {
				if gidToNew[nextGid] == -1 {
					deadGid = nextGid
				}
				continue
			}
			if gidToNew[nextGid] == -1 {
				gidToNew[nextGid] = len(order)
				order = append(order, nextGid)
			}
		}
	}
	if deadGid != -1 && gidToNew[deadGid] == -1 {
		gidToNew[deadGid] = len(order)
		order = append(order, deadGid)
	}

	minTrans := make([][]int, len(order))
	minAccept := make([]bool, len(order))
	for newID, gid := range order {
		if err := c.charge(numCols); err != nil {
			return nil, err
		}
		rep := groups[gid][0]
		minAccept[newID] = accept[rep]
		row := make([]int, numCols)
		for col := 0; col < numCols; col++ {
			row[col] = gidToNew[groupOf[trans[rep][col]]]
		}
		minTrans[newID] = row
	}

	return &DFA{
		Symbols: slices.Clone(d.Symbols),
		Trans:   minTrans,
		Start:   0,
		Accept:  minAccept,
	}, nil
}
