package game

import (
	"fmt"
	"log"
	"math/rand"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/prisoners"
	"github.com/mechanical-lich/landing_party/internal/systems"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Surrender and the brig (getting_a_ship_plan.md, stage 2, decisions 8, 11,
// 12 and 27 to 32; docs/developer/prisoners.md). When the player claims a
// rival ship whose people can surrender (not the greys, not the hive), its
// crew able to fight decide together by a roll: surrender, or fight on.
// Those who surrender, and any of the crew down when they are taken, are
// prisoners: held, they attack nobody, do no work and eat the player's
// food. Aboard a ship the player has boarded or claimed, the player's people
// spare an enemy who is down; the explicit Attack order is the only way one
// is killed, and a downed enemy is a prisoner, taken alive.
//
// A real brig is a cell (prisoners.json: a cell cot with a brig field or a
// cell door near it) on a ship of the player's: prisoners are taken there
// as work, held with no guard, never break out, and can be moved between the
// player's ships. With no brig a prisoner stays where they are, a makeshift
// cell, which holds while one of the player's people is awake aboard; with
// nobody awake they may break out and fight again. The player lets each out
// (one who surrendered joins; one taken down fighting may refuse), releases
// them at the ship's place, or keeps them.

// prisonerHour is the ticks between break-out rolls (an hour of the day).
const prisonerHour = 750

// installPrisonerHooks points the workers' and the scripts' hooks at wm.
func (wm *WorldManager) installPrisonerHooks() {
	workerai.Spared = wm.spared
	workerai.PrisonLevel = func(level *world.Level) bool { return wm.prisonLevels[level] }
	workerai.CellFor = func(level *world.Level, prisoner *ecs.Entity) (int, int, int, int, int, bool) {
		x, y, z, ok := wm.freeCell(level, prisoner)
		if !ok {
			return 0, 0, 0, 0, 0, false
		}
		ax, ay, open := wm.cellApproach(level, prisoner, x, y, z)
		return x, y, z, ax, ay, open
	}
	workerai.InCell = wm.inCell
	systems.ScriptHeld = func(level *world.Level, e *ecs.Entity) bool {
		w := components.WoundsOf(e)
		return w != nil && w.Down && wm.boardRule(level)
	}
}

// boardRule reports a level where the rule about the downed applies: the
// deck of a ship the player has boarded, or a ship of the player's taken
// from another people (decision 32: ships only; nothing changes on a
// world, a station or a derelict's deck).
func (wm *WorldManager) boardRule(level *world.Level) bool {
	if wm == nil || level == nil {
		return false
	}
	if loc, _ := wm.deckState(level); loc != nil {
		return loc.Boarding != nil && !loc.Boarding.Derelict
	}
	sh := wm.shipOfLevel(level)
	return sh != nil && claimedShip(sh.rec)
}

// crewAboard reports a body of a boarded ship's crew still its own: scripted,
// of a presence, and of a kind that can be held.
func crewAboard(e *ecs.Entity) bool {
	k := components.KinOf(e)
	return k != nil && k.Presence != "" && e.HasComponent(components.ScriptedAI) && components.PrisonerOf(e) == nil &&
		prisoners.Get().Holds(e.Blueprint)
}

// spared is workerai.Spared: a prisoner no Attack order names, or an enemy
// down aboard a boarded or claimed ship. The owner's later wish, some of the
// player's people killing the downed without an order, is the data's
// kill_downed chance (0 today: no roll is made).
func (wm *WorldManager) spared(level *world.Level, attacker, target *ecs.Entity) bool {
	if p := components.PrisonerOf(target); p != nil {
		return !p.KillOrdered
	}
	if !workerai.IsDown(target) || !crewAboard(target) || !wm.boardRule(level) {
		return false
	}
	if ch := prisoners.Get().KillDownedChance(traitsOf(attacker)); ch > 0 && rand.Float64() < ch {
		wm.takePrisoner(level, target, wm.holderOn(level), components.TakenFought, wm.shipWordOn(level))
		components.PrisonerOf(target).KillOrdered = true
		return false
	}
	return true
}

// orderKill is the explicit Attack order on target (decision 28): an enemy
// down aboard a boarded or claimed ship is taken prisoner if they are not
// yet, and the order names them, so the attack goes on until they die.
func (wm *WorldManager) orderKill(level *world.Level, target *ecs.Entity) {
	if wm == nil || target == nil || !workerai.IsDown(target) {
		return
	}
	if components.PrisonerOf(target) == nil {
		if !crewAboard(target) || !wm.boardRule(level) {
			return
		}
		wm.takePrisoner(level, target, wm.holderOn(level), components.TakenFought, wm.shipWordOn(level))
	}
	components.PrisonerOf(target).KillOrdered = true
}

// traitsOf is e's traits (none for one with no life).
func traitsOf(e *ecs.Entity) []string {
	if l := components.LifeOf(e); l != nil {
		return l.Traits
	}
	return nil
}

// holderOn is the player's settlement that holds prisoners taken on level:
// the ship's, or the boarding party's on a deck.
func (wm *WorldManager) holderOn(level *world.Level) string {
	if sh := wm.shipOfLevel(level); sh != nil {
		return sh.name()
	}
	if _, ms := wm.deckState(level); ms != nil {
		return ms.colonyName()
	}
	return ""
}

// shipWordOn is the name of the ship level is the deck of.
func (wm *WorldManager) shipWordOn(level *world.Level) string {
	if sh := wm.shipOfLevel(level); sh != nil {
		return sh.title()
	}
	if loc, _ := wm.deckState(level); loc != nil {
		return loc.Name
	}
	return ""
}

// takePrisoner makes e, one of a boarded ship's crew on level, a prisoner of
// held, taken how aboard ship: they stop fighting (their script goes), leave
// their crew (their presence is kept for a break-out), are disarmed and
// held.
func (wm *WorldManager) takePrisoner(level *world.Level, e *ecs.Entity, held, how, ship string) {
	p := &components.PrisonerComponent{Held: held, Taken: how, Ship: ship}
	if wm != nil && wm.Campaign != nil {
		p.Day = int(wm.Campaign.StarDate)
	}
	if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok {
		p.Faction = dc.Faction
	}
	if k := components.KinOf(e); k != nil {
		p.Presence, k.Presence = k.Presence, ""
	}
	if wm != nil && wm.Campaign != nil {
		if f := wm.Campaign.FactionOf(p.Faction); f != nil {
			p.Doctrine = f.Doctrine
		}
		// A human rival's people say what their ship was sent to do (stage 4).
		if wm.Campaign.LearnRivalMission(p.Faction) {
			if text := wm.Campaign.RivalMissionText(p.Faction); text != "" {
				message.PostMessage("Crew", "The prisoner talks: "+text) // DRAFT
			}
		}
	}
	e.RemoveComponent(components.ScriptedAI)
	e.AddComponent(p)
	disarm(level, e, held)
	emotes.Set(e, emotes.Question, 6, 2)
}

// disarm takes every weapon prisoner e holds or carries into a container of
// held on level with room (the hold), else lays it on the floor beside
// them (the owner, 2026-12-19: a break-out is unarmed; one who joins is
// issued gear as anyone is). Their clothes and suit stay on.
func disarm(level *world.Level, e *ecs.Entity, held string) {
	inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !ok || level == nil {
		return
	}
	var arms []*ecs.Entity
	for _, h := range []**ecs.Entity{&inv.RightHand, &inv.LeftHand} {
		if *h != nil && (*h).HasComponent(rlcomponents.Weapon) {
			arms = append(arms, *h)
			*h = nil
		}
	}
	for _, it := range append([]*ecs.Entity(nil), inv.Bag...) {
		if it != nil && it.HasComponent(rlcomponents.Weapon) {
			inv.RemoveItem(it)
			arms = append(arms, it)
		}
	}
	x, y, z, _ := entityXYZ(e)
	for _, it := range arms {
		if stowIn(level, held, it) {
			continue
		}
		fx, fy, fz := freeLandingTile(level, x, y, z)
		if pc, ok := it.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); ok {
			pc.SetPosition(fx, fy, fz)
		} else {
			it.AddComponent(&rlcomponents.PositionComponent{X: fx, Y: fy, Z: fz})
		}
		level.AddEntity(it)
	}
}

// stowIn puts item in the first container of owner on level that takes it.
func stowIn(level *world.Level, owner string, item *ecs.Entity) bool {
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, c := range list {
			if sc, ok := c.GetComponent(components.Storage).(*components.StorageComponent); ok && sc.OwnedBy == owner && sc.Accepts(item) && sc.AddItem(item) {
				return true
			}
		}
	}
	return false
}

