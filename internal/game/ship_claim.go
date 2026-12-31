package game

import (
	"fmt"
	"log"
	"slices"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Claiming a ship (getting_a_ship_plan.md, section 2 and stage 1). On the
// deck of a ship that is not the player's (held by a boarding, or taken and
// left with no owner), the player orders one of their people to take the
// helm (the Take the helm order, cursor_tool_helm.go). When that person
// reaches it, the ship is the player's if the player's people able to fight
// on that deck outnumber its crew able to fight there, or none of its crew
// is left (the owner: "Our crew onboard out numbers theirs and we take the
// helm. It does not need power or to be fully repaired."; decision 11:
// sleepers and the downed do not count).
//
// The change of owner is the campaign's (ClaimShip). The game then makes
// the deck's level, already loaded, the level of one of the player's ships:
// no new level. Its settlement aboard (the boarding party's) becomes the
// ship's, so the player's people aboard are its crew; the fixtures of kinds
// the crew can use (data/hulls.json, claimed_usable) are theirs, the hold
// among them. The ship's crew that was outnumbered then decide, surrender
// or fight on (stage 2: prisoners.go).

// helmBlueprint is the fixture a ship is claimed at.
const helmBlueprint = "helm"

// claimedShip reports a ship of the player's whose hull is none of
// data/hulls.json's: one taken from another people (its make that people's
// class: a scout, a freighter, the grey saucer; its deck the hull its
// people built) or one launched from a shipyard (yardBuiltMake; its deck
// the hull the player built).
func claimedShip(rec *campaign.Ship) bool {
	return rec != nil && rec.Owner == campaign.OwnerPlayer && rec.Make != "" && ship.HullFor(rec.Make).ID != rec.Make
}

// hullOn is the hull of sh's ship on level (its own level, or the one it is
// being built from): a claimed ship's has its middle where its people's
// hull was stamped.
func (sh *playerShip) hullOn(level *world.Level) *ship.Hull {
	if !claimedShip(sh.rec) {
		return ship.HullFor(sh.rec.Make)
	}
	x, y, z := 0, 0, 0
	if level != nil {
		x, y, z = level.GetWidth()/2, level.GetHeight()/2, level.SurfaceZ
		for _, r := range []string{shipMiddleRegion, "boarding_ship"} {
			if pts := level.Regions[r]; len(pts) > 0 {
				x, y, z = pts[0][0], pts[0][1], pts[0][2]
				break
			}
		}
	}
	name := upperFirst(sh.rec.Make)
	if sh.rec.Make == yardBuiltMake {
		name = yardDisplayName
	}
	return ship.Claimed(sh.rec.Make, name, x, y, z)
}

// deckState is the deck location whose loaded level is level, and its
// state; nil when level is no deck of a ship that is not the player's.
func (wm *WorldManager) deckState(level *world.Level) (*campaign.Location, *MainState) {
	if wm == nil || level == nil {
		return nil, nil
	}
	for id, ms := range wm.loaded {
		if ms.level != level {
			continue
		}
		if loc := wm.Campaign.Locations[id]; wm.Campaign.DeckShip(loc) != nil {
			return loc, ms
		}
	}
	return nil, nil
}

// ableToFight reports whether e can fight now: alive, not down with a grave
// wound, not asleep in a bed (decision 11).
func ableToFight(e *ecs.Entity) bool {
	if e == nil || e.HasComponent(rlcomponents.Dead) || workerai.IsDown(e) {
		return false
	}
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok && wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		if sr, ok := wc.CurrentTask.Data.(*task_requests.SleepRequest); ok && sr.OnBed {
			return false
		}
	}
	return true
}

