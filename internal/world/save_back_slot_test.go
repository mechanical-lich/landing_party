package world

import (
	"encoding/json"
	"testing"

	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// What is worn on the back slot must survive a save, like the other slots.
func TestSaveKeepsTheBackSlot(t *testing.T) {
	inv := &rlcomponents.InventoryComponent{
		Feet: &ecs.Entity{Blueprint: "boots"},
		Back: &ecs.Entity{Blueprint: "cape"},
	}
	data, err := json.Marshal(inventoryToSave(inv))
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	got := saveInventoryToComponent(saved)
	if got.Back == nil || got.Back.Blueprint != "cape" {
		t.Errorf("back slot came back as %+v, want the cape", got.Back)
	}
	if got.Feet == nil || got.Feet.Blueprint != "boots" {
		t.Errorf("feet slot came back as %+v, want the boots", got.Feet)
	}
}
