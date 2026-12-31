package game

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Multiple ships, stage 2 (docs/brainstorm/multiple_ships_plan.md, "As
// built (stage 2)"; docs/developer/the_ship.md): a second ship of the
// player's exists, made by a debug command only (cheat "ship <make>"); each
// ship is its own place, steps in the background as a staffed world does,
// and the player switches the view between ships as between worlds.
//
// A run with one ship plays exactly as before: nothing here draws from a
// shared random source, and every line or panel that names its ship does so
// only when there is more than one (manyShips).

// manyShips reports a run with more than one ship of the player's: where a
// message or panel could be about either, it names its ship.
func (wm *WorldManager) manyShips() bool { return wm != nil && len(wm.ships) > 1 }

// otherShipOrbiting reports whether a ship of the player's other than sh is
// in orbit of id (a world two ships are over stays loaded when one leaves).
func (wm *WorldManager) otherShipOrbiting(sh *playerShip, id string) bool {
	if wm == nil || id == "" {
		return false
	}
	for _, o := range wm.ships {
		if o != sh && o.orbitID == id {
			return true
		}
	}
	return false
}

// shipWord is what a line calls sh: "Ship" with one ship (as before), its
// name with more.
func (wm *WorldManager) shipWord(sh *playerShip) string {
	if wm.manyShips() && sh != nil {
		return sh.title()
	}
	return "Ship"
}

// theShip is how a sentence names sh: "the ship" with one, its name with
// more.
func (wm *WorldManager) theShip(sh *playerShip) string {
	if wm.manyShips() && sh != nil {
		return sh.title()
	}
	return "the ship"
}

// The cycle key's and the colonies list's stop for a ship, with more than
// one (with one the stop is "", the ship in view, as before).
const shipStopPrefix = "ship:"

// shipStop is ship id's stop.
func shipStop(id string) string { return shipStopPrefix + id }

// shipStops is the cycle's stops for the ships: "" (the ship in view) with
// one ship, one per ship in the list's order with more, none with no ship
// left.
func (wm *WorldManager) shipStops() []string {
	if wm.noShipLeft() {
		return nil
	}
	if !wm.manyShips() {
		return []string{""}
	}
	out := make([]string, 0, len(wm.ships))
	for _, sh := range wm.ships {
		out = append(out, shipStop(sh.rec.ID))
	}
	return out
}

// shipStopOf is the cycle's stop for the level s: its ship's, or "" for a world.
func (wm *WorldManager) shipStopOf(s *MainState) (string, bool) {
	sh := wm.shipOfState(s)
	if sh == nil {
		return "", false
	}
	if !wm.manyShips() {
		if sh != wm.viewedShip() {
			return "", false
		}
		return "", true
	}
	return shipStop(sh.rec.ID), true
}

// setViewShip makes id the ship in view: whose panels, hold, crew and
// travel the player has. The ship does not move.
func (wm *WorldManager) setViewShip(id string) error {
	if wm.shipByID(id) == nil {
		return fmt.Errorf("no ship %q", id) // DRAFT
	}
	wm.view.ship = id
	// Its world may have been frozen while it was out of sight (stage 6).
	return wm.orbitAgain(wm.shipByID(id))
}

// enterShipByID puts ship id in view and goes aboard ("" the ship in view).
func (wm *WorldManager) enterShipByID(id string) (*MainState, error) {
	if id != "" {
		if err := wm.setViewShip(id); err != nil {
			return nil, err
		}
	}
	return wm.EnterShip()
}

// shipOfStop is the ship a stop names, "" when it names none.
func shipOfStop(stop string) (string, bool) {
	return strings.CutPrefix(stop, shipStopPrefix)
}

// ViewShip puts ship id in view without going aboard (the dashboard's ship
// rows and the Star Map then show it). The world viewed is left.
func (wm *WorldManager) ViewShip(id string) error {
	if err := wm.setViewShip(id); err != nil {
		return err
	}
	wm.EndView()
	return nil
}

// shipLine is a ship's row on the dashboard's Ships tab: its name, make,
// where it is, fuel, shield, and who is awake (against its awake limit)
// and asleep; the ship in view marked ">". DRAFT.
func (wm *WorldManager) shipLine(sh *playerShip) string {
	c := wm.Campaign
	where := "nowhere"
	switch {
	case sh.rec.InTransit():
		where = "in transit to " + c.KnownName(c.Locations[sh.rec.Transit.To])
	case c.ShipAdrift(sh.rec):
		where = "adrift at " + c.ShipLocation(sh.rec).Name
	case c.ShipLocation(sh.rec) != nil:
		where = c.ShipLocation(sh.rec).Name
	}
	fuel := storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel")
	mark := "  " // the ship in view is marked
	if sh == wm.viewedShip() {
		mark = "> "
	}
	s := fmt.Sprintf("%s%s (%s) · %s · fuel %d", mark, sh.title(), sh.hull().Name, where, fuel)
	if sh.hasShieldRun() {
		s += fmt.Sprintf(" · shield %d", sh.shieldCondition())
	}
	if sh.driveKept() && sh.driveCondition() <= 99 {
		s += fmt.Sprintf(" · drive %d", int(sh.driveCondition())) // worn only (ship stations, stage 2a) DRAFT
	}
	if sh.rec.HullLost > 0 && sh.rec.Apart == 0 {
		s += fmt.Sprintf(" · hull %d/%d", sh.rec.HullLeft(), sh.rec.FullHull()) // DRAFT (ship_fight.go)
	}
	if sh.rec.Apart > 0 {
		s += " · breaks up in " + apartTime(sh.rec.Apart) // DRAFT (ship_lost.go)
	}
	awake := fmt.Sprintf("%d awake", len(sh.colonists()))
	if cap := sh.awakeLimit(); cap > 0 {
		awake = fmt.Sprintf("%d/%d awake", len(sh.colonists()), cap)
	}
	s += fmt.Sprintf(" · %s, %d asleep", awake, sh.sleepersLeft())
	if held := prisonersOn(sh.level()); len(held) > 0 {
		inBrig := 0
		for _, e := range held {
			if wm.inCell(sh.level(), e) {
				inBrig++
			}
		}
		s += fmt.Sprintf(" · %d prisoners, %d in the brig", len(held), inBrig) // DRAFT (getting a ship, stage 2)
	}
	return s
}

// saveView records for the save where a load opens (decision 11, and the
// owner's 2026-12-16 answer): the last ship or world the player was on,
// wherever they save from. Aboard a ship: ViewShip that ship, ViewWorld "".
// On a world: ViewWorld it, ViewShip the ship in view. Nowhere yet: the
// ship in view.
func (wm *WorldManager) saveView() {
	if wm.Campaign == nil {
		return
	}
	wm.Campaign.ViewShip, wm.Campaign.ViewWorld = wm.view.ship, ""
	if id, ok := shipOfStop(wm.lastPlace); ok {
		wm.Campaign.ViewShip = id
	} else if wm.lastPlace != "" {
		wm.Campaign.ViewWorld = wm.lastPlace
	}
}

// restoreViewShip opens a loaded run on the ship that was in view when it
// was saved (a run with one ship opens on it, as before).
func (wm *WorldManager) restoreViewShip() {
	if c := wm.Campaign; c != nil && wm.shipByID(c.ViewShip) != nil {
		wm.view.ship = c.ViewShip
	}
}

// ResumeView is where a loaded run opens: the world the player was last on
// when it was saved, if it can still be viewed; else aboard the ship in
// view (restored by NewWorldManager: the last ship they were on, or the
// first ship); nil with neither (a run with no ship: the dashboard).
func (wm *WorldManager) ResumeView() *MainState {
	c := wm.Campaign
	if c == nil {
		return nil
	}
	if c.ViewWorld != "" && c.Locations[c.ViewWorld] != nil {
		if ms, err := wm.ViewLocation(c.ViewWorld); err == nil {
			return ms
		}
	}
	if ms, err := wm.EnterShip(); err == nil {
		return ms
	}
	return nil
}

// orbitOthers puts every ship of the player's at a world with a site in orbit
// of it, building its level when none is loaded: a loaded run's other ships
// (the ship in view's is EnterStartingOrbit's).
func (wm *WorldManager) orbitOthers() error {
	c := wm.Campaign
	for _, sh := range wm.ships {
		if sh == wm.viewedShip() || sh.orbitID != "" || sh.rec.InTransit() || sh.rec.LocationID == "" {
			continue
		}
		id := sh.rec.LocationID
		if loc := c.Locations[id]; loc == nil || !loc.HasSite() {
			continue
		}
		ms := wm.loaded[id]
		if ms == nil {
			if l := c.Locations[id]; !l.Loaded && l.SaveFile != "" {
				continue // frozen under it when saved, out of sight (stage 6): built when it comes into view
			}
			var err error
			if ms, err = wm.buildParked(id); err != nil {
				return err
			}
		}
		wm.setOrbit(sh, id, ms)
	}
	return nil
}

// Second ship's crew (debug): how many awake, how many asleep. DRAFT.
const (
	secondShipAwake  = 2
	secondShipAsleep = 4
	secondShipFuel   = 20
)

// AddPlayerShip makes a ship of the player's of hull make at the place of
// the ship in view (stage 2: the debug command; nothing in play makes one):
// its own level, hold, fuel, shield, drive, pods, vat and awake limit as
// its hull gives them, and a small crew, some awake and some asleep. It is
// in orbit where the ship in view is. Refused under way (a ship made in
// flight would be at neither end with no journey of its own) and in a run
// with no ship.
func (wm *WorldManager) AddPlayerShip(mk string) (*playerShip, error) {
	c := wm.Campaign
	cur := wm.viewedShip()
	switch {
	case c == nil || cur == nil || shiplessRun():
		return nil, errNoShip
	case cur.rec.InTransit():
		return nil, fmt.Errorf("the ship in view is under way") // DRAFT
	}
	if mk == "" {
		mk = cur.rec.Make
	}
	if mk != "" && ship.HullFor(mk).ID != mk {
		return nil, fmt.Errorf("no hull %q (%s)", mk, strings.Join(hullIDs(), ", ")) // DRAFT
	}
	rec := c.AddShip(campaign.OwnerPlayer, cur.rec.LocationID)
	rec.Deck, rec.Make = true, mk
	rec.Name = freeShipName(c) // never one still in use, with a ship gone
	rec.Title = shipTitleFor(c, len(c.ShipsOf(campaign.OwnerPlayer))-1)
	rec.RosterCap = awakeFloor(0) // the beds aboard raise it (awakeLimit; ship stations, stage 2a)
	sh := &playerShip{rec: rec, wm: wm}
	wm.ships = append(wm.ships, sh)
	if err := wm.buildShip(sh); err != nil {
		return nil, err
	}
	wm.seedSecondCrew(sh, secondShipAwake, secondShipAsleep)
	wm.stockShipLockerRations(sh, secondShipFuel, nil, startingRations/2)
	if id := cur.orbitID; id != "" && wm.loaded[id] != nil {
		wm.setOrbit(sh, id, wm.loaded[id])
	}
	return sh, nil
}

// hullIDs is every hull's id, sorted.
func hullIDs() []string {
	ids := ship.HullIDs()
	sort.Strings(ids)
	return ids
}

// seedSecondCrew puts a made ship's crew aboard: its fixtures (bunks,
// shield, drive, vat, suit rack) and asleep people in pods, awake of them
// woken; a ship race's start crew (the greys) instead. Its people are drawn
// from a source of their own, seeded by the campaign and the ship, so the
// first ship's people are not drawn again and no shared source moves.
func (wm *WorldManager) seedSecondCrew(sh *playerShip, awake, asleep int) {
	c, lvl, h := wm.Campaign, sh.level(), sh.hull()
	if lvl == nil {
		return
	}
	if st := campaign.PlayerDoctrine(c).ShipStart(); st != nil {
		cx, cy, cz := h.Center()
		wm.seedRaceCrew(lvl, st, sh.name(), cx, cy, cz)
		return
	}
	for _, at := range h.BunkSpots() {
		if bed, err := factory.Create("bed", at[0], at[1], at[2]); err == nil {
			lvl.AddEntity(bed)
		}
	}
	seedShield(lvl, h)
	seedDrive(lvl, h)
	seedVat(lvl, h)
	seedSuitRack(lvl, h)
	rng := rand.New(rand.NewSource(c.Seed*7_777_793 + 104_729 + int64(c.ShipSeq)*15_485_863))
	n := min(awake+asleep, h.MaxPods())
	for _, at := range h.PodSpots(n) {
		p := lives.Roll(rng, lives.OriginExpedition)
		pod, err := factory.Create(stasisPodBlueprint, at[0], at[1], at[2])
		if err != nil {
			return
		}
		components.StasisPodOf(pod).Sleeper = &p
		setPodSprite(pod)
		lvl.AddEntity(pod)
	}
	seedEnviroLocker(lvl, h)
	for _, p := range sh.pods() {
		if awake <= 0 {
			break
		}
		if _, err := wm.WakeSleeper(p); err == nil {
			awake--
		}
	}
}

// vmPlayerShips is the vmtest state's "player_ships" with more than one ship: each
// one's id, name, place, orbit, fuel, awake and asleep, and which is in
// view (nil with one, so a one-ship run's state is as before).
func vmPlayerShips(wm *WorldManager) any {
	if !wm.manyShips() {
		return nil
	}
	var out []any
	for _, sh := range wm.ships {
		row := map[string]any{
			"id": sh.rec.ID, "name": sh.title(), "location_id": sh.rec.LocationID, "orbit": sh.orbitID,
			"in_transit": sh.rec.InTransit(), "in_view": sh == wm.viewedShip(),
			"fuel":   storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, "fuel"),
			"awake":  len(sh.colonists()),
			"asleep": sh.sleepersLeft(),
			"make":   sh.rec.Make,
			// The route ahead and the log (stage 6).
			"route":   vmRoute(sh),
			"reports": len(sh.rec.Reports),
			"unread":  sh.rec.UnreadReports(),
		}
		if sh.rec.HullLost > 0 {
			row["hull"], row["needs_drive"] = sh.rec.HullLeft(), sh.rec.NeedsDrive // hull lost, and whether she waits for a drive
		}
		if lvl := sh.level(); lvl != nil && claimedShip(sh.rec) {
			// A claimed or launched ship's deck (getting a ship, stage 4:
			// the standard size); a hull's ship is always that size.
			row["deck"] = fmt.Sprintf("%dx%dx%d", lvl.GetWidth(), lvl.GetHeight(), lvl.GetDepth())
		}
		out = append(out, row)
	}
	return out
}

