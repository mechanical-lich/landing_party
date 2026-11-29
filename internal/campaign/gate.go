package campaign

import (
	"fmt"
	"math"
	"math/rand"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// The gate network (docs/brainstorm/gate_network_plan.md; before it,
// pregenerated_galaxy_plan.md step 4). A galaxy has several gates (3 / 5 / 7
// by size, data). Each is a site in space beside its own controls world;
// its controls sit deep in a guarded vault on that world (a structure
// fixture, GateVault, so no lore budget can drop it). Repairing the
// controls, an ordinary repair order, sets the level flag GateFlag; the
// world manager then lights that gate for everyone, for good
// (SwitchGateOn). Lighting any gate shows where every other gate is. A
// ship at a lit gate can jump to any other lit gate for a small flat fuel
// cost and no days (GateJump); rival ships route through lit gates too
// (shipRoute, faction_ship.go). Rivals never light one.

const (
	// GateControlsKind is the fixture kind of the controls vault.
	GateControlsKind = "gate_controls"
	// GateVaultStructure is the structure script that builds it.
	GateVaultStructure = "gate_vault"
	// GateVaultW, GateVaultH is the vault's footprint.
	GateVaultW, GateVaultH = 27, 23
	// GateFlag is the level flag the controls set when repaired; GateFlagBy
	// names the settlement that repaired them.
	GateFlag   = "gate:on"
	GateFlagBy = "gate:on:by"
	// GateControlsDormant is the controls' blueprint before the repair.
	GateControlsDormant = "gate_controls_dormant"
	// GateByPlayer is Gate.OnBy when the player's people lit it.
	GateByPlayer = "player"
	// BuildersFaction is the faction of the builders' keeper (the vault
	// guardian made by whoever made the gates; data/blueprints/entities/
	// builders.json). A vault's other guards leave it alone.
	BuildersFaction = "builders"
)

// Gate is one gate of the galaxy: its location (a site in space), the
// world holding its controls, what guards its vault and which fragment of
// the builders it holds, and whether, by whom and when it was lit.
type Gate struct {
	ID         string `json:"id"`
	ControlsID string `json:"controls_id"`
	// Guardians is the guardian set (galaxy.gates.guardian_sets) its vault
	// rolls its guards from; Fragment the index of its datapad's text in
	// galaxy.gates.fragments_draft.
	Guardians string `json:"guardians,omitempty"`
	Fragment  int    `json:"fragment"`
	// On: lit, for everyone, for good, by OnBy (a faction key, or "player")
	// on OnDay.
	On    bool             `json:"on,omitempty"`
	OnBy  string           `json:"on_by,omitempty"`
	OnDay history.StarDate `json:"on_day,omitempty"`
}

// GateConfig is the gate network's tuning and content (data/generation.json,
// galaxy.gates).
type GateConfig struct {
	// JumpFuel and JumpDays are what a jump between two lit gates costs,
	// whatever the distance.
	JumpFuel int `json:"jump_fuel"`
	JumpDays int `json:"jump_days"`
	// NamesDraft are the gates' names, dealt out per galaxy.
	NamesDraft []string `json:"names_draft"`
	// GuardianSets are the vaults' guards, one set per vault, dealt out per
	// galaxy so the first len(GuardianSets) vaults all differ.
	GuardianSets []GuardianSet `json:"guardian_sets"`
	// Keeper is the builders' guardian: it stands by the controls in every
	// vault, beside its set (KeeperNameDraft names it).
	Keeper          string `json:"keeper"`
	KeeperNameDraft string `json:"keeper_name_draft"`
	// FragmentsDraft are the vaults' datapads, one per gate: placeholders
	// for the owner to write.
	FragmentsDraft []string `json:"fragments_draft"`
	// ControlsArchetypes are the archetypes an extra gate's controls world
	// may have been rolled (worlds with ground to dig a vault into); empty,
	// the start archetypes.
	ControlsArchetypes []string `json:"controls_archetypes"`
}

// GuardianSet is one vault's guards: a heavy in the far room and guards in
// the rooms between, from an existing set of creatures.
type GuardianSet struct {
	ID             string `json:"id"`
	Heavy          string `json:"heavy"`
	Guard          string `json:"guard"`
	HeavyNameDraft string `json:"heavy_name_draft"`
	GuardNameDraft string `json:"guard_name_draft"`
}

// GateCfg is the gate network's configuration.
func GateCfg() GateConfig { return genConfig().Galaxy.Gates }

// GuardianSetByID is the guardian set id, or nil.
func GuardianSetByID(id string) *GuardianSet {
	cfg := genConfig().Galaxy.Gates
	for i := range cfg.GuardianSets {
		if cfg.GuardianSets[i].ID == id {
			return &cfg.GuardianSets[i]
		}
	}
	return nil
}

// GateFragment is gate g's datapad text ("" when there is none).
func GateFragment(g *Gate) string {
	fr := genConfig().Galaxy.Gates.FragmentsDraft
	if g == nil || len(fr) == 0 {
		return ""
	}
	return fr[((g.Fragment%len(fr))+len(fr))%len(fr)]
}

// Gates is every gate of the galaxy, in order (nil without a galaxy).
func (c *Campaign) Gates() []*Gate {
	if c == nil || c.Galaxy == nil {
		return nil
	}
	out := make([]*Gate, len(c.Galaxy.Gates))
	for i := range c.Galaxy.Gates {
		out[i] = &c.Galaxy.Gates[i]
	}
	return out
}

// GateAt is the gate whose location is locID, or nil.
func (c *Campaign) GateAt(locID string) *Gate {
	for _, g := range c.Gates() {
		if g.ID == locID {
			return g
		}
	}
	return nil
}

// GateByControls is the gate whose controls are on the world locID, or nil.
func (c *Campaign) GateByControls(locID string) *Gate {
	for _, g := range c.Gates() {
		if g.ControlsID == locID {
			return g
		}
	}
	return nil
}

// GateLocationOf is gate g's location, or nil.
func (c *Campaign) GateLocationOf(g *Gate) *Location {
	if c == nil || g == nil {
		return nil
	}
	return c.Locations[g.ID]
}

// ControlsOf is the world holding gate g's controls, or nil.
func (c *Campaign) ControlsOf(g *Gate) *Location {
	if c == nil || g == nil {
		return nil
	}
	return c.Locations[g.ControlsID]
}

// LitGates is every lit gate, in order.
func (c *Campaign) LitGates() []*Gate {
	var out []*Gate
	for _, g := range c.Gates() {
		if g.On {
			out = append(out, g)
		}
	}
	return out
}

// AnyGateOn reports whether any gate is lit.
func (c *Campaign) AnyGateOn() bool { return len(c.LitGates()) > 0 }

// GateLit reports whether locID is a lit gate.
func (c *Campaign) GateLit(locID string) bool {
	g := c.GateAt(locID)
	return g != nil && g.On
}

// GateJump reports whether travel from the ship's location to toID is a
// jump through the gates: the ship is at a lit gate and toID is another.
func (c *Campaign) GateJump(toID string) bool {
	return c != nil && toID != c.CurrentLocationID && c.GateLit(c.CurrentLocationID) && c.GateLit(toID)
}

// TravelDays is how many days the jump from the ship's location to toID
// takes: a gate jump's jump_days, else in proportion to its fuel.
func (c *Campaign) TravelDays(toID string) int {
	if c.GateJump(toID) {
		return max(GateCfg().JumpDays, 0)
	}
	return JumpDays(c.FuelCost(toID))
}

// gateJumpFuel is a gate jump's fuel.
func gateJumpFuel() int { return max(GateCfg().JumpFuel, 0) }

// SwitchGateOn lights gate g, for good, by (a faction key, or
// GateByPlayer). It reports how many other gates lighting it showed on the
// Star Map, and whether it was news. The gate and its controls world
// become identified, every other gate is seen (the ring answers the rest of
// the network), a Legends line naming the gate records it (beside the
// controls world's history), and when anyone but the player did it an alert
// waits in News.
func (c *Campaign) SwitchGateOn(g *Gate, by string) (revealed int, ok bool) {
	if c == nil || g == nil || g.On {
		return 0, false
	}
	g.On, g.OnBy, g.OnDay = true, by, c.StarDate
	gate, ctl := c.GateLocationOf(g), c.ControlsOf(g)
	c.Identify(gate)
	c.Identify(ctl)
	for _, o := range c.Gates() {
		if o != g && c.See(c.GateLocationOf(o)) {
			revealed++
		}
	}
	c.refreshGateSummaries()
	who := c.gateWho(by)
	name := "the gate" // DRAFT
	if gate != nil {
		name = gate.Name
	}
	c.RecordLive("gate_switched_on", ctl, map[string]string{"who": who, "gate": name})
	if by != GateByPlayer {
		c.News = append(c.News, name+" is lit. "+capitalize(who)+" lit it.") // DRAFT
	}
	return revealed, true
}

// refreshGateSummaries rewrites every identified gate's summary (a lit
// gate's depends on how many others are lit).
func (c *Campaign) refreshGateSummaries() {
	for _, g := range c.Gates() {
		if loc := c.GateLocationOf(g); loc != nil && loc.Identified {
			loc.Summary = c.GateSummaryOf(g)
		}
	}
}

// gateUnknownSummary is a gate's summary before it is identified.
const gateUnknownSummary = "A ring of old machinery the size of a moon, adrift and dark. Whatever lights it is not here." // DRAFT

// gateWho names whoever lit a gate, for lore text.
func (c *Campaign) gateWho(by string) string {
	if by == GateByPlayer || by == "" {
		return "the " + c.ColonyDisplayName() + " colonists" // DRAFT
	}
	if d := LoadFactionData().Doctrine(c.DoctrineOf(by)); d != nil {
		return "the " + d.MorphAt(nil).Name + c.FactionSuffix(by) // DRAFT
	}
	return by
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'a' && b[0] <= 'z' {
		b[0] -= 'a' - 'A'
	}
	return string(b)
}

// GateSummaryOf is gate g's line for the Star Map once identified: dark,
// with its controls on the world beside it, or lit, with how many other
// lit gates it reaches.
func (c *Campaign) GateSummaryOf(g *Gate) string {
	if g == nil {
		return ""
	}
	if g.On {
		n := len(c.LitGates()) - 1
		if n <= 0 {
			return "The ring is lit. No other gate is lit for it to reach yet; light another and a ship here can cross to it." // DRAFT
		}
		return fmt.Sprintf("The ring is lit. A ship beside it can cross to any other lit gate (%d) at once, for a little fuel.", n) // DRAFT
	}
	name := "a world beside it"
	if ctl := c.ControlsOf(g); ctl != nil {
		name = ctl.Name
	}
	return "A ring of old machinery the size of a moon, adrift and dark. Its controls are on " + name + ", in a vault deep under the surface." // DRAFT
}

// placeExtraGates adds the galaxy's gates after the first (sz.Gates in
// all), from a stream of their own. Each one's controls world is a system
// already rolled one of controls_archetypes (a world with ground for its
// vault) and already quiet, outside every safe start, in the landfalls'
// cluster, as far from the controls worlds chosen so far as the galaxy
// allows (rolled among those within controlsSpread of the farthest). With
// no quiet one left it takes a hazard, then (never seen in the tests) a
// threat.
// Its gate sits a short hop away, outside every safe start. Nothing else
// changes: every system's archetype, history and quests stay as they were.
func (c *Campaign) placeExtraGates(locs []*Location, arch []locArchetype, gc GalaxyConfig, sz GalaxySize, safeR float64, isLandfall map[int]bool) {
	want := max(sz.Gates, 1) - len(c.Galaxy.Gates)
	if want <= 0 || len(locs) == 0 {
		return
	}
	rng := rand.New(rand.NewSource(galaxySeed(c.Seed)*69621 + 7))
	allowed := map[string]bool{}
	for _, a := range gc.Gates.ControlsArchetypes {
		allowed[a] = true
	}
	vaultOK := func(a locArchetype) bool {
		if len(allowed) == 0 {
			return a.StartOK
		}
		return allowed[a.ID]
	}
	pts := make([][2]float64, len(locs))
	for i, l := range locs {
		pts[i] = [2]float64{l.X, l.Y}
	}
	linked := linkedToLandfalls(pts, c.Galaxy.Landfalls, controlsLinkReach)
	used := map[string]bool{}
	for _, g := range c.Galaxy.Gates {
		used[g.ControlsID] = true
	}
	tiers := make([]string, len(locs))
	for i, l := range locs {
		tiers[i] = c.LocationTier(l)
	}
	ok := []func(i int) bool{
		func(i int) bool { return tiers[i] == history.TierQuiet },
		func(i int) bool { return tiers[i] != history.TierThreat },
		func(i int) bool { return true },
	}
	for n := 0; n < want; n++ {
		var pick = -1
		for _, pass := range ok {
			var cand []int
			var dist []float64
			best := -1.0
			for i, l := range locs {
				if used[l.ID] || isLandfall[i] || !linked[i] || !vaultOK(arch[i]) || !pass(i) || c.nearLandfall(l.X, l.Y, safeR+1) {
					continue
				}
				d := math.Inf(1)
				for _, g := range c.Galaxy.Gates {
					if ctl := c.Locations[g.ControlsID]; ctl != nil {
						d = math.Min(d, math.Hypot(l.X-ctl.X, l.Y-ctl.Y))
					}
				}
				cand, dist = append(cand, i), append(dist, d)
				best = math.Max(best, d)
			}
			var far []int
			for k, i := range cand {
				if dist[k] >= best*controlsSpread {
					far = append(far, i)
				}
			}
			if len(far) > 0 {
				pick = far[rng.Intn(len(far))]
				break
			}
		}
		if pick < 0 {
			return // no world left to hold a vault: fewer gates
		}
		ctl := locs[pick]
		used[ctl.ID] = true
		id := fmt.Sprintf("gate_%d", len(c.Galaxy.Gates)+1)
		gate := c.placeGate(rng, ctl, gc, sz.MinSeparation, safeR, id, c.Seed+9973+int64(len(c.Galaxy.Gates))*7919)
		c.Galaxy.Gates = append(c.Galaxy.Gates, Gate{ID: gate.ID, ControlsID: ctl.ID})
		ctl.AddFixture(QuestFixture{Kind: GateControlsKind, Structure: GateVaultStructure, StructW: GateVaultW, StructH: GateVaultH})
	}
}

// assignGateDetails deals the gates their names, guardian sets and
// fragments from a stream of their own: names and fragments shuffled, the
// guardian sets shuffled and dealt round, so the first len(sets) vaults all
// fight differently.
func (c *Campaign) assignGateDetails(gc GalaxyConfig) {
	cfg := gc.Gates
	rng := rand.New(rand.NewSource(galaxySeed(c.Seed)*40503 + 11))
	names := append([]string(nil), cfg.NamesDraft...)
	rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	sets := make([]string, len(cfg.GuardianSets))
	for i, s := range cfg.GuardianSets {
		sets[i] = s.ID
	}
	rng.Shuffle(len(sets), func(i, j int) { sets[i], sets[j] = sets[j], sets[i] })
	frags := rng.Perm(max(len(cfg.FragmentsDraft), 1))
	for i := range c.Galaxy.Gates {
		g := &c.Galaxy.Gates[i]
		if loc := c.Locations[g.ID]; loc != nil && len(names) > 0 {
			loc.Name = names[i%len(names)]
			if i >= len(names) {
				loc.Name = fmt.Sprintf("%s %d", names[i%len(names)], i/len(names)+1) // DRAFT
			}
		}
		if len(sets) > 0 {
			g.Guardians = sets[i%len(sets)]
		}
		g.Fragment = frags[i%len(frags)]
	}
}

// sortGatesByDistance orders gs by distance from (x, y), nearest first.
func (c *Campaign) sortGatesByDistance(gs []*Gate, x, y float64) {
	sort.SliceStable(gs, func(i, j int) bool {
		a, b := c.GateLocationOf(gs[i]), c.GateLocationOf(gs[j])
		return math.Hypot(a.X-x, a.Y-y) < math.Hypot(b.X-x, b.Y-y)
	})
}