// claimOdds is the player's people able to fight on deck loc's level and
// the ship's crew able to fight there.
func claimOdds(c *campaign.Campaign, loc *campaign.Location, ms *MainState) (ours, theirs int) {
	for _, e := range ms.level.Entities {
		if components.IsColonyWorker(e, ms.colonyName()) && ableToFight(e) {
			ours++
		}
	}
	if b := loc.Boarding; b != nil {
		id := b.FleetID
		if f := c.FleetByID(b.FleetID); f != nil {
			id = f.Presence.ID
		}
		for _, e := range presenceBodies(ms.level, id) {
			if ableToFight(e) {
				theirs++
			}
		}
	}
	return ours, theirs
}

// deckCrew is the crew of the ship whose deck is loc, loaded as ms, alive
// on it (able and down), and their doctrine.
func deckCrew(c *campaign.Campaign, loc *campaign.Location, ms *MainState) ([]*ecs.Entity, string) {
	b := loc.Boarding
	if b == nil {
		return nil, ""
	}
	id := b.FleetID
	if f := c.FleetByID(b.FleetID); f != nil {
		id = f.Presence.ID
	}
	return presenceBodies(ms.level, id), b.Doctrine
}

// helmsOn is every helm standing on level.
func helmsOn(level *world.Level) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == helmBlueprint && !e.HasComponent(rlcomponents.Dead) {
				out = append(out, e)
			}
		}
	}
	return out
}

// claimWhy is why a person at the helm of deck loc would not make the ship
// the player's now (DRAFT), "" when they would.
func (wm *WorldManager) claimWhy(loc *campaign.Location, ms *MainState) string {
	c := wm.Campaign
	if loc == nil || ms == nil || ms.level == nil {
		return "there is no ship here to take" // DRAFT
	}
	if why := c.CanClaim(c.DeckShip(loc)); why != "" {
		return why
	}
	if len(helmsOn(ms.level)) == 0 {
		return "there is no helm aboard" // DRAFT
	}
	ours, theirs := claimOdds(c, loc, ms)
	switch {
	case theirs == 0:
		return ""
	case ours <= theirs:
		return fmt.Sprintf("outnumbered: %d of yours able to fight aboard against %d of theirs; you need %d more", ours, theirs, theirs-ours+1) // DRAFT
	}
	return ""
}

// takeHelm is workerai.TakeHelm: e has reached the helm. When the ship
// would be the player's now, the claim is made at the end of the step (the
// level is mid-update); else the player is told why not.
func (wm *WorldManager) takeHelm(level *world.Level, e *ecs.Entity, x, y, z int) string {
	loc, ms := wm.deckState(level)
	if loc == nil {
		return "This ship is ours already" // DRAFT
	}
	if why := wm.claimWhy(loc, ms); why != "" {
		message.PostMessage("Alert", fmt.Sprintf("The %s is not yours yet: %s.", loc.Name, why)) // DRAFT
		return "The ship is not ours yet"                                                        // DRAFT
	}
	for _, id := range wm.claims {
		if id == loc.ID {
			return ""
		}
	}
	wm.claims = append(wm.claims, loc.ID)
	return ""
}

