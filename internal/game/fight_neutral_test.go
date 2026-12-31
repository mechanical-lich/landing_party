package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// Fighting a neutral ship (ship_combat_plan.md, "2b: added scope"): Contact
// says it turns them hostile, everyone knows at once, and Legends gives the
// fight as the cause.
func TestFightingANeutralShip(t *testing.T) {
	wm, sh := fightScene(t, 12, "scout", 0)
	c, e := wm.Campaign, wm.Campaign.Encounter
	syncFactionHostility(c)
	if c.Stance(e.Faction) != campaign.StanceNeutral || components.IsFactionHostile(e.Faction) {
		t.Fatal("not neutral to begin with")
	}
	p := newEncounterPopup(wm)
	p.update()
	if !strings.Contains(p.turns.Text, "hostile") {
		t.Errorf("the popup warns %q", p.turns.Text)
	}
	guest := placeEntity(t, sh.ms, "colonist", 0, 0, 0) // one of theirs on a loaded level
	guest.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction = e.Faction
	mustFight(t, wm)
	if !components.IsFactionHostile(e.Faction) || !components.IsHostileWorker(guest) {
		t.Error("the player's people do not know them for hostile until a load")
	}
	fight, landing := 0, 0
	for _, ev := range c.History.Events {
		switch ev.Type {
		case "faction_hostile_fight":
			fight++
		case "faction_hostile":
			landing++
		}
	}
	if fight != 1 || landing != 0 {
		t.Errorf("Legends: %d for the fight, %d for a landing", fight, landing)
	}
}

// No warning of turning them against a ship already hostile, nor one of the
// player's own group, which never turns: only that the ship may be lost
// (ship_lost.go). With Fight shut, no warning at all.
func TestNoWarningWhereNobodyTurns(t *testing.T) {
	warns := func(change func(wm *WorldManager, sh *playerShip, e *campaign.Encounter)) string {
		wm, sh := fightScene(t, 12, "scout", 0)
		change(wm, sh, wm.Campaign.Encounter)
		p := newEncounterPopup(wm)
		p.update()
		return p.turns.Text
	}
	for name, change := range map[string]func(wm *WorldManager, sh *playerShip, e *campaign.Encounter){
		"hostile": func(wm *WorldManager, _ *playerShip, e *campaign.Encounter) {
			wm.Campaign.SetStance(e.Faction, campaign.StanceHostile, nil)
		},
		"own group": func(wm *WorldManager, _ *playerShip, e *campaign.Encounter) {
			c := wm.Campaign
			if c.FactionOf(c.Player.Faction) == nil {
				c.FactionTable[c.Player.Faction] = &campaign.Faction{}
			}
			c.FactionOf(e.Faction).Group, c.FactionOf(c.Player.Faction).Group = 7, 7
			if c.Stance(e.Faction) != campaign.StanceNeutral {
				t.Error("not neutral in the player's group")
			}
		},
		"shut": func(_ *WorldManager, sh *playerShip, _ *campaign.Encounter) {
			sh.level().RemoveEntity(sh.guns()[0])
		},
	} {
		got := warns(change)
		if strings.Contains(got, "hostile") {
			t.Errorf("%s: warns of turning them: %q", name, got)
		}
		if shut := name == "shut"; shut != (got == "") {
			t.Errorf("%s: warns %q", name, got)
		}
	}
}
