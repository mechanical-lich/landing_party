package game

import (
	"fmt"
	"math"

	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// The gate on a level (pregenerated_galaxy_plan.md step 4; campaign/gate.go):
// the controls world's vault holds the dormant gate controls, repaired by an
// ordinary repair order (click it with orders on). The repair sets the level
// flag campaign.GateFlag; checkGate turns that into the campaign's gate
// switched on, by whoever's settlement repaired it. No rival orders the
// repair any more (its seek-the-gate objective went with the exit ending),
// so in play that is the player.

// checkGate switches the gate on once the loaded controls world's level
// carries the flag (every frame: one map lookup while it is off).
func (wm *WorldManager) checkGate() {
	c := wm.Campaign
	if c == nil || c.GateIsOn() {
		return
	}
	ctl := c.ControlsLocation()
	if ctl == nil {
		return
	}
	ms := wm.loaded[ctl.ID]
	if ms == nil || ms.level == nil || ms.level.Flags[campaign.GateFlag] == nil {
		return
	}
	by := gateRepairer(c, ctl, ms.level.Flags[campaign.GateFlagBy])
	if !c.SwitchGateOn(by) {
		return
	}
	if by == campaign.GateByPlayer {
		audio.PlayGlobal("notify")
		message.PostMessage("Mission", fmt.Sprintf("The gate's controls are on. The gate beside %s is lit, and leads nowhere the ship can follow yet.", ctl.Name)) // DRAFT
	}
	wm.postNews()
}

// gateRepairer is the faction whose settlement named by repaired the
// controls on loc: the player's settlement, else a faction settlement there.
func gateRepairer(c *campaign.Campaign, loc *campaign.Location, by any) string {
	name, _ := by.(string)
	ps, _ := settlementPresences(c, loc)
	for _, p := range ps {
		if factionSettlementName(p, loc.ID) == name {
			return p.Faction
		}
	}
	return campaign.GateByPlayer
}

// postNews posts the campaign's waiting alerts (the gate switched on by
// anyone but the player).
func (wm *WorldManager) postNews() {
	c := wm.Campaign
	if c == nil || len(c.News) == 0 {
		return
	}
	for _, n := range c.News {
		message.PostMessage("Alert", n)
	}
	audio.PlayGlobal("notify")
	c.News = nil
}

// gateControls is the dormant gate controls on lvl, or nil.
func gateControls(lvl *world.Level) *ecs.Entity {
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e != nil && e.Blueprint == campaign.GateControlsDormant && e.HasComponent(components.Repairable) {
				return e
			}
		}
	}
	return nil
}

// vaultSite is where the gate's vault goes on lvl: a footprint of w x h,
// inside the map, centred some 16 to 62 tiles from the landing (ax, ay, az), on ground the
// landing can walk to on its own level (trees aside; 80% of the footprint
// and its centre), so the vault's door is
// always a walk away. h picks the order candidates are tried in. ok is false
// when no candidate qualifies (the caller falls back to a fixed offset).
func vaultSite(lvl *world.Level, ax, ay, az, w, hgt, h int) (x, y int, ok bool) {
	const span = 80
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
	fits := func(cx, cy int) bool {
		in, all := 0, 0
		for yy := cy - hgt/2; yy < cy-hgt/2+hgt; yy++ {
			for xx := cx - w/2; xx < cx-w/2+w; xx++ {
				all++
				if reach[[2]int{xx, yy}] {
					in++
				}
			}
		}
		return in*100 >= all*80 && reach[[2]int{cx, cy}] &&
			lvl.InBounds(cx-w/2, cy-hgt/2, az) && lvl.InBounds(cx-w/2+w-1, cy-hgt/2+hgt-1, az)
	}
	radii := []int{38, 30, 46, 22, 54, 16, 62}
	for _, r := range radii {
		for i := 0; i < 16; i++ {
			a := float64((i+h)%16) * math.Pi / 8
			cx, cy := ax+int(math.Round(math.Cos(a)*float64(r))), ay+int(math.Round(math.Sin(a)*float64(r)))
			if fits(cx, cy) {
				return cx, cy, true
			}
		}
	}
	return 0, 0, false
}
