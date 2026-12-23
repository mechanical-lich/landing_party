package game

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"math/rand"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/resource"
	"github.com/mechanical-lich/mlge/task"
)

// The damaged opening (docs/brainstorm/expedition_setup_plan.md, stage 0;
// docs/developer/the_ship.md, "The damaged opening"). A human run opens with
// the ship just out of FTL, late and hurt: the drive down and the ship on
// auxiliary power (no FTL, the long scanner dark, some pod rooms sealed, the
// powered workstations aboard waiting), damage rolled from the seed, a few
// sleepers dead in their pods, and the drive's part on a world in reach at
// regular speed. Fitting it is the ordinary repair order.

// Blueprints of the opening.
const (
	driveDownBlueprint   = "ftl_drive_down"
	driveBlueprint       = "ftl_drive"
	auxBlueprint         = "aux_generator"
	sealedDoorBlueprint  = "sealed_door"
	failedPodBlueprint   = "stasis_pod_failed"
	debrisBlueprint      = "ship_debris"
	breachTile           = "hull_breach"
	drivePowerFlag       = "power:drive"
	driveAuxSpriteX      = 96 // the drive with its part fitted, under repair
	driveDownSpriteX     = 64
	noPowerIconX         = 112 // assets/interface/icons.png
	noPowerIconY         = 16
	restoredShipAmbience = 100
)

// noPowerPod is why a pod in a dark room cannot be opened or slept in.
const noPowerPod = "no power to this room until the drive is restored" // DRAFT

// soundOpening makes a new human run open sound (the drive running,
// nothing broken), as before the damaged opening: the game package's
// TestMain and the vmtest guest set it so the tests and scripts written
// before it keep their start; `debug opening damaged` and openingOn turn
// it off.
var soundOpening bool

// seedDrive puts the FTL drive (running) and the auxiliary generator in the
// engine room of a human run's hull. The damaged opening swaps the drive
// for a broken one.
func seedDrive(lvl *world.Level, h *ship.Hull) {
	for bp, at := range map[string][3]int{driveBlueprint: h.DriveSpot(), auxBlueprint: h.AuxSpot()} {
		if e, err := factory.Create(bp, at[0], at[1], at[2]); err == nil {
			lvl.AddEntity(e)
		} else {
			log.Printf("[opening] %s: %v", bp, err)
		}
	}
}

// applyOpening lays the damaged opening on sh, a new human run's ship, from
// the campaign seed. Nothing for another race, an observer run, or with
// soundOpening set.
func (wm *WorldManager) applyOpening(sh *playerShip) {
	c := wm.Campaign
	if !livesRun(c) || soundOpening || sh.level() == nil {
		return
	}
	lvl := sh.level()
	h := sh.hull()
	cfg := campaign.OpeningConfiguration()
	op := c.BeginOpening(sh.rec)
	rng := c.OpeningRNG()

	// The drive, down.
	if d := sh.drive(); d != nil {
		lvl.RemoveEntity(d)
	}
	at := h.DriveSpot()
	if e, err := factory.Create(driveDownBlueprint, at[0], at[1], at[2]); err == nil {
		lvl.AddEntity(e)
	}

	// Dark pod rooms: of the pod rooms with pods other than the crew's own.
	rooms := h.PodRooms()
	var cand []ship.Room
	for _, r := range rooms[1:] {
		if len(podsIn(sh.pods(), r)) > 0 {
			cand = append(cand, r)
		}
	}
	var dark []ship.Room
	for _, i := range rng.Perm(len(cand)) {
		if len(dark) >= cfg.DarkPodRooms {
			break
		}
		dark = append(dark, cand[i])
	}
	slices.SortFunc(dark, func(a, b ship.Room) int { return a.Index - b.Index })
	for _, r := range dark {
		for _, p := range podsIn(sh.pods(), r) {
			components.StasisPodOf(p).Unpowered = true
		}
	}
	for _, d := range h.Doorways() {
		for _, r := range dark {
			if d.Joins(r) {
				sealDoorway(lvl, d.X, d.Y)
				break
			}
		}
	}

	// The dead in the crossing (decision 2), within the floors.
	wm.killInCrossing(sh, rng, op, cfg)

	// Rolled damage: fallen plating in the lit rooms, a breach in the
	// engine room, the shield worn. The breach is in a room the crew reach
	// on day one, so it can be patched then (hull_breach_plan.md, decision
	// 4); in the guided first landing it is always one tile (decision 5).
	placeDebris(lvl, h, rng, randIn(rng, cfg.DebrisMin, cfg.DebrisMax))
	if c.Locations[campaign.TutorialLocationID] != nil {
		breach(lvl, nil, h.EngineRoom(), 1)
		sh.rec.PatchKits = 1 // its Patch brings its own metal (orderPatch)
	} else if cfg.BreachOneIn > 0 && rng.Intn(cfg.BreachOneIn) == 0 {
		breach(lvl, rng, h.EngineRoom(), randIn(rng, cfg.BreachTilesMin, cfg.BreachTilesMax))
	}
	if e := sh.shield(); e != nil {
		hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		hc.Health = randIn(rng, cfg.ShieldMin, cfg.ShieldMax) * hc.MaxHealth / 100
		setShieldSprite(e)
	}
	lvl.FixedAmbient = cfg.AuxAmbient
}

