package sickness

import (
	"fmt"
	"hash/fnv"
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/wounds"
)

// Catching a sickness (wounds_sickness_plan.md, stage 3, piece 4): which
// worlds' air carries one, the chances, and who can still catch it. Which
// location is spared is the campaign's (campaign.AirSickness); who is
// protected and who is near is workerai's.

// Source is a sickness and the chance of it.
type Source struct {
	Kind   string  `json:"kind"`
	Chance float64 `json:"chance"`
}

// Near is how a sickness passes on: Hours of a day within Tiles of someone
// who has it and shows it are Chance, that day.
type Near struct {
	Tiles  int     `json:"tiles"`
	Hours  float64 `json:"hours"`
	Chance float64 `json:"chance"`
}

// Turns is Hours in a person's turns.
func (n Near) Turns() int { return max(int(n.Hours*float64(wounds.Get().TurnsPerDay)/24), 1) }

func (d *Data) checkCatching() error {
	from := func(cause, where, kind string, p float64) error {
		if k := d.Kind(kind); k == nil || k.From != cause || p < 0 || p > 1 {
			return fmt.Errorf("%s: needs a kind from %s and a chance in [0,1]", where, cause)
		}
		return nil
	}
	source := func(where, kind string, p float64) error { return from(FromAir, where, kind, p) }
	for id, s := range d.Raw {
		if err := from(FromFood, "raw."+id, s.Kind, s.Chance); err != nil {
			return err
		}
	}
	for id, s := range d.Worlds {
		if err := source("worlds."+id, s.Kind, s.Chance); err != nil {
			return err
		}
	}
	for id, kind := range d.Stories {
		if err := source("stories."+id, kind, 0); err != nil {
			return err
		}
	}
	for id, s := range d.Bursts {
		if err := source("bursts."+id, s.Kind, s.Chance); err != nil {
			return err
		}
	}
	if d.AirChance < 0 || d.AirChance >= 1 || d.Near.Chance < 0 || d.Near.Chance > 1 || d.Near.Tiles < 0 || d.Near.Hours < 0 {
		return fmt.Errorf("air_chance must be in [0,1), near.chance in [0,1], near.tiles and near.hours >= 0")
	}
	return nil
}

// WorldAir is the kind a site's air carries, "" for none, by its map type, the
// event its history ends in and its seed alone.
func WorldAir(mapID, story string, seed int64) string {
	d := Get()
	w, ok := d.Worlds[mapID]
	if !ok {
		return ""
	}
	if kind := d.Stories[story]; kind != "" {
		return kind
	}
	if Chance("world air", seed) < w.Chance {
		return w.Kind
	}
	return ""
}

// Chance is a draw in [0, 1) that is always the same for the same parts:
// sickness never draws from the shared random source.
func Chance(parts ...any) float64 {
	h := fnv.New64a()
	for _, p := range parts {
		fmt.Fprint(h, p, "|")
	}
	// FNV leaves the high bits of near-alike input alike: mix them.
	x := h.Sum64()
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	x ^= x >> 31
	return float64(x>>11) / (1 << 53)
}

// CanCatch reports whether someone with sc (nil: never sick) can catch kind:
// not while they have it, nor ever again when nobody has it twice.
func CanCatch(sc *components.SicknessComponent, kind string) bool {
	k := Get().Kind(kind)
	if k == nil {
		return false
	}
	if sc == nil {
		return true
	}
	return !(k.Once && slices.Contains(sc.Had, kind)) &&
		!slices.ContainsFunc(sc.List, func(c components.Sick) bool { return c.Kind == kind }) &&
		!slices.ContainsFunc(sc.Caught, func(c components.Caught) bool { return c.Kind == kind })
}

// Catch gives sc c, which shows after its kind's days. The caller has asked
// CanCatch.
func Catch(sc *components.SicknessComponent, c components.Caught) {
	c.Left = int(Get().Kind(c.Kind).Shows * float64(wounds.Get().TurnsPerDay))
	sc.Caught = append(sc.Caught, c)
}

// Showing is a turn of what sc has caught: it returns those that show now,
// taken off the list.
func Showing(sc *components.SicknessComponent) []components.Caught {
	var out []components.Caught
	kept := sc.Caught[:0]
	for _, c := range sc.Caught {
		if c.Left--; c.Left > 0 {
			kept = append(kept, c)
		} else {
			out = append(out, c)
		}
	}
	sc.Caught = kept
	return out
}

// Passing is the kinds sc has that pass to people nearby. Nobody knows of one
// that does not show yet, and it does not pass on.
func Passing(sc *components.SicknessComponent) []string {
	if sc == nil {
		return nil
	}
	var out []string
	for _, c := range sc.List {
		if k := Get().Kind(c.Kind); k != nil && k.Passes {
			out = append(out, c.Kind)
		}
	}
	return out
}

// TireMult is how much faster work tires a sick person, 1 for anyone else.
func TireMult(sc *components.SicknessComponent) float64 {
	return fastest(sc, func(k *Kind) float64 { return k.Tires })
}

// HungerMult is how much faster a sick person gets hungry, 1 for anyone else.
func HungerMult(sc *components.SicknessComponent) float64 {
	return fastest(sc, func(k *Kind) float64 { return k.Hungers })
}

func fastest(sc *components.SicknessComponent, of func(*Kind) float64) float64 {
	m := 1.0
	if sc != nil {
		for _, c := range sc.List {
			if k := Get().Kind(c.Kind); k != nil {
				m = max(m, of(k))
			}
		}
	}
	return m
}
