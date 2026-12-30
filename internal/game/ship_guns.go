package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"slices"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/effect"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The ship's guns (docs/brainstorm/ship_combat_plan.md, stage 1, piece 1).
// A gun is a fixture aboard one of the player's ships; its kind is the
// tuning's (generation.json travel.stations.guns). Ordered to fire
// (Ship.FireOn), each gun that someone works fires every reload_ticks, for
// one munition from anywhere aboard. Who works it is the Gunner's posts
// (workerai/posts.go): one at the tactical console works them all, one at a
// gun that gun alone, and a gun with nobody at it does nothing. The order
// to fire calls someone to the guns at once (callGunner) until it ends.
//
// The target is the ship whose deck the shooter is alongside: one with no
// owner and nobody aboard (a derelict adrift, a ship taken and left), the
// one she fights (ship_fight.go), or the one crippled so, to finish her
// (ship_finish.go). Its deck is a loaded level; a hit lands on it for real
// (strike): a fixture wrecked or the deck scorched, and one hit in a few
// opens the hull at the nearest outer wall. Its hull is a number kept on
// the ship; at nothing the firing stops. Every roll is from the hit's own
// seed, never the shared source.

// jobGunner is the Gunner's job (data/lives.json).
const jobGunner = "gunner"

// gunsCfg is the guns' tuning.
func gunsCfg() campaign.GunsConfig { return stationsCfg().Guns }

// guns is the guns aboard sh its crew can work, in reading order.
func (sh *playerShip) guns() []*ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	kinds := gunsCfg().Kinds
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Position) || unusableAboard(sh, e) {
				continue
			}
			if _, ok := kinds[e.Blueprint]; ok {
				out = append(out, e)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		ax, ay, az, _ := entityXYZ(out[i])
		bx, by, bz, _ := entityXYZ(out[j])
		if az != bz {
			return az < bz
		}
		if ay != by {
			return ay < by
		}
		return ax < bx
	})
	return out
}

// firing reports sh's guns ordered to fire.
func (sh *playerShip) firing() bool { return sh != nil && sh.rec != nil && sh.rec.FireOn != "" }

// gunnersWanted reports guns aboard ordered to fire: the only time a bridge
// officer stands in at the console.
func (sh *playerShip) gunnersWanted() bool { return sh.firing() && len(sh.guns()) > 0 }

// munitions is how many munitions are aboard sh.
func (sh *playerShip) munitions() int {
	return storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, gunsCfg().Munition)
}

// fed reports munitions enough aboard for a shot of a gun of kind.
func (sh *playerShip) fed(kind campaign.GunKind) bool {
	return kind.Munitions <= 0 || sh.munitions() >= kind.Munitions
}

// anyFed reports a gun aboard sh with what a shot of it takes.
func (sh *playerShip) anyFed() bool {
	kinds := gunsCfg().Kinds
	return slices.ContainsFunc(sh.guns(), func(g *ecs.Entity) bool { return sh.fed(kinds[g.Blueprint]) })
}

// alongside is the ship whose deck sh is alongside, with its deck's
// location and state; nil when it is alongside none.
func (wm *WorldManager) alongside(sh *playerShip) (*campaign.Ship, *campaign.Location, *MainState) {
	if sh == nil || sh.rec == nil || sh.orbitID == "" || sh.rec.InTransit() {
		return nil, nil, nil
	}
	loc, ms := wm.Campaign.Locations[sh.orbitID], wm.loaded[sh.orbitID]
	rec := wm.Campaign.DeckShip(loc)
	if rec == nil || ms == nil || ms.level == nil {
		return nil, nil, nil
	}
	return rec, loc, ms
}

// gunTarget is the ship sh's guns can be fired at now, with its deck; a
// why-not (DRAFT) when there is none.
func (wm *WorldManager) gunTarget(sh *playerShip) (*campaign.Ship, *campaign.Location, *MainState, string) {
	rec, loc, ms := wm.alongside(sh)
	switch {
	case rec == nil:
		return nil, nil, nil, "no ship alongside" // DRAFT
	case wm.fighting(sh) && rec.ID == wm.Campaign.Fight.EnemyID && rec.HullLeft() > 0:
		return rec, loc, ms, "" // a crewed ship is fired on only in a fight (ship_fight.go)
	case wm.finishable(sh, rec):
		if ourPeopleOn(ms) {
			return nil, nil, nil, "your people are aboard the " + loc.Name // DRAFT
		}
		return rec, loc, ms, "" // or crippled by one, to finish her (ship_finish.go)
	case rec.Owner != campaign.OwnerNone && rec.HullLeft() > 0:
		return nil, nil, nil, "the " + loc.Name + " is crewed" // DRAFT
	}
	if why := someoneAboard(wm.Campaign, loc, ms); why != "" {
		return nil, nil, nil, why
	}
	if rec.HullLeft() <= 0 {
		return nil, nil, nil, "the " + loc.Name + " has no hull left to shoot at" // DRAFT
	}
	return rec, loc, ms, ""
}

