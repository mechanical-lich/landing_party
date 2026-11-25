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

	// Layers draws the entity from stacked pieces (see ResolveLook) instead
	// of one cell picked by ResolveSprite, when the layer sheets' manifest
	// is available.
	Layers bool
	// Body is the bare body under the clothes.
	Body string
	// DefaultOutfit is the preset whose torso, legs and feet show where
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
// armour item shows the piece for its slot that its tag names, an empty
// torso, legs or feet slot shows DefaultOutfit's, an empty head slot the bare head and an
// empty back slot nothing, and the first held weapon shows by its Display. ok is false when the entity is not layered or the manifest is
// missing; draw it with ResolveSprite then.
func (e *EquipmentAppearanceComponent) ResolveLook(entity *ecs.Entity) (look paperdoll.Look, ok bool) {
	m := paperdoll.Get()
	if !e.Layers || m == nil {
		return look, false
	}
	// The default outfit is a preset; only its torso, legs and feet show.
	outfit := m.Presets[e.DefaultOutfit]
	look = paperdoll.Look{Body: e.Body, Torso: outfit.Torso, Legs: outfit.Legs, Feet: outfit.Feet}
	if !entity.HasComponent(rlcomponents.Inventory) {
		return look, true
	}
	inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)

	// pieceOf finds what an armour item shows as: the first of its tags that
	// names a piece of the right kind.
	pieceOf := func(item *ecs.Entity, known func(tag string) bool) string {
		if item == nil || !item.HasComponent(rlcomponents.Armor) {
			return ""
		}
		for _, tag := range item.GetComponent(rlcomponents.Armor).(*rlcomponents.ArmorComponent).Tags {
			if known(tag) {
				return tag
			}
		}
		return ""
	}
	isHead := func(tag string) bool { _, found := m.Heads[tag]; return found }
	isTorso := func(tag string) bool { _, found := m.Torsos[tag]; return found }
	isLegs := func(tag string) bool { _, found := m.Legs[tag]; return found }
	isFeet := func(tag string) bool { _, found := m.Feet[tag]; return found }

	look.Head = pieceOf(inv.Head, isHead)
	if s := pieceOf(inv.Torso, isTorso); s != "" {
		look.Torso = s
	}
	if s := pieceOf(inv.Legs, isLegs); s != "" {
		look.Legs = s
	}
	if s := pieceOf(inv.Feet, isFeet); s != "" {
		look.Feet = s
	}
	// A cape or pack is its own item, on the back slot: an empty back is
	// bare, whatever the torso. (A hooded cloak's cape comes with its hood.)
	isBack := func(tag string) bool { _, found := m.Backs[tag]; return found }
	look.Back = pieceOf(inv.Back, isBack)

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
