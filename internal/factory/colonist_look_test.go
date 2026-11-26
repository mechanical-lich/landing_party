//go:debug randseednop=0

package factory_test

import (
	"math/rand"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// loadColonistData reads the real blueprints and layer manifest.
func loadColonistData(t *testing.T) *paperdoll.Manifest {
	t.Helper()
	// The game reads its data from the folder it is run in.
	t.Chdir("../..")
	if err := factory.FactoryLoadDir("data/blueprints"); err != nil {
		t.Fatal(err)
	}
	m, err := paperdoll.Load(paperdoll.ManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	paperdoll.Use(m)
	t.Cleanup(func() { paperdoll.Use(nil) })
	return m
}

// A new colonist is a rolled person: a build, a body and hair from the
// manifest, kept on the entity (so saved), in the blueprint's outfit, and
// shows the armour and weapon it starts with.
func TestNewColonistLook(t *testing.T) {
	m := loadColonistData(t)
	colonist, err := factory.Create("colonist", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	ea := colonist.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)
	if _, ok := m.Builds[ea.Build]; !ok {
		t.Errorf("build %q is not in the manifest", ea.Build)
	}
	if _, ok := m.Bodies[ea.Body]; !ok {
		t.Errorf("body %q is not in the manifest", ea.Body)
	}
	if _, ok := m.Hair[ea.Hair]; !ok {
		t.Errorf("hair %q is not in the manifest", ea.Hair)
	}
	look, ok := ea.ResolveLook(colonist)
	if !ok {
		t.Fatal("the colonist is not drawn in layers")
	}
	if look.Head != "enviro" || look.Torso != "enviro" || look.Legs != "enviro" || look.Feet != "enviro" {
		t.Errorf("starting armour shows as %q/%q/%q/%q, want enviro throughout", look.Head, look.Torso, look.Legs, look.Feet)
	}
	if look.Weapon != "laser_pistol" {
		t.Errorf("starting weapon shows as %q, want the laser pistol", look.Weapon)
	}
	if look.Shirt == "" || look.Pants == "" || look.Shoes == "" {
		t.Errorf("no clothes under the armour: %+v", look)
	}

	// Rolls differ between colonists.
	seen := map[[3]string]bool{}
	for range 30 {
		c, _ := factory.Create("colonist", 0, 0, 0)
		e := c.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)
		seen[[3]string{e.Build, e.Body, e.Hair}] = true
	}
	if len(seen) < 5 {
		t.Errorf("30 colonists came out as only %d people", len(seen))
	}
}

// A cape is its own item, on the back slot: a colonist equips one beside
// their torso armour, it shows as that cape, and nothing else in the look
// changes.
func TestColonistWearsACape(t *testing.T) {
	loadColonistData(t)
	colonist, err := factory.Create("colonist", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	inv := colonist.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	ea := colonist.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)
	before, _ := ea.ResolveLook(colonist)

	cape, err := factory.Create("red_cape", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !components.ItemIsGear(cape) {
		t.Error("the cape is not gear the colonist can equip")
	}
	inv.AddItem(cape)
	inv.Equip(cape)
	if inv.Back != cape {
		t.Fatal("the cape did not go on the back slot")
	}
	if inv.Torso == nil {
		t.Error("equipping the cape took the torso armour off")
	}
	after, _ := ea.ResolveLook(colonist)
	if after.Back != "red cape" {
		t.Errorf("the red cape shows as %q", after.Back)
	}
	after.Back = ""
	if after != before {
		t.Errorf("the cape changed the rest of the look from %+v to %+v", before, after)
	}
	inv.Unequip(rlcomponents.BackSlot)
	if look, _ := ea.ResolveLook(colonist); look.Back != "" {
		t.Errorf("with the cape off the back still shows %q", look.Back)
	}
}

// A seeded run makes the same colonists every time: their names and looks
// are rolled in a fixed order. (Rolling the look inside the factory's
// component callback, which visits components in map order, made each run
// differ.)
func TestColonistsRepeatForASeed(t *testing.T) {
	loadColonistData(t)
	roll := func() []string {
		rand.Seed(99) //nolint:staticcheck // the game's global source, as a seeded run sets it
		var out []string
		for range 20 {
			c, err := factory.Create("colonist", 0, 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			name := c.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
			ea := c.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)
			out = append(out, name+"/"+ea.Build+"/"+ea.Body+"/"+ea.Hair)
		}
		return out
	}
	first := roll()
	for i := range 5 {
		again := roll()
		for j := range first {
			if again[j] != first[j] {
				t.Fatalf("run %d colonist %d: %s, first run %s", i+2, j, again[j], first[j])
			}
		}
	}
}
