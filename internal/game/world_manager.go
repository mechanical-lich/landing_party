package game

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/systems"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/state"
)

// installCampaignStorageHook directs worker crafting/building to draw only
// from the live level's storage. Ship hold is managed separately via explicit
// beam operations in the Star Map.
func installCampaignStorageHook(c *campaign.Campaign) {
	workerai.StorageProviderFor = func(level *world.Level, settlementName string) (storage.Provider, []string) {
		return storage.LevelProvider{Level: level}, []string{settlementName}
	}
}

// campaignDir is where campaigns are saved, a folder to a campaign, relative
// to the working folder. A variable only so a test can point it at a folder
// of its own (ownSaves); the game never changes it.
var campaignDir = "saves/campaign"

func campaignRoot(name string) string {
	return filepath.Join(campaignDir, sanitizeName(name))
}

// WorldManager owns the campaign and performs the live-level swap: freezing the
// current location to disk and activating (resuming or generating) another.
type WorldManager struct {
	Campaign *campaign.Campaign
	// host is the level on screen that hosts the popups, nil on the
	// dashboard: an answer that ends there changes no state.
	host *MainState
	// beamBare is the Star Map's "Beam down in enviro gear" turned off
	// (enviro_outfit_plan.md, decision 4: on by default). Not saved: a
	// new WorldManager (a new or loaded campaign) starts with it on.
	beamBare bool
	// end is a spreading race's end screen, waiting for the state that is up
	// (race_run.go).
	end *CampaignEndState
	// broodLosses is today's bodies lost per world in a race run.
	broodLosses map[string]int
	// contactTick paces raceContacts.
	contactTick int
	// loaded holds every location kept in memory, by location ID: the ones in
	// orbit plus staffed ones left behind. All are "parked" (level intact,
	// global event listeners detached) until Resume re-attaches the one being
	// entered.
	loaded map[string]*MainState
	// lastVisit orders loaded locations for eviction: higher is more recent.
	lastVisit map[string]int
	visits    int
	// liveFactionDay is the last star-date day stepLiveFactions ran.
	liveFactionDay history.StarDate

	// owed is each away planet's background ticks due but not yet run, and
	// lastServed the planet the round-robin paid last. See TickBackground.
	owed       map[string]int
	lastServed string

	// lastDamage is the tick of the last colonist damage on each background level,
	// for grouping hits into one incident. incidents queues those awaiting an answer
	// and popup shows them. See incident.go.
	lastDamage    map[string]int
	incidents     []Incident
	notifications []Notification
	popup         *incidentPopup
	encPopup      *encounterPopup

	// pauseReason is who set paused, for the HUD marker: "star map", "incident".
	pauseReason string

	// ships are the player's ships, in the campaign's order (player_ship.go):
	// each one's level, always loaded and parked, never frozen to disk while
	// the campaign is active, ticking in the background, and the location it
	// is in orbit of. See docs/developer/the_ship.md.
	ships []*playerShip

	// observerIgnored counts incidents observer mode answered Ignore.
	observerIgnored int
	// view is what the player is looking at: the ship in view and the world
	// viewed (player_ship.go). viewVisited holds a viewed-only planet's
	// Visited from before it was viewed.
	view        shipView
	viewVisited map[string]bool
	// lastPlace is the last level the player was on: a ship's stop
	// (shipStop) or a world's ID, "" none yet. A save records it and a
	// load opens on it (owner, 2026-12-16; ships_multiple.go).
	lastPlace string
	// paused stops all background ticking (the Star-Map pause toggle).
	paused bool
	// speed is the world's ticks a frame, set by the speed keys (speed.go):
	// one clock for the site, the Star Map and every world. Not saved.
	speed int

	// podQueue is people beside their stasis pod, taken in at the end of
	// the step (stasis.go).
	podQueue []podEntry
	// fastForward is the player's choice to run a journey's days quickly;
	// arrived is set when a journey ends (journey.go).
	fastForward bool
	// autoHeld holds the fast forward that runs by itself with nobody to
	// play, after a report that stops one (ship_reports.go), until the
	// player sets it again or no journey is under way.
	autoHeld bool
	// starving is how long each person aboard a ship has been starving,
	// in ticks, -1 once told this bout (ship_reports.go).
	starving map[*ecs.Entity]int
	// unfed is, for each person aboard hungry enough to warn of, the looks
	// in a row that found nothing they can eat, -1 once told this bout.
	unfed map[*ecs.Entity]int
	// starvingAtLoad: the campaign was loaded from a save and not yet
	// looked over; whoever is starving then was in a bout before the save
	// (the bout is not saved) and counts as told (ship_reports.go).
	starvingAtLoad bool
	arrived        bool
	// arrivedShip is the ship whose journey ended last (stage 3).
	arrivedShip string
	// claims is the decks whose helm was taken this step, made the
	// player's ships at the end of it (ship_claim.go). Not saved: a step's.
	claims []string
	// breaking is the ships whose clock ran out this tick, lost at the end
	// of it (ship_lost.go); notices what the player is to be told of a ship,
	// notePopup what shows it (ship_notice.go). Not saved.
	breaking  []*playerShip
	notices   []shipNotice
	notePopup *noticePopup
	// prisonLevels is the levels with a prisoner to take to a free cell,
	// unguarded the levels whose makeshift cell was said to be unguarded,
	// both refreshed by stepPrisoners (prisoners.go). Not saved.
	prisonLevels map[*world.Level]bool
	unguarded    map[*world.Level]bool
	// cellReach is, for each prisoner, the tiles they can be walked to
	// (brig_cell_reach.go); worked out again each hour, not saved.
	cellReach map[*ecs.Entity]*cellReachEntry
	// forceSurrender, forceRefuse and forceBreakOut set the prisoners' rolls
	// ("yes", "no"; "" rolls): the vmtest's debug cheat. Not saved.
	forceSurrender, forceRefuse, forceBreakOut string

	// land is the cached landing zone of each orbit, by location ID, so
	// every beam-down to a world arrives at the same plaza (forgotten when a
	// ship leaves or reaches it; multiple_ships_plan.md, stage 2: one per
	// orbit, as two ships may be over different worlds).
	land map[string][3]int
}

