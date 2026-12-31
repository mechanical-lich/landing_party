package game

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/clock"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Losing the player's own ship (docs/brainstorm/ship_combat_plan.md, stage
// 3, piece 3; what is saved of it is internal/campaign, ship_lost.go).
// Beaten in a fight she begins to come apart, on a clock of apart_ticks. Her
// crew hold her unasked: Repair Hull is ordered and somebody put to it before
// anything else, and the first hull mended saves her. The player may send
// people and cargo off her meanwhile, as at any time. pod_ticks before the
// end everyone still aboard makes for a free pod. Then she breaks up: whoever
// is awake dies, those asleep live on in their pods, a dozen holes more are
// torn in her, her drive is dead, and she is a wreck where she was, nobody's
// (letGoShip). One person at her helm has her again (claimDeck).

// comeApart starts sh's clock, her fight just lost. Not in the guided first
// landing, which has nothing for a run with no ship.
func (wm *WorldManager) comeApart(sh *playerShip) {
	if wm.Campaign.TutorialActive() || fightCfg().ApartTicks <= 0 || sh.rec.Apart > 0 {
		return
	}
	sh.rec.Apart = fightCfg().ApartTicks
	wm.speed = 1 // at the fastest the whole of it would be four seconds
	if why := wm.orderRepairHull(sh); why != "" {
		log.Printf("[fight] %s is not being mended: %s", sh.rec.ID, why)
	}
	wm.holdHer(sh)
	sh.findPodless()
	wm.addNotice(shipNotice{ship: sh.rec.ID, title: upperFirst(wm.theShip(sh)) + " is coming apart", lines: wm.apartLines(sh)}) // DRAFT
}

// apartLines is what the player is told as sh begins to come apart: how
// long, what is being done, and who will not live through it (DRAFT).
func (wm *WorldManager) apartLines(sh *playerShip) []string {
	out := []string{fmt.Sprintf("She has no hull left, and breaks up in %s hours.", apartTime(sh.rec.Apart))}
	switch {
	case len(sh.colonists()) == 0:
		out = append(out, "Nobody is awake to hold her together.")
	case sh.repairKind() == bareBuild:
		out = append(out, "Your crew try to hold her together, but there is no metal aboard, and without it the work takes too long.")
	default:
		out = append(out, "Your crew try to hold her together. The first of her hull they mend saves her.")
	}
	if to := wm.wayOff(sh); to != "" {
		out = append(out, "While there is time you can send people and cargo "+to+".")
	} else {
		out = append(out, "There is nowhere here to send anyone.")
	}
	if n := sh.sleepersLeft(); n > 0 {
		out = append(out, fmt.Sprintf("Asleep in their pods, and safe there: %d. At the last the others make for a free pod.", n))
	} else if sh.hasPods() {
		out = append(out, "At the last everyone aboard makes for a free pod.")
	}
	if wm.lastHope(sh) {
		out = append(out, "Nobody of yours is anywhere else. If she goes and nobody was sent off her, the expedition is over, whoever still sleeps in the wreck.")
	}
	if len(sh.podless) > 0 {
		out = append(out, "No pod for "+nameSome(sh.podless)+": they die with her if they stay.")
	}
	return out
}

// lastHope reports that the run would end if sh were lost now: nobody of the
// player's awake off her, or asleep on another ship of theirs who can be
// woken (runOver).
func (wm *WorldManager) lastHope(sh *playerShip) bool {
	if wm.TotalColonists() > len(sh.colonists()) {
		return false
	}
	return !slices.ContainsFunc(wm.ships, func(o *playerShip) bool { return o != sh && wm.anyoneToWake(o) })
}

// wayOff is where people can go from sh: the world she is over, another ship
// of the player's beside her; "" for nowhere.
func (wm *WorldManager) wayOff(sh *playerShip) string {
	var to []string
	if ms := wm.loaded[sh.orbitID]; ms != nil {
		to = append(to, "down to "+wm.locationLabel(sh.orbitID)) // DRAFT
	}
	for _, o := range wm.ships {
		if o != sh && !o.rec.InTransit() && o.rec.LocationID == sh.rec.LocationID && o.rec.Apart == 0 {
			to = append(to, "across to the "+o.title()) // DRAFT
		}
	}
	return strings.Join(to, " or ")
}

// nameSome is names in a sentence, the first four of them.
func nameSome(names []string) string {
	if n := len(names); n > 4 {
		return fmt.Sprintf("%s and %d more", strings.Join(names[:4], ", "), n-4)
	}
	if n := len(names); n > 1 {
		return strings.Join(names[:n-1], ", ") + " and " + names[n-1]
	}
	return strings.Join(names, "")
}

