package game

import (
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Finishing a ship (docs/brainstorm/ship_combat_plan.md, stage 3, piece 2;
// what is saved of it is internal/campaign, ship_wreck.go). A ship crippled
// in a fight lies beside the player's, to be boarded. The guns' panel offers
// to finish her: the guns are ordered to fire on her again, as on any ship
// (ship_guns.go), and may be held at any time until she breaks up. Then all
// aboard are dead, her hull is torn open in a dozen places more, and she is a
// wreck with no owner: boarded, claimed and mended by what is built for a
// ship taken and left.

// finishable reports rec the ship sh fought and crippled, still held beside
// her with a faction to answer for her: the one the guns may finish.
func (wm *WorldManager) finishable(sh *playerShip, rec *campaign.Ship) bool {
	return rec != nil && sh != nil && !wm.Campaign.Fight.On() && wm.heldBeside(sh) == rec.ID
}

// beingFinished reports ship id crippled, and guns ordered to finish her.
func beingFinished(c *campaign.Campaign, id string) bool {
	f := c.Fight
	if f == nil || f.EnemyID != id || f.Ended != campaign.FightCrippled {
		return false
	}
	s := c.ShipByID(f.ShipID)
	return s != nil && s.FireOn == id
}

// ourPeopleOn reports one of the player's people on a deck loaded as ms.
func ourPeopleOn(ms *MainState) bool {
	for _, e := range ms.level.Entities {
		if components.IsColonyWorker(e, ms.colonyName()) && !e.HasComponent(rlcomponents.Dead) {
			return true
		}
	}
	return false
}

// finishLines is the crippled ship's part of the guns' panel: what finishing
// her does, and how far she is from it once begun (every word DRAFT).
func (wm *WorldManager) finishLines(sh *playerShip, rec *campaign.Ship) []string {
	switch {
	case rec.Wreck:
		if rec.Lost {
			return []string{"The wreck of your own ship. Beam people over with metal and fuel: whoever takes her helm has her again."} // DRAFT
		}
		return []string{"She is a wreck. Beam people over with metal and fuel: whoever takes her helm makes her yours."} // DRAFT
	case !wm.finishable(sh, rec):
		return nil
	}
	out := []string{"She is crippled. Board her, or finish her: the guns go on until she breaks up, all aboard die, and her wreck stays here."} // DRAFT
	if rec.HullPast > 0 {
		out = append(out, fmt.Sprintf("She is coming apart: %d of %d.", rec.HullPast, fightCfg().FinishHull)) // DRAFT
	}
	return out
}

// breakUp is the end of ship rec, her deck loc loaded as ms, under sh's guns.
func (wm *WorldManager) breakUp(sh *playerShip, rec *campaign.Ship, loc *campaign.Location, ms *MainState) {
	was := loc.Name
	wm.holdFire(sh, "")
	killAllAboard(ms)
	rec.Holes += tearHull(ms.level, breakSource(wm.Campaign.Seed, rec), fightCfg().WreckHoles)
	ms.deckAir.update(ms.level, nil, 0)
	if err := wm.Campaign.BreakUp(rec); err != nil {
		log.Printf("[fight] %s: %v", rec.ID, err) // never expected: she is held here
		return
	}
	wm.report(sh, "Alert", fmt.Sprintf("The %s breaks up. Nobody aboard is left alive. Her wreck lies beside you: board her, search her, or take her helm and mend her.", was), true) // DRAFT
}

// killAllAboard kills everyone on the deck loaded as ms, her crew and whoever
// is held there or asleep in a pod, and clears the dead at once, as the
// deck's own step would: nobody of the player's is there to see it.
func killAllAboard(ms *MainState) {
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if e == nil {
				continue
			}
			if p := components.StasisPodOf(e); p != nil {
				p.Sleeper = nil
			}
			if e.HasComponent(rlcomponents.Dead) || e.HasComponent(rlcomponents.Inanimate) || !e.HasComponent(rlcomponents.Health) {
				continue
			}
			k := components.KinOf(e)
			if components.IsPerson(e) || k != nil && k.Morph != structureMorph || components.PrisonerOf(e) != nil {
				e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health = 0
				e.AddComponent(&rlcomponents.DeadComponent{})
			}
		}
	}
	ms.cleanUpSystem.Update(ms.level)
}

// tearHull opens n tiles of the hull on lvl, a hole here and a hole there as
// hits open them, each beside deck that can be walked to from the helm once
// the rubble is dug out, so that all can be patched. What stands where a hole
// is torn from is wrecked or scorched as by a hit, but never a store, as what
// her hold has left is in it, nor a pod with someone asleep. It returns how many it opened.
func tearHull(lvl *world.Level, rng *rand.Rand, n int) int {
	cfg := gunsCfg()
	deck := patchableFrom(lvl, hullDeck(lvl))
	if len(deck) == 0 {
		return 0
	}
	opened := 0
	for tries := 0; opened < n && tries < 10*n; tries++ {
		at := deck[rng.Intn(len(deck))]
		opened += len(openHull(lvl, deck, at, min(1+rng.Intn(max(cfg.HoleTiles, 1)), n-opened), rng))
		spared := false
		for _, e := range entitiesOn(lvl, at) {
			p := components.StasisPodOf(e)
			spared = spared || e.HasComponent(components.Storage) || p != nil && p.Sleeper != nil
		}
		if !spared {
			damageTile(lvl, at, rng, cfg)
		}
	}
	return opened
}

// patchableFrom is the tiles of deck that can be walked to from the helm on
// lvl, through rubble too; all of deck with no helm.
func patchableFrom(lvl *world.Level, deck [][3]int) [][3]int {
	helms := helmsOn(lvl)
	if len(helms) == 0 {
		return deck
	}
	x, y, z, _ := entityXYZ(helms[0])
	can := workerai.Walkable(lvl, x, y, z, func(x, y, z int) bool { return rubbleAt(lvl, x, y, z) })
	var out [][3]int
	for _, t := range deck {
		if can[t] {
			out = append(out, t)
		}
	}
	return out
}

// rubbleAt reports rubble on lvl, which can be dug out.
func rubbleAt(lvl *world.Level, x, y, z int) bool {
	t := lvl.GetTilePtr(x, y, z)
	return t != nil && !t.Middle.IsEmpty() && world.TileDefinitions[t.Middle.Type].Name == "rubble_pile"
}

// breakSource is the source of rec's breaking up, so a reload rolls the same.
func breakSource(seed int64, rec *campaign.Ship) *rand.Rand {
	h := fnv.New64a()
	fmt.Fprintf(h, "breakup:%d:%s:%d", seed, rec.ID, rec.Hits)
	return rand.New(rand.NewSource(int64(h.Sum64())))
}
