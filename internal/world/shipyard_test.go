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