func absI(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// landingZone returns the stable beam-down anchor for the loaded level: the
// colony settlement centre if known, else a one-time plaza search (cached).
func (wm *WorldManager) landingZone() (int, int, int) {
	key := wm.viewedShip().orbit() // the world the ship in view is over
	if p, ok := wm.land[key]; ok {
		return p[0], p[1], p[2]
	}
	var p [3]int
	ms := wm.Current()
	if ms != nil && ms.MainSettlement != nil {
		p = [3]int{ms.MainSettlement.CenterX, ms.MainSettlement.CenterY, ms.MainSettlement.CenterZ}
	} else if ms != nil && ms.level != nil {
		x, y, z := findStartingPlaza(ms.level, ms.level.SurfaceZ, 5)
		if x == -1 {
			x, y, z = ms.camera.X, ms.camera.Y, ms.camera.Z
		}
		p = [3]int{x, y, z}
	}
	if wm.land == nil {
		wm.land = map[string][3]int{}
	}
	wm.land[key] = p
	return p[0], p[1], p[2]
}

// forgetLanding drops the cached landing zones of the orbits ids (and of
// no orbit): a ship left or reached them.
func (wm *WorldManager) forgetLanding(ids ...string) {
	delete(wm.land, "")
	for _, id := range ids {
		delete(wm.land, id)
	}
}

// freeLandingTile spirals out from the landing anchor to the first standable,
// unoccupied tile so beamed colonists land together but never stack.
func freeLandingTile(level *world.Level, cx, cy, cz int) (int, int, int) {
	standableFree := func(x, y, z int) bool {
		return isStandable(level, x, y, z) && level.GetEntityAt(x, y, z) == nil
	}
	if standableFree(cx, cy, cz) {
		return cx, cy, cz
	}
	for r := 1; r < 40; r++ {
		for dx := -r; dx <= r; dx++ {
			for dy := -r; dy <= r; dy++ {
				if absI(dx) != r && absI(dy) != r {
					continue
				}
				if standableFree(cx+dx, cy+dy, cz) {
					return cx + dx, cy + dy, cz
				}
			}
		}
	}
	return cx, cy, cz
}

// Current returns the MainState of the location the ship in view is in orbit
// of, or nil if none is loaded.
func (wm *WorldManager) Current() *MainState {
	sh := wm.viewedShip()
	if sh == nil || sh.orbitID == "" {
		return nil
	}
	return wm.loaded[sh.orbitID]
}

// orbitLocation is what the ship in view is in orbit of: its place, or the
// deck of a ship held or left there (multiple_ships_plan.md, decision 15);
// nil when it orbits nothing.
func (wm *WorldManager) orbitLocation() *campaign.Location {
	sh := wm.viewedShip()
	if sh == nil || sh.orbitID == "" {
		return nil
	}
	return wm.Campaign.Locations[sh.orbitID]
}

// orbitOf is the level sh is over: what it orbits, else its place (a ship
// adrift, or not yet in orbit); nil for no ship.
func (wm *WorldManager) orbitOf(sh *playerShip) *campaign.Location {
	if sh == nil {
		return nil
	}
	if loc := wm.Campaign.Locations[sh.orbitID]; sh.orbitID != "" && loc != nil {
		return loc
	}
	return wm.Campaign.ShipLocation(sh.rec)
}

// inOrbit reports whether any of the player's ships is in orbit of the
// loaded location id.
func (wm *WorldManager) inOrbit(id string) bool { return wm.shipOrbiting(id) != nil }

// NoSiteReason is the one-line reason the dashboard gives when there is no
// level to act on: the ship in view adrift at the Wreck Site, in transit,
// or otherwise not in orbit.
func (wm *WorldManager) NoSiteReason() string {
	if wm.noShipLeft() {
		return "There is no ship. Open a colony from the Colonies tab." // DRAFT
	}
	rec := wm.viewedShip().record() // nil in a run with no ship
	if rec.InTransit() {
		return "In transit: nothing reaches the ship until it arrives." // DRAFT
	}
	if wm.Campaign != nil && wm.Campaign.ShipAdrift(rec) {
		return "Adrift at the Wreck Site: nothing to land on. Travel to a world first."
	}
	return "Not in orbit — travel to a site from the Star Map first."
}

// addLoaded records ms as the loaded location id, most recently visited.
func (wm *WorldManager) addLoaded(id string, ms *MainState) {
	wm.loaded[id] = ms
	ms.locationID = id
	wm.setSickAir(id, ms)
	wm.visits++
	wm.lastVisit[id] = wm.visits
}

// setOrbit records ms as the loaded location id and puts sh in orbit of it.
func (wm *WorldManager) setOrbit(sh *playerShip, id string, ms *MainState) {
	wm.addLoaded(id, ms)
	sh.orbitID = id
}

// orbit makes ms's scenario the orbited one. Only entering orbit moves the global;
// a planet loaded any other way runs on ms.scenario and leaves it alone.
func orbit(ms *MainState) {
	if ms.scenario != nil {
		_ = scenario.SelectByID(ms.scenario.ID)
	}
}

// isStaffed reports whether a level has a colony worker to keep it simulated:
// colonists and robots count, hostile workers don't (decisions #3 and #4).
func isStaffed(s *MainState) bool {
	if s == nil || s.level == nil {
		return false
	}
	return countLevelColonists(s.level, s.colonyName()) > 0
}

// IsLoaded reports whether a location is in memory.
func (wm *WorldManager) IsLoaded(id string) bool { return wm.loaded[id] != nil }

// maxLoadedPlanets is the cap on planets in memory, not counting the ship. A planet
// costs 90-290 MB of heap; see docs/developer/background_simulation.md.
func maxLoadedPlanets() int {
	if n := config.Global().MaxLoadedPlanets; n > 0 {
		return n
	}
	return 3
}

// enforceLoadedCap freezes the least recently visited planets until the count is
// within the cap. One viewed, or under the ship in view, is never evicted;
// one under a ship out of sight only after every other, and only with none
// of the player's people on it (orbit_freeze.go).
func (wm *WorldManager) enforceLoadedCap() error {
	for len(wm.loaded) > maxLoadedPlanets() {
		victim := ""
		for id := range wm.loaded {
			if !wm.inOrbit(id) && id != wm.view.world && (victim == "" || wm.lastVisit[id] < wm.lastVisit[victim]) {
				victim = id
			}
		}
		if victim == "" {
			victim = wm.underShipVictim() // a world under a ship out of sight (stage 6)
		}
		if victim == "" {
			return nil
		}
		if err := wm.Freeze(wm.Campaign.Locations[victim], wm.loaded[victim]); err != nil {
			return err
		}
		wm.forgetLanding(victim)
	}
	return nil
}

// TotalColonists counts colony workers everywhere: live on loaded planets, from the
// recorded tally on frozen ones, and aboard every ship.
func (wm *WorldManager) TotalColonists() int {
	n := 0
	for _, sh := range wm.ships {
		n += len(sh.colonists())
	}
	for id, loc := range wm.Campaign.Locations {
		if ms := wm.loaded[id]; ms != nil {
			n += countLevelColonists(ms.level, ms.colonyName())
		} else {
			n += loc.Colonists
		}
	}
	return n
}

func NewWorldManager(c *campaign.Campaign) *WorldManager {
	observerRunActive = c != nil && c.Observer
	woundDeathAboard = nil // set below, once the ships are built
	spreadRunActive = c.SpreadRun()
	systems.PlayerFaction = playerPeopleFaction(c)
	setPlayerPocket(c)
	observerLock = nil // the console's lock was the last campaign's
	seedSimRand(c)
	resetPresenceTechs()
	wireCampaignTechs(c)
	wm := &WorldManager{
		Campaign:   c,
		loaded:     map[string]*MainState{},
		lastVisit:  map[string]int{},
		owed:       map[string]int{},
		lastDamage: map[string]int{},
	}
	if c != nil {
		c.EnsureFactionTable()
	}
	setLivesClock(c)
	workerai.EnterPod = wm.enterPodHook   // reusable pods (stasis.go)
	workerai.Unpowered = wm.unpoweredWork // the damaged opening (opening.go), a claimed ship's fixtures (ship_claim.go)
	workerai.TakeHelm = wm.takeHelm       // claiming a ship (ship_claim.go)
	workerai.BuildSpeed = weldingSpeed    // a shipyard's welding arms (shipyard.go)
	wm.installStrangeHooks()              // a hop's rare outcomes (strange.go)
	wm.installShipWordHook()              // a ship's name in a line from its level (ships_transfer.go)
	wm.installPrisonerHooks()             // the downed spared, the brig's cells (prisoners.go)
	wm.installPostHooks()                 // the ship's posts: the bridge, the engine room (ship_posts.go)
	setFactionRelation(c)
	syncFactionHostility(c)
	setFactionDoctrines(c)
	ensureShips(c)
	for _, rec := range c.ShipsOf(campaign.OwnerPlayer) {
		if !rec.Deck {
			continue // a record with no level of its own
		}
		sh := &playerShip{rec: rec, wm: wm}
		wm.ships = append(wm.ships, sh)
		if err := wm.buildShip(sh); err != nil {
			log.Printf("buildShip %s: %v", rec.ID, err)
		}
	}
	if len(wm.ships) > 0 {
		// A run opens on the player's first ship with a deck, or a loaded
		// run on the ship it was saved with in view (multiple_ships_plan.md,
		// decision 11).
		wm.view.ship = wm.ships[0].rec.ID
		wm.restoreViewShip()
	}
	woundDeathAboard = func(e *ecs.Entity) bool { return wm.shipOfEntity(e) != nil }
	workerai.OnDownedUnfed = wm.downedUnfed // someone down with no food on the way (wounds.go)
	return wm
}

// buildShip constructs sh's always-loaded MainState, resuming its saved
// level or building a fresh hull, and parks it. The ship has no scenario
// (so gm.Update spawns no hostiles) and is never frozen while the campaign
// is active.
func (wm *WorldManager) buildShip(sh *playerShip) error {
	c := wm.Campaign
	shipName := sh.name()
	// Resume the saved ship if this campaign has one, else build a fresh hull.
	// The ship is its OWN settlement (distinct from the colony) so its build/task
	// queue doesn't collide with planet settlements in the global name-keyed
	// lookup; its storage is owned by that settlement. See the_ship.md.
	level, err := loadLocationLevel(wm.shipSaveFile(sh))
	if err != nil || level == nil {
		// A fresh hull: the run's vessel's make (the colony's for another
		// race), recorded as the ship's.
		if v := setupVessel(c); v != nil && sh.rec.Make == "" {
			sh.rec.Make = v.Hull // a ship made in play has its make already
		}
		level = buildShipLevelFor(c, sh.hull(), shipName)
	}
	return wm.shipStateFor(sh, level)
}

// shipStateFor makes level the level of sh, one of the player's ships (a
// saved or fresh hull, a ship launched from a shipyard, a claimed deck
// enlarged): its state, its settlement, parked until visited.
func (wm *WorldManager) shipStateFor(sh *playerShip, level *world.Level) error {
	c := wm.Campaign
	shipName := sh.name()
	cfg := SettlementConfig{
		Name:         shipName,
		ColonyName:   shipName,
		CampaignMode: true,
		// The ship is an enclosed, powered hull — it lights itself, independent
		// of whatever location the campaign is orbiting.
		LightingMode:    "fixed",
		LightingAmbient: shipAmbient(sh.rec), // auxiliary while its drive is down (opening.go)
	}
	ms, err := newMainStateFromLevel(level, cfg)
	if err != nil {
		return err
	}
	ms.campaign = c
	ms.wm = wm
	ms.applyDoctrine()
	ms.MainSettlement = wm.ensureShipSettlement(sh, level)
	ms.gm.suppressSpawns = true // the ship is a safe haven; no hostile waves
	if livesRun(c) {
		// The crew know their own ship: its sealed rooms, where the
		// sleepers' pods stand, are drawn before anyone digs through
		// (colonist lives, stage 0).
		level.RevealAll = true
	}
	// Frame the camera on the starting hull — the level is mostly empty void.
	hx, hy, hz := sh.hullOn(level).Center()
	ms.camera.CenterOn(hx, hy, hz)
	ms.refreshResourceScanner()
	ms.storageInspector = newStorageInspectorModal(wm)
	ms.storageInspector.OnBeginRelocate = func(source *ecs.Entity, blueprint string, maxAvail int) {
		ms.BeginRelocate(source, blueprint, maxAvail)
	}
	ms.teardown() // parked until visited
	sh.ms = ms
	ms.applyDoctrine() // aboard now: the ship stations' categories (ship stations stage 1)
	return nil
}

// ensureShipSettlement returns sh's settlement (its own, distinct from the
// colony's so its task queue and storage don't collide with planet
// settlements in the global, name-keyed lookup), reusing the one restored
// from a save if present, else creating it centered on the hull.
func (wm *WorldManager) ensureShipSettlement(sh *playerShip, level *world.Level) *settlement.Settlement {
	name := sh.name()
	if existing, ok := settlement.Settlements[name]; ok {
		return existing
	}
	hx, hy, hz := sh.hullOn(level).Center()
	s := settlement.NewSettlement(hx, hy, hz)
	delete(settlement.Settlements, s.Name) // drop the auto-generated name key
	s.Name = name
	settlement.Settlements[name] = s
	return s
}

// TickBackground runs one frame of background simulation, skipping whichever level
// is live (it ticks itself via stepWorld) and honoring the pause flag. Each ship, which
// is cheap and always aboard, steps every frame. Staffed away planets each accrue one
// owed tick and share a per-frame budget round-robin, so a few run at real time and
// many degrade evenly. Owed ticks past the cap are dropped, not fast-forwarded later.
func (wm *WorldManager) TickBackground(live *MainState) {
	wm.settlePods()       // those who reached their pod this step go in
	wm.settleClaims(live) // a helm taken this step: the ship is the player's (ship_claim.go)
	if wm.ClockStopped() {
		return
	}
	// One world frame is one tick of the campaign clock, wherever the player is.
	wm.Campaign.TickStarDate()
	wm.stepPrisoners() // the downed taken, the brig, makeshift cells (prisoners.go)
	wm.watchShips()    // someone starving aboard (ship_reports.go)
	for _, sh := range wm.ships {
		wm.stepStations(sh)    // who stands at the ship's posts, and the upkeep (ship_posts.go)
		wm.stepGuns(sh, live)  // its guns, ordered to fire (ship_guns.go)
		wm.stepApart(sh)       // coming apart, held together or not (ship_lost.go)
		wm.stepFight(sh, live) // the fight it is in (ship_fight.go)
		wm.stepRepair(sh)      // its Repair Hull order, with metal or without (hull_repair.go)
		wm.stepAir(sh)         // which compartments aboard have air (air.go)
		wm.stepTransit(sh)     // a journey under way moves on with the clock (journey.go)
	}
	wm.settleLosses() // a ship of the player's that came apart (ship_lost.go)
	wm.stepDeckAirs() // the ships boarded and the derelicts (air.go)
	// A race run meets the rival colony on its worlds (checked every 30
	// ticks: a worker passing a camp is there for moments).
	if wm.contactTick++; wm.contactTick%30 == 0 {
		wm.raceContacts()
	}
	// Rival factions step once per new star-date day; loaded planets are
	// simulated for real and skipped.
	wm.Campaign.StepFactions(wm.IsLoaded)
	// Presences on loaded planets launch by the same rule, once a day, and
	// reconcile (stage, conversion) and try their launch at each of the
	// day's work steps too (campaign.WorkStepTicks, 750: what their rates
	// and the Tier 1 step were tuned to; day_length_plan.md, stage 3): a
	// launch's cooldown is in days, so it fires no more often.
	if day := wm.Campaign.FactionDay; day == wm.liveFactionDay && wm.Campaign.StarTick%campaign.WorkStepTicks == 0 {
		wm.stepLiveFactions()
		wm.syncPlayerTechs()
	}
	if day := wm.Campaign.FactionDay; day != wm.liveFactionDay {
		wm.liveFactionDay = day
		wm.stepLiveFactions()
		wm.syncPlayerTechs() // a race run's techs are one pool
		wm.chartRaceRange()  // and learns the worlds in its reach
		wm.recordBroodLosses()
		wm.checkSpreadEnd()
		wm.postNews()
		wm.hauntDaily() // a thing a hop left aboard weighs on the crew (strange.go)
	}
	wm.checkGate()
	for _, sh := range wm.ships {
		wm.checkDrive(sh) // the damaged opening: the drive repaired (opening.go)
	}
	for _, sh := range wm.ships {
		if sh.ms != nil && sh.ms != live {
			// The live level's Update reset the per-frame pathfinding budget for
			// itself; each background tick needs its own.
			fspath.ResetFrameCounter()
			sh.ms.stepBackground()
		}
	}
	cfg := config.Global()
	maxOwed := positiveOr(cfg.BackgroundOwedCap, 60)
	var away []string
	for id, ms := range wm.loaded {
		if ms == live {
			wm.owed[id] = 0 // it ticks itself now; no catching up after it leaves
			continue
		}
		if !isStaffed(ms) {
			// Crew lost while away: nothing keeps this planet simulated (decision
			// #4). The one in orbit stays in memory, ready for a beam-down.
			wm.owed[id] = 0
			if !wm.inOrbit(id) && id != wm.view.world {
				if err := wm.Freeze(wm.Campaign.Locations[id], ms); err != nil {
					log.Printf("freeze unstaffed %s: %v", id, err)
				}
			}
			continue
		}
		if wm.owed[id] < maxOwed {
			wm.owed[id]++
		}
		away = append(away, id)
	}
	sort.Strings(away)
	wm.payOwedTicks(away, positiveOr(cfg.BackgroundTicksPerFrame, 2))
}

// payOwedTicks spends budget background ticks across the sorted planet IDs, one each
// in turn, resuming after the planet served last.
func (wm *WorldManager) payOwedTicks(away []string, budget int) {
	if len(away) == 0 {
		return
	}
	next := sort.Search(len(away), func(i int) bool { return away[i] > wm.lastServed })
	for idle := 0; budget > 0 && idle < len(away); next++ {
		id := away[next%len(away)]
		if wm.owed[id] == 0 {
			idle++
			continue
		}
		idle = 0
		wm.owed[id]--
		budget--
		wm.lastServed = id
		fspath.ResetFrameCounter()
		wm.loaded[id].stepBackground()
	}
}

func positiveOr(v, fallback int) int {
	if v > 0 {
		return v
	}
	return fallback
}

// ClockStopped reports whether the whole world clock is stopped, by the pause
// toggle or by an incident awaiting an answer.
func (wm *WorldManager) ClockStopped() bool {
	return wm.paused || wm.PopupUp()
}

// updatePopup runs the incident popup for a frame; see incidentPopup.update.
func (wm *WorldManager) updatePopup() state.StateInterface {
	if wm.encPopup == nil {
		wm.encPopup = newEncounterPopup(wm)
	}
	wm.nextQueuedEncounter() // another ship's, once the last is answered (stage 3)
	if t := wm.encPopup.update(); t != nil || wm.Campaign.Encounter.Pending() {
		return t // the encounter has the input
	}
	if wm.notePopup == nil {
		wm.notePopup = newNoticePopup(wm)
	}
	if t := wm.notePopup.update(); t != nil || len(wm.notices) > 0 {
		return t
	}
	if wm.popup == nil {
		wm.popup = newIncidentPopup(wm)
	}
	return wm.popup.update()
}

func (wm *WorldManager) drawPopup(screen *ebiten.Image) {
	if wm.encPopup != nil && wm.Campaign.Encounter.Pending() {
		wm.encPopup.draw(screen)
		return
	}
	if wm.notePopup != nil && len(wm.notices) > 0 {
		wm.notePopup.draw(screen)
		return
	}
	if wm.popup != nil {
		wm.popup.draw(screen)
	}
}

// PopupUp reports whether a popup (an encounter, a notice of a ship or an
// incident) has the input.
func (wm *WorldManager) PopupUp() bool {
	return wm.ActiveIncident() != nil || len(wm.notices) > 0 || wm.Campaign != nil && wm.Campaign.Encounter.Pending()
}

// SetPaused toggles the world clock (background ticking); Paused reports it.
func (wm *WorldManager) SetPaused(p bool) {
	wm.paused = p
	wm.pauseReason = ""
}
func (wm *WorldManager) Paused() bool { return wm.paused }

// EnterShip re-attaches the parked MainState of the ship in view and returns it
// for the state machine — the ship-equivalent of EnterCurrent. A ship is never
// frozen, so it is always available.
func (wm *WorldManager) EnterShip() (*MainState, error) {
	sh := wm.viewedShip()
	if sh == nil {
		return nil, errNoShip
	}
	if sh.ms == nil {
		return nil, fmt.Errorf("the ship is not available")
	}
	wm.EndView()
	// Clear the transition flags set when the ship last opened the Star Map,
	// else it would bounce straight back.
	sh.ms.done = false
	sh.ms.next = nil
	sh.ms.reattach()
	installCampaignStorageHook(wm.Campaign)
	wm.lastPlace = shipStop(sh.rec.ID)
	return sh.ms, nil
}

// shipSaveFile is the on-disk path for sh's level (always loaded, so unlike
// locations it is written on every campaign save).
func (wm *WorldManager) shipSaveFile(sh *playerShip) string {
	return filepath.Join(campaignRoot(wm.Campaign.Name), "ship_"+sh.rec.ID+".json.gz")
}

// freezeShips writes every ship's level to disk so its hold and crew persist.
func (wm *WorldManager) freezeShips() error {
	for _, sh := range wm.ships {
		if err := wm.freezeShip(sh); err != nil {
			return err
		}
	}
	return nil
}

// freezeShip writes sh's level to disk.
func (wm *WorldManager) freezeShip(sh *playerShip) error {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	sf := saveFile{
		Meta: SaveMeta{
			Name:     "ship",
			SavedAt:  time.Now(),
			MapSizeW: lvl.GetWidth(),
			MapSizeH: lvl.GetHeight(),
			MapSizeZ: lvl.GetDepth(),
		},
		WorldData: world.SaveLevel(lvl, sh.name()),
	}
	blob, err := marshalSaveFile(sf)
	if err != nil {
		return err
	}
	root := campaignRoot(wm.Campaign.Name)
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	return os.WriteFile(wm.shipSaveFile(sh), blob, 0644)
}

// startingResources lists every resource blueprint placed in the ship hold at
// campaign start. Fuel is handled separately (caller-supplied quantity).
var startingResources = []string{
	"metal", // materials stage 3: what costs ask for (decision 5)
	"metal_ore",
	"crystal",
	"biomass",
	"stone",
	"radioactive_material",
	"wood",  // materials stage 1: the first beds and tables
	"fruit", // materials stage 1: food the cook makes meals of
	"cloth", // materials stage 2: sleeping bags and medkits
	// Materials stage 4: made parts, for the drive and shield repairs and
	// the first benches and pods (decision 5).
	"machine_parts",
	"circuits",
	"seals",
}

const startingResourceQty = 100

// startingResourceQtyOf is a starting resource's quantity in the default
// hold where it is not startingResourceQty: the made parts (materials
// stage 4), DRAFT.
var startingResourceQtyOf = map[string]int{"machine_parts": 8, "circuits": 4, "seals": 4}

// defaultHoldStock is the normal starting hold: startingResourceQty of each
// starting resource.
func defaultHoldStock() map[string]int {
	stock := make(map[string]int, len(startingResources))
	for _, bp := range startingResources {
		stock[bp] = startingResourceQty
		if n, ok := startingResourceQtyOf[bp]; ok {
			stock[bp] = n
		}
	}
	return stock
}

// startingMedicine is the medicine a human crew's hold starts with (wounds
// stage 3, piece 3), DRAFT: the first case is treated before there is a crop.
// The vessels' holds (data/expeditions.json) name their own.
const startingMedicine = 4

// crewHoldStock is the default hold of a ship the player crews: the normal
// one and its medicine. An observer run's fleet carries none.
func crewHoldStock() map[string]int {
	stock := defaultHoldStock()
	stock["medicine"] = startingMedicine
	return stock
}

// tutorialHoldMetal is the metal a guided first landing starts with: exactly
// what the "beam metal down" step asks for (the Training Ground's locker,
// workbench, lab and Basic Metallurgy), so the second planet's locker can
// only be built from metal smelted on the Training Ground.
const tutorialHoldMetal = 15

// tutorialHoldStock is the normal hold with the metal reduced. The tutorial
// ship's one breach brings its own metal (Campaign.PatchKits: its Patch
// order starts with its cost delivered), so none of the hold's is set by
// for it and the Patch never takes the metal the player packs (day length
// plan, after the owner's review). It carries no metal ore (materials
// stage 3): the ore the second planet's locker is smelted from is mined on
// the Training Ground.
func tutorialHoldStock() map[string]int {
	stock := crewHoldStock()
	stock["metal"] = tutorialHoldMetal
	delete(stock, "metal_ore")
	return stock
}

// tutorialPatchMetal is the metal one Patch costs.
func tutorialPatchMetal() int {
	return construction.GetBuildable(patchBuild).Cost["metal"]
}

// SeedNewCampaign seeds a brand-new expedition's research state. The crew is
// spawned onto the ship level via WorldManager.SeedShipCrew and the hold via
// StockShipLocker, both once the ship level exists.
func SeedNewCampaign(c *campaign.Campaign) {
	// Debug aid: pre-research everything if config.unlockAllResearch is set so
	// research-gated features (Encyclopedia, Global Inventory tiers, etc.) are
	// immediately available on a fresh campaign.
	if config.Global().UnlockAllResearch {
		for _, key := range researchTreeOf(playerSettlementOf(c)) {
			if _, ok := research.GetTech(key); ok {
				c.UnlockTech(key)
			}
		}
	}
}

// beamHoldEntity returns the storage container on the ship that should
// receive beamed/seeded cargo — the "teleporter" pad if one exists (so it acts
// as a staging area to sort from), otherwise the first storage container.
func (sh *playerShip) beamHoldEntity() *ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	var first *ecs.Entity
	for _, e := range lvl.Entities {
		if e == nil || !e.HasComponent(components.Storage) {
			continue
		}
		if e.Blueprint == "teleporter" {
			return e
		}
		if first == nil {
			first = e
		}
	}
	return first
}

