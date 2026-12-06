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
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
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

// applyOpening lays the damaged opening on a new human run's ship, from the
// campaign seed. Nothing for another race, an observer run, or with
// soundOpening set.
func (wm *WorldManager) applyOpening() {
	c := wm.Campaign
	if !livesRun(c) || soundOpening || wm.shipLevel == nil || wm.shipLevel.level == nil {
		return
	}
	lvl := wm.shipLevel.level
	h := wm.hull()
	cfg := campaign.OpeningConfiguration()
	op := c.BeginOpening()
	rng := c.OpeningRNG()

	// The drive, down.
	if d := wm.shipDrive(); d != nil {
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
		if len(podsIn(wm.shipPods(), r)) > 0 {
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
		for _, p := range podsIn(wm.shipPods(), r) {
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
	wm.killInCrossing(rng, op, cfg)

	// Rolled damage: fallen plating in the lit rooms, a breach in the
	// engine room, the shield worn. The breach is in a room the crew reach
	// on day one, so it can be patched then (hull_breach_plan.md, decision
	// 4); in the guided first landing it is always one tile (decision 5).
	placeDebris(lvl, h, rng, randIn(rng, cfg.DebrisMin, cfg.DebrisMax))
	if c.Locations[campaign.TutorialLocationID] != nil {
		breach(lvl, nil, h.EngineRoom(), 1)
		c.PatchKits = 1 // its Patch brings its own metal (orderPatch)
	} else if cfg.BreachOneIn > 0 && rng.Intn(cfg.BreachOneIn) == 0 {
		breach(lvl, rng, h.EngineRoom(), randIn(rng, cfg.BreachTilesMin, cfg.BreachTilesMax))
	}
	if e := wm.shipShield(); e != nil {
		hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		hc.Health = randIn(rng, cfg.ShieldMin, cfg.ShieldMax) * hc.MaxHealth / 100
		setShieldSprite(e)
	}
	lvl.FixedAmbient = cfg.AuxAmbient
	wm.alarmLeft = cfg.AlarmFrames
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
func (wm *WorldManager) killInCrossing(rng *rand.Rand, op *campaign.Opening, cfg campaign.OpeningConfig) {
	c := wm.Campaign
	lvl := wm.shipLevel.level
	pods := wm.shipPods()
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
				if t == nil || !t.Middle.IsEmpty() || lvl.GetEntityAt(x, y, ship.HullDeck) != nil {
					continue
				}
				free = append(free, [2]int{x, y})
			}
		}
	}
	for _, i := range rng.Perm(len(free)) {
		if n <= 0 {
			break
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

// shipDrive is the ship's FTL drive, down or running; nil with none.
func (wm *WorldManager) shipDrive() *ecs.Entity {
	if wm.shipLevel == nil || wm.shipLevel.level == nil {
		return nil
	}
	for _, list := range [][]*ecs.Entity{wm.shipLevel.level.StaticEntities, wm.shipLevel.level.Entities} {
		for _, e := range list {
			if e != nil && (e.Blueprint == driveBlueprint || e.Blueprint == driveDownBlueprint) && !e.HasComponent(rlcomponents.Dead) {
				return e
			}
		}
	}
	return nil
}

// shipAmbient is the ship's light: auxiliary while the drive is down.
func shipAmbient(c *campaign.Campaign) int {
	if c.DriveDown() {
		return campaign.OpeningConfiguration().AuxAmbient
	}
	return restoredShipAmbience
}

// checkDrive notices the drive repaired (the repair order sets the ship's
// level flag) and brings the power back; while it is down, the drive shows
// its fitted part as the auxiliary look once the part is delivered.
func (wm *WorldManager) checkDrive() {
	c := wm.Campaign
	if !c.DriveDown() || wm.shipLevel == nil || wm.shipLevel.level == nil {
		return
	}
	if wm.alarmLeft > 0 {
		wm.alarmLeft-- // the alarm runs its first moments of play
	}
	lvl := wm.shipLevel.level
	if v, ok := lvl.Flags[drivePowerFlag]; ok && v != nil && v != 0.0 {
		wm.restoreDrive()
		return
	}
	wm.handInPart()
	if d := wm.shipDrive(); d != nil && d.Blueprint == driveDownBlueprint && d.HasComponent(components.Appearance) {
		ac := d.GetComponent(components.Appearance).(*components.AppearanceComponent)
		ac.SpriteX = driveDownSpriteX
		if wm.partFitted(d) {
			ac.SpriteX = driveAuxSpriteX
		}
	}
}

// partFitted reports a repair order at the drive with its part delivered.
func (wm *WorldManager) partFitted(d *ecs.Entity) bool {
	pc, ok := entityPos(d)
	if !ok || wm.shipLevel.MainSettlement == nil {
		return false
	}
	for _, t := range wm.shipLevel.MainSettlement.Tasks.GetTasks() {
		if br, ok := t.Data.(task_requests.BuildRequest); ok && t.Action == task_requests.BuildAction &&
			t.X == pc.GetX() && t.Y == pc.GetY() && t.Z == pc.GetZ() && br.Delivered[campaign.DrivePartItem] > 0 {
			return true
		}
	}
	return false
}

// restoreDrive brings the ship's power back: FTL and the long scanner, the
// sealed doors open, the dark pods wake-able, the workstations working, the
// lights up. A message and a Legends line mark it.
func (wm *WorldManager) restoreDrive() {
	c := wm.Campaign
	if !c.RestoreDrive() {
		return
	}
	lvl := wm.shipLevel.level
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range append([]*ecs.Entity(nil), list...) {
			if e != nil && e.Blueprint == sealedDoorBlueprint {
				lvl.RemoveEntity(e)
			}
		}
	}
	for _, p := range wm.shipPods() {
		components.StasisPodOf(p).Unpowered = false
	}
	lvl.FixedAmbient = restoredShipAmbience
	wm.alarmLeft = 0
	from := "a nearby world" // DRAFT
	if loc := c.Locations[c.Opening.PartAt]; loc != nil {
		from = loc.Name
	}
	message.PostMessage("Ship", "The drive is running. The ship's power is back: FTL, the long scanner, every pod room and the workstations.") // DRAFT
	c.RecordLive("drive_restored", nil, map[string]string{"part_from": from})
}

// openingRefuses is why the drive being down refuses a journey in mode
// ("" when it does not): no FTL on auxiliary power.
func (wm *WorldManager) openingRefuses(mode string) string {
	if mode == campaign.ModeFTL && wm.Campaign.DriveDown() {
		return "the FTL drive is down: regular speed only until it is repaired" // DRAFT
	}
	return ""
}

// scanRefuses is why the long scanner cannot sweep ("" when it can).
func scanRefuses(c *campaign.Campaign) string {
	if c.DriveDown() {
		return "the long scanner is dark: no power until the drive is restored" // DRAFT
	}
	return ""
}

// driveLine is the dashboard header's word on the drive while it is down.
func driveLine(c *campaign.Campaign) string {
	if !c.DriveDown() {
		return ""
	}
	return "Drive: down (auxiliary power)" // DRAFT
}

// openingFirstRun is the first-run message of a damaged opening: the clocks
// disagree, systems are failing, and where the part may be. It never says
// how late (decision 9).
func openingFirstRun(c *campaign.Campaign) string { return openingFirstRunBreach(c, 0) }

// openingFirstRunBreach is openingFirstRun on a ship with breached tiles
// of hull open to space: the message says so, and that a Patch closes it
// (hull_breach_plan.md, stage 1).
func openingFirstRunBreach(c *campaign.Campaign, breached int) string {
	where := "a nearby world" // DRAFT
	if c.Opening != nil {
		if loc := c.Locations[c.Opening.PartAt]; loc != nil {
			where = loc.Name
		}
	}
	dead := ""
	if c.Opening != nil && len(c.Opening.Dead) > 0 {
		dead = fmt.Sprintf(" %d of the pods failed in the crossing.", len(c.Opening.Dead)) // DRAFT
	}
	if breached > 0 {
		dead += " A section of the engine room is open to space: a Labourer in enviro gear, or suited from the rack, can patch it." // DRAFT
	}
	return "Out of the crossing, and something is wrong. The ship's clocks disagree with each other and with the stars. The FTL drive is down and the ship runs on auxiliary power; systems are failing." + dead + // DRAFT
		" Before the long scanner died it caught an older ship of ours wrecked on " + where + ", in reach at regular speed. Its drive may give up the part ours needs. Everyone aboard is still in stasis: wake the people you need." // DRAFT
}

// unpoweredWork is workerai.Unpowered: aboard, while the drive is down, the
// powered workstations' work waits (craft at the listed stations, research
// when research_powered).
func (wm *WorldManager) unpoweredWork(level *world.Level, t *task.Task) bool {
	if !wm.Campaign.DriveDown() || wm.shipLevel == nil || level != wm.shipLevel.level {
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

// unpoweredEntity reports a structure aboard that is dark while the drive
// is down: a pod in a dark room, a powered workstation, a research lab.
func (wm *WorldManager) unpoweredEntity(e *ecs.Entity) bool {
	if e == nil || !wm.Campaign.DriveDown() {
		return false
	}
	if sp := components.StasisPodOf(e); sp != nil {
		return sp.Unpowered
	}
	cfg := campaign.OpeningConfiguration()
	if e.HasComponent(components.CraftingStation) {
		return slices.Contains(cfg.PoweredStations, e.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).StationID)
	}
	return cfg.ResearchPowered && e.HasComponent(components.ResearchBuilding)
}

// drawOpening dims the ship while it is on auxiliary power and draws the
// no-power icon over every structure aboard that is dark while the drive is
// down, in the tile's top right corner.
func (s *MainState) drawOpening(img *ebiten.Image) {
	if s.wm == nil || s.wm.shipLevel != s || !s.campaign.DriveDown() {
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
		if !s.wm.unpoweredEntity(e) {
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

// drawAlarm pulses a red frame round the screen aboard for the first
// alarm_frames ticks of a damaged opening (the alarms; nothing is heard yet: no alarm
// sound is in the game).
func (s *MainState) drawAlarm(screen *ebiten.Image) {
	wm := s.wm
	if wm == nil || wm.alarmLeft <= 0 || wm.shipLevel != s || !s.campaign.DriveDown() {
		return
	}
	cfg := config.Global()
	pulse := 0.5 + 0.5*math.Sin(float64(wm.alarmLeft)*0.12)
	clr := color.RGBA{220, 30, 30, uint8(60 + 120*pulse)}
	w, h := float32(cfg.ScreenWidth), float32(cfg.ScreenHeight)
	const t = 10
	vector.DrawFilledRect(screen, 0, 0, w, t, clr, false)
	vector.DrawFilledRect(screen, 0, h-t, w, t, clr, false)
	vector.DrawFilledRect(screen, 0, 0, t, h, clr, false)
	vector.DrawFilledRect(screen, w-t, 0, t, h, clr, false)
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
func (wm *WorldManager) partAboard() bool {
	if wm.shipLevel == nil || wm.shipLevel.level == nil {
		return false
	}
	if storage.CountResource(storage.ShipProvider{Level: wm.shipLevel.level}, []string{wm.shipSettlementName()}, campaign.DrivePartItem) > 0 {
		return true
	}
	for _, e := range wm.shipLevel.level.Entities {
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
func (wm *WorldManager) putPartAboard() bool {
	return wm.addToShipHold(campaign.DrivePartItem, 1) == 1
}

// driveRepairOrdered reports a repair order at the drive in the ship's
// queue (the player clicked it).
func (wm *WorldManager) driveRepairOrdered() bool {
	d := wm.shipDrive()
	if d == nil || d.Blueprint != driveDownBlueprint || wm.shipLevel.MainSettlement == nil {
		return false
	}
	pc, ok := entityPos(d)
	if !ok {
		return false
	}
	for _, t := range wm.shipLevel.MainSettlement.Tasks.GetTasks() {
		if t.Action == task_requests.BuildAction && !t.Completed && t.X == pc.GetX() && t.Y == pc.GetY() && t.Z == pc.GetZ() {
			return true
		}
	}
	return false
}

// handInPart puts the drive's part into the hold when someone aboard
// carries it and is not fitting it (it came up in a pocket, with whoever
// freed it on a world with no container), so the repair can draw on it.
func (wm *WorldManager) handInPart() {
	sc := wm.shipLocker()
	if sc == nil {
		return
	}
	for _, e := range wm.shipLevel.level.Entities {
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
func (wm *WorldManager) partOnDeck() bool {
	if wm.shipLevel == nil || wm.shipLevel.level == nil {
		return false
	}
	for _, e := range wm.shipLevel.level.Entities {
		if e != nil && e.Blueprint == campaign.DrivePartItem {
			return true
		}
	}
	return false
}

// emergencyRelease reports whether a dark pod may be opened by hand: the
// drive is down, no lit pod still holds anyone, and nobody of the player's
// is awake anywhere (aboard or on any world). Without it a run whose lit
// sleepers are all woken and whose awake have all died could never wake
// anyone to restore the power: a soft lock.
func (wm *WorldManager) emergencyRelease() bool {
	c := wm.Campaign
	if c == nil || !c.DriveDown() {
		return false
	}
	for _, p := range wm.shipPods() {
		if sp := components.StasisPodOf(p); sp.Sleeper != nil && !sp.Unpowered {
			return false
		}
	}
	if len(wm.shipPeople()) > 0 {
		return false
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