// breakOut frees prisoner e: their crew's and their faction's again, armed
// with their fighting script, hostile.
func breakOut(e *ecs.Entity) {
	p := components.PrisonerOf(e)
	if p == nil {
		return
	}
	if k := components.KinOf(e); k != nil {
		k.Presence = p.Presence
	} else {
		e.AddComponent(&components.KinComponent{Morph: "crew", Presence: p.Presence})
	}
	e.RemoveComponent(components.Prisoner)
	d := campaign.LoadFactionData().Doctrine(p.Doctrine)
	if d == nil {
		d = &campaign.Doctrine{Aggression: boarderHostility}
	}
	armBoarder(e, d, p.Faction)
	emotes.Set(e, emotes.Exclamation, 6, 2)
}

// cellCot reports a cot of the brig that is a cell: on a ship of the
// player's, with one of what a cell needs within reach on its deck.
func cellCot(level *world.Level, cot *ecs.Entity) bool {
	d := prisoners.Get()
	if cot == nil || cot.Blueprint != d.Cell.Cot || cot.HasComponent(rlcomponents.Dead) {
		return false
	}
	x, y, z, ok := entityXYZ(cot)
	if !ok {
		return false
	}
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, o := range list {
			if o == nil || !d.CellNeeds(o.Blueprint) || o.HasComponent(rlcomponents.Dead) {
				continue
			}
			if ox, oy, oz, ok := entityXYZ(o); ok && oz == z && absI(ox-x) <= d.Cell.Reach && absI(oy-y) <= d.Cell.Reach {
				return true
			}
		}
	}
	return false
}

