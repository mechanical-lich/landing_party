package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The beam lance and the torpedo tube, armour by make, and the suits of a
// holed warship's crew (ship_combat_plan.md, stage 1, piece 3b).

// onlyGun is a fight against vessel in which the one gun aboard is of kind,
// munitions aboard and the other ship silent.
func onlyGun(t *testing.T, vessel, kind string, munitions int) (*WorldManager, *playerShip) {
	t.Helper()
	wm, sh := fightScene(t, 12, vessel, 0)
	g := sh.guns()[0]
	at := placeOf(g)
	sh.level().RemoveEntity(g)
	addAt(sh.level(), kind, at)
	if n := sh.munitions(); n > munitions {
		takeMunitions(sh, n-munitions)
	}
	mustFight(t, wm)
	for i := range wm.Campaign.Fight.Load {
		wm.Campaign.Fight.Load[i] = -1e9
	}
	return wm, sh
}

// The lance fires on power alone; the tube takes three munitions a shot,
// waits for want of the third, and goes on when there is more.
func TestWhatAShotTakes(t *testing.T) {
	wm, sh := onlyGun(t, "transport", "beam_lance", 0)
	shipTicks(wm, 1200)
	her, _ := enemyOf(wm)
	if her.Hits == 0 || sh.gunsDry {
		t.Errorf("the lance with nothing in the hold: %d hits, dry %v", her.Hits, sh.gunsDry)
	}

	wm, sh = onlyGun(t, "transport", "torpedo_tube", 5)
	shipTicks(wm, 800)
	her, _ = enemyOf(wm)
	if her.Hits != 1 {
		t.Errorf("a tube loaded as the fight begins: %d hits", her.Hits)
	}
	wm.holdFire(sh, "")
	if why := wm.orderFire(sh); why != "" {
		t.Fatal(why)
	}
	shipTicks(wm, 300)
	if her.Hits != 1 {
		t.Error("holding fire loads the tube again")
	}
	shipTicks(wm, 1200)
	if her.Hits != 1 || sh.munitions() != 2 || !sh.gunsDry {
		t.Errorf("the tube with five: %d hits, %d left, dry %v", her.Hits, sh.munitions(), sh.gunsDry)
	}
	if st := wm.gunStates(sh)[0].State; st != "no munitions" {
		t.Errorf("the panel says %q", st)
	}
	sh.addToHold("munitions", 3)
	shipTicks(wm, 1500)
	if her.Hits < 2 {
		t.Error("the tube does not go on with more munitions")
	}
}

// Fight is open with a lance and an empty hold, shut with a tube and two
// munitions.
func TestFightNeedsWhatTheGunTakes(t *testing.T) {
	for kind, open := range map[string]bool{"beam_lance": true, "torpedo_tube": false} {
		wm, sh := fightScene(t, 12, "scout", 0)
		g := sh.guns()[0]
		at := placeOf(g)
		sh.level().RemoveEntity(g)
		addAt(sh.level(), kind, at)
		takeMunitions(sh, sh.munitions()-2)
		if why := wm.fightOffer(wm.Campaign.Encounter).why; (why == "") != open {
			t.Errorf("%s with two munitions: %q", kind, why)
		}
	}
}

// A Gunner's posts are all three guns, and the console works them together.
func TestEveryKindOfGunIsAPost(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	x, y, _ := ship.HullCenter()
	placeEntity(t, sh.ms, "beam_lance", x-2, y+3, ship.HullDeck)
	mustFight(t, wm)
	shipTicks(wm, 700)
	shares := sh.gunShares()
	for _, g := range sh.guns() {
		if shares[placeOf(g)] != 1 {
			t.Errorf("nobody works the %s", g.Blueprint)
		}
	}
	var names []string
	for _, st := range wm.gunStates(sh) {
		names = append(names, st.Name)
	}
	slices.Sort(names)
	if strings.Join(names, ", ") != "Autocannon, Beam Lance" {
		t.Errorf("one of each kind is numbered: %v", names)
	}
}