// settleClaims makes each deck whose helm was taken this step a ship of the
// player's. live is the level the player is on: claimed under them, the
// ship is the one in view and they are aboard it.
func (wm *WorldManager) settleClaims(live *MainState) {
	ids := wm.claims
	wm.claims = nil
	for _, id := range ids {
		loc, ms := wm.Campaign.Locations[id], wm.loaded[id]
		if loc == nil || ms == nil || wm.claimWhy(loc, ms) != "" {
			continue // taken back, or left, before the step ended
		}
		was, wreck, lost := loc.Name, wm.Campaign.DeckShip(loc).Wreck, wm.Campaign.DeckShip(loc).Lost
		ours, theirs := claimOdds(wm.Campaign, loc, ms)
		// The crew as they stand at the helm's taking (getting a ship, stage
		// 2): read before the claim drops the ship's fleet.
		crew, doctrine := deckCrew(wm.Campaign, loc, ms)
		sh, err := wm.claimDeck(loc, ms)
		if err != nil {
			log.Printf("[claim] %s: %v", id, err)
			continue
		}
		log.Printf("[claim] %s claimed as %s (%s)", id, sh.title(), sh.name())
		if wm.viewedShip() == nil {
			// Taken by a party left aboard with no ship: she is theirs now.
			if err := wm.setViewShip(sh.rec.ID); err != nil {
				log.Printf("[claim] %s into view: %v", id, err)
			}
		}
		if ms == live {
			wm.view.ship = sh.rec.ID
			wm.lastPlace = shipStop(sh.rec.ID)
			if sh.ms != ms {
				// Its deck enlarged, the ship has a state of its own: the
				// player goes on aboard it.
				if nm, err := wm.EnterShip(); err == nil {
					nm.refreshHUD() // its hold on the HUD at once, not 30 frames on
					live.teardown()
					live.next, live.done = nm, true
				}
			}
		}
		line := fmt.Sprintf("The %s is yours: your people hold its helm. She is the %s now.", was, sh.title()) // DRAFT
		if lost {
			line = sh.backLine()
		}
		dec := wm.decideCrew(sh, crew, doctrine, ours, theirs)
		if l := dec.line(); l != "" {
			line += " " + l
		}
		if wreck {
			line += " She has no hull and her FTL drive is dead: mend some of her hull before she travels, and build a drive to jump." // DRAFT
		}
		if l := sh.claimedAirLine(lost); l != "" {
			line += " " + l
		}
		if dec.rolled {
			log.Printf("[claim] %s: surrender chance %.2f, %d surrendered, %d fight on, %d down taken", sh.rec.ID, dec.chance, dec.surrendered, dec.fightOn, dec.downed)
		}
		message.PostMessage("Alert", line)
	}
}

// claimDeck makes the ship whose deck is loc, loaded as ms, the player's
// (the campaign's ClaimShip) and ms the level of one of the player's ships.
func (wm *WorldManager) claimDeck(loc *campaign.Location, ms *MainState) (*playerShip, error) {
	c := wm.Campaign
	rec := c.DeckShip(loc)
	old, name := ms.colonyName(), ""
	if rec != nil && rec.Lost {
		// Hers before (ship_lost.go): she comes back as herself, by the name
		// her hold and what was built aboard are owned by.
		if _, err := c.Reclaim(rec); err != nil {
			return nil, err
		}
		name = rec.Name
	} else {
		if _, err := c.ClaimShip(rec, shipTitleFor(c, newShipIndex(c))); err != nil {
			return nil, err
		}
		name = freeShipName(c)
		rec.Name = name
		rec.RosterCap = awakeFloor(countLevelColonists(ms.level, old)) // the beds aboard raise it (awakeLimit; ship stations, stage 2a)
	}

	// Its settlement aboard, the boarding party's, is the ship's: the
	// player's people aboard are its crew, what they built and the hold of
	// the kinds they use theirs.
	st := ms.MainSettlement
	if st == nil {
		st = settlement.Settlements[old]
	}
	delete(settlement.Settlements, old)
	if st != nil {
		st.Name = name
		settlement.Settlements[name] = st
	}
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			takeOver(e, old, name)
		}
	}
	for n := range settlement.Settlements {
		if strings.HasSuffix(n, ":"+loc.ID) {
			delete(settlement.Settlements, n) // a faction's settlement of the deck, if any
		}
	}

	// The level is the ship's from now on.
	id := loc.ID
	delete(wm.loaded, id)
	delete(wm.lastVisit, id)
	delete(wm.owed, id)
	delete(wm.lastDamage, id)
	if wm.view.world == id {
		wm.view.world = "" // aboard a ship now, not viewing a world
	}
	delete(wm.viewVisited, id)
	ms.locationID = ""
	ms.scenario = nil
	ms.settlementCfg.Name, ms.settlementCfg.ColonyName = name, name
	ms.settlementCfg.LightingMode, ms.settlementCfg.LightingAmbient = "fixed", shipAmbient(rec)
	ms.level.LightMode, ms.level.FixedAmbient = "fixed", shipAmbient(rec)
	ms.gm.suppressSpawns = true
	if livesRun(c) {
		ms.level.RevealAll = true
	}
	sh := &playerShip{rec: rec, wm: wm}
	if st == nil {
		st = wm.ensureShipSettlement(sh, ms.level)
	}
	ms.MainSettlement = st
	sh.ms = ms
	wm.ships = append(wm.ships, sh)
	ms.applyDoctrine() // aboard now: a ship's build menu
	// Its deck is the standard size from now on (decision 16): the
	// boarding level's contents moved into a ship level as every ship of
	// the player's has, its orders with them.
	if big := enlargedDeck(ms.level, st); big != ms.level {
		if err := wm.shipStateFor(sh, big); err != nil {
			return sh, err
		}
	}

	// The ships that were over the deck are over the place again, as the
	// claimed ship is.
	place := rec.LocationID
	for _, o := range wm.ships {
		if o.orbitID != id {
			continue
		}
		o.orbitID = ""
		if err := wm.orbitPlace(o, place); err != nil {
			return sh, err
		}
	}
	if pm := wm.loaded[place]; pm != nil {
		sh.orbitID = place
	}
	wm.forgetLanding(id, place)
	return sh, wm.enforceLoadedCap()
}

