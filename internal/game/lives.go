package game

import (
	"fmt"
	"log"
	"math/rand"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Colonist lives, stage 0 (docs/brainstorm/colonist_lives_plan.md,
// docs/developer/lives.md): the player's humans are people with an age, an
// origin, traits and a past; the ship carries the rest of the expedition
// asleep in stasis pods; a death leaves a grave marker.

// Blueprints of stage 0.
const (
	stasisPodBlueprint   = "stasis_pod"
	graveMarkerBlueprint = "grave_marker"
	personBlueprint      = "colonist"
)

// Pod sprites on colony_structures (the plan's Art section).
const (
	podFullSpriteX  = 32
	podEmptySpriteX = 64
	podSpriteY      = 160
)

// testWakeOnSeed is a test hook: the game package's older tests were written
// when six started awake, and its TestMain sets this so SeedShipCrew wakes
// the first n pods for them. The game never sets it; tests of the
// zero-awake start clear it (noWakeOnSeed).
var testWakeOnSeed bool

// livesRun reports a campaign whose player runs the humans (the colony
// doctrine): only they have lives.
func livesRun(c *campaign.Campaign) bool {
	return c != nil && !c.Observer && campaign.PlayerDoctrineKey(c) == campaign.DefaultPlayerDoctrine
}

// livesRNG is the source the ship's people are drawn from: the campaign
// seed alone, so a seed gives the same crew and the same sleepers (the
// global source the simulation draws from is not touched).
func livesRNG(c *campaign.Campaign) *rand.Rand {
	return rand.New(rand.NewSource(c.Seed*7_777_793 + 104_729))
}

// seedShipLives lays everyone's pods in the hull and the bunks in the start
// room, all people from one seeded source in pod order: the first
// expedition_sleepers are the ship's own crew (of this expedition), the rest
// roll their origin. A human run begins with nobody awake (after play,
// 2026-11-28); crew given here (none now) would get lives first.
func seedShipLives(c *campaign.Campaign, h *ship.Hull, lvl *world.Level, crew []*ecs.Entity) {
	if !livesRun(c) || lvl == nil {
		return
	}
	rng := livesRNG(c)
	for _, e := range crew {
		if e.Blueprint != personBlueprint {
			continue
		}
		lives.Apply(e, lives.Roll(rng, lives.OriginExpedition))
	}
	for _, at := range h.BunkSpots() {
		if bed, err := factory.Create("bed", at[0], at[1], at[2]); err == nil {
			lvl.AddEntity(bed)
		}
	}
	n := lives.Get().Sleepers
	opts, setupN, setup := setupRoll(c)
	if setup {
		n = setupN // the vessel's crew size: how many pods are full
	}
	if n > h.MaxPods() {
		log.Printf("[lives] %d sleepers, the hull holds %d pods", n, h.MaxPods())
	}
	seedShield(lvl, h)   // the transit shield (FTL plan, stage 4)
	seedDrive(lvl, h)    // the FTL drive and the auxiliary generator (expedition plan, stage 0)
	seedVat(lvl, h)      // the starting algae vat (farming plan, decision 7)
	seedSuitRack(lvl, h) // the suit rack, its suits stowed (hull breach plan, decision 4)
	seedStowed(c, lvl)   // what the vessel's racks and stacks hold (expedition plan, stage 2)
	for i, at := range h.PodSpots(n) {
		var p components.Person
		if setup {
			p = lives.RollWith(rng, opts) // all of this expedition, leaning (expedition plan, stage 1)
		} else {
			origin := ""
			if i < lives.Get().ExpeditionSleepers {
				origin = lives.OriginExpedition // the ship's own crew
			}
			p = lives.Roll(rng, origin)
		}
		pod, err := factory.Create(stasisPodBlueprint, at[0], at[1], at[2])
		if err != nil {
			log.Printf("[lives] pod: %v", err)
			return
		}
		components.StasisPodOf(pod).Sleeper = &p
		setPodSprite(pod)
		lvl.AddEntity(pod)
	}
	seedEnviroLocker(lvl, h) // the suit locker, beside the rack (enviro outfit plan)
}

// setPodSprite draws the pod full or empty.
func setPodSprite(pod *ecs.Entity) {
	sp := components.StasisPodOf(pod)
	if sp == nil || !pod.HasComponent(components.Appearance) {
		return
	}
	ac := pod.GetComponent(components.Appearance).(*components.AppearanceComponent)
	ac.SpriteX, ac.SpriteY = podFullSpriteX, podSpriteY
	if sp.Sleeper == nil {
		ac.SpriteX = podEmptySpriteX
	}
}

// pods is the ship's stasis pods, in level order.
func (sh *playerShip) pods() []*ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, e := range lvl.StaticEntities {
		if components.StasisPodOf(e) != nil {
			out = append(out, e)
		}
	}
	return out
}

// shipOfPod is the ship pod stands aboard, nil when it is on none.
func (wm *WorldManager) shipOfPod(pod *ecs.Entity) *playerShip {
	if wm == nil || pod == nil {
		return nil
	}
	for _, sh := range wm.ships {
		for _, p := range sh.pods() {
			if p == pod {
				return sh
			}
		}
	}
	return nil
}

// isShipPod reports whether pod stands aboard one of the player's ships.
func (wm *WorldManager) isShipPod(pod *ecs.Entity) bool { return wm.shipOfPod(pod) != nil }

// SleepersLeft is how many pods aboard the ship in view still hold someone.
// The end of a run asks every ship instead (runOver).
func (wm *WorldManager) SleepersLeft() int { return wm.viewedShip().sleepersLeft() }

// sleepersLeft is how many of the ship's pods still hold someone.
func (sh *playerShip) sleepersLeft() int {
	n := 0
	for _, p := range sh.pods() {
		if components.StasisPodOf(p).Sleeper != nil {
			n++
		}
	}
	return n
}

// wakeReason is why pod cannot be woken now ("" when it can).
func (wm *WorldManager) wakeReason(pod *ecs.Entity) string {
	sp := components.StasisPodOf(pod)
	switch {
	case sp == nil:
		return "not a stasis pod"
	case sp.Sleeper == nil:
		return "the pod is empty" // DRAFT
	case !wm.isShipPod(pod) && !wm.isFoundPod(pod):
		return "the pod is not aboard the ship" // DRAFT
	case wm.Campaign != nil && wm.Campaign.Observer:
		return "an observer run commands no one" // DRAFT
	case sp.Unpowered && !wm.emergencyRelease(wm.shipOfPod(pod)):
		return noPowerPod // DRAFT
	case wm.podAirless(pod):
		return noAirPod // DRAFT
	case wm.stepsOutAirless(pod):
		return noAirStart
	}
	if wm.isFoundPod(pod) {
		// Woken into the landing party, where it stands: someone of the
		// player's must be there to open it (expedition plan, stage 3).
		if !isStaffed(wm.site()) {
			return "nobody of yours is here to open it" // DRAFT
		}
		return ""
	}
	// The awake limit is the pod's ship's.
	if sh := wm.shipOfPod(pod); sh.awakeLimit() > 0 && len(sh.colonists()) >= sh.awakeLimit() {
		return fmt.Sprintf("the ship holds %d awake; beam someone down first", sh.awakeLimit()) // DRAFT
	}
	return ""
}

// WakeSleeper wakes the sleeper in pod: they become a colonist of the ship
// on a free tile beside the pod, with the name, look and life they slept
// with, and the pod is left empty.
func (wm *WorldManager) WakeSleeper(pod *ecs.Entity) (*ecs.Entity, error) {
	if r := wm.wakeReason(pod); r != "" {
		return nil, fmt.Errorf("%s", r)
	}
	if wm.isFoundPod(pod) {
		return wm.wakeFoundPod(pod)
	}
	return wm.wakePod(pod)
}

// wakeSleeperForced wakes the pod's sleeper whatever the ship's cap on the
// awake (a pod failing mid-hop: FTL plan, stage 4).
func (wm *WorldManager) wakeSleeperForced(pod *ecs.Entity) (*ecs.Entity, error) {
	if sp := components.StasisPodOf(pod); sp == nil || sp.Sleeper == nil || !wm.isShipPod(pod) {
		return nil, fmt.Errorf("no sleeper aboard in that pod")
	}
	return wm.wakePod(pod)
}

// wakePod wakes the pod's sleeper (checked by the caller) aboard the pod's
// ship.
func (wm *WorldManager) wakePod(pod *ecs.Entity) (*ecs.Entity, error) {
	sp := components.StasisPodOf(pod)
	sh := wm.shipOfPod(pod)
	lvl := sh.level()
	// They step out into the start room, where the hold and the bunks are
	// (their pod's room may be sealed by rubble until someone digs).
	cx, cy, cz := sh.hull().Center()
	x, y, z := freeLandingTile(lvl, cx, cy, cz)
	var e *ecs.Entity
	if len(sp.Body) > 0 {
		// Back from a stasis of their own (stage 1 of the FTL plan): the
		// same person, their clocks moved on by the time asleep.
		if e = wakeBody(sp); e == nil {
			return nil, fmt.Errorf("the pod's sleeper could not be woken") // DRAFT
		}
		if pc, ok := entityPos(e); ok {
			pc.SetPosition(x, y, z)
		} else {
			e.AddComponent(&rlcomponents.PositionComponent{X: x, Y: y, Z: z})
		}
		tagColonistSettlement(e, sh.name())
	} else {
		var err error
		if e, err = factory.Create(personBlueprint, x, y, z); err != nil {
			return nil, err
		}
		tagColonistSettlement(e, sh.name())
		lives.Apply(e, *sp.Sleeper)
		// Made aboard, they wake in uniform: the outfit they were made in
		// goes straight into the ship's suit locker (enviro_outfit_plan.md,
		// decision 5). A ship with no locker (an older save's) leaves it on.
		if sc := sh.enviroLocker(); sc != nil {
			workerai.StowOutfit(e, sc)
		}
	}
	if sp.Unpowered {
		message.PostMessage(wm.shipWord(sh), "With no one else awake, the pod is opened by its manual release.") // DRAFT
	}
	sp.Sleeper, sp.Body, sp.Since = nil, nil, 0
	setPodSprite(pod)
	lvl.AddEntity(e)
	// The mission's place found while they slept (stage 3).
	missionOnWake(wm.Campaign, e)
	message.PostMessage(wm.shipWord(sh), fmt.Sprintf("%s wakes from stasis.", colonistName(e))) // DRAFT
	return e, nil
}

// graveReach is how far from where someone died a grave marker may go when
// that tile cannot hold one.
const graveReach = 8

// canHoldGrave reports whether a marker can stand at (x, y, z): a floor that
// is not water or space, no solid wall, no structure or item there already.
func canHoldGrave(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.Floor.IsEmpty() || t.IsSolid() || t.IsWater() || world.IsSpaceTile(t) {
		return false
	}
	var at []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &at)
	for _, e := range at {
		if e.HasComponent(rlcomponents.Inanimate) || e.HasComponent(rlcomponents.Item) {
			return false
		}
	}
	return true
}

