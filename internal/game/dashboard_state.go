package game

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/mlge/state"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// dashContentTop is the Y below which tab panels draw their content; above it is
// the tab bar + info line.
const dashContentTop = 78

// dashboardPanel is one tab's content. It draws inside the content region below
// the tab bar, updates while it's the active tab, and may request a full state
// transition (e.g. the Star Map opening the classic screen, or Resume/Land)
// which the Dashboard performs on its behalf.
type dashboardPanel interface {
	Enter()                           // called when the tab becomes active — refresh data
	Update()                          // per-frame while active
	Draw(screen *ebiten.Image)        // draw the content region
	Transition() state.StateInterface // non-nil ⇒ Dashboard swaps to it, then clears it
}

type dashTab struct {
	id    string
	label string
	panel dashboardPanel
}

// DashboardState is the campaign hub, rendered as a tabbed workspace: a tab bar
// switches between Star Map, Crew, Global Inventory, Quests, and Encyclopedia
// panels, with Return-to-Ship/Site and Save as persistent toolbar actions. It
// replaces the overloaded single-screen overworld as the in-game entry point.
type DashboardState struct {
	campaign *campaign.Campaign
	wm       *WorldManager

	tabs   []dashTab
	tabBar *minui.TabBar
	active int

	returnShipBtn *minui.Button
	returnSiteBtn *minui.Button
	saveBtn       *minui.Button

	// storageInspector is the shared beam-resources modal, hosted here so it
	// overlays the whole dashboard; the Inventory tab opens it.
	storageInspector *StorageInspectorModal
	inspectorWasOpen bool

	// ships is how many the player had when the tabs were made: with one
	// gone since, or the first one gained, the dashboard is made again.
	ships int

	status string
	done   bool
	next   state.StateInterface
}

func NewDashboardState(c *campaign.Campaign, wm *WorldManager) *DashboardState {
	d := &DashboardState{campaign: c, wm: wm, ships: len(wm.ships)}
	d.storageInspector = newStorageInspectorModal(wm)

	panels := []struct {
		id, label string
		panel     dashboardPanel
	}{
		{"starmap", "Star Map", newStarMapPanel(c, wm)},
		{"crew", "Crew", newCrewPanel(c, wm)},
		{"inventory", "Global Inventory", newGlobalInvPanel(c, wm, d.storageInspector)},
		{"quests", "Quests", newQuestsPanel(c, wm)},
		{"encyclopedia", "Encyclopedia", newEncyclopediaPanel(c, wm)},
		{"legends", "Legends", newLegendsPanel(c)},
		{"factions", "Factions", newFactionsPanel(c, wm, d)},
	}

	if wm.remoteCommand() {
		// Remote command: every world the player has people on (last, so the
		// other tabs keep their places).
		panels = append(panels, struct {
			id, label string
			panel     dashboardPanel
		}{"colonies", "Colonies", newColoniesPanel(c, wm)}) // DRAFT
	}
	if len(wm.ships) > 0 {
		// The player's ships (multiple ships stage 2): every run with a
		// ship, after the others.
		panels = append(panels, struct {
			id, label string
			panel     dashboardPanel
		}{"ships", "Ships", newShipsPanel(c, wm)}) // DRAFT
	}

	cfg := config.Global()
	sw := cfg.ScreenWidth
	d.tabBar = minui.NewTabBar("dash_tabs", minui.Rect{X: 16, Y: 6, Width: sw - 20, Height: 40}, minui.TabsTop)
	d.tabBar.Style.ActiveFill = color.RGBA{6, 8, 16, 255} // = page bg, so the active tab opens into the page
	d.tabBar.Style.FontSize = 15
	for _, p := range panels {
		d.tabs = append(d.tabs, dashTab{id: p.id, label: p.label, panel: p.panel})
		d.tabBar.AddTab(p.id, p.label)
	}
	d.tabBar.OnChange = func(id string) { d.selectTabByID(id) }

	d.saveBtn = minui.NewButton("dash_save", "Save")
	d.saveBtn.SetPosition(sw-110, 8)
	d.saveBtn.SetSize(90, 34)
	d.saveBtn.OnClick = d.save

	// To Ship and To Site sit on the info line, under the tab bar's right
	// end, which the tabs (eight with remote command's Colonies) reach.
	d.returnShipBtn = minui.NewButton("dash_return_ship", "To Ship")
	d.returnShipBtn.SetPosition(sw-110-106, 48)
	d.returnShipBtn.SetSize(100, 26)
	d.returnShipBtn.OnClick = d.returnToShip

	d.returnSiteBtn = minui.NewButton("dash_return_site", "To Site")
	d.returnSiteBtn.SetPosition(sw-110-106-106, 48)
	d.returnSiteBtn.SetSize(100, 26)
	d.returnSiteBtn.OnClick = d.returnToSite

	if len(d.tabs) > 0 {
		d.tabs[0].panel.Enter()
	}
	if wm.noShipLeft() && wm.remoteCommand() {
		d.tabBar.SetActive("colonies") // the run is its colonies
		d.selectTabByID("colonies")
	}
	return d
}

