package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/scenario"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/state"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// starMapPanel is the visual star map: discovered locations are drawn as
// procedural icons at their X/Y coordinates on a pan/zoom canvas. Clicking (or
// list-selecting) a location shows its fuel cost and enables Travel; once in
// orbit the crew lists let you beam colonists between ship and surface.
type starMapPanel struct {
	// conditions caches each site's condition line (site_condition.go).
	conditions map[string]string
	// planPicked is the person last picked planetside (pickPlanetside).
	planPicked *ecs.Entity
	campaign   *campaign.Campaign
	wm         *WorldManager

	// Canvas rect (content region above the bottom control strip).
	canvasX, canvasY, canvasW, canvasH int

	// World-space camera: (camX,camY) is the world point at the canvas centre;
	// zoom is screen pixels per world unit.
	camX, camY, zoom float64
	fitZoom          float64 // base fit-to-all zoom, reused for Locate framing
	inited           bool

	// drag state
	dragging         bool
	dragMoved        bool
	lastMX, lastMY   int
	pressMX, pressMY int

	locList  *minui.ListBox
	locIDs   []string
	shipList *minui.ListBox
	planList *minui.ListBox
	shipEnts []*ecs.Entity
	planEnts []*ecs.Entity
	// listLit is how many gates were lit when the list was last built: a
	// gate lit while the Star Map is open (its controls repaired on a
	// staffed world) rebuilds it, so the gates it revealed are listed and
	// the jumps priced.
	listLit int

	locateBtn   *minui.Button
	travelBtn   *minui.Button
	viewBtn     *minui.Button
	scanBtn     *minui.Button
	pauseBtn    *minui.Button
	beamDownBtn *minui.Button
	// enviroToggle is "Beam down in enviro gear" (enviro_outfit_plan.md,
	// decision 4), under the On Ship list, on a ship with a suit locker.
	enviroToggle *minui.Toggle
	beamUpBtn    *minui.Button
	// podsBtn is All to pods (FTL plan, stage 1): everyone aboard to a free
	// stasis pod. Shown on a run with pods.
	podsBtn *minui.Button
	// nextShipBtn selects the next of the player's ships, with more than
	// one (multiple ships stage 3, starmap_ships.go).
	nextShipBtn *minui.Button
	// The route orders (stage 6, starmap_route.go); addingStop while the
	// travel window chooses a stop's mode rather than a journey's.
	addStopBtn, returnBtn, clearRouteBtn *minui.Button
	addingStop                           bool

	// The travel modal (FTL plan, stage 2): both modes for the selected
	// destination, each with its fuel, days and warning. travelTo is the
	// destination it was opened for; ftlArmed is set by a first FTL click
	// with people awake (the second click jumps).
	travelModal  *minui.Modal
	tmFTL        *minui.Label
	tmShield     *minui.Label
	tmAwake      *minui.Label
	tmRegular    *minui.Label
	tmFTLBtn     *minui.Button
	tmRegularBtn *minui.Button
	travelOpen   bool
	travelTo     string
	ftlArmed     bool

	status  string
	pending state.StateInterface

	// travelLock is why the selected destination cannot be jumped to during the
	// tutorial ("" when it can). Refreshed each frame from the campaign; it
	// disables the Travel button and is drawn under the fuel line.
	travelLock string

	scanModal  *minui.Modal
	scanLabel  *minui.Label
	scanLabel2 *minui.Label
	scanOkBtn  *minui.Button
	scanOpen   bool

	// Scanner state, refreshed on Enter/scan/travel (not per frame) — it only
	// changes on research or a config edit, both of which route through
	// refreshLocations.
	scanLevel int
	scanCost  int
	// scanHover: the cursor is over Scan, so the canvas draws the range.
	scanHover bool
	// backdrop is the galaxy haze, built once per campaign.
	backdrop    []campaign.BackdropStar
	backdropFor *campaign.Campaign
}

func newStarMapPanel(c *campaign.Campaign, wm *WorldManager) *starMapPanel {
	p := &starMapPanel{campaign: c, wm: wm, zoom: 1}
	cfg := config.Global()
	sw, sh := cfg.ScreenWidth, cfg.ScreenHeight

	p.canvasX = 0
	p.canvasY = dashContentTop
	p.canvasW = sw
	p.canvasH = sh - dashContentTop - 210

	listY := sh - 188
	btnY := sh - smButtonRowFromBottom

	p.locList = minui.NewListBox("sm_locs", nil)
	p.locList.SetBounds(minui.Rect{X: 20, Y: listY, Width: 300, Height: 116})
	p.locList.Layout()
	p.locList.OnSelect = func(idx int, _ string) {} // selection read via SelectedIndex

	p.shipList = minui.NewListBox("sm_ship", nil)
	p.shipList.SetBounds(minui.Rect{X: 340, Y: listY, Width: 250, Height: 94})
	p.shipList.Layout()

	p.enviroToggle = minui.NewToggle("sm_enviro", "Beam down in enviro gear") // DRAFT
	tw, th, fs := 250, 20, 12
	p.enviroToggle.GetStyle().Width, p.enviroToggle.GetStyle().Height, p.enviroToggle.GetStyle().FontSize = &tw, &th, &fs
	p.enviroToggle.GetStyle().Padding = minui.NewEdgeInsets(2)
	p.enviroToggle.SetPosition(340, listY+96)
	p.enviroToggle.Layout()
	p.enviroToggle.On = !wm.beamBare
	p.enviroToggle.OnChange = func(on bool) { p.wm.beamBare = !on }

	p.planList = minui.NewListBox("sm_plan", nil)
	p.planList.SetBounds(minui.Rect{X: 610, Y: listY, Width: 250, Height: 116})
	p.planList.Layout()

	p.locateBtn = minui.NewButton("sm_locate", "Locate")
	p.locateBtn.SetPosition(20, btnY)
	p.locateBtn.SetSize(100, 30)
	p.locateBtn.OnClick = p.locate

	p.travelBtn = minui.NewButton("sm_travel", "Travel Here")
	p.travelBtn.SetPosition(128, btnY)
	p.travelBtn.SetSize(130, 30)
	p.travelBtn.OnClick = p.travel

	// View opens the selected planet's level, wherever the ship is
	// (observer mode v2, view.go).
	p.viewBtn = minui.NewButton("sm_view", "View")
	p.viewBtn.SetPosition(264, btnY)
	p.viewBtn.SetSize(68, 30)
	p.viewBtn.OnClick = p.view

	p.beamDownBtn = minui.NewButton("sm_beam_down", "Beam Down  v")
	p.beamDownBtn.SetPosition(340, btnY)
	p.beamDownBtn.SetSize(250, 30)
	p.beamDownBtn.OnClick = p.beamDown

	p.beamUpBtn = minui.NewButton("sm_beam_up", "Beam Up  ^")
	p.beamUpBtn.SetPosition(610, btnY)
	p.beamUpBtn.SetSize(250, 30)
	p.beamUpBtn.OnClick = p.beamUp

	p.podsBtn = minui.NewButton("sm_pods", "All to pods") // DRAFT
	p.podsBtn.SetPosition(750, listY-20)
	p.podsBtn.SetSize(110, 18)
	p.podsBtn.OnClick = p.allToPods

	p.scanBtn = minui.NewButton("sm_scan", "Scan")
	p.scanBtn.SetPosition(880, btnY)
	p.scanBtn.SetSize(120, 30)
	p.scanBtn.OnClick = p.scan

	p.pauseBtn = minui.NewButton("sm_pause", "")
	p.pauseBtn.SetPosition(1008, btnY)
	p.pauseBtn.SetSize(130, 30)
	p.pauseBtn.OnClick = p.togglePause
	p.syncPauseBtn()

	p.buildShipControls()
	p.buildTravelModal(sw, sh)

	p.scanModal = minui.NewModal("sm_scan_result", "Scan Report", 480, 170)
	p.scanModal.SetPosition((sw-480)/2, (sh-170)/2)
	p.scanModal.OnClose = func() { p.scanOpen = false }
	p.scanLabel = minui.NewLabel("sm_scan_l1", "")
	p.scanLabel.SetSize(440, 22)
	p.scanLabel.SetPosition(24, 18)
	p.scanModal.AddChild(p.scanLabel)
	p.scanLabel2 = minui.NewLabelWithColor("sm_scan_l2", "", color.RGBA{170, 190, 220, 255})
	p.scanLabel2.SetSize(440, 22)
	p.scanLabel2.SetPosition(24, 52)
	p.scanModal.AddChild(p.scanLabel2)
	p.scanOkBtn = minui.NewButton("sm_scan_ok", "Ok")
	p.scanOkBtn.SetPosition(190, 100)
	p.scanOkBtn.SetSize(100, 28)
	p.scanOkBtn.OnClick = p.closeScanModal
	p.scanModal.AddChild(p.scanOkBtn)
	p.scanModal.SetVisible(false)

	p.refreshLocations()
	p.refreshCrew()
	return p
}

// ---- data ----

