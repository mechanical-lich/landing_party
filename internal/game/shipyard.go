package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// Building a ship on a shipyard (getting_a_ship_plan.md, section 5 and
// stage 4). The owner: "the ship yard is a structure with tiles that is the
// size of the ships it can make. You build the ship on the shipyard yard
// tiles, and when the ship is launched everything on those tiles are turned
// transitioned to a deck level"; "players should be able to build the ship
// using the hull pieces and launch that in space assuming it meets the
// criteria for a ship".
//
// A yard is laid out at a site with a size (data/build.json's shipyard
// entries): its rectangle is recorded on the level at once (world.Yard) and
// its plates are ordered built, tile by tile, as any floor is. A hull is
// built on it from the hull pieces. The yard's console reads whether what
// stands there is a ship and orders the launch; its welding arms speed the
// work on the yard near them. The launch moves the hull, and what stands on
// it, into a new ship level of the standard size (deck_move.go), the
// player's, in orbit of the site, and leaves the yard's plates bare.

// Blueprints of the yard's fixtures.
const (
	yardConsoleBlueprint = "shipyard_console"
	weldingArmBlueprint  = "welding_arm"
)

// yardBuiltMake is the make of a ship launched from a shipyard: no hull of
// data/hulls.json, its deck the hull its builders laid out.
const yardBuiltMake = "yard_built"

// shipMiddleRegion is the region a launched ship's level marks its hull's
// middle with (its crew's gathering tile and the camera's).
const shipMiddleRegion = "ship_middle"

// isBuildFloor reports whether name is a floor a build lays (hull_floor,
// bunker_floor; build.json entries whose key is their tile): a floor over
// the yard's plate is a hull piece, ground is not.
func isBuildFloor(name string) bool {
	if name == world.YardFloor {
		return false
	}
	b, ok := construction.FindBuildable(name)
	if !ok || b.Type != name || b.IsEntity {
		return false
	}
	i, ok := world.TileNameToIndex[name]
	return ok && world.TileDefinitions[i].Layer == "floor"
}

// hullPieceAt reports whether (x, y, z) holds a piece of a hull: anything in
// the tile's middle (a wall, a window), a floor laid over the yard's plate,
// or a door.
func hullPieceAt(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil {
		return false
	}
	if !t.Middle.IsEmpty() && !world.IsSpaceTile(t) {
		return true
	}
	if !t.Floor.IsEmpty() && isBuildFloor(world.TileDefinitions[t.Floor.Type].Name) {
		return true
	}
	return doorAt(level, x, y, z)
}

// doorAt reports whether a door stands at (x, y, z) (an airlock, a blast
// door: closed, for the hull).
func doorAt(level *world.Level, x, y, z int) bool {
	var buf []*ecs.Entity
	level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if e != nil && e.HasComponent(rlcomponents.Door) {
			return true
		}
	}
	return false
}

// insideTile reports whether the hull piece at (x, y, z) is a floor the
// hull closes in: one walked on, not a wall or a door.
func insideTile(level *world.Level, x, y, z int) bool {
	t := level.GetTilePtr(x, y, z)
	if t == nil || t.Floor.IsEmpty() || doorAt(level, x, y, z) {
		return false
	}
	return t.Middle.IsEmpty() || !world.TileDefinitions[t.Middle.Type].Solid
}

// yardReport is what stands on a yard, against the criteria for a ship
// (decision 10, the owner: "I like your criteria"): a closed hull, a helm,
// a least size. Power, a drive, a shield and fuel are not needed to launch.
type yardReport struct {
	Yard world.Yard
	// Unlaid is the yard's tiles whose plate is not laid yet.
	Unlaid int
	// Pieces is the hull's tiles; Inside the floors it closes in.
	Pieces, Inside int
	// Open is the inside floors beside a tile that is not the hull's (a
	// bare plate, ground) or on the yard's edge: where the hull is open.
	Open [][3]int
	// Helms is the helms standing on the hull.
	Helms int
	// Least is the least size of a ship.
	Least int
}

// checkYard reads what stands on yard yd of level.
func checkYard(level *world.Level, yd world.Yard) yardReport {
	r := yardReport{Yard: yd, Least: ship.Shipyard().LeastSize}
	z := yd.Z
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			if !hullPieceAt(level, x, y, z) {
				if !world.IsYardFloor(level.GetTilePtr(x, y, z)) {
					r.Unlaid++
				}
				continue
			}
			r.Pieces++
			if !insideTile(level, x, y, z) {
				continue
			}
			r.Inside++
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if !yd.In(nx, ny, z) || !hullPieceAt(level, nx, ny, z) {
					r.Open = append(r.Open, [3]int{x, y, z})
					break
				}
			}
		}
	}
	for _, e := range helmsOn(level) {
		if x, y, ez, ok := entityXYZ(e); ok && yd.In(x, y, ez) && hullPieceAt(level, x, y, ez) {
			r.Helms++
		}
	}
	return r
}