// someoneAboard is who is aboard the ship whose deck is loc, loaded as ms
// (DRAFT), "" for nobody: the player's people, its crew, anyone living,
// awake or asleep in a pod.
func someoneAboard(c *campaign.Campaign, loc *campaign.Location, ms *MainState) string {
	if ourPeopleOn(ms) {
		return "your people are aboard the " + loc.Name // DRAFT
	}
	if crew, _ := deckCrew(c, loc, ms); len(crew) > 0 {
		return "the " + loc.Name + " still has a crew" // DRAFT
	}
	for _, list := range [][]*ecs.Entity{ms.level.Entities, ms.level.StaticEntities} {
		for _, e := range list {
			if e == nil || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			if p := components.StasisPodOf(e); p != nil && p.Sleeper != nil {
				return "someone is asleep in the pods of the " + loc.Name // DRAFT
			}
			if components.IsPerson(e) && e.HasComponent(rlcomponents.Health) {
				return "someone is aboard the " + loc.Name // DRAFT
			}
		}
	}
	return ""
}

// orderFire orders sh's guns to fire on the ship alongside. It returns why
// not (DRAFT), "" when they are.
func (wm *WorldManager) orderFire(sh *playerShip) string {
	if len(sh.guns()) == 0 {
		return "no guns aboard" // DRAFT
	}
	rec, loc, _, why := wm.gunTarget(sh)
	if why != "" {
		return why
	}
	if sh.rec.FireOn == rec.ID {
		return ""
	}
	sh.rec.FireOn, sh.gunLoad, sh.gunsDry, sh.gunCallWait = rec.ID, nil, false, 0
	order := "Guns ordered to fire on the %s." // DRAFT
	if wm.finishable(sh, rec) {
		order = "Guns ordered to finish the %s." // DRAFT
	}
	wm.report(sh, wm.shipWord(sh), fmt.Sprintf(order, loc.Name), false)
	wm.callGunner(sh)
	return ""
}

// gunCallLooks is how many looks (sample_ticks each) pass before somebody
// is looked for again: finding who can reach a gun walks their paths.
const gunCallLooks = 6

// callGunner sees to it that somebody works sh's guns while they are ordered
// to fire: with no Gunner on shift who can reach them, someone awake aboard
// is called (workerai.CallToPost), whatever their job and hours. Nobody is
// woken. With nobody who can come it looks again shortly.
func (wm *WorldManager) callGunner(sh *playerShip) {
	if sh.rec.DriveDown() || sh.gunsDry {
		sh.endGunCall() // nothing to fire with: nobody is kept standing there
		return
	}
	if sh.gunCallWait > 0 {
		sh.gunCallWait--
		return
	}
	sh.gunCallWait = gunCallLooks - 1
	if workerai.AtWorkAs(sh.level(), sh.name(), jobGunner) {
		return
	}
	sh.endGunCall()
	if e := workerai.CallToPost(sh.level(), sh.name(), jobGunner, wm.bridgeLast(sh)); e != nil {
		sh.gunCalled = e
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("%s is called to the guns.", colonistName(e)), false) // DRAFT
	}
}

// endGunCall sends whoever was called to the guns back to their own job.
func (sh *playerShip) endGunCall() {
	if sh.gunCalled != nil {
		workerai.EndCall(sh.gunCalled)
		sh.gunCalled = nil
	}
	sh.endMoreGunners()
}

// holdFire takes the order to fire back; line, when not "", is reported.
func (wm *WorldManager) holdFire(sh *playerShip, line string) {
	if !sh.firing() {
		return
	}
	sh.rec.FireOn, sh.gunLoad, sh.gunsDry, sh.gunCallWait = "", nil, false, 0
	sh.endGunCall()
	if line != "" {
		wm.report(sh, wm.shipWord(sh), line, false)
	}
}