func (p *starMapPanel) refreshLocations() {
	// Remember the selected location by ID: MapLocations comes from a Go
	// map (random order), so we sort for a stable list and restore selection by
	// identity rather than index — otherwise a refresh (e.g. after a scan) would
	// silently jump the selection to a different location.
	prevID := ""
	if i := p.locList.SelectedIndex; i >= 0 && i < len(p.locIDs) {
		prevID = p.locIDs[i]
	}

	locs := p.campaign.MapLocations()
	noShip := p.wm.noShipLeft()
	sort.Slice(locs, func(a, b int) bool {
		if noShip {
			// No distance to go: the colonies first, then by name, the
			// unidentified last.
			if ca, cb := p.wm.staffedWorld(locs[a].ID), p.wm.staffedWorld(locs[b].ID); ca != cb {
				return ca
			}
			if locs[a].Identified != locs[b].Identified {
				return locs[a].Identified
			}
			if locs[a].Name != locs[b].Name && locs[a].Identified {
				return locs[a].Name < locs[b].Name
			}
			return locs[a].ID < locs[b].ID
		}
		fa, fb := p.campaign.FuelCost(p.ship().record(), locs[a].ID), p.campaign.FuelCost(p.ship().record(), locs[b].ID)
		if fa != fb {
			return fa < fb // nearest first (current location, fuel 0, leads)
		}
		return locs[a].ID < locs[b].ID
	})

	p.locIDs = p.locIDs[:0]
	var labels []string
	for _, loc := range locs {
		p.locIDs = append(p.locIDs, loc.ID)
		tag := ""
		if spreadRun() {
			// No ship: the player's own worlds, and eggs bound for one.
			if p.campaign.HoldsSite(loc) {
				tag = "  [yours]" // DRAFT
			} else if loc.Visited && loc.HasSite() {
				tag = "  [visited]"
			}
		} else if observerRun() {
			// No ship of the player's: the expedition's whereabouts instead.
			if f := p.campaign.Expedition(); f != nil && f.Landed() && f.LandedID == loc.ID {
				tag = "  [expedition]"
			} else if f != nil && !f.Landed() && f.ToID == loc.ID {
				tag = "  [expedition bound]"
			} else if loc.Visited && loc.HasSite() {
				tag = "  [visited]"
			}
		} else if t := p.ship().transit(); t != nil && loc.ID == t.To {
			tag = "  [bound here]" // DRAFT
		} else if op := p.shipOpening(); op != nil && op.DriveDown && loc.ID == op.PartAt && loc.ID != p.shipPlace() {
			tag = "  [the drive's part]" // DRAFT
		} else if t := p.ship().transit(); t != nil && loc.ID == t.From {
			tag = "  [left]" // DRAFT
		} else if p.wm.Current() != nil && loc.ID == p.ship().orbit() {
			tag = "  [in orbit]"
		} else if s := p.campaign.DeckShip(loc); s != nil && s.Fleet != nil {
			tag = "  [held beside you]" // DRAFT
		} else if loc.Boarding != nil && loc.Boarding.Derelict {
			tag = "  [derelict, no owner]" // DRAFT
		} else if s := p.campaign.DeckShip(loc); s != nil && s.Lost {
			tag = "  [your wreck]" // DRAFT
			if s.Asleep > 0 {
				tag = fmt.Sprintf("  [yours, %d asleep]", s.Asleep) // DRAFT
			}
		} else if s := p.campaign.DeckShip(loc); s != nil && s.Wreck {
			tag = "  [wreck, no owner]" // DRAFT
		} else if loc.Boarding != nil {
			tag = "  [taken, no owner]" // DRAFT
		} else if loc.ID == p.shipPlace() && p.wm.Current() != nil {
			tag = "  [here]" // DRAFT: in orbit of a ship's deck at this place
		} else if loc.ID == p.shipPlace() && loc.Kind == campaign.AdriftKind {
			tag = "  [you are here, adrift]"
		} else if p.wm.IsLoaded(loc.ID) {
			tag = "  [crew working]"
		} else if loc.Visited {
			tag = "  [established]"
		}
		scenarioName := ""
		if config.Global().DebugShowScenarioID {
			if s := scenario.ByID(loc.ScenarioID); s != nil {
				scenarioName = " · " + s.Name
			}
		}
		if noShip {
			name := campaign.UnidentifiedName
			if loc.Identified {
				name = fmt.Sprintf("%s (%s%s)", loc.Name, kindLabel(loc), scenarioName)
			}
			labels = append(labels, name+tag+missionTag(p.campaign, loc)+factionListTag(p.campaign, loc))
			continue
		}
		if !loc.Identified {
			// Seen, not identified: where it is and what the jump costs.
			labels = append(labels, fmt.Sprintf("%s — fuel %d%s%s", campaign.UnidentifiedName, p.shownFuel(loc.ID), tag, missionTag(p.campaign, loc)))
			continue
		}
		labels = append(labels, fmt.Sprintf("%s (%s%s) — fuel %d%s%s%s", loc.Name, kindLabel(loc), scenarioName, p.shownFuel(loc.ID), tag, missionTag(p.campaign, loc), factionListTag(p.campaign, loc)))
	}
	p.locList.SetItems(labels)

	p.locList.SelectedIndex = 0
	for i, id := range p.locIDs {
		if id == prevID {
			p.locList.SelectedIndex = i
			break
		}
	}
	if len(labels) == 0 {
		p.locList.SelectedIndex = -1
	}

	// Cache the scanner state (level + fuel cost) here rather than reading it
	// per frame in Update — it only changes on research or a config edit.
	p.scanLevel = p.campaign.ScannerLevel()
	p.scanCost = p.campaign.ScanFuelCost()
	p.listLit = len(p.campaign.LitGates())
}

func (p *starMapPanel) refreshCrew() {
	p.shipEnts = p.ship().colonists()
	ship := make([]string, 0, len(p.shipEnts))
	for i, e := range p.shipEnts {
		ship = append(ship, fmt.Sprintf("%d. %s", i+1, entityDisplayName(e)))
	}
	if len(ship) == 0 {
		ship = []string{"(no colonists aboard)"}
	}
	p.shipList.SetItems(ship)

	p.planEnts = p.wm.PlanetColonists()
	plan := make([]string, 0, len(p.planEnts))
	for i, e := range p.planEnts {
		plan = append(plan, fmt.Sprintf("%d. %s", i+1, entityDisplayName(e)))
	}
	if p.wm.Current() == nil {
		plan = []string{"(not in orbit — Travel first)"}
		if p.ship().record().InTransit() {
			plan = []string{"(in transit — nothing to land on)"} // DRAFT
		} else if p.campaign.ShipAdrift(p.ship().record()) {
			plan = []string{"(adrift — nothing to land on; Travel first)"}
		}
	} else if len(plan) == 0 {
		plan = []string{"(nobody planetside)"}
	}
	p.planList.SetItems(plan)
}

func (p *starMapPanel) selectedLocation() *campaign.Location {
	i := p.locList.SelectedIndex
	if i < 0 || i >= len(p.locIDs) {
		return nil
	}
	return p.campaign.Locations[p.locIDs[i]]
}

// selectByID selects the destination row for the given location ID, if present.
func (p *starMapPanel) selectByID(id string) {
	for i, lid := range p.locIDs {
		if lid == id {
			p.locList.SelectedIndex = i
			return
		}
	}
}

// shownFuel is the fuel the list and the info panel quote for a trip to id:
// the FTL cost, or the regular-speed cost while FTL is refused (the drive is
// down), since that is the only trip the travel modal then offers.
func (p *starMapPanel) shownFuel(id string) int {
	if ftlRefuses(p.ship(), campaign.ModeFTL) != "" {
		return p.campaign.Plan(p.ship().record(), id, campaign.ModeRegular).Fuel
	}
	return p.campaign.FuelCost(p.ship().record(), id)
}

func (p *starMapPanel) fuelAvailable() int {
	return storage.CountResource(
		storage.ShipProvider{Level: p.ship().level()},
		[]string{p.ship().name()},
		"fuel",
	)
}

// ---- actions ----

func (p *starMapPanel) locate() {
	loc := p.selectedLocation()
	if loc == nil {
		return
	}
	p.camX, p.camY = loc.X, loc.Y
	// Zoom in to frame the location (never zoom back out if already closer).
	if target := clampZoom(p.fitZoom * locateZoomFactor); target > p.zoom {
		p.zoom = target
	}
}

// locateZoomFactor is how far past the fit-to-all zoom the Locate button snaps
// in on a selected location.
const locateZoomFactor = 7.0

// kindLabel is a location's kind as the Star Map lists it.
func kindLabel(loc *campaign.Location) string {
	if loc.Kind == campaign.GateKind {
		return "a gate" // DRAFT
	}
	if loc.Boarding != nil && loc.Boarding.Derelict {
		return "its deck" // DRAFT: a derelict adrift's deck, beside its place
	}
	if loc.Boarding != nil {
		return "a ship" // DRAFT: a ship's deck (decision 12)
	}
	if loc.Kind == campaign.DriftKind {
		return "adrift" // DRAFT: a derelict's place (getting_a_ship_plan.md, stage 3)
	}
	for _, f := range loc.Fixtures {
		if f.Kind == campaign.GateControlsKind {
			return loc.Kind + ", a gate's controls" // DRAFT
		}
	}
	return loc.Kind
}

// clusterBoundaryPad is the screen-pixel margin added to the cluster boundary
// so edge sites (and their icons) sit comfortably inside it.
const clusterBoundaryPad = 48

// clusterBounds returns the world-space centre and radius of a circle enclosing
// all identified sites (ok=false if there are none). Centred on the
// cluster — not the ship — so it hugs the sites wherever the ship is.
func (p *starMapPanel) clusterBounds() (cx, cy, radius float64, ok bool) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	n := 0
	for _, id := range p.locIDs {
		loc := p.campaign.Locations[id]
		if loc == nil || !loc.Identified {
			continue
		}
		minX, maxX = math.Min(minX, loc.X), math.Max(maxX, loc.X)
		minY, maxY = math.Min(minY, loc.Y), math.Max(maxY, loc.Y)
		n++
	}
	if n == 0 {
		return 0, 0, 0, false
	}
	cx, cy = (minX+maxX)/2, (minY+maxY)/2
	for _, id := range p.locIDs {
		loc := p.campaign.Locations[id]
		if loc == nil || !loc.Identified {
			continue
		}
		if d := math.Hypot(loc.X-cx, loc.Y-cy); d > radius {
			radius = d
		}
	}
	return cx, cy, radius, true
}

// refreshTravelLock re-reads the tutorial's Travel lock for the selected row and
// enables the Travel button accordingly.
// travelBlockReason says why the ship cannot jump to loc: the tutorial's lock,
// or the Wreck Site having nothing to orbit. "" means it can.
func (p *starMapPanel) travelBlockReason(loc *campaign.Location) string {
	if loc == nil {
		return ""
	}
	if loc.Kind == campaign.AdriftKind && loc.ID != p.shipPlace() {
		return "The Wreck Site is empty space: nothing to orbit or land on."
	}
	return p.campaign.TutorialTravelLock(p.ship().record(), loc.ID)
}

func (p *starMapPanel) refreshTravelLock() {
	if p.ship().record().InTransit() {
		// Under way: no destination to choose, the button is the fast
		// forward (journey.go). With nobody to play with it runs by itself.
		p.travelLock = ""
		switch {
		case p.wm.AutoForward():
			p.travelBtn.Text = "Fast forwarding" // DRAFT
			p.travelBtn.SetEnabled(false)
		case p.wm.fastForward:
			p.travelBtn.Text = "Normal speed" // DRAFT
			p.travelBtn.SetEnabled(true)
		default:
			p.travelBtn.Text = "Fast forward" // DRAFT
			p.travelBtn.SetEnabled(true)
		}
		return
	}
	prev := p.travelLock
	p.travelLock = p.travelBlockReason(p.selectedLocation())
	p.travelBtn.SetEnabled(p.travelLock == "")
	// The button itself says it is locked, and the reason lands on the status
	// line the moment a locked row is picked, so the player sees why where they
	// are looking rather than only in the info column.
	if p.travelLock != "" {
		p.travelBtn.Text = "Travel locked"
		if prev != p.travelLock {
			p.status = p.travelLock
		}
	} else if sel := p.selectedLocation(); sel != nil && !sel.Identified {
		p.travelBtn.Text = "Jump Blind" // DRAFT
	} else if sel != nil && p.campaign.GateJump(p.ship().record(), sel.ID) {
		p.travelBtn.Text = "Gate Jump" // DRAFT
	} else {
		p.travelBtn.Text = "Travel Here"
	}
}

// centerOn scrolls the canvas so loc sits at its centre, zooming in to the
// Locate framing if the view is wider than that.
func (p *starMapPanel) centerOn(loc *campaign.Location) {
	if loc == nil {
		return
	}
	p.camX, p.camY = loc.X, loc.Y
	if target := clampZoom(p.fitZoom * locateZoomFactor); target > p.zoom {
		p.zoom = target
	}
}

// rowRect returns the on-screen rectangle of the destination row for id, if
// that row is listed and scrolled into view.
func (p *starMapPanel) rowRect(id string) (minui.Rect, bool) {
	idx := -1
	for i, lid := range p.locIDs {
		if lid == id {
			idx = i
		}
	}
	if idx < 0 {
		return minui.Rect{}, false
	}
	content := minui.GetContentBounds(p.locList.GetBounds(), p.locList.GetComputedStyle())
	const rowH = 20 // minui.ListBox's item height
	y := content.Y + idx*rowH
	if y+rowH > content.Y+content.Height {
		return minui.Rect{}, false
	}
	return minui.Rect{X: content.X, Y: y, Width: content.Width, Height: rowH}, true
}