// apartTime is ticks on the ship's clock, "3:20".
func apartTime(ticks int) string {
	m := max(ticks, 0) * 24 * 60 / clock.TicksPerDay
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

// apartLine is every ship coming apart, for the header on any screen, but for
// the one whose deck is on it, on, which has the alert: "" with none.
func (wm *WorldManager) apartLine(on *playerShip) string {
	if wm == nil {
		return ""
	}
	var out []string
	for _, sh := range wm.ships {
		if sh != on && sh.rec.Apart > 0 {
			out = append(out, fmt.Sprintf("%s BREAKS UP IN %s", strings.ToUpper(wm.theShip(sh)), apartTime(sh.rec.Apart))) // DRAFT
		}
	}
	return strings.Join(out, "  ·  ")
}

// stepApart is one tick of sh coming apart; nothing for any other ship. She
// is lost once the ships have been stepped (settleLosses).
func (wm *WorldManager) stepApart(sh *playerShip) {
	r := sh.rec
	if r == nil || r.Apart <= 0 || sh.level() == nil {
		return
	}
	if !r.Crippled() {
		wm.sheHolds(sh)
		return
	}
	if r.Apart--; r.Apart == 0 {
		wm.breaking = append(wm.breaking, sh)
		return
	}
	if r.Apart%max(stationsCfg().SampleTicks, 1) != 0 {
		return
	}
	if r.Apart <= fightCfg().PodTicks {
		wm.runForPods(sh)
	}
	wm.holdHer(sh)
	if r.Apart%apartLook == 0 || sh.podless == nil {
		sh.findPodless()
	}
}

// apartLook is how often, in ticks, who has no pod is looked at again.
const apartLook = 60

// sheHolds ends sh's clock: some of her hull is back.
func (wm *WorldManager) sheHolds(sh *playerShip) {
	sh.rec.Apart = 0
	sh.endHoldCall()
	if sh.podRun {
		for _, e := range sh.colonists() {
			if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wm.goingToPod(e) && !wm.goingToPodQueued(e) {
				wc.CurrentTask.Complete() // no need of it now
			}
		}
	}
	sh.podRun, sh.podless, sh.holdTried = false, nil, nil
	wm.report(sh, "Alert", fmt.Sprintf("%s holds: some of her hull is mended, and she will not break up.", upperFirst(wm.theShip(sh))), true) // DRAFT
}

// holdHer puts somebody to sh's Repair Hull order while she comes apart, if
// nobody is at it: someone free whatever their job and hours, else whoever
// was called to patch or to mend. An order the player took back stays so.
func (wm *WorldManager) holdHer(sh *playerShip) {
	t := sh.repairTask()
	if t == nil {
		sh.endHoldCall()
		return
	}
	stuck := sh.holdStuck(t)
	if t.InProgress && !stuck {
		return
	}
	p := sh.holdCalled
	if p == nil || stuck || !sh.answers(p, jobPatcher) || wm.goingToPod(p) {
		sh.endHoldCall()
		call := func() *ecs.Entity {
			return workerai.CallToWork(sh.level(), sh.name(), jobPatcher, func(e *ecs.Entity) bool { return sh.holdTried[e] })
		}
		p = call()
		if p == nil && sh.mendCalled != nil {
			sh.endMendCall()
			p = call()
		}
		if p == nil && sh.patchCalled != nil {
			sh.endPatchCall()
			p = call()
		}
		if p == nil {
			return
		}
		sh.holdCalled = p
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("%s tries to hold her together.", colonistName(p)), false) // DRAFT
	}
	putToTask(p, t)
}

// holdPatience is how many ticks whoever holds sh may get nowhere with it
// (penned in, or changing places with somebody in a doorway for ever) before
// another is tried. A fetch of the metal takes some 100 to 300.
const holdPatience = 350

// holdStuck reports the order t held by the one called, who for holdPatience
// ticks has not got on with it; they are then tried last.
func (sh *playerShip) holdStuck(t *task.Task) bool {
	p := sh.holdCalled
	if p == nil {
		return false
	}
	now := fmt.Sprint(colonistName(p), t.Data)
	if now != sh.holdSeen {
		sh.holdSeen, sh.holdSince = now, sh.rec.Apart
		return false
	}
	if sh.holdSince-sh.rec.Apart < holdPatience {
		return false
	}
	if sh.holdTried == nil {
		sh.holdTried = map[*ecs.Entity]bool{}
	}
	sh.holdTried[p], sh.holdSeen = true, ""
	return true
}

// putToTask has p leave what they are at for t.
func putToTask(p *ecs.Entity, t *task.Task) {
	wc, ok := p.GetComponent(components.Worker).(*components.WorkerComponent)
	am, hasMemory := p.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	if !ok || !hasMemory || wc.RogueControlled {
		return
	}
	if was := wc.CurrentTask; was != nil && was != t && !was.Completed {
		if !was.Interruptible {
			return // carrying someone, or fighting: they come after
		}
		was.ReQueue()
	}
	t.Start()
	t.Interruptible = true
	wc.CurrentTask, wc.ApproachFailTicks, am.State = t, 0, "task"
}

