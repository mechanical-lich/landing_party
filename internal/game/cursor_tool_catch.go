package game

import (
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// catchTool is the Catch cursor mode (farming stage 3, decision 4): click
// an animal and a Farmer catches it alive and carries it to a pen. The
// hover says whether it can be caught and, if not, why.
type catchTool struct {
	host *MainState
}

func (t *catchTool) Mode() gui.CursorModeType { return gui.CursorModeCatch }

func (t *catchTool) Enter() {
	t.host.SetContext("Catch", "Click an animal: a Farmer catches it alive and carries it to a pen.", "") // DRAFT
}

func (t *catchTool) Exit() { t.host.SetContext("", "", "") }

// creatureAt is the body on (x, y, z) a catch could be about: a creature
// with health that is not a structure (one that acts, or a kept species'
// grazer, which has no AI: farming stage 4), nil for none.
func creatureAt(s *MainState, x, y, z int) *ecs.Entity {
	if s.level == nil {
		return nil
	}
	var buf []*ecs.Entity
	s.level.GetEntitiesAt(x, y, z, &buf)
	for _, e := range buf {
		if e.HasComponent(rlcomponents.Health) && (e.HasComponent(rlcomponents.Initiative) || isGrazer(e) || components.KeptOf(e) != nil) && !e.HasComponent(rlcomponents.Dead) {
			return e
		}
	}
	return nil
}

// Hover names the animal under the cursor and whether it can be caught.
func (t *catchTool) Hover(x, y, z int) {
	e := creatureAt(t.host, x, y, z)
	if e == nil {
		t.Enter()
		return
	}
	name := entityDisplayLabel(e)
	if why := catchWhy(t.host.level, e); why != "" {
		t.host.SetContextEntity("Cannot catch: "+name, upperFirst(why)+".", e) // DRAFT
		return
	}
	t.host.SetContextEntity("Catch: "+name, "A Farmer catches it alive and carries it to a pen.", e) // DRAFT
}

// Click orders the catch, or says why not.
func (t *catchTool) Click(x, y, z int) {
	if !t.host.ordersHere() {
		return
	}
	e := creatureAt(t.host, x, y, z)
	if e == nil {
		message.AddMessage("Click an animal to catch it.") // DRAFT
		return
	}
	if why := orderCatch(t.host.MainSettlement, t.host.level, e); why != "" {
		message.AddMessage("Cannot catch it: " + why + ".") // DRAFT
	}
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