// view opens the selected planet's level (view.go).
func (p *starMapPanel) view() {
	if !p.wm.viewOffered() {
		return
	}
	loc := p.selectedLocation()
	if !loc.HasSite() {
		p.status = "Nothing to view there."
		return
	}
	if !p.wm.canView(loc) {
		if spreadRun() {
			p.status = "Beyond your reach." // DRAFT
		} else {
			p.status = "None of your people are there. The ship has to go." // DRAFT
			if p.wm.noShipLeft() {
				p.status = "None of your people are there, and there is no ship to take them." // DRAFT
			}
		}
		return
	}
	ms, err := p.wm.ViewLocation(loc.ID)
	if err != nil {
		p.status = "View failed: " + err.Error()
		return
	}
	p.pending = ms
}

func (p *starMapPanel) travel() {
	if p.ship().record().InTransit() && !shiplessRun() {
		// Under way, the button is the fast forward (journey.go).
		p.wm.SetFastForward(!p.wm.fastForward)
		return
	}
	loc := p.selectedLocation()
	if loc == nil || shiplessRun() {
		return
	}
	if lock := p.travelBlockReason(loc); lock != "" {
		p.status = lock
		return
	}
	if p.wm.Current() != nil && loc.ID == p.ship().orbit() {
		p.status = "Already in orbit here. Beam crew, then use To Site."
		return
	}
	if sh := p.ship(); sh != nil && p.wm.deckOrbit(sh, loc.ID) {
		// A ship's deck at this place, or the world again from one: no
		// jump (decisions 14 and 15).
		if err := p.wm.Travel(loc.ID); err != nil {
			p.status = "Travel failed: " + err.Error()
			return
		}
		if loc.Boarding != nil {
			p.status = fmt.Sprintf("Beside the %s. Beam crew aboard, then use To Site.", loc.Name) // DRAFT
		} else if !loc.HasSite() {
			p.status = fmt.Sprintf("Holding by %s, in empty space.", loc.Name) // DRAFT
		} else {
			p.status = fmt.Sprintf("In orbit over %s. Beam crew down, then use To Site.", loc.Name)
		}
		p.refreshLocations()
		p.refreshCrew()
		return
	}
	jumped, cost := p.campaign.GateJump(p.ship().record(), loc.ID), p.campaign.FuelCost(p.ship().record(), loc.ID)
	if !instantJourneys && !jumped && p.campaign.Plan(p.ship().record(), loc.ID, campaign.ModeFTL).MaxTicks > 0 {
		p.openTravelModal(loc)
		return
	}
	if err := p.wm.TravelPaying(loc.ID); err != nil {
		p.status = "Travel failed: " + err.Error()
		return
	}
	if g := p.campaign.GateAt(loc.ID); g != nil && jumped {
		p.status = fmt.Sprintf("Through the gates: holding by %s. (−%d fuel, no days)", loc.Name, cost) // DRAFT
	} else if g != nil && g.On {
		p.status = "Holding by " + loc.Name + ", lit. Select another lit gate to jump to it." // DRAFT
	} else if g != nil {
		ctl := "a world beside it"
		if l := p.campaign.ControlsOf(g); l != nil {
			ctl = l.Name
		}
		p.status = "Holding by " + loc.Name + ". It is dark: its controls are on " + ctl + "." // DRAFT
	} else {
		p.status = fmt.Sprintf("In orbit over %s. Beam crew down, then use To Site.", loc.Name)
	}
	p.refreshLocations()
	p.refreshCrew()
}

// scan runs one ship-scanner sweep from the current location: it spends fuel
// and identifies every system in the scanner's range, with what holds them.
func (p *starMapPanel) scan() {
	if p.ship().record().InTransit() {
		p.status = "In transit: the scanner sweeps from orbit." // DRAFT
		return
	}
	if r := scanRefuses(p.ship().record()); r != "" {
		p.showScanResult("The long scanner is dark.", "No power until the drive is restored.") // DRAFT
		return
	}
	level := p.campaign.ScannerLevel()
	if level < 1 {
		p.showScanResult("No ship scanner installed.", "Research Ship Scanner to identify the systems around you.") // DRAFT
		return
	}
	p.ship().staffNow() // the sensor console as Scan is pressed (ship stations, stage 2a)
	cost := p.ship().scanFuel(p.campaign.ScanFuelCost())
	if p.fuelAvailable() < cost {
		p.showScanResult("Not enough fuel to scan.", fmt.Sprintf("Have %d, need %d.", p.fuelAvailable(), cost))
		return
	}
	found, ran := p.campaign.Scan(p.ship().record(), level)
	if !ran {
		// Precondition failed (e.g. templates unavailable) — don't charge fuel.
		p.showScanResult("Scan systems offline.", "Unable to complete the sweep.")
		return
	}
	storage.Deduct(
		storage.ShipProvider{Level: p.ship().level()},
		[]string{p.ship().name()},
		map[string]int{"fuel": cost},
	)
	// A derelict adrift in range is found with the systems, listed after
	// them (getting_a_ship_plan.md, stage 3).
	var adrift []*campaign.Location
	for len(found) > 0 && found[len(found)-1].Kind == campaign.DriftKind {
		adrift = append([]*campaign.Location{found[len(found)-1]}, adrift...)
		found = found[:len(found)-1]
	}
	if len(found) > 0 || len(adrift) > 0 {
		audio.PlayGlobal("notify")                                 // a discovery chime, heard regardless of view
		line1 := fmt.Sprintf("Identified %d systems.", len(found)) // DRAFT
		if len(found) == 1 {
			line1 = "Identified 1 system." // DRAFT
		}
		for _, l := range found {
			if l.Kind == campaign.GateKind {
				line1 += "  One of them is a gate." // DRAFT
			}
		}
		switch {
		case len(adrift) == 1 && len(found) == 0:
			line1 = "Found a ship adrift." // DRAFT
		case len(adrift) == 1:
			line1 += "  Found a ship adrift." // DRAFT
		case len(adrift) > 1 && len(found) == 0:
			line1 = fmt.Sprintf("Found %d ships adrift.", len(adrift)) // DRAFT
		case len(adrift) > 1:
			line1 += fmt.Sprintf("  Found %d ships adrift.", len(adrift)) // DRAFT
		}
		near := found
		if len(near) == 0 {
			near = adrift
		}
		p.showScanResult(line1, fmt.Sprintf("Nearest: %s, %d fuel away.   (−%d fuel)", near[0].Name, p.campaign.FuelCost(p.ship().record(), near[0].ID), cost)) // DRAFT
	} else {
		p.showScanResult("Nothing new in range.", fmt.Sprintf("Every system within %.0f is already identified.   (−%d fuel)", campaign.ScanRange(level), cost)) // DRAFT
	}
	// Stay on the world we scanned from, not wherever the list re-sorts to.
	p.refreshLocations()
	p.selectByID(p.shipPlace())
}

// showScanResult opens the scan-report modal with a headline and a detail line.
func (p *starMapPanel) showScanResult(line1, line2 string) {
	p.scanLabel.Text = line1
	p.scanLabel2.Text = line2
	p.scanModal.SetVisible(true)
	p.scanOpen = true
}

func (p *starMapPanel) closeScanModal() {
	p.scanModal.SetVisible(false)
	p.scanOpen = false
}

func (p *starMapPanel) beamDown() {
	if shiplessRun() {
		return
	}
	if p.wm.Current() == nil {
		p.status = p.wm.NoSiteReason()
		return
	}
	idx := p.shipList.SelectedIndex
	if idx < 0 || idx >= len(p.shipEnts) {
		p.status = "Select a colonist on the ship."
		return
	}
	e := p.shipEnts[idx]
	if err := p.wm.BeamDown(e); err != nil {
		p.status = err.Error()
		return
	}
	p.status = beamedDownLine(e)
	if w := airWarning(p.wm.Current().level, e); w != "" {
		p.status = w
	}
	p.refreshCrew()
}

// allToPods sends everyone aboard to a free pod and says who is left over.
func (p *starMapPanel) allToPods() {
	if shiplessRun() || !p.ship().hasPods() {
		return
	}
	sent, left := p.wm.AllToPods()
	switch {
	case sent == 0 && len(left) == 0:
		p.status = "Nobody aboard is awake to send." // DRAFT
	case len(left) == 0:
		p.status = fmt.Sprintf("%d on their way to the pods.", sent) // DRAFT
	default:
		p.status = fmt.Sprintf("%d on their way to the pods. No pod for: %s.", sent, strings.Join(left, ", ")) // DRAFT
	}
	p.refreshCrew()
}

func (p *starMapPanel) beamUp() {
	if shiplessRun() {
		return
	}
	idx := p.planList.SelectedIndex
	if idx < 0 || idx >= len(p.planEnts) {
		p.status = "Select a colonist planetside."
		return
	}
	e := p.planEnts[idx]
	if err := p.wm.BeamUp(e); err != nil {
		p.status = err.Error()
		return
	}
	p.status = "Colonist beamed up to " + p.wm.theShip(p.ship()) + "."
	if w := catchingWarning(e); w != "" {
		p.status += " " + w
	}
	p.refreshCrew()
	p.planPicked = p.pickedPlanetside() // the next one down was not picked by hand
}

// pickedPlanetside is the person selected in the planetside list, nil for none.
func (p *starMapPanel) pickedPlanetside() *ecs.Entity {
	if i := p.planList.SelectedIndex; i >= 0 && i < len(p.planEnts) {
		return p.planEnts[i]
	}
	return nil
}

// pickPlanetside warns, as a person is picked to beam up, of a sickness that
// passes on. Beam Up still takes them.
func (p *starMapPanel) pickPlanetside() {
	e := p.pickedPlanetside()
	if e == p.planPicked {
		return
	}
	p.planPicked = e
	if e == nil {
		return
	}
	if w := catchingWarning(e); w != "" {
		p.status = w
	}
}

// ---- panel interface ----

// togglePause stops or restarts the whole world clock, background planets included.
func (p *starMapPanel) togglePause() {
	p.wm.SetPaused(!p.wm.Paused())
	if p.wm.Paused() {
		p.wm.pauseReason = "star map"
	}
	p.syncPauseBtn()
}

// syncPauseBtn makes the button show the clock's state and what a click will do.
func (p *starMapPanel) syncPauseBtn() {
	if p.wm.Paused() {
		p.pauseBtn.Text = "Paused: Resume"
	} else {
		p.pauseBtn.Text = "Running: Pause"
	}
}

func (p *starMapPanel) Enter() {
	p.refreshLocations()
	p.refreshCrew()
	if !p.inited {
		p.fitView()
		p.inited = true
	}
}

