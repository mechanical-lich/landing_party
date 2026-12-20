package world

import "testing"

// A yard's plates are picked by where they sit: the hazard band on the
// side facing out along its outer rows, on two sides at its corners, the
// keel mark along its middle row, the plain plates elsewhere.
func TestYardFloorVariantByPlace(t *testing.T) {
	yd := Yard{X: 10, Y: 20, Z: 1, W: 6, H: 5}
	want := map[[2]int]int{
		{10, 20}: yardBandNW, {15, 20}: yardBandNE, {15, 24}: yardBandSE, {10, 24}: yardBandSW,
		{12, 20}: yardBandN, {15, 22}: yardBandE, {12, 24}: yardBandS, {10, 21}: yardBandW,
		{12, 22}: yardKeel, {13, 22}: yardKeel, {12, 21}: yardPlainB, {13, 21}: yardPlainA,
	}
	for at, v := range want {
		if got := yd.FloorVariant(at[0], at[1]); got != v {
			t.Errorf("%v: variant %d, want %d", at, got, v)
		}
	}
	// A gantry's plates are the same pieces as an open truss, eleven on.
	g := yd
	g.Gantry = true
	for at, v := range want {
		if got := g.FloorVariant(at[0], at[1]); got != v+yardGantryVariants {
			t.Errorf("gantry %v: variant %d, want %d", at, got, v+yardGantryVariants)
		}
	}
	if !yd.In(15, 24, 1) || yd.In(16, 24, 1) || yd.In(15, 24, 0) || !yd.Near(16, 25, 1, 1) || yd.Near(17, 25, 1, 1) {
		t.Error("In or Near")
	}
	lv := &Level{}
	a := lv.AddYard("shipyard_small", 0, 0, 0, 4, 4)
	b := lv.AddYard("shipyard_small", 10, 0, 0, 4, 4)
	if a.ID != 1 || b.ID != 2 || lv.YardAt(11, 1, 0).ID != 2 || lv.YardAt(5, 1, 0) != nil || !a.Overlaps(Yard{X: 3, Y: 3, W: 2, H: 2}) || a.Overlaps(b) {
		t.Errorf("yards %+v", lv.Yards)
	}
}

// A yard's column is its rectangle on its deck and the YardDecks-1 decks
// over it, cut at the level's top; two yards whose columns meet overlap,
// one stacked on the other's column included.
func TestYardColumn(t *testing.T) {
	yd := Yard{X: 10, Y: 20, Z: 2, W: 6, H: 5}
	if !yd.InColumn(10, 20, 2) || !yd.InColumn(15, 24, 2+YardDecks-1) || yd.InColumn(15, 24, 2+YardDecks) || yd.InColumn(15, 24, 1) || yd.InColumn(16, 24, 3) {
		t.Error("InColumn")
	}
	if yd.Top(12) != 2+YardDecks-1 || yd.Top(4) != 3 {
		t.Errorf("Top: %d on 12 decks, %d on 4", yd.Top(12), yd.Top(4))
	}
	if !yd.Overlaps(Yard{X: 12, Y: 21, Z: 4, W: 2, H: 2}) || yd.Overlaps(Yard{X: 12, Y: 21, Z: 2 + YardDecks, W: 2, H: 2}) {
		t.Error("Overlaps across decks")
	}
	lv := &Level{}
	lv.AddYard("shipyard_small", 0, 0, 1, 4, 4)
	if lv.YardColumnAt(1, 1, 3) == nil || lv.YardColumnAt(1, 1, 0) != nil || lv.YardAt(1, 1, 3) != nil {
		t.Error("YardColumnAt")
	}
}

// A gantry's plates (shipyard_floor 11 to 21) are an open truss: the star
// field is drawn under them, the same stars every frame. A ground yard's
// plates and other floors are not see-through.
func TestGantryPlateShowsSpace(t *testing.T) {
	if err := LoadTileDefinitionsDir("../../data/tiledefinitions"); err != nil {
		t.Fatal(err)
	}
	lvl := NewLevel(6, 6, 1)
	lvl.SetFloor(1, 1, 0, YardFloor, yardKeel+yardGantryVariants)
	lvl.SetFloor(2, 1, 0, YardFloor, yardKeel)
	lvl.SetFloor(3, 1, 0, "grass", 0)
	if !floorShowsSpace(lvl.GetTilePtr(1, 1, 0).Floor) {
		t.Error("a gantry plate does not show space")
	}
	if floorShowsSpace(lvl.GetTilePtr(2, 1, 0).Floor) || floorShowsSpace(lvl.GetTilePtr(3, 1, 0).Floor) || floorShowsSpace(lvl.GetTilePtr(4, 1, 0).Floor) {
		t.Error("a ground plate, another floor or no floor shows space")
	}
	tile := lvl.GetTilePtr(1, 1, 0)
	under := spaceSlotAt(tile)
	if under.IsEmpty() || !TileDefinitions[under.Type].Space {
		t.Fatalf("under a gantry plate: %+v, want the space tile", under)
	}
	if again := spaceSlotAt(tile); again != under {
		t.Error("the stars under a plate change between frames")
	}
}
