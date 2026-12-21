// Package skills provides aggregate skill queries for entities.
//
// An entity's effective skills are the union of:
//   - its own SkillsComponent (innate skills)
//   - the SkillsComponent on each equipped item (gear-granted skills)
//   - a worn space suit's skills (components.WornSuit)
package skills

import (
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// SetSkills are the skills only a whole set gives (enviro_outfit_plan.md,
// decision 3): a skill held when the head, torso, legs and feet worn each
// hold its piece skill. vacuum_resist needs the whole enviro outfit (each
// piece holds vacuum_seal); radiation_resist stays one piece.
var SetSkills = map[string]string{"vacuum_resist": "vacuum_seal"}

// Has returns true if the entity has the named skill, either innate, via
// equipped gear, or via a whole set (SetSkills).
func Has(entity *ecs.Entity, skill string) bool {
	if has(entity, skill) {
		return true
	}
	piece, ok := SetSkills[skill]
	return ok && FullSet(entity, piece)
}

// has is Has without the sets.
func has(entity *ecs.Entity, skill string) bool {
	if entity == nil {
		return false
	}
	if entity.HasComponent(components.Skills) {
		sc := entity.GetComponent(components.Skills).(*components.SkillsComponent)
		if sc.Has(skill) {
			return true
		}
	}
	if ws := components.WornSuit(entity); ws != nil && slices.Contains(ws.Skills, skill) {
		return true // a space suit worn over the gear (hull_breach_plan.md)
	}
	if entity.HasComponent(rlcomponents.Inventory) {
		inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		for _, item := range []*ecs.Entity{inv.RightHand, inv.LeftHand, inv.Head, inv.Torso, inv.Legs, inv.Feet, inv.Back} {
			if item == nil {
				continue
			}
			if !item.HasComponent(components.Skills) {
				continue
			}
			isc := item.GetComponent(components.Skills).(*components.SkillsComponent)
			if isc.Has(skill) {
				return true
			}
		}
	}
	return false
}

// All returns the deduplicated set of skill IDs effective on the entity.
func All(entity *ecs.Entity) []string {
	if entity == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	add := func(ids []string) {
		for _, id := range ids {
			if seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, id)
		}
	}
	if entity.HasComponent(components.Skills) {
		add(entity.GetComponent(components.Skills).(*components.SkillsComponent).Skills)
	}
	if ws := components.WornSuit(entity); ws != nil {
		add(ws.Skills)
	}
	if entity.HasComponent(rlcomponents.Inventory) {
		inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		for _, item := range []*ecs.Entity{inv.RightHand, inv.LeftHand, inv.Head, inv.Torso, inv.Legs, inv.Feet, inv.Back} {
			if item == nil || !item.HasComponent(components.Skills) {
				continue
			}
			add(item.GetComponent(components.Skills).(*components.SkillsComponent).Skills)
		}
	}
	for skill, piece := range SetSkills {
		if FullSet(entity, piece) {
			add([]string{skill})
		}
	}
	return out
}

// FullSet reports whether entity wears, on each of head, torso, legs and
// feet, an item that holds the piece skill: a whole set
// (enviro_outfit_plan.md, open point 3). A space suit or a body does not
// count; only the worn pieces do.
func FullSet(entity *ecs.Entity, piece string) bool {
	if entity == nil || !entity.HasComponent(rlcomponents.Inventory) {
		return false
	}
	inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for _, item := range []*ecs.Entity{inv.Head, inv.Torso, inv.Legs, inv.Feet} {
		if item == nil || !item.HasComponent(components.Skills) || !item.GetComponent(components.Skills).(*components.SkillsComponent).Has(piece) {
			return false
		}
	}
	return true
}