// endHoldCall sends whoever was called to hold sh back to their own job.
func (sh *playerShip) endHoldCall() {
	if sh.holdCalled != nil {
		workerai.EndCall(sh.holdCalled)
		sh.holdCalled = nil
	}
}

// runForPods sends everyone awake aboard sh who is not on their way already
// to the nearest free pod they can reach, those who cannot walk first:
// someone on their feet carries them there at once, as a child is.
func (wm *WorldManager) runForPods(sh *playerShip) {
	if !sh.hasPods() {
		return
	}
	if !sh.podRun {
		sh.podRun = true
		wm.report(sh, "Alert", "She will not hold. Everyone aboard makes for the pods.", true) // DRAFT
	}
	hands := sh.handsUp()
	for _, down := range []bool{true, false} {
		for _, e := range slices.Clone(sh.people()) {
			if workerai.IsDown(e) != down || !wm.canSleep(e) || wm.goingToPodQueued(e) || !down && wm.goingToPod(e) || down && !hands {
				continue
			}
			pod := wm.podFor(e)
			if pod == nil {
				continue
			}
			var err error
			if down {
				err = wm.PutInPod(e, pod)
			} else {
				err = wm.SendToPod(e, pod)
			}
			if err != nil {
				log.Printf("[fight] %s to a pod: %v", colonistName(e), err)
			}
		}
	}
}

// handsUp reports one of the player's aboard sh on their feet.
func (sh *playerShip) handsUp() bool {
	return slices.ContainsFunc(sh.colonists(), func(e *ecs.Entity) bool {
		return !workerai.IsDown(e) && !e.HasComponent(rlcomponents.Dead)
	})
}

// findPodless looks at who aboard sh, awake, has no pod to go to at the
// last: more people than free pods they can reach, someone who dreads them,
// one who cannot walk with nobody to carry them, a robot, a prisoner.
func (sh *playerShip) findPodless() {
	wm := sh.wm
	sh.podless = []string{}
	taken := map[*ecs.Entity]bool{}
	hands := sh.handsUp()
	for _, e := range sh.level().Entities {
		if !losesLife(e) {
			continue
		}
		if wm.goingToPod(e) && !workerai.IsDown(e) {
			continue
		}
		if wm.canSleep(e) && components.PrisonerOf(e) == nil && (hands || !workerai.IsDown(e)) {
			if pod := sh.podBut(e, taken); pod != nil {
				taken[pod] = true
				continue
			}
		}
		sh.podless = append(sh.podless, colonistName(e))
	}
}

// podBut is the nearest free pod e can reach that is none of taken.
func (sh *playerShip) podBut(e *ecs.Entity, taken map[*ecs.Entity]bool) *ecs.Entity {
	p, _, _ := sh.podApproachBut(e, nil, taken)
	return p
}

// losesLife reports a living body that a ship breaking up kills when it is
// awake aboard: the player's people, their robots and animals, a prisoner,
// anything else that walks. A plant or a machine is a fixture's business.
func losesLife(e *ecs.Entity) bool {
	if e == nil || e.HasComponent(rlcomponents.Dead) || e.HasComponent(rlcomponents.Inanimate) || !e.HasComponent(rlcomponents.Health) {
		return false
	}
	k := components.KinOf(e)
	return e.HasComponent(components.Worker) || components.IsPerson(e) || components.LifeOf(e) != nil ||
		components.PrisonerOf(e) != nil || components.KeptOf(e) != nil || k != nil && k.Morph != structureMorph
}

// settleLosses ends every ship whose clock ran out this tick. Between ticks,
// as settleClaims is.
func (wm *WorldManager) settleLosses() {
	gone := wm.breaking
	wm.breaking = nil
	for _, sh := range gone {
		if err := wm.loseShip(sh); err != nil {
			log.Printf("[fight] %s is not lost: %v", sh.rec.ID, err)
		}
	}
}

// brokenUp is what those who go with a ship die of.
const brokenUp = "the breaking up of the ship" // DRAFT

