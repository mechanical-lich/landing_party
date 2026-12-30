package game

import (
	"fmt"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

const (
	landingFever = "landing_fever"
	sporeLung    = "spore_lung"
)

// certain gives the test sickness data whose chances of catching are certain
// (or none at all). The air's is a day's chance spread over the day's turns:
// only 1 is certain, and on the first turn; 0.999999 a day is 0.8% a turn,
// caught whenever the person's own ID has it. The data's file may not say 1.
func certain(t *testing.T, on bool) {
	t.Helper()
	d := *sickness.Get()
	p := 0.0
	if on {
		p = 1
	}
	d.AirChance, d.Near.Chance = p, p
	d.Bursts = map[string]sickness.Source{"spore_pod": {Kind: sporeLung, Chance: p}}
	t.Cleanup(sickness.Set(&d))
}

// turnsOf gives e n turns of its wounds and sicknesses, the level's clock with
// them; each is done before a turn.
func turnsOf(lvl *world.Level, n int, each func(), es ...*ecs.Entity) {
	for i := 0; i < n; i++ {
		lvl.Tick += 10
		if each != nil {
			each()
		}
		for _, e := range es {
			workerai.TickWounds(lvl, e)
		}
	}
}

func has(e *ecs.Entity, kind string) bool {
	for _, c := range sickOf(e) {
		if c.Kind == kind {
			return true
		}
	}
	return false
}

func caught(e *ecs.Entity) int {
	if sc := components.SicknessOf(e); sc != nil {
		return len(sc.Caught)
	}
	return 0
}

func put(lvl *world.Level, e *ecs.Entity, x, y, z int) { lvl.PlaceEntity(x, y, z, e) }

// dressed puts the whole enviro outfit on e.
func dressed(t *testing.T, e *ecs.Entity) {
	t.Helper()
	for _, bp := range []string{"enviro_helmet", "enviro_suit", "enviro_legs", "enviro_boots"} {
		bagOf(e).Equip(makeItem(t, bp))
	}
	if !workerai.ResistsVacuum(e) {
		t.Fatal("not the whole outfit")
	}
}

// sickAir gives lvl's air a sickness, as a sick world's level has.
func sickAir(lvl *world.Level, kind string) {
	lvl.Sick = &world.SickAir{Kind: kind, Site: "x", Place: "Kestrel"}
}

// The air: the unsuited catch it, shown half a day later; three pieces are not
// enough, the whole outfit is; who has had it, and a child, never do.
func TestSickAirCatches(t *testing.T) {
	certain(t, true)
	_, lvl, crew := sickShip(t, 10)
	sickAir(lvl, landingFever)
	bare, three, suited, had, child := crew[0], crew[1], crew[2], crew[3], crew[4]
	dressed(t, suited)
	dressed(t, three)
	bagOf(three).Unequip(rlcomponents.HeadSlot)
	sickness.Of(had).Had = []string{landingFever}
	child.Blueprint = "youngster"
	half := wounds.Get().TurnsPerDay / 2
	turnsOf(lvl, half-1, nil, crew[:5]...)
	if caught(bare) != 1 || caught(three) != 1 || has(bare, landingFever) || workerai.Sick(bare) {
		t.Fatalf("before half a day: %+v, %+v", components.SicknessOf(bare), components.SicknessOf(three))
	}
	turnsOf(lvl, 400, nil, crew[:5]...)
	if !has(bare, landingFever) || !has(three, landingFever) {
		t.Fatal("no fever after half a day")
	}
	if c := sickOf(bare)[0]; c.Severity != "minor" || c.Cause != "Kestrel" {
		t.Errorf("begins %+v", c)
	}
	for name, e := range map[string]*ecs.Entity{"the suited": suited, "one who has had it": had, "a child": child} {
		if caught(e) != 0 || workerai.Sick(e) {
			t.Errorf("%s caught it", name)
		}
	}
}

// A day in uniform on a sick world is the data's chance, over many people. The
// rolls are by who and when, so a fixed ID rolls the same every run.
func TestSickAirChanceADay(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	sickAir(lvl, sporeLung)
	e, n := crew[0], 0
	const people = 1500
	e.RemoveComponent(components.StableID)
	e.AddComponent(&components.StableIDComponent{ID: "a day on a sick world"})
	for i := 0; i < people; i++ {
		e.RemoveComponent(components.Sickness)
		lvl.Tick = uint64(i) * 1_000_003
		for turn := 0; turn < wounds.Get().TurnsPerDay && !workerai.Sick(e) && caught(e) == 0; turn++ {
			lvl.Tick += 10
			workerai.TickWounds(lvl, e)
		}
		if workerai.Sick(e) || caught(e) > 0 {
			n++
		}
	}
	p := float64(n) / people
	t.Logf("%.3f of days", p)
	if p < 0.075 || p > 0.125 {
		t.Errorf("%.3f of days, want %.2f", p, sickness.Get().AirChance)
	}
}

// Passing it on: an hour of the day within two tiles, in the open. Not under
// the hour, not further off, not through a wall, not to or from the suited,
// not before it shows, and not a sickness that does not pass on.
func TestLandingFeverPassesNearby(t *testing.T) {
	for _, tc := range []struct {
		name  string
		turns int
		dx    int
		set   func(t *testing.T, lvl *world.Level, from, to *ecs.Entity, x, y, z int)
		want  bool
	}{
		{"an hour at two tiles", 80, 2, nil, true},
		{"under the hour", 70, 2, nil, false},
		{"three tiles", 200, 3, nil, false},
		{"a wall between", 200, 2, func(t *testing.T, lvl *world.Level, _, _ *ecs.Entity, x, y, z int) {
			lvl.PaintTile(x+1, y, z, "hull_wall", 0)
		}, false},
		{"suited", 200, 1, func(t *testing.T, _ *world.Level, _, to *ecs.Entity, _, _, _ int) { dressed(t, to) }, false},
		{"from the suited", 200, 1, func(t *testing.T, _ *world.Level, from, _ *ecs.Entity, _, _, _ int) { dressed(t, from) }, false},
		{"not showing", 200, 1, func(t *testing.T, _ *world.Level, from, _ *ecs.Entity, _, _, _ int) {
			sc := sickness.Of(from)
			sc.List = nil
			sickness.Catch(sc, components.Caught{Kind: landingFever})
		}, false},
		{"Spore lung", 200, 1, func(t *testing.T, _ *world.Level, from, _ *ecs.Entity, _, _, _ int) {
			sickness.Of(from).List = nil
			makeSick(from, sporeLung, "serious")
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			certain(t, true)
			wm, lvl, crew := sickShip(t, 10)
			from, to := crew[0], crew[1]
			makeSick(from, landingFever, "minor")
			x, y, z := openRow(t, wm, lvl)
			hold := func() { put(lvl, from, x, y, z); put(lvl, to, x+tc.dx, y, z) }
			hold()
			if tc.set != nil {
				tc.set(t, lvl, from, to, x, y, z)
			}
			turnsOf(lvl, tc.turns, nil, from, to)
			if got := caught(to) > 0 || workerai.Sick(to); got != tc.want {
				t.Fatalf("caught %v, want %v (%+v)", got, tc.want, components.SicknessOf(to))
			}
			if tc.want {
				if c := components.SicknessOf(to).Caught[0]; c.By != components.CaughtFromPerson || c.Cause != "from "+colonistName(from) {
					t.Errorf("caught %+v", c)
				}
			}
		})
	}
}

// openRow is the first of four open floor tiles in a row aboard.
func openRow(t *testing.T, wm *WorldManager, lvl *world.Level) (int, int, int) {
	t.Helper()
	cx, cy, cz := soleShip(wm).hull().Center()
	for r := 0; r < 40; r++ {
		for y := cy - r; y <= cy+r; y++ {
			for x := cx - r; x <= cx+r; x++ {
				ok := true
				for i := 0; i < 4 && ok; i++ {
					tile := lvl.GetTilePtr(x+i, y, cz)
					ok = tile != nil && !tile.Floor.IsEmpty() && tile.Middle.IsEmpty() && lvl.GetSolidEntityAt(x+i, y, cz) == nil
				}
				if ok {
					return x, y, cz
				}
			}
		}
	}
	t.Fatal("no open row aboard")
	return 0, 0, 0
}

// One chance a day, however long they stay near and however many are sick.
func TestLandingFeverOneChanceADay(t *testing.T) {
	certain(t, false)
	wm, lvl, crew := sickShip(t, 1)
	makeSick(crew[0], landingFever, "minor")
	makeSick(crew[2], landingFever, "minor")
	x, y, z := openRow(t, wm, lvl)
	put(lvl, crew[0], x, y, z)
	put(lvl, crew[1], x+1, y, z)
	put(lvl, crew[2], x+2, y, z)
	turnsOf(lvl, 74, nil, crew[:3]...)
	if got := components.SicknessOf(crew[1]).Near; got != 74 {
		t.Fatalf("%d turns counted beside two of them, want 74", got)
	}
	turnsOf(lvl, 6, nil, crew[:3]...) // the hour's roll, lost
	certain(t, true)
	turnsOf(lvl, 200, nil, crew[:3]...)
	if caught(crew[1]) != 0 {
		t.Fatal("a second chance the same day")
	}
	wm.Campaign.StarDate++
	turnsOf(lvl, 80, nil, crew[:3]...)
	if caught(crew[1]) != 1 {
		t.Fatalf("no chance the next day: %+v", components.SicknessOf(crew[1]))
	}
}

// A spore pod's hit can give Spore lung, to whoever the air could.
func TestSporePodSickens(t *testing.T) {
	certain(t, true)
	_, lvl, crew := sickShip(t, 10)
	pod, other := makeItem(t, "spore_pod"), makeItem(t, "sentry_turret")
	dressed(t, crew[1])
	for _, e := range crew[:2] {
		workerai.Burst(lvl, pod, e)
	}
	workerai.Burst(lvl, other, crew[2])
	turnsOf(lvl, 1, nil, crew[:3]...)
	if !has(crew[0], sporeLung) || workerai.Sick(crew[1]) || workerai.Sick(crew[2]) {
		t.Fatalf("sick: %v %v %v", sickOf(crew[0]), sickOf(crew[1]), sickOf(crew[2]))
	}
	if c := sickOf(crew[0])[0]; c.Cause != "a spore pod" {
		t.Errorf("from %q", c.Cause)
	}
}

// The first case on a world is told as the first, goes into the Legends and
// names the world's sickness on the Star Map; the next is not.
func TestFirstCaseNamesTheWorld(t *testing.T) {
	certain(t, true)
	wm, lvl, crew := sickShip(t, 10)
	c := wm.Campaign
	loc := sickWorld(t, c)
	lvl.Sick = &world.SickAir{Kind: c.AirSickness(loc), Site: loc.ID, Place: loc.Name}
	name := sickness.Name(lvl.Sick.Kind)
	if got := airLine(c, loc); got != "Air: carries a sickness. Enviro gear advised." {
		t.Fatalf("the scan: %q", got)
	}
	turnsOf(lvl, wounds.Get().TurnsPerDay, nil, crew[0])
	turnsOf(lvl, wounds.Get().TurnsPerDay, nil, crew[1])
	if got := airLine(c, loc); got != "Air: carries "+name+". Enviro gear advised." {
		t.Errorf("after the first case: %q", got)
	}
	for _, want := range []string{
		fmt.Sprintf("%s has %s, the first on %s.", colonistName(crew[0]), name, loc.Name),
		fmt.Sprintf("%s has %s from the air of %s.", colonistName(crew[1]), name, loc.Name),
	} {
		if !newsHas(want) {
			t.Errorf("no %q", want)
		}
	}
	if airLine(c, c.Locations[c.StartID]) != "" {
		t.Error("the first landing has a line")
	}
}

// sickWorld is the first of c's sick worlds by ID.
func sickWorld(t *testing.T, c *campaign.Campaign) *campaign.Location {
	t.Helper()
	for _, l := range c.Systems() {
		if c.AirSickness(l) != "" {
			return l
		}
	}
	t.Fatal("no sick world in the galaxy")
	return nil
}

// Beaming down to a sick world marks its level and warns of anyone without the
// full outfit; beaming up warns of a catching case, and still takes them.
func TestBeamWarnings(t *testing.T) {
	wm, crew := beamRun(t, 2)
	c := wm.Campaign
	if wm.Current().level.Sick != nil {
		t.Fatal("the first landing is sick")
	}
	loc := c.Locations[c.StartID]
	wm.Current().level.Sick = &world.SickAir{Kind: landingFever, Site: loc.ID, Place: loc.Name}
	if err := wm.BeamDown(crew[0]); err != nil {
		t.Fatal(err)
	}
	if got := airWarning(wm.Current().level, crew[0]); got != "" {
		t.Errorf("in the outfit: %q", got)
	}
	wm.beamBare = true
	if err := wm.BeamDown(crew[1]); err != nil {
		t.Fatal(err)
	}
	if got := airWarning(wm.Current().level, crew[1]); got != "Down without the full enviro outfit: the air here carries a sickness." {
		t.Errorf("in uniform: %q", got)
	}
	if got := catchingWarning(crew[1]); got != "" {
		t.Errorf("well: %q", got)
	}
	makeSick(crew[1], sporeLung, "minor")
	if got := catchingWarning(crew[1]); got != "" {
		t.Errorf("Spore lung: %q", got)
	}
	makeSick(crew[1], landingFever, "minor")
	if got, want := catchingWarning(crew[1]), colonistName(crew[1])+" has Landing fever. It passes to people nearby."; got != want {
		t.Errorf("%q, want %q", got, want)
	}
	if err := wm.BeamUp(crew[1]); err != nil {
		t.Errorf("Beam Up refused: %v", err)
	}
}

// What is caught and not showing, and the hour under way, come through a save.
func TestCaughtSicknessSaveRoundTrip(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	sc := sickness.Of(crew[0])
	sickness.Catch(sc, components.Caught{Kind: landingFever, By: components.CaughtFromAir, Cause: "Kestrel", Site: "x"})
	sc.Near, sc.NearDay = 40, 3
	back := personNamed(t, saveLoadLevel(t, lvl, nil), colonistName(crew[0]))
	got := components.SicknessOf(back)
	if got == nil || len(got.Caught) != 1 || got.Caught[0] != sc.Caught[0] || got.Near != 40 || got.NearDay != 3 {
		t.Fatalf("loaded %+v, want %+v", got, sc)
	}
}

// The worlds the soaks play on (seeds 1 to 10): the start system, where all but
// two of them run, is never sick; and an observer run's people, who may go
// anywhere, have no life and catch nothing. The greyish soak's ore world can
// be: its one colonist goes down in the whole outfit.
func TestSoakSitesAndSickness(t *testing.T) {
	for seed := int64(1); seed <= 10; seed++ {
		for _, opts := range []campaign.GenOptions{{}, {Factions: 2, Observer: true}, {Factions: 3}} {
			c, err := campaign.GenerateCampaignOpts("Soak", seed, opts)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.AirSickness(c.Locations[c.StartID]); got != "" {
				t.Errorf("seed %d: the start system has %s", seed, got)
			}
			if opts.Observer || opts.Factions > 0 {
				continue
			}
			var loc *campaign.Location
			for _, l := range c.Locations { // greySoakOne's choice
				if l.ID == c.StartID || !c.FactionSiteOK(l, false) || !hasTag(l.CapacityTags(), "ore") {
					continue
				}
				if loc == nil || c.FuelCost(runShip(c), l.ID) < c.FuelCost(runShip(c), loc.ID) || c.FuelCost(runShip(c), l.ID) == c.FuelCost(runShip(c), loc.ID) && l.ID < loc.ID {
					loc = l
				}
			}
			t.Logf("greyish soak, seed %d: %s, %s, air %q", seed, loc.ID, loc.MapID, c.AirSickness(loc))
		}
	}
}
