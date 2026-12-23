package game

import "testing"

// Leaving a ship's deck for its place when the place is empty space (a
// derelict's) puts the ship at rest there, in orbit of nothing: no world is
// built where there is none, and the deck is still one choice away.
func TestLeavingADeckInEmptySpace(t *testing.T) {
	_, wm, s, _, _, _ := derelictScene(t, 0)
	sh := soleShip(wm)
	place := s.LocationID
	for i := 0; i < 2; i++ {
		if err := wm.Travel(place); err != nil {
			t.Fatal(err)
		}
		if wm.loaded[place] != nil || wm.Campaign.Locations[place].SaveFile != "" {
			t.Fatal("a world was built in empty space")
		}
		if sh.orbitID != "" || sh.rec.LocationID != place || wm.Current() != nil {
			t.Fatalf("at %q in orbit of %q", sh.rec.LocationID, sh.orbitID)
		}
		if err := wm.Travel(s.ID); err != nil {
			t.Fatal(err)
		}
		if sh.orbitID != s.ID || wm.loaded[s.ID] == nil {
			t.Fatalf("in orbit of %q, not the derelict", sh.orbitID)
		}
	}
}
