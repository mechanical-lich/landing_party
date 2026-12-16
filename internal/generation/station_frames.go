package generation

import "math/rand"

// The frames stage 2 adds (derelicts_corruption_plan.md, "More station
// layouts"), from the same pieces as the spine: 3-wide corridors, slots hung
// off their sides (sideRun), spare length filled with bays (layRuns), the
// dock and its arm at the west end of the dock's deck, two stair columns.

// frameSpan is a frame's corridor length and start (spineFrame's rule: the
// natural length of its longest run of modules, at least three quarters of
// the body, never past it), and its short decks' half-length.
func frameSpan(mods []placedModule, decks, runs, bodyX0, x1 int) (start, length, short int) {
	need := 0
	for z := 0; z < decks; z++ {
		sums := make([]int, runs)
		for i, m := range deckMods(mods, z) {
			sums[i%runs] += m.size[0] - 1
		}
		for _, n := range sums {
			need = max(need, n+2)
		}
	}
	full := x1 - bodyX0 + 1
	length = clampInt(max(need, full*3/4), min(40, full), full)
	start = bodyX0
	if length < full {
		start = bodyX0 + (full-length)/2
	}
	return start, length, length * 3 / 4
}

// deckSpan is a deck's corridor ends: the full length, shorter on the top
// and bottom decks of a 4+ deck station, the dock's deck reaching the dock.
func deckSpan(z, decks, dockDeck, start, length, short int) (int, int) {
	mainX := start + length/2
	ls, le := start, start+length-1
	if decks >= 4 && (z == 0 || z == decks-1) {
		ls, le = mainX-short/2, mainX+short/2
	}
	if z == dockDeck {
		ls = start
	}
	return ls, le
}

// twinFrame lays two parallel spines on every deck, joined by a corridor at
// each end: modules north of the first, between the two (hung off the
// first, the deepest sharing the second's wall), and south of the second;
// the dock at the first's west end. Main stairs on the first, service
// stairs on the second. A docked wreck berths at the east end of the
// second's south side.
func twinFrame(mods []placedModule, decks, dockDeck, bodyX0, x1, y0, y1, cx, cy int, wr *wreckSite, rng *rand.Rand) ([]*deckLayout, [2][2]int) {
	layouts := make([]*deckLayout, decks)
	maxDepth := SlotSizes["XL"][1]
	start, length, short := frameSpan(mods, decks, 3, bodyX0, x1)
	mainX := start + length/2
	// The two spines: a full band of slots between them.
	a := cy - (maxDepth+3)/2 - 1
	b := a + maxDepth + 3
	if a-2-maxDepth < y0 {
		a = y0 + 2 + maxDepth
		b = a + maxDepth + 3
	}
	serviceX := mainX + short/2 - 4
	for z := 0; z < decks; z++ {
		dl := newDeck(z)
		layouts[z] = dl
		ls, le := deckSpan(z, decks, dockDeck, start, length, short)
		dl.corridor(ls, a, le, a)
		dl.corridor(ls, b, le, b)
		dl.corridor(ls+1, a, ls+1, b)
		dl.corridor(le-1, a, le-1, b)
		runs := []run{
			{horizontal: true, wall: a - 2, dir: -1, from: ls - 1, to: le + 1},
			{horizontal: true, wall: a + 2, dir: 1, from: ls + 3, to: le - 3},
			{horizontal: true, wall: b + 2, dir: 1, from: ls - 1, to: le + 1},
		}
		if wr != nil && wr.z == z && le-ls > wr.w+4 && b+4+wr.h < y1+depthSlack {
			wr.x, wr.y, wr.wall, wr.ok = le+1-wr.w+1, b+4, b+2, true
			runs[2].to = wr.x - 2
		}
		layRuns(dl, runs, deckMods(mods, z), z, rng)
		if z == dockDeck {
			dockAt(dl, mods, ls-1, a, z)
		}
	}
	return layouts, [2][2]int{{mainX - 1, a - 1}, {serviceX, b - 1}}
}

// combFrame lays a spine on every deck with two arms off it: one running
// north a third of the way along, one south two thirds along, rooms either
// side of each beyond the spine's own. A deck that berths a docked wreck
// lays no south arm.
func combFrame(mods []placedModule, decks, dockDeck, bodyX0, x1, y0, y1, cx, cy int, wr *wreckSite, rng *rand.Rand) ([]*deckLayout, [2][2]int) {
	layouts := make([]*deckLayout, decks)
	maxDepth := SlotSizes["XL"][1]
	armLen := SlotSizes["L"][0]
	start, length, short := frameSpan(mods, decks, 2, bodyX0, x1)
	mainX := start + length/2
	serviceX := mainX + short/2 - 4
	for z := 0; z < decks; z++ {
		dl := newDeck(z)
		layouts[z] = dl
		ls, le := deckSpan(z, decks, dockDeck, start, length, short)
		dl.corridor(ls, cy, le, cy)
		north, south := ls+(le-ls)/3, ls+2*(le-ls)/3
		// An arm stays clear of the stair columns and the corridor's ends.
		clear := func(x int) bool {
			for _, c := range []int{mainX - 1, mainX, serviceX, serviceX + 1} {
				if x >= c-3 && x <= c+3 {
					return false
				}
			}
			return x > ls+4 && x < le-4
		}
		hasN := clear(north) && cy-y0 >= maxDepth+2+SlotSizes["M"][0]
		hasS := clear(south) && y1-cy >= maxDepth+2+SlotSizes["M"][0] && (wr == nil || wr.z != z)
		skipAt := func(x int) func(a, b int) (int, bool) {
			return func(a, b int) (int, bool) {
				if b >= x-2 && a <= x+2 {
					return x + 2, true
				}
				return a, false
			}
		}
		var nSkip, sSkip func(a, b int) (int, bool)
		runs := []run{}
		if hasN {
			vy0 := max(cy-2-maxDepth-armLen+1, y0+2)
			dl.corridor(north, vy0, north, cy)
			nSkip = skipAt(north)
			runs = append(runs,
				run{wall: north - 2, dir: -1, from: vy0 - 1, to: cy - 2 - maxDepth},
				run{wall: north + 2, dir: 1, from: vy0 - 1, to: cy - 2 - maxDepth})
		}
		if hasS {
			vy1 := min(cy+2+maxDepth+armLen-1, y1-2)
			dl.corridor(south, cy, south, vy1)
			sSkip = skipAt(south)
			runs = append(runs,
				run{wall: south - 2, dir: -1, from: cy + 2 + maxDepth, to: vy1 + 1},
				run{wall: south + 2, dir: 1, from: cy + 2 + maxDepth, to: vy1 + 1})
		}
		spine := []run{
			{horizontal: true, wall: cy - 2, dir: -1, from: ls - 1, to: le + 1, skip: nSkip},
			{horizontal: true, wall: cy + 2, dir: 1, from: ls - 1, to: le + 1, skip: sSkip},
		}
		if wr != nil && wr.z == z && le-ls > wr.w+4 && cy+4+wr.h < y1+depthSlack {
			wr.x, wr.y, wr.wall, wr.ok = le+1-wr.w+1, cy+4, cy+2, true
			spine[1].to = wr.x - 2
		}
		layRuns(dl, append(spine, runs...), deckMods(mods, z), z, rng)
		if z == dockDeck {
			dockAt(dl, mods, ls-1, cy, z)
		}
	}
	return layouts, [2][2]int{{mainX - 1, cy - 1}, {serviceX, cy - 1}}
}