// orbitPlace puts sh in orbit of its place again, building the place's
// level if it is not loaded (a place with no site leaves it over nothing).
func (wm *WorldManager) orbitPlace(sh *playerShip, place string) error {
	ms := wm.loaded[place]
	if ms == nil {
		loc := wm.Campaign.Locations[place]
		if loc == nil || !loc.HasSite() {
			return nil
		}
		var err error
		if ms, err = wm.buildParked(place); err != nil {
			return err
		}
	}
	wm.setOrbit(sh, place, ms)
	if sh == wm.viewedShip() {
		orbit(ms)
	}
	return nil
}

// takeOver makes e, on a deck the settlement old claimed for the ship's
// settlement name, the ship's: its people (their settlement), what they
// built, and the containers of the kinds the crew can use (the hold).
func takeOver(e *ecs.Entity, old, name string) {
	if e == nil {
		return
	}
	if sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent); ok && sc.Name == old {
		sc.Name = name
	}
	if p := components.PrisonerOf(e); p != nil && p.Held == old {
		p.Held = name // the party's prisoners are the ship's (stage 2)
	}
	built := false
	if bc, ok := e.GetComponent(components.Built).(*components.BuiltComponent); ok && bc.By == old {
		bc.By, built = name, true
	}
	if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
		owner := sc.OwnedBy
		ours := owner == old || owner == "" || settlement.Settlements[owner] == nil
		if ours && (built || owner == old || ship.UsableAboardClaimed(e.Blueprint)) {
			sc.OwnedBy = name
		}
	}
}

// unusableAboard reports a fixture aboard a claimed ship that is particular
// to the people it was taken from (data/hulls.json, claimed_usable): no work
// is done at it. What the crew built is theirs.
func unusableAboard(sh *playerShip, e *ecs.Entity) bool {
	if sh == nil || e == nil || !claimedShip(sh.rec) || !isFixture(e) {
		return false
	}
	return components.BuiltBy(e) != sh.name() && !ship.UsableAboardClaimed(e.Blueprint)
}

// unusableWork reports a task at a fixture aboard a claimed ship that does
// nothing for the crew (workerai.Unpowered's part for claimed ships).
func (wm *WorldManager) unusableWork(level *world.Level, x, y, z int) bool {
	sh := wm.shipOfLevel(level)
	if sh == nil || !claimedShip(sh.rec) {
		return false
	}
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if unusableAboard(sh, e) {
			return true
		}
	}
	for _, e := range level.StaticEntities {
		if px, py, pz, ok := entityXYZ(e); ok && px == x && py == y && pz == z && unusableAboard(sh, e) {
			return true
		}
	}
	return false
}