// locker returns the storage component of the ship's beam-hold container.
func (sh *playerShip) locker() *components.StorageComponent {
	e := sh.beamHoldEntity()
	if e == nil {
		return nil
	}
	return e.GetComponent(components.Storage).(*components.StorageComponent)
}

// IsShipEntity reports whether e currently lives on one of the player's ships.
func (wm *WorldManager) IsShipEntity(e *ecs.Entity) bool { return wm.shipOfEntity(e) != nil }

// addToHold drops qty of a resource blueprint into the ship's storage and
// returns how many units actually landed.
func (sh *playerShip) addToHold(blueprint string, qty int) int {
	return addToStorage(sh.locker(), blueprint, qty)
}

// addToStorage puts qty of blueprint into sc: a stackable material as one
// stack, anything else one entity per unit. It returns how many went in.
func addToStorage(sc *components.StorageComponent, blueprint string, qty int) int {
	if qty <= 0 || sc == nil {
		return 0
	}
	e, err := factory.Create(blueprint, 0, 0, 0)
	if err != nil {
		return 0
	}
	if e.HasComponent(components.Material) {
		if mc := e.GetComponent(components.Material).(*components.MaterialComponent); mc.IsStackable() {
			mc.Quantity = qty
			if sc.AddItem(e) {
				return qty
			}
			// A rejected partial fit leaves the remainder on the item.
			return qty - mc.Quantity
		}
	}
	// Non-stackables (rations, gear) are one entity per unit: qty of them.
	for i := 0; i < qty; i++ {
		if i > 0 {
			if e, err = factory.Create(blueprint, 0, 0, 0); err != nil {
				return i
			}
		}
		if !sc.AddItem(e) {
			return i
		}
	}
	return qty
}

