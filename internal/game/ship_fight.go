package game

import (
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The ship fight (docs/brainstorm/ship_combat_plan.md, stage 1, piece 2a).
// Fight at Contact holds the ship met beside the player's, her deck built
// as a boarding builds it, and nobody goes aboard. The player's guns fire
// on her as they do on a derelict (ship_guns.go); she fires back by the
// numbers of her class (generation.json travel.stations.guns rivals),
// slower as her crew is hurt. The player fires or holds, and may try to
// break off. The crew do the rest unasked: everyone awake puts the enviro
// outfit on and stows it after, someone is called to the guns and someone
// to patch, and each hole gets a Patch order. A hit on the player's ship
// takes hull, opens holes and wounds whoever is near; it destroys nothing.
// What the player's guns are aimed at is fight_aim.go, and who else is
// called fight_crew.go.
//
// Nothing here runs without a saved fight (Campaign.Fight), and every roll
// is from a source of its own, never the shared one.

// jobPatcher is the job called to patch a fight's holes.
const jobPatcher = "labourer"

func fightCfg() campaign.FightConfig { return gunsCfg().Fight }

// fighting reports sh in a fight.
func (wm *WorldManager) fighting(sh *playerShip) bool {
	return sh != nil && sh.rec != nil && wm.Campaign.Fight.On() && wm.Campaign.Fight.ShipID == sh.rec.ID
}

// beaten reports a ship of the player's with no hull left: the one place
// that says what that is. Her guns are still, she cannot leave until some
// hull is mended, and whoever beat her goes. Beaten in a fight she comes
// apart unless some is mended in time (ship_lost.go); one with no hull for
// another reason (a wreck reclaimed) stays as she is.
func (wm *WorldManager) beaten(sh *playerShip) bool { return sh.record().Crippled() }

// stayReason is why sh cannot leave where she is ("" when she can).
func (wm *WorldManager) stayReason(sh *playerShip) string {
	switch {
	case wm.fighting(sh):
		return "in a fight: break off first" // DRAFT
	case sh != nil && wm.beaten(sh):
		return "no hull left: mend some of it first" // DRAFT
	}
	return ""
}

// mayMove reports that sh, told to stay, may still go to locID: in a fight
// only beside the other ship; with no hull left, to anything at her place.
func (wm *WorldManager) mayMove(sh *playerShip, locID string, deck bool) bool {
	if wm.fighting(sh) {
		return locID == wm.Campaign.Fight.EnemyID
	}
	return deck || locID == sh.rec.LocationID
}

// heldBeside is the deck of the ship sh is fighting, or crippled and still
// holds; "" for none. A load puts sh beside her again.
func (wm *WorldManager) heldBeside(sh *playerShip) string {
	c, f := wm.Campaign, wm.Campaign.Fight
	if f == nil || sh == nil || f.ShipID != sh.rec.ID || !f.On() && f.Ended != campaign.FightCrippled {
		return ""
	}
	if e := c.ShipByID(f.EnemyID); e == nil || e.Fleet == nil || e.Fleet.BoardedAt == "" || e.Fleet.BoardedAt != sh.rec.LocationID {
		return ""
	}
	return f.EnemyID
}

// fightOffer is what Fight at Contact would do: why not (DRAFT, "" when it
// may be chosen), and who would be woken for it, the one for the guns first.
type fightOffer struct {
	why  string
	wake []*ecs.Entity // pods
}

// fightOffer looks at the ship that met e.
func (wm *WorldManager) fightOffer(e *campaign.Encounter) fightOffer {
	sh := wm.encounterShip(e)
	no := func(why string) fightOffer { return fightOffer{why: why} }
	if _, ok := wm.Campaign.FightWith(e); !ok {
		if e.Mothership {
			return no("a mothership is past these guns") // DRAFT
		}
		return no("she cannot be fought") // DRAFT
	}
	switch {
	case sh.level() == nil || len(sh.guns()) == 0:
		return no("no guns aboard") // DRAFT
	case sh.rec.DriveDown():
		return no("no power for the guns") // DRAFT
	case wm.beaten(sh):
		return no("no hull left to fight with") // DRAFT
	case !sh.anyFed():
		return no("no munitions aboard") // DRAFT
	}
	if out, of := sh.gunsOut(); out == of {
		return no("every gun is knocked out: the Engineer mends them") // DRAFT
	}
	guns, patch := 0, 0
	for _, p := range sh.colonists() {
		if workerai.CanAnswer(sh.level(), p, jobGunner) {
			guns++
		}
		if workerai.CanAnswer(sh.level(), p, jobPatcher) {
			patch++
		}
	}
	if x, y, z := sh.hull().Center(); guns == 0 && !workerai.PostWalkable(sh.level(), x, y, z, jobGunner) {
		return no("no way to a gun: it is behind rubble, dig it out first") // DRAFT
	}
	var o fightOffer
	if guns == 0 {
		p := wm.bestSleeper(sh, jobGunner, nil)
		if p == nil {
			return no("nobody awake can man a gun, and nobody can be woken") // DRAFT
		}
		o.wake = append(o.wake, p)
		patch++ // the one woken for the guns is not the one to patch
	}
	if patch < 2 {
		if p := wm.bestSleeper(sh, jobPatcher, o.wake); p != nil && sh.roomAwake(len(o.wake)+1) {
			o.wake = append(o.wake, p)
		}
	}
	return o
}

// roomAwake reports whether n more may be awake aboard sh.
func (sh *playerShip) roomAwake(n int) bool {
	return sh.awakeLimit() <= 0 || len(sh.colonists())+n <= sh.awakeLimit()
}

// bestSleeper is the pod aboard sh of the grown sleeper best suited to job
// who can be woken, but one of not; nil for none.
func (wm *WorldManager) bestSleeper(sh *playerShip, job string, not []*ecs.Entity) *ecs.Entity {
	j := lives.Get().Job(job)
	var best *ecs.Entity
	bestRank := -1
	for _, pod := range sh.pods() {
		if wm.wakeReason(pod) != "" || len(not) > 0 && not[0] == pod {
			continue
		}
		p := components.StasisPodOf(pod).Sleeper
		if p.Life.Born != 0 && lives.StageOf(&p.Life, stasisNow()) != lives.StageAdult {
			continue
		}
		rank := 100 + p.StatBonus[j.Stat]
		if p.Life.Job == job {
			rank += 1000
		}
		for _, t := range p.Life.Traits {
			for _, want := range j.Traits {
				if t == want {
					rank += 3
				}
			}
		}
		if rank > bestRank {
			best, bestRank = pod, rank
		}
	}
	return best
}

// startFight answers the pending encounter with Fight: whoever is wanted is
// woken, the other ship is held alongside with her deck built, the guns are
// ordered to fire, and the ship that met her comes into view with the guns'
// panel open. It returns the ship's state to go to, nil when it is the one
// on screen.
func (wm *WorldManager) startFight() (*MainState, error) {
	c := wm.Campaign
	e := c.Encounter
	if !e.Pending() {
		return nil, fmt.Errorf("no encounter awaits an answer")
	}
	offer := wm.fightOffer(e)
	if offer.why != "" {
		return nil, fmt.Errorf("%s", offer.why)
	}
	sh := wm.encounterShip(e)
	if e.ShipID == "" {
		e.ShipID = sh.rec.ID
	}
	turns := c.FightTurns(e)
	if _, err := c.AnswerEncounter(campaign.AnswerFight); err != nil {
		return nil, err
	}
	if turns {
		wm.markHostile(e.Faction)
	}
	wm.view.ship = sh.rec.ID
	if err := wm.travel(sh, e.BoardingID); err != nil {
		c.Fight = nil // never begun
		return nil, err
	}
	wm.fastForward = false
	sh.emergencies = map[string]emergency{} // whatever is wrong already is told
	sh.firstLoad = map[[3]int]bool{}
	for _, g := range sh.guns() {
		sh.firstLoad[placeOf(g)] = gunsCfg().Kinds[g.Blueprint].Loaded
	}
	loc := c.Locations[e.BoardingID]
	wm.report(sh, wm.shipWord(sh), fmt.Sprintf("Fighting the %s.", loc.Name), true) // DRAFT
	for _, pod := range offer.wake {
		if _, err := wm.WakeSleeper(pod); err != nil {
			log.Printf("[fight] wake: %v", err)
		}
	}
	for _, p := range sh.colonists() {
		workerai.GetUp(sh.level(), p)
	}
	fspath.ResetFrameCounter() // the call to the guns is not to wait for want of a route this frame
	if why := wm.orderFire(sh); why != "" {
		log.Printf("[fight] the guns do not fire: %s", why)
	}
	wm.lookAfterCrew(sh)

	if sh.ms == wm.host {
		wm.EndView()
		sh.ms.openFightPanel()
		return nil, nil
	}
	ms, err := wm.EnterShip()
	if err == nil {
		ms.openFightPanel()
	}
	return ms, err
}

// openFightPanel opens the guns' panel on this ship's first gun.
func (s *MainState) openFightPanel() {
	if guns := s.wm.shipOfState(s).guns(); len(guns) > 0 {
		s.openGunPanel(guns[0])
	}
}

// stepFight is one tick of the fight sh is in, or of the clearing up after
// it: at each look of the stations' (after the guns, stepGuns) her crew see
// to themselves, the other ship loads and fires, and whoever has had enough
// or is trying to leave is settled. live is the level on screen.
func (wm *WorldManager) stepFight(sh *playerShip, live *MainState) {
	f := wm.Campaign.Fight
	if f == nil || sh.rec == nil || f.ShipID != sh.rec.ID || sh.level() == nil {
		return
	}
	n := max(stationsCfg().SampleTicks, 1)
	if sh.stationTicks%n != 0 {
		return
	}
	if !f.On() {
		if f.Clearing > 0 {
			wm.noteEmergencies(sh)
		} else {
			sh.emergencies = nil
		}
		wm.clearUp(sh, f, n)
		return
	}
	wm.noteEmergencies(sh)
	f.Ticks += n
	rec, loc, ms := wm.alongside(sh)
	if rec == nil || rec.ID != f.EnemyID {
		wm.endFight(sh, campaign.FightTheyLeft, "She is gone.") // never expected: she is held here DRAFT
		return
	}
	crew, _ := deckCrew(wm.Campaign, loc, ms)
	able := 0
	for _, p := range crew {
		if ableToFight(p) {
			able++
		}
	}
	switch {
	case len(crew) == 0:
		reconcileBoarding(wm.Campaign, loc, ms)
		wm.endFight(sh, campaign.FightTaken, fmt.Sprintf("Nobody aboard the %s is left alive. She is there to be taken.", loc.Name)) // DRAFT
		return
	case rec.Crippled():
		wm.endFight(sh, campaign.FightCrippled, fmt.Sprintf("The %s is crippled: she cannot fire or leave. Send people aboard, finish her from the guns' panel, or go and let her limp away.", loc.Name)) // DRAFT
		return
	case rec.HerEngines() <= 0 && rec.HerGunsLeft(len(f.Load)) == 0:
		wm.endFight(sh, campaign.FightCrippled, fmt.Sprintf("The %s has no guns and no engines left. Send people aboard, finish her from the guns' panel, or go and let her limp away.", loc.Name)) // DRAFT
		return
	case able == 0:
		wm.endFight(sh, campaign.FightCrippled, fmt.Sprintf("Nobody aboard the %s can fight her any more. Send people aboard, finish her from the guns' panel, or go and let her drift away.", loc.Name)) // DRAFT
		return
	}
	wm.lookAfterCrew(sh)

	g := gunsCfg().Rivals[f.Class]
	share := min(float64(able)/float64(max(loc.Boarding.Crew, 1)), 1)
	for i := range f.Load {
		if rec.HerGunOut(i) {
			f.Load[i] = 0
			continue
		}
		if f.Load[i] += float64(n) * share; f.Load[i] < float64(max(g.ReloadTicks, 1)) {
			continue
		}
		f.Load[i] = 0
		f.Shots++
		wm.strikeOurs(sh, g.HullPerHit, live)
		if wm.beaten(sh) {
			wm.endFight(sh, campaign.FightBeaten, fmt.Sprintf("%s has no hull left. The guns are still, and the %s leaves you to it.", upperFirst(wm.theShip(sh)), loc.Name)) // DRAFT
			wm.comeApart(sh)
			return
		}
	}

	cfg := fightCfg()
	if f.Breaking > 0 {
		if f.Breaking -= n; f.Breaking <= 0 {
			f.Breaking = 0
			if wm.fightRoll("break", f.Tries) >= sh.breakFails(f) {
				wm.endFight(sh, campaign.FightBrokeOff, fmt.Sprintf("You broke off: the %s is behind you.", loc.Name)) // DRAFT
				return
			}
			wm.report(sh, wm.shipWord(sh), fmt.Sprintf("The %s stays with you. Try again, or fight on.", loc.Name), false) // DRAFT
		}
	}
	disarmed := rec.HerGunsLeft(len(f.Load)) == 0
	if rec.HerEngines() <= 0 {
		f.Fleeing = 0
	}
	if f.Fleeing > 0 {
		if f.Fleeing -= n; f.Fleeing <= 0 {
			f.Fleeing = 0
			chance := cfg.FleeChance
			if disarmed {
				chance = max(chance, cfg.FleeDisarmed)
			}
			if wm.fightRoll("flee", f.Flights) < chance*rec.HerEngines()/100 {
				wm.endFight(sh, campaign.FightTheyLeft, fmt.Sprintf("The %s got away, holed as she is.", loc.Name)) // DRAFT
				return
			}
		}
	}
	low := float64(rec.HullLeft()) <= cfg.FleeBelow*float64(rec.FullHull())
	if f.Fleeing == 0 && cfg.FleeTicks > 0 && rec.HerEngines() > 0 && (low || disarmed) {
		if f.Flights == 0 {
			wm.report(sh, wm.shipWord(sh), fmt.Sprintf("The %s is trying to get away.", loc.Name), false) // DRAFT
		}
		f.Flights++
		f.Fleeing = cfg.FleeTicks
	}
}

// fightRoll is the nth roll of a kind in the fight under way, 0 to 1: from
// the campaign, the two ships, the day and n, so a reload rolls the same.
func (wm *WorldManager) fightRoll(kind string, n int) float64 {
	c, f := wm.Campaign, wm.Campaign.Fight
	h := fnv.New64a()
	fmt.Fprintf(h, "fight:%s:%d:%s:%s:%d:%d", kind, c.Seed, f.ShipID, f.EnemyID, int(f.Day), n)
	return rand.New(rand.NewSource(int64(h.Sum64()))).Float64()
}

// endFight ends sh's fight as how, line telling it. A ship crippled, or with
// no crew left, stays alongside to be boarded; from any other, sh is back
// over her place and the other ship goes on, as holed as she is. A crippled
// one can be finished from there (ship_finish.go).
func (wm *WorldManager) endFight(sh *playerShip, how, line string) {
	c := wm.Campaign
	clearing := 0
	if len(sh.colonists()) > 0 {
		clearing = max(fightCfg().ClearTicks, 1)
	}
	c.EndFight(how, clearing)
	sh.endBridgeCalls()
	sh.firstLoad = nil
	wm.holdFire(sh, "")
	wm.report(sh, "Alert", line, true)
	if how == campaign.FightCrippled || how == campaign.FightTaken {
		return
	}
	if sh.orbitID == c.Fight.EnemyID {
		if err := wm.switchOrbit(sh, sh.rec.LocationID); err != nil {
			log.Printf("[fight] away from %s: %v", c.Fight.EnemyID, err)
		}
	}
}

// breakOffWhy is why sh cannot try to break off now ("" when she can).
func (wm *WorldManager) breakOffWhy(sh *playerShip) string {
	switch {
	case !wm.fighting(sh):
		return "there is no fight" // DRAFT
	case wm.Campaign.Fight.Breaking > 0:
		return "already trying" // DRAFT
	}
	return ""
}

// orderBreakOff begins a try to break off: the fuel evading costs (what
// there is of it), then break_ticks under fire.
func (wm *WorldManager) orderBreakOff(sh *playerShip) string {
	if why := wm.breakOffWhy(sh); why != "" {
		return why
	}
	f := wm.Campaign.Fight
	hold, owners := storage.ShipProvider{Level: sh.level()}, []string{sh.name()}
	fuel := min(storage.CountResource(hold, owners, "fuel"), f.BreakFuel)
	if fuel > 0 {
		storage.Deduct(hold, owners, map[string]int{"fuel": fuel})
	}
	f.Tries++
	f.Breaking = max(fightCfg().BreakTicks, 1)
	wm.report(sh, wm.shipWord(sh), fmt.Sprintf("Trying to break off, at %d fuel.", fuel), false) // DRAFT
	return ""
}

// strikeOurs lands one hit on sh: the hull it takes, the deck scorched where
// it lands, whoever is near wounded, and one hit in hole_one_in opens the
// hull, with a Patch ordered on each tile of the hole. Nothing aboard is
// destroyed; a sleeper in a pod is safe.
func (wm *WorldManager) strikeOurs(sh *playerShip, hull int, live *MainState) {
	cfg, lvl := gunsCfg(), sh.level()
	hull = pastArmour(hull, sh.armour())
	rng := hitSource(wm.Campaign.Seed, sh.rec)
	deck := hullDeck(lvl)
	if len(deck) == 0 {
		sh.rec.TakeHit(hull, [3]int{})
		return
	}
	at := deck[rng.Intn(len(deck))]
	sh.rec.TakeHit(hull, at)
	if len(cfg.Marks) > 0 && len(entitiesOn(lvl, at)) == 0 {
		addAt(lvl, cfg.Marks[rng.Intn(len(cfg.Marks))], at)
	}
	if live != nil && live == sh.ms {
		lvl.EmitSound(at[0], at[1], at[2], 1, world.SoundTagGunshot, nil)
		showHit(at)
	}
	where := "A hit" // DRAFT
	if r := sh.ms.roomName(at[0], at[1], at[2]); r != "" {
		where = "A hit in the " + strings.ToLower(r) // DRAFT
	}
	hurt := hurtNear(lvl, at, rng, int(wm.Campaign.StarDate), true)
	line := where + "." // DRAFT
	if len(hurt) > 0 {
		line = fmt.Sprintf("%s: %s hurt.", where, strings.Join(hurt, ", ")) // DRAFT
	}
	if cfg.HoleOneIn > 0 && rng.Intn(cfg.HoleOneIn) == 0 {
		holes := openHull(lvl, sh.patchableDeck(deck), at, 1+rng.Intn(max(cfg.HoleTiles, 1)), rng)
		sh.rec.Holes += len(holes)
		for _, h := range holes {
			orderPatch(sh.ms.MainSettlement, lvl, h[0], h[1], h[2], nil)
		}
		if len(holes) > 0 {
			line += " The hull is open there." // DRAFT
		}
	}
	if d := sh.damageStation(at, rng); d != "" {
		line += " " + d
	}
	wm.report(sh, wm.shipWord(sh), line, false)
}

// patchableDeck is the tiles of deck someone aboard sh could stand on once
// the rubble in its doorways is dug out: hull is opened only beside these,
// so every hole can be patched in time (none in the airlock, or in a strip
// behind the pods).
func (sh *playerShip) patchableDeck(deck [][3]int) [][3]int {
	rubble := map[[3]int]bool{}
	x, y, z := sh.hull().Center()
	for _, d := range sh.hull().Doorways() {
		rubble[[3]int{d.X, d.Y, z}] = true
	}
	can := workerai.Walkable(sh.level(), x, y, z, func(x, y, z int) bool { return rubble[[3]int{x, y, z}] })
	var out [][3]int
	for _, t := range deck {
		if can[t] {
			out = append(out, t)
		}
	}
	return out
}

// hurtNear hurts everyone within hurt_reach of a hit at at, and returns the
// names of those hurt: a wound, or for a body that takes none some health.
// On the player's own ship the hit itself never kills.
func hurtNear(lvl *world.Level, at [3]int, rng *rand.Rand, day int, ours bool) []string {
	cfg := fightCfg()
	if len(cfg.HurtKinds) == 0 {
		return nil
	}
	var near []*ecs.Entity
	for _, e := range lvl.Entities {
		if e == nil || e.HasComponent(rlcomponents.Dead) || e.HasComponent(rlcomponents.Inanimate) || !e.HasComponent(rlcomponents.Health) {
			continue
		}
		if x, y, z, ok := entityXYZ(e); ok && z == at[2] && max(abs(x-at[0]), abs(y-at[1])) <= cfg.HurtReach {
			near = append(near, e)
		}
	}
	var out []string
	for _, e := range near {
		if wounds.Takes(e.Blueprint) {
			total := 0
			for _, s := range hurtSeverities {
				total += cfg.HurtSeverity[s]
			}
			if total <= 0 {
				continue
			}
			roll, sev := rng.Intn(total), ""
			for _, s := range hurtSeverities {
				if roll -= cfg.HurtSeverity[s]; roll < 0 {
					sev = s
					break
				}
			}
			wounds.Inflict(e, cfg.HurtKinds[rng.Intn(len(cfg.HurtKinds))], sev, "a hit on the ship", day) // DRAFT
		} else {
			hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
			hc.Health -= cfg.HurtHealth
			if ours {
				hc.Health = max(hc.Health, 1)
			} else if hc.Health <= 0 {
				e.AddComponent(&rlcomponents.DeadComponent{}) // her deck is not stepped: counted dead at once
			}
		}
		out = append(out, colonistName(e))
	}
	return out
}

// hurtSeverities is the wound severities in the order they are rolled.
var hurtSeverities = []string{"minor", "serious", "grave"}

// lookAfterCrew is what sh's crew do in a fight unasked: everyone awake puts
// the enviro outfit on, someone is called to patch, someone to mend, and
// then the bridge and the rest of the guns (fight_crew.go).
func (wm *WorldManager) lookAfterCrew(sh *playerShip) {
	wm.callPatcher(sh)
	wm.callMender(sh)
	wm.callTheRest(sh)
	sh.sendForOutfits(true)
}

// suitQueue is how many of the crew are on their way to the suit locker at
// once. More jam before it: each swaps places with the one ahead in turn
// and nobody gets past whoever stands at it.
const suitQueue = 3

// A try for the outfit that came to nothing is made again after
// suitWaitLooks looks, or suitFarLooks with no way to the locker (rubble,
// which may be dug out).
const (
	suitWaitLooks = 6
	suitFarLooks  = 60
)

// sendForOutfits sends the crew for the enviro outfit (on), or those a fight
// had put it on to stow it, a few at a time, the nearest to the locker first.
func (sh *playerShip) sendForOutfits(on bool) {
	lvl := sh.level()
	at, ok := sh.enviroLockerAt()
	if !ok {
		return
	}
	for e, n := range sh.suitWait {
		if n--; n <= 0 || !sh.has(e) {
			delete(sh.suitWait, e)
		} else {
			sh.suitWait[e] = n
		}
	}
	going := 0
	var send []*ecs.Entity
	for _, e := range sh.colonists() {
		l := components.LifeOf(e)
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		t := wc.CurrentTask
		busy := t != nil && !t.Completed
		if busy && outfitTask(t.Action) {
			going++
			continue
		}
		if l == nil || wc.RogueControlled || workerai.IsDown(e) || sh.suitWait[e] > 0 || busy && task_requests.PlayerSent(t.Action) {
			continue
		}
		if on {
			if workerai.WornEnviro(e) < 4 && workerai.OutfitToHand(lvl, sh.name(), e) {
				send = append(send, e)
			}
			continue
		}
		switch p := placeOf(e); {
		case !l.FightSuit:
		case workerai.WornEnviro(e) == 0:
			l.FightSuit = false
		case lvl.Airless(p[0], p[1], p[2]) || busy && !t.Interruptible: // asleep, or at something: once they are free
		default:
			send = append(send, e)
		}
	}
	far := func(e *ecs.Entity) int {
		p := placeOf(e)
		return max(abs(p[0]-at[0]), abs(p[1]-at[1]))
	}
	sort.SliceStable(send, func(i, j int) bool { return far(send[i]) < far(send[j]) })
	for _, e := range send {
		if going >= suitQueue {
			return
		}
		if sh.suitWait == nil {
			sh.suitWait = map[*ecs.Entity]int{}
		}
		if !sh.canReach(e, at) {
			sh.suitWait[e] = suitFarLooks
			continue
		}
		going++
		sh.suitWait[e] = suitWaitLooks
		if on {
			components.LifeOf(e).FightSuit = true
			workerai.GetUp(lvl, e) // out of bed first
		}
		giveOutfitTask(e, on)
	}
}

// canReach reports whether e could walk to stand beside at.
func (sh *playerShip) canReach(e *ecs.Entity, at [3]int) bool {
	p := placeOf(e)
	for t := range workerai.Walkable(sh.level(), p[0], p[1], p[2], nil) {
		if max(abs(t[0]-at[0]), abs(t[1]-at[1])) <= 1 {
			return true
		}
	}
	return false
}

func outfitTask(a any) bool {
	return a == any(task_requests.OutfitOnAction) || a == any(task_requests.OutfitOffAction)
}

// callPatcher sees to it that someone aboard sh is called to patch while a
// fight goes on or its holes are open.
func (wm *WorldManager) callPatcher(sh *playerShip) {
	if p := sh.patchCalled; p != nil {
		if sh.answers(p, jobPatcher) {
			return
		}
		sh.endPatchCall()
	}
	if sh.patchCallWait > 0 {
		sh.patchCallWait--
		return
	}
	sh.patchCallWait = gunCallLooks - 1
	sh.patchCalled = workerai.CallToWork(sh.level(), sh.name(), jobPatcher, wm.bridgeLast(sh))
	if sh.patchCalled == nil && sh.spareGunner() {
		sh.patchCalled = workerai.CallToWork(sh.level(), sh.name(), jobPatcher, wm.bridgeLast(sh))
	}
	if m := sh.mendCalled; sh.patchCalled == nil && m != nil && sh.holeInReach(m) {
		sh.endMendCall() // air before the rest, with nobody else free
		sh.patchCalled = workerai.CallToWork(sh.level(), sh.name(), jobPatcher)
	}
	if sh.patchCalled != nil {
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("%s stands by to patch.", colonistName(sh.patchCalled)), false) // DRAFT
	}
}