// problems is what keeps the hull on the yard from launching, one line
// each (DRAFT); none when it may launch.
func (r yardReport) problems() []string {
	var out []string
	if r.Unlaid > 0 {
		out = append(out, fmt.Sprintf("The yard is not finished: %d plates to lay.", r.Unlaid)) // DRAFT
	}
	if r.Pieces == 0 {
		return append(out, "There is no hull on the yard.") // DRAFT
	}
	if n := len(r.Open); n > 0 {
		var at []string
		for _, p := range r.Open[:min(n, 4)] {
			at = append(at, fmt.Sprintf("%d,%d", p[0], p[1]))
		}
		more := ""
		if n > 4 {
			more = fmt.Sprintf(" and %d more", n-4)
		}
		out = append(out, fmt.Sprintf("The hull is open at %d tiles: %s%s.", n, strings.Join(at, "; "), more)) // DRAFT
	}
	if r.Helms == 0 {
		out = append(out, "The hull has no helm.") // DRAFT
	}
	if r.Inside < r.Least {
		out = append(out, fmt.Sprintf("The hull is too small: %d floor tiles inside, a ship needs %d.", r.Inside, r.Least)) // DRAFT
	}
	return out
}

// yardOfConsole is the yard console e belongs to: the first yard within the
// console's reach of it; nil when there is none.
func yardOfConsole(level *world.Level, e *ecs.Entity) *world.Yard {
	x, y, z, ok := entityXYZ(e)
	if level == nil || !ok || e.Blueprint != yardConsoleBlueprint {
		return nil
	}
	reach := ship.Shipyard().ConsoleReach
	for i := range level.Yards {
		if level.Yards[i].Near(x, y, z, reach) {
			return &level.Yards[i]
		}
	}
	return nil
}

// yardReadout is the console's lines in the inspector (DRAFT): which yard
// it serves, the hull's measure, and what keeps it from launching.
func yardReadout(level *world.Level, e *ecs.Entity) []string {
	yd := yardOfConsole(level, e)
	if yd == nil {
		return []string{"", "— Shipyard —", fmt.Sprintf("No yard within %d tiles: this console serves none.", ship.Shipyard().ConsoleReach)} // DRAFT
	}
	r := checkYard(level, *yd)
	out := []string{"", "— Shipyard —",
		fmt.Sprintf("Yard %d, %d by %d tiles.", yd.ID, yd.W, yd.H),                                     // DRAFT
		fmt.Sprintf("Hull: %d tiles, %d floor tiles inside, %d helm(s).", r.Pieces, r.Inside, r.Helms)} // DRAFT
	if p := r.problems(); len(p) > 0 {
		out = append(out, "Not a ship yet:") // DRAFT
		return append(out, p...)
	}
	return append(out, "Ready to launch: the hull is closed, it has a helm, and it is large enough.") // DRAFT
}

// yardClearWhy is why a yard w by h cannot be laid out with its top-left
// at (x, y, z) on level ("" when it can): each tile must be open ground
// with nothing built on it, and no other yard there.
func yardClearWhy(level *world.Level, x, y, z, w, h int) string {
	if x < 0 || y < 0 || x+w > level.GetWidth() || y+h > level.GetHeight() {
		return "the yard does not fit here" // DRAFT
	}
	yd := world.Yard{X: x, Y: y, Z: z, W: w, H: h}
	for _, o := range level.Yards {
		if yd.Overlaps(o) {
			return "another yard is here" // DRAFT
		}
	}
	for ty := y; ty < y+h; ty++ {
		for tx := x; tx < x+w; tx++ {
			t := level.GetTilePtr(tx, ty, z)
			if t == nil || t.Floor.IsEmpty() || !t.Middle.IsEmpty() || t.IsWater() || world.IsSpaceTile(t) {
				return "the yard needs clear, level ground" // DRAFT
			}
			var buf []*ecs.Entity
			level.GetEntitiesAt(tx, ty, z, &buf)
			for _, e := range buf {
				if e.HasComponent(rlcomponents.Inanimate) || isFixture(e) {
					return "something is built where the yard goes" // DRAFT
				}
			}
		}
	}
	return ""
}

