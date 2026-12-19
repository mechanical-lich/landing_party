package campaign

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/history"
)

// Derelicts adrift (getting_a_ship_plan.md, section 4 and stage 3).

// maxOf is a Max derelicts box's value.
func maxOf(n int) *int { return &n }

// A campaign rolls a random number of derelicts adrift, at most its max:
// by default the galaxy size's (5, 10, 15), or the box's; a max of 0 gives
// none. Each is an entry with no owner, no fleet and a deck of its own, at
// a place of its own inside the galaxy, clear of every other place, unseen.
func TestDerelictsAdriftCountFollowsTheMax(t *testing.T) {
	useRepoData(t)
	for _, size := range []string{"small", "medium", "large"} {
		most := DerelictsDefault(size)
		if want := map[string]int{"small": 5, "medium": 10, "large": 15}[size]; most != want {
			t.Errorf("%s: default max %d, want %d", size, most, want)
		}
		var counts []int
		for seed := int64(1); seed <= 8; seed++ {
			c, err := GenerateCampaignOpts("Drift", seed, GenOptions{Size: size})
			if err != nil {
				t.Fatal(err)
			}
			ds := c.Derelicts()
			counts = append(counts, len(ds))
			if len(ds) > most {
				t.Errorf("%s seed %d: %d derelicts, max %d", size, seed, len(ds), most)
			}
			for _, s := range ds {
				place := c.Locations[s.LocationID]
				switch {
				case s.Owner != OwnerNone || s.Fleet != nil || s.Transit != nil || !s.Deck:
					t.Errorf("%s seed %d: %s is not an ownerless decked entry: %+v", size, seed, s.ID, s)
				case place == nil || place.Kind != DriftKind || place.HasSite():
					t.Errorf("%s seed %d: %s has no place of its own: %+v", size, seed, s.ID, place)
				case c.IsSeen(place) || c.DerelictFound(s):
					t.Errorf("%s seed %d: %s seen at the start", size, seed, s.ID)
				case math.Hypot(place.X-c.Galaxy.CX, place.Y-c.Galaxy.CY) > c.Galaxy.Radius+1e-6:
					t.Errorf("%s seed %d: %s outside the galaxy", size, seed, s.ID)
				}
				for _, l := range c.Locations {
					if l != place && math.Hypot(l.X-place.X, l.Y-place.Y) < derelict.AdriftData().Clear {
						t.Errorf("%s seed %d: %s crowds %s", size, seed, s.ID, l.ID)
					}
				}
			}
			if err := c.checkShips(); err != nil {
				t.Errorf("%s seed %d: %v", size, seed, err)
			}
		}
		t.Logf("%s (max %d): derelicts by seed 1-8 %v", size, most, counts)
		if slices.Max(counts) == 0 {
			t.Errorf("%s: no derelicts on any seed", size)
		}
	}
	for _, most := range []int{0, 3} {
		for seed := int64(1); seed <= 6; seed++ {
			c, err := GenerateCampaignOpts("Drift", seed, GenOptions{Size: "large", MaxDerelicts: maxOf(most)})
			if err != nil {
				t.Fatal(err)
			}
			if n := len(c.Derelicts()); n > most {
				t.Errorf("max %d seed %d: %d derelicts", most, seed, n)
			}
		}
	}
}