func (p *starMapPanel) Update() {
	if p.wm.TakeArrived() {
		// A journey ended: the ship is somewhere new (another ship's: the
		// lists refresh, the selection stays; stage 3).
		p.refreshLocations()
		p.refreshCrew()
		if !p.wm.manyShips() || p.wm.arrivedShip == p.ship().rec.ID {
			p.selectByID(p.shipPlace())
		}
		p.status = ""
	}
	// The scan-report modal takes input priority while open.
	if p.scanOpen {
		p.scanModal.Update()
		return
	}
	if p.travelOpen {
		p.updateTravelModal()
		return
	}
	if len(p.campaign.LitGates()) != p.listLit {
		p.refreshLocations()
	}
	p.handleCanvasInput()
	p.locList.Update()
	p.locateBtn.Update()
	// View is the observer's (a run, or the lock on a normal campaign),
	// a race run's way to its worlds, and remote command's: a human player
	// opens only the worlds they have people on (view.go, canView).
	if p.wm.viewOffered() {
		p.viewBtn.SetEnabled(p.wm.canView(p.selectedLocation()))
		p.viewBtn.Update()
	}
	if shiplessRun() || p.wm.noShipLeft() {
		// No player ship: the map, Locate, View and the clock are the
		// viewer's whole interface.
		p.syncPauseBtn()
		p.pauseBtn.Update()
		return
	}
	p.updateShipControls()
	p.refreshTravelLock()
	p.travelBtn.Update()

	// Ship scanner: label shows the fuel cost; disabled without a scanner or
	// enough fuel. Level/cost are cached (see refreshLocations); only fuel is
	// read live here, and it's in-memory.
	if p.ship().record().DriveDown() {
		p.scanBtn.Text = "Scan (no power)" // DRAFT
		p.scanBtn.SetEnabled(false)
	} else if p.scanLevel < 1 {
		p.scanBtn.Text = "Scan (locked)"
		p.scanBtn.SetEnabled(false)
	} else {
		cost := p.ship().scanFuel(p.scanCost) // less with the sensor console staffed (ship stations, stage 2a)
		p.scanBtn.Text = fmt.Sprintf("Scan (%d fuel)", cost)
		p.scanBtn.SetEnabled(p.fuelAvailable() >= cost)
	}
	p.scanBtn.Update()
	mx, my := ebiten.CursorPosition()
	bx, by := p.scanBtn.GetAbsolutePosition()
	br := p.scanBtn.GetBounds()
	p.scanHover = p.scanLevel > 0 && mx >= bx && mx < bx+br.Width && my >= by && my < by+br.Height
	p.syncPauseBtn()
	p.pauseBtn.Update()

	inOrbit := p.wm.Current() != nil
	p.beamDownBtn.SetEnabled(inOrbit)
	p.beamUpBtn.SetEnabled(inOrbit)
	if p.ship().hasPods() {
		p.podsBtn.Update()
	}
	p.shipList.Update()
	p.planList.Update()
	p.pickPlanetside()
	p.beamDownBtn.Update()
	p.beamUpBtn.Update()
	if p.enviroShown() {
		p.enviroToggle.On = !p.wm.beamBare
		p.enviroToggle.Update()
	}
}

// enviroShown reports whether the Star Map shows "Beam down in enviro
// gear": the ship in view has a suit locker.
func (p *starMapPanel) enviroShown() bool {
	return !spreadRun() && !observerRun() && p.ship().enviroLocker() != nil
}

// beamedDownLine is the Star Map's line for e just beamed down: what of the
// enviro outfit they wear and what it keeps off (decisions 3 and 9).
func beamedDownLine(e *ecs.Entity) string {
	if components.WornSuit(e) != nil {
		return "No air there: colonist beamed down in a space suit from the rack." // DRAFT
	}
	switch n := workerai.WornEnviro(e); {
	case n == 4:
		return "Colonist beamed down in the enviro outfit." // DRAFT
	case n > 0:
		return fmt.Sprintf("Colonist beamed down with %d of 4 enviro pieces: kept off radiation, not out of vacuum.", n) // DRAFT
	}
	return "Colonist beamed down without enviro gear." // DRAFT
}

func (p *starMapPanel) Transition() state.StateInterface {
	t := p.pending
	p.pending = nil
	return t
}

// ---- canvas ----