// endPatchCall sends whoever was called to patch back to their own job.
func (sh *playerShip) endPatchCall() {
	if sh.patchCalled != nil {
		workerai.EndCall(sh.patchCalled)
		sh.patchCalled = nil
	}
}

// clearUp is a look, n ticks after the last, once sh's fight is over: the
// holes are patched first, for as long as f.Clearing; then the one called
// goes back to their job, and everyone who suited up for the fight stows
// their outfit. Damage is mended for as long too, and does not keep anyone
// in an outfit.
func (wm *WorldManager) clearUp(sh *playerShip, f *campaign.Fight, n int) {
	lvl := sh.level()
	if f.Clearing > 0 {
		f.Clearing = max(f.Clearing-n, 0)
		if f.Clearing > 0 && (sh.patchesOpen() || len(sh.air.in) > 0) {
			wm.callPatcher(sh)
			wm.callMender(sh)
			return
		}
		if f.Clearing > 0 && sh.damaged() {
			wm.callMender(sh) // the damage is mended while the rest stow
		} else {
			f.Clearing = 0
		}
	}
	if f.Clearing == 0 {
		sh.endMendCall()
	}
	sh.endPatchCall()
	if at, ok := sh.enviroLockerAt(); ok && !lvl.Airless(at[0], at[1], at[2]) {
		sh.sendForOutfits(false)
	}
}