// resumeAlongside puts ships alongside a ship's deck again after a load,
// which deck being not saved: one whose guns are ordered to fire, its
// target; the one in view at a derelict adrift, the derelict, as arriving
// there does.
func (wm *WorldManager) resumeAlongside() error {
	for _, sh := range wm.ships {
		id := sh.rec.FireOn
		if id == "" {
			id = wm.heldBeside(sh)
		}
		if id == "" && sh == wm.viewedShip() && sh.orbitID == "" {
			if s := wm.Campaign.DerelictAt(sh.rec.LocationID); s != nil {
				id = s.ID
			}
		}
		if id == "" || sh.orbitID == id || !wm.deckOrbit(sh, id) {
			continue
		}
		if err := wm.switchOrbit(sh, id); err != nil {
			return err
		}
	}
	return nil
}

// stepGuns is one tick of sh's guns, at the stations' look (stepStations,
// before it in the step): each gun worked loads for as long as it was, and
// one loaded fires. live is the level on screen, for what is seen and heard.
func (wm *WorldManager) stepGuns(sh *playerShip, live *MainState) {
	if !sh.firing() || sh.level() == nil {
		return
	}
	n := max(stationsCfg().SampleTicks, 1)
	if sh.stationTicks%n != 0 {
		return
	}
	rec, loc, ms, why := wm.gunTarget(sh)
	if why == "" && rec.ID != sh.rec.FireOn {
		why = "another ship is alongside" // DRAFT
	}
	if why != "" {
		wm.holdFire(sh, fmt.Sprintf("The guns stop: %s.", why)) // DRAFT
		return
	}
	if sh.gunsDry && sh.anyFed() {
		sh.gunsDry, sh.gunCallWait = false, 0
	}
	wm.callGunner(sh)
	if sh.rec.DriveDown() {
		return // no guns on auxiliary power (decision 4)
	}
	cfg := gunsCfg()
	shares := sh.gunShares()
	for _, g := range sh.guns() {
		x, y, z, _ := entityXYZ(g)
		at := [3]int{x, y, z}
		kind := cfg.Kinds[g.Blueprint]
		if shares[at] <= 0 || sh.gunOut(g) {
			continue
		}
		if sh.gunLoad == nil {
			sh.gunLoad = map[[3]int]float64{}
		}
		full := float64(max(kind.ReloadTicks, 1))
		sh.gunLoad[at] = min(sh.gunLoad[at]+float64(n)*shares[at], full)
		if sh.firstLoad[at] {
			sh.gunLoad[at] = full
		}
		if sh.gunLoad[at] < full {
			continue
		}
		if !sh.fed(kind) {
			if !sh.gunsDry && !sh.anyFed() {
				sh.gunsDry = true
				wm.report(sh, wm.shipWord(sh), "The guns are out of munitions.", false) // DRAFT
			}
			continue // loaded but for the shell: it fires when there is one
		}
		sh.gunsDry = false
		if kind.Munitions > 0 {
			storage.Deduct(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, map[string]int{cfg.Munition: kind.Munitions})
		}
		sh.gunLoad[at] = 0
		delete(sh.firstLoad, at)
		if live != nil && live == sh.ms {
			sh.level().EmitSound(x, y, z, 1, world.SoundTagGunshot, nil)
			effect.GetEffectManager().AddEffect(effect.NewTileFlash(x, y, z, damageSheet, kind.Firing...))
		}
		hurt := ""
		if wm.fighting(sh) {
			hurt = wm.aimedShot(sh, rec, kind)
		}
		holes := wm.strike(rec, ms, kind, hurt)
		if live != nil && live == ms && len(rec.HitAt) > 0 {
			showHit(rec.HitAt[len(rec.HitAt)-1]) // her deck is the one on screen
		}
		if holes > 0 {
			wm.logShip(sh, fmt.Sprintf("A hit opened the hull of the %s.", loc.Name), false) // DRAFT
			if wm.fighting(sh) && wm.dressHoledCrew(loc, ms) {
				wm.report(sh, wm.shipWord(sh), fmt.Sprintf("The %s's crew change into space suits.", loc.Name), false) // DRAFT
			}
		}
		if rec.HullLeft() <= 0 {
			if wm.fighting(sh) {
				return // the fight's end says it (stepFight)
			}
			if wm.finishable(sh, rec) {
				if rec.BreaksUp() {
					wm.breakUp(sh, rec, loc, ms)
					return
				}
				continue
			}
			wm.holdFire(sh, fmt.Sprintf("The %s has no hull left. The guns stop.", loc.Name)) // DRAFT
			return
		}
	}
}