// startingRations is how many ration packs the ship begins with so the crew has
// food while planetside before food production is set up (needs tick in the
// background — see docs/developer/the_ship.md).
const startingRations = 20

// StockShipLocker fills the storage of the ship in view (a new run's ship,
// which the run opens on) with a starting fuel reserve, the given stock of
// each resource (nil means the normal crewHoldStock), and a supply of
// rations. Call once after the ship is built.
func (wm *WorldManager) StockShipLocker(fuel int, stock map[string]int) {
	wm.stockShipLockerRations(wm.viewedShip(), fuel, stock, startingRations)
}

// stockShipLockerRations is StockShipLocker for sh with the rations given
// (a vessel's hold: expedition plan, stage 1).
func (wm *WorldManager) stockShipLockerRations(sh *playerShip, fuel int, stock map[string]int, rations int) {
	sh.addToHold("fuel", fuel)
	if stock == nil {
		stock = crewHoldStock()
	}
	// Fixed order so the hold's stacks always line up the same way.
	for _, bp := range startingResources {
		if qty, ok := stock[bp]; ok {
			sh.addToHold(bp, qty)
		}
	}
	// Then anything else a race's hold names (the greys' alloy), by key.
	var rest []string
	for bp := range stock {
		if !slices.Contains(startingResources, bp) {
			rest = append(rest, bp)
		}
	}
	sort.Strings(rest)
	for _, bp := range rest {
		sh.addToHold(bp, stock[bp])
	}
	// Rations are Food items (one per slot), so add them individually. A
	// crew without needs (the greys) carries none.
	if st := playerSettlementOf(wm.Campaign); st != nil && !st.Needs {
		return
	}
	if sc := sh.locker(); sc != nil {
		for i := 0; i < rations; i++ {
			if e, err := factory.Create("ration_pack", 0, 0, 0); err == nil {
				sc.AddItem(e)
			}
		}
	}
}

// applyQuestReward grants a completed quest's reward, met on the level s
// (nil: not known), to a ship of the player's at the quest's world, else
// the ship in view (rewardShip; owner, 2026-12-16): fuel/resources into
// its hold, and star charts (SpawnSystems): that many systems near it
// made known. With no ship left it goes to the colony (rewardColony).
func (wm *WorldManager) applyQuestReward(q *campaign.Quest, s *MainState) {
	c := wm.Campaign
	if wm.noShipLeft() {
		wm.rewardColony(q, s)
		return
	}
	sh := wm.rewardShip(q, s)
	sh.addToHold("fuel", q.Reward.Fuel)
	for bp, n := range q.Reward.Resources {
		sh.addToHold(bp, n)
	}
	if x, y, ok := c.ShipXY(sh.record()); ok && q.Reward.SpawnSystems > 0 {
		wm.revealCharts(x, y, q.Reward.SpawnSystems)
	}
}

// revealCharts makes n systems near (x, y) known, naming each.
func (wm *WorldManager) revealCharts(x, y float64, n int) {
	for _, loc := range wm.Campaign.RevealCharts(x, y, n) {
		message.PostMessage("Mission", "Star chart: "+loc.Name) // DRAFT
	}
}

// beamPartyOntoLevel rebuilds roster colonists and places them at the plaza,
// tagging them for the colony. Shared by newGame (campaign start) and resume.
func beamPartyOntoLevel(level *world.Level, party []*world.SaveEntity, colonyName string, x, y, z int) {
	for i, se := range party {
		if se == nil {
			continue
		}
		colonist := world.RebuildLiveEntity(se)
		if colonist.HasComponent(rlcomponents.Position) {
			pc := colonist.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
			pc.SetPosition(x+i-len(party)/2, y, z)
		}
		if !colonist.HasComponent(components.Settlement) {
			colonist.AddComponent(&components.SettlementComponent{Name: colonyName})
		} else {
			colonist.GetComponent(components.Settlement).(*components.SettlementComponent).Name = colonyName
		}
		if !colonist.HasComponent(components.Worker) {
			colonist.AddComponent(&components.WorkerComponent{SelfDefend: true})
		} else {
			wc := colonist.GetComponent(components.Worker).(*components.WorkerComponent)
			wc.CurrentTask = nil
		}
		level.AddEntity(colonist)
	}
}

// addToSite drops qty units of blueprint into the first colony-owned storage
// container found on level. Returns an error if none exists yet — the player
// must build a storage locker before beaming resources down.
// addToSite deposits qty of blueprint into the colony's storage on level and
// returns how many actually landed. Stackable materials go in as one stack that
// AddItem splits across containers as room allows; non-stackables (rations,
// gear) are created and placed one entity at a time, since AddItem takes one
// entity per slot. The caller debits only the returned count, so nothing is
// lost when the site is short of room.
func addToSite(level *world.Level, colonyName, blueprint string, qty int) (int, error) {
	if qty <= 0 {
		return 0, nil
	}
	probe, err := factory.Create(blueprint, 0, 0, 0)
	if err != nil {
		return 0, fmt.Errorf("beam: unknown resource %q", blueprint)
	}
	stackable := false
	if probe.HasComponent(components.Material) {
		stackable = probe.GetComponent(components.Material).(*components.MaterialComponent).IsStackable()
	}

	var lockers []*components.StorageComponent
	for _, ents := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range ents {
			if e == nil || !e.HasComponent(components.Storage) {
				continue
			}
			sc := e.GetComponent(components.Storage).(*components.StorageComponent)
			if sc.OwnedBy == colonyName {
				lockers = append(lockers, sc)
			}
		}
	}
	if len(lockers) == 0 {
		return 0, fmt.Errorf("no storage locker on site — build one first")
	}
	accepting := 0
	for _, sc := range lockers {
		if sc.Accepts(probe) {
			accepting++
		}
	}
	if accepting == 0 {
		return 0, fmt.Errorf("no storage container on site accepts %s; build a Storage Locker", displayMaterialName(blueprint))
	}

	deposited := 0
	if stackable {
		item := probe
		mc := item.GetComponent(components.Material).(*components.MaterialComponent)
		mc.Quantity = qty
		for _, sc := range lockers {
			if !sc.Accepts(item) {
				continue
			}
			before := mc.Quantity
			if sc.AddItem(item) {
				deposited += before
				break
			}
			// A rejected partial fit leaves the remainder on the item.
			deposited += before - mc.Quantity
			if mc.Quantity <= 0 {
				break
			}
		}
	} else {
		item := probe
		for deposited < qty {
			placed := false
			for _, sc := range lockers {
				if sc.Accepts(item) && sc.AddItem(item) {
					placed = true
					break
				}
			}
			if !placed {
				break
			}
			deposited++
			if deposited < qty {
				if item, err = factory.Create(blueprint, 0, 0, 0); err != nil {
					break
				}
			}
		}
	}
	if deposited == 0 {
		return 0, fmt.Errorf("site storage is full; nothing beamed")
	}
	return deposited, nil
}

// ShipHoldEntity returns the primary beam-hold storage container of the ship
// in view, or nil if none exists.
func (wm *WorldManager) ShipHoldEntity() *ecs.Entity {
	return wm.viewedShip().beamHoldEntity()
}

// SiteHoldEntity returns the first colony-owned storage container on the loaded
// site — the beam-up source — or nil if no site is loaded or it has no storage.
func (wm *WorldManager) SiteHoldEntity() *ecs.Entity {
	if wm.Current() == nil || wm.Current().level == nil {
		return nil
	}
	colony := wm.currentColonyName()
	for _, ents := range [][]*ecs.Entity{wm.Current().level.Entities, wm.Current().level.StaticEntities} {
		for _, e := range ents {
			if e == nil || !e.HasComponent(components.Storage) {
				continue
			}
			if e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy == colony {
				return e
			}
		}
	}
	return nil
}

// BeamResourceDown moves qty of blueprint from the ship hold into the first
// colony-owned storage container at the current site.
func (wm *WorldManager) BeamResourceDown(blueprint string, qty int) error {
	if qty <= 0 {
		return nil
	}
	if r := wm.shipAwayReason(); r != "" {
		return fmt.Errorf("%s", r)
	}
	if wm.Current() == nil || wm.Current().level == nil {
		return fmt.Errorf("no location loaded")
	}
	colony := wm.currentColonyName()
	wm.relinkPlayerPockets()
	sh := wm.viewedShip() // the ship over the world in view (shipAwayReason)
	p := storage.ShipProvider{Level: sh.level()}
	owners := []string{sh.name()}
	if have := storage.CountResource(p, owners, blueprint); have < qty {
		return fmt.Errorf("only %d %s in ship hold", have, blueprint)
	}
	deposited, err := addToSite(wm.Current().level, colony, blueprint, qty)
	if err != nil {
		return err
	}
	// Debit the hold only for what landed, so a short-of-room site never loses
	// cargo. A partial beam still reports the shortfall to the player.
	storage.Deduct(p, owners, map[string]int{blueprint: deposited})
	if deposited < qty {
		return fmt.Errorf("beamed %d of %d %s; site storage is full", deposited, qty, blueprint)
	}
	return nil
}