// patchesOpen reports a Patch order open aboard sh.
func (sh *playerShip) patchesOpen() bool {
	if sh.ms == nil || sh.ms.MainSettlement == nil {
		return false
	}
	for _, t := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if !t.Completed && isPatchTask(t) {
			return true
		}
	}
	return false
}

// enviroLockerAt is where sh's suit locker stands.
func (sh *playerShip) enviroLockerAt() ([3]int, bool) {
	sc := sh.enviroLocker()
	if sc == nil {
		return [3]int{}, false
	}
	for _, list := range [][]*ecs.Entity{sh.level().Entities, sh.level().StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(components.Storage) || e.GetComponent(components.Storage).(*components.StorageComponent) != sc {
				continue
			}
			x, y, z, ok := entityXYZ(e)
			return [3]int{x, y, z}, ok
		}
	}
	return [3]int{}, false
}

// dressHoledCrew has the crew of a holed ship ready for rooms with no air. A
// military ship's (one whose vessel arms its crew) change into space suits,
// and the armour they wore is left in a locker aboard; it reports any who do.
// Any other human crew has the whole enviro outfit on: the pieces they lack
// go on, and what those displace is left aboard. Called as a shot opens her
// hull in a fight, and as someone goes aboard, for a ship holed before; it
// does nothing on a ship with no holes, or with nobody of hers aboard.
func (wm *WorldManager) dressHoledCrew(loc *campaign.Location, ms *MainState) (changed bool) {
	rec := wm.Campaign.DeckShip(loc)
	if rec == nil || rec.Holes == 0 || rec.Fleet == nil || loc.Boarding == nil {
		return false
	}
	v := wm.Campaign.RivalVessel(loc.Boarding.Faction)
	soldiers := v != nil && v.Rival.Arms
	crew, _ := deckCrew(wm.Campaign, loc, ms)
	for _, e := range crew {
		inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		if !ok || !wounds.Takes(e.Blueprint) || components.WornSuit(e) != nil {
			continue
		}
		var displaced []*ecs.Entity
		switch {
		case soldiers:
			suit, err := factory.Create(workerai.SuitBlueprint, 0, 0, 0)
			if err != nil || !workerai.PutOnSuit(e, suit) {
				continue
			}
			changed = true
			for _, slot := range armourSlots(inv) {
				if slot.it != nil && !workerai.IsEnviroPiece(slot.it) {
					inv.Unequip(slot.at)
					displaced = append(displaced, slot.it)
				}
			}
		case workerai.WornEnviro(e) == 4:
			continue
		default:
			before := wornGear(inv)
			sc := &components.StorageComponent{Capacity: 16}
			for _, bp := range wholeOutfit {
				if it, err := factory.Create(bp, 0, 0, 0); err == nil {
					sc.Items = append(sc.Items, it)
				}
			}
			workerai.SuitUpFrom(e, sc)
			for _, it := range before {
				if !workerai.IsEnviroPiece(it) {
					displaced = append(displaced, it)
				}
			}
		}
		x, y, z, _ := entityXYZ(e)
		for _, it := range displaced {
			if inBag(inv, it) {
				inv.RemoveItem(it)
				leaveAboard(ms.level, it, x, y, z)
			}
		}
	}
	return changed
}

