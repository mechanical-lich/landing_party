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

// The gates on a level (gate_network_plan.md; campaign/gate.go): each
// controls world's vault holds its gate's dormant controls, repaired by an
// ordinary repair order (click them with orders on). The repair sets the
// level flag campaign.GateFlag; checkGate turns that into that gate lit, by
// whoever's settlement repaired it. No rival orders the repair (rivals do
// not light gates), so in play that is the player.

// checkGate lights a gate once its loaded controls world's level carries
// the flag (every frame: one map lookup per dark gate whose world is
// loaded).
func (wm *WorldManager) checkGate() {
	c := wm.Campaign
	if c == nil {
		return
	}
	for _, g := range c.Gates() {
		if g.On {
			continue
		}
		ctl := c.ControlsOf(g)
		if ctl == nil {
			continue
		}
		ms := wm.loaded[ctl.ID]
		if ms == nil || ms.level == nil || ms.level.Flags[campaign.GateFlag] == nil {
			continue
		}
		by := gateRepairer(c, ctl, ms.level.Flags[campaign.GateFlagBy])
		revealed, ok := c.SwitchGateOn(g, by)
		if !ok {
			continue
		}
		if by == campaign.GateByPlayer {
			audio.PlayGlobal("notify")
			name := c.GateLocationOf(g).Name
			msg := fmt.Sprintf("The controls are on: %s, beside %s, is lit.", name, ctl.Name) // DRAFT
			if revealed > 0 {
				msg += fmt.Sprintf(" The ring answers: %s show on the Star Map.", countWord(revealed, "other gate", "other gates")) // DRAFT
			}
			if n := len(c.LitGates()) - 1; n > 0 {
				msg += fmt.Sprintf(" From here the ship can jump to %s.", countWord(n, "lit gate", "lit gates")) // DRAFT
			}
			message.PostMessage("Mission", msg)
		}
		wm.postNews()
	}
}

// gateVaultParams are the gate_vault script's params for the controls
// world loc: its gate's guardian set (heavy, guard and their names), the
// builders' keeper, the factions the guards leave alone (so the set and
// the keeper never fight), and the gate's fragment for the datapad.
// Without a gate or a set, none (the script's mutants).
func gateVaultParams(c *campaign.Campaign, loc *campaign.Location) map[string]any {
	g := c.GateByControls(loc.ID)
	if g == nil {
		return nil
	}
	cfg := campaign.GateCfg()
	p := map[string]any{"clue": campaign.GateFragment(g)}
	if set := campaign.GuardianSetByID(g.Guardians); set != nil {
		p["heavy"], p["guard"] = set.Heavy, set.Guard
		p["heavy_name"], p["guard_name"] = set.HeavyNameDraft, set.GuardNameDraft
	}
	if cfg.Keeper != "" {
		p["keeper"], p["keeper_name"] = cfg.Keeper, cfg.KeeperNameDraft
		p["guard_ignores"] = "wildlife," + campaign.BuildersFaction
	}
	return p
}

// countWord is n with the word for one or for many: "1 lit gate", "3 lit
// gates".
func countWord(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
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

// postNews posts the campaign's waiting alerts (a gate lit by anyone but
// the player).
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