// damageSheet is the damage tiles' sheet (GunKind.Firing's cells too).
const damageSheet = "ship_damage"

// hitFrames is a hit landing: the blast, then the hit glowing and going
// cold, each held for three. It is drawn over the tile; what the hit leaves
// there (a scorch, wreckage) is under it and stays.
var hitFrames = [][2]int{{192, 64}, {224, 64}, {128, 0}, {128, 0}, {128, 0}, {160, 0}, {160, 0}, {160, 0}}

// showHit draws a hit landing at at, on the level on screen.
func showHit(at [3]int) {
	effect.GetEffectManager().AddEffect(effect.NewTileFlash(at[0], at[1], at[2], damageSheet, hitFrames...))
}

// wreckageOf is what a hit leaves of a fixture of blueprint bp.
func wreckageOf(bp string, cfg campaign.GunsConfig) string {
	for _, k := range cfg.WreckageOf {
		for _, w := range k.Words {
			if strings.Contains(bp, w) {
				return k.Blueprint
			}
		}
	}
	return cfg.Wreckage
}

func isWreckage(bp string, cfg campaign.GunsConfig) bool {
	return bp == cfg.Wreckage || slices.ContainsFunc(cfg.WreckageOf, func(k campaign.WreckKind) bool { return k.Blueprint == bp })
}

// gunShares is how well each gun aboard sh is worked now, by its place.
func (sh *playerShip) gunShares() map[[3]int]float64 {
	return workerai.PostShares(sh.level(), sh.name(), jobGunner, stationsCfg().CoverShare)
}

// strike lands one hit of a gun of kind on ship rec, its deck loaded as ms:
// the hull it takes, then the spot. The spot is a tile of the deck inside
// the hull, any as likely as another, so a large room is hit more often. A
// fixture there is wrecked and what it held lost, a bare tile scorched; one
// hit in hole_one_in opens the hull. It returns the hull tiles opened.
// aimed is what of hers an aimed shot took its mark on ("" for none): one on
// her engines lands in her engine room.
func (wm *WorldManager) strike(rec *campaign.Ship, ms *MainState, kind campaign.GunKind, aimed string) int {
	cfg := gunsCfg()
	rng := hitSource(wm.Campaign.Seed, rec)
	lvl := ms.level
	deck := hullDeck(lvl)
	if len(deck) == 0 {
		rec.TakeHit(kind.Hull, [3]int{})
		return 0
	}
	at := deck[rng.Intn(len(deck))]
	if room := engineRoom(lvl, deck); aimed == campaign.AimEngines && len(room) > 0 {
		at = room[rng.Intn(len(room))]
	}
	hull := kind.Hull
	if aimed != "" {
		hull = int(math.Round(float64(hull) * fightCfg().MarkHull))
	}
	if !kind.Pierces {
		hull = pastArmour(hull, wm.herArmour(rec))
	}
	rec.TakeHit(hull, at)
	damageTile(lvl, at, rng, cfg)
	hurtNear(lvl, at, rng, int(wm.Campaign.StarDate), false)
	oneIn := cfg.HoleOneIn
	if kind.HoleOneIn > 0 {
		oneIn = kind.HoleOneIn
	}
	if oneIn <= 0 || rng.Intn(oneIn) != 0 {
		return 0
	}
	n := len(openHull(lvl, deck, at, 1+rng.Intn(max(cfg.HoleTiles, 1)), rng))
	rec.Holes += n
	return n
}

// pastArmour is what a hit that would take hull still takes with armour
// keeping its share of it, at least 1.
func pastArmour(hull int, armour float64) int {
	if armour <= 0 || hull <= 0 {
		return hull
	}
	return max(int(math.Round(float64(hull)*(1-armour))), 1)
}

// herArmour is the armour of rec as the ship the player fights: her class's.
// A ship nobody fights is shot at with none.
func (wm *WorldManager) herArmour(rec *campaign.Ship) float64 {
	if f := wm.Campaign.Fight; f.On() && f.EnemyID == rec.ID {
		return gunsCfg().Rivals[f.Class].Armour
	}
	return 0
}

// armour is the armour of sh by her make, against a hit in a fight.
func (sh *playerShip) armour() float64 { return gunsCfg().Armour[sh.rec.Make] }