// loseShip breaks sh up now. The run goes on from the player's other ships,
// from their colonies, or ends.
func (wm *WorldManager) loseShip(sh *playerShip) error {
	c, rec, lvl, ms := wm.Campaign, sh.rec, sh.level(), sh.ms
	title, place := sh.title(), wm.locationLabel(rec.LocationID)
	wm.settlePods() // those beside their pod are in it
	sh.endHoldCall()

	rec.Hits++
	rec.Holes += tearHull(lvl, breakSource(c.Seed, rec), fightCfg().WreckHoles)
	if d := sh.drive(); d != nil {
		at := placeOf(d)
		lvl.RemoveEntity(d)
		addAt(lvl, gunsCfg().Wreckage, at)
	}
	dead := killAwake(ms)
	asleep := sh.sleepersLeft()
	x, y, z := sh.hull().Center()
	lvl.Regions[wreckMiddle] = [][3]int{{x, y, z}}
	c.RecordShipLost(rec, len(dead), asleep)

	if err := wm.letGoShip(sh); err != nil {
		return err
	}
	deck, err := c.LoseShip(rec, asleep)
	if err != nil {
		return err
	}
	// Her level is her deck's from now on, put away as any deck left is.
	wm.loaded[deck.ID] = ms
	if err := wm.Freeze(deck, ms); err != nil {
		return err
	}
	log.Printf("[fight] %s lost at %s: %d dead, %d asleep", title, place, len(dead), asleep)
	if wm.checkRunOver() {
		return nil
	}
	wm.addNotice(shipNotice{title: fmt.Sprintf("The %s is lost", title), lines: wm.lostLines(title, place, dead, asleep)}) // DRAFT
	return nil
}

// lostLines is what the player is told of a ship lost at place (DRAFT).
func (wm *WorldManager) lostLines(title, place string, dead []string, asleep int) []string {
	out := []string{fmt.Sprintf("The %s broke up at %s.", title, place)}
	if len(dead) > 0 {
		out = append(out, "Lost with her: "+nameSome(dead)+".")
	} else {
		out = append(out, "Nobody was lost with her.")
	}
	if asleep > 0 {
		out = append(out, fmt.Sprintf("Still asleep in the pods of her wreck: %d. They can wait there for as long as it takes.", asleep))
	}
	if sh := wm.viewedShip(); sh != nil {
		return append(out, fmt.Sprintf("You go on aboard the %s. Take people to the wreck: whoever holds her helm has her again.", sh.title()))
	}
	return append(out, "You have no ship. Your people go on where they are, and a ship built at a shipyard can reach the wreck.")
}

// killAwake kills everyone awake on the deck of ms, a ship breaking up, in
// the ordinary way (their graves, the grief, Legends, the ship's log), and
// returns the names of the player's own. Whoever is in a pod is left asleep.
func killAwake(ms *MainState) []string {
	var ours []string
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if !losesLife(e) {
				continue
			}
			if components.PrisonerOf(e) == nil && (components.LifeOf(e) != nil || components.IsColonyWorker(e, ms.colonyName())) {
				ours = append(ours, colonistName(e))
			}
			wc := components.WoundsOf(e)
			if wc == nil {
				wc = &components.WoundsComponent{}
				e.AddComponent(wc)
			}
			wc.DiedOf = brokenUp
			e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health = 0
			e.AddComponent(&rlcomponents.DeadComponent{})
		}
	}
	ms.cleanUpSystem.Update(ms.level)
	return ours
}

// wreckMiddle is the region of a lost ship's deck where a party beams in:
// her hull's middle, as anyone comes aboard her.
const wreckMiddle = "wreck_middle"

// foundWreckParty makes the settlement a party aboard the wreck rec, a lost
// ship of the player's on ms, belongs to until one of them takes her helm.
func (ms *MainState) foundWreckParty(rec *campaign.Ship) {
	ms.level.RevealAll = true // they know their own ship
	if pts := ms.level.Regions[wreckMiddle]; ms.MainSettlement == nil && len(pts) > 0 {
		x, y, z := pts[0][0], pts[0][1], pts[0][2]
		ms.camera.CenterOn(x, y, z)
		ms.foundSettlement(ms.settlementCfg.ColonyName, x, y, z)
	}
}

// wreckLine is who sleeps in the wrecks of the player's ships, for the last
// screen: "" for nobody (DRAFT).
func (wm *WorldManager) wreckLine() string {
	var out []string
	for _, s := range wm.Campaign.LostShips() {
		switch s.Asleep {
		case 0:
		case 1:
			out = append(out, fmt.Sprintf("One still sleeps aboard the wreck of the %s.", s.Title))
		default:
			out = append(out, fmt.Sprintf("%d still sleep aboard the wreck of the %s.", s.Asleep, s.Title))
		}
	}
	return strings.Join(out, "\n")
}

// backLine is the line as sh, lost before, is the player's again (DRAFT).
func (sh *playerShip) backLine() string {
	line := fmt.Sprintf("Your people hold the helm of the %s again: she is yours, as you left her.", sh.title())
	if n := sh.sleepersLeft(); n > 0 {
		line += fmt.Sprintf(" Asleep in her pods: %d.", n)
	}
	return line
}