// BeamResourceUpFrom moves qty of blueprint from a specific storage container
// into the ship hold. Returns an error if the container is short.
func (wm *WorldManager) BeamResourceUpFrom(container *ecs.Entity, blueprint string, qty int) error {
	if qty <= 0 {
		return nil
	}
	if r := wm.shipAwayReason(); r != "" {
		return fmt.Errorf("%s", r) // a viewed colony is out of the ship's reach
	}
	if container == nil || !container.HasComponent(components.Storage) {
		return fmt.Errorf("not a storage container")
	}
	if wm.IsShipEntity(container) {
		// A ship's own storage never beams into a ship's hold: goods move
		// between ships only by stage 4 of multiple_ships_plan.md.
		return fmt.Errorf("that is a ship's storage, not a world's") // DRAFT
	}
	sc := container.GetComponent(components.Storage).(*components.StorageComponent)
	wm.relinkPlayerPockets()
	if pocketOwner(sc.OwnedBy) && !isPlayerSettlementName(wm.Campaign, sc.OwnedBy) {
		// Another's storage pocket door (greyish_plan.md): beaming from it
		// would hand over the whole pocket. Smash the lockers instead.
		return fmt.Errorf("that locker is not yours") // DRAFT
	}
	have := sc.CountResource(blueprint)
	if have < qty {
		return fmt.Errorf("only %d %s here", have, blueprint)
	}
	// Debit only what landed, so a full hold never loses cargo. The hold is
	// the ship in view's, over the world in view (shipAwayReason).
	landed := wm.viewedShip().addToHold(blueprint, qty)
	sc.DeductResource(blueprint, landed)
	if landed < qty {
		return fmt.Errorf("beamed %d of %d %s; ship hold is full or refused it", landed, qty, blueprint)
	}
	return nil
}

// countLevelColonists tallies living colony workers on a level (for total-wipe
// detection recorded onto the frozen location).
func countLevelColonists(level *world.Level, colony string) int {
	if level == nil {
		return 0
	}
	n := 0
	for _, e := range level.Entities {
		if components.IsColonyWorker(e, colony) {
			n++
		}
	}
	return n
}

// locationSettlements names the settlements a location's save carries: its colony
// and any faction settlements, which are named "<faction>:<locID>". Never the ship.
func locationSettlements(loc *campaign.Location, colony string) []string {
	names := []string{colony}
	for name := range settlement.Settlements {
		if strings.HasSuffix(name, ":"+loc.ID) {
			names = append(names, name)
		}
	}
	return names
}

// Freeze writes a location's level to its file, drops it from memory and takes its
// settlements out of the global map; a thaw restores them from the save. The level
// must not tick again afterwards. To save one that keeps running, use writeLocation.
func (wm *WorldManager) Freeze(loc *campaign.Location, s *MainState) error {
	if b := loc.Boarding; b != nil && !b.Taken && s != nil && s.level != nil && countLevelColonists(s.level, s.colonyName()) == 0 {
		// Left with none of the player's aboard, the ship goes on with its
		// crew: whoever of them was taken prisoner is theirs again (getting a
		// ship, stage 2).
		for _, e := range prisonersOn(s.level) {
			breakOut(e)
		}
	}
	if err := wm.writeLocation(loc, s); err != nil {
		return err
	}
	// A boarded ship not taken goes on once the player leaves its deck with
	// none of theirs aboard, and its deck with it, saved as the ship's
	// (multiple_ships_plan.md, decision 12). A taken ship stays where it
	// was held, its deck and hold loot (decision 16).
	if wm.Campaign.ReleaseBoarding(loc) {
		log.Printf("[faction] %s released: its deck goes on with it", loc.ID)
	}
	for _, name := range locationSettlements(loc, s.colonyName()) {
		delete(settlement.Settlements, name)
	}
	delete(wm.loaded, loc.ID)
	delete(wm.lastVisit, loc.ID)
	delete(wm.owed, loc.ID)
	for _, sh := range wm.ships {
		if sh.orbitID == loc.ID {
			sh.orbitID = ""
		}
	}
	return nil
}

// writeLocation serializes a location's level to its per-location file and records
// view state. The level stays live.
func (wm *WorldManager) writeLocation(loc *campaign.Location, s *MainState) error {
	c := wm.Campaign
	if loc == nil || s == nil || s.level == nil {
		return fmt.Errorf("freeze: no location")
	}
	colony := s.colonyName()

	loc.CameraX, loc.CameraY, loc.CameraZ = s.camera.X, s.camera.Y, s.camera.Z
	loc.BuildMode = s.buildMode
	loc.Visited = true
	loc.Colonists = countLevelColonists(s.level, colony)
	// Faction presences: what lives there now is the record.
	reconcileFactions(c, loc, s.level)
	reconcileBoarding(c, loc, s)
	// Snapshot storage so the Global Inventory can read this site without
	// having to load its level file.
	loc.StorageSummary = storage.Summarize(
		storage.LevelProvider{Level: s.level},
		[]string{colony},
	)

	root := campaignRoot(c.Name)
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	rel := "loc_" + sanitizeName(loc.ID) + ".json.gz"
	if loc.Boarding != nil {
		// A ship's deck is the ship's level (decision 12), saved by its ID
		// as the player's ships' are.
		rel = "ship_" + sanitizeName(loc.ID) + ".json.gz"
		if s := c.DeckShip(loc); s != nil && s.Lost {
			// The player's own ship's file is written at a save only: until
			// then the last save still needs her as she was.
			rel = wreckFilePrefix + sanitizeName(loc.ID) + ".json.gz"
		}
	}
	sf := saveFile{
		Meta: SaveMeta{
			Name:       loc.ID,
			ScenarioID: loc.ScenarioID,
			MapID:      loc.MapID,
			Seed:       loc.Seed,
			SavedAt:    time.Now(),
			MapSizeW:   s.level.GetWidth(),
			MapSizeH:   s.level.GetHeight(),
			MapSizeZ:   s.level.GetDepth(),
		},
		WorldData: world.SaveLevel(s.level, locationSettlements(loc, colony)...),
	}
	blob, err := marshalSaveFile(sf)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, rel), blob, 0644); err != nil {
		return err
	}
	loc.SaveFile = rel
	if loc.SettlementName == "" {
		loc.SettlementName = colony
	}
	return nil
}

// buildParked loads (resumes) or generates a location's MainState WITHOUT
// entering it: listeners are detached so it can sit on the Star Map while the
// player shuffles colonists. Resume (EnterCurrent) re-attaches it.
func (wm *WorldManager) buildParked(locID string) (*MainState, error) {
	c := wm.Campaign
	loc := c.Locations[locID]
	if loc == nil {
		return nil, fmt.Errorf("activate: unknown location %q", locID)
	}
	colony := locationColonyName(c, loc)
	cfg := SettlementConfig{
		Name:         colony,
		ScenarioID:   loc.ScenarioID,
		MapID:        loc.MapID,
		Seed:         loc.Seed,
		ColonyName:   colony,
		CampaignMode: true,
	}
	if lore, ok := siteLoreFor(c.History, c.SiteHistory(loc)); ok {
		lore.apply(&cfg)
	}

	var ms *MainState
	if loc.SaveFile != "" {
		level, err := loadLocationLevel(filepath.Join(campaignRoot(c.Name), loc.SaveFile))
		if err != nil {
			return nil, err
		}
		ms, err = newMainStateFromLevel(level, cfg)
		if err != nil {
			return nil, err
		}
		if ms.MainSettlement == nil {
			if mset, ok := settlement.Settlements[colony]; ok {
				ms.MainSettlement = mset
			}
		}
		if loc.CameraZ != 0 || loc.CameraX != 0 || loc.CameraY != 0 {
			ms.camera.X, ms.camera.Y, ms.camera.Z = loc.CameraX, loc.CameraY, loc.CameraZ
		}
		if loc.BuildMode != "" {
			ms.buildMode = loc.BuildMode
		}
	} else {
		var err error
		ms, err = NewMainState(cfg)
		if err != nil {
			return nil, err
		}
	}

	ms.campaign = c
	ms.wm = wm
	ms.applyDoctrine()
	// Cache the generated map dimensions on the location so the Star Map can
	// size its icon without loading the level.
	if ms.level != nil {
		loc.MapW, loc.MapH = ms.level.GetWidth(), ms.level.GetHeight()
		// Capture a station's structure footprint for its Star Map icon
		// (recomputed if the stored grid resolution no longer matches).
		if loc.Kind == "station" && len(loc.StationFootprint) != stationFootprintDim {
			loc.StationFootprint = stationFootprint(ms.level)
		}
	}
	// The campaign (which holds researched techs in campaign mode) is only wired
	// up now, after MainState construction — re-sync anything that gates on it.
	ms.refreshResourceScanner()
	ms.storageInspector = newStorageInspectorModal(wm)
	ms.storageInspector.OnBeginRelocate = func(source *ecs.Entity, blueprint string, maxAvail int) {
		ms.BeginRelocate(source, blueprint, maxAvail)
	}
	loc.Visited = true
	spawnLocationFixtures(c, loc, ms.level)
	wm.missionLanded(loc, ms.level) // the mission's place, the first landing (expedition plan, stage 3)
	// Faction presences go on top of the history (built with the level) and
	// the fixtures: their stamps keep clear of both.
	materialiseFactions(c, loc, ms.level, ms.scenario)
	materialiseBoarding(c, loc, ms.level)
	if loc.Boarding != nil {
		if rec := c.DeckShip(loc); rec != nil && rec.Lost {
			ms.foundWreckParty(rec) // a ship of the player's (ship_lost.go)
		}
		ms.foundSettlementLate() // the hull alone: its landing spot is aboard
		ms.locationID = locID    // as addLoaded sets it: the deck's build menu has the helm
		ms.applyDoctrine()
	}
	bindPlayerSettlement(c, loc, ms) // a spreading race: the cursor orders the player's presence
	installCampaignStorageHook(c)
	// A derelict's growths, last of all (derelicts_corruption_plan.md,
	// stage 1): nothing above found their tiles taken.
	derelict.LayPending(ms.level)
	// Park it: detach listeners until the player Resumes.
	ms.teardown()
	return ms, nil
}

// stationFootprint downsamples a station level's structure into a square
// occupancy grid (one row bitmask per entry: bit j of row i set = that region
// contains a hull deck). Used to draw a map-shaped Star Map icon.
func stationFootprint(level *world.Level) []uint16 {
	w, h, d := level.GetWidth(), level.GetHeight(), level.GetDepth()
	if w <= 0 || h <= 0 {
		return nil
	}
	rows := make([]uint16, stationFootprintDim)
	for oy := 0; oy < stationFootprintDim; oy++ {
		y0, y1 := oy*h/stationFootprintDim, (oy+1)*h/stationFootprintDim
		for ox := 0; ox < stationFootprintDim; ox++ {
			x0, x1 := ox*w/stationFootprintDim, (ox+1)*w/stationFootprintDim
			if regionHasDeck(level, x0, x1, y0, y1, d) {
				rows[oy] |= 1 << uint(ox)
			}
		}
	}
	return rows
}

// regionHasDeck reports whether any tile in the [x0,x1)×[y0,y1) column region
// (across all Z) has a Floor — i.e. a hull deck marks the station's extent.
func regionHasDeck(level *world.Level, x0, x1, y0, y1, d int) bool {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			for z := 0; z < d; z++ {
				if ti := level.GetTileAt(x, y, z); ti != nil {
					if t, ok := ti.(*world.Tile); ok && !t.Floor.IsEmpty() {
						return true
					}
				}
			}
		}
	}
	return false
}

