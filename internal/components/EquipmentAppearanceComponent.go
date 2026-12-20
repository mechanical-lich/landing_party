package components

import (
	"sort"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

type ArmorRowConfig struct {
	Row  int
	Tags []string
}

type EquipmentAppearanceComponent struct {
	Resource   string
	SpriteSize int
	// SpriteHeight is a cell's height where it is not SpriteSize: 48 for a
	// sheet of 32x48 people. 0 means square.
	SpriteHeight        int
	BlockOriginX        int
	BlockOriginY        int
	AnimationFrames     int
	DefaultWeaponColumn int
	DefaultArmorRow     int
	WeaponColumns       map[string]int
	ArmorRows           []ArmorRowConfig

	// Layers draws the entity from stacked pieces (see ResolveLook) instead
	// of one cell picked by ResolveSprite, when the layer sheets' manifest
	// is available. Build, Body and Hair name the bare person, and Outfit
	// the clothes that show where no armour is worn; each is a name from
	// the manifest, or Random to be rolled when the entity is made (see
	// RollLook).
	Layers bool
	Build  string
	Body   string
	Hair   string
	Outfit string
}

// Random in a blueprint's Build, Body, Hair or Outfit asks for one rolled
// from the manifest when the entity is made.
const Random = "*"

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
	w, h := e.CellSize(0)

	spriteX = e.BlockOriginX + col*frames*w
	if bounce && frames > 1 {
		spriteX += w
	}
	spriteY = e.BlockOriginY + row*h
	return
}

// CellSize is the width and height of one cell on the sheet: SpriteSize
// (tile when unset) wide, and SpriteHeight tall where set.
func (e *EquipmentAppearanceComponent) CellSize(tile int) (w, h int) {
	w = e.SpriteSize
	if w <= 0 {
		w = tile
	}
	h = w
	if e.SpriteHeight > 0 {
		h = e.SpriteHeight
	}
	return
}

// RollLook replaces each Random among Build, Body, Hair and Outfit with a
// name picked from the manifest by intn (rand.Intn). Without a manifest it
// leaves them as they are.
func (e *EquipmentAppearanceComponent) RollLook(intn func(int) int) {
	m := paperdoll.Get()
	if !e.Layers || m == nil {
		return
	}
	roll := func(field *string, names []string) {
		if *field == Random && len(names) > 0 {
			*field = names[intn(len(names))]
		}
	}
	roll(&e.Build, m.AdultBuilds()) // never a child's or a teen's build
	roll(&e.Body, sortedKeys(m.Bodies))
	roll(&e.Hair, sortedKeys(m.Hair))
	roll(&e.Outfit, m.RolledOutfits()) // never an issued outfit (a prisoner's)
}

// SampleLook is the look of a fresh entity made from this component, for a
// picture of the kind rather than of one entity (a blueprint's icon): each
// Random is the first name in the manifest, and nothing is equipped. ok is
// false when the entity is not layered or the manifest is missing.
func (e *EquipmentAppearanceComponent) SampleLook() (look paperdoll.Look, ok bool) {
	c := *e
	c.RollLook(func(int) int { return 0 })
	return c.ResolveLook(&ecs.Entity{})
}

// sortedKeys returns a map's keys in order, so a seeded roll repeats.
func sortedKeys[V any](table map[string]V) []string {
	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ResolveLook returns the pieces the entity is drawn from: the person and
// their outfit, each equipped armour item as the set its tags name, an
// equipped back item likewise, and the first held weapon by its blueprint
// or, failing that, its Display. ok is false when the entity is not layered
// or the manifest is missing; draw it with ResolveSprite then.
func (e *EquipmentAppearanceComponent) ResolveLook(entity *ecs.Entity) (look paperdoll.Look, ok bool) {
	m := paperdoll.Get()
	if !e.Layers || m == nil {
		return look, false
	}
	look = paperdoll.Look{Build: e.Build, Body: e.Body, Hair: e.Hair}.Wear(m.Outfits[e.Outfit])
	if !entity.HasComponent(rlcomponents.Inventory) {
		return look, true
	}
	inv := entity.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)

	// tagIn finds what an armour item shows as: the first of its tags that
	// names an entry in table.
	tagIn := func(item *ecs.Entity, table map[string]int) string {
		if item == nil || !item.HasComponent(rlcomponents.Armor) {
			return ""
		}
		for _, tag := range item.GetComponent(rlcomponents.Armor).(*rlcomponents.ArmorComponent).Tags {
			if _, found := table[tag]; found {
				return tag
			}
		}
		return ""
	}
	look.Head = tagIn(inv.Head, m.Armour)
	look.Torso = tagIn(inv.Torso, m.Armour)
	look.Legs = tagIn(inv.Legs, m.Armour)
	look.Feet = tagIn(inv.Feet, m.Armour)
	look.Back = tagIn(inv.Back, m.Backs)

	for _, hand := range []*ecs.Entity{inv.RightHand, inv.LeftHand} {
		if hand == nil || !hand.HasComponent(rlcomponents.Weapon) {
			continue
		}
		if _, found := m.Weapons[hand.Blueprint]; found {
			look.Weapon = hand.Blueprint
		} else if d := hand.GetComponent(rlcomponents.Weapon).(*rlcomponents.WeaponComponent).Display; d != "" {
			if _, found := m.Weapons[d]; found {
				look.Weapon = d
			}
		}
		break
	}
	// A space suit is worn over everything (hull_breach_plan.md): its
	// armour set on all four slots, the back piece under it hidden.
	if ws := WornSuit(entity); ws != nil && ws.Armour != "" {
		if _, found := m.Armour[ws.Armour]; found {
			look.Head, look.Torso, look.Legs, look.Feet, look.Back = ws.Armour, ws.Armour, ws.Armour, ws.Armour, ""
		}
	}
	// A held prisoner is drawn in the prisoner's shirt and trousers, with no
	// hat and none of the armour or suit they still wear drawn over them, so
	// they read as a prisoner at a glance. What they wear is unchanged.
	if PrisonerOf(entity) != nil {
		if o, found := m.Outfits[paperdoll.PrisonerOutfit]; found {
			look.Hat, look.Shirt, look.Pants = "", o.Shirt, o.Pants
			look.Head, look.Torso, look.Legs, look.Feet, look.Back = "", "", "", "", ""
		}
	}
	return look, true
}
