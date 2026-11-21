package components

import (
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

type ArmorRowConfig struct {
	Row  int
	Tags []string
}

type EquipmentAppearanceComponent struct {
	Resource            string
	SpriteSize          int
	BlockOriginX        int
	BlockOriginY        int
	AnimationFrames     int
	DefaultWeaponColumn int
	DefaultArmorRow     int
	WeaponColumns       map[string]int
	ArmorRows           []ArmorRowConfig

	// Layers names a layer sheet texture. When set, and the sheet's manifest
	// is available, the entity is drawn from stacked pieces (see ResolveLook)
	// instead of one cell picked by ResolveSprite.
	Layers string
	// Body is the bare body under the clothes.
	Body string
	// DefaultOutfit is the set shown on the torso, legs and feet where
	// nothing is equipped.
	DefaultOutfit string
}

func (e *EquipmentAppearanceComponent) GetType() ecs.ComponentType { return EquipmentAppearance }

// ResolveSprite returns the sprite sheet coordinates for the entity's current equipment.
func (e *EquipmentAppearanceComponent) ResolveSprite(entity *ecs.Entity, bounce bool) (spriteX, spriteY int) {
	col := e.DefaultWeaponColumn
	row := e.DefaultArmorRow

	if entity.HasComponent(rlcomponents.Inventory) {
		inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)

		// Weapon: pick display key from first equipped hand, fall back to blueprint name.
		for _, hand := range []*ecs.Entity{inv.RightHand, inv.LeftHand} {
			if hand == nil || !hand.HasComponent(rlcomponents.Weapon) {
				continue
			}
			wc := hand.GetComponent(rlcomponents.Weapon).(*rlcomponents.WeaponComponent)
			key := wc.Display
			if key == "" {
				key = hand.Blueprint
			}
			if c, ok := e.WeaponColumns[key]; ok {
				col = c
			} else if c, ok := e.WeaponColumns["*"]; ok {
				col = c
			}
			break
		}

		// Armor: collect all tags from equipped armor slots.
		var equippedTags []string
		for _, slot := range []*ecs.Entity{inv.Head, inv.Torso, inv.Legs, inv.Feet} {
			if slot == nil || !slot.HasComponent(rlcomponents.Armor) {
				continue
			}
			ac := slot.GetComponent(rlcomponents.Armor).(*rlcomponents.ArmorComponent)
			equippedTags = append(equippedTags, ac.Tags...)
		}

		// Best-fit: pick the row whose tags overlap most with equipped tags.
		bestScore := -1
		for _, armorRow := range e.ArmorRows {
			score := 0
			for _, rowTag := range armorRow.Tags {
				for _, et := range equippedTags {
					if et == rowTag {
						score++
					}
				}
			}
			if score > bestScore {
				bestScore = score
				row = armorRow.Row
			}
		}
	}

	frames := e.AnimationFrames
	if frames < 1 {
		frames = 1
	}
	size := e.SpriteSize

	spriteX = e.BlockOriginX + col*frames*size
	if bounce && frames > 1 {
		spriteX += size
	}
	spriteY = e.BlockOriginY + row*size
	return
}

// ResolveLook returns the pieces the entity is drawn from: each equipped
// armour item shows the set its tag names, an empty slot shows DefaultOutfit
// (or the bare head), and the first held weapon shows by its Display. ok is
// false when the entity is not layered or the manifest is missing; draw it
// with ResolveSprite then.
func (e *EquipmentAppearanceComponent) ResolveLook(entity *ecs.Entity) (look paperdoll.Look, ok bool) {
	m := paperdoll.Get()
	if e.Layers == "" || m == nil {
		return look, false
	}
	outfit := ""
	if m.Wearable(e.DefaultOutfit) {
		outfit = e.DefaultOutfit
	}
	look = paperdoll.Look{Sheet: e.Layers, Body: e.Body, Torso: outfit, Legs: outfit, Feet: outfit}
	if !entity.HasComponent(rlcomponents.Inventory) {
		return look, true
	}
	inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)

	// setOf finds the set an armour item shows as: the first of its tags
	// that names one.
	setOf := func(item *ecs.Entity, wearable bool) string {
		if item == nil || !item.HasComponent(rlcomponents.Armor) {
			return ""
		}
		for _, tag := range item.GetComponent(rlcomponents.Armor).(*rlcomponents.ArmorComponent).Tags {
			if _, found := m.Sets[tag]; found && (!wearable || m.Wearable(tag)) {
				return tag
			}
		}
		return ""
	}
	look.Head = setOf(inv.Head, false)
	if s := setOf(inv.Torso, true); s != "" {
		look.Torso = s
	}
	if s := setOf(inv.Legs, true); s != "" {
		look.Legs = s
	}
	if s := setOf(inv.Feet, true); s != "" {
		look.Feet = s
	}

	for _, hand := range []*ecs.Entity{inv.RightHand, inv.LeftHand} {
		if hand == nil || !hand.HasComponent(rlcomponents.Weapon) {
			continue
		}
		key := hand.GetComponent(rlcomponents.Weapon).(*rlcomponents.WeaponComponent).Display
		if key == "" {
			key = hand.Blueprint
		}
		if _, found := m.Weapons[key]; found {
			look.Weapon = key
		}
		break
	}
	return look, true
}