// cells is every cell on level, a ship of the player's (none elsewhere), in
// level order.
func (wm *WorldManager) cells(level *world.Level) []*ecs.Entity {
	if wm.shipOfLevel(level) == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if cellCot(level, e) {
				out = append(out, e)
			}
		}
	}
	return out
}

// prisonerAt is a living prisoner on (x, y, z), nil for none.
func prisonerAt(level *world.Level, x, y, z int) *ecs.Entity {
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if components.PrisonerOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			return e
		}
	}
	return nil
}

// inCell is workerai.InCell: e lies on a cell of a real brig.
func (wm *WorldManager) inCell(level *world.Level, e *ecs.Entity) bool {
	x, y, z, ok := entityXYZ(e)
	if !ok {
		return false
	}
	for _, c := range wm.cells(level) {
		if cx, cy, cz, _ := entityXYZ(c); cx == x && cy == y && cz == z {
			return true
		}
	}
	return false
}

// freeCells is the cells on level, in level order, with nobody in them
// but prisoner and nobody taking another there.
func (wm *WorldManager) freeCells(level *world.Level, prisoner *ecs.Entity) [][3]int {
	claimed := workerai.EscortClaims(level)
	var out [][3]int
	for _, c := range wm.cells(level) {
		x, y, z, _ := entityXYZ(c)
		if claimed[[3]int{x, y, z}] {
			continue
		}
		if o := prisonerAt(level, x, y, z); o != nil && o != prisoner {
			continue
		}
		out = append(out, [3]int{x, y, z})
	}
	return out
}

// freeCell is workerai.CellFor: the free cell on level nearest prisoner
// that they can be brought to (cellApproach).
func (wm *WorldManager) freeCell(level *world.Level, prisoner *ecs.Entity) (int, int, int, bool) {
	px, py, pz, _ := entityXYZ(prisoner)
	best, bx, by, bz := -1, 0, 0, 0
	for _, c := range wm.freeCells(level, prisoner) {
		x, y, z := c[0], c[1], c[2]
		if _, _, open := besideOpen(level, x, y, z); !open {
			continue // walled in: nobody can lay them there
		}
		if _, _, ok := wm.cellApproach(level, prisoner, x, y, z); !ok {
			continue // nobody can bring them to it from where they lie
		}
		d := absI(x-px) + absI(y-py) + 1000*absI(z-pz)
		if best < 0 || d < best {
			best, bx, by, bz = d, x, y, z
		}
	}
	return bx, by, bz, best >= 0
}

// prisonersOn is the living prisoners on level, in level order.
func prisonersOn(level *world.Level) []*ecs.Entity {
	if level == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, e := range level.Entities {
		if components.PrisonerOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			out = append(out, e)
		}
	}
	return out
}

// guarded reports one of held's people awake on level: alive, not down,
// not asleep (decision 29: the makeshift cell holds while one is).
func guarded(level *world.Level, held string) bool {
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, held) || workerai.IsDown(e) {
			continue
		}
		if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil && !wc.CurrentTask.Completed &&
			(wc.CurrentTask.Action == task_requests.SleepAction || wc.CurrentTask.Action == task_requests.PassoutAction) {
			continue
		}
		return true
	}
	return false
}

// prisonLevel is a level where prisoners may be held: a boarded ship's deck
// loaded, or a ship of the player's.
type prisonLevel struct {
	level *world.Level
	ship  *playerShip // nil on a deck
}