// randIn is a roll from lo to hi inclusive (lo when hi is not above it).
func randIn(rng *rand.Rand, lo, hi int) int {
	if hi <= lo {
		return lo
	}
	return lo + rng.Intn(hi-lo+1)
}

// podsIn is the pods standing in room r.
func podsIn(pods []*ecs.Entity, r ship.Room) []*ecs.Entity {
	var out []*ecs.Entity
	for _, p := range pods {
		if pc, ok := entityPos(p); ok && r.In(pc.GetX(), pc.GetY()) {
			out = append(out, p)
		}
	}
	return out
}

// sealDoorway shuts a doorway with a door that has no power: the rubble
// that was there goes, the door stands in its place until the power is
// back.
func sealDoorway(lvl *world.Level, x, y int) {
	if t := lvl.GetTilePtr(x, y, ship.HullDeck); t != nil {
		t.Middle.Type = 0
	}
	if e, err := factory.Create(sealedDoorBlueprint, x, y, ship.HullDeck); err == nil {
		lvl.AddEntity(e)
	}
}

// killInCrossing rolls who died in the crossing: dead_min to dead_max of
// the sleepers, never so many that fewer than min_survivors live or fewer
// than min_wakeable can be woken before the power is back. Each pod is
// left failed and its dead are buried beside it.
func (wm *WorldManager) killInCrossing(sh *playerShip, rng *rand.Rand, op *campaign.Opening, cfg campaign.OpeningConfig) {
	c := wm.Campaign
	lvl := sh.level()
	pods := sh.pods()
	alive, wakeable := 0, 0
	for _, p := range pods {
		if sp := components.StasisPodOf(p); sp.Sleeper != nil {
			alive++
			if !sp.Unpowered {
				wakeable++
			}
		}
	}
	want := randIn(rng, cfg.DeadMin, cfg.DeadMax)
	for _, i := range rng.Perm(len(pods)) {
		if len(op.Dead) >= want {
			break
		}
		sp := components.StasisPodOf(pods[i])
		if sp.Sleeper == nil || alive-1 < cfg.MinSurvivors || !sp.Unpowered && wakeable-1 < cfg.MinWakeable {
			continue
		}
		alive--
		if !sp.Unpowered {
			wakeable--
		}
		person := *sp.Sleeper
		pc, _ := entityPos(pods[i])
		x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
		lvl.RemoveEntity(pods[i])
		if f, err := factory.Create(failedPodBlueprint, x, y, z); err == nil {
			lvl.AddEntity(f)
		}
		buryCrossingDead(c, lvl, person, x, y, z)
		op.Dead = append(op.Dead, person.Name)
		c.RecordLive("died_in_crossing", nil, map[string]string{"colonist": person.Name})
	}
	slices.Sort(op.Dead)
}

