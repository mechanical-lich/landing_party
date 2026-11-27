package campaign

// The gate (pregenerated_galaxy_plan.md, plan step 4; reframed by
// simulation_direction.md step 1). The gate is a site in space beside the
// controls world; its controls sit deep in a guarded vault on that world (a
// structure fixture, GateVault, so no lore budget can drop it). Repairing
// the controls, an ordinary repair order, sets the level flag GateFlag; the
// world manager then switches the gate on for everyone, for good
// (SwitchGateOn). A lit gate does nothing yet: it once led out of the
// galaxy, and the run's win and a rival colony's seek-and-leave went with
// that. The gate network (direction step 7) is what will give it a use.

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
	// GateByPlayer is GateOnBy when the player's people switched it on.
	GateByPlayer = "player"
)

// ControlsLocation is the world holding the gate's controls, or nil.
func (c *Campaign) ControlsLocation() *Location {
	if c == nil || c.Galaxy == nil {
		return nil
	}
	return c.Locations[c.Galaxy.ControlsID]
}

// GateIsOn reports whether the gate has been switched on.
func (c *Campaign) GateIsOn() bool { return c != nil && c.Galaxy != nil && c.Galaxy.GateOn }

// SwitchGateOn switches the gate on, for good, by (a faction key, or
// GateByPlayer). It reports whether that was news. The gate and its
// controls world become identified, a Legends line records it (beside the
// controls world's history), and when anyone but the player did it an alert
// waits in News.
func (c *Campaign) SwitchGateOn(by string) bool {
	if c == nil || c.Galaxy == nil || c.Galaxy.GateOn {
		return false
	}
	g := c.Galaxy
	g.GateOn, g.GateOnBy, g.GateOnDay = true, by, c.StarDate
	gate, ctl := c.GateLocation(), c.ControlsLocation()
	c.Identify(gate)
	c.Identify(ctl)
	if gate != nil {
		gate.Summary = gateOnSummary
	}
	who := c.gateWho(by)
	c.RecordLive("gate_switched_on", ctl, map[string]string{"who": who})
	if by != GateByPlayer {
		c.News = append(c.News, "The gate is on. "+capitalize(who)+" switched it on.") // DRAFT
	}
	return true
}

// gateOnSummary is the gate's summary once it is on: lit, and for now
// leading nowhere (the gate network is a later step).
const gateOnSummary = "The ring is lit, and leads nowhere the ship can follow yet." // DRAFT

// gateWho names whoever switched the gate on, for lore text.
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

// GateSummary is the gate's line for the Star Map once identified: dark,
// with its controls on the world beside it, or lit.
func (c *Campaign) GateSummary() string {
	if c.GateIsOn() {
		return gateOnSummary
	}
	name := "a world beside it"
	if ctl := c.ControlsLocation(); ctl != nil {
		name = ctl.Name
	}
	return "A ring of old machinery the size of a moon, adrift and dark. Its controls are on " + name + ", in a vault deep under the surface." // DRAFT
}
