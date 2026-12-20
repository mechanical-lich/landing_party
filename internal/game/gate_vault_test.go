package game

import (
	"fmt"
	"github.com/mechanical-lich/mlge/task"
	"os"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// vaultCheck builds the controls world of gate gi of a galaxy of shape and
// size from seed and reports what a party meets there: the dormant controls
// (nil: missing), how far under the surface they are, whether a walk
// reaches them from the landing, the guards within 16 tiles of them (the
// keeper and the gate's guardian set, by blueprint), and the vault's
// datapad text ("" when none).
func vaultCheck(t *testing.T, seed int64, size, shape string, gi int) (controls *ecs.Entity, depth int, reached, fromLanding bool, guards []string, pad string) {
	t.Helper()
	ownSaves(t)
	c, wm, err := newExpeditionOpts("Vault", seed, false, campaign.GenOptions{Size: size, Shape: shape})
	if err != nil {
		t.Fatal(err)
	}
	if gi >= len(c.Gates()) {
		t.Fatalf("seed %d %s/%s: no gate %d", seed, size, shape, gi)
	}
	g := c.Gates()[gi]
	ctl := c.ControlsOf(g)
	want := map[string]bool{campaign.GateCfg().Keeper: true}
	if set := campaign.GuardianSetByID(g.Guardians); set != nil {
		want[set.Heavy], want[set.Guard] = true, true
	}
	ms, err := wm.buildParked(ctl.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ms.teardown)
	lvl := ms.level
	controls = gateControls(lvl)
	if controls == nil {
		return nil, 0, false, false, nil, ""
	}
	pc := controls.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	cx, cy, cz := pc.GetX(), pc.GetY(), pc.GetZ()
	depth = lvl.SurfaceZ - cz
	// The vault's surface stair: the stairs_down highest up near the controls.
	ex, ey, ez := -1, -1, -1
	for z := lvl.Depth - 1; z > cz && ex < 0; z-- {
		for y := cy - 30; y <= cy+30 && ex < 0; y++ {
			for x := cx - 30; x <= cx+30; x++ {
				if ti := lvl.GetTileAt(x, y, z); ti != nil {
					if tt := ti.(*world.Tile); !tt.Middle.IsEmpty() && world.TileDefinitions[tt.Middle.Type].StairsDown {
						ex, ey, ez = x, y, z
						break
					}
				}
			}
		}
	}
	if ex >= 0 {
		reached = walkReaches(lvl, ex, ey, ez, cx, cy, cz)
		ax, ay, az := findStartingPlaza(lvl, lvl.SurfaceZ, 5)
		fromLanding = walkReaches(lvl, ax, ay, az, ex, ey, ez)
	}
	for _, e := range lvl.Entities {
		if e == nil || !e.HasComponent(rlcomponents.Position) || !e.HasComponent(rlcomponents.Health) {
			continue
		}
		p := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if p.GetZ() == cz && abs(p.GetX()-cx) <= campaign.GateVaultW && abs(p.GetY()-cy) <= campaign.GateVaultW && want[e.Blueprint] {
			guards = append(guards, e.Blueprint)
		}
	}
	for _, e := range lvl.Entities {
		if e == nil || !e.HasComponent(components.Datapad) || !e.HasComponent(rlcomponents.Position) {
			continue
		}
		if p := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent); p.GetZ() == cz && abs(p.GetX()-cx) <= 16 && abs(p.GetY()-cy) <= 16 {
			pad = e.GetComponent(components.Datapad).(*components.DatapadComponent).Text
		}
	}
	return controls, depth, reached, fromLanding, guards, pad
}