// levelShipID is the ship whose level s is, with more than one ship ("" for
// a world, and with one ship: as before).
func (wm *WorldManager) levelShipID(s *MainState) string {
	if !wm.manyShips() {
		return ""
	}
	if sh := wm.shipOfState(s); sh != nil {
		return sh.rec.ID
	}
	return ""
}

// levelKey keys a background level's incidents: its location, or with more
// than one ship a ship's own stop.
func (wm *WorldManager) levelKey(s *MainState) string {
	if id := wm.levelShipID(s); id != "" {
		return shipStop(id)
	}
	return s.locationID
}

// levelLabel names a background level for the player: its world, "The
// Ship" with one ship, a ship's name with more.
func (wm *WorldManager) levelLabel(s *MainState) string {
	if id := wm.levelShipID(s); id != "" {
		return wm.shipByID(id).title()
	}
	return wm.locationLabel(s.locationID)
}

// encounterShip is the ship an encounter met: the one it names (nil when
// that ship is gone), the ship in view when it names none.
func (wm *WorldManager) encounterShip(e *campaign.Encounter) *playerShip {
	if e != nil && e.ShipID != "" {
		return wm.shipByID(e.ShipID)
	}
	return wm.viewedShip()
}

// encounterLine is the encounter's alert and popup line, naming the ship it
// met with more than one ship.
func (wm *WorldManager) encounterLine(e *campaign.Encounter) string {
	line := encounterText(wm.Campaign, e)
	if wm.manyShips() {
		line = wm.encounterShip(e).title() + ": " + line // DRAFT
	}
	return line
}