// spawnLocationFixtures materializes this location's quest fixtures (named
// bosses / bounty creatures / loot) into the level. Idempotent: only fixtures
// not yet Spawned are created, so re-entering never duplicates them and a
// fixture added after the first visit appears on the next trip.
func spawnLocationFixtures(c *campaign.Campaign, loc *campaign.Location, level *world.Level) {
	if loc == nil || level == nil {
		return
	}
	ax, ay, az := findStartingPlaza(level, level.SurfaceZ, 5)
	if ax == -1 {
		ax, ay, az = level.GetWidth()/2, level.GetHeight()/2, level.SurfaceZ
	}
	var mission missionCursor // the mission's structures, in a row (stage 3)
	for i := range loc.Fixtures {
		f := &loc.Fixtures[i]
		if f.Spawned || (f.Blueprint == "" && f.Structure == "") {
			continue
		}
		// Scatter fixtures around the plaza (datapads widely, so finding them
		// means exploring); freeLandingTile spirals to the nearest standable,
		// unoccupied tile from there.
		h := fixtureHash(f.QuestID+f.EventID, i)
		var ox, oy int
		if f.Kind == campaign.LoreDatapadKind {
			// A history datapad lies where its event happened.
			if gx, gy, gz, ok := generation.Origin(level, f.EventID); ok {
				x, y, z := freeLandingTile(level, gx, gy, gz)
				spawnFixtureDatapad(level, loc, f, x, y, z)
				continue
			}
			ox = (h%81 - 40) * 3
			oy = ((h/81)%81 - 40) * 3
		} else if f.Kind == "datapad" {
			ox = (h%81 - 40) * 3 // roughly ±120 tiles
			oy = ((h/81)%81 - 40) * 3
		} else if f.Kind == campaign.DerelictKind {
			// A rival ship that came back wrong lies out from the landing,
			// never off the map (FTL plan, stage 6).
			ox = (h%61 - 30) * 2
			oy = ((h/61)%61 - 30) * 2
			hw, hh := f.StructW/2+2, f.StructH/2+2
			ox = min(max(ax+ox, hw), level.GetWidth()-1-hw) - ax
			oy = min(max(ay+oy, hh), level.GetHeight()-1-hh) - ay
		} else if f.Kind == campaign.GateControlsKind {
			// The gate's vault: a walk from the landing, not beside it, on
			// ground the landing reaches (vaultSite).
			if vx, vy, ok := vaultSite(level, ax, ay, az, f.StructW, f.StructH, h); ok {
				ox, oy = vx-ax, vy-ay
			} else {
				ox = (35 + h%11) * (1 - 2*(h/11%2))
				oy = (h/22%41 - 20)
			}
			// Never off the map: the whole vault fits inside it.
			hw, hh := f.StructW/2+2, f.StructH/2+2
			ox = min(max(ax+ox, hw), level.GetWidth()-1-hw) - ax
			oy = min(max(ay+oy, hh), level.GetHeight()-1-hh) - ay
		} else if f.Kind == campaign.MissionKind {
			// The mission's place (stage 3): a walk from the landing, each
			// structure beside the one before, never off the map.
			ox, oy = missionOffset(level, ax, ay, az, f, &mission)
		} else if f.Kind == campaign.DrivePartKind {
			// The drive's part (the damaged opening): near the landing, on
			// ground it walks to, findable without a long trek.
			ox, oy = partOffset(loc, level, ax, ay, az, h)
		} else {
			ox = h%25 - 12
			oy = (h/25)%25 - 12
		}
		x, y, z := freeLandingTile(level, ax+ox, ay+oy, az)

		// Structure fixtures delegate everything to the generator script: it
		// builds the structure AND spawns/names the quest target (and any
		// guards) inside it via spawn_quest_target / spawn_entity_named. We
		// only feed it the quest context as params.
		if f.Structure != "" {
			sw, sh := f.StructW, f.StructH
			if sw <= 0 {
				sw = 9
			}
			if sh <= 0 {
				sh = 7
			}
			p := map[string]any{"quest_id": f.QuestID}
			for k, v := range f.Params { // a derelict's class, crew, occupants (FTL plan, stage 6)
				p[k] = v
			}
			if _, set := p["place_seed"]; !set && f.Structure == "crashed_ship" {
				// Its own seed, known before it is built (derelicts stage 2).
				p["place_seed"] = fixturePlaceSeed(loc, f, i)
			}
			if f.Kind == campaign.GateControlsKind {
				for k, v := range gateVaultParams(c, loc) {
					p[k] = v
				}
			}
			missionFirst := f.Kind == campaign.MissionKind && mission.n == 1
			generation.ClearFootprint(level, x-sw/2, y-sh/2, sw, sh)
			o := sitescript.Options{
				Params:     p,
				RNGSeed:    loc.Seed + int64(h),
				Seed:       loc.Seed + int64(h),
				BindTarget: func(qid, npc string) { c.BindQuestTargetName(qid, npc) },
			}
			if err := sitescript.RunStructureWith(level, f.Structure, x-sw/2, y-sh/2, sw, sh, o); err != nil {
				log.Printf("[fixture] structure %q for quest %s: %v", f.Structure, f.QuestID, err)
			}
			if missionFirst {
				placeSurvivors(c, loc, level, x, y+sh/2+2, z) // the derelict's sleepers, outside it
			}
			f.Spawned = true
			log.Printf("[fixture] generated structure %q for quest %s at %s [%d,%d,%d]",
				f.Structure, f.QuestID, loc.Name, x, y, z)
			continue
		}

		e, err := factory.Create(f.Blueprint, x, y, z)
		if err != nil {
			continue
		}
		if f.Name != "" {
			if e.HasComponent(rlcomponents.Description) {
				e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = f.Name
			} else {
				e.AddComponent(&rlcomponents.DescriptionComponent{Name: f.Name})
			}
		}
		if f.Kind == "datapad" || f.Kind == campaign.LoreDatapadKind {
			e.AddComponent(&components.DatapadComponent{QuestID: f.QuestID, EventID: f.EventID})
		} else if f.Kind == campaign.DrivePartKind {
			// No quest: the drive's repair order is what waits on it.
		} else {
			e.AddComponent(&components.QuestTargetComponent{QuestID: f.QuestID})
		}
		level.AddEntity(e)
		f.Spawned = true
		log.Printf("[fixture] spawned %s %q (%s) for quest %s at %s [%d,%d,%d]",
			f.Kind, f.Name, f.Blueprint, f.QuestID, loc.Name, x, y, z)
	}
}

// spawnFixtureDatapad places a datapad fixture at (x,y,z) and marks it spawned.
func spawnFixtureDatapad(level *world.Level, loc *campaign.Location, f *campaign.QuestFixture, x, y, z int) {
	e, err := factory.Create(f.Blueprint, x, y, z)
	if err != nil {
		log.Printf("[fixture] datapad for %s at %s: %v", f.EventID, loc.Name, err)
		return
	}
	e.AddComponent(&components.DatapadComponent{QuestID: f.QuestID, EventID: f.EventID})
	level.AddEntity(e)
	f.Spawned = true
}

func fixtureHash(id string, i int) int {
	h := i*2654435761 + 1
	for _, r := range id {
		h = h*16777619 + int(r)
	}
	if h < 0 {
		h = -h
	}
	return h
}

// Travel takes the ship in view to locID, resuming or loading/generating its
// level (parked) for the ship to orbit. The location left behind stays in memory
// if staffed, else it is frozen to disk. Fuel/roster are handled by the caller.
// The Star Map stays open afterward.
//
// The jump is instant: its days are added to the star date in one step and
// the levels left behind do not see them. A journey the player makes from
// the Star Map is played instead (BeginJourney, journey.go); Travel stays for
// the debug console, boarding a ship met in space, a resumed orbit and the
// tests.
func (wm *WorldManager) Travel(locID string) error {
	return wm.travel(wm.viewedShip(), locID)
}

// travel is Travel for sh.
func (wm *WorldManager) travel(sh *playerShip, locID string) error {
	if sh == nil {
		return errNoShip
	}
	c := wm.Campaign
	if c.Locations[locID] == nil {
		return fmt.Errorf("travel: unknown location %q", locID)
	}
	deck := wm.deckOrbit(sh, locID)
	if why := wm.stayReason(sh); why != "" && !wm.mayMove(sh, locID, deck) {
		return fmt.Errorf("%s", why)
	}
	if deck {
		return wm.switchOrbit(sh, locID)
	}
	jumpDays := c.TravelDays(sh.rec, locID)
	met, here, err := wm.leave(sh, locID, jumpDays)
	if err != nil || here {
		return err
	}
	// The jump takes time on the campaign clock; levels left behind don't see it.
	c.AdvanceDays(jumpDays)
	// The factions live through the jump's days (the level left behind is
	// still loaded if staffed, and skipped).
	c.StepFactions(wm.IsLoaded)
	return wm.arrive(sh, locID, met)
}

// deckOrbit reports whether going to locID is only a change of what sh is
// in orbit of at its place (multiple_ships_plan.md, decisions 14 and 15):
// onto the deck of a ship held or left there, or from such a deck back
// over the world.
func (wm *WorldManager) deckOrbit(sh *playerShip, locID string) bool {
	c := wm.Campaign
	place := sh.rec.LocationID
	if place == "" || sh.rec.InTransit() {
		return false
	}
	if s := c.DeckShip(c.Locations[locID]); s != nil {
		return c.ShipPlace(s) == place
	}
	return locID == place && sh.orbitID != "" && sh.orbitID != place && c.DeckShip(c.Locations[sh.orbitID]) != nil
}

// switchOrbit puts sh, at its place, in orbit of locID there (a ship's
// deck, or the world again): no jump, no time, no fuel. The level it
// leaves is frozen unless someone is on it, as on leaving a place; a deck
// left with nobody of the player's aboard lets its ship go on.
func (wm *WorldManager) switchOrbit(sh *playerShip, locID string) error {
	c := wm.Campaign
	if sh.orbitID == locID && wm.loaded[locID] != nil {
		return nil
	}
	left := sh.orbitID
	if cur := wm.loaded[left]; left != "" && cur != nil {
		if isStaffed(cur) || left == wm.view.world || wm.otherShipOrbiting(sh, left) {
			sh.orbitID = ""
		} else if err := wm.Freeze(c.Locations[left], cur); err != nil {
			return err
		}
	}
	sh.orbitID = ""
	wm.forgetLanding(left)
	dest := c.Locations[locID]
	if !dest.HasSite() {
		// Back from a deck where there is no world (a derelict's place, a
		// gate): the ship rests in empty space, over nothing.
		return wm.enforceLoadedCap()
	}
	ms := wm.loaded[locID]
	if ms != nil {
		spawnLocationFixtures(c, dest, ms.level)
		derelict.LayPending(ms.level)
	} else {
		var err error
		if ms, err = wm.buildParked(locID); err != nil {
			return err
		}
	}
	delete(wm.viewVisited, locID)
	wm.setOrbit(sh, locID, ms)
	orbit(ms)
	wm.forgetLanding(locID)
	return wm.enforceLoadedCap()
}

