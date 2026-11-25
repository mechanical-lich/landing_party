package factory_test

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// A cape is its own item, on the back slot: a colonist built from the real
// blueprints equips one beside their torso armour, it shows as that cape on
// their back, and taking it off shows a bare back again.
func TestColonistWearsACape(t *testing.T) {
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

	colonist, err := factory.Create("colonist", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	inv := colonist.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	ea := colonist.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)

	look, ok := ea.ResolveLook(colonist)
	if !ok {
		t.Fatal("the colonist is not drawn in layers")
	}
	if look.Back != "" {
		t.Fatalf("a new colonist has %q on their back", look.Back)
	}
	torso := look.Torso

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

	look, _ = ea.ResolveLook(colonist)
	if look.Back != "red cape" {
		t.Errorf("the red cape shows as %q, want the red cape", look.Back)
	}
	if look.Torso != torso {
		t.Errorf("the torso changed from %q to %q", torso, look.Torso)
	}

	inv.Unequip(rlcomponents.BackSlot)
	if look, _ = ea.ResolveLook(colonist); look.Back != "" {
		t.Errorf("with the cape off the back still shows %q", look.Back)
	}
}