// hitSource is the next hit's own source on rec: the campaign's seed, the
// ship and how many hits it has had, so a reload rolls the same.
func hitSource(seed int64, rec *campaign.Ship) *rand.Rand {
	h := fnv.New64a()
	fmt.Fprintf(h, "hit:%d:%s:%d", seed, rec.ID, rec.Hits)
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

// hullDeck is the deck tiles inside the hull on lvl, in order: floor with
// nothing solid on it, none of a gantry outside, no doorway with a door, no
// stair.
func hullDeck(lvl *world.Level) [][3]int {
	comps := findCompartments(lvl, nil)
	gantry := gantryTiles(lvl, doorPlaces(lvl), comps)
	var out [][3]int
	for _, c := range comps.list {
		for _, t := range c.tiles {
			if !gantry[t] && lvl.GetTilePtr(t[0], t[1], t[2]).Middle.IsEmpty() {
				out = append(out, t)
			}
		}
	}
	sortTiles(out)
	return out
}

// damageTile wrecks the fixture standing at t, or marks the bare deck.
func damageTile(lvl *world.Level, t [3]int, rng *rand.Rand, cfg campaign.GunsConfig) {
	marked := false
	for _, e := range entitiesOn(lvl, t) {
		if slices.Contains(cfg.Marks, e.Blueprint) || isWreckage(e.Blueprint, cfg) {
			marked = true
			continue
		}
		if !isFixture(e) || isGrowth(e) || slices.Contains(cfg.NeverWrecked, e.Blueprint) || e.HasComponent(rlcomponents.Door) {
			continue
		}
		lvl.RemoveEntity(e)
		addAt(lvl, wreckageOf(e.Blueprint, cfg), t)
		return
	}
	if !marked && len(cfg.Marks) > 0 && len(entitiesOn(lvl, t)) == 0 {
		addAt(lvl, cfg.Marks[rng.Intn(len(cfg.Marks))], t)
	}
}

// entitiesOn is what is on tile t of lvl.
func entitiesOn(lvl *world.Level, t [3]int) []*ecs.Entity {
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if x, y, z, ok := entityXYZ(e); ok && x == t[0] && y == t[1] && z == t[2] {
				out = append(out, e)
			}
		}
	}
	return out
}

func addAt(lvl *world.Level, bp string, t [3]int) {
	if bp == "" {
		return
	}
	if e, err := factory.Create(bp, t[0], t[1], t[2]); err == nil {
		lvl.AddEntity(e)
	}
}

// openHull opens up to n tiles of the hull's outer wall nearest at: a wall
// with deck of the hull (deck) on one side and open space on another, never
// beside a door (the airlock stays one). It returns the tiles it opened.
func openHull(lvl *world.Level, deck [][3]int, at [3]int, n int, rng *rand.Rand) [][3]int {
	doors := doorPlaces(lvl)
	in := map[[3]int]bool{}
	for _, t := range deck {
		in[t] = true
	}
	// walls is each outer wall tile and the deck tile inside it.
	walls := map[[3]int][3]int{}
	var order [][3]int
	for _, t := range deck {
		for _, d := range fourSides {
			w := [3]int{t[0] + d[0], t[1] + d[1], t[2]}
			if _, ok := walls[w]; ok || !outerWall(lvl, w, doors) {
				continue
			}
			walls[w] = t
			order = append(order, w)
		}
	}
	dist := func(a, b [3]int) int {
		if a[2] != b[2] {
			return 1 << 20
		}
		return abs(a[0]-b[0]) + abs(a[1]-b[1])
	}
	sort.SliceStable(order, func(i, j int) bool {
		if a, b := dist(order[i], at), dist(order[j], at); a != b {
			return a < b
		}
		a, b := order[i], order[j]
		return a[1] < b[1] || a[1] == b[1] && a[0] < b[0]
	})
	var opened [][3]int
	var last [3]int
	for _, w := range order {
		if len(opened) >= n {
			break
		}
		if len(opened) > 0 && dist(w, last) != 1 {
			continue // the hole's tiles lie together
		}
		openToSpace(lvl, w, walls[w], rng)
		last = w
		opened = append(opened, w)
	}
	return opened
}

// outerWall reports a solid wall tile with open space beside it, and no
// door.
func outerWall(lvl *world.Level, w [3]int, doors map[[3]int]bool) bool {
	t := lvl.GetTilePtr(w[0], w[1], w[2])
	if t == nil || t.Middle.IsEmpty() || doors[w] || classifyAir(lvl, w[0], w[1], w[2]) != airWall {
		return false
	}
	out := false
	for _, d := range fourSides {
		x, y := w[0]+d[0], w[1]+d[1]
		if doors[[3]int{x, y, w[2]}] {
			return false
		}
		if o := lvl.GetTilePtr(x, y, w[2]); o != nil && o.Floor.IsEmpty() && classifyAir(lvl, x, y, w[2]) == airSpace {
			out = true
		}
	}
	return out
}

