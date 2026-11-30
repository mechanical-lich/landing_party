package campaign

import (
	"hash/fnv"
	"math/rand"
)

// Rival hops that go wrong (docs/brainstorm/ftl_travel_plan.md, stage 6).
// A rival ship's straight flight (through no gate: the gates are the safe
// road, setting decision 7) can come out wrong. On arrival off screen it
// rolls TravelConfig.RivalWrongPerDay for each day of the flight, from a
// source of its own (the campaign seed, the presence, the launch day), so
// no other roll of the off-screen history moves. A ship that came back
// wrong is lost with its crew: the presence ends, a Legends line records
// what anyone could see of it, and the ship lies at its destination as a
// derelict for the player to find (a crashed_ship fixture: everyone dead,
// or sleepers still in the cryo bay).

// DerelictKind is a derelict fixture: a rival ship that came back wrong.
const DerelictKind = "derelict"

// rivalHopRisk is off only in tests that pin an off-screen history to the
// day (a pace table, a ship count) and are not about hops going wrong.
var rivalHopRisk = true

// hopRNG is a rival flight's own source.
func (c *Campaign) hopRNG(f *Fleet) *rand.Rand {
	h := fnv.New64a()
	h.Write([]byte(f.Presence.ID))
	return rand.New(rand.NewSource(c.Seed*3_000_017 + int64(f.LaunchDay)*7_919 + int64(h.Sum64()&0x7fffffff)))
}

// hopGoesWrong reports whether f's flight, arriving now, came out wrong.
func (c *Campaign) hopGoesWrong(f *Fleet) bool {
	per := TravelCfg().RivalWrongPerDay
	days := int(f.ArriveDay - f.LaunchDay)
	if !rivalHopRisk || per <= 0 || f.ViaA != "" || f.Returning || f.Mothership || days <= 0 {
		return false
	}
	return c.hopRNG(f).Float64() < per*float64(days)
}

// loseShip ends f's presence in a hop gone wrong and leaves its derelict at
// the destination: the ship of its class (a saucer for a doctrine that
// flies one), crew dead, and for some the sleepers still in the cryo bay.
func (c *Campaign) loseShip(d *Doctrine, f *Fleet) {
	to := c.Locations[f.ToID]
	if to == nil {
		return
	}
	rng := c.hopRNG(f)
	rng.Float64() // the roll that sent it wrong
	ev := c.recordFaction("faction_ship_lost", to, &f.Presence, d, nil)
	class, w, h := "freighter", 29, 15
	if d.Ships != nil && d.Ships.Marker == "saucer" {
		class, w, h = "saucer", 17, 17
	}
	occupants := "none" // the silent ship: everyone dead
	if rng.Intn(100) < TravelCfg().RivalCryoPercent {
		occupants = "cryo" // the cryo bay still full
	}
	if to.HasSite() {
		to.AddFixture(QuestFixture{
			Kind: DerelictKind, Structure: "crashed_ship", StructW: w, StructH: h, EventID: ev,
			Params: map[string]string{"class": class, "crew": "dead", "occupants": occupants, "damage": "1", "event": ev},
		})
	}
	f.Presence.Population = 0
}
