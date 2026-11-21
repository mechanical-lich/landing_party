package components

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

func lookManifest() *paperdoll.Manifest {
	return &paperdoll.Manifest{
		CellSize: 24,
		Bodies:   map[string]paperdoll.Body{"man": {}},
		Weapons:  map[string]int{"rifle": 0, "pistol": 1},
		Sets: map[string]paperdoll.Set{
			"uniform": {Row: 2},
			"scout":   {Row: 3, Sleeves: true},
			"marine":  {Row: 4, Sleeves: true},
			"helm":    {Row: 5, HeadOnly: true},
		},
	}
}

func armour(tags ...string) *ecs.Entity {
	e := &ecs.Entity{}
	e.AddComponent(&rlcomponents.ArmorComponent{Tags: tags})
	return e
}

func weaponItem(blueprint, display string) *ecs.Entity {
	e := &ecs.Entity{Blueprint: blueprint}
	e.AddComponent(&rlcomponents.WeaponComponent{Display: display})
	return e
}

func colonist(inv *rlcomponents.InventoryComponent) (*ecs.Entity, *EquipmentAppearanceComponent) {
	e := &ecs.Entity{}
	if inv != nil {
		e.AddComponent(inv)
	}
	return e, &EquipmentAppearanceComponent{Layers: "sheet", Body: "man", DefaultOutfit: "uniform"}
}

func TestResolveLook(t *testing.T) {
	paperdoll.Use(lookManifest())
	t.Cleanup(func() { paperdoll.Use(nil) })

	tests := []struct {
		name string
		inv  *rlcomponents.InventoryComponent
		want paperdoll.Look
	}{
		{"no inventory wears the default outfit", nil,
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "uniform", Legs: "uniform", Feet: "uniform"}},
		{"nothing equipped wears the default outfit, bare head", &rlcomponents.InventoryComponent{},
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "uniform", Legs: "uniform", Feet: "uniform"}},
		{"each slot shows its own set",
			&rlcomponents.InventoryComponent{Head: armour("marine"), Torso: armour("scout"), Feet: armour("marine")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Head: "marine", Torso: "scout", Legs: "uniform", Feet: "marine"}},
		{"a head-only set shows on the head but not the body",
			&rlcomponents.InventoryComponent{Head: armour("helm"), Torso: armour("helm")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Head: "helm", Torso: "uniform", Legs: "uniform", Feet: "uniform"}},
		{"an unknown tag falls back to the default",
			&rlcomponents.InventoryComponent{Legs: armour("mystery")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "uniform", Legs: "uniform", Feet: "uniform"}},
		{"the first tag that names a set wins",
			&rlcomponents.InventoryComponent{Torso: armour("mystery", "marine")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "marine", Legs: "uniform", Feet: "uniform"}},
		{"a weapon shows by its display",
			&rlcomponents.InventoryComponent{RightHand: weaponItem("laser_pistol", "pistol")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "uniform", Legs: "uniform", Feet: "uniform", Weapon: "pistol"}},
		{"a weapon with no display shows by its blueprint",
			&rlcomponents.InventoryComponent{LeftHand: weaponItem("rifle", "")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "uniform", Legs: "uniform", Feet: "uniform", Weapon: "rifle"}},
		{"a weapon with no piece shows empty hands",
			&rlcomponents.InventoryComponent{RightHand: weaponItem("stun_baton", "")},
			paperdoll.Look{Sheet: "sheet", Body: "man", Torso: "uniform", Legs: "uniform", Feet: "uniform"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, ea := colonist(tc.inv)
			got, ok := ea.ResolveLook(e)
			if !ok {
				t.Fatal("not layered")
			}
			if got != tc.want {
				t.Errorf("got  %+v\nwant %+v", got, tc.want)
			}
		})
	}
}

func TestResolveLookFallsBack(t *testing.T) {
	e, ea := colonist(nil)

	paperdoll.Use(nil)
	if _, ok := ea.ResolveLook(e); ok {
		t.Error("layered with no manifest")
	}

	paperdoll.Use(lookManifest())
	t.Cleanup(func() { paperdoll.Use(nil) })
	ea.Layers = ""
	if _, ok := ea.ResolveLook(e); ok {
		t.Error("layered with no layer sheet named")
	}
}