// layYard lays out a yard of kind (a shipyard build) with its top-left at
// (x, y) on the camera's deck: recorded on the level, its plates ordered.
// It returns why not ("" when laid).
func (s *MainState) layYard(kind string, x, y int) string {
	b := construction.GetBuildable(kind)
	w, h, ok := b.YardSize()
	switch {
	case !ok:
		return "not a shipyard" // DRAFT
	case s.MainSettlement == nil || s.aboardShip():
		return "a shipyard is laid out on a site, not aboard" // DRAFT
	}
	z := s.camera.Z
	if why := yardClearWhy(s.level, x, y, z, w, h); why != "" {
		return why
	}
	s.level.AddYard(kind, x, y, z, w, h)
	for ty := y; ty < y+h; ty++ {
		for tx := x; tx < x+w; tx++ {
			orderBuild(s.MainSettlement, s.level, world.YardFloor, tx, ty, z)
		}
	}
	return ""
}

// weldingSpeed is workerai.BuildSpeed: build work on a yard tile within a
// welding arm's reach of one goes the arms' speed; elsewhere none (0).
func weldingSpeed(level *world.Level, x, y, z int) float64 {
	if level.YardAt(x, y, z) == nil {
		return 0
	}
	rules := ship.Shipyard()
	for _, e := range level.StaticEntities {
		if e == nil || e.Blueprint != weldingArmBlueprint {
			continue
		}
		if ax, ay, az, ok := entityXYZ(e); ok && az == z && absI(ax-x) <= rules.ArmReach && absI(ay-y) <= rules.ArmReach {
			return rules.ArmSpeed
		}
	}
	return 0
}

// launchFromConsole is the console's Launch: the hull on its yard launched
// as a ship of the player's. It returns why not ("" when launched).
func (s *MainState) launchFromConsole(console *ecs.Entity) string {
	yd := yardOfConsole(s.level, console)
	if yd == nil {
		return "this console serves no yard" // DRAFT
	}
	if s.wm == nil || s.MainSettlement == nil {
		return "there is no one here to launch it" // DRAFT
	}
	_, why := s.wm.launchYard(s, yd.ID)
	return why
}

// launchYard launches the hull on yard id of the site ms as a ship of the
// player's: what is built there, and what stands on it, moved into a new
// ship level of the standard size; the ship in orbit of the site, with a
// name from the lore. It returns the ship, or why not.
func (wm *WorldManager) launchYard(ms *MainState, id int) (*playerShip, string) {
	c := wm.Campaign
	switch {
	case c == nil || shiplessRun():
		return nil, "this run has no ships" // DRAFT
	case ms == nil || ms.level == nil || ms.locationID == "" || wm.isShipState(ms):
		return nil, "a ship is launched from a site's shipyard" // DRAFT
	}
	yd := ms.level.YardByID(id)
	if yd == nil {
		return nil, "there is no such yard" // DRAFT
	}
	if p := checkYard(ms.level, *yd).problems(); len(p) > 0 {
		return nil, strings.TrimSuffix(p[0], ".")
	}
	place := ms.locationID
	colony := ms.colonyName()
	name := freeShipName(c)
	title := shipTitleFor(c, len(c.ShipsOf(campaign.OwnerPlayer)))
	rec := c.AddShip(campaign.OwnerPlayer, place)
	rec.Deck, rec.Make, rec.Name, rec.Title = true, yardBuiltMake, name, title
	rec.NeedsDrive = true // no FTL until a drive is built aboard (decision 21)

	level, moved := moveYard(ms.level, *yd, colony)
	people := 0
	for _, e := range moved {
		if components.IsColonyWorker(e, colony) {
			tagColonistSettlement(e, name)
			people++
		}
		takeOver(e, colony, name)
	}
	rec.RosterCap = max(1, bedsOn(level), people)
	clearYard(ms.level, *yd)
	dropYardOrders(ms.MainSettlement, *yd)

	sh := &playerShip{rec: rec, wm: wm}
	wm.ships = append(wm.ships, sh) // one of the ships before its state is made: its menus are a ship's
	if err := wm.shipStateFor(sh, level); err != nil {
		wm.ships = wm.ships[:len(wm.ships)-1]
		log.Printf("[shipyard] %s: %v", rec.ID, err)
		return nil, "the ship could not be made" // DRAFT
	}
	sh.orbitID = place
	if wm.viewedShip() == nil {
		wm.view.ship = rec.ID // a colony with no ship left: this is its ship now
	}
	log.Printf("[shipyard] yard %d at %s launched as %s (%s), %d aboard", yd.ID, place, sh.title(), sh.name(), people)
	message.PostMessage("Alert", fmt.Sprintf("The %s is launched from the shipyard at %s: %d aboard.", sh.title(), wm.locationLabel(place), people)) // DRAFT
	return sh, ""
}