// buryCrossingDead leaves a grave marker for a sleeper who died in the
// crossing, beside their pod (the lives rules' grave, its cause the
// crossing).
func buryCrossingDead(c *campaign.Campaign, lvl *world.Level, p components.Person, x, y, z int) {
	gx, gy, ok := graveSpot(lvl, x, y, z)
	if !ok {
		return
	}
	g, err := factory.Create(graveMarkerBlueprint, gx, gy, z)
	if err != nil {
		return
	}
	gc := components.GraveOf(g)
	gc.Person = p
	gc.Place = "the ship"                           // DRAFT
	gc.Cause = " in the crossing, asleep in stasis" // DRAFT
	gc.Died = history.FormatDate(c.StarDate)
	lvl.AddEntity(g)
}

// placeDebris drops n pieces of fallen plating on open floor in the crew's
// pod room and the engine room. They block nothing (not solid); a Mine
// order clears them for their metal.
func placeDebris(lvl *world.Level, h *ship.Hull, rng *rand.Rand, n int) {
	var free [][2]int
	for _, r := range []ship.Room{h.PodRooms()[0], h.EngineRoom()} {
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				t := lvl.GetTilePtr(x, y, ship.HullDeck)
				if e := lvl.GetEntityAt(x, y, ship.HullDeck); t == nil || !t.Middle.IsEmpty() || e != nil && components.ShipStationOf(e) == nil && e.Blueprint != workerai.EnviroLockerBlueprint {
					continue
				}
				free = append(free, [2]int{x, y})
			}
		}
	}
	// A ship station's tile is in the shuffle and passed over, so the
	// stations (ship stations stage 1) leave a seed's opening as it was;
	// so is the suit locker's (enviro_outfit_plan.md).
	for _, i := range rng.Perm(len(free)) {
		if n <= 0 {
			break
		}
		if lvl.GetEntityAt(free[i][0], free[i][1], ship.HullDeck) != nil {
			continue
		}
		if e, err := factory.Create(debrisBlueprint, free[i][0], free[i][1], ship.HullDeck); err == nil {
			lvl.AddEntity(e)
			n--
		}
	}
}

// breach opens n of a room's corners to space: no doorway or path runs
// through a corner (the hull test checks it), so nothing is cut off. A
// corner with something standing on it is passed over. With no rng the
// corners go in order, top left first (the tutorial's one tile: on the
// colony hull the engine room's right-hand corners lie under the hover
// panel at the screen's edge).
func breach(lvl *world.Level, rng *rand.Rand, r ship.Room, n int) {
	corners := [][2]int{{r.X, r.Y}, {r.X, r.Y + r.H - 1}, {r.X + r.W - 1, r.Y}, {r.X + r.W - 1, r.Y + r.H - 1}}
	order := []int{0, 1, 2, 3}
	if rng != nil {
		order = rng.Perm(len(corners))
	}
	for _, i := range order {
		if n <= 0 {
			break
		}
		x, y := corners[i][0], corners[i][1]
		if lvl.GetEntityAt(x, y, ship.HullDeck) != nil {
			continue
		}
		lvl.SetMiddle(x, y, ship.HullDeck, breachTile, world.RandomTileVariant(breachTile))
		n--
	}
}

// drive is the ship's FTL drive, down or running; nil with none.
func (sh *playerShip) drive() *ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if e != nil && (e.Blueprint == driveBlueprint || e.Blueprint == driveDownBlueprint) && !e.HasComponent(rlcomponents.Dead) {
				return e
			}
		}
	}
	return nil
}

// shipAmbient is s's light: auxiliary while its drive is down.
func shipAmbient(s *campaign.Ship) int {
	if s.DriveDown() {
		return campaign.OpeningConfiguration().AuxAmbient
	}
	return restoredShipAmbience
}