// prisonLevelsNow is every level prisoners may be on, the player's ships
// first, then the loaded decks by id.
func (wm *WorldManager) prisonLevelsNow() []prisonLevel {
	var out []prisonLevel
	for _, sh := range wm.ships {
		if lvl := sh.level(); lvl != nil {
			out = append(out, prisonLevel{level: lvl, ship: sh})
		}
	}
	ids := make([]string, 0, len(wm.loaded))
	for id := range wm.loaded {
		if loc := wm.Campaign.Locations[id]; loc != nil && loc.Boarding != nil && !loc.Boarding.Derelict {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		if ms := wm.loaded[id]; ms != nil && ms.level != nil {
			out = append(out, prisonLevel{level: ms.level})
		}
	}
	return out
}

// stepPrisoners is the prisoners' step, each tick: the crew down aboard a
// boarded or claimed ship are taken; a prisoner with no cell on their ship
// and a free one on another of the player's ships at the place goes across;
// a makeshift cell left unguarded is said once, and its prisoners able to
// walk may break out each hour.
func (wm *WorldManager) stepPrisoners() {
	if wm == nil || wm.Campaign == nil {
		return
	}
	if wm.prisonLevels == nil {
		wm.prisonLevels = map[*world.Level]bool{}
	}
	clear(wm.prisonLevels)
	wm.forgetCellReach()
	hour := wm.Campaign.StarTick%prisonerHour == 0
	for _, pl := range wm.prisonLevelsNow() {
		level := pl.level
		held := wm.holderOn(level)
		if wm.boardRule(level) && held != "" && !wm.shotFromAfar(level) {
			for _, e := range level.Entities {
				if !e.HasComponent(rlcomponents.Dead) && workerai.IsDown(e) && crewAboard(e) {
					wm.takePrisoner(level, e, held, components.TakenFought, wm.shipWordOn(level))
					message.PostMessage("Alert", fmt.Sprintf("%s is down and taken prisoner aboard the %s.", colonistName(e), wm.shipWordOn(level))) // DRAFT
				}
			}
		}
		held2 := prisonersOn(level)
		if len(held2) == 0 {
			delete(wm.unguarded, level)
			continue
		}
		var loose []*ecs.Entity // not in a cell
		for _, e := range held2 {
			if !wm.inCell(level, e) {
				loose = append(loose, e)
			}
		}
		if pl.ship != nil && len(loose) > 0 {
			loose = wm.sendToBrigs(pl.ship, loose)
		}
		for _, e := range loose {
			if _, _, _, ok := wm.freeCell(level, e); ok {
				wm.prisonLevels[level] = true // someone is to take them there
				break
			}
		}
		wm.guardMakeshift(level, loose, hour)
	}
}

// sendToBrigs sends each prisoner in loose aboard sh, with no free cell on
// sh, across to the first other ship of the player's at the place with
// one (beamed, as people go across; then taken to the cell there). It
// returns those still aboard sh.
func (wm *WorldManager) sendToBrigs(sh *playerShip, loose []*ecs.Entity) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range loose {
		if _, _, _, ok := wm.freeCell(sh.level(), e); ok {
			out = append(out, e)
			continue
		}
		moved := false
		for _, o := range wm.shipsWith(sh) {
			if _, _, _, ok := wm.freeCell(o.level(), e); ok {
				wm.beamPrisoner(e, sh, o, false)
				moved = true
				break
			}
		}
		if !moved {
			out = append(out, e)
		}
	}
	return out
}

// beamPrisoner moves prisoner e from ship from to ship to at the same
// place: onto a free cell when toCell (from a brig to a brig), else into
// the start room, to be taken to one. Held by to from now on.
func (wm *WorldManager) beamPrisoner(e *ecs.Entity, from, to *playerShip, toCell bool) {
	p := components.PrisonerOf(e)
	if p == nil {
		return
	}
	if toCell {
		if _, _, _, ok := wm.freeCell(to.level(), e); !ok {
			return
		}
	}
	from.level().RemoveEntity(e)
	x, y, z := 0, 0, 0
	if toCell {
		x, y, z, _ = wm.freeCell(to.level(), e)
	} else {
		cx, cy, cz := to.hull().Center()
		x, y, z = freeLandingTile(to.level(), cx, cy, cz)
	}
	if pc, ok := entityPos(e); ok {
		pc.SetPosition(x, y, z)
	}
	p.Held = to.name()
	to.level().AddEntity(e)
	message.PostMessage("Ship", fmt.Sprintf("%s, a prisoner, goes across to the brig of the %s.", colonistName(e), to.title())) // DRAFT
}

// guardMakeshift watches prisoners held out of a cell on level: with none
// of their holder's people awake aboard, an alert once, and each hour every
// one able to walk may break out.
func (wm *WorldManager) guardMakeshift(level *world.Level, loose []*ecs.Entity, hour bool) {
	if wm.unguarded == nil {
		wm.unguarded = map[*world.Level]bool{}
	}
	var open []*ecs.Entity
	for _, e := range loose {
		if !guarded(level, components.PrisonerOf(e).Held) {
			open = append(open, e)
		}
	}
	if len(open) == 0 {
		delete(wm.unguarded, level)
		return
	}
	if !wm.unguarded[level] {
		wm.unguarded[level] = true
		wm.reportOn(level, "Alert", fmt.Sprintf("Nobody of yours is awake aboard the %s to guard %d prisoner(s) in a makeshift cell: they may break out. A Guard on the night shift aboard keeps them.", wm.shipWordOn(level), len(open)), false) // DRAFT
	}
	if !hour {
		return
	}
	chance := prisoners.Get().BreakOutPerHour
	var out []string
	for _, e := range open {
		if workerai.IsDown(e) || !wm.breakOutRoll(chance) {
			continue
		}
		breakOut(e)
		out = append(out, colonistName(e))
	}
	if len(out) > 0 {
		log.Printf("[prisoners] %d broke out aboard %s", len(out), wm.shipWordOn(level))
		wm.reportOn(level, "Alert", fmt.Sprintf("Unguarded, %s broke out aboard the %s and fight again!", strings.Join(out, ", "), wm.shipWordOn(level)), true) // DRAFT: stops a fast forward (stage 6)
	}
}

