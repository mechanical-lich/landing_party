package game

import (
	"fmt"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/state"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// Remote command's switching (docs/brainstorm/remote_command_plan.md,
// "Switching"): the dashboard's Colonies tab lists every world the player
// has people on, each row opening it, and Tab on a level cycles the ship and
// each of those worlds in the same fixed order.

// colonyRow is one world the player has people on.
type colonyRow struct {
	ID, Name, Kind string
	Headcount      int
	ShipHere       bool // a ship of the player's is over it
	Frozen         bool // past the loaded-planet cap: not simulated until viewed
}

// colonies lists the worlds with at least one of the player's colony
// workers (staffedWorld), by name then ID: the colonies list's order and the
// cycle key's.
func (wm *WorldManager) colonies() []colonyRow {
	c := wm.Campaign
	var out []colonyRow
	for id, loc := range c.Locations {
		if !loc.HasSite() || !wm.staffedWorld(id) {
			continue
		}
		r := colonyRow{ID: id, Name: loc.Name, Kind: kindLabel(loc), ShipHere: c.ShipAt(campaign.OwnerPlayer, id)}
		if ms := wm.loaded[id]; ms != nil {
			r.Headcount = countLevelColonists(ms.level, ms.colonyName())
		} else {
			r.Headcount, r.Frozen = loc.Colonists, true
		}
		out = append(out, r)
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Name != out[b].Name {
			return out[a].Name < out[b].Name
		}
		return out[a].ID < out[b].ID
	})
	return out
}

// colonyLabel is a colonies-list row.
func colonyLabel(r colonyRow) string {
	s := fmt.Sprintf("%s (%s) — %d crew", r.Name, r.Kind, r.Headcount) // DRAFT
	if r.ShipHere {
		s += "  [ship here]" // DRAFT
	}
	if r.Frozen {
		s += "  [frozen]" // DRAFT
	}
	return s
}

// openColony opens a colonies-list or cycle-key stop: "" is the ship in view, any
// other ID that world's level (ViewLocation; the world in orbit is entered
// as To Site does). The ship does not move and no fuel is spent.
func (wm *WorldManager) openColony(id string) (*MainState, error) {
	if id == "" {
		return wm.EnterShip()
	}
	if shipID, ok := shipOfStop(id); ok {
		return wm.enterShipByID(shipID) // a ship's stop (stage 2): it comes into view
	}
	return wm.ViewLocation(id)
}

// nextColony is the cycle key's next stop after the level s: the ship in view first
// (with more than one ship, each ship in the list's order: shipStops; none
// with no ship left), then
// each colony in colonies order, wrapping round. A level not in the cycle
// (the orbited site with nobody on it) goes to the ship in view. ok is false
// when there is nowhere else to go.
func (wm *WorldManager) nextColony(s *MainState) (id string, ok bool) {
	stops := wm.shipStops()
	for _, r := range wm.colonies() {
		stops = append(stops, r.ID)
	}
	if len(stops) == 0 {
		return "", false // no ship, and nobody on any world
	}
	at := -1
	shipAt, onShip := wm.shipStopOf(s)
	for i, st := range stops {
		if (onShip && st == shipAt) || (!wm.isShipState(s) && st == s.locationID && st != "") {
			at = i
		}
	}
	next := stops[(at+1)%len(stops)]
	if at < 0 && wm.manyShips() {
		next = shipStop(wm.view.ship) // off the cycle: back to the ship in view
	}
	if at >= 0 && stops[at] == next {
		return "", false
	}
	return next, true
}