// checkDrive notices sh's drive repaired (the repair order sets the ship's
// level flag) and brings the power back; while it is down, the drive shows
// its fitted part as the auxiliary look once the part is delivered.
func (wm *WorldManager) checkDrive(sh *playerShip) {
	if !sh.rec.DriveDown() || sh.level() == nil {
		return
	}
	lvl := sh.level()
	if v, ok := lvl.Flags[drivePowerFlag]; ok && v != nil && v != 0.0 {
		wm.restoreDrive(sh)
		return
	}
	sh.handInPart()
	if d := sh.drive(); d != nil && d.Blueprint == driveDownBlueprint && d.HasComponent(components.Appearance) {
		ac := d.GetComponent(components.Appearance).(*components.AppearanceComponent)
		ac.SpriteX = driveDownSpriteX
		if sh.partFitted(d) {
			ac.SpriteX = driveAuxSpriteX
		}
	}
}

// partFitted reports a repair order at the drive d aboard with its part
// delivered.
func (sh *playerShip) partFitted(d *ecs.Entity) bool {
	pc, ok := entityPos(d)
	if !ok || sh.ms.MainSettlement == nil {
		return false
	}
	for _, t := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if br, ok := t.Data.(task_requests.BuildRequest); ok && t.Action == task_requests.BuildAction &&
			t.X == pc.GetX() && t.Y == pc.GetY() && t.Z == pc.GetZ() && br.Delivered[campaign.DrivePartItem] > 0 {
			return true
		}
	}
	return false
}

// restoreDrive brings sh's power back: FTL and the long scanner, the sealed
// doors open, the dark pods wake-able, the workstations working, the lights
// up. A message and a Legends line mark it.
func (wm *WorldManager) restoreDrive(sh *playerShip) {
	c := wm.Campaign
	if !c.RestoreDrive(sh.rec) {
		return
	}
	lvl := sh.level()
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range append([]*ecs.Entity(nil), list...) {
			if e != nil && e.Blueprint == sealedDoorBlueprint {
				lvl.RemoveEntity(e)
			}
		}
	}
	for _, p := range sh.pods() {
		components.StasisPodOf(p).Unpowered = false
	}
	lvl.FixedAmbient = restoredShipAmbience
	from := "a nearby world" // DRAFT
	if loc := c.Locations[sh.rec.Opening.PartAt]; loc != nil {
		from = loc.Name
	}
	wm.report(sh, wm.shipWord(sh), "The drive is running. The ship's power is back: FTL, the long scanner, every pod room and the workstations.", false) // DRAFT
	c.RecordLive("drive_restored", nil, map[string]string{"part_from": from})
}

// openingRefuses is why s's drive being down refuses a journey in mode
// ("" when it does not): no FTL on auxiliary power.
func openingRefuses(s *campaign.Ship, mode string) string {
	if mode == campaign.ModeFTL && s.DriveDown() {
		return "the FTL drive is down: regular speed only until it is repaired" // DRAFT
	}
	return ""
}

// ftlRefuses is why sh may not make a journey in mode ("" when it may):
// its drive down (the damaged opening), or, for a ship launched from a
// shipyard or a derelict claimed, no FTL drive aboard (getting a ship,
// decisions 21 and 22 of 2026-12-19).
// Regular speed is never refused here.
func ftlRefuses(sh *playerShip, mode string) string {
	if sh == nil {
		return ""
	}
	if r := openingRefuses(sh.rec, mode); r != "" {
		return r
	}
	if mode == campaign.ModeFTL && noDriveAboard(sh) {
		return noDriveReason
	}
	if mode == campaign.ModeFTL && sh.rec.DriveHurt > 0 && sh.driveCondition() <= 0 {
		return "the FTL drive is wrecked: regular speed only until the Engineer mends it" // DRAFT
	}
	return ""
}

// noDriveReason is the refusal of an FTL hop by a ship with no drive (DRAFT).
const noDriveReason = "there is no FTL drive aboard: regular speed only until one is built"

// noDriveAboard reports a ship that needs a drive built to jump
// (Ship.NeedsDrive: launched from a shipyard, a derelict claimed) with no
// running FTL drive aboard. The run's own ship keeps its drive; a claimed
// rival's hull flies under its own (decision 22).
func noDriveAboard(sh *playerShip) bool {
	if sh == nil || sh.rec == nil || !sh.rec.NeedsDrive {
		return false
	}
	d := sh.drive()
	return d == nil || d.Blueprint != driveBlueprint
}