// wornArmour is what one wears in an armour slot.
type wornArmour struct {
	at rlcomponents.ItemSlot
	it *ecs.Entity
}

func armourSlots(inv *rlcomponents.InventoryComponent) []wornArmour {
	return []wornArmour{{rlcomponents.HeadSlot, inv.Head}, {rlcomponents.TorsoSlot, inv.Torso}, {rlcomponents.LegsSlot, inv.Legs}, {rlcomponents.FeetSlot, inv.Feet}}
}

// wholeOutfit is the whole outfit's blueprints.
var wholeOutfit = []string{"enviro_helmet", "enviro_suit", "enviro_legs", "enviro_boots"}

func inBag(inv *rlcomponents.InventoryComponent, it *ecs.Entity) bool {
	for _, b := range inv.Bag {
		if b == it {
			return true
		}
	}
	return false
}

// leaveAboard puts it in the first locker on lvl that takes it, else on the
// deck at (x, y, z).
func leaveAboard(lvl *world.Level, it *ecs.Entity, x, y, z int) {
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e == nil || !e.HasComponent(components.Storage) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if e.GetComponent(components.Storage).(*components.StorageComponent).AddItem(it) {
				return
			}
		}
	}
	if pc, ok := entityPos(it); ok {
		pc.SetPosition(x, y, z)
	} else {
		it.AddComponent(&rlcomponents.PositionComponent{X: x, Y: y, Z: z})
	}
	lvl.AddEntity(it)
}

