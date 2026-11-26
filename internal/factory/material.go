package factory

import (
	"math"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Print materials (docs/brainstorm/autonz_materials_plan.md): what a printed
// body is made of (the autonz' metal, mixed, flesh). Applied after its type:
// the material's row on the sheet, its armour and initiative changes, and
// its wreck's drops. The table comes from the doctrine, supplied by
// MaterialSource so this package needs no campaign import.

// UnitMaterial is one print material as a body spawns with it.
type UnitMaterial struct {
	ID       string
	SpriteDY int
	// AC is added to the body's armour (floored at 0); Initiative
	// multiplies its initiative (0: unchanged; floored at 1).
	AC         int
	Initiative float64
	// WreckFrom, WreckTo, WreckShare: that share of the WreckFrom items the
	// body drops when destroyed become WreckTo ("" for none).
	WreckFrom, WreckTo string
	WreckShare         float64
}

// MaterialSource returns faction's print material id ("" for its first),
// nil when the faction has none. The game wires it to the doctrine file;
// tests set it directly.
var MaterialSource func(faction, material string) *UnitMaterial

// MaterialOf is faction's material id ("" its first), nil without one.
func MaterialOf(faction, material string) *UnitMaterial {
	if MaterialSource == nil || faction == "" {
		return nil
	}
	return MaterialSource(faction, material)
}

// ApplyMaterial makes a freshly typed body of material ("" its doctrine's
// first): records it on Kin, moves its sprite to the material's row, changes
// its armour and initiative, and swaps its wreck's drops. A faction with no
// materials only records nothing. Call it once, after ApplyType, on a fresh
// entity: it is not idempotent.
func ApplyMaterial(e *ecs.Entity, material string) {
	if e == nil {
		return
	}
	faction := ""
	if e.HasComponent(rlcomponents.Description) {
		faction = e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction
	}
	k := components.KinOf(e)
	if k == nil || k.Type == "" {
		return // only a typed body is printed from a material
	}
	m := MaterialOf(faction, material)
	if m == nil {
		return
	}
	k.Material = m.ID
	if e.HasComponent(components.Appearance) {
		e.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteY += m.SpriteDY
	}
	applyMaterialStats(e, m)
	applyMaterialWreck(e, m)
}

// applyMaterialWreck swaps m's share of e's wreck drops (its ferrite for
// biomass).
func applyMaterialWreck(e *ecs.Entity, m *UnitMaterial) {
	if m.WreckFrom != "" && m.WreckTo != "" && m.WreckShare > 0 && e.HasComponent(components.Drops) {
		dc := e.GetComponent(components.Drops).(*components.DropsComponent)
		n := 0
		for _, it := range dc.Items {
			if it == m.WreckFrom {
				n++
			}
		}
		swap := min(n, int(math.Round(float64(n)*m.WreckShare)))
		if n > 0 && swap == 0 {
			swap = 1
		}
		items := make([]string, 0, len(dc.Items))
		for _, it := range dc.Items {
			if it == m.WreckFrom && swap > 0 {
				it = m.WreckTo
				swap--
			}
			items = append(items, it)
		}
		dc.Items = items
	}
}

// applyMaterialStats is a material's armour and initiative change on e.
func applyMaterialStats(e *ecs.Entity, m *UnitMaterial) {
	if m == nil {
		return
	}
	if m.AC != 0 && e.HasComponent(rlcomponents.Stats) {
		sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		sc.AC = max(0, sc.AC+m.AC)
	}
	if m.Initiative > 0 && m.Initiative != 1 && e.HasComponent(rlcomponents.Initiative) {
		ic := e.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent)
		ic.DefaultValue = max(1, int(math.Round(float64(ic.DefaultValue)*m.Initiative)))
	}
}

// Rematerial makes a living typed body of material to (a reforge): its row,
// armour and initiative set afresh from its type and to's changes, its
// wreck's drops from its blueprint's with to's swap, its Kin material to.
// Health, str and its kit are untouched. False when e has no type or the
// faction no such material.
func Rematerial(e *ecs.Entity, to string) bool {
	k := components.KinOf(e)
	if e == nil || k == nil || k.Type == "" {
		return false
	}
	faction := ""
	if e.HasComponent(rlcomponents.Description) {
		faction = e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction
	}
	m := MaterialOf(faction, to)
	if m == nil {
		return false
	}
	t := TypeOf(faction, k.Type, k.Presence)
	base, err := Create(e.Blueprint, 0, 0, 0)
	if err != nil {
		return false
	}
	if e.HasComponent(components.Appearance) && base.HasComponent(components.Appearance) {
		y := base.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteY + m.SpriteDY
		if t != nil {
			y += t.SpriteDY
		}
		e.GetComponent(components.Appearance).(*components.AppearanceComponent).SpriteY = y
	}
	if e.HasComponent(rlcomponents.Stats) && base.HasComponent(rlcomponents.Stats) {
		ac := base.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent).AC
		if t != nil && t.AC > 0 {
			ac = t.AC
		}
		e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent).AC = max(0, ac+m.AC)
	}
	if e.HasComponent(rlcomponents.Initiative) && base.HasComponent(rlcomponents.Initiative) {
		init := base.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent).DefaultValue
		if t != nil && t.Initiative > 0 {
			init = t.Initiative
		}
		if m.Initiative > 0 {
			init = max(1, int(math.Round(float64(init)*m.Initiative)))
		}
		e.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent).DefaultValue = init
	}
	if e.HasComponent(components.Drops) && base.HasComponent(components.Drops) {
		e.GetComponent(components.Drops).(*components.DropsComponent).Items =
			append([]string(nil), base.GetComponent(components.Drops).(*components.DropsComponent).Items...)
	}
	applyMaterialWreck(e, m)
	k.Material = m.ID
	return true
}