// breakOutRoll rolls a break-out (the vmtest's debug can force it).
func (wm *WorldManager) breakOutRoll(chance float64) bool {
	switch wm.forceBreakOut {
	case "yes":
		return true
	case "no":
		return false
	}
	return chance > 0 && rand.Float64() < chance
}

// crewDecision is what a claimed ship's crew did at the claim.
type crewDecision struct {
	surrendered, fightOn, downed int
	chance                       float64
	rolled                       bool
}

// decideCrew is the claim's moment (decision 27): of the crew of the ship
// just claimed (crew, read before the claim), those down are taken
// prisoner; those able to fight decide together, by a roll, to surrender
// or fight on. A crew that never surrenders (the greys, the hive) or that
// cannot be held fights on. ours and theirs are the odds at the helm.
func (wm *WorldManager) decideCrew(sh *playerShip, crew []*ecs.Entity, doctrine string, ours, theirs int) crewDecision {
	d := prisoners.Get()
	var dec crewDecision
	var able []*ecs.Entity
	alive, hurt := 0, 0
	fight := 0.0
	for _, e := range crew {
		if e.HasComponent(rlcomponents.Dead) {
			continue
		}
		alive++
		if workerai.Hurt(e) || workerai.IsDown(e) {
			hurt++
		}
		switch {
		case workerai.IsDown(e) && crewAboard(e):
			wm.takePrisoner(sh.level(), e, sh.name(), components.TakenFought, sh.title())
			dec.downed++
		case ableToFight(e):
			able = append(able, e)
			fight += d.FightBackOf(traitsOf(e))
		}
	}
	if len(able) == 0 {
		return dec
	}
	holds := d.Surrenders(doctrine)
	for _, e := range able {
		holds = holds && crewAboard(e)
	}
	if !holds {
		dec.fightOn = len(able)
		return dec
	}
	dec.rolled = true
	fight /= float64(len(able))
	if wm != nil && wm.Campaign != nil {
		if dc, ok := able[0].GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok {
			fight *= vesselFightBack(wm.Campaign, dc.Faction)
		}
	}
	dec.chance = d.SurrenderChance(prisoners.Odds{Ours: ours, Theirs: max(theirs, 1), Crew: alive, Hurt: hurt, FightBack: fight})
	yes := rand.Float64() < dec.chance
	switch wm.forceSurrender {
	case "yes":
		yes = true
	case "no":
		yes = false
	}
	if !yes {
		dec.fightOn = len(able)
		return dec
	}
	for _, e := range able {
		wm.takePrisoner(sh.level(), e, sh.name(), components.TakenSurrendered, sh.title())
	}
	dec.surrendered = len(able)
	return dec
}

// vesselFightBack is how a human rival's vessel fights back as a crew
// (expedition_setup_plan.md, stage 4; data/expeditions.json fight_back): a
// military crew less ready to surrender, a transport's or colony ship's
// more. 1 for any other crew.
func vesselFightBack(c *campaign.Campaign, faction string) float64 {
	if v := c.RivalVessel(faction); v != nil && v.Rival.FightBack > 0 {
		return v.Rival.FightBack
	}
	return 1
}

// line is the claim alert's sentence on the crew (DRAFT).
func (dec crewDecision) line() string {
	var parts []string
	switch {
	case dec.surrendered > 0:
		parts = append(parts, fmt.Sprintf("Her crew surrender: %d are your prisoners.", dec.surrendered)) // DRAFT
	case dec.fightOn > 0 && dec.rolled:
		parts = append(parts, fmt.Sprintf("Her crew will not surrender: %d fight on.", dec.fightOn)) // DRAFT
	case dec.fightOn > 0:
		parts = append(parts, fmt.Sprintf("%d of her crew fight on.", dec.fightOn)) // DRAFT
	}
	if dec.downed > 0 {
		parts = append(parts, fmt.Sprintf("%d of her crew down are taken prisoner.", dec.downed)) // DRAFT
	}
	return strings.Join(parts, " ")
}

// prisonerLevel is the level e is on among the prison levels, nil for none.
func (wm *WorldManager) prisonerLevel(e *ecs.Entity) *world.Level {
	for _, pl := range wm.prisonLevelsNow() {
		for _, o := range pl.level.Entities {
			if o == e {
				return pl.level
			}
		}
	}
	return nil
}