// freeShipName is the settlement name for the player's next ship: the next
// "<colony> Ship <n>" that no ship or settlement has.
func freeShipName(c *campaign.Campaign) string {
	taken := map[string]bool{}
	for _, s := range c.Ships {
		taken[s.Name] = true
	}
	for i := len(c.ShipsOf(campaign.OwnerPlayer)) - 1; ; i++ {
		if n := shipNameFor(c, max(i, 0)); !taken[n] && settlement.Settlements[n] == nil {
			return n
		}
	}
}

// bridgeRooms are the names the ship stamps give a hull's command room:
// the keel's bridge, the saucer's cockpit.
var bridgeRooms = []string{"Bridge", "Cockpit"}

// placeBridgeHelm stands a helm in a boarded ship's command room, on the
// deck at cz (the owner, 2026-12-19: every boarded ship's deck gets a helm
// on its bridge when it is first built): the free floor tile nearest the
// room's middle, off its middle row (the keel's doorways run along it).
// With no such room, nearest the hull's middle (cx, cy).
func placeBridgeHelm(level *world.Level, cx, cy, cz int) *ecs.Entity {
	if len(helmsOn(level)) > 0 {
		return nil
	}
	x0, y0, x1, y1 := cx-4, cy-4, cx+4, cy+4
	mx, my := cx, cy-1
	for _, r := range level.Rooms {
		if r.Z == cz && slices.Contains(bridgeRooms, r.Name) {
			x0, y0, x1, y1 = r.X+1, r.Y+1, r.X+r.W-2, r.Y+r.H-2 // inside its walls
			mx, my = r.X+r.W/2, r.Y+r.H/2-1
			break
		}
	}
	bx, by, best := 0, 0, -1
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			t := level.GetTilePtr(x, y, cz)
			if !isStandable(level, x, y, cz) || t == nil || t.Floor.IsEmpty() {
				continue
			}
			if _, _, ok := besideOpen(level, x, y, cz); !ok {
				continue
			}
			if d := absI(x-mx) + absI(y-my); best < 0 || d < best {
				bx, by, best = x, y, d
			}
		}
	}
	if best < 0 {
		return nil
	}
	e, err := factory.Create(helmBlueprint, bx, by, cz)
	if err != nil {
		log.Printf("[claim] helm: %v", err)
		return nil
	}
	level.AddEntity(e)
	return e
}

// shipOnlyHere reports whether kind, built only aboard a ship, may be
// built here: aboard one of the player's ships, or the helm on the deck of
// a ship that is not theirs (the owner, 2026-12-19: for a hull whose helm
// is gone).
func (s *MainState) shipOnlyHere(kind string) bool {
	return s.aboardShip() || kind == helmBlueprint && s.onForeignDeck()
}

// onForeignDeck reports whether this level is the deck of a ship that is
// not the player's.
func (s *MainState) onForeignDeck() bool {
	if s.campaign == nil || s.locationID == "" {
		return false
	}
	return s.campaign.DeckShip(s.campaign.Locations[s.locationID]) != nil
}

// helmMenu is the build menu's category holding the helm alone, for the
// deck of a ship that is not the player's; ok false when the doctrine's
// menu has no category for it.
func helmMenu(st *campaign.DoctrineSettlement) (gui.BuildMenuCategory, bool) {
	if st == nil {
		return gui.BuildMenuCategory{}, false
	}
	cat := construction.GetBuildable(helmBlueprint).Category
	for _, c := range st.BuildMenu {
		if c.ID == cat {
			return gui.BuildMenuCategory{ID: c.ID, Label: c.Label, Types: []string{helmBlueprint}}, true
		}
	}
	return gui.BuildMenuCategory{}, false
}