func (d *DashboardState) selectTab(i int) {
	if i < 0 || i >= len(d.tabs) || i == d.active {
		return
	}
	d.active = i
	d.status = ""
	d.tabs[i].panel.Enter()
}

func (d *DashboardState) selectTabByID(id string) {
	for i := range d.tabs {
		if d.tabs[i].id == id {
			d.selectTab(i)
			return
		}
	}
}

func (d *DashboardState) returnToShip() {
	ms, err := d.wm.EnterShip()
	if err != nil {
		d.status = "Board failed: " + err.Error()
		return
	}
	d.next = ms
	d.done = true
}

func (d *DashboardState) returnToSite() {
	if d.wm.noShipLeft() {
		d.returnToColony()
		return
	}
	if d.wm.Current() == nil {
		d.status = d.wm.NoSiteReason()
		return
	}
	ms, err := d.wm.EnterCurrent()
	if err != nil {
		d.status = "Resume failed: " + err.Error()
		return
	}
	d.next = ms
	d.done = true
}

// returnToColony is To Site with no ship left: the colony last on screen.
func (d *DashboardState) returnToColony() {
	id := d.wm.lastColony()
	if id == "" {
		d.status = noShipLine
		return
	}
	ms, err := d.wm.ViewLocation(id)
	if err != nil {
		d.status = "View failed: " + err.Error()
		return
	}
	d.next = ms
	d.done = true
}

func (d *DashboardState) save() {
	if err := d.wm.SaveCampaign(d.wm.Current()); err != nil {
		d.status = "Save failed: " + err.Error()
	} else {
		d.status = "Expedition saved."
		if d.wm.Current() != nil {
			d.wm.Current().saveNamesDirty = true // refresh the HUD list on return
		}
	}
}

// fuelAvailable is the fuel in the hold of the ship in view.
func (d *DashboardState) fuelAvailable() int {
	sh := d.wm.viewedShip()
	return storage.CountResource(
		storage.ShipProvider{Level: sh.level()},
		[]string{sh.name()},
		"fuel",
	)
}