// scanRefuses is why s's long scanner cannot sweep ("" when it can).
func scanRefuses(s *campaign.Ship) string {
	if s.DriveDown() {
		return "the long scanner is dark: no power until the drive is restored" // DRAFT
	}
	return ""
}

// driveLine is the dashboard header's word on s's drive while it is down.
func driveLine(s *campaign.Ship) string {
	if !s.DriveDown() {
		return ""
	}
	return "Drive: down (auxiliary power)" // DRAFT
}

// openingFirstRun is the first-run message of s's damaged opening: the
// clocks disagree, systems are failing, and where the part may be. It never
// says how late (decision 9).
func openingFirstRun(c *campaign.Campaign, s *campaign.Ship) string {
	return openingFirstRunBreach(c, s, 0)
}

// openingFirstRunBreach is openingFirstRun on a ship with breached tiles
// of hull open to space: the message says so, and that a Patch closes it
// (hull_breach_plan.md, stage 1).
func openingFirstRunBreach(c *campaign.Campaign, s *campaign.Ship, breached int) string {
	where := "a nearby world" // DRAFT
	op := s.Opening
	if op != nil {
		if loc := c.Locations[op.PartAt]; loc != nil {
			where = loc.Name
		}
	}
	dead := ""
	if op != nil && len(op.Dead) > 0 {
		dead = fmt.Sprintf(" %d of the pods failed in the crossing.", len(op.Dead)) // DRAFT
	}
	if breached > 0 {
		dead += " A section of the engine room is open to space, and the room has no air until it is patched: nobody goes in unprotected. A Labourer suited from the rack can patch it. The crew wake in uniform; their enviro outfits are in the suit locker beside the rack." // DRAFT
	}
	return "Out of the crossing, and something is wrong. The ship's clocks disagree with each other and with the stars. The FTL drive is down and the ship runs on auxiliary power; systems are failing." + dead + // DRAFT
		" Before the long scanner died it caught an older ship of ours wrecked on " + where + ", in reach at regular speed. Its drive may give up the part ours needs. Everyone aboard is still in stasis: wake the people you need." // DRAFT
}

// unpoweredWork is workerai.Unpowered: aboard a ship whose drive is down, the
// powered workstations' work waits (craft at the listed stations, research
// when research_powered).
func (wm *WorldManager) unpoweredWork(level *world.Level, t *task.Task) bool {
	if wm.unusableWork(level, t.X, t.Y, t.Z) {
		return true // a fixture of the people a claimed ship was taken from (ship_claim.go)
	}
	if sh := wm.shipOfLevel(level); sh == nil || !sh.rec.DriveDown() {
		return false
	}
	cfg := campaign.OpeningConfiguration()
	switch t.Action {
	case task_requests.ResearchAction:
		return cfg.ResearchPowered
	case task_requests.CraftAction:
		return slices.Contains(cfg.PoweredStations, workerai.TaskStation(t))
	}
	return false
}

// unpoweredEntity reports a structure aboard sh that is dark while its drive
// is down: a pod in a dark room, a powered workstation, a research lab, a
// ship station dark on auxiliary power (ship_stations_plan.md stage 1).
func unpoweredEntity(sh *playerShip, e *ecs.Entity) bool {
	if e == nil || sh == nil || !sh.rec.DriveDown() {
		return false
	}
	if sp := components.StasisPodOf(e); sp != nil {
		return sp.Unpowered
	}
	if st := components.ShipStationOf(e); st != nil {
		return st.AuxDark
	}
	cfg := campaign.OpeningConfiguration()
	if e.HasComponent(components.CraftingStation) {
		return slices.Contains(cfg.PoweredStations, e.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).StationID)
	}
	return cfg.ResearchPowered && e.HasComponent(components.ResearchBuilding)
}