// LetOut lets prisoner e out (decision 31): one who surrendered joins the
// crew holding them as one of the player's people; one taken down fighting
// is asked once, and may refuse (kept from then on), and a refuser cannot
// be let out. It returns what the player is told.
func (wm *WorldManager) LetOut(e *ecs.Entity) (string, error) {
	p := components.PrisonerOf(e)
	level := wm.prisonerLevel(e)
	if p == nil || level == nil || e.HasComponent(rlcomponents.Dead) {
		return "", fmt.Errorf("there is no prisoner to let out") // DRAFT
	}
	name := colonistName(e)
	if p.Fought() && !p.Asked {
		p.Asked = true
		p.Refused = wm.refuseRoll()
	}
	if p.Refused {
		return "", fmt.Errorf("%s refuses to join you: they can only be released or kept", name) // DRAFT
	}
	wm.join(e, level, p)
	return fmt.Sprintf("%s joins your crew.", name), nil // DRAFT
}

// refuseRoll rolls a refusal (the vmtest's debug can force it).
func (wm *WorldManager) refuseRoll() bool {
	switch wm.forceRefuse {
	case "yes":
		return true
	case "no":
		return false
	}
	return rand.Float64() < prisoners.Get().Refuse
}

// join makes prisoner e one of the player's people of p.Held on level: a
// worker of that settlement, of the player's faction, with a life of their
// own in a run of lives (their name, look and body kept; what they carry
// kept). A Past line and a Legends line say how they came.
func (wm *WorldManager) join(e *ecs.Entity, level *world.Level, p *components.PrisonerComponent) {
	c := wm.Campaign
	faction := ""
	for _, o := range level.Entities {
		if components.IsColonyWorker(o, p.Held) {
			if dc, ok := o.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok {
				faction = dc.Faction
				break
			}
		}
	}
	e.RemoveComponent(components.Prisoner)
	if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok && faction != "" {
		dc.Faction = faction
	}
	tagColonistSettlement(e, p.Held)
	if ai, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		ai.State = "idle"
	} else {
		e.AddComponent(&rlcomponents.AIMemoryComponent{State: "idle"})
	}
	name := colonistName(e)
	if livesRun(c) && components.LifeOf(e) == nil {
		person := lives.Roll(rand.New(rand.NewSource(c.Seed*104_729+int64(len(name))*7_919+int64(c.StarTick))), "")
		person.Name, person.StatBonus = name, nil
		if ea, ok := e.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ok {
			person.Build, person.Body, person.Hair = ea.Build, ea.Body, ea.Hair
		}
		if m, v := c.RivalMission(p.Faction), c.RivalVessel(p.Faction); m != nil && v != nil && len(m.Past) > 0 {
			// Their own ship's mission first line, as the player's crew
			// have theirs (stage 4): "Signed on to the military ship to …".
			line := strings.ReplaceAll(m.Past[0], "{vessel}", v.Short)
			if len(person.Life.Past) > 0 {
				person.Life.Past[0] = line // in place of the origin's first line
			} else {
				person.Life.Past = []string{line}
			}
		}
		person.Life.Past = append(person.Life.Past, fmt.Sprintf("%s: %s aboard the %s, and joined the crew.",
			history.FormatDate(c.StarDate), takenWords(p), p.Ship)) // DRAFT
		lives.Apply(e, person)
	}
	c.RecordLive("prisoner_joined", nil, map[string]string{"colonist": name, "ship": p.Ship})
	message.PostMessage("Crew", fmt.Sprintf("%s, once a prisoner, joins your crew.", name)) // DRAFT
}

// takenWords is how a prisoner was taken (DRAFT).
func takenWords(p *components.PrisonerComponent) string {
	if p.Fought() {
		return "taken down fighting" // DRAFT
	}
	return "surrendered" // DRAFT
}

// Release puts prisoner e off at the place their ship is at: gone from the
// game, with a Legends line.
func (wm *WorldManager) Release(e *ecs.Entity) (string, error) {
	p := components.PrisonerOf(e)
	level := wm.prisonerLevel(e)
	if p == nil || level == nil || e.HasComponent(rlcomponents.Dead) {
		return "", fmt.Errorf("there is no prisoner to release") // DRAFT
	}
	var place *campaign.Location
	if sh := wm.shipOfLevel(level); sh != nil {
		if sh.rec.InTransit() {
			return "", fmt.Errorf("the %s is under way: there is nowhere to put them off", sh.title()) // DRAFT
		}
		place = wm.Campaign.Locations[sh.rec.LocationID]
	} else if loc, _ := wm.deckState(level); loc != nil {
		if s := wm.Campaign.DeckShip(loc); s != nil {
			place = wm.Campaign.Locations[wm.Campaign.ShipPlace(s)]
		}
	}
	name := colonistName(e)
	level.RemoveEntity(e)
	e.RemoveComponent(components.Prisoner) // gone from the game
	where := "where the ship lies"         // DRAFT
	if place != nil {
		where = place.Name
	}
	wm.Campaign.RecordLive("prisoner_released", place, map[string]string{"colonist": name, "ship": p.Ship})
	return fmt.Sprintf("%s is released at %s.", name, where), nil // DRAFT
}

