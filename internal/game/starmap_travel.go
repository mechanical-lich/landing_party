package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The Star Map's travel control (docs/brainstorm/ftl_travel_plan.md, stage
// 2): Travel Here opens a modal offering both modes for the destination,
// each with its fuel, its days and its warning. Before an FTL hop it lists
// who is awake aboard; with anyone on the list the FTL button reads as a
// warning and asks once to confirm. It never forbids the hop.

const (
	tmW = 600
	tmH = 260
)

// tmWarn is the FTL button's colour-free warning text marker.
var tmWarnColor = color.RGBA{240, 170, 90, 255}

func (p *starMapPanel) buildTravelModal(sw, sh int) {
	m := minui.NewModal("sm_travel_modal", "Travel", tmW, tmH)
	// Below the tutorial's panel (top right), so its buttons stay clear.
	m.SetPosition((sw-tmW)/2, sh/2-100)
	m.OnClose = func() { p.closeTravelModal() }
	p.tmFTL = minui.NewLabel("sm_tm_ftl", "")
	p.tmFTL.SetSize(tmW-180, 22)
	p.tmFTL.SetPosition(20, 16)
	m.AddChild(p.tmFTL)
	p.tmShield = minui.NewLabelWithColor("sm_tm_shield", "", color.RGBA{150, 170, 195, 255})
	p.tmShield.SetSize(tmW-180, 20)
	p.tmShield.SetPosition(20, 38)
	m.AddChild(p.tmShield)
	p.tmAwake = minui.NewLabelWithColor("sm_tm_awake", "", tmWarnColor)
	p.tmAwake.SetSize(tmW-40, 40)
	p.tmAwake.SetPosition(20, 62)
	m.AddChild(p.tmAwake)
	p.tmRegular = minui.NewLabel("sm_tm_regular", "")
	p.tmRegular.SetSize(tmW-180, 22)
	p.tmRegular.SetPosition(20, 112)
	m.AddChild(p.tmRegular)
	p.tmFTLBtn = minui.NewButton("sm_tm_ftl_btn", "FTL jump") // DRAFT
	p.tmFTLBtn.SetPosition(tmW-160, 12)
	p.tmFTLBtn.SetSize(140, 28)
	p.tmFTLBtn.OnClick = p.travelFTL
	m.AddChild(p.tmFTLBtn)
	p.tmRegularBtn = minui.NewButton("sm_tm_regular_btn", "Regular speed") // DRAFT
	p.tmRegularBtn.SetPosition(tmW-160, 108)
	p.tmRegularBtn.SetSize(140, 28)
	p.tmRegularBtn.OnClick = p.travelRegular
	m.AddChild(p.tmRegularBtn)
	note := minui.NewLabelWithColor("sm_tm_note", "Regular speed is safe awake. FTL is safe only asleep. A gate is always safe.", color.RGBA{150, 170, 195, 255}) // DRAFT
	note.SetSize(tmW-40, 22)
	note.SetPosition(20, 150)
	m.AddChild(note)
	cancel := minui.NewButton("sm_tm_cancel", "Cancel")
	cancel.SetPosition((tmW-100)/2, tmH-80)
	cancel.SetSize(100, 28)
	cancel.OnClick = p.closeTravelModal
	m.AddChild(cancel)
	m.SetVisible(false)
	p.travelModal = m
}

// openTravelModal shows the two modes for loc.
func (p *starMapPanel) openTravelModal(loc *campaign.Location) {
	p.travelTo = loc.ID
	p.ftlArmed = false
	p.travelModal.Title = "Travel to " + p.campaign.KnownName(loc) // DRAFT
	p.fillTravelModal()
	p.travelModal.SetVisible(true)
	p.travelOpen = true
}

func (p *starMapPanel) closeTravelModal() {
	p.addingStop = false
	p.travelModal.SetVisible(false)
	p.travelOpen = false
	p.ftlArmed = false
}