// drawOpening dims the ship while it is on auxiliary power and draws the
// no-power icon over every structure aboard that is dark while the drive is
// down, in the tile's top right corner; a station with a dark look is drawn
// in it instead (looks.go).
func (s *MainState) drawOpening(img *ebiten.Image) {
	sh := s.wm.shipOfState(s) // the ship this deck is
	if sh == nil || !sh.rec.DriveDown() {
		return
	}
	// Dark: the ship draws revealed, so the low light is a dimming over the
	// deck, deeper the lower the auxiliary light.
	dim := uint8(min(200, max(0, (restoredShipAmbience-s.level.FixedAmbient)*2)))
	if dim > 0 {
		vector.DrawFilledRect(img, 0, 0, float32(img.Bounds().Dx()), float32(img.Bounds().Dy()), color.RGBA{0, 0, 8, dim}, false)
	}
	tex := resource.Textures["icons"]
	if tex == nil {
		return
	}
	icon := tex.SubImage(image.Rect(noPowerIconX, noPowerIconY, noPowerIconX+16, noPowerIconY+16)).(*ebiten.Image)
	size := max(10, s.camera.TileW/2)
	for _, e := range s.level.StaticEntities {
		if !unpoweredEntity(sh, e) || darkLook(sh, e) {
			continue
		}
		pc, ok := entityPos(e)
		if !ok || !s.camera.Contains(pc.GetX(), pc.GetY(), pc.GetZ()) {
			continue
		}
		sx, sy := s.camera.WorldToScreen(pc.GetX(), pc.GetY())
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(float64(size)/16, float64(size)/16)
		op.GeoM.Translate(float64(sx+s.camera.TileW-size), float64(sy))
		img.DrawImage(icon, op)
	}
}