// The controls world's vault is completable: on every shape and size the
// dormant controls stand under the surface, a walk reaches them from the
// vault's entrance, and guards stand by them; and the entrance is a walk
// from the landing on at least 95% of sites (the rest land on a plateau too
// small for anything without stairs dug or built). Seeds 1-3 by default; LP_GATE_SWEEP=1
// runs seeds 1-20 (plan step 4: a blocked controls ruin makes the galaxy
// unwinnable).
func TestGateVaultCompletable(t *testing.T) {
	loadTutorialData(t)
	isolateSettlements(t)
	seeds := 3
	if os.Getenv("LP_GATE_SWEEP") != "" {
		seeds = 20
	}
	shapes := []string{"spiral", "barred_spiral", "elliptical", "lenticular", "ring", "irregular"}
	sizes := []string{"small", "medium", "large"}
	if testing.Short() {
		shapes, sizes, seeds = shapes[:1], sizes[:1], 1
	}
	depths := map[int]int{}
	guardCount := map[int]int{}
	walks, all := 0, 0
	for _, sh := range shapes {
		for _, sz := range sizes {
			for seed := int64(1); seed <= int64(seeds); seed++ {
				ctl, depth, reached, fromLanding, guards, pad := vaultCheck(t, seed, sz, sh, 0)
				where := fmt.Sprintf("%s/%s seed %d", sh, sz, seed)
				if ctl == nil {
					t.Errorf("%s: no gate controls on the controls world", where)
					continue
				}
				if depth < 2 || !reached || len(guards) < 4 || pad == "" {
					t.Errorf("%s: controls %d under the surface, reached %v, guards %v, datapad %q", where, depth, reached, guards, pad)
				}
				depths[depth]++
				guardCount[len(guards)]++
				all++
				if fromLanding {
					walks++
				} else {
					t.Logf("%s: the vault's entrance is no walk from the landing", where)
				}
			}
		}
	}
	t.Logf("depths %v, guards beside the controls %v, entrance a walk from the landing on %d of %d", depths, guardCount, walks, all)
	if walks*100 < all*95 {
		t.Errorf("the vault's entrance is a walk from the landing on only %d of %d sites", walks, all)
	}
}

// Every gate's vault, not only the first: on a large galaxy (seven gates,
// so every guardian set) each controls world holds its controls under the
// surface, reached from the vault's entrance, guarded by the keeper, its
// set's heavy and two guards, with the gate's fragment on a datapad; the
// first five vaults' sets all differ.
func TestEveryGateVaultCompletable(t *testing.T) {
	loadTutorialData(t)
	isolateSettlements(t)
	shapes := []string{"spiral", "ring"}
	if testing.Short() {
		shapes = shapes[:1]
	}
	for _, sh := range shapes {
		c, err := campaign.GenerateCampaignOpts("Vaults", 2, campaign.GenOptions{Size: "large", Shape: sh})
		if err != nil {
			t.Fatal(err)
		}
		sets := map[string]int{}
		for gi, g := range c.Gates() {
			sets[g.Guardians]++
			ctl, depth, reached, _, guards, pad := vaultCheck(t, 2, "large", sh, gi)
			where := fmt.Sprintf("%s gate %d (%s, %s)", sh, gi+1, g.ID, g.Guardians)
			if ctl == nil || depth < 2 || !reached {
				t.Errorf("%s: controls %v, %d under the surface, reached %v", where, ctl != nil, depth, reached)
				continue
			}
			keeper := 0
			for _, bp := range guards {
				if bp == campaign.GateCfg().Keeper {
					keeper++
				}
			}
			if keeper != 1 || len(guards) != 4 || pad != campaign.GateFragment(g) || pad == "" {
				t.Errorf("%s: guards %v, datapad %q", where, guards, pad)
			}
			t.Logf("%s: guards %v", where, guards)
		}
		if len(sets) < 5 {
			t.Errorf("%s: guardian sets %v, want all five", sh, sets)
		}
	}
}