// graveSpot is where a marker for someone who died at (x, y, z) goes: that
// tile if it can hold one, else the nearest that can within graveReach on
// the same level (ring by ring, in a fixed order), else none (ok false).
func graveSpot(level *world.Level, x, y, z int) (int, int, bool) {
	if canHoldGrave(level, x, y, z) {
		return x, y, true
	}
	for r := 1; r <= graveReach; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if absI(dx) != r && absI(dy) != r {
					continue
				}
				if canHoldGrave(level, x+dx, y+dy, z) {
					return x + dx, y + dy, true
				}
			}
		}
	}
	return 0, 0, false
}

// leaveGrave puts a grave marker for the dead person e on level, holding who
// they were and when, where and how they died. Nothing for one with no life
// (a robot, another race) or where no tile near can hold one.
func (s *MainState) leaveGrave(level *world.Level, e *ecs.Entity, place, cause string) *ecs.Entity {
	if components.LifeOf(e) == nil || level == nil {
		return nil
	}
	pc, ok := entityPos(e)
	if !ok {
		return nil
	}
	x, y, found := graveSpot(level, pc.GetX(), pc.GetY(), pc.GetZ())
	if !found {
		log.Printf("[lives] no tile near %d,%d,%d holds %s's grave", pc.GetX(), pc.GetY(), pc.GetZ(), colonistName(e))
		return nil
	}
	g, err := factory.Create(graveMarkerBlueprint, x, y, pc.GetZ())
	if err != nil {
		log.Printf("[lives] grave: %v", err)
		return nil
	}
	gc := components.GraveOf(g)
	gc.Person = lives.PersonOf(e)
	gc.Place, gc.Cause = place, cause
	if s.campaign != nil {
		gc.Died = history.FormatDate(s.campaign.StarDate)
	}
	level.AddEntity(g)
	return g
}