func (p *starMapPanel) fitView() {
	// Frame what is seen plus the ship's sight range round it; the haze
	// beyond is a pan away.
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	add := func(x, y float64) {
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	for _, l := range p.campaign.MapLocations() {
		add(l.X, l.Y)
	}
	cur := p.campaign.ShipLocation(p.ship().record())
	if cur != nil {
		r := math.Max(p.campaign.SightRange(), minFrameRadius)
		add(cur.X-r, cur.Y-r)
		add(cur.X+r, cur.Y+r)
	}
	if math.IsInf(minX, 1) {
		p.camX, p.camY, p.zoom = 0, 0, 1
		return
	}
	if cur != nil {
		p.camX, p.camY = cur.X, cur.Y
	} else {
		p.camX, p.camY = (minX+maxX)/2, (minY+maxY)/2
	}
	spanX, spanY := math.Max(maxX-minX, 1), math.Max(maxY-minY, 1)
	zx := float64(p.canvasW-120) / spanX
	zy := float64(p.canvasH-120) / spanY
	p.fitZoom = math.Min(zx, zy)
	p.zoom = clampZoom(p.fitZoom * defaultZoomFactor)
}

// drawBackdrop draws the galaxy haze: 1px specks far dimmer than a seen
// point, tinted blue to violet by density, panning and zooming with the map.
func (p *starMapPanel) drawBackdrop(canvas *ebiten.Image) {
	if p.backdropFor != p.campaign {
		p.backdrop, p.backdropFor = p.campaign.Backdrop(), p.campaign
	}
	if len(p.backdrop) == 0 {
		return
	}
	b := canvas.Bounds()
	sz := float32(1)
	if p.zoom >= 4 {
		sz = 1.5
	}
	for _, st := range p.backdrop {
		sx, sy := p.worldToScreen(st.X, st.Y)
		if int(sx) < b.Min.X || int(sx) >= b.Max.X || int(sy) < b.Min.Y || int(sy) >= b.Max.Y {
			continue
		}
		// Blue in the dense core and arms, violet in the thin outskirts.
		// The hue also wanders per speck (a fixed hash of its position), so
		// the arms mix blue and violet.
		_, j := math.Modf(math.Abs(math.Sin(st.X*12.9898+st.Y*78.233)) * 43758.5453)
		t := math.Max(0, math.Min(1, st.Bright*0.8+(j-0.5)*0.9))
		a := 40 + 80*st.Bright
		r, g, bl := 200-110*t, 80+60*t, 240+15*t
		vector.DrawFilledRect(canvas, sx, sy, sz, sz, color.RGBA{uint8(r * a / 255), uint8(g * a / 255), uint8(bl * a / 255), uint8(a)}, false)
	}
}

// minFrameRadius is the least reach round the ship the opening view frames
// (when the sight range is smaller).
const minFrameRadius = 40

// defaultZoomFactor is the initial view's zoom past the fit.
const defaultZoomFactor = 1.0

const (
	minZoom = 0.05
	maxZoom = 64
)

func clampZoom(z float64) float64 {
	if z < minZoom {
		return minZoom
	}
	if z > maxZoom {
		return maxZoom
	}
	return z
}

func (p *starMapPanel) worldToScreen(wx, wy float64) (float32, float32) {
	ccx := float64(p.canvasX) + float64(p.canvasW)/2
	ccy := float64(p.canvasY) + float64(p.canvasH)/2
	return float32(ccx + (wx-p.camX)*p.zoom), float32(ccy + (wy-p.camY)*p.zoom)
}

func (p *starMapPanel) inCanvas(x, y int) bool {
	return x >= p.canvasX && x < p.canvasX+p.canvasW && y >= p.canvasY && y < p.canvasY+p.canvasH &&
		!tutorialBlocksClick(x, y) && !p.overShipButtons(x, y)
}

func (p *starMapPanel) handleCanvasInput() {
	mx, my := ebiten.CursorPosition()
	if p.inCanvas(mx, my) {
		if _, wy := ebiten.Wheel(); wy != 0 {
			ccx := float64(p.canvasX) + float64(p.canvasW)/2
			ccy := float64(p.canvasY) + float64(p.canvasH)/2
			// World point under the cursor, kept fixed across the zoom.
			wxAt := p.camX + (float64(mx)-ccx)/p.zoom
			wyAt := p.camY + (float64(my)-ccy)/p.zoom
			if wy > 0 {
				p.zoom = clampZoom(p.zoom * 1.15)
			} else {
				p.zoom = clampZoom(p.zoom / 1.15)
			}
			p.camX = wxAt - (float64(mx)-ccx)/p.zoom
			p.camY = wyAt - (float64(my)-ccy)/p.zoom
		}
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.inCanvas(mx, my) {
		p.dragging = true
		p.dragMoved = false
		p.lastMX, p.lastMY = mx, my
		p.pressMX, p.pressMY = mx, my
	}
	if p.dragging {
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			if dx, dy := mx-p.lastMX, my-p.lastMY; dx != 0 || dy != 0 {
				p.camX -= float64(dx) / p.zoom
				p.camY -= float64(dy) / p.zoom
				p.lastMX, p.lastMY = mx, my
				if abs(mx-p.pressMX)+abs(my-p.pressMY) > 4 {
					p.dragMoved = true
				}
			}
		} else {
			p.dragging = false
			if !p.dragMoved && !p.hitShip(mx, my) {
				p.hitSelect(mx, my)
			}
		}
	}
}

func (p *starMapPanel) hitSelect(mx, my int) {
	best, bestDist := -1, math.Inf(1)
	for i, id := range p.locIDs {
		loc := p.campaign.Locations[id]
		if loc == nil {
			continue
		}
		sx, sy := p.worldToScreen(loc.X, loc.Y)
		hitR := float64(siteRadius(loc)) + 8
		if loc.Boarding != nil {
			sx, sy = p.deckPoint(loc) // the ship beside its place
			hitR = 9
		}
		d := math.Hypot(float64(sx)-float64(mx), float64(sy)-float64(my))
		if d <= hitR && d < bestDist {
			best, bestDist = i, d
		}
	}
	if best >= 0 {
		p.locList.SelectedIndex = best
	}
}

func (p *starMapPanel) Draw(screen *ebiten.Image) {
	// Canvas background + clip.
	canvasRect := minui.Rect{X: p.canvasX, Y: p.canvasY, Width: p.canvasW, Height: p.canvasH}
	minui.DrawRect(screen, canvasRect, color.RGBA{10, 12, 22, 255})
	minui.DrawRectStroke(screen, canvasRect, 1, color.RGBA{40, 55, 80, 255})
	canvas := screen.SubImage(image.Rect(p.canvasX, p.canvasY, p.canvasX+p.canvasW, p.canvasY+p.canvasH)).(*ebiten.Image)

	sel := p.selectedLocation()
	cur := p.campaign.ShipLocation(p.ship().record())

	p.drawBackdrop(canvas)

	// The gate network: a solid gold line between every two lit gates, so
	// the roads through the gates read at a glance.
	p.drawGateNetwork(canvas)

	// Trade routes: a dotted line between each pair of sites the ship has
	// jumped between, darkening the more that route is travelled (a jump
	// between lit gates is the network's line instead).
	for _, route := range p.campaign.TravelRoutes() {
		a, b := p.campaign.Locations[route.A], p.campaign.Locations[route.B]
		if a == nil || b == nil || p.campaign.GateLit(a.ID) && p.campaign.GateLit(b.ID) {
			continue
		}
		ax, ay := p.worldToScreen(a.X, a.Y)
		bx, by := p.worldToScreen(b.X, b.Y)
		alpha := 45 + (route.Count-1)*30
		if alpha > 220 {
			alpha = 220
		}
		drawDashedLine(canvas, ax, ay, bx, by, 2, 5, 1, color.RGBA{140, 175, 210, uint8(alpha)})
	}

	// Green boundary hugging every listed site.
	if bx, by, br, ok := p.clusterBounds(); ok {
		scx, scy := p.worldToScreen(bx, by)
		vector.StrokeCircle(canvas, scx, scy, float32(br)*float32(p.zoom)+clusterBoundaryPad, 2, color.RGBA{120, 220, 160, 220}, true)
	}
	if cur != nil {
		cx, cy := p.worldToScreen(cur.X, cur.Y)
		// Path line from current to the selected destination.
		if sel != nil && sel != cur {
			sx, sy := p.worldToScreen(sel.X, sel.Y)
			if p.campaign.GateJump(p.ship().record(), sel.ID) {
				vector.StrokeLine(canvas, cx, cy, sx, sy, 3, gateNetworkColor, true)
			} else {
				vector.StrokeLine(canvas, cx, cy, sx, sy, 1, color.RGBA{80, 110, 150, 160}, true)
			}
		}
	}

	// The ship's sight range: a faint ring (what arriving here showed);
	// with two or more ships, every ship's, and their scanners' (stage 6).
	if p.wm.manyShips() && !spreadRun() {
		p.drawFleetRings(canvas)
	} else if cur != nil && !spreadRun() {
		if r := p.campaign.SightRange(); r > 0 {
			cx, cy := p.worldToScreen(cur.X, cur.Y)
			vector.StrokeCircle(canvas, cx, cy, float32(r*p.zoom), 1, color.RGBA{42, 54, 70, 95}, true)
		}
	}
	// The scanner's reach, while Scan is hovered or its report is open.
	if cur != nil && (p.scanHover || p.scanOpen) {
		if r := campaign.ScanRange(p.scanLevel); r > 0 {
			cx, cy := p.worldToScreen(cur.X, cur.Y)
			vector.StrokeCircle(canvas, cx, cy, float32(r*p.zoom), 1.5, color.RGBA{120, 200, 255, 200}, true)
		}
	}
	p.drawOldCharts(canvas)
	nameSpots := p.worldLabelSpots()
	for _, id := range p.locIDs {
		loc := p.campaign.Locations[id]
		if loc == nil {
			continue
		}
		if loc.Boarding != nil {
			// A ship's deck is no place of its own (decision 14): its ship
			// is drawn beside the place it is held at (drawFleets,
			// drawOwnerless); selected, a ring around it.
			if loc == sel {
				dx, dy := p.deckPoint(loc)
				vector.StrokeCircle(canvas, dx, dy, 9, 2, color.RGBA{255, 230, 120, 255}, true)
			}
			continue
		}
		sx, sy := p.worldToScreen(loc.X, loc.Y)
		r := siteRadius(loc)
		if loc.Kind == campaign.DriftKind && p.campaign.DerelictAt(loc.ID) != nil {
			drawDerelictIcon(canvas, sx, sy) // a derelict adrift (stage 3)
		} else {
			drawSiteIcon(canvas, loc, sx, sy, r)
		}
		if loc.Kind == campaign.GateKind && loc.Identified && p.campaign.GateLit(loc.ID) {
			// A lit gate.
			vector.DrawFilledCircle(canvas, sx, sy, r*0.55, color.RGBA{255, 230, 150, 220}, true)
		}
		if loc == sel {
			vector.StrokeCircle(canvas, sx, sy, r+3, 2, color.RGBA{255, 230, 120, 255}, true)
		}
		if !loc.Identified {
			continue // a dim point: no name, no badges
		}
		if at, ok := nameSpots[id]; ok {
			mlge_text.Draw(canvas, loc.Name, worldNameSize, at.x, at.y, color.RGBA{190, 205, 225, 255})
		}
		drawFactionBadges(canvas, p.campaign, loc, sx, sy, r)
	}
	p.drawFleets(canvas)
	p.drawOwnerless(canvas)
	p.drawShips(canvas) // every ship of the player's (stage 3; the one ship's journey as before)
	if p.wm.manyShips() {
		p.drawRoutes(canvas) // their stops ahead (stage 6)
	}
	// The galaxy's header: its shape and how much of it is found and identified.
	if name := p.campaign.ShapeName(); name != "" {
		known, total := p.campaign.IdentifiedCount()
		mlge_text.Draw(canvas, fmt.Sprintf("%s  ·  %d systems  ·  %d found  ·  %d identified", name, total, p.campaign.SeenCount(), known), 13, p.canvasX+14, p.canvasY+10, color.RGBA{150, 175, 210, 255}) // DRAFT
	}

	if p.wm.manyShips() && !shiplessRun() {
		p.nextShipBtn.Draw(screen)
		p.drawRouteControls(screen)
	}

	// Bottom control strip.
	sh := config.Global().ScreenHeight
	lblY := sh - 204
	lbl := color.RGBA{160, 185, 215, 255}
	mlge_text.Draw(screen, "Destinations", 14, 20, lblY, lbl)
	p.locList.Draw(screen)
	p.locateBtn.Draw(screen)
	if p.wm.viewOffered() {
		p.viewBtn.Draw(screen)
	}
	p.pauseBtn.Draw(screen)
	if spreadRun() {
		p.drawPlayerSites(screen, 340, lblY)
	} else if observerRun() {
		p.drawExpedition(screen, 340, lblY)
	} else if p.wm.noShipLeft() {
		p.drawColonies(screen, 340, lblY)
	} else {
		shipTitle := "On " + p.wm.shipWord(p.ship()) // the ship in view, by name with more than one (stage 2)
		if p.ship().hasPods() {
			// Awake and asleep, for the hop (FTL plan, stage 1).
			shipTitle = fmt.Sprintf("%s · %d awake · %d asleep", shipTitle, len(p.ship().colonists()), p.wm.SleepersLeft()) // DRAFT
			p.podsBtn.Draw(screen)
		}
		shipTitle = mlge_text.Truncate(shipTitle, 12, 260) // its column, clear of the planetside title (a long ship name)
		mlge_text.Draw(screen, shipTitle, 12, 340, lblY, lbl)
		planTitle := "Planetside"
		if p.ship().record().InTransit() {
			planTitle = "In transit" // DRAFT
		} else if l := p.wm.orbitLocation(); l != nil && p.wm.Current() != nil {
			planTitle = "On " + l.Name
		} else if p.campaign.ShipAdrift(p.ship().record()) {
			planTitle = "Adrift"
		}
		mlge_text.Draw(screen, planTitle, 14, 610, lblY, lbl)
		p.shipList.Draw(screen)
		p.planList.Draw(screen)
		p.travelBtn.Draw(screen)
		p.scanBtn.Draw(screen)
		p.beamDownBtn.Draw(screen)
		p.beamUpBtn.Draw(screen)
		if p.enviroShown() {
			p.enviroToggle.Draw(screen)
		}
	}

	// Selected-destination info (right of the crew columns).
	infoX := 880
	infoW := config.Global().ScreenWidth - infoX - 24
	if infoW < 220 {
		infoW = 220
	}
	// The column ends above the Scan / Pause row; text that would run onto it
	// is cut with an ellipsis.
	infoMaxY := sh - smButtonRowFromBottom - 4
	if t := p.ship().transit(); t != nil {
		// Under way: the journey, not the selection.
		mlge_text.Draw(screen, "In transit", 16, infoX, lblY, color.RGBA{220, 230, 255, 255}) // DRAFT
		line := p.wm.transitLine() + ". Nothing reaches the ship until it arrives."           // DRAFT
		if r := p.routeShown(); r != "" {
			line += " " + r + "." // DRAFT
		}
		drawWrappedClip(screen, line, 12, infoX, lblY+24, infoW, 16, infoMaxY, dashBodyColor)
	} else if sel != nil && !sel.Identified {
		mlge_text.Draw(screen, campaign.UnidentifiedName, 16, infoX, lblY, color.RGBA{220, 230, 255, 255})
		y := lblY + 24
		if !p.wm.noShipLeft() {
			mlge_text.Draw(screen, fmt.Sprintf("fuel %d / %d", p.shownFuel(sel.ID), p.fuelAvailable()), 13, infoX, y, dashBodyColor)
			y = lblY + 46
		}
		if missionTag(p.campaign, sel) != "" {
			y = drawTag(screen, "THE MISSION", missionColor, infoX, y) // DRAFT
		}
		if p.travelLock != "" {
			y = drawWrappedClip(screen, p.travelLock, 12, infoX, y, infoW, 16, infoMaxY, color.RGBA{230, 160, 90, 255}) + 4
		}
		warning := blindJumpWarning
		if p.wm.noShipLeft() {
			warning = "Nothing is known of this system: its type, its dangers, who holds it." // DRAFT
		}
		drawWrappedClip(screen, warning, 12, infoX, y, infoW, 16, infoMaxY, color.RGBA{150, 170, 195, 255})
	} else if sel != nil {
		mlge_text.Draw(screen, sel.Name, 16, infoX, lblY, color.RGBA{220, 230, 255, 255})
		line := fmt.Sprintf("%s   ·   fuel %d / %d", kindLabel(sel), p.shownFuel(sel.ID), p.fuelAvailable())
		if p.campaign.GateJump(p.ship().record(), sel.ID) {
			line = fmt.Sprintf("%s   ·   gate jump: fuel %d / %d, no days", kindLabel(sel), p.campaign.FuelCost(p.ship().record(), sel.ID), p.fuelAvailable()) // DRAFT
		}
		if p.wm.noShipLeft() {
			line = kindLabel(sel)
		}
		if f := p.campaign.Expedition(); observerRun() && f != nil {
			// The expedition's jump there, from where it is, and its tanks.
			from := p.campaign.Locations[f.LandedID]
			if from == nil {
				from = p.campaign.Locations[f.ToID]
			}
			cost := 0
			if from != nil {
				cost = p.campaign.ShipFlight(from.X, from.Y, sel).Fuel
			}
			line = fmt.Sprintf("%s   ·   expedition jump %d / fuel %d", sel.Kind, cost, f.Presence.Fuel)
		}
		mlge_text.Draw(screen, line, 13, infoX, lblY+24, dashBodyColor)
		y := lblY + 46
		if p.travelLock != "" {
			y = drawWrappedClip(screen, p.travelLock, 12, infoX, y, infoW, 16, infoMaxY, color.RGBA{230, 160, 90, 255}) + 4
		}
		if sel.Summary != "" {
			// The danger class, from charting like the summary: how bad, not
			// which scenario, so nothing becomes pickable.
			y = drawTierTag(screen, p.campaign.LocationTier(sel), infoX, y)
			y = drawFactionTags(screen, p.campaign, sel, infoX, y)
			y = p.drawInboundTags(screen, sel, infoX, y)
			// What the world holds, from its type: known with the summary.
			y = drawYieldGraph(screen, sel.MapID, infoX, y, infoW, infoMaxY)
			// A sickness in its air (wounds stage 3), before the longer lines:
			// it is the one to act on. The pane is short, so the lines there
			// are set by their true width, closer, to keep the crops in it.
			air := airLine(p.campaign, sel)
			if air != "" {
				y = drawTightClip(screen, air, 11, infoX, y, infoW, 14, infoMaxY, color.RGBA{230, 160, 90, 255})
			}
			// What it can grow in a farm plot (farming stage 2).
			if line := cropsHint(sel.MapID); line != "" && air != "" {
				y = drawTightClip(screen, line, 11, infoX, y, infoW, 13, infoMaxY, color.RGBA{150, 205, 120, 255}) + 4
			} else if line != "" {
				// Close-set: the longest list (an earth-like world's) is three lines.
				y = drawWrappedClip(screen, line, 12, infoX, y, infoW, 14, infoMaxY, color.RGBA{150, 205, 120, 255}) + 4
			}
			// A wreck's or a station's condition from orbit, known with the
			// summary (derelicts stage 2); above it, as the pane is short.
			if line := p.conditionLine(sel); line != "" {
				y = drawWrappedClip(screen, line, 12, infoX, y, infoW, 16, infoMaxY, color.RGBA{190, 175, 150, 255}) + 4
			}
			y = drawWrappedClip(screen, sel.Summary, 12, infoX, y, infoW, 16, infoMaxY, color.RGBA{150, 170, 195, 255}) + 6
		}
		if sel.Visited {
			if s := scenario.ByID(sel.ScenarioID); s != nil {
				y = drawWrappedClip(screen, s.Name+": "+s.Description, 12, infoX, y, infoW, 16, infoMaxY, color.RGBA{120, 200, 255, 220}) + 6
			}
		}
		if config.Global().DebugShowScenarioID {
			dbg := fmt.Sprintf("id:%s  scenario:%s  map:%s  seed:%d", sel.ID, sel.ScenarioID, sel.MapID, sel.Seed)
			mlge_text.Draw(screen, dbg, 11, infoX, y, color.RGBA{110, 130, 150, 220})
		}
	}

	if p.status != "" {
		mlge_text.Draw(screen, p.status, 13, 20, sh-30, color.RGBA{230, 160, 90, 255})
	} else if spreadRun() {
		mlge_text.Draw(screen, "No ship: select one of your worlds and View it to give orders there.", 13, 20, sh-30, color.RGBA{120, 220, 255, 255}) // DRAFT
	} else if p.wm.noShipLeft() {
		mlge_text.Draw(screen, noShipHelp, 13, 20, sh-30, color.RGBA{120, 220, 255, 255})
	} else if observerRun() {
		mlge_text.Draw(screen, "Observer run: no ship of yours. Select any planet and View it.", 13, 20, sh-30, color.RGBA{120, 220, 255, 255})
	}

	if p.scanOpen {
		p.scanModal.Draw(screen)
	}
	if p.travelOpen {
		p.travelModal.Draw(screen)
	}
}

// gateNetworkColor is the gate network's lines on the Star Map.
var gateNetworkColor = color.RGBA{235, 200, 110, 200}

// drawGateNetwork draws a solid line between every two lit gates.
func (p *starMapPanel) drawGateNetwork(canvas *ebiten.Image) {
	lit := p.campaign.LitGates()
	for i, a := range lit {
		la := p.campaign.GateLocationOf(a)
		for _, b := range lit[i+1:] {
			lb := p.campaign.GateLocationOf(b)
			if la == nil || lb == nil || !p.campaign.IsSeen(la) || !p.campaign.IsSeen(lb) {
				continue
			}
			ax, ay := p.worldToScreen(la.X, la.Y)
			bx, by := p.worldToScreen(lb.X, lb.Y)
			vector.StrokeLine(canvas, ax, ay, bx, by, 2, color.RGBA{gateNetworkColor.R, gateNetworkColor.G, gateNetworkColor.B, 110}, true)
		}
	}
}

// blindJumpWarning is the info line for a system nobody has identified.
const blindJumpWarning = "Nothing is known of this system: its type, its dangers, who holds it. A scan in range would tell you; jumping there blind, you learn on arrival." // DRAFT

// smButtonRowFromBottom is how far above the screen bottom the Star Map's
// button row (Locate, Travel, Beam, Scan, Pause) sits.
const smButtonRowFromBottom = 64

// ---- procedural site icons ----

const (
	unidentifiedRadius  = 3.5  // a seen, unidentified system's dim point
	siteSizeScale       = 32.0 // map avg-dimension pixels per icon-radius pixel
	minSiteRadius       = 4
	maxSiteRadius       = 22
	defaultSiteRadius   = 13 // shown until a site has been generated (size unknown)
	minStationRadius    = 26 // stations render a map-footprint silhouette, so bigger
	maxStationRadius    = 40
	stationFootprintDim = 16 // resolution of a station's footprint icon grid
)

// siteRadius scales a site's icon by its generated map size (average of W and
// H; Z is always small so it's ignored). Zero dimensions — an unvisited site
// whose size isn't known yet — fall back to a default radius.
func siteRadius(loc *campaign.Location) float32 {
	if !loc.Identified {
		return unidentifiedRadius
	}
	if loc.MapW <= 0 || loc.MapH <= 0 {
		return defaultSiteRadius
	}
	r := float64(loc.MapW+loc.MapH) / 2 / siteSizeScale
	if loc.Kind == "station" {
		// Stations draw a whole map-footprint silhouette, so render them larger
		// (and within a higher range) than a planet dot for legibility.
		if r < minStationRadius {
			r = minStationRadius
		}
		if r > maxStationRadius {
			r = maxStationRadius
		}
		return float32(r)
	}
	if r < minSiteRadius {
		r = minSiteRadius
	}
	if r > maxSiteRadius {
		r = maxSiteRadius
	}
	return float32(r)
}

// siteColor is a deterministic per-site colour derived from the location seed.
func siteColor(loc *campaign.Location) color.RGBA {
	rng := rand.New(rand.NewSource(loc.Seed*2654435761 + 1))
	return hsvColor(rng.Float64()*360, 0.5, 0.92)
}

// hsvColor converts HSV (h in degrees, s,v in [0,1]) to an opaque RGBA.
func hsvColor(h, s, v float64) color.RGBA {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.RGBA{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255), 255}
}