// pilotDays is a regular-speed plan's days with a Pilot at the helm the
// whole way.
func pilotDays(pl campaign.TravelPlan) int {
	mult := float64(max(campaign.TravelCfg().RegularDaysMult, 1))
	return int(math.Ceil(float64(pl.MaxDays()) * stationsCfg().PilotDaysMult / mult))
}

// planDays is a plan's length for a line: "4 to 5 days", "16 days".
func planDays(pl campaign.TravelPlan) string {
	lo, hi := pl.MinDays(), pl.MaxDays()
	s := fmt.Sprintf("%d days", hi) // DRAFT
	if lo != hi {
		s = fmt.Sprintf("%d to %d days", max(lo, 1), hi) // DRAFT
	}
	if pl.CanRunLong {
		s += ", sometimes longer" // DRAFT
	}
	return s
}

// fillTravelModal writes the modes' lines and buttons for the destination
// as things stand (fuel and who is awake change while it is open).
func (p *starMapPanel) fillTravelModal() {
	ftl := p.campaign.Plan(p.legShip(), p.travelTo, campaign.ModeFTL) // a stop: from where the ship will be (stage 6)
	reg := p.campaign.Plan(p.legShip(), p.travelTo, campaign.ModeRegular)
	fuel := p.fuelAvailable()
	// The navigation table staffed now plots the hop for less (ship
	// stations, stage 2a); a Pilot aboard flies regular speed faster.
	ftlFuel := ftl.Fuel - int(math.Round(float64(ftl.Fuel)*navCut(p.ship().navShare(p.ship().staff))))
	p.tmFTL.Text = fmt.Sprintf("FTL: fuel %d / %d, %s", ftlFuel, fuel, planDays(ftl)) // DRAFT
	p.tmShield.Text = ""
	if p.ship().hasShieldRun() {
		// What the hop costs the shield (stage 4).
		cond := p.ship().shieldCondition()
		after := shieldAfterWear(cond, ftl.Fuel)
		p.tmShield.Text = fmt.Sprintf("Shield %d to %d (%s)", cond, after, shieldBand(after)) // DRAFT
	}
	p.tmRegular.Text = fmt.Sprintf("Regular speed: fuel %d / %d, %s", reg.Fuel, fuel, planDays(reg)) // DRAFT
	if lvl := p.ship().level(); lvl != nil && workerai.JobHolders(lvl, p.ship().name(), jobPilot, nil) > 0 {
		p.tmRegular.Text += fmt.Sprintf(" (%d with a Pilot)", pilotDays(reg)) // DRAFT
	}
	awake := p.ship().awakeAboard()
	switch {
	case len(awake) == 0:
		p.tmAwake.Text = "Everyone aboard is asleep." // DRAFT
		p.tmFTLBtn.Text = "FTL jump"                  // DRAFT
	case p.ftlArmed:
		p.tmAwake.Text = fmt.Sprintf("Awake through the hop: %s. Click again to jump anyway.", strings.Join(awake, ", ")) // DRAFT
		p.tmFTLBtn.Text = fmt.Sprintf("Jump: %d awake", len(awake))                                                       // DRAFT
	default:
		p.tmAwake.Text = fmt.Sprintf("Awake through the hop: %s.", strings.Join(awake, ", ")) // DRAFT
		p.tmFTLBtn.Text = fmt.Sprintf("FTL (%d awake)", len(awake))                           // DRAFT
	}
	p.tmFTLBtn.SetEnabled(fuel >= ftlFuel)
	if r := ftlRefuses(p.ship(), campaign.ModeFTL); r == noDriveReason {
		// A ship launched from a shipyard with no drive built aboard.
		p.tmFTL.Text = "FTL: no drive" // DRAFT
		p.tmShield.Text = ""
		p.tmAwake.Text = "There is no FTL drive aboard. Regular speed only until one is built." // DRAFT
		p.tmFTLBtn.Text = "No drive"                                                            // DRAFT
		p.tmFTLBtn.SetEnabled(false)
	} else if r != "" {
		// The damaged opening: no FTL on auxiliary power (opening.go).
		p.tmFTL.Text = "FTL: drive down" // DRAFT
		p.tmShield.Text = ""
		p.tmAwake.Text = "The FTL drive is down. Regular speed only until it is repaired." // DRAFT
		p.tmFTLBtn.Text = "Drive down"                                                     // DRAFT
		p.tmFTLBtn.SetEnabled(false)
	}
	p.tmRegularBtn.SetEnabled(fuel >= reg.Fuel)
}

