package game

import (
	"fmt"
	"image/color"
	"log"
	"maps"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// A run that goes on with no ship (docs/brainstorm/ship_combat_plan.md,
// "The build of stage 3", piece 1; multiple_ships_plan.md, decisions 4 and
// 7): a human or grey run whose last ship is lost is its colonies, until one
// of them builds a ship. The dashboard, the Star Map and the crew list are
// then the colonies'; nothing of a ship's is offered.
//
// It is not shiplessRun, a run that never has a ship (a hive, autonz or
// observer run), where several places also mean nobody is there to play.

// noShipLeft reports a run that flies ships and has none now.
func (wm *WorldManager) noShipLeft() bool {
	return wm != nil && wm.Campaign != nil && len(wm.ships) == 0 && !shiplessRun()
}

// noShipLine is why anything a ship does is not offered with none left.
const noShipLine = "There is no ship." // DRAFT

// noShipHelp is the Star Map's line for a run with no ship left.
const noShipHelp = "No ship: select a world your people are on and View it. A shipyard there can build one." // DRAFT

// lastColony is the world To Site opens with no ship left: the one the
// player was last on while their people are there, else the first of the
// colonies; "" with none.
func (wm *WorldManager) lastColony() string {
	if loc := wm.Campaign.Locations[wm.lastPlace]; loc.HasSite() && wm.staffedWorld(loc.ID) {
		return loc.ID
	}
	if rows := wm.colonies(); len(rows) > 0 {
		return rows[0].ID
	}
	return ""
}

// site is the world the dashboard's site panels are about: the one the ship
// in view is in orbit of, or with no ship left the last colony (nil when it
// is not loaded).
func (wm *WorldManager) site() *MainState {
	if wm.noShipLeft() {
		return wm.loaded[wm.lastColony()]
	}
	return wm.Current()
}

// drawColonies is the Star Map's column where the ship's crew and controls
// stand, with no ship left: the player's worlds and how many are on each.
func (p *starMapPanel) drawColonies(screen *ebiten.Image, x, y int) {
	mlge_text.Draw(screen, "Your colonies", 14, x, y, color.RGBA{160, 185, 215, 255}) // DRAFT
	rows := p.wm.colonies()
	for i, r := range rows {
		if i >= 7 {
			break // the room above the foot of the screen; the Colonies tab has all
		}
		mlge_text.Draw(screen, colonyLabel(r), 13, x, y+24+i*20, dashBodyColor)
	}
	if len(rows) == 0 {
		mlge_text.Draw(screen, "Nobody on any world.", 13, x, y+24, dashBodyColor) // DRAFT
	}
}

// colonyRows is the crew list with no ship left: everyone on every colony,
// in the colonies' order, the workers of each and then the young; a frozen
// colony one row with its headcount; the prisoners last. It keeps p.levels,
// the levels the medkits are counted on.
func (p *crewPanel) colonyRows() []string {
	var labels, heldLabels []string
	var held []crewMember
	for _, r := range p.wm.colonies() {
		ms := p.wm.loaded[r.ID]
		if ms == nil || ms.level == nil {
			sum := fmt.Sprintf("%d crew", r.Headcount) // DRAFT
			p.crew = append(p.crew, crewMember{site: r.Name, summary: sum})
			labels = append(labels, r.Name+"  · "+sum)
			continue
		}
		p.levels = append(p.levels, ms.level)
		var young []*ecs.Entity
		for _, e := range ms.level.Entities {
			switch {
			case components.IsColonyWorker(e, ms.colonyName()):
				p.crew = append(p.crew, crewMember{ent: e, site: r.Name})
				labels = append(labels, entityDisplayName(e)+woundTag(e)+underfedTag(e)+crewLifeTag(e)+"  · "+r.Name)
			case components.LifeOf(e) != nil && !e.HasComponent(components.Worker) && !e.HasComponent(rlcomponents.Dead) && components.PrisonerOf(e) == nil:
				young = append(young, e)
			}
		}
		for _, e := range young {
			p.crew = append(p.crew, crewMember{ent: e, site: r.Name})
			labels = append(labels, colonistName(e)+crewLifeTag(e)+"  · "+r.Name)
		}
		for _, e := range prisonersOn(ms.level) {
			held = append(held, crewMember{ent: e, site: r.Name, prisoner: true})
			heldLabels = append(heldLabels, colonistName(e)+prisonerTag(p.wm, ms.level, e)+"  · "+r.Name)
		}
	}
	p.crew = append(p.crew, held...)
	return append(labels, heldLabels...)
}

// checkRunOver ends the run in defeat, once, when nobody of the player's is
// left who is awake or can be woken (runOver). It reports whether it did;
// the state on screen takes the end screen (takeEnd).
func (wm *WorldManager) checkRunOver() bool {
	if !wm.runOver() {
		return false
	}
	wm.Campaign.Lost = true
	message.PostMessage("Mission", "All colonists are lost. The expedition ends here.")
	line := "No colonists remained to carry on."
	if l := wm.wreckLine(); l != "" {
		line += "\n" + l // decision 5: they alone do not keep it going
	}
	wm.end = NewCampaignEndState(line)
	return true
}

// runOver reports that nobody of the player's is awake anywhere and no ship
// of theirs has a sleeper who can be woken (ship_combat_plan.md, decision 5
// of stage 3). A ship that is no longer the player's is not asked: sleepers
// in a wreck alone do not keep a run going, nor do sleepers found on a
// world, whom somebody has to be there to open the pod of.
func (wm *WorldManager) runOver() bool {
	c := wm.Campaign
	switch {
	case c == nil || c.Lost || wm.TotalColonists() > 0:
		return false
	case c.Observer && c.Expedition() != nil:
		return false // an observer run's colonists are the expedition fleet's
	case c.SpreadRun():
		return false // a spreading race ends by its presences (checkSpreadEnd)
	}
	for _, sh := range wm.ships {
		if wm.anyoneToWake(sh) {
			return false
		}
	}
	return true
}

// anyoneToWake reports a grown sleeper aboard sh who can be woken, now or
// once their room, closed up again, has refilled. Asked with nobody awake:
// a hole left open then stays open.
func (wm *WorldManager) anyoneToWake(sh *playerShip) bool {
	for _, pod := range sh.pods() {
		p := components.StasisPodOf(pod).Sleeper
		if p == nil || p.Life.Born != 0 && lives.StageOf(&p.Life, stasisNow()) != lives.StageAdult {
			continue
		}
		switch wm.wakeReason(pod) {
		case "":
			return true
		case noAirPod:
			if x, y, z, ok := entityXYZ(pod); ok && sh.airState(x, y, z) == airRefilling {
				return true
			}
		}
	}
	return false
}

// rewardColony pays quest q's reward in a run with no ship left, to the
// colony it was met at (the level s; the last colony when it is not known):
// into its storage, what does not fit laid on the ground at its middle. The
// star charts are of the systems near that world.
func (wm *WorldManager) rewardColony(q *campaign.Quest, s *MainState) {
	if s == nil || s.level == nil {
		s = wm.site()
	}
	if s == nil || s.level == nil {
		log.Printf("[quest] %s: no colony to pay", q.ID)
		return
	}
	over := map[string]int{}
	pay := func(bp string, n int) {
		if n <= 0 {
			return
		}
		in, _ := addToSite(s.level, s.colonyName(), bp, n)
		if in < n {
			over[bp] = n - in
		}
	}
	pay("fuel", q.Reward.Fuel)
	for _, bp := range slices.Sorted(maps.Keys(q.Reward.Resources)) {
		pay(bp, q.Reward.Resources[bp])
	}
	loc := wm.Campaign.Locations[s.locationID]
	if len(over) > 0 {
		x, y, z := s.camera.X, s.camera.Y, s.camera.Z
		if st := s.MainSettlement; st != nil {
			x, y, z = st.CenterX, st.CenterY, st.CenterZ
		}
		x, y, z = freeLandingTile(s.level, x, y, z)
		workerai.DropDelivered(s.level, over, x, y, z)
		message.PostMessage("Mission", fmt.Sprintf("There is no room in store at %s: the rest of the reward is on the ground.", wm.locationLabel(s.locationID))) // DRAFT
	}
	if loc != nil && q.Reward.SpawnSystems > 0 {
		wm.revealCharts(loc.X, loc.Y, q.Reward.SpawnSystems)
	}
}
