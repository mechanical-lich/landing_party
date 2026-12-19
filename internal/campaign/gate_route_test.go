package campaign

import (
	"fmt"
	"math"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/history"
)

// With fewer than two lit gates a ship's route is the straight line, to the
// float, from every system to every other: the off-screen simulation is
// unchanged until the network has two ends.
func TestShipRouteStraightWithoutTwoLitGates(t *testing.T) {
	useRepoData(t)
	c := genCampaign(t, 6)
	check := func(when string) {
		for _, a := range c.Systems() {
			for _, b := range c.Systems() {
				r := c.shipRoute(a.X, a.Y, b)
				d := math.Hypot(b.X-a.X, b.Y-a.Y)
				if r.A != nil || r.Dist != d || r.Fuel != int(math.Round(d)) || r.Days != 0 {
					t.Fatalf("%s: %s to %s routed %+v, want straight %.3f", when, a.ID, b.ID, r, d)
				}
			}
		}
	}
	check("no gate lit")
	c.SwitchGateOn(c.Gates()[0], GateByPlayer)
	check("one gate lit")
}

// With two lit gates, a ship beside one bound for a site beside the other
// flies through them: its fuel is both legs plus jump_fuel, less than the
// straight line; its flight follows the legs (Pos at the first gate partway,
// at the far gate just after) and takes the legs' days; and a short hop
// nowhere near a gate stays straight.
func TestShipRouteThroughLitGates(t *testing.T) {
	useRepoData(t)
	c, err := GenerateCampaignOpts("Route", 3, GenOptions{Size: "large"})
	if err != nil {
		t.Fatal(err)
	}
	gs := c.Gates()
	// The two gates farthest apart.
	var ga, gb *Gate
	best := 0.0
	for i, x := range gs {
		for _, y := range gs[i+1:] {
			a, b := c.GateLocationOf(x), c.GateLocationOf(y)
			if d := math.Hypot(a.X-b.X, a.Y-b.Y); d > best {
				ga, gb, best = x, y, d
			}
		}
	}
	c.SwitchGateOn(ga, GateByPlayer)
	c.SwitchGateOn(gb, GateByPlayer)
	from, to := c.ControlsOf(ga), c.ControlsOf(gb)
	r := c.shipRoute(from.X, from.Y, to)
	direct := math.Hypot(to.X-from.X, to.Y-from.Y)
	if r.A == nil || r.A.ID != ga.ID || r.B.ID != gb.ID || r.Fuel >= int(math.Round(direct)) || r.Fuel != int(math.Round(r.Dist))+GateCfg().JumpFuel {
		t.Fatalf("%s to %s (%.0f apart) routed %+v", from.ID, to.ID, direct, r)
	}
	d := LoadFactionData().Doctrine(RivalColonyDoctrine)
	f := &Fleet{ID: "fl1", Kind: FleetShip}
	c.setOut(d, f, from, to, 10)
	speed := math.Max(d.Mobility.ShipSpeed, 1)
	if want := int(math.Ceil(r.Dist / speed)); int(f.ArriveDay-f.LaunchDay) != max(want, 1) || f.ViaA != ga.ID || f.ViaB != gb.ID {
		t.Errorf("flight %+v, want %d days via %s and %s", f, want, ga.ID, gb.ID)
	}
	d1 := math.Hypot(f.AX-f.FromX, f.AY-f.FromY)
	span := float64(f.ArriveDay - f.LaunchDay)
	at := func(share float64) (float64, float64) { return f.Pos(float64(f.LaunchDay) + span*share) }
	k := d1 / r.Dist
	if x, y := at(k - 1e-6); math.Hypot(x-f.AX, y-f.AY) > 0.01 || !f.OnFirstLeg(float64(f.LaunchDay)+span*(k-0.01)) {
		t.Errorf("just before the crossing at (%.1f, %.1f), first gate at (%.1f, %.1f)", x, y, f.AX, f.AY)
	}
	if x, y := at(k + 1e-6); math.Hypot(x-f.BX, y-f.BY) > 0.01 || f.OnFirstLeg(float64(f.LaunchDay)+span*(k+0.01)) {
		t.Errorf("just after the crossing at (%.1f, %.1f), far gate at (%.1f, %.1f)", x, y, f.BX, f.BY)
	}
	if x, y := at(1); x != to.X || y != to.Y {
		t.Errorf("at the end (%.1f, %.1f), target (%.1f, %.1f)", x, y, to.X, to.Y)
	}
	// A hop between neighbours is straight.
	for _, s := range c.Systems() {
		if s != from && math.Hypot(s.X-from.X, s.Y-from.Y) < 15 {
			if r := c.shipRoute(from.X, from.Y, s); r.A != nil {
				t.Errorf("a %.0f hop to %s went through the gates", math.Hypot(s.X-from.X, s.Y-from.Y), s.ID)
			}
		}
	}
}

// Rival ships use the network: in large galaxies with every gate lit and
// greyish and colony rivals, ships fly through the gates over 300 days, and
// no rival lights a gate (rule 6).
func TestRivalShipsUseLitGates(t *testing.T) {
	useRepoData(t)
	via, flights := 0, 0
	for seed := int64(1); seed <= 3; seed++ {
		c, err := GenerateCampaignOpts("Rivals", seed, GenOptions{Size: "large", Rivals: []RivalPick{{Doctrine: RivalColonyDoctrine}, {Doctrine: "greyish"}, {Doctrine: RivalColonyDoctrine}}})
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range c.Gates() {
			c.SwitchGateOn(g, GateByPlayer)
		}
		lit := len(c.LitGates())
		seen := map[string]bool{}
		for day := 1; day <= 300; day++ {
			c.StarDate = history.StarDate(day)
			c.StepFactions(nil)
			for i := range c.Flights() {
				f := c.Flights()[i]
				if f.Kind != FleetShip || f.Landed() {
					continue
				}
				key := fmt.Sprint(f.ID, "@", f.LaunchDay)
				if seen[key] {
					continue
				}
				seen[key] = true
				flights++
				if f.ViaA != "" {
					via++
				}
			}
		}
		if len(c.LitGates()) != lit {
			t.Errorf("seed %d: lit gates %d -> %d", seed, lit, len(c.LitGates()))
		}
	}
	t.Logf("%d of %d ship flights went through the gates", via, flights)
	if via == 0 {
		t.Error("no rival ship flew through a lit gate")
	}
}