// MovePrisoner moves prisoner e, held in a real brig, to a free cell of the
// brig of the player's ship toID at the same place (decision 29: a real
// brig's prisoners can be moved).
func (wm *WorldManager) MovePrisoner(e *ecs.Entity, toID string) error {
	from, to := wm.shipOfEntity(e), wm.shipByID(toID)
	if components.PrisonerOf(e) == nil || from == nil {
		return fmt.Errorf("no prisoner aboard to move") // DRAFT
	}
	if r := transferReason(from, to); r != "" {
		return fmt.Errorf("%s", r)
	}
	if !wm.inCell(from.level(), e) {
		return fmt.Errorf("only a prisoner in a brig's cell can be moved") // DRAFT
	}
	if _, _, _, ok := wm.freeCell(to.level(), e); !ok {
		return fmt.Errorf("the %s has no free cell", to.title()) // DRAFT
	}
	wm.beamPrisoner(e, from, to, true)
	return nil
}

// moveTargets is the player's ships at e's ship's place with a free cell.
func (wm *WorldManager) moveTargets(e *ecs.Entity) []*playerShip {
	from := wm.shipOfEntity(e)
	if from == nil || !wm.inCell(from.level(), e) {
		return nil
	}
	var out []*playerShip
	for _, o := range wm.shipsWith(from) {
		if _, _, _, ok := wm.freeCell(o.level(), e); ok {
			out = append(out, o)
		}
	}
	return out
}

// prisonerAction is the inspector's prisoner buttons: act is "letout",
// "keep", "release" or "move". It returns what the player is told.
func (wm *WorldManager) prisonerAction(e *ecs.Entity, act string) string {
	name := colonistName(e)
	var said string
	var err error
	switch act {
	case "letout":
		said, err = wm.LetOut(e)
	case "release":
		said, err = wm.Release(e)
	case "keep":
		said = fmt.Sprintf("%s stays a prisoner.", name) // DRAFT
	case "move":
		if t := wm.moveTargets(e); len(t) > 0 {
			if err = wm.MovePrisoner(e, t[0].rec.ID); err == nil {
				said = fmt.Sprintf("%s is moved to the brig of the %s.", name, t[0].title()) // DRAFT
			}
		} else {
			err = fmt.Errorf("no other ship here has a free cell") // DRAFT
		}
	}
	if err != nil {
		said = "Cannot: " + err.Error() + "." // DRAFT
	}
	message.PostMessage("Orders", said)
	return said
}

// moveToTitle is the ship a prisoner's Move would take them to ("" none).
func (wm *WorldManager) moveToTitle(e *ecs.Entity) string {
	if t := wm.moveTargets(e); len(t) > 0 {
		return t[0].title()
	}
	return ""
}

// prisonerLines is a prisoner's page (the inspector's): how and where they
// were taken, where they are held, and what letting them out would do.
func (wm *WorldManager) prisonerLines(level *world.Level, e *ecs.Entity) []string {
	p := components.PrisonerOf(e)
	if p == nil {
		return nil
	}
	lines := []string{"— Prisoner —"} // DRAFT
	when := ""
	if p.Day > 0 {
		when = ", " + history.FormatDate(history.StarDate(p.Day))
	}
	lines = append(lines, fmt.Sprintf("%s aboard the %s%s.", upperFirst(takenWords(p)), p.Ship, when)) // DRAFT
	if text := wm.Campaign.RivalMissionText(p.Faction); text != "" {
		lines = append(lines, text) // what their ship was sent to do (stage 4)
	}
	switch {
	case wm.inCell(level, e):
		lines = append(lines, "Held: in a cell of the brig. No guard is needed.") // DRAFT
	case guarded(level, p.Held):
		lines = append(lines, "Held: in a makeshift cell, guarded while one of yours is awake aboard.") // DRAFT
	default:
		lines = append(lines, "Held: in a makeshift cell, unguarded: they may break out. A Guard on the night shift aboard keeps them.") // DRAFT
	}
	if !wm.inCell(level, e) && wm.cellOutOfReach(level, e) {
		if _, _, _, ok := wm.freeCell(level, e); !ok {
			lines = append(lines, "Not in a cell: no free cell of the brig can be reached from where they are.") // DRAFT
		}
	}
	switch {
	case p.Refused:
		lines = append(lines, "They refused to join you: release them or keep them.") // DRAFT
	case p.Fought():
		lines = append(lines, "Taken down fighting: let out, they may refuse to join.") // DRAFT
	default:
		lines = append(lines, "Let out, they join your crew.") // DRAFT
	}
	return lines
}