// drawStationFootprint renders a station's captured structure grid as a mini
// map-shaped icon within the 2r×2r box centred on (sx,sy). Returns false (so the
// caller falls back to a placeholder) when no footprint has been captured.
func drawStationFootprint(canvas *ebiten.Image, fp []uint16, sx, sy, r float32) bool {
	if len(fp) != stationFootprintDim {
		return false
	}
	any := false
	for _, row := range fp {
		if row != 0 {
			any = true
			break
		}
	}
	if !any {
		return false
	}
	cell := (r * 2) / float32(stationFootprintDim)
	x0, y0 := sx-r, sy-r
	col := color.RGBA{150, 220, 200, 255}
	for row := 0; row < stationFootprintDim; row++ {
		bits := fp[row]
		for c := 0; c < stationFootprintDim; c++ {
			if bits&(1<<uint(c)) != 0 {
				vector.DrawFilledRect(canvas, x0+float32(c)*cell, y0+float32(row)*cell, cell+0.6, cell+0.6, col, false)
			}
		}
	}
	return true
}

// drawSiteIcon renders a location's procedural marker: a coloured disc for
// planets/moons, a scatter of rocks for asteroid fields, and a "?" square for
// stations. The gate is a dark ring.
func drawSiteIcon(canvas *ebiten.Image, loc *campaign.Location, sx, sy, r float32) {
	// Seen, not identified (the gate too): a dim point.
	if !loc.Identified {
		vector.DrawFilledCircle(canvas, sx, sy, r, color.RGBA{120, 130, 150, 200}, true)
		return
	}
	// A gate: a ring of old machinery, dark until lit.
	if loc.Kind == campaign.GateKind {
		vector.StrokeCircle(canvas, sx, sy, r, 3, color.RGBA{230, 200, 120, 255}, true)
		vector.StrokeCircle(canvas, sx, sy, r*0.6, 1.5, color.RGBA{150, 130, 90, 255}, true)
		return
	}
	// The Wreck Site, or a derelict's place once it is claimed: a dim cross
	// in empty space, nothing to land on.
	if loc.Kind == campaign.AdriftKind || loc.Kind == campaign.DriftKind {
		grey := color.RGBA{150, 160, 175, 255}
		vector.StrokeCircle(canvas, sx, sy, r*0.7, 1.5, color.RGBA{90, 100, 120, 255}, true)
		vector.StrokeLine(canvas, sx-r*0.6, sy-r*0.6, sx+r*0.6, sy+r*0.6, 2, grey, true)
		vector.StrokeLine(canvas, sx-r*0.6, sy+r*0.6, sx+r*0.6, sy-r*0.6, 2, grey, true)
		return
	}
	// Unvisited sites are unknown: a muted disc with a "?" until you travel there.
	if loc.MapW <= 0 || loc.MapH <= 0 {
		vector.DrawFilledCircle(canvas, sx, sy, r, color.RGBA{55, 65, 85, 255}, true)
		vector.StrokeCircle(canvas, sx, sy, r, 1.5, color.RGBA{130, 150, 180, 255}, true)
		mlge_text.Draw(canvas, "?", float64(r)*1.5, int(sx)-int(r*0.4), int(sy)-int(r*0.9), color.RGBA{200, 215, 235, 255})
		return
	}
	switch loc.Kind {
	case "asteroid_field":
		rng := rand.New(rand.NewSource(loc.Seed*40503 + 7))
		rocks := 5 + int(r/3)
		for i := 0; i < rocks; i++ {
			a := rng.Float64() * 2 * math.Pi
			d := rng.Float64() * float64(r)
			rx := sx + float32(math.Cos(a)*d)
			ry := sy + float32(math.Sin(a)*d)
			rr := r*0.20 + float32(rng.Float64())*r*0.15
			g := uint8(120 + rng.Intn(70))
			vector.DrawFilledCircle(canvas, rx, ry, rr, color.RGBA{g, g - 25, g - 45, 255}, true)
		}
	case "station":
		// Once generated, draw the station's actual map footprint; otherwise a
		// "?" square placeholder.
		if drawStationFootprint(canvas, loc.StationFootprint, sx, sy, r) {
			return
		}
		side := int(r * 2)
		box := minui.Rect{X: int(sx) - int(r), Y: int(sy) - int(r), Width: side, Height: side}
		minui.DrawRect(canvas, box, color.RGBA{150, 220, 200, 255})
		minui.DrawRectStroke(canvas, box, 1, color.RGBA{210, 245, 235, 255})
		fs := float64(r) * 1.6
		mlge_text.Draw(canvas, "?", fs, int(sx)-int(r*0.45), int(sy)-int(r*0.95), color.RGBA{20, 40, 40, 255})
	default:
		vector.DrawFilledCircle(canvas, sx, sy, r, siteColor(loc), true)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// drawDashedLine strokes a dashed segment from (x0,y0) to (x1,y1).
func drawDashedLine(dst *ebiten.Image, x0, y0, x1, y1, dash, gap, width float32, clr color.Color) {
	dx, dy := x1-x0, y1-y0
	length := float32(math.Hypot(float64(dx), float64(dy)))
	if length <= 0 {
		return
	}
	ux, uy := dx/length, dy/length
	for pos := float32(0); pos < length; pos += dash + gap {
		end := pos + dash
		if end > length {
			end = length
		}
		vector.StrokeLine(dst, x0+ux*pos, y0+uy*pos, x0+ux*end, y0+uy*end, width, clr, true)
	}
}

// entityDisplayName returns a colonist's individual name (with stat levels) for
// the crew lists, or "Colonist" as a fallback.
func entityDisplayName(e *ecs.Entity) string {
	if e == nil {
		return "Colonist"
	}
	name := "Colonist"
	if e.HasComponent(rlcomponents.Description) {
		if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok && dc.Name != "" {
			name = dc.Name
		}
	}
	if e.HasComponent(components.StatProgression) {
		prog := e.GetComponent(components.StatProgression).(*components.StatProgressionComponent)
		name += fmt.Sprintf("  [S:%d D:%d I:%d]", prog.Str.Level, prog.Dex.Level, prog.Int.Level)
	}
	return name
}

// drawTierTag draws a site's tier tag (tiers.json's word, outlined in its
// colour) at (x, y) and returns the y below it; nothing for "" or an unknown
// tier.
func drawTierTag(screen *ebiten.Image, tier string, x, y int) int {
	if tier == "" {
		return y
	}
	lib, err := history.DefaultLibrary()
	if err != nil {
		return y
	}
	tag, ok := lib.TierTags[tier]
	if !ok || tag.Label == "" {
		return y
	}
	col := color.RGBA{tag.Color[0], tag.Color[1], tag.Color[2], 255}
	const size = 12
	w, _ := mlge_text.Measure(tag.Label, size)
	bw, bh := float32(w)+10, float32(17)
	vector.DrawFilledRect(screen, float32(x), float32(y-1), bw, bh, color.RGBA{col.R / 5, col.G / 5, col.B / 5, 220}, false)
	vector.StrokeRect(screen, float32(x), float32(y-1), bw, bh, 1, col, false)
	mlge_text.Draw(screen, tag.Label, size, x+5, y+1, col)
	return y + int(bh) + 4
}

// ---- rival faction badges (enemy_factions_plan.md, Tier 3, Phase A) ----

// factionColor is a faction's Star Map colour: its own (a second faction of
// a doctrine, rival_selection_plan.md), else its doctrine's.
func factionColor(c *campaign.Campaign, faction string, d *campaign.Doctrine) color.RGBA {
	b := c.FactionBadge(faction, d)
	return color.RGBA{b[0], b[1], b[2], 255}
}

// drawFactionBadges marks each presence the player has seen on a site's icon:
// a diamond in the faction's colour left of the icon, with one pip per stage
// reached beside it. Unseen presences draw nothing.
func drawFactionBadges(canvas *ebiten.Image, c *campaign.Campaign, loc *campaign.Location, sx, sy, r float32) {
	known := shownPresences(loc)
	if len(known) == 0 {
		return
	}
	fd := campaign.LoadFactionData()
	// Left of the icon, clear of the selection ring; several stack downward.
	const dr = 6
	bx, by := sx-r-dr-7, sy-float32(len(known)-1)*7
	for _, p := range known {
		d := fd.Doctrine(p.Doctrine)
		if d == nil {
			continue
		}
		col := factionColor(c, p.Faction, d)
		if d.BadgeShape == "square" {
			// The autonz' chip (phase E): filled when awake, an outline
			// while it is a dormant signal.
			if p.Dormant {
				vector.StrokeRect(canvas, bx-dr+1, by-dr+1, 2*dr-2, 2*dr-2, 1.5, col, true)
			} else {
				vector.DrawFilledRect(canvas, bx-dr+1, by-dr+1, 2*dr-2, 2*dr-2, col, true)
			}
		} else {
			var path vector.Path
			path.MoveTo(bx, by-dr)
			path.LineTo(bx+dr, by)
			path.LineTo(bx, by+dr)
			path.LineTo(bx-dr, by)
			path.Close()
			vector.FillPath(canvas, &path, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(col)})
		}
		for i := 0; i < p.Stage; i++ {
			vector.DrawFilledCircle(canvas, bx-dr-4-float32(i)*5, by, 2, col, true)
		}
		by += 14
	}
}

func colorScaleOf(c color.RGBA) ebiten.ColorScale {
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	return cs
}

// factionListTag is the Destinations row's note for seen presences
// ("[hive nest]"), in the morph's name.
func factionListTag(c *campaign.Campaign, loc *campaign.Location) string {
	fd := campaign.LoadFactionData()
	tag := ""
	for _, f := range c.LandedFleets(loc.ID) {
		if d := fd.Doctrine(f.Presence.Doctrine); d != nil && fleetShown(f) {
			tag += fmt.Sprintf("  [%s%s]", d.MorphAt(loc).Singular, presenceCount(f.Presence.Population))
		}
	}
	if ms := shownFleets(c); len(ms) > 0 {
		for _, f := range ms {
			if d := fd.Doctrine(f.Presence.Doctrine); d != nil && f.Mothership && f.ToID == loc.ID {
				tag += fmt.Sprintf("  [%s mothership]", d.MorphAt(nil).Singular)
			}
		}
	}
	for _, p := range shownPresences(loc) {
		if p.Faction == campaign.PlayerFaction {
			continue // the player's own: the [yours] tag
		}
		if d := fd.Doctrine(p.Doctrine); d != nil {
			if p.Dormant {
				tag += fmt.Sprintf("  [%s signal]", d.MorphAt(loc).Singular)
				continue
			}
			tag += fmt.Sprintf("  [%s %s%s]", d.MorphAt(loc).Singular, d.StageName(p.Stage), presenceCount(p.Population))
		}
	}
	return tag
}

// fleetMorph is the morph players would name a fleet by: the one at the site
// that fired it.
func fleetMorph(c *campaign.Campaign, d *campaign.Doctrine, f *campaign.Fleet) campaign.DoctrineMorph {
	return d.MorphAt(c.Locations[f.FromID])
}

// drawFleets draws every fleet the player has seen at its position now: an
// egg in the faction's colour with a faint dashed line to where it will come
// down.
func (p *starMapPanel) drawFleets(canvas *ebiten.Image) {
	fd := campaign.LoadFactionData()
	now := p.campaign.StarTime()
	for _, f := range shownFleets(p.campaign) {
		d := fd.Doctrine(f.Presence.Doctrine)
		if d == nil || !fleetOnMap(p.campaign, f) {
			continue
		}
		// Bound for a world not yet seen: its heading, no line to it.
		toSeen := p.campaign.IsSeen(p.campaign.Locations[f.ToID])
		col := factionColor(p.campaign, f.Presence.Faction, d)
		fx, fy := f.Pos(now)
		sx, sy := p.worldToScreen(fx, fy)
		tx, ty := p.worldToScreen(f.ToX, f.ToY)
		if f.Kind == campaign.FleetShip {
			marker := ""
			if d.Ships != nil {
				marker = d.Ships.Marker
			}
			switch {
			case f.BoardedAt != "":
				// Held by a boarding: beside the place where it was boarded
				// (decision 14).
				if at := p.campaign.Locations[f.BoardedAt]; at != nil {
					ax, ay := p.worldToScreen(at.X, at.Y)
					if f.Mothership {
						drawSaucerMarker(canvas, ax+heldDX, ay+heldDY, 1.8, col, true)
					} else {
						drawFleetShip(canvas, marker, ax+heldDX, ay+heldDY, 1, 0, col)
					}
				}
			case f.Mothership:
				// In orbit of its site, up and left of the icon, larger.
				drawSaucerMarker(canvas, sx-24, sy-18, 1.8, col, true)
			case f.Landed():
				// Parked beside the site it holds, up and right of the icon.
				drawFleetShip(canvas, marker, sx+22, sy-16, 1, 0, col)
			case f.FromID == f.ToID:
				// Waiting docked at its mothership.
				drawFleetShip(canvas, marker, sx-6, sy-30, 1, 0, col)
			default:
				if f.ViaA != "" {
					// Through the gates: to the first gate, then on from the
					// far one (the crossing is the network's line).
					ax, ay := p.worldToScreen(f.AX, f.AY)
					bx, by := p.worldToScreen(f.BX, f.BY)
					hx, hy := tx, ty
					if f.OnFirstLeg(now) {
						hx, hy = ax, ay
						drawDashedLine(canvas, sx, sy, ax, ay, 3, 4, 1, color.RGBA{col.R, col.G, col.B, 120})
						if toSeen {
							drawDashedLine(canvas, bx, by, tx, ty, 3, 4, 1, color.RGBA{col.R, col.G, col.B, 80})
						}
					} else if toSeen {
						drawDashedLine(canvas, sx, sy, tx, ty, 3, 4, 1, color.RGBA{col.R, col.G, col.B, 120})
					}
					drawFleetShip(canvas, marker, sx, sy, hx-sx, hy-sy, col)
					continue
				}
				if toSeen {
					drawDashedLine(canvas, sx, sy, tx, ty, 3, 4, 1, color.RGBA{col.R, col.G, col.B, 120})
				}
				drawFleetShip(canvas, marker, sx, sy, tx-sx, ty-sy, col)
			}
			continue
		}
		if toSeen {
			drawDashedLine(canvas, sx, sy, tx, ty, 3, 4, 1, color.RGBA{col.R, col.G, col.B, 120})
		}
		// An egg: a tall oval with a dark rim.
		var path vector.Path
		path.MoveTo(sx, sy-5)
		path.QuadTo(sx+4, sy-4, sx+4, sy+1)
		path.QuadTo(sx+4, sy+5, sx, sy+5)
		path.QuadTo(sx-4, sy+5, sx-4, sy+1)
		path.QuadTo(sx-4, sy-4, sx, sy-5)
		path.Close()
		vector.FillPath(canvas, &path, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(col)})
		vector.StrokePath(canvas, &path, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(color.RGBA{col.R / 3, col.G / 3, col.B / 3, 255})})
	}
}