// moveYard moves the hull on yard yd of site into a new ship level of the
// standard size, its box centred as Hull.Build centres a hull: the hull's
// tiles (a floor that is not a floor of the hull, under a wall or a door,
// becomes hull floor) and what stands on them, but for a creature not of
// colony's, which stays on the site. It returns the level and what moved.
func moveYard(site *world.Level, yd world.Yard, colony string) (*world.Level, []*ecs.Entity) {
	z := yd.Z
	x0, y0, x1, y1 := yd.X+yd.W, yd.Y+yd.H, yd.X-1, yd.Y-1
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			if hullPieceAt(site, x, y, z) {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	level := world.NewLevel(ship.LevelWidth, ship.LevelHeight, ship.LevelDepth)
	dx, dy, dz := standardOffset(x0, y0, z, x1, y1)
	// Which tiles are the hull is read before anything moves (a door moved
	// off its tile would leave it no hull's).
	pieces := map[[3]int]bool{}
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			if hullPieceAt(site, x, y, z) {
				pieces[[3]int{x, y, z}] = true
			}
		}
	}
	m := deckMove{src: site, dst: level, dx: dx, dy: dy, dz: dz,
		x0: yd.X, y0: yd.Y, z0: z, x1: yd.X + yd.W - 1, y1: yd.Y + yd.H - 1, z1: z,
		moves: func(x, y, tz int) bool { return pieces[[3]int{x, y, tz}] },
		stays: func(e *ecs.Entity) bool { return strangerOnYard(e, colony) },
	}
	moved := m.run()
	for p := range pieces {
		t := level.GetTilePtr(p[0]+dx, p[1]+dy, p[2]+dz)
		if t != nil && (t.Floor.IsEmpty() || !isBuildFloor(world.TileDefinitions[t.Floor.Type].Name)) {
			level.SetFloor(p[0]+dx, p[1]+dy, p[2]+dz, "hull_floor", world.TileVariantAt("hull_floor", p[0]+dx, p[1]+dy, p[2]+dz))
		}
	}
	mx, my := (x0+x1)/2, (y0+y1)/2
	bx, by, best := mx, my, -1
	for p := range pieces {
		if !insideTile(level, p[0]+dx, p[1]+dy, p[2]+dz) {
			continue
		}
		if d := absI(p[0]-mx) + absI(p[1]-my); best < 0 || d < best || d == best && (p[1] < by || p[1] == by && p[0] < bx) {
			bx, by, best = p[0], p[1], d
		}
	}
	level.TagRegion(shipMiddleRegion, bx+dx, by+dy, z+dz)
	level.LightMode = "fixed"
	return level, moved
}

// strangerOnYard reports a body on the yard that is not of colony's (a
// rival's worker, a wild creature): it stays on the site at a launch.
func strangerOnYard(e *ecs.Entity, colony string) bool {
	if e.HasComponent(rlcomponents.Inanimate) || e.HasComponent(rlcomponents.Item) || !e.HasComponent(rlcomponents.Health) {
		return false
	}
	if components.KeptOf(e) != nil {
		return false // the colony's kept animal
	}
	sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent)
	return !ok || sc.Name != colony
}

// clearYard leaves yard yd's tiles bare: every tile its plate, nothing in
// its middle.
func clearYard(level *world.Level, yd world.Yard) {
	for y := yd.Y; y < yd.Y+yd.H; y++ {
		for x := yd.X; x < yd.X+yd.W; x++ {
			if hullPieceAt(level, x, y, yd.Z) || world.IsYardFloor(level.GetTilePtr(x, y, yd.Z)) {
				level.ClearMiddle(x, y, yd.Z)
				level.SetFloor(x, y, yd.Z, world.YardFloor, yd.FloorVariant(x, y))
				level.InvalidateSunColumn(x, y)
			}
		}
	}
}

// dropYardOrders takes st's orders on yard yd off its queue at a launch:
// what was ordered there was for the hull that has gone (the yard's own
// plates still to lay stay).
func dropYardOrders(st *settlement.Settlement, yd world.Yard) {
	if st == nil {
		return
	}
	for _, t := range append([]*task.Task(nil), st.Tasks.GetTasks()...) {
		if !yd.In(t.X, t.Y, t.Z) {
			continue
		}
		if br, ok := t.Data.(task_requests.BuildRequest); ok && br.Type == world.YardFloor {
			continue
		}
		t.Complete()
		st.Tasks.RemoveTask(t)
	}
}

// yardDisplayName is what a ship launched from a shipyard's hull is called
// (DRAFT).
const yardDisplayName = "Yard-built hull"