// lifeWho is a person's clause in their Legends line: ", 34, of this
// expedition,".
func lifeWho(l *components.LifeComponent) string {
	if l == nil {
		return ""
	}
	return fmt.Sprintf(", %d, of %s,", l.Age, lowerFirst(lives.OriginName(l.Origin))) // DRAFT
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// wakeReason is the inspector's: "" when the player may wake the pod's
// sleeper from here, else why not; ordersHere false (observer) is a reason.
func (s *MainState) wakeReason(pod *ecs.Entity) string {
	if s.wm == nil || !s.ordersHere() {
		return "no one here takes orders" // DRAFT
	}
	return s.wm.wakeReason(pod)
}

// wakeFromInspector wakes the pod's sleeper and opens the inspector's pod
// again (now empty); a refusal goes to the message log.
func (s *MainState) wakeFromInspector(pod *ecs.Entity) {
	if s.wm == nil {
		return
	}
	if _, err := s.wm.WakeSleeper(pod); err != nil {
		message.PostMessage("Ship", "Cannot wake: "+err.Error()) // DRAFT
	}
	if s.inspector != nil && s.inspector.Visible {
		s.inspector.Refresh(s.campaign, s.level)
	}
}

// lifeLines is the Life page of what e is, for the inspector: a person's
// own, a sleeper's in a pod, a grave's dead. nil for anything else.
func lifeLines(e *ecs.Entity) []string {
	if l := components.LifeOf(e); l != nil {
		return lives.Lines(lives.Page(colonistName(e), l))
	}
	if sp := components.StasisPodOf(e); sp != nil {
		if sp.Sleeper == nil {
			return []string{"Empty. Its sleeper is awake."} // DRAFT
		}
		head := []string{"Asleep: " + sp.Sleeper.Name} // DRAFT
		if sp.Unpowered {
			head = append(head, "No power: "+noPowerPod+".") // DRAFT
		}
		return append(append(head, sleeperPreview(sp.Sleeper)...),
			append([]string{""}, lives.Lines(lives.Page(sp.Sleeper.Name, &sp.Sleeper.Life))...)...)
	}
	if g := components.GraveOf(e); g != nil {
		head := "Here lies " + g.Person.Name + "." // DRAFT
		died := "Died"                             // DRAFT
		if g.Died != "" {
			died += " " + lowerFirst(g.Died)
		}
		if g.Place != "" {
			died += " on " + g.Place
		}
		died += g.Cause + "."
		return append([]string{head, died, ""}, lives.Lines(lives.Page(g.Person.Name, &g.Person.Life))...)
	}
	return nil
}

// unitLifeLines is a person's Life page for the unit modal's life section,
// wrapped to its column; nil for one with no life.
func unitLifeLines(e *ecs.Entity) []string {
	var out []string
	// Wounds stage 1: the wounds first, then the life.
	if wl := woundLines(e); len(wl) > 0 {
		for _, line := range wl {
			out = append(out, wrapLines(line, 11, 290)...)
		}
		out = append(out, "")
	}
	l := components.LifeOf(e)
	if l == nil {
		return out
	}
	for _, line := range lives.Lines(lives.Page(colonistName(e), l)) {
		if line == "" {
			out = append(out, "")
			continue
		}
		out = append(out, wrapLines(line, 11, 290)...)
	}
	return out
}

// tutorialHeldHour is the hour the guided first landing holds everyone's day
// at: midday, inside every job's day shift for early and late risers alike
// (a late riser's 8-to-18 job starts at 11, an early cook's ends at 14), so
// nobody woken in the tutorial goes straight to bed. A guard on the night
// shift is the one exception. TestTutorialHeldHourInEveryDayShift checks it.
const tutorialHeldHour = 12

// campaignHour is the hour (0 to 23) of the campaign's clock now: the hour
// people's days run by, not a level's lighting hour and not the tutorial's
// held hour.
func campaignHour(c *campaign.Campaign) int { return lives.HourOf(c.StarTick) }

// setLivesClock points the people's day at this campaign's clock and caps
// (colonist lives, stage 1); with no campaign there is no day.
func setLivesClock(c *campaign.Campaign) {
	setWoundNews(c)
	if c == nil {
		lives.Now, lives.JobCap, lives.Paused, lives.HeldHour, lives.OnMoment, lives.OnTrouble = nil, nil, nil, nil, nil, nil
		return
	}
	lives.Paused = nil
	// The guided first landing holds a working hour (jobs apply) until its
	// workbench step releases it; the hold is saved with its progress.
	lives.HeldHour = func() (int, bool) {
		if t := c.Tutorial; t.Active() && t.ClockHeld {
			return tutorialHeldHour, true
		}
		return 0, false
	}
	setLivesMoments(c)
	lives.Now = func() int { return int(c.StarDate)*lives.TicksPerDay + c.StarTick }
	lives.JobCap = func(job string) int { return c.JobCaps[job] }
}

// sawDeath gives every person within the death radius of a death on the
// level the saw-a-death mood (stage 1).
func sawDeath(level *world.Level, dead *ecs.Entity) {
	if lives.Now == nil || level == nil {
		return
	}
	pc, ok := entityPos(dead)
	if !ok {
		return
	}
	r := lives.Get().Day.DeathRadius
	now := lives.Now()
	for _, e := range level.Entities {
		l := components.LifeOf(e)
		if l == nil || e == dead || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		epc, ok := entityPos(e)
		if !ok || epc.GetZ() != pc.GetZ() || absI(epc.GetX()-pc.GetX()) > r || absI(epc.GetY()-pc.GetY()) > r {
			continue
		}
		lives.AddMood(l, lives.MoodSawDeath, now)
	}
}

// unitJob is a person's job section in the unit modal (stage 1): the open
// jobs as buttons with how many hold each and its cap, the current one
// marked; letting them choose again; the cap of their job; the draft.
func (s *MainState) unitJob(e *ecs.Entity) ([]string, []gui.UnitAction) {
	l := components.LifeOf(e)
	if l == nil || s.level == nil || s.MainSettlement == nil {
		return nil, nil
	}
	sname := s.MainSettlement.Name
	lines := []string{"— Job —"} // DRAFT
	var acts []gui.UnitAction
	for _, j := range workerai.OpenJobs(s.level) {
		n := workerai.JobHolders(s.level, sname, j.ID, nil)
		label := fmt.Sprintf("%s · %d", j.Name, n)
		if c := s.jobCap(j.ID); c > 0 {
			label += fmt.Sprintf(" of %d", c) // DRAFT
		}
		mark := "   "
		if j.ID == l.Job {
			mark = "> "
		}
		acts = append(acts, gui.UnitAction{ID: "job:" + j.ID, Label: mark + label, Enabled: true})
	}
	if l.JobSetBy != "" {
		acts = append(acts, gui.UnitAction{ID: "job:auto", Label: "[ Let them choose their job ]", Enabled: true}) // DRAFT
	}
	if j := lives.Get().Job(l.Job); j != nil {
		acts = append(acts,
			gui.UnitAction{ID: "cap-:" + j.ID, Label: "[ Fewer " + j.Name + " places ]", Enabled: true}, // DRAFT
			gui.UnitAction{ID: "cap+:" + j.ID, Label: "[ More " + j.Name + " places ]", Enabled: true})  // DRAFT
	}
	if l.Drafted {
		acts = append(acts, gui.UnitAction{ID: "draft", Label: "[ Stand down ]", Enabled: true}) // DRAFT
	} else {
		acts = append(acts, gui.UnitAction{ID: "draft", Label: "[ Draft to fight ]", Enabled: true}) // DRAFT
	}
	// Reusable pods (FTL plan, stage 1): aboard, back into stasis when a pod
	// is free.
	if s.wm != nil && (s.wm.canSleep(e) || s.wm.dreadsPods(e) && s.wm.IsShipEntity(e)) {
		if s.wm.goingToPod(e) {
			acts = append(acts, gui.UnitAction{ID: "stasis", Label: "[ On the way to a pod ]"}) // DRAFT
		} else {
			why := s.wm.stasisReason(e)
			label := "[ Return to stasis ]" // DRAFT
			if why != "" {
				label = "[ Return to stasis: " + why + " ]" // DRAFT
			}
			acts = append(acts, gui.UnitAction{ID: "stasis", Label: label, Enabled: why == ""})
		}
	}
	return lines, acts
}

// jobCap is the campaign's cap on a job (0: none).
func (s *MainState) jobCap(job string) int {
	if s.campaign == nil {
		return 0
	}
	return s.campaign.JobCaps[job]
}

// onJobAction answers a job section button (true when id was one), and
// shows the modal again.
func (s *MainState) onJobAction(e *ecs.Entity, id string) bool {
	l := components.LifeOf(e)
	kind, arg, _ := strings.Cut(id, ":")
	if l == nil || (kind != "job" && kind != "cap+" && kind != "cap-" && kind != "draft" && kind != "stasis") {
		return false
	}
	switch kind {
	case "job":
		if arg == "auto" {
			workerai.SetJob(e, "")
		} else {
			workerai.SetJob(e, arg)
		}
	case "cap+", "cap-":
		if s.campaign != nil {
			if s.campaign.JobCaps == nil {
				s.campaign.JobCaps = map[string]int{}
			}
			c := s.campaign.JobCaps[arg]
			if kind == "cap+" {
				if c > 0 {
					c++
				}
			} else {
				if c == 0 {
					c = max(1, workerai.JobHolders(s.level, s.MainSettlement.Name, arg, nil))
				} else if c > 1 {
					c--
				}
			}
			s.campaign.JobCaps[arg] = c
			if c == 0 {
				delete(s.campaign.JobCaps, arg)
			}
		}
	case "draft":
		setDrafted(e, !l.Drafted)
	case "stasis":
		if s.wm != nil {
			if err := s.wm.SendToStasis(e); err != nil {
				message.PostMessage("Ship", "Cannot go into stasis: "+err.Error()) // DRAFT
			} else {
				message.PostMessage("Ship", colonistName(e)+" goes to a stasis pod.") // DRAFT
			}
		}
	}
	s.openColonistModal(e)
	return true
}

// setDrafted drafts a person (the day set aside, fights; a mood hit for a
// non-guard) or stands them down.
func setDrafted(e *ecs.Entity, on bool) {
	l := components.LifeOf(e)
	if l == nil || l.Drafted == on {
		return
	}
	l.Drafted = on
	now := 0
	if lives.Now != nil {
		now = lives.Now()
	}
	if on && l.Job != "guard" {
		lives.AddMood(l, lives.MoodDrafted, now)
	}
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil &&
		!wc.CurrentTask.Completed && wc.CurrentTask.Interruptible {
		wc.CurrentTask.ReQueue()
		wc.CurrentTask = nil
	}
	if on {
		message.PostMessage("Orders", colonistName(e)+" is drafted.") // DRAFT
	} else {
		message.PostMessage("Orders", colonistName(e)+" stands down.") // DRAFT
	}
}

// Stage 2: grief and moments.

// grieve gives everyone who held the dead person as a friend or better
// their grief (by closeness, loyal doubling it), on every ship and every
// loaded world, and drops their tie to the dead; a message names each
// mourner.
func (wm *WorldManager) grieve(dead *ecs.Entity) {
	if wm == nil || lives.Now == nil {
		return
	}
	id := components.EnsureStableID(dead)
	name := colonistName(dead)
	now := lives.Now()
	var levels []*MainState
	for _, sh := range wm.ships {
		levels = append(levels, sh.ms)
	}
	for _, ms := range wm.loaded {
		levels = append(levels, ms)
	}
	for _, ms := range levels {
		if ms == nil || ms.level == nil {
			continue
		}
		for _, e := range ms.level.Entities {
			l := components.LifeOf(e)
			if l == nil || e == dead || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			// Kin first (stage 4): a partner, child or parent stops them
			// working for a while and lingers for weeks; a sibling is a close
			// friend's grief.
			if k := lives.KinOf(l, id); k != nil && !k.Dead {
				k.Dead = true
				if k.Rel != lives.RelSibling {
					g := lives.Get().Family.KinGrief
					lives.AddMoodLabelled(l, lives.MoodKinGrief+":"+id, "Grieving "+name+", their "+lives.RelName(k.Rel), g.Value, g.Ticks, now) // DRAFT
					l.Withdrawn = max(l.Withdrawn, now+g.Withdrawn)
					emotes.Set(e, emotes.HeartBroken, 15, 3)
					message.PostMessage("Crew", fmt.Sprintf("%s is lost in grief for %s.", colonistName(e), name)) // DRAFT
					lives.Forget(l, id)
					continue
				}
				if t := lives.TieOf(l, id); t != nil {
					t.Opinion = max(t.Opinion, 70) // a sibling grieves as for a close friend
				} else {
					lives.Meet(l, id, name).Opinion = 70
				}
			}
			t := lives.TieOf(l, id)
			if t == nil {
				continue
			}
			if v, ticks, ok := lives.GriefFor(l, t); ok {
				lives.AddMoodLabelled(l, lives.MoodGrief+":"+id, "Grieving "+name, v, ticks, now) // DRAFT
				emotes.Set(e, emotes.HeartBroken, 10, 2)
				message.PostMessage("Crew", fmt.Sprintf("%s grieves for %s.", colonistName(e), name)) // DRAFT
			}
			lives.Forget(l, id)
		}
	}
}

// setLivesMoments points the moment hook at this campaign's Legends and
// the message log.
func setLivesMoments(c *campaign.Campaign) {
	if c == nil {
		lives.OnMoment, lives.OnTrouble = nil, nil
		return
	}
	lives.OnTrouble = func(kind, a, b string) {
		switch kind {
		case lives.TroubleArgument:
			message.PostMessage("Crew", fmt.Sprintf("%s and %s argue.", a, b)) // DRAFT
		case lives.TroubleBrawl:
			message.PostMessage("Crew", fmt.Sprintf("%s and %s come to blows.", a, b)) // DRAFT
			c.RecordLive("brawl", nil, map[string]string{"a": a, "b": b})
		case lives.TroubleWithdraw:
			message.PostMessage("Crew", fmt.Sprintf("%s has had enough and keeps to themselves.", a)) // DRAFT
		case lives.TroubleBinge:
			message.PostMessage("Crew", fmt.Sprintf("%s eats to forget.", a)) // DRAFT
		case lives.TroubleSmash:
			message.PostMessage("Crew", fmt.Sprintf("%s lashes out and breaks something.", a)) // DRAFT
		}
	}
	lives.OnMoment = func(moment, a, b string) {
		vars := map[string]string{"a": a, "b": b}
		switch moment {
		case lives.TieCloseFriend:
			message.PostMessage("Crew", fmt.Sprintf("%s and %s are close friends now.", a, b)) // DRAFT
			c.RecordLive("became_close_friends", nil, vars)
		case lives.TieEnemy:
			message.PostMessage("Crew", fmt.Sprintf("%s and %s are enemies now.", a, b)) // DRAFT
			c.RecordLive("became_enemies", nil, vars)
		}
	}
}

// previewLevel is the level a sleeper's job lean is weighed on (the ship);
// set by the inspector's opener.
var previewLevel *world.Level

// sleeperPreview is what a sleeper would be awake (after play: the player
// chooses who to wake): their stats and health with their traits applied,
// and the job they would lean to aboard.
func sleeperPreview(p *components.Person) []string {
	e := factory.GetBlueprint(personBlueprint)
	if e == nil {
		return nil
	}
	e.Blueprint = personBlueprint
	e.AddComponent(&rlcomponents.DescriptionComponent{Name: p.Name})
	lives.Apply(e, *p)
	var out []string
	if sc, ok := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent); ok {
		line := fmt.Sprintf("Str %d  Dex %d  Int %d", sc.Str, sc.Dex, sc.Int) // DRAFT
		if hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent); ok {
			line += fmt.Sprintf("  Health %d", hc.MaxHealth) // DRAFT
		}
		out = append(out, line)
	}
	if previewLevel != nil {
		out = append(out, "Would lean to: "+lives.JobName(workerai.LeanJob(previewLevel, e, components.LifeOf(e)))) // DRAFT
	}
	return out
}
