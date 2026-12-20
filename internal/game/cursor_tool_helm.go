package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// helmTool is the Take the helm cursor mode (getting_a_ship_plan.md,
// stage 1): on the deck of a ship that is not the player's, click its helm
// and one of the player's people goes to take it. The hover says whether
// the ship would be theirs if they took it now, and if not, why not
// (ship_claim.go).
type helmTool struct {
	host *MainState
}

func (t *helmTool) Mode() gui.CursorModeType { return gui.CursorModeHelm }

func (t *helmTool) Enter() {
	t.host.SetContext("Take the helm", t.summary(), "") // DRAFT
}

func (t *helmTool) Exit() { t.host.SetContext("", "", "") }

// summary is the mode's line for the deck as it stands (DRAFT).
func (t *helmTool) summary() string {
	wm := t.host.wm
	loc, ms := wm.deckState(t.host.level)
	if loc == nil {
		return "Board a ship that is not yours: then click its helm and one of your people goes to take it."
	}
	if why := wm.claimWhy(loc, ms); why != "" {
		return "Click its helm. The ship is not yours yet: " + why + "."
	}
	return "Click its helm: one of your people goes to take it, and the ship is yours."
}

// helmAt is the helm on (x, y, z), nil for none.
func helmAt(level *world.Level, x, y, z int) *ecs.Entity {
	if level == nil {
		return nil
	}
	for _, e := range helmsOn(level) {
		if px, py, pz, ok := entityXYZ(e); ok && px == x && py == y && pz == z {
			return e
		}
	}
	return nil
}

// Hover says what taking the helm under the cursor would do.
func (t *helmTool) Hover(x, y, z int) {
	h := helmAt(t.host.level, x, y, z)
	if h == nil {
		t.Enter()
		return
	}
	wm := t.host.wm
	loc, ms := wm.deckState(t.host.level)
	switch {
	case loc == nil:
		t.host.SetContextEntity("Helm", "This ship is yours already.", h) // DRAFT
	case wm.claimWhy(loc, ms) != "":
		t.host.SetContextEntity("Take the helm: not yet", upperFirst(wm.claimWhy(loc, ms))+".", h) // DRAFT
	default:
		t.host.SetContextEntity("Take the helm", "One of your people goes to take it: the ship is yours when they reach it.", h) // DRAFT
	}
}

// Click sends someone to the helm, or says why not.
func (t *helmTool) Click(x, y, z int) {
	if !t.host.ordersHere() {
		return
	}
	if why := t.host.orderHelm(x, y, z); why != "" {
		message.AddMessage("Cannot take the helm: " + why + ".") // DRAFT
	}
}

// orderHelm queues the Take the helm order at (x, y, z): one of the
// player's people walks there; the claim is judged when they reach it. It
// says why not ("" when queued). DRAFT reasons.
func (s *MainState) orderHelm(x, y, z int) string {
	h := helmAt(s.level, x, y, z)
	switch {
	case s.MainSettlement == nil:
		return "nobody of yours is aboard"
	case h == nil:
		return "click the helm"
	}
	loc, ms := s.wm.deckState(s.level)
	if loc == nil {
		return "this ship is yours already"
	}
	if why := s.wm.Campaign.CanClaim(s.wm.Campaign.DeckShip(loc)); why != "" {
		return why
	}
	for _, q := range s.MainSettlement.Tasks.GetTasks() {
		if q.Action == task_requests.HelmAction && !q.Completed {
			return "someone is on the way already"
		}
	}
	ax, ay, ok := besideOpen(s.level, x, y, z)
	if !ok {
		return "nobody can stand beside it"
	}
	s.MainSettlement.Tasks.AddTask(&task.Task{
		Action: task_requests.HelmAction, X: x, Y: y, Z: z, Escalated: true,
		Data: task_requests.HelmRequest{X: x, Y: y, Z: z, AX: ax, AY: ay},
	})
	line := "Someone goes to take the helm." // DRAFT
	if why := s.wm.claimWhy(loc, ms); why != "" {
		line += fmt.Sprintf(" The ship is not yours yet: %s.", why) // DRAFT
	}
	message.AddMessage(line)
	return ""
}

// besideOrder is the order the tiles round a tile are tried in: the four
// sides, then the corners.
var besideOrder = [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}}

// besideOpen is an open tile beside (x, y, z) a walker can stand on.
func besideOpen(level *world.Level, x, y, z int) (int, int, bool) {
	for _, d := range besideOrder {
		if isStandable(level, x+d[0], y+d[1], z) {
			return x + d[0], y + d[1], true
		}
	}
	return 0, 0, false
}
