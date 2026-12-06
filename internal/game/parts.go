package game

import (
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/task"
)

// Materials stage 4 (docs/brainstorm/materials_plan.md, "Made parts"): a
// Crafter makes machine parts, circuits and seals at the workbench, and
// benches, robots, the reactor, powered armour and the ship's machinery
// cost them. Salvaged machine parts are the same item as the made ones.

// partWhy is, for each made part, why an order short of it waits with none
// in store (DRAFT).
var partWhy = map[string]string{
	"machine_parts": "no machine parts in store: a Crafter makes them of metal and crystal at a workbench",
	"circuits":      "no circuits in store: a Crafter etches them of crystal and metal at a workbench",
	"seals":         "no seals in store: a Crafter cuts them from leather, or moulds them of plastic, at a workbench",
}

// partOrder is the order partWaiting looks at the parts in, so one reason
// is given the same way every time.
var partOrder = []string{"machine_parts", "circuits", "seals"}

// partWaiting is why order t waits for a made part: it still needs one and
// owner's stores on level hold none; "" when it needs none or has them in
// store.
func partWaiting(level *world.Level, owner string, t *task.Task) string {
	short := map[string]bool{}
	for _, n := range workerai.TaskNeeds(t) {
		if partWhy[n.Blueprint] != "" && n.Delivered < n.Required {
			short[n.Blueprint] = true
		}
	}
	if len(short) == 0 {
		return ""
	}
	stock := storage.Summarize(storage.LevelProvider{Level: level}, []string{owner})
	for _, bp := range partOrder {
		if short[bp] && stock[bp] == 0 {
			return partWhy[bp]
		}
	}
	return ""
}