// leave is the first half of sh's jump to locID taking days: the faction ship
// it will meet (found where the fleets are as it starts; a gate jump meets
// none), the level it orbits frozen unless staffed or viewed, the route
// recorded. here is true when locID is already the loaded orbit (nothing
// done).
func (wm *WorldManager) leave(sh *playerShip, locID string, days int) (met *campaign.Encounter, here bool, err error) {
	c := wm.Campaign
	dest := c.Locations[locID]
	from := sh.rec.LocationID // origin of this jump, for the travel-route log
	// A jump between two lit gates takes the gates' jump_days (none) and
	// spends no time in flight, so nothing can meet it.
	if dest.Kind != campaign.EncounterKind && !c.GateJump(sh.rec, locID) {
		met = c.DetectInterception(from, locID, c.StarDate, days)
		if met != nil {
			met.ShipID = sh.rec.ID // the ship that met it (stage 2)
		}
	}
	left := sh.orbitID
	if cur := wm.loaded[sh.orbitID]; sh.orbitID != "" && cur != nil {
		if sh.rec.LocationID == locID {
			return nil, true, nil // already loaded
		}
		if isStaffed(cur) || sh.orbitID == wm.view.world || wm.otherShipOrbiting(sh, sh.orbitID) {
			// Staffed, the viewer is on it, or another ship of the
			// player's is over it: it stays loaded (a viewed one is frozen
			// when the viewer leaves, view.go).
			sh.orbitID = ""
		} else if err := wm.Freeze(c.Locations[sh.orbitID], cur); err != nil {
			return nil, false, err
		}
	}
	sh.orbitID = ""
	wm.forgetLanding(left)
	// Log the traversed route (both real, distinct locations) so the Star Map
	// can draw trade lines that darken with repeated use.
	c.RecordTravel(from, locID)
	return met, false, nil
}

// arrive is the second half of sh's jump: the ship at locID, in orbit of its
// level (loaded or built) unless it is empty space, what it sees and learns
// there, the faction ship met on the way, and the travel roll.
func (wm *WorldManager) arrive(sh *playerShip, locID string, met *campaign.Encounter) error {
	c := wm.Campaign
	dest := c.Locations[locID]
	// The Wreck Site and the gates are empty space: the ship sits there with
	// no level, nothing to orbit and nothing to land on. (The Star Map
	// refuses the jump to the Wreck Site; this keeps the state consistent if
	// anything else asks.) From a lit gate the ship can jump to another
	// (GateJump).
	if dest.Kind == campaign.AdriftKind || dest.Kind == campaign.GateKind || dest.Kind == campaign.DriftKind {
		c.Identify(dest)
		c.SeeAround(dest)
		sh.rec.LocationID = locID
		sh.orbitID = ""
		wm.forgetLanding()
		if s := c.DerelictAt(locID); s != nil {
			// A derelict adrift (getting_a_ship_plan.md, stage 3): the ship
			// goes into orbit of its deck, built the first time.
			c.FindDerelict(s)
			if err := wm.switchOrbit(sh, s.ID); err != nil {
				return err
			}
			sh.sense(met) // the sensor console as it is met (ship_posts.go)
			wm.noteInterception(met)
		}
		return nil
	}
	sh.rec.LocationID = locID
	c.Identify(dest)  // a blind jump learns what it jumped to on arrival
	c.SeeAround(dest) // and sees what lies within sight of it
	wm.forgetLanding(locID)
	delete(wm.viewVisited, locID) // in orbit: visited for real
	ms := wm.loaded[locID]
	if ms != nil {
		// A fixture added while this planet stayed loaded appears on arrival,
		// as it would on a thaw.
		spawnLocationFixtures(c, dest, ms.level)
		derelict.LayPending(ms.level) // a derelict's growths, after it
	} else {
		var err error
		if ms, err = wm.buildParked(locID); err != nil {
			return err
		}
	}
	wm.setOrbit(sh, locID, ms)
	orbit(ms)
	sh.sense(met) // the sensor console as it is met (ship_posts.go)
	wm.noteInterception(met)
	// From orbit the crew can see what holds the planet.
	for _, p := range c.RevealPresences(dest) {
		if d := campaign.LoadFactionData().Doctrine(p.Doctrine); d != nil {
			// Named by morph: the hive's identity is hidden (factions.md).
			message.PostMessage("Star Map", d.OrbitAlert(dest))
		}
	}
	if err := wm.enforceLoadedCap(); err != nil {
		return err
	}
	// Travelling stirs up new contracts: 1-in-6 chance of 1d4 fresh quests on
	// existing systems so the run keeps flowing.
	if added := c.MaybeTravelQuests(sh.rec); added > 0 {
		message.PostMessage("Mission", fmt.Sprintf("New contracts received (%d).", added))
	}
	return nil
}

// EnterStartingOrbit parks the location the ship in view is at so a session
// begins already in orbit of it — no fuel cost, no travel-quest roll — rather
// than "in transit". No-op if it is already in orbit or the ship is in empty
// space; away planets that were loaded come back either way.
func (wm *WorldManager) EnterStartingOrbit() error {
	if err := wm.enterStartingOrbit(); err != nil {
		return err
	}
	return wm.resumeAlongside() // a ship at a derelict, or firing on a ship (ship_guns.go)
}

// enterStartingOrbit is EnterStartingOrbit but for the decks ships are
// alongside.
func (wm *WorldManager) enterStartingOrbit() error {
	c := wm.Campaign
	sh := wm.viewedShip()
	if wm.noShipLeft() {
		wm.restoreLoaded() // the colonies come back into play with no ship
		return nil
	}
	if c == nil || sh == nil || sh.orbitID != "" {
		return nil
	}
	if sh.rec.InTransit() {
		// Between locations, at neither: nothing in orbit. Away planets
		// still come back.
		if err := wm.orbitOthers(); err != nil {
			return err
		}
		wm.restoreLoaded()
		return nil
	}
	if sh.rec.LocationID == "" {
		return wm.orbitOthers()
	}
	locID := sh.rec.LocationID
	if !c.Locations[locID].HasSite() {
		// Adrift at the Wreck Site or the gate: no level to park. Away planets
		// that were loaded still come back.
		if err := wm.orbitOthers(); err != nil {
			return err
		}
		wm.restoreLoaded()
		return nil
	}
	ms := wm.loaded[locID]
	if ms == nil {
		var err error
		if ms, err = wm.buildParked(locID); err != nil {
			return err
		}
	}
	wm.setOrbit(sh, locID, ms)
	orbit(ms)
	wm.forgetLanding(locID)
	if err := wm.orbitOthers(); err != nil { // the other ships' orbits (stage 2)
		return err
	}
	wm.restoreLoaded()
	return nil
}