// Rolling the derelicts moves nothing else: the same seed with none and
// with the default has the same systems, quests, history, ships and
// sequences.
func TestDerelictsAdriftMoveNothingElse(t *testing.T) {
	useRepoData(t)
	for _, seed := range []int64{1, 3, 4} {
		none, err := GenerateCampaignOpts("Drift", seed, GenOptions{Factions: 2, MaxDerelicts: maxOf(0)})
		if err != nil {
			t.Fatal(err)
		}
		some, err := GenerateCampaignOpts("Drift", seed, GenOptions{Factions: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(some.Derelicts()) == 0 {
			t.Fatalf("seed %d: no derelicts to compare with", seed)
		}
		for id, l := range some.Locations {
			if l.isDerelictPlace() {
				continue
			}
			if !reflect.DeepEqual(l, none.Locations[id]) {
				t.Errorf("seed %d: %s differs", seed, id)
			}
		}
		if len(none.Locations) != len(some.Locations)-len(some.Derelicts()) {
			t.Errorf("seed %d: %d locations without, %d with %d derelicts", seed, len(none.Locations), len(some.Locations), len(some.Derelicts()))
		}
		var ships []*Ship
		for _, s := range some.Ships {
			if s.Derelict == nil {
				ships = append(ships, s)
			}
		}
		js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
		if js(ships) != js(none.Ships) || js(some.QuestDefs) != js(none.QuestDefs) || js(some.History) != js(none.History) ||
			some.ShipSeq != none.ShipSeq || some.FleetSeq != none.FleetSeq || some.GenSeq != none.GenSeq {
			t.Errorf("seed %d: the campaign beside its derelicts moved", seed)
		}
		// A hundred days of the factions: the same.
		for _, c := range []*Campaign{none, some} {
			c.StarDate = 100
			c.StepFactions(nil)
		}
		if js(none.Flights()) != js(some.Flights()) || len(none.History.Events) != len(some.History.Events) {
			t.Errorf("seed %d: the factions' hundred days moved with the derelicts", seed)
		}
	}
}

// Where a galaxy has a star-age people that is gone, died out or fled (the
// owner, 2026-12-19), its derelicts are that people's: in its makes (two of
// them, never the builders', the same for every ship of theirs), decayed by
// how long ago it fell or left (one in five a level cleaner, sealed well).
// Today's history leaves peoples fled, never extinct; one is made extinct
// by hand to check it counts too.
func TestDerelictsAdriftAreAGonePeoplesShips(t *testing.T) {
	useRepoData(t)
	rules := derelict.AdriftData()
	galaxies, withGone, ships := 0, 0, 0
	decays := map[int]int{}
	for _, size := range []string{"small", "medium", "large"} {
		for seed := int64(1); seed <= 8; seed++ {
			c, err := GenerateCampaignOpts("Drift", seed, GenOptions{Size: size})
			if err != nil {
				t.Fatal(err)
			}
			galaxies++
			gone := c.goneStarAge()
			theirs := 0
			for _, s := range c.Derelicts() {
				d := s.Derelict
				if len(gone) == 0 {
					if d.Civ != "" {
						t.Errorf("%s seed %d: %s belongs to %s with no gone people", size, seed, s.ID, d.Civ)
					}
					continue
				}
				i := slices.IndexFunc(gone, func(cv *history.Civ) bool { return cv.ID == d.Civ })
				if i < 0 {
					t.Errorf("%s seed %d: %s belongs to %q, not a gone star-age people", size, seed, s.ID, d.Civ)
					continue
				}
				if f := gone[i].Fate; f != history.FateFled && f != history.FateExtinct {
					t.Errorf("%s seed %d: %s's people is %s", size, seed, s.ID, f)
				}
				makes := c.civMakes(gone[i], rules)
				if len(makes) != 2 || slices.Contains(makes, "builder") || !slices.Contains(makes, d.Make) {
					t.Errorf("%s seed %d: %s in %s, its people's makes %v", size, seed, s.ID, d.Make, makes)
				}
				if age := c.fellDecay(gone[i], 1, rules); d.Decay != age && d.Decay != age-1 {
					t.Errorf("%s seed %d: %s decay %d, its people left at age decay %d", size, seed, s.ID, d.Decay, age)
				}
				theirs++
				decays[d.Decay]++
			}
			if theirs > 0 {
				withGone++
				ships += theirs
			}
		}
	}
	t.Logf("%d of %d galaxies (seeds 1-8 at each size) have a gone people's derelicts, %d ships in all, by decay %v", withGone, galaxies, ships, decays)
	if withGone == 0 {
		t.Error("no galaxy has a fled people's derelicts")
	}
	// An extinct people counts as well.
	c, err := GenerateCampaignOpts("Drift", 5, GenOptions{Size: "large", MaxDerelicts: maxOf(0)})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range c.History.Pool {
		c.History.Civs[id].Fate = history.FateExtant
	}
	civ := c.History.Civs[c.History.Pool[0]]
	civ.Fate = history.FateExtinct
	gone := c.goneStarAge()
	if len(gone) != 1 || gone[0] != civ {
		t.Fatalf("gone star-age peoples %v", gone)
	}
	makes := c.civMakes(civ, rules)
	if !slices.Equal(makes, c.civMakes(civ, rules)) {
		t.Fatalf("its makes %v roll apart", makes)
	}
	for seed := int64(1); seed <= 20; seed++ {
		if d := c.rollDerelict(seed*7919, gone, rules); d.Civ != civ.ID || !slices.Contains(makes, d.Make) {
			t.Errorf("seed %d: %s in %s, the extinct people %s in %v", seed, d.Civ, d.Make, civ.ID, makes)
		}
	}
}

// driftNear puts derelict s's place dist east of (x, y).
func driftNear(c *Campaign, s *Ship, x, y, dist float64) *Location {
	place := c.Locations[s.LocationID]
	place.X, place.Y = x+dist, y
	return place
}

// A derelict adrift floats unseen until found, by the means a site is
// found: a scan in range, the scanner's watch as a ship of the player's
// passes, a quest's star charts. Sight on arrival does not find one. An
// unfound one is not on the map, not a destination and has no deck;
// found, its place is on the map and its deck is a row only while a ship
// of the player's is there.
func TestDerelictAdriftFoundLikeSites(t *testing.T) {
	useRepoData(t)
	fresh := func() (*Campaign, *Ship, *Ship) {
		c, err := GenerateCampaignOpts("Drift", 9, GenOptions{Size: "large"})
		if err != nil {
			t.Fatal(err)
		}
		if len(c.Derelicts()) == 0 {
			t.Fatal("seed 9 has no derelicts")
		}
		return c, c.Derelicts()[0], soleShip(c)
	}
	onMap := func(c *Campaign, id string) bool {
		return slices.ContainsFunc(c.MapLocations(), func(l *Location) bool { return l.ID == id })
	}
	scanRange := ScanRange(1)

	// Unfound: not on the map, no deck; sight does not find it.
	c, s, ship := fresh()
	sys := c.Systems()[0]
	placeShip(c, sys.ID)
	place := driftNear(c, s, sys.X, sys.Y, 2)
	c.SeeAround(sys)
	if c.DerelictFound(s) || onMap(c, place.ID) || c.Locations[s.ID] != nil {
		t.Fatal("an unfound derelict is on the map, or sight found it")
	}

	// A scan in range finds it, listed after the systems.
	found, ran := c.Scan(ship, 1)
	if !ran || len(found) == 0 || found[len(found)-1] != place || !c.DerelictFound(s) || !onMap(c, place.ID) {
		t.Fatalf("a scan in range did not find it (ran %v, %d found)", ran, len(found))
	}
	deck := c.Locations[s.ID]
	if deck == nil || deck.Boarding == nil || !deck.Boarding.Derelict || c.DeckShip(deck) != s {
		t.Fatalf("found, it has no deck: %+v", deck)
	}
	if c.DeckShown(deck) {
		t.Error("its deck is a row with no ship of the player's there")
	}
	placeShip(c, place.ID)
	if !c.DeckShown(deck) || !c.ShipAdrift(ship) || place.HasSite() {
		t.Error("at its place, its deck is no row, or the place reads as a site")
	}

	// Out of range, a scan does not.
	c, s, ship = fresh()
	placeShip(c, sys.ID)
	driftNear(c, s, sys.X, sys.Y, scanRange+5)
	c.Scan(ship, 1)
	if c.DerelictFound(s) {
		t.Error("a scan found a derelict out of range")
	}

	// The scanner's watch, as the day passes with the ship near it.
	c, s, _ = fresh()
	placeShip(c, sys.ID)
	place = driftNear(c, s, sys.X, sys.Y, 2)
	c.StarDate = c.FactionDay + 1
	c.StepFactions(nil)
	if c.DerelictFound(s) {
		t.Fatal("found by the scanner's watch with no scanner")
	}
	c.UnlockTech("ship_scanner_1")
	c.News = nil
	c.StarDate++
	c.StepFactions(nil)
	if !c.DerelictFound(s) || len(c.News) != 1 {
		t.Fatalf("the scanner's watch did not find it (found %v, news %v)", c.DerelictFound(s), c.News)
	}

	// A quest's star charts, among the systems they chart.
	c, s, _ = fresh()
	placeShip(c, sys.ID)
	var near *Location
	for _, l := range c.Systems() {
		if !l.Identified && (near == nil || math.Hypot(l.X-sys.X, l.Y-sys.Y) < math.Hypot(near.X-sys.X, near.Y-sys.Y)) {
			near = l
		}
	}
	place = driftNear(c, s, sys.X, sys.Y, 0.5*math.Hypot(near.X-sys.X, near.Y-sys.Y))
	charted := revealNear(c, 1)
	if !c.DerelictFound(s) || charted[len(charted)-1] != place {
		t.Fatalf("the charts did not show it (%d charted)", len(charted))
	}
}

// A rival ship lost to a hop on the daily step stays in the list adrift,
// with no owner and no fleet, and its faction flies one ship fewer.
func TestRivalLostToAHopIsLeftAdrift(t *testing.T) {
	c, d, f, _ := greyTestCampaign(t)
	c.setOut(d, f, c.Locations["ore"], c.Locations["b"], 1)
	f.ArriveDay = f.LaunchDay + history.StarDate(int(1/TravelCfg().RivalWrongPerDay)+1)
	id, greys := f.ID, len(c.ShipsOf("greyish"))
	c.FactionDay, c.StarDate = f.ArriveDay-1, f.ArriveDay
	c.StepFactions(nil)
	s := c.ShipByID(id)
	if s == nil || s.Owner != OwnerNone || s.Fleet != nil || s.Derelict == nil {
		t.Fatalf("the lost ship after the day: %+v", s)
	}
	if got := len(c.ShipsOf("greyish")); got != greys-1 {
		t.Errorf("the greys fly %d ships, want %d", got, greys-1)
	}
	if c.FleetByID(id) != nil || slices.ContainsFunc(c.Flights(), func(g *Fleet) bool { return g.ID == id }) {
		t.Error("the lost ship still flies")
	}
	if err := c.checkShips(); err != nil {
		t.Error(err)
	}
	// It is not one of the rolled: a new campaign's max does not count it.
	if c.DriftSeq != 0 {
		t.Errorf("DriftSeq %d", c.DriftSeq)
	}
}

// A derelict claimed is the player's: the same entry, no longer adrift
// (its Derelict part gone), where it was found; its deck location goes.
func TestDerelictAdriftClaimed(t *testing.T) {
	useRepoData(t)
	c, err := GenerateCampaignOpts("Drift", 9, GenOptions{Size: "large"})
	if err != nil {
		t.Fatal(err)
	}
	s := c.Derelicts()[0]
	place := s.LocationID
	if c.CanClaim(s) == "" {
		t.Error("an unfound derelict, with no deck, can be claimed")
	}
	c.FindDerelict(s)
	events := len(c.History.Events)
	if _, err := c.ClaimShip(s, "Patient Heron"); err != nil {
		t.Fatal(err)
	}
	// Its drive is dead: no FTL until one is built aboard (decision 22).
	if s.Owner != OwnerPlayer || s.Derelict != nil || s.LocationID != place || c.Locations[s.ID] != nil || s.Title != "Patient Heron" || !s.NeedsDrive {
		t.Errorf("claimed: %+v", s)
	}
	if c.DerelictAt(place) != nil || len(c.ShipsOf(OwnerPlayer)) != 2 || len(c.History.Events) != events {
		t.Error("the claim left a derelict, no second ship, or a faction's Legends line")
	}
	if err := c.checkShips(); err != nil {
		t.Error(err)
	}
}

// A save keeps the derelicts, found and unfound, visited (its deck built)
// and not, and a load checks them.
func TestDerelictAdriftSaveRoundTrip(t *testing.T) {
	useRepoData(t)
	c, err := GenerateCampaignOpts("Drift", 9, GenOptions{Size: "large"})
	if err != nil {
		t.Fatal(err)
	}
	ds := c.Derelicts()
	if len(ds) < 3 {
		t.Fatalf("seed 9 has %d derelicts", len(ds))
	}
	c.FindDerelict(ds[0])
	c.FindDerelict(ds[1])
	deck := c.Locations[ds[1].ID]
	deck.Boarding.Built, deck.Visited, deck.SaveFile = true, true, "ship_"+ds[1].ID+".json.gz"
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back Campaign
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if err := CheckLoadedCampaign(&back); err != nil {
		t.Fatal(err)
	}
	if back.Version != CampaignVersion {
		t.Errorf("version %d", back.Version)
	}
	got := back.Derelicts()
	if len(got) != len(ds) || back.DriftSeq != c.DriftSeq {
		t.Fatalf("%d derelicts back, %d saved", len(got), len(ds))
	}
	for i, s := range got {
		if !reflect.DeepEqual(s.Derelict, ds[i].Derelict) || s.LocationID != ds[i].LocationID {
			t.Errorf("%s: %+v, saved %+v", s.ID, s.Derelict, ds[i].Derelict)
		}
		if back.DerelictFound(s) != (i < 2) {
			t.Errorf("%s: found %v after a load", s.ID, back.DerelictFound(s))
		}
	}
	if d := back.Locations[got[1].ID]; d == nil || !d.Boarding.Built || !d.Boarding.Derelict || d.SaveFile == "" {
		t.Errorf("the visited deck after a load: %+v", d)
	}
	if back.Locations[got[2].ID] != nil {
		t.Error("an unfound derelict has a deck after a load")
	}
	// A broken entry is refused.
	got[2].Owner = "greyish"
	if err := back.checkShips(); err == nil {
		t.Error("a derelict with an owner passed the load's check")
	}
}
