package components

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

func lookManifest() *paperdoll.Manifest {
	return &paperdoll.Manifest{
		Builds:  map[string]paperdoll.Sheets{"mid": {}, "slim": {}},
		Bodies:  map[string]int{"pale": 0, "dark": 1},
		Hair:    map[string]int{"short": 0, "long": 1},
		Armour:  map[string]int{"scout": 0, "marine": 1, "harness": 2},
		Backs:   map[string]int{"cloak": 0},
		Weapons: map[string]int{"rifle": 0, "laser_pistol": 1, "grey_beam_pistol": 2},
		Outfits: map[string]paperdoll.Outfit{
			"uniform": {Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"},
			"crew":    {Hat: "cap", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"},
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
	return e, &EquipmentAppearanceComponent{Layers: true, Build: "mid", Body: "pale", Hair: "short", Outfit: "uniform"}
}

func TestResolveLook(t *testing.T) {
	paperdoll.Use(lookManifest())
	t.Cleanup(func() { paperdoll.Use(nil) })

	tests := []struct {
		name string
		inv  *rlcomponents.InventoryComponent
		want paperdoll.Look
	}{
		{"no inventory wears the outfit", nil,
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"}},
		{"nothing equipped wears the outfit", &rlcomponents.InventoryComponent{},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"}},
		{"each slot shows its own set", &rlcomponents.InventoryComponent{Head: armour("marine"), Torso: armour("scout"), Feet: armour("marine")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots", Head: "marine", Torso: "scout", Feet: "marine"}},
		{"an unknown tag shows nothing there", &rlcomponents.InventoryComponent{Legs: armour("mystery")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"}},
		{"the first tag that names a set wins", &rlcomponents.InventoryComponent{Torso: armour("mystery", "marine")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots", Torso: "marine"}},
		{"a back item shows by its tag", &rlcomponents.InventoryComponent{Back: armour("cloak"), Torso: armour("scout")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots", Torso: "scout", Back: "cloak"}},
		{"armour on the back slot does not show there", &rlcomponents.InventoryComponent{Back: armour("scout")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"}},
		{"a weapon shows by its blueprint first", &rlcomponents.InventoryComponent{RightHand: weaponItem("grey_beam_pistol", "pistol")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots", Weapon: "grey_beam_pistol"}},
		{"a weapon with no piece of its own shows by its display", &rlcomponents.InventoryComponent{LeftHand: weaponItem("old_rifle", "rifle")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots", Weapon: "rifle"}},
		{"a weapon with no piece shows empty hands", &rlcomponents.InventoryComponent{RightHand: weaponItem("tentacles", "tentacles")},
			paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "crew shirt", Pants: "trousers", Shoes: "boots"}},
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
	ea.Layers = false
	if _, ok := ea.ResolveLook(e); ok {
		t.Error("layered though the blueprint does not ask for it")
	}
}

// Random fields are rolled from the manifest; named ones are kept.
func TestRollLook(t *testing.T) {
	paperdoll.Use(lookManifest())
	t.Cleanup(func() { paperdoll.Use(nil) })

	ea := &EquipmentAppearanceComponent{Layers: true, Build: Random, Body: Random, Hair: "long", Outfit: Random}
	ea.RollLook(func(n int) int { return n - 1 }) // always the last, in name order
	got := [4]string{ea.Build, ea.Body, ea.Hair, ea.Outfit}
	if want := [4]string{"slim", "pale", "long", "uniform"}; got != want {
		t.Errorf("rolled %v, want %v", got, want)
	}

	paperdoll.Use(nil)
	ea = &EquipmentAppearanceComponent{Layers: true, Build: Random}
	ea.RollLook(func(int) int { return 0 })
	if ea.Build != Random {
		t.Error("rolled with no manifest")
	}
}

// A held prisoner is drawn in the prisoner's shirt and trousers: no hat,
// and the armour they still wear is not drawn. Their shoes, hair and weapon
// stay; let out, they look as they did. An issued outfit is never rolled.
func TestPrisonerLook(t *testing.T) {
	m := lookManifest()
	m.Outfits[paperdoll.PrisonerOutfit] = paperdoll.Outfit{Shirt: "prisoner shirt", Pants: "prisoner trousers", Issued: true}
	paperdoll.Use(m)
	t.Cleanup(func() { paperdoll.Use(nil) })

	e, ea := colonist(&rlcomponents.InventoryComponent{Head: armour("marine"), Torso: armour("scout"), Back: armour("cloak")})
	ea.Outfit = "crew"
	free, _ := ea.ResolveLook(e)
	if free.Hat != "cap" || free.Head != "marine" || free.Shirt != "crew shirt" {
		t.Fatalf("before: %+v", free)
	}
	e.AddComponent(&PrisonerComponent{})
	got, ok := ea.ResolveLook(e)
	want := paperdoll.Look{Build: "mid", Body: "pale", Hair: "short", Shirt: "prisoner shirt", Pants: "prisoner trousers", Shoes: "boots"}
	if !ok || got != want {
		t.Errorf("held: %+v, want %+v", got, want)
	}
	e.RemoveComponent(Prisoner)
	if again, _ := ea.ResolveLook(e); again != free {
		t.Errorf("let out: %+v, want %+v", again, free)
	}

	for i := 0; i < len(m.Outfits); i++ {
		r := &EquipmentAppearanceComponent{Layers: true, Outfit: Random}
		r.RollLook(func(n int) int { return i % n })
		if r.Outfit == paperdoll.PrisonerOutfit {
			t.Errorf("roll %d gave the prisoner's outfit", i)
		}
	}
	if got := m.RolledOutfits(); len(got) != 2 || got[0] != "crew" || got[1] != "uniform" {
		t.Errorf("rolled outfits %v", got)
	}
}