// openToSpace makes hull tile w a breach with the deck of the tile inside
// it underfoot, so it can be walked to and patched.
func openToSpace(lvl *world.Level, w, inside [3]int, rng *rand.Rand) {
	if lvl.GetTilePtr(w[0], w[1], w[2]).Floor.IsEmpty() {
		f := lvl.GetTilePtr(inside[0], inside[1], inside[2]).Floor
		lvl.SetFloor(w[0], w[1], w[2], world.TileDefinitions[f.Type].Name, int(f.Variant))
	}
	lvl.SetMiddle(w[0], w[1], w[2], breachTile, rng.Intn(breachVariants()))
	lvl.InvalidateSunColumn(w[0], w[1])
}

// breachVariants is how many looks a breach has.
func breachVariants() int {
	for i := range world.TileDefinitions {
		if world.TileDefinitions[i].Name == breachTile {
			return max(len(world.TileDefinitions[i].Variants), 1)
		}
	}
	return 1
}

// gunState is one gun for the panel: its name and what it is doing (DRAFT).
type gunState struct{ Name, State string }

// gunStates is sh's guns as the panel lists them.
func (wm *WorldManager) gunStates(sh *playerShip) []gunState {
	shares := sh.gunShares()
	var out []gunState
	for _, g := range sh.guns() {
		x, y, z, _ := entityXYZ(g)
		name := sh.gunName(g)
		share, st := shares[[3]int{x, y, z}], ""
		switch {
		case sh.rec.DriveDown():
			st = "no power" // DRAFT
		case sh.gunOut(g):
			st = fmt.Sprintf("knocked out (%d of 100)", int(sh.gunCondition(g))) // DRAFT
		case sh.firing() && !sh.fed(gunsCfg().Kinds[g.Blueprint]):
			st = "no munitions" // DRAFT
		case share <= 0:
			st = "nobody at it" // DRAFT
		case !sh.firing():
			st = "ready" // DRAFT
		case share < 1:
			st = "firing, slowly" // DRAFT
		default:
			st = "firing" // DRAFT
		}
		out = append(out, gunState{name, st})
	}
	return out
}

// gunName is gun g's name aboard sh, numbered with more than one of its kind.
func (sh *playerShip) gunName(g *ecs.Entity) string {
	desc, _ := g.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
	name, guns := displayName(g.Blueprint, desc), slices.DeleteFunc(sh.guns(), func(o *ecs.Entity) bool { return o.Blueprint != g.Blueprint })
	if i := slices.Index(guns, g); len(guns) > 1 && i >= 0 {
		name = fmt.Sprintf("%s %d", name, i+1)
	}
	return name
}

// gunnerLine is who works sh's guns, for the panel (DRAFT).
func (sh *playerShip) gunnerLine() string {
	var off, away []string
	for _, e := range sh.colonists() {
		l := components.LifeOf(e)
		if l == nil || l.Job != jobGunner || e == sh.gunCalled {
			continue
		}
		if lives.PhaseAt(colonistName(e), l, lives.HourNow()) != lives.PhaseWork {
			off = append(off, colonistName(e))
			continue
		}
		away = append(away, colonistName(e))
	}
	switch {
	case sh.firing() && sh.rec.DriveDown():
		return "Nobody is called while there is no power." // DRAFT
	case sh.firing() && sh.gunsDry:
		return "Nobody is called while there are no munitions." // DRAFT
	case len(sh.gunShares()) > 0:
		return "The guns are manned." // DRAFT
	case sh.gunCalled != nil:
		return fmt.Sprintf("%s is called to the guns.", colonistName(sh.gunCalled)) // DRAFT
	case sh.firing() && !workerai.AtWorkAs(sh.level(), sh.name(), jobGunner):
		return "Nobody awake aboard can come to the guns." // DRAFT
	case len(away) > 0 && !sh.firing():
		return fmt.Sprintf("%s goes to the guns when they are to fire.", away[0]) // DRAFT
	case len(away) > 0:
		return fmt.Sprintf("%s is on the way to the guns.", away[0]) // DRAFT
	case len(off) > 0:
		return fmt.Sprintf("%s is off shift. The order to fire calls somebody.", off[0]) // DRAFT
	}
	return "No Gunner aboard. The order to fire calls somebody." // DRAFT
}