// fleetOnMap reports whether the Star Map draws f: one end of its flight
// seen (a ship parked or in orbit, the world it is at). An unseen position
// is never drawn.
func fleetOnMap(c *campaign.Campaign, f *campaign.Fleet) bool {
	seen := func(id string) bool { return c.IsSeen(c.Locations[id]) }
	switch {
	case f.Landed():
		return seen(f.LandedID)
	case f.Mothership || f.FromID == f.ToID:
		return seen(f.ToID)
	}
	return seen(f.FromID) || seen(f.ToID)
}

// drawFleetShip draws a ship by its doctrine's marker: a saucer or (the
// default) a dart.
func drawFleetShip(canvas *ebiten.Image, marker string, sx, sy, dx, dy float32, col color.RGBA) {
	if marker == "saucer" {
		drawSaucerMarker(canvas, sx, sy, 1, col, false)
		return
	}
	drawShipMarker(canvas, sx, sy, dx, dy, col)
}

// drawSaucerMarker is a saucer (greyish) on the Star Map: a flat ellipse with
// a dome, k times the base size; a mothership adds a ring.
func drawSaucerMarker(canvas *ebiten.Image, sx, sy, k float32, col color.RGBA, ring bool) {
	dark := color.RGBA{col.R / 3, col.G / 3, col.B / 3, 255}
	var hull vector.Path
	w, h := 9*k, 3.5*k
	hull.MoveTo(sx-w, sy)
	hull.QuadTo(sx-w, sy-h, sx, sy-h)
	hull.QuadTo(sx+w, sy-h, sx+w, sy)
	hull.QuadTo(sx+w, sy+h, sx, sy+h)
	hull.QuadTo(sx-w, sy+h, sx-w, sy)
	hull.Close()
	vector.FillPath(canvas, &hull, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(col)})
	vector.StrokePath(canvas, &hull, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(dark)})
	vector.DrawFilledCircle(canvas, sx, sy-h, 3.5*k, dark, true)
	vector.DrawFilledCircle(canvas, sx, sy-h, 2.5*k, col, true)
	if ring {
		vector.StrokeCircle(canvas, sx, sy, w+5, 1, color.RGBA{col.R, col.G, col.B, 160}, true)
	}
}