// securityConsoleBlueprint is the brig's console: its inspector lists the
// cells and the prisoners aboard.
const securityConsoleBlueprint = "security_console"

// brigLines is the brig's page on level (the security console's): its
// cells and who is held aboard, where.
func (wm *WorldManager) brigLines(level *world.Level) []string {
	lines := []string{"— Brig —"} // DRAFT
	cells, held := wm.cells(level), prisonersOn(level)
	lines = append(lines, fmt.Sprintf("Cells: %d  ·  prisoners aboard: %d", len(cells), len(held))) // DRAFT
	if len(held) == 0 {
		lines = append(lines, "There are no prisoners aboard.") // DRAFT
	}
	for _, e := range held {
		lines = append(lines, colonistName(e)+prisonerTag(wm, level, e))
	}
	if len(cells) == 0 {
		lines = append(lines, "A cell is a cell cot with a brig field or a cell door within 4 tiles.") // DRAFT
	}
	return lines
}

// vmPrisoners is the vmtest state's "prisoners": each held on the player's
// ships and the decks loaded (name, how taken, where, in a cell, down,
// asked and refused), and how many of a boarded crew still fight there.
func vmPrisoners(wm *WorldManager) ([]any, int) {
	var out []any
	fighting := 0
	for _, pl := range wm.prisonLevelsNow() {
		for _, e := range pl.level.Entities {
			if crewAboard(e) && !e.HasComponent(rlcomponents.Dead) && !workerai.IsDown(e) {
				fighting++
			}
		}
		for _, e := range prisonersOn(pl.level) {
			p := components.PrisonerOf(e)
			out = append(out, map[string]any{"name": colonistName(e), "taken": p.Taken, "held": p.Held,
				"ship": wm.shipWordOn(pl.level), "in_cell": wm.inCell(pl.level, e), "down": workerai.IsDown(e),
				"asked": p.Asked, "refused": p.Refused, "guarded": guarded(pl.level, p.Held)})
		}
	}
	return out, fighting
}

// meetColonyShip is the vmtest's: a rival colony's ship (the colony
// doctrine, a rival's faction key) with crew people aboard, in flight to
// the place of the ship in view, met there, the encounter waiting for an
// answer. With grey, it is a grey scout in their colours instead.
func (wm *WorldManager) meetColonyShip(crew int, grey bool) (*campaign.Fleet, error) {
	c := wm.Campaign
	sh := wm.viewedShip()
	at := c.Locations[sh.rec.LocationID]
	if at == nil {
		return nil, fmt.Errorf("the ship in view is at no place")
	}
	faction := "mirror"
	keys := make([]string, 0, len(c.FactionTable))
	for k := range c.FactionTable {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if f := c.FactionTable[k]; f.Doctrine == "colony" && f.Slot > 0 {
			faction = k
			break
		}
	}
	doctrine := "colony"
	if grey {
		faction, doctrine = "greyish", "greyish"
	}
	c.FleetSeq++
	c.FactionSeq++
	fl := c.AddFleet(campaign.Fleet{
		ID: fmt.Sprintf("fl%d", c.FleetSeq), Kind: campaign.FleetShip, ToID: at.ID,
		FromX: at.X - 20, FromY: at.Y, ToX: at.X, ToY: at.Y, LaunchDay: c.StarDate, ArriveDay: c.StarDate + 5,
		Presence: campaign.FactionPresence{ID: fmt.Sprintf("fp%d", c.FactionSeq), Faction: faction, Doctrine: doctrine,
			Population: crew, Seed: c.Seed*31 + int64(c.FleetSeq), LastShotDay: campaign.NeverFired},
	})
	fl.Known = true
	if grey {
		fl.Presence.Stockpile = map[string]int{"metal_ore": 25, "crystal": 6}
	}
	c.Encounter = &campaign.Encounter{FleetID: fl.ID, Faction: faction, Doctrine: doctrine, At: "orbit",
		LocationID: at.ID, X: at.X, Y: at.Y, Day: c.StarDate, Tier: c.EncounterTier(fl), ShipID: sh.rec.ID}
	return fl, nil
}

// prisonerTag is a crew list row's note for a prisoner (DRAFT).
func prisonerTag(wm *WorldManager, level *world.Level, e *ecs.Entity) string {
	p := components.PrisonerOf(e)
	if p == nil {
		return ""
	}
	where := "makeshift cell" // DRAFT
	if wm.inCell(level, e) {
		where = "brig" // DRAFT
	}
	return fmt.Sprintf(" [prisoner, %s, %s]", takenWords(p), where) // DRAFT
}