// walkReaches floods the level's standable tiles from (x, y, z), down and up
// paired stairs (entities do not block: a party fights through creatures and chops
// trees), and reports whether a tile beside (tx, ty, tz) is reached.
func walkReaches(lvl *world.Level, x, y, z, tx, ty, tz int) bool {
	type p3 struct{ x, y, z int }
	stand := func(q p3) bool {
		ti := lvl.GetTileAt(q.x, q.y, q.z)
		if ti == nil {
			return false
		}
		t := ti.(*world.Tile)
		if !t.Middle.IsEmpty() {
			def := world.TileDefinitions[t.Middle.Type]
			if def.StairsUp || def.StairsDown {
				return true
			}
			if def.Solid {
				return false
			}
		}
		return !t.Floor.IsEmpty()
	}
	stairs := func(q p3) (up, down bool) {
		t := lvl.GetTileAt(q.x, q.y, q.z).(*world.Tile)
		if t.Middle.IsEmpty() {
			return false, false
		}
		def := world.TileDefinitions[t.Middle.Type]
		return def.StairsUp, def.StairsDown
	}
	seen := map[p3]bool{{x, y, z}: true}
	queue := []p3{{x, y, z}}
	for len(queue) > 0 {
		q := queue[0]
		queue = queue[1:]
		if q.z == tz && abs(q.x-tx) <= 1 && abs(q.y-ty) <= 1 {
			return true
		}
		next := []p3{{q.x + 1, q.y, q.z}, {q.x - 1, q.y, q.z}, {q.x, q.y + 1, q.z}, {q.x, q.y - 1, q.z}}
		// The game's rule: a level changes only from a down stair onto an up
		// stair below it, or the other way.
		if up, down := stairs(q); up || down {
			if b := (p3{q.x, q.y, q.z - 1}); down && lvl.InBounds(b.x, b.y, b.z) {
				if bu, _ := stairs(b); bu {
					next = append(next, b)
				}
			}
			if a := (p3{q.x, q.y, q.z + 1}); up && lvl.InBounds(a.x, a.y, a.z) {
				if _, ad := stairs(a); ad {
					next = append(next, a)
				}
			}
		}
		for _, n := range next {
			if seen[n] || !lvl.InBounds(n.x, n.y, n.z) || !stand(n) {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}
	return false
}

// A landing party switches the gate on live: four colonists at the bottom of
// the vault, an ordinary repair order on the dormant controls is worked, the
// level flag is set and the campaign's gate comes on, by the player, for
// everyone; the controls are replaced by the lit machine and the gate is
// identified. (The guards' fight is the gate vmtest's: creature AI scripts
// are read from the repo root, which these tests do not run in.)
func TestGateSwitchedOnLive(t *testing.T) {
	loadTutorialData(t)
	isolateSettlements(t)
	useContentTables(t)
	useRealCosts(t)
	ownSaves(t)
	c, wm, err := newExpedition("GateLive", 3, false)
	if err != nil {
		t.Fatal(err)
	}
	g := c.Gates()[0]
	ctl := c.ControlsOf(g)
	if err := wm.Travel(ctl.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		if err := wm.BeamDown(soleShip(wm).colonists()[0]); err != nil {
			t.Fatal(err)
		}
	}
	ms, err := wm.EnterCurrent()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(ms.teardown)
	e := gateControls(ms.level)
	if e == nil {
		t.Fatal("no gate controls on the controls world")
	}
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	// The party at the bottom of the vault, beside the controls (the walk
	// down is TestGateVaultCompletable's).
	crew := colonyWorkers(ms)
	for i, w := range crew {
		x, y, z := freeLandingTile(ms.level, pc.GetX()-1-i%2, pc.GetY()+1+i/2, pc.GetZ())
		w.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent).SetPosition(x, y, z)
	}
	ms.addRepairTask(e)
	// A worker who cannot reach the controls past the others stops the order
	// for task.StopDelay of wall time, longer than this test runs; the game
	// counts it on its own clock. Retry at once here.
	prevDelay := task.StopDelay
	task.StopDelay = 0
	t.Cleanup(func() { task.StopDelay = prevDelay })
	on := -1
	stepLevel(ms, 9000, func(tick int) {
		if on < 0 && g.On {
			on = tick
		}
	})
	alive := len(colonyWorkers(ms))
	t.Logf("gate on at tick %d; colonists alive %d of %d", on, alive, len(crew))
	if on < 0 || !g.On || g.OnBy != campaign.GateByPlayer {
		t.Fatalf("the gate did not come on (by %q)", g.OnBy)
	}
	if gateControls(ms.level) != nil {
		t.Error("the dormant controls are still there")
	}
	if !c.GateLocationOf(g).Identified || alive == 0 {
		t.Errorf("gate identified %v, colonists alive %d", c.GateLocationOf(g).Identified, alive)
	}
	for _, o := range c.Gates()[1:] {
		if l := c.GateLocationOf(o); !c.IsSeen(l) || l.Identified || o.On {
			t.Errorf("%s after the first is lit: seen %v identified %v lit %v", o.ID, c.IsSeen(l), l.Identified, o.On)
		}
	}
}