// underFireIcon is the fight's alert's cell of icons.png.
var underFireIcon = [2]int{160, 80}

// fightAlert is the fight this ship is in: her hull, and whether she is
// trying to get away.
func fightAlert(s *MainState) (shipAlert, bool) {
	sh := s.wm.shipOfState(s)
	if s.wm.Campaign == nil || !s.wm.fighting(sh) {
		return shipAlert{}, false
	}
	text := fmt.Sprintf("UNDER FIRE - HULL %d OF %d", sh.rec.HullLeft(), sh.rec.FullHull()) // DRAFT
	if s.wm.Campaign.Fight.Breaking > 0 {
		text += " - BREAKING OFF" // DRAFT
	}
	return shipAlert{Key: "fight", Text: text, Order: 1, Icon: &underFireIcon}, true
}

// lines is Fight's button and the line under the answers for o: whom it
// wakes, or why it is shut.
func (o fightOffer) lines() (button, note string) {
	if o.why != "" {
		return "Fight", "Fight: " + o.why + "." // DRAFT
	}
	if len(o.wake) == 0 {
		return "Fight", ""
	}
	var names []string
	for _, p := range o.wake {
		names = append(names, components.StasisPodOf(p).Sleeper.Name)
	}
	return "Wake a crew and fight", "Fight wakes " + strings.Join(names, " and ") + ". They stay up until you send them back to their pods." // DRAFT
}

// shotFromAfar reports the deck of the ship last fought with nobody of the
// player's aboard: those her hits put down are nobody's prisoners until
// someone goes over.
func (wm *WorldManager) shotFromAfar(level *world.Level) bool {
	loc, ms := wm.deckState(level)
	return wm.Campaign.Fight != nil && loc != nil && loc.ID == wm.Campaign.Fight.EnemyID && len(ms.people()) == 0
}