// cycleColony is the cycle key on a level: leave it as the Dashboard button
// does and open the next stop.
func (s *MainState) cycleColony() {
	if s.wm == nil || !s.wm.remoteCommand() {
		return
	}
	id, ok := s.wm.nextColony(s)
	if !ok {
		message.PostMessage("Ship", "No colonies to switch to.") // DRAFT
		return
	}
	if s.rogueEntity != nil {
		s.exitRogueMode()
	}
	s.leaveLevel()
	ms, err := s.wm.openColony(id)
	if err != nil {
		// The level is already left: fall back to the dashboard.
		s.next = NewDashboardState(s.campaign, s.wm)
		s.done = true
		message.PostMessage("Ship", "Switch failed: "+err.Error()) // DRAFT
		return
	}
	s.next = ms
	s.done = true
}

// coloniesPanel is the dashboard's Colonies tab.
type coloniesPanel struct {
	campaign *campaign.Campaign
	wm       *WorldManager
	list     *minui.ListBox
	rows     []colonyRow
	status   string
	pending  state.StateInterface
}

func newColoniesPanel(c *campaign.Campaign, wm *WorldManager) *coloniesPanel {
	p := &coloniesPanel{campaign: c, wm: wm}
	cfg := config.Global()
	p.list = minui.NewListBox("dash_colonies_list", nil)
	p.list.SetBounds(minui.Rect{X: 20, Y: dashContentTop + 40, Width: 560, Height: cfg.ScreenHeight - dashContentTop - 120})
	p.list.Layout()
	p.list.OnSelect = func(idx int, _ string) { p.open(idx) }
	p.refresh()
	return p
}

func (p *coloniesPanel) refresh() {
	p.rows = p.wm.colonies()
	labels := make([]string, 0, len(p.rows))
	for _, r := range p.rows {
		labels = append(labels, colonyLabel(r))
	}
	if len(labels) == 0 {
		labels = []string{"(no colonies yet: beam crew down to found one)"} // DRAFT
		if p.wm.noShipLeft() {
			labels = []string{"(nobody on any world)"} // DRAFT
		}
	}
	p.list.SetItems(labels)
	p.list.SelectedIndex = -1
}

// open views row idx's world.
func (p *coloniesPanel) open(idx int) {
	if idx < 0 || idx >= len(p.rows) {
		return
	}
	ms, err := p.wm.openColony(p.rows[idx].ID)
	if err != nil {
		p.status = "View failed: " + err.Error()
		return
	}
	p.pending = ms
}

func (p *coloniesPanel) Enter()  { p.status = ""; p.refresh() }
func (p *coloniesPanel) Update() { p.list.Update() }

func (p *coloniesPanel) Draw(screen *ebiten.Image) {
	mlge_text.Draw(screen, "Colonies", 18, 20, dashContentTop+10, dashTitleColor) // DRAFT
	p.list.Draw(screen)
	x, w, maxY := 600, config.Global().ScreenWidth-620, config.Global().ScreenHeight-90
	help := "Click a colony to open it. The ship stays where it is: beaming and the ship's hold stay with the ship. On a level, Tab cycles the ship and your colonies." // DRAFT
	if p.wm.manyShips() {
		help = "Click a colony to open it. Ships stay where they are: beaming and each ship's hold stay with that ship, over the world it is over. On a level, Tab cycles your ships and your colonies." // DRAFT
	}
	if p.wm.noShipLeft() {
		help = "Click a colony to open it. You have no ship: nobody and nothing can be beamed until a colony builds one at a shipyard. On a level, Tab cycles your colonies." // DRAFT
	}
	y := drawWrappedClip(screen, help, 13, x, dashContentTop+40, w, 18, maxY, dashBodyColor) + 10
	y = drawWrappedClip(screen, fmt.Sprintf("At most %d worlds stay loaded. A frozen colony stands still until you open it, and opening it freezes the one left longest.", maxLoadedPlanets()), 13, x, y, w, 18, maxY, dashBodyColor) + 10 // DRAFT
	if p.status != "" {
		drawWrappedClip(screen, p.status, 13, x, y, w, 18, maxY, dashLockedColor)
	}
}

func (p *coloniesPanel) Transition() state.StateInterface {
	t := p.pending
	p.pending = nil
	return t
}