func (d *DashboardState) Update() state.StateInterface {
	tutorialFrameDash(d)
	if d.wm != nil {
		d.wm.stepDashboardFrame()
		if e := d.wm.takeEnd(); e != nil {
			d.next = e
			d.done = true
			return d.next
		}
		d.wm.host = nil
		if n := len(d.wm.ships); n < d.ships || d.ships == 0 && n > 0 {
			d.next = NewDashboardState(d.campaign, d.wm)
			d.done = true
			return d.next
		}
		if t := d.wm.updatePopup(); t != nil {
			d.next = t
			d.done = true
			return d.next
		}
		if d.wm.PopupUp() {
			return d.next // the popup has the input
		}
	}
	// The beam-resources modal takes full input priority while open.
	if d.storageInspector.Visible {
		d.storageInspector.Update()
		d.inspectorWasOpen = true
		return d.next
	}
	if d.inspectorWasOpen {
		// Modal just closed — refresh the active panel so beamed totals update.
		d.inspectorWasOpen = false
		if d.active >= 0 && d.active < len(d.tabs) {
			d.tabs[d.active].panel.Enter()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && !shiplessRun() {
		if d.wm.Current() != nil || d.wm.noShipLeft() {
			d.returnToSite()
		} else {
			d.returnToShip()
		}
		return d.next
	}

	d.tabBar.Update()
	if !shiplessRun() {
		// An observer run has no ship to board or orbit: View is the way down.
		// With none left, To Site opens the colony last on screen.
		d.returnSiteBtn.SetEnabled(d.wm.Current() != nil || d.wm.noShipLeft() && d.wm.lastColony() != "")
		if !d.wm.noShipLeft() {
			d.returnShipBtn.Update()
		}
		d.returnSiteBtn.Update()
	}
	d.saveBtn.Update()

	if d.active >= 0 && d.active < len(d.tabs) {
		p := d.tabs[d.active].panel
		p.Update()
		if t := p.Transition(); t != nil {
			d.next = t
			d.done = true
		}
	}
	return d.next
}

func (d *DashboardState) Draw(screen *ebiten.Image) {
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
	cfg := config.Global()
	screen.Fill(color.RGBA{6, 8, 16, 255})

	d.tabBar.Draw(screen)
	if !shiplessRun() {
		if !d.wm.noShipLeft() {
			d.returnShipBtn.Draw(screen)
		}
		d.returnSiteBtn.Draw(screen)
	}
	d.saveBtn.Draw(screen)

	info := d.headerLine()
	mlge_text.Draw(screen, info, 14, 20, 56, color.RGBA{160, 185, 215, 255})

	if d.active >= 0 && d.active < len(d.tabs) {
		d.tabs[d.active].panel.Draw(screen)
	}

	if d.status != "" {
		mlge_text.Draw(screen, d.status, 13, 20, cfg.ScreenHeight-30, color.RGBA{230, 160, 90, 255})
	}
	// The food line (farming, stage 1): grown against eaten, and why the
	// vats are not growing when they are not (amber then).
	if line := d.wm.dashFoodLine(); line != "" {
		c := color.RGBA{150, 190, 160, 255}
		if strings.Contains(line, "(") {
			c = color.RGBA{230, 190, 110, 255}
		}
		mlge_text.Draw(screen, line, 12, 20, cfg.ScreenHeight-15, c)
	}
	// The mission (expedition plan, stage 3): one sentence of story,
	// bottom right; what the crew were sent to do, or what they found.
	if line := missionLine(d.campaign); line != "" && !observerRun() && !spreadRun() {
		w, _ := mlge_text.Measure(line, 12)
		mlge_text.Draw(screen, line, 12, cfg.ScreenWidth-14-int(w), cfg.ScreenHeight-15, missionColor) // DRAFT
	}
	d.storageInspector.Draw(screen)
	d.drawNotifications(screen)
	tutorialDraw(screen)
	d.wm.drawPopup(screen)
	minui.FlushOverlays(screen)
}

// drawNotifications lists what background levels have been up to, newest at the
// bottom, above the status line.
func (d *DashboardState) drawNotifications(screen *ebiten.Image) {
	cfg := config.Global()
	recent := d.wm.RecentNotifications(3)
	for i, n := range recent {
		y := cfg.ScreenHeight - 30 - (len(recent)-i)*16
		mlge_text.Draw(screen, notificationLine(n), 12, 20, y, color.RGBA{170, 190, 210, 255})
	}
}

func (d *DashboardState) Done() bool { return d.done }

// expeditionLine is the dashboard header's word on an observer run's
// expedition fleet: where it is and its fuel.
func expeditionLine(c *campaign.Campaign) string {
	f := c.Expedition()
	if f == nil {
		return "expedition lost"
	}
	name := func(id string) string {
		if loc := c.Locations[id]; loc != nil {
			return loc.Name
		}
		return id
	}
	if f.Landed() {
		return fmt.Sprintf("expedition on %s, fuel %d", name(f.LandedID), f.Presence.Fuel)
	}
	return fmt.Sprintf("expedition bound for %s, fuel %d", name(f.ToID), f.Presence.Fuel)
}

// headerText is the dashboard's header line: the ship in view's name (with
// more than one), fuel, shield, the date and where it is; short gives its
// journey's short form.
func (d *DashboardState) headerText(short bool) string {
	if d.wm.noShipLeft() {
		return fmt.Sprintf("No ship      Star Date: %d", d.campaign.Day()) // DRAFT
	}
	sh := d.wm.viewedShip()
	site := "in transit"
	if sh.record().InTransit() {
		site = d.wm.transitLine()
		if short {
			site = d.wm.shortTransitLine() // the header's room (stage 4's fix)
		}
	} else if loc := d.wm.orbitLocation(); loc != nil && d.wm.Current() != nil {
		site = "in orbit: " + loc.Name // its place, or a ship's deck there
	} else if place := d.campaign.ShipLocation(sh.record()); d.campaign.ShipAdrift(sh.record()) {
		site = "ADRIFT: " + place.Name + " — choose a destination"
	}
	// Fuel, then the damaged opening's drive (opening.go) or a worn one
	// (ship_posts.go), life support while worn (life_support.go), the
	// transit shield (FTL plan, stage 4).
	parts := []string{fmt.Sprintf("Fuel: %d", d.fuelAvailable())}
	if l := d.wm.apartLine(nil); l != "" {
		parts = append([]string{l}, parts...) // a ship of the player's coming apart (ship_lost.go)
	}
	if sh.hasShieldRun() {
		if dl := sh.driveHeader(); dl != "" {
			parts = append(parts, dl)
		}
	}
	if al := sh.airHeader(); al != "" {
		parts = append(parts, al)
	}
	if sh.hasShieldRun() {
		parts = append(parts, fmt.Sprintf("Shield: %d (%s)", sh.shieldCondition(), sh.shieldBand())) // DRAFT
	}
	parts = append(parts, fmt.Sprintf("Star Date: %d", d.campaign.Day()), site)
	info := strings.Join(parts, "      ")
	if d.wm.manyShips() {
		info = sh.title() + "      " + info // which ship the header is (stage 2) DRAFT
	}
	if observerRun() {
		info = fmt.Sprintf("OBSERVER      Star Date: %d      %s", d.campaign.Day(), expeditionLine(d.campaign))
	} else if spreadRun() {
		info = fmt.Sprintf("Star Date: %d      %s", d.campaign.Day(), raceLine(d.campaign)) // DRAFT
	}
	return info
}

// headerLine is headerText fitted to the room left of To Site and To Ship
// (or of Save, in a run with no ship): the full line if it fits, else the
// journey's short form, else that cut short with an ellipsis. The full
// journey line stays on the Star Map's foot and its In transit panel.
func (d *DashboardState) headerLine() string {
	room := d.headerRoom()
	info := d.headerText(false)
	if w, _ := mlge_text.Measure(info, 14); int(w) <= room {
		return info
	}
	return mlge_text.Truncate(d.headerText(true), 14, room)
}

// headerRoom is the header's width: from its left edge to a gap before To
// Site (Save in a run with no ship, where To Site is not drawn).
func (d *DashboardState) headerRoom() int {
	right, _ := d.saveBtn.GetAbsolutePosition()
	if !shiplessRun() {
		right, _ = d.returnSiteBtn.GetAbsolutePosition()
	}
	return right - 20 - 12
}