// isShipName reports whether name is one of the player's ships'
// settlements for the colony base b: "<b> Ship", or "<b> Ship <n>" from the
// second ship on (shipNameFor).
func isShipName(b, name string) bool {
	rest, ok := strings.CutPrefix(name, b+" Ship")
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	n, ok := strings.CutPrefix(rest, " ")
	if !ok || n == "" {
		return false
	}
	for _, r := range n {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// beamDownFrom is the storage inspector's beam down from source: the hold
// of the ship in view (BeamResourceDown). A container aboard another ship
// is refused rather than beaming from the ship in view's hold.
func (wm *WorldManager) beamDownFrom(source *ecs.Entity, blueprint string, qty int) error {
	if sh := wm.shipOfEntity(source); sh != nil && sh != wm.viewedShip() {
		return fmt.Errorf("that is %s's hold: switch to it to beam from it", sh.title()) // DRAFT
	}
	return wm.BeamResourceDown(blueprint, qty)
}

// addShip is the console's "ship [make]" (stage 2's debug command).
func (cm *CheatModal) addShip(args []string) {
	wm := cm.ms.wm
	if wm == nil {
		message.PostMessage("cheat", "ship: needs a campaign")
		return
	}
	mk := ""
	if len(args) > 0 {
		mk = args[0]
	}
	sh, err := wm.AddPlayerShip(mk)
	if err != nil {
		message.PostMessage("cheat", "ship: "+err.Error())
		return
	}
	message.PostMessage("cheat", fmt.Sprintf("%s (%s) made: %s", sh.title(), sh.hull().ID, wm.shipLine(sh)))
}

// shipTitleFor is the i'th ship of the player's own name: lore's ship
// names from a source seeded by the campaign and i (never the global
// source), rolled again while another ship of the player's has it.
func shipTitleFor(c *campaign.Campaign, i int) string {
	rng := rand.New(rand.NewSource(c.Seed*104_723 + int64(i)*7_919 + 31))
	taken := map[string]bool{}
	for _, s := range append(c.ShipsOf(campaign.OwnerPlayer), c.LostShips()...) {
		taken[s.Title] = true // a wreck of theirs keeps her name
	}
	typ := shipNameType(c)
	name := lore.RandomNameSeeded(rng, typ)
	for n := 0; taken[name] && n < 50; n++ {
		name = lore.RandomNameSeeded(rng, typ)
	}
	return name
}

// title is the ship's own name for the player (its Title; its settlement's
// name for a record that has none).
func (sh *playerShip) title() string {
	if sh == nil {
		return ""
	}
	if sh.rec.Title != "" {
		return sh.rec.Title
	}
	return sh.rec.Name
}

// rewardShip is the ship a quest's reward comes aboard: a ship of the
// player's at the quest's world (its Location, else the world it was met
// on; a quest met aboard a ship, that ship), the ship in view first if it
// is one of them, else the first in the list; with none there, the ship in
// view. With one ship it is that ship.
func (wm *WorldManager) rewardShip(q *campaign.Quest, s *MainState) *playerShip {
	world := q.Location
	if world == "" && s != nil {
		if sh := wm.shipOfState(s); sh != nil {
			return sh
		}
		world = s.locationID
	}
	var at []*playerShip
	for _, sh := range wm.ships {
		if world != "" && sh.rec.LocationID == world {
			at = append(at, sh)
		}
	}
	for _, sh := range at {
		if sh == wm.viewedShip() {
			return sh
		}
	}
	if len(at) > 0 {
		return at[0]
	}
	return wm.viewedShip()
}

// newShipIndex numbers the player's next ship for shipTitleFor: how many
// they have, or have been counted, so a ship built after one was lost does
// not roll the lost one's name.
func newShipIndex(c *campaign.Campaign) int {
	return max(len(c.ShipsOf(campaign.OwnerPlayer)), c.ShipSeq)
}

// shipNameType is the lore name type a ship of the player's is named from:
// "<doctrine>_ship" when names.json has one for the player's race (the
// greys' "greyish_ship", multiple ships stage 4), else lore's "ship".
func shipNameType(c *campaign.Campaign) string {
	if t := campaign.PlayerDoctrineKey(c) + "_ship"; lore.HasNameType(t) {
		return t
	}
	return "ship"
}

// shipNameMax is the longest name a ship may be given.
const shipNameMax = 32

// RenameShip gives ship id the player's name for it (its Title; never its
// settlement's Name, the key of its task queue and hold). The name is
// trimmed; an empty one, one too long, or one another ship of the player's
// has is refused. DRAFT rules.
func (wm *WorldManager) RenameShip(id, name string) error {
	sh := wm.shipByID(id)
	if sh == nil {
		return errNoShip
	}
	name = strings.Join(strings.Fields(name), " ")
	switch {
	case name == "":
		return fmt.Errorf("a ship needs a name") // DRAFT
	case len([]rune(name)) > shipNameMax:
		return fmt.Errorf("at most %d letters", shipNameMax) // DRAFT
	}
	for _, o := range wm.ships {
		if o != sh && strings.EqualFold(o.title(), name) {
			return fmt.Errorf("%s already has that name", "another of your ships") // DRAFT
		}
	}
	for _, s := range wm.Campaign.LostShips() {
		if strings.EqualFold(s.Title, name) {
			return fmt.Errorf("%s already has that name", "a ship you lost") // DRAFT
		}
	}
	sh.rec.Title = name
	return nil
}