func (p *starMapPanel) updateTravelModal() {
	p.fillTravelModal()
	p.travelModal.Update()
}

// travelFTL is the FTL button: with people awake the first click arms it
// (the warning), the second jumps.
func (p *starMapPanel) travelFTL() {
	if len(p.ship().awakeAboard()) > 0 && !p.ftlArmed {
		p.ftlArmed = true
		p.fillTravelModal()
		return
	}
	p.beginJourney(campaign.ModeFTL)
}

func (p *starMapPanel) travelRegular() { p.beginJourney(campaign.ModeRegular) }

// beginJourney sets off in mode and closes the modal.
func (p *starMapPanel) beginJourney(mode string) {
	to := p.travelTo
	stop := p.addingStop
	p.closeTravelModal()
	if stop {
		p.finishStop(to, mode) // Add stop's window (stage 6)
		return
	}
	if err := p.wm.BeginJourney(to, mode); err != nil {
		p.status = "Travel failed: " + err.Error()
		return
	}
	if p.ship().record().InTransit() {
		p.status = p.wm.transitLine() + "." // DRAFT
	} else {
		p.status = fmt.Sprintf("In orbit over %s.", p.campaign.KnownName(p.campaign.ShipLocation(p.ship().record())))
	}
	p.refreshLocations()
	p.refreshCrew()
}

// drawTransit draws the ship between its two ends while in transit: a line
// from where it left to where it is bound, and the ship where it is along
// it.
func (p *starMapPanel) drawTransit(canvas *ebiten.Image) {
	t := p.ship().transit()
	if t == nil {
		return
	}
	a, b := p.campaign.Locations[t.From], p.campaign.Locations[t.To]
	if a == nil || b == nil {
		return
	}
	ax, ay := p.worldToScreen(a.X, a.Y)
	bx, by := p.worldToScreen(b.X, b.Y)
	col := color.RGBA{120, 220, 255, 220}
	if t.Mode == campaign.ModeFTL {
		col = color.RGBA{200, 150, 255, 220}
	}
	drawDashedLine(canvas, ax, ay, bx, by, 2, 4, 1, color.RGBA{col.R, col.G, col.B, 120})
	f := float32(0)
	if t.Ticks > 0 {
		f = float32(t.Done) / float32(t.Ticks)
	}
	sx, sy := ax+(bx-ax)*f, ay+(by-ay)*f
	vector.DrawFilledCircle(canvas, sx, sy, 5, col, true)
	vector.StrokeCircle(canvas, sx, sy, 8, 1.5, col, true)
}

// ship is the ship the Star Map shows and plans for: the ship in view
// (multiple_ships_plan.md, stage 3 makes it the ship selected on the map).
func (p *starMapPanel) ship() *playerShip { return p.wm.viewedShip() }

// shipOpening is that ship's damage from the crossing (nil: sound, or no
// ship).
func (p *starMapPanel) shipOpening() *campaign.Opening {
	if r := p.ship().record(); r != nil {
		return r.Opening
	}
	return nil
}

// shipPlace is where that ship is ("" with none).
func (p *starMapPanel) shipPlace() string {
	if r := p.ship().record(); r != nil {
		return r.LocationID
	}
	return ""
}