// drawShipMarker is a faction ship on the Star Map: a dart in the faction's
// colour pointing along (dx, dy), with a dark rim.
func drawShipMarker(canvas *ebiten.Image, sx, sy, dx, dy float32, col color.RGBA) {
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l == 0 {
		dx, dy, l = 1, 0, 1
	}
	ux, uy := dx/l, dy/l // forward
	px, py := -uy, ux    // across
	var path vector.Path
	path.MoveTo(sx+ux*9, sy+uy*9)
	path.LineTo(sx-ux*7+px*7, sy-uy*7+py*7)
	path.LineTo(sx-ux*3, sy-uy*3)
	path.LineTo(sx-ux*7-px*7, sy-uy*7-py*7)
	path.Close()
	vector.FillPath(canvas, &path, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(col)})
	vector.StrokePath(canvas, &path, &vector.StrokeOptions{Width: 1}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleOf(color.RGBA{col.R / 3, col.G / 3, col.B / 3, 255})})
}

// drawInboundTags draws one outlined tag per seen egg bound for loc
// ("XENO EGG INBOUND · 12 DAYS") and returns the y below them.
func (p *starMapPanel) drawInboundTags(screen *ebiten.Image, loc *campaign.Location, x, y int) int {
	fd := campaign.LoadFactionData()
	for _, f := range shownFleets(p.campaign) {
		d := fd.Doctrine(f.Presence.Doctrine)
		if d == nil || f.ToID != loc.ID {
			continue
		}
		if f.Landed() {
			continue // drawn by drawFactionTags
		}
		days := int(f.ArriveDay - p.campaign.StarDate)
		when := "LANDING"
		if days > 0 {
			when = fmt.Sprintf("%d DAYS", days)
		}
		label := fmt.Sprintf("%s %s INBOUND · %s", strings.ToUpper(fleetMorph(p.campaign, d, f).Tag), strings.ToUpper(d.PayloadWord()), when)
		if f.Kind == campaign.FleetShip {
			if f.Mothership || f.FromID == f.ToID {
				continue // in orbit here: drawn by drawFactionTags
			}
			// A rival colony is openly a colony: its own name.
			label = fmt.Sprintf("%s INBOUND · %s", shipTag(p.campaign, d, f), when)
		}
		y = drawTag(screen, label, factionColor(p.campaign, f.Presence.Faction, d), x, y)
	}
	// Ships that left here and where they are heading.
	for _, f := range shownFleets(p.campaign) {
		d := fd.Doctrine(f.Presence.Doctrine)
		if d == nil || f.Kind != campaign.FleetShip || f.Landed() || f.Mothership || f.FromID != loc.ID || f.ToID == loc.ID {
			continue
		}
		dest := "DEEP SPACE"
		if to := p.campaign.Locations[f.ToID]; to != nil && p.campaign.IsSeen(to) {
			dest = strings.ToUpper(to.Name)
		}
		days := int(f.ArriveDay - p.campaign.StarDate)
		label := fmt.Sprintf("%s BOUND FOR %s · %s", shipTag(p.campaign, d, f), dest, plural(max(days, 0), "DAY"))
		if f.Returning {
			label = fmt.Sprintf("%s BOUND FOR ITS MOTHERSHIP · %s", shipTag(p.campaign, d, f), plural(max(days, 0), "DAY"))
		}
		y = drawTag(screen, label, factionColor(p.campaign, f.Presence.Faction, d), x, y)
	}
	return y
}

// shipTag is fleetTag with a human rival's class (expedition_setup_plan.md,
// stage 4): "HUMAN EXPEDITION WARSHIP".
func shipTag(c *campaign.Campaign, d *campaign.Doctrine, f *campaign.Fleet) string {
	if v := c.RivalVessel(f.Presence.Faction); v != nil && !f.Mothership {
		return strings.ToUpper(d.MorphAt(nil).Tag + " " + v.Rival.Make)
	}
	return fleetTag(d, f)
}

// fleetTag names a ship for its tags: the faction as players know it and
// its class ("GREY SCOUT", "GREY MOTHERSHIP"; a doctrine without tiers,
// "HUMAN EXPEDITION SHIP").
func fleetTag(d *campaign.Doctrine, f *campaign.Fleet) string {
	base := strings.ToUpper(d.MorphAt(nil).Tag)
	switch {
	case f.Mothership:
		return base + " MOTHERSHIP"
	case d.TierName(f.ShipTier) != "":
		return base + " " + strings.ToUpper(d.TierName(f.ShipTier))
	}
	return base + " SHIP"
}

func plural(n int, word string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", word)
	}
	return fmt.Sprintf("%d %sS", n, word)
}

// drawTag draws one outlined tag in col and returns the y below it.
func drawTag(screen *ebiten.Image, label string, col color.RGBA, x, y int) int {
	const size = 12
	w, _ := mlge_text.Measure(label, size)
	bw, bh := float32(w)+10, float32(17)
	vector.DrawFilledRect(screen, float32(x), float32(y-1), bw, bh, color.RGBA{col.R / 5, col.G / 5, col.B / 5, 220}, false)
	vector.StrokeRect(screen, float32(x), float32(y-1), bw, bh, 1, col, false)
	mlge_text.Draw(screen, label, size, x+5, y+1, col)
	return y + int(bh) + 4
}

// drawFactionTags draws one outlined tag per seen presence ("XENO NEST"),
// like the tier tag, and returns the y below them.
func drawFactionTags(screen *ebiten.Image, c *campaign.Campaign, loc *campaign.Location, x, y int) int {
	fd := campaign.LoadFactionData()
	// A known ship in orbit here (a mothership, or one docked at it): its
	// class and stance.
	for _, f := range shownFleets(c) {
		d := fd.Doctrine(f.Presence.Doctrine)
		if d == nil || f.Kind != campaign.FleetShip || f.Landed() || f.ToID != loc.ID || !(f.Mothership || f.FromID == f.ToID) {
			continue
		}
		y = drawTag(screen, shipTag(c, d, f)+" IN ORBIT · "+strings.ToUpper(c.Stance(f.Presence.Faction)), factionColor(c, f.Presence.Faction, d), x, y)
	}
	// A known ship landed here: the rival colony by name, with its stance
	// (and its class, for a doctrine with tiers).
	for _, f := range c.LandedFleets(loc.ID) {
		d := fd.Doctrine(f.Presence.Doctrine)
		if d == nil || !fleetShown(f) {
			continue
		}
		col := factionColor(c, f.Presence.Faction, d)
		label := strings.ToUpper(d.MorphAt(loc).Tag + c.FactionSuffix(f.Presence.Faction) + " · " + c.Stance(f.Presence.Faction))
		if len(d.ShipTiers()) > 0 {
			label = fleetTag(d, f) + " · " + strings.ToUpper(c.Stance(f.Presence.Faction))
		} else if v := c.RivalVessel(f.Presence.Faction); v != nil {
			// A human rival's class, seen from afar (stage 4): "EXPEDITION WARSHIP · NEUTRAL".
			label = strings.ToUpper(d.MorphAt(loc).Tag + c.FactionSuffix(f.Presence.Faction) + " " + v.Rival.Make + " · " + c.Stance(f.Presence.Faction))
		}
		const size = 12
		w, _ := mlge_text.Measure(label, size)
		bw, bh := float32(w)+10, float32(17)
		vector.DrawFilledRect(screen, float32(x), float32(y-1), bw, bh, color.RGBA{col.R / 5, col.G / 5, col.B / 5, 220}, false)
		vector.StrokeRect(screen, float32(x), float32(y-1), bw, bh, 1, col, false)
		mlge_text.Draw(screen, label, size, x+5, y+1, col)
		y += int(bh) + 4
	}
	for _, p := range shownPresences(loc) {
		d := fd.Doctrine(p.Doctrine)
		if d == nil {
			continue
		}
		col := factionColor(c, p.Faction, d)
		// The faction's tag and the stage (an observer run with the
		// population).
		label := strings.ToUpper(d.MorphAt(loc).Tag + c.FactionSuffix(p.Faction) + " " + d.StageName(p.Stage))
		if observerRun() {
			label = strings.ToUpper(d.MorphAt(loc).Singular+" "+d.StageName(p.Stage)) + presenceCount(p.Population)
		}
		if p.Faction == campaign.PlayerFaction {
			// The player's own.

			label = strings.ToUpper("your "+d.StageName(p.Stage)) + fmt.Sprintf(" %d", p.Population) // DRAFT
		}
		if p.Dormant {
			label = c.SignalNote(d, loc, p) // phase E: the autonz signal marker
		}
		const size = 12
		w, _ := mlge_text.Measure(label, size)
		bw, bh := float32(w)+10, float32(17)
		vector.DrawFilledRect(screen, float32(x), float32(y-1), bw, bh, color.RGBA{col.R / 5, col.G / 5, col.B / 5, 220}, false)
		vector.StrokeRect(screen, float32(x), float32(y-1), bw, bh, 1, col, false)
		mlge_text.Draw(screen, label, size, x+5, y+1, col)
		y += int(bh) + 4
	}
	return y
}

// drawExpedition is the observer run's panel where the crew lists stand in
// a normal run: where the expedition fleet is, its crew, fuel, hold and
// why it last lifted off (campaign/observer.go).
func (p *starMapPanel) drawExpedition(screen *ebiten.Image, x, y int) {
	lbl := color.RGBA{160, 185, 215, 255}
	mlge_text.Draw(screen, "Expedition", 14, x, y, lbl)
	f := p.campaign.Expedition()
	if f == nil {
		mlge_text.Draw(screen, "Lost.", 13, x, y+24, dashBodyColor)
		return
	}
	where := "in flight to " + p.locName(f.ToID)
	if f.Landed() {
		where = "landed on " + p.locName(f.LandedID)
	}
	lines := []string{
		where,
		fmt.Sprintf("crew %d   fuel %d", f.Presence.Population, f.Presence.Fuel),
		"hold " + holdLine(f.Presence.Stockpile),
	}
	if f.LastMove != "" {
		lines = append(lines, "last lift-off: "+f.LastMove)
	}
	for i, l := range lines {
		mlge_text.Draw(screen, l, 13, x, y+24+i*20, dashBodyColor)
	}
}

func (p *starMapPanel) locName(id string) string {
	if loc := p.campaign.Locations[id]; loc != nil {
		return loc.Name
	}
	return id
}

// holdLine is a stockpile as "metal_ore 100, crystal 100, ..." (by name).
func holdLine(stock map[string]int) string {
	keys := make([]string, 0, len(stock))
	for k := range stock {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", k, stock[k]))
	}
	if len(parts) == 0 {
		return "empty"
	}
	return strings.Join(parts, ", ")
}