// restoreLoaded thaws the away planets that were in memory when the campaign was
// saved. One that fails to load stays frozen rather than blocking the campaign.
func (wm *WorldManager) restoreLoaded() {
	var ids []string
	for id, loc := range wm.Campaign.Locations {
		if loc.Loaded && wm.loaded[id] == nil {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		ms, err := wm.buildParked(id)
		if err != nil {
			log.Printf("restore %s: %v", id, err)
			continue
		}
		wm.addLoaded(id, ms)
	}
}

// EnterCurrent re-attaches the parked location the ship in view is in orbit of
// and returns it for the state machine to switch to (this is what Resume does).
func (wm *WorldManager) EnterCurrent() (*MainState, error) {
	if wm.Current() == nil {
		sh := wm.viewedShip()
		if sh != nil && sh.rec.InTransit() {
			return nil, fmt.Errorf("in transit: nothing to land on until the ship arrives") // DRAFT
		}
		if sh == nil || sh.rec.LocationID == "" {
			return nil, fmt.Errorf("no location loaded — Travel first")
		}
		if wm.Campaign.ShipAdrift(sh.rec) {
			return nil, fmt.Errorf("adrift at the Wreck Site: nothing to land on — Travel to a world first")
		}
		if err := wm.travel(sh, sh.rec.LocationID); err != nil {
			return nil, err
		}
	}
	if wm.Campaign.Fight.On() && wm.viewedShip() != nil && wm.viewedShip().orbitID == wm.Campaign.Fight.EnemyID {
		return nil, fmt.Errorf("in a fight: she is seen from your own ship") // DRAFT
	}
	// Clear the transition flags set when this MainState opened the Star Map,
	// otherwise it would immediately bounce back to the overworld.
	wm.Current().done = false
	wm.Current().next = nil
	wm.Current().reattach()
	wm.view.world = wm.viewedShip().orbitID
	installCampaignStorageHook(wm.Campaign)
	wm.lastPlace = wm.view.world
	return wm.Current(), nil
}

// PlanetColonists returns the colonist entities on the currently-loaded level.
// In a spreading race's run (no ship, no orbit) it is the viewed planet's.
func (wm *WorldManager) PlanetColonists() []*ecs.Entity {
	ms := wm.Current()
	if spreadRun() {
		ms = wm.loaded[wm.view.world]
	}
	if ms == nil || ms.level == nil {
		return nil
	}
	colony := ms.colonyName()
	var out []*ecs.Entity
	for _, e := range ms.level.Entities {
		if components.IsColonyWorker(e, colony) {
			out = append(out, e)
		}
	}
	return out
}

// ViewedShipColonists returns the live worker entities aboard the ship in view —
// its roster, as the crew lists show it.
func (wm *WorldManager) ViewedShipColonists() []*ecs.Entity {
	return wm.viewedShip().colonists()
}

// tagColonistSettlement makes an entity a working colony member: cleared task,
// colony settlement, worker component.
func tagColonistSettlement(colonist *ecs.Entity, colony string) {
	if colonist.HasComponent(components.Settlement) {
		colonist.GetComponent(components.Settlement).(*components.SettlementComponent).Name = colony
	} else {
		colonist.AddComponent(&components.SettlementComponent{Name: colony})
	}
	if colonist.HasComponent(components.Worker) {
		colonist.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = nil
	} else {
		colonist.AddComponent(&components.WorkerComponent{SelfDefend: true})
	}
}

// SeedShipCrew spawns n starting colonists as entities inside the hull of the
// ship in view (a new run's ship, which the run opens on).
func (wm *WorldManager) SeedShipCrew(n int) {
	wm.seedShipCrew(wm.viewedShip(), n)
}

// seedShipCrew is SeedShipCrew for sh.
func (wm *WorldManager) seedShipCrew(sh *playerShip, n int) {
	lvl := sh.level()
	if lvl == nil {
		return
	}
	shipName := sh.name()
	cx, cy, cz := sh.hull().Center()
	if st := campaign.PlayerDoctrine(wm.Campaign).ShipStart(); st != nil {
		wm.seedRaceCrew(lvl, st, shipName, cx, cy, cz)
		return
	}
	if livesRun(wm.Campaign) {
		// Humans (colonist lives, after play): nobody starts awake; the crew
		// sleep in the pods with everyone else and the player wakes them.
		seedShipLives(wm.Campaign, sh.hull(), lvl, nil)
		if testWakeOnSeed {
			for _, p := range sh.pods() {
				if n <= 0 {
					break
				}
				if _, err := wm.WakeSleeper(p); err == nil {
					n--
				}
			}
		}
		return
	}
	// The crew's composition is the player doctrine's (SeedShipCrew's n split
	// by share): n colonists for the colony.
	var crew []*ecs.Entity
	defer func() { seedShipLives(wm.Campaign, sh.hull(), lvl, crew) }() // their lives, and the sleepers' pods
	for _, bp := range crewBlueprints(wm.Campaign, n) {
		ce, err := factory.Create(bp, 0, 0, 0)
		if err != nil {
			continue
		}
		x, y, z := freeLandingTile(lvl, cx, cy, cz)
		if ce.HasComponent(rlcomponents.Position) {
			ce.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(x, y, z)
		}
		tagColonistSettlement(ce, shipName)
		lvl.AddEntity(ce)
		crew = append(crew, ce)
	}
}

// BeamDown transfers a specific colonist aboard the ship in view to the level
// it orbits. Takes the entity (not a roster index) so a background tick that
// reorders or removes crew between selection and beam can't send down the wrong
// colonist.
func (wm *WorldManager) BeamDown(colonist *ecs.Entity) error {
	if wm.Current() == nil || wm.Current().level == nil {
		return fmt.Errorf("no location loaded — Travel first")
	}
	if r := wm.shipAwayReason(); r != "" {
		return fmt.Errorf("%s", r)
	}
	sh := wm.viewedShip()
	if colonist == nil || !sh.has(colonist) {
		return fmt.Errorf("no colonist selected")
	}
	// In enviro gear (enviro_outfit_plan.md, decision 4, on unless the
	// player turned it off): a piece from the suit locker in each empty
	// slot; armour worn stays on (decision 9).
	if !wm.beamBare {
		if sc := sh.enviroLocker(); sc != nil {
			workerai.FillEmptyFrom(colonist, sc)
		}
	}
	level := wm.Current().level
	bx, by, bz := wm.landingZone()
	x, y, z := freeLandingTile(level, bx, by, bz)
	if loc := wm.Campaign.Locations[sh.orbitID]; wm.Campaign.DeckShip(loc) != nil {
		wm.dressHoledCrew(loc, wm.Current())
		if level.Air == nil {
			wm.Current().deckAir.update(level, nil, 0) // not looked at yet
		}
		if err := sh.protectForDeck(colonist, level, x, y, z, loc.Name); err != nil {
			return err
		}
	}
	// Remove from the ship BEFORE repositioning: RemoveEntity clears the spatial
	// index at the entity's current position, so moving it first would leave a
	// stale occupant on the old ship tile.
	sh.level().RemoveEntity(colonist)
	if colonist.HasComponent(rlcomponents.Position) {
		colonist.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(x, y, z)
	}
	tagColonistSettlement(colonist, wm.currentColonyName())
	level.AddEntity(colonist)
	here := wm.orbitOf(sh) // the world the ship is over (or a ship's deck there)
	wm.contactFactions(here)
	if countLevelColonists(level, wm.currentColonyName()) == 1 {
		wm.Campaign.RecordLive("colony_founded", here, map[string]string{"colony": wm.Campaign.ColonyDisplayName()})
	}
	return nil
}

// BeamUp moves one colonist from the level the ship in view orbits back aboard.
func (wm *WorldManager) BeamUp(e *ecs.Entity) error {
	if wm.Current() == nil || wm.Current().level == nil {
		return fmt.Errorf("no location loaded")
	}
	if r := wm.shipAwayReason(); r != "" {
		return fmt.Errorf("%s", r) // the colonist is on a world the ship is not over
	}
	sh := wm.viewedShip()
	if sh.level() == nil {
		return fmt.Errorf("the ship is not available")
	}
	if e == nil {
		return fmt.Errorf("beam up: no colonist")
	}
	if limit := sh.awakeLimit(); limit > 0 && len(sh.colonists()) >= limit {
		return fmt.Errorf("ship roster is full (%d/%d)", len(sh.colonists()), limit)
	}
	// No beaming through ground.
	if e.HasComponent(rlcomponents.Position) {
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if !campaign.OpenToSky(wm.Current().level, pc.GetX(), pc.GetY(), pc.GetZ()) {
			return fmt.Errorf("colonist is not open to the sky — no beaming through ground")
		}
	}
	if e.HasComponent(components.Worker) {
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			wc.CurrentTask.Stop()
		}
		wc.CurrentTask = nil
	}
	// Transfer the entity from the planet level to a free tile in the ship hull.
	wm.Current().level.RemoveEntity(e)
	shipLvl := sh.level()
	cx, cy, cz := sh.hull().Center()
	x, y, z := freeLandingTile(shipLvl, cx, cy, cz)
	if e.HasComponent(rlcomponents.Position) {
		e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(x, y, z)
	}
	tagColonistSettlement(e, sh.name()) // now a ship-settlement member
	shipLvl.AddEntity(e)
	// Back aboard, the enviro outfit goes into the suit locker by itself
	// (decision 2); other armour stays as it was.
	if sc := sh.enviroLocker(); sc != nil {
		workerai.StowOutfit(e, sc)
	}
	if countLevelColonists(wm.Current().level, wm.currentColonyName()) == 0 {
		wm.Campaign.RecordLive("colony_left", wm.orbitOf(sh), map[string]string{"colony": wm.Campaign.ColonyDisplayName()})
	}
	return nil
}

func campaignColonyName(c *campaign.Campaign) string {
	if c.Name != "" {
		return c.Name + " Colony"
	}
	return "Colony Alpha"
}

// locationColonyName returns the location's own colony settlement name, assigning
// it on first use. Every planet needs its own: settlements live in a global map
// keyed by name, so a shared name would mean a shared task queue and storage owner.
func locationColonyName(c *campaign.Campaign, loc *campaign.Location) string {
	if loc.SettlementName == "" {
		loc.SettlementName = campaignColonyName(c) + " @ " + loc.Name
	}
	return loc.SettlementName
}

// currentColonyName is the colony settlement of the place the ship in view is
// at (the location it orbits).
func (wm *WorldManager) currentColonyName() string {
	loc := wm.orbitOf(wm.viewedShip())
	if loc == nil {
		return ""
	}
	return locationColonyName(wm.Campaign, loc)
}

// SaveCampaign writes every loaded location's level, the ship, and the campaign root
// file. Everything stays live. s is the level the player saved from (nil from the
// dashboard with nothing in orbit); the star date lives on the campaign itself.
func (wm *WorldManager) SaveCampaign(s *MainState) error {
	c := wm.Campaign
	if c == nil {
		return fmt.Errorf("save: no campaign")
	}
	for id, loc := range c.Locations {
		ms := wm.loaded[id]
		loc.Loaded = ms != nil
		if ms != nil {
			if err := wm.writeLocation(loc, ms); err != nil {
				return err
			}
		}
	}
	if err := wm.freezeShips(); err != nil {
		return err
	}
	wm.saveView() // what the player is looking at (decision 11)
	root := campaignRoot(c.Name)
	if err := os.MkdirAll(root, 0755); err != nil {
		return err
	}
	if err := writeGz(filepath.Join(root, "campaign.json.gz"), c); err != nil {
		return err
	}
	dropGoneShipFiles(c, root)
	return nil
}

// dropGoneShipFiles deletes the level file of every ship no longer in the
// list (a boarded ship's deck once the ship is wiped for good), and of a
// lost ship as she was or a reclaimed one's wreck, once the campaign that no
// longer names it is written: until then a save on disk may still need it.
func dropGoneShipFiles(c *campaign.Campaign, root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		id, ok := strings.CutPrefix(e.Name(), "ship_")
		wreck := false
		if !ok {
			id, wreck = strings.CutPrefix(e.Name(), wreckFilePrefix)
		}
		if !ok && !wreck || e.IsDir() {
			continue
		}
		id, ok = strings.CutSuffix(id, ".json.gz")
		if !ok || shipFileNamed(c, id, wreck) {
			continue
		}
		if err := os.Remove(filepath.Join(root, e.Name())); err != nil {
			log.Printf("save: %s: %v", e.Name(), err)
		}
	}
}

// wreckFilePrefix begins the name of a lost ship's level file.
const wreckFilePrefix = "wreck_"

// shipFileNamed reports whether a ship of the list keeps its level in
// ship_<id>.json.gz, or for wreck in wreck_<id>.json.gz.
func shipFileNamed(c *campaign.Campaign, id string, wreck bool) bool {
	for _, s := range c.Ships {
		if s.Lost == wreck && (s.ID == id || sanitizeName(s.ID) == id) {
			return true
		}
	}
	return false
}

// LoadCampaign reads a campaign root file (no level is loaded yet — the caller
// activates the current location).
func LoadCampaign(name string) (*campaign.Campaign, error) {
	var c campaign.Campaign
	if err := readGz(filepath.Join(campaignRoot(name), "campaign.json.gz"), &c); err != nil {
		return nil, err
	}
	// A campaign of another version is refused, not migrated.
	if err := campaign.CheckLoadedCampaign(&c); err != nil {
		which := "an older"
		if c.Version > campaign.CampaignVersion {
			which = "a newer"
		}
		return nil, fmt.Errorf("campaign %q is from %s version of the game (save version %d, need %d) and can't be loaded; start a new expedition", name, which, c.Version, campaign.CampaignVersion)
	}
	return &c, nil
}

// ListCampaigns returns the names of saved campaigns.
func ListCampaigns() []string {
	entries, err := os.ReadDir(campaignDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(campaignDir, e.Name(), "campaign.json.gz")); err == nil {
			out = append(out, e.Name())
		}
	}
	return out
}

func loadLocationLevel(path string) (*world.Level, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sf, err := unmarshalSaveFile(raw)
	if err != nil {
		return nil, err
	}
	return world.LoadSaveData(sf.WorldData), nil
}

// gzip helpers reused for the campaign root file.
func writeGz(path string, v any) error {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if err := json.NewEncoder(gz).Encode(v); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0644)
}

func readGz(path string, v any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return json.Unmarshal(raw, v)
	}
	defer gz.Close()
	data, err := io.ReadAll(gz)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

// fixturePlaceSeed is a wreck fixture's own seed (derelicts stage 2): its
// site's seed and its fixture hash, 52 bits so it keeps exact as a JSON
// number. Its look and decay roll from it, so the Star Map reads them
// before the wreck is built.
func fixturePlaceSeed(loc *campaign.Location, f *campaign.QuestFixture, i int) float64 {
	return float64(uint64(loc.Seed+int64(fixtureHash(f.QuestID+f.EventID, i))) & (1<<52 - 1))
}