// partSite is where the drive's part lies on its world: a tile the landing
// (ax, ay, az) walks to, dmin to dmax tiles from it, in the direction h
// picks first; ok false when none is found.
func partSite(lvl *world.Level, ax, ay, az, dmin, dmax, h int) (int, int, bool) {
	span := dmax + 2
	walk := func(x, y int) bool {
		t := lvl.GetTilePtr(x, y, az)
		return t != nil && !t.IsSolid() && !t.IsWater() && !world.IsSpaceTile(t) && !t.Floor.IsEmpty()
	}
	reach := map[[2]int]bool{}
	if walk(ax, ay) {
		reach[[2]int{ax, ay}] = true
		queue := [][2]int{{ax, ay}}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				n := [2]int{p[0] + d[0], p[1] + d[1]}
				if reach[n] || abs(n[0]-ax) > span || abs(n[1]-ay) > span || !lvl.InBounds(n[0], n[1], az) || !walk(n[0], n[1]) {
					continue
				}
				reach[n] = true
				queue = append(queue, n)
			}
		}
	}
	for r := dmin; r <= dmax; r++ {
		for i := 0; i < 16; i++ {
			a := float64((i+h)%16) * math.Pi / 8
			x, y := ax+int(math.Round(math.Cos(a)*float64(r))), ay+int(math.Round(math.Sin(a)*float64(r)))
			if reach[[2]int{x, y}] && isStandable(lvl, x, y, az) && lvl.GetEntityAt(x, y, az) == nil {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// partOffset is where the drive's wreck goes on loc's level from the
// landing (ax, ay, az): at the tutorial's fixed offset on the Training
// Ground, else on a walkable tile at the configured distance.
func partOffset(loc *campaign.Location, lvl *world.Level, ax, ay, az, h int) (int, int) {
	cfg := campaign.OpeningConfiguration()
	if loc.Tutorial {
		return cfg.TutorialPartOff[0], cfg.TutorialPartOff[1]
	}
	if x, y, ok := partSite(lvl, ax, ay, az, cfg.PartDistanceMin, cfg.PartDistanceMax, h); ok {
		return x - ax, y - ay
	}
	return cfg.PartDistanceMin, 0
}

// partAboard reports the drive's part on the ship: in the hold, carried by
// someone aboard, or on the deck.
func (sh *playerShip) partAboard() bool {
	lvl := sh.level()
	if lvl == nil {
		return false
	}
	if storage.CountResource(storage.ShipProvider{Level: lvl}, []string{sh.name()}, campaign.DrivePartItem) > 0 {
		return true
	}
	for _, e := range lvl.Entities {
		// Carried aboard, or lying on the deck (dropped where its carrier
		// died: a Retrieve order takes it to the hold).
		if carries(e, campaign.DrivePartItem) || e != nil && e.Blueprint == campaign.DrivePartItem {
			return true
		}
	}
	return false
}

// carries reports e holding an item of blueprint bp in its bag or hands.
func carries(e *ecs.Entity, bp string) bool {
	if e == nil || !e.HasComponent(rlcomponents.Inventory) {
		return false
	}
	inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for _, it := range append([]*ecs.Entity{inv.LeftHand, inv.RightHand}, inv.Bag...) {
		if it != nil && it.Blueprint == bp {
			return true
		}
	}
	return false
}

// putPartAboard drops a drive part into the ship's hold (the vmtest debug
// command and tests).
func (sh *playerShip) putPartAboard() bool {
	return sh.addToHold(campaign.DrivePartItem, 1) == 1
}

// driveRepairOrdered reports a repair order at the drive in the ship's
// queue (the player clicked it).
func (sh *playerShip) driveRepairOrdered() bool {
	d := sh.drive()
	if d == nil || d.Blueprint != driveDownBlueprint || sh.ms.MainSettlement == nil {
		return false
	}
	pc, ok := entityPos(d)
	if !ok {
		return false
	}
	for _, t := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if t.Action == task_requests.BuildAction && !t.Completed && t.X == pc.GetX() && t.Y == pc.GetY() && t.Z == pc.GetZ() {
			return true
		}
	}
	return false
}

// handInPart puts the drive's part into the hold when someone aboard
// carries it and is not fitting it (it came up in a pocket, with whoever
// freed it on a world with no container), so the repair can draw on it.
func (sh *playerShip) handInPart() {
	sc := sh.locker()
	if sc == nil {
		return
	}
	for _, e := range sh.level().Entities {
		if !carries(e, campaign.DrivePartItem) {
			continue
		}
		if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok &&
			(wc.CurrentTask != nil && !wc.CurrentTask.Completed || wc.DropOffItem != nil) {
			continue // fitting it, or carrying it to the hold already
		}
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		for _, it := range append([]*ecs.Entity(nil), inv.Bag...) {
			if it != nil && it.Blueprint == campaign.DrivePartItem && sc.AddItem(it) {
				inv.RemoveItem(it)
			}
		}
		for _, h := range []**ecs.Entity{&inv.LeftHand, &inv.RightHand} {
			if *h != nil && (*h).Blueprint == campaign.DrivePartItem && sc.AddItem(*h) {
				*h = nil
			}
		}
	}
}

// partOnDeck reports the drive's part lying loose on the ship's deck
// (where someone carrying it died): a click has it stored.
func (sh *playerShip) partOnDeck() bool {
	lvl := sh.level()
	if lvl == nil {
		return false
	}
	for _, e := range lvl.Entities {
		if e != nil && e.Blueprint == campaign.DrivePartItem {
			return true
		}
	}
	return false
}

// emergencyRelease reports whether a dark pod aboard sh may be opened by
// hand: its drive is down, no lit pod aboard still holds anyone, and nobody
// of the player's is awake anywhere (aboard any ship or on any world).
// Without it a run whose lit sleepers are all woken and whose awake have
// all died could never wake anyone to restore the power: a soft lock.
func (wm *WorldManager) emergencyRelease(sh *playerShip) bool {
	c := wm.Campaign
	if c == nil || sh == nil || !sh.rec.DriveDown() {
		return false
	}
	for _, p := range sh.pods() {
		if sp := components.StasisPodOf(p); sp.Sleeper != nil && !sp.Unpowered {
			return false
		}
	}
	for _, other := range wm.ships {
		if len(other.people()) > 0 {
			return false
		}
	}
	for id, loc := range c.Locations {
		if ms := wm.loaded[id]; ms != nil && ms.level != nil {
			if countLevelColonists(ms.level, locationColonyName(c, loc)) > 0 {
				return false
			}
		} else if loc.Colonists > 0 {
			return false
		}
	}
	return true
}
