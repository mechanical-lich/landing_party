package world

// RadiatedTarget is the radiation a worker meets working the target at
// (x, y, z) (radiation_avoidance_plan.md, section 2): the tile's own, or,
// for a solid tile worked from beside it (a face to mine or dig), the least
// among its open sides, so a face with one clean side is clean. 0: clean.
func RadiatedTarget(level *Level, x, y, z int) uint8 {
	t := level.GetTilePtr(x, y, z)
	if t == nil {
		return 0
	}
	if t.Radiation > 0 || t.Middle.IsEmpty() || !TileDefinitions[t.Middle.Type].Solid {
		return t.Radiation
	}
	least, open := uint8(0), false
	for _, d := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		n := level.GetTilePtr(x+d[0], y+d[1], z)
		if n == nil || !n.Middle.IsEmpty() && TileDefinitions[n.Middle.Type].Solid {
			continue
		}
		if !open || n.Radiation < least {
			least, open = n.Radiation, true
		}
	}
	return least
}