// Armour takes a quarter off every hit but a torpedo's, on both sides, and
// only in a fight.
func TestArmourByMake(t *testing.T) {
	kinds := gunsCfg().Kinds
	for _, c := range []struct {
		vessel, kind string
		fight        bool
		want         int
	}{
		{"military", "autocannon", true, 6}, {"military", "beam_lance", true, 3}, {"military", "torpedo_tube", true, 30},
		{"transport", "autocannon", true, 8}, {"military", "autocannon", false, 8},
	} {
		wm, sh := quietFight(t, c.vessel)
		wm.holdFire(sh, "")
		her, ms := enemyOf(wm)
		if !c.fight {
			wm.Campaign.Fight.Ended = campaign.FightTheyLeft
		}
		wm.strike(her, ms, kinds[c.kind], "")
		if her.HullLost != c.want {
			t.Errorf("%s on a %s, in a fight %v: %d off, want %d", c.kind, c.vessel, c.fight, her.HullLost, c.want)
		}
	}
	_, sh := quietFight(t, "scout")
	for mk, want := range map[string]int{"military": 6, "warship": 6, "colony": 8, "": 8} {
		sh.rec.Make, sh.rec.HullLost = mk, 0
		sh.ms.wm.strikeOurs(sh, 8, nil)
		if sh.rec.HullLost != want {
			t.Errorf("a hit on a %q takes %d, want %d", mk, sh.rec.HullLost, want)
		}
	}
}

// Every torpedo opens the hull where there is one to open.
func TestTorpedoesOpenTheHull(t *testing.T) {
	wm, sh := quietFight(t, "transport")
	wm.holdFire(sh, "")
	her, ms := enemyOf(wm)
	for i := 0; i < 3; i++ {
		if n := wm.strike(her, ms, gunsCfg().Kinds["torpedo_tube"], ""); n == 0 {
			t.Errorf("torpedo %d opened nothing", i+1)
		}
	}
}

// A warship's crew change into space suits as her hull is first opened, and
// their armour is left in a locker aboard; a freighter's crew, in outfits
// already, do not.
func TestWarshipsCrewSuitUpWhenHoled(t *testing.T) {
	for _, vessel := range []string{"military", "transport"} {
		wm, sh := fightScene(t, 12, vessel, 0)
		mustFight(t, wm)
		wm.holdFire(sh, "")
		her, ms := enemyOf(wm)
		loc := wm.Campaign.Locations[her.ID]
		armour := func() (worn int) {
			crew, _ := deckCrew(wm.Campaign, loc, ms)
			for _, e := range crew {
				if it := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Torso; it != nil && it.Blueprint == "marine_torso" {
					worn++
				}
			}
			return worn
		}
		suited := func() (n int) {
			crew, _ := deckCrew(wm.Campaign, loc, ms)
			for _, e := range crew {
				if components.WornSuit(e) != nil && workerai.AirProtected(e) {
					n++
				}
			}
			return n
		}
		if wm.dressHoledCrew(loc, ms) || suited() != 0 {
			t.Errorf("%s: suited with a whole hull", vessel)
		}
		had := armour()
		her.Holes = 1
		changed := wm.dressHoledCrew(loc, ms)
		crew, _ := deckCrew(wm.Campaign, loc, ms)
		if vessel == "transport" {
			if changed || suited() != 0 {
				t.Error("a freighter's crew changed into space suits")
			}
			continue
		}
		if had == 0 || !changed || suited() != len(crew) || armour() != 0 {
			t.Errorf("changed %v: %d of %d suited, %d of %d still in armour", changed, suited(), len(crew), armour(), had)
		}
		found := false
		for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
			for _, e := range list {
				if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
					found = found || slices.ContainsFunc(sc.Items, func(it *ecs.Entity) bool { return it.Blueprint == "marine_torso" })
				}
				found = found || e.Blueprint == "marine_torso"
			}
		}
		if !found {
			t.Error("their armour is not aboard")
		}
		if wm.dressHoledCrew(loc, ms) {
			t.Error("they change twice")
		}
	}
}
