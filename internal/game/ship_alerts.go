package game

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/mlge/resource"
)

// Ship alerts: the red lines near the bottom right of the screen while the
// ship is on screen (never a site, the dashboard or the title), one per
// thing aboard that wants the player now. Each comes from a source in
// shipAlertSources; a source reads the game and changes nothing, and
// nothing here is saved.
//
// Something wrong aboard is an emergency (emergencies.go): add it there, and
// it shows here. To add any other alert, write a source and add it to
// shipAlertSources:
//
//	func dockAlert(s *MainState) (shipAlert, bool) {
//		at, n := ... // read the ship, change nothing
//		if n == 0 {
//			return shipAlert{}, false
//		}
//		return shipAlert{Key: "dock", Text: "DOCKED", Order: 5, At: &at}, true
//	}
//
// The layout, the click and the vmtest state take it from there.

// shipAlert is one active alert.
type shipAlert struct {
	// Key names the alert for the vmtest state and tests.
	Key string
	// Text is the line shown, in capitals (the font is the debug font).
	Text string
	// Order puts the alerts in order, lowest first (the most urgent).
	Order int
	// Icon, when set, is the cell of icons.png (16 by 16) drawn before the
	// text.
	Icon *[2]int
	// At, when set, is the tile a click on the line centres the camera on.
	At *[3]int
}

// alertSource reports the alert it stands for, or false when it is quiet.
type alertSource func(s *MainState) (shipAlert, bool)

// shipAlertSources is the source of every alert that is no emergency: those
// are gathered by emergencies (emergencies.go), and a new one goes there.
var shipAlertSources = []alertSource{
	fightAlert,
	gunsAlert,
	auxPowerAlert,
}

// shipAlerts is the active alerts in order, while this state is the ship
// on screen; nil anywhere else.
func (s *MainState) shipAlerts() []shipAlert {
	if !s.aboardShip() {
		return nil
	}
	var out []shipAlert
	for _, src := range shipAlertSources {
		if a, ok := src(s); ok {
			out = append(out, a)
		}
	}
	for _, e := range s.wm.emergencies(s.wm.shipOfState(s)) {
		out = append(out, e.shipAlert)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

// breachAlert is open hull breaches aboard: how many, and whether every one
// has its Patch ordered. Its place is the breach nearest the camera.
func breachAlert(s *MainState) (shipAlert, bool) {
	sh := s.wm.shipOfState(s) // this deck's ship
	breaches := sh.breaches()
	if len(breaches) == 0 {
		return shipAlert{}, false
	}
	state := "NO PATCH" // DRAFT
	if sh.breachesPatchOrdered() {
		state = "PATCH ORDERED" // DRAFT
	}
	at := s.nearestTile(breaches)
	return shipAlert{
		Key:   "breach",
		Text:  fmt.Sprintf("HULL BREACH x%d - %s", len(breaches), state), // DRAFT
		Order: 0,
		At:    &at,
	}, true
}

// auxPowerAlert is the ship on auxiliary power while the FTL drive is down
// (the damaged opening): stations and pods aboard stay dark till it is
// mended. No place to go to.
func auxPowerAlert(s *MainState) (shipAlert, bool) {
	if s.wm.Campaign == nil || !s.wm.shipOfState(s).record().DriveDown() { // this deck's ship
		return shipAlert{}, false
	}
	return shipAlert{Key: "aux_power", Text: "AUX POWER - FTL DRIVE DOWN", Order: 10}, true // DRAFT
}

// nearestTile is the tile of tiles nearest the camera's centre, those on
// the camera's deck first. tiles is not empty.
func (s *MainState) nearestTile(tiles [][3]int) [3]int {
	st := s.camera.SidebarTiles()
	cx, cy := s.camera.X+st+(s.camera.ViewW()-st)/2, s.camera.Y+s.camera.ViewH()/2
	best, bestD := tiles[0], math.MaxInt
	for _, t := range tiles {
		d := abs(t[0]-cx) + abs(t[1]-cy)
		if t[2] != s.camera.Z {
			d += 1 << 20
		}
		if d < bestD {
			best, bestD = t, d
		}
	}
	return best
}

// Alert layout at the fixed 1152x800 layout: right-aligned at the message
// log's right edge, the lowest line's foot just above the log's top (about
// y=670), no farther left than the log (x 736), so it covers neither the
// resource bar (y 765, x 220 on), the tutorial panel (x 220..728) nor the
// build sidebar (x < 217). Lines stack
// upward, the most urgent on top; past alertMaxLines the last line says how
// many more there are.
const (
	alertRight    = 1136
	alertBottom   = 664
	alertScale    = 2
	alertCharW    = 6  // the debug font's cell
	alertCharH    = 16 //
	alertPadX     = 6
	alertPadY     = 2
	alertGap      = 4
	alertMaxLines = 5
	alertIcon     = 16 * alertScale // an icon's size, and the room it takes
	// alertLeft is the farthest left a line reaches (the message log's left
	// edge, right of the tutorial panel's 728): a longer text is cut.
	alertLeft = 736
)

var (
	alertFill   = color.RGBA{24, 4, 4, 220}
	alertStroke = color.RGBA{200, 30, 30, 255}
	alertTint   = color.RGBA{255, 60, 50, 255}
)

// alertLine is one drawn line: its text, the alert it is (nil for the
// "more" line) and its screen rect.
type alertLine struct {
	text       string
	alert      *shipAlert
	x, y, w, h int
}

// alertLayout is where each active alert's line goes this frame.
func (s *MainState) alertLayout() []alertLine {
	alerts := s.shipAlerts()
	if len(alerts) == 0 {
		return nil
	}
	var lines []alertLine
	for i := range alerts {
		if len(alerts) > alertMaxLines && i == alertMaxLines-1 {
			lines = append(lines, alertLine{text: fmt.Sprintf("+%d MORE ALERTS", len(alerts)-i)}) // DRAFT
			break
		}
		lines = append(lines, alertLine{text: alerts[i].Text, alert: &alerts[i]})
	}
	h := alertCharH*alertScale + alertPadY*2
	y := alertBottom - len(lines)*h - (len(lines)-1)*alertGap
	maxChars := (alertRight - alertLeft - alertPadX*2) / (alertCharW * alertScale)
	for i := range lines {
		room, icon := maxChars, 0
		if a := lines[i].alert; a != nil && a.Icon != nil {
			icon = alertIcon + alertPadX
			room -= (icon + alertCharW*alertScale - 1) / (alertCharW * alertScale)
		}
		if len(lines[i].text) > room {
			lines[i].text = lines[i].text[:room-1] + "~"
		}
		w := len(lines[i].text)*alertCharW*alertScale + alertPadX*2 + icon
		lines[i].x, lines[i].y, lines[i].w, lines[i].h = alertRight-w, y, w, h
		y += h + alertGap
	}
	return lines
}

// alertGlyphs is the scratch image a line's text is drawn on at 1x before
// it is scaled and tinted onto the screen.
var alertGlyphs *ebiten.Image

// drawShipAlerts draws the active alerts' lines, the boxes pulsing gently.
func (s *MainState) drawShipAlerts(screen *ebiten.Image) {
	lines := s.alertLayout()
	if len(lines) == 0 {
		return
	}
	if alertGlyphs == nil {
		alertGlyphs = ebiten.NewImage(config.Global().ScreenWidth, alertCharH)
	}
	pulse := float32(0.6 + 0.4*math.Sin(float64(s.tick)*0.08))
	for _, l := range lines {
		vector.DrawFilledRect(screen, float32(l.x), float32(l.y), float32(l.w), float32(l.h), alertFill, false)
		stroke := alertStroke
		stroke.A = uint8(120 + 135*pulse)
		vector.StrokeRect(screen, float32(l.x), float32(l.y), float32(l.w), float32(l.h), 1, stroke, false)
		alertGlyphs.Clear()
		ebitenutil.DebugPrintAt(alertGlyphs, l.text, 0, 0)
		x := l.x + alertPadX
		if a := l.alert; a != nil && a.Icon != nil {
			if tex := resource.Textures["icons"]; tex != nil {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(alertScale, alertScale)
				op.GeoM.Translate(float64(x), float64(l.y+alertPadY))
				screen.DrawImage(tex.SubImage(image.Rect(a.Icon[0], a.Icon[1], a.Icon[0]+16, a.Icon[1]+16)).(*ebiten.Image), op)
			}
			x += alertIcon + alertPadX
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(alertScale, alertScale)
		op.GeoM.Translate(float64(x), float64(l.y+alertPadY))
		op.ColorScale.ScaleWithColor(alertTint)
		screen.DrawImage(alertGlyphs, op)
	}
}

// alertAt is the alert whose line is under (x, y); ok reports a line is
// there (alert nil for the "more" line).
func (s *MainState) alertAt(x, y int) (a *shipAlert, ok bool) {
	for _, l := range s.alertLayout() {
		if x >= l.x && x < l.x+l.w && y >= l.y && y < l.y+l.h {
			return l.alert, true
		}
	}
	return nil, false
}

// clickAlert takes a click at (x, y) on an alert's line: the camera goes
// to its place. It reports whether the click was on a line.
func (s *MainState) clickAlert(x, y int) bool {
	a, ok := s.alertAt(x, y)
	if !ok {
		return false
	}
	if a != nil && a.At != nil {
		s.followEntity = nil
		s.camera.CenterOn(a.At[0], a.At[1], a.At[2])
	}
	return true
}

// vmShipAlerts is the vmtest state's "alerts": each active alert's key and
// text, in order, on the ship on screen; empty elsewhere.
func vmShipAlerts(s *MainState) []map[string]any {
	out := []map[string]any{}
	if s == nil {
		return out
	}
	for _, a := range s.shipAlerts() {
		out = append(out, map[string]any{"key": a.Key, "text": a.Text})
	}
	return out
}

// breachMarkerColor is the outline drawn on each open breach tile: an
// outline only, faint, so the breach's own art shows through.
var breachMarkerColor = color.NRGBA{255, 50, 40, 255}

// drawBreachMarkers outlines each hull breach on the camera's deck in
// pulsing red, so a breach can be found on the ship.
func (s *MainState) drawBreachMarkers(img *ebiten.Image) {
	if !s.aboardShip() {
		return
	}
	tw, th := float32(s.camera.TileW), float32(s.camera.TileH)
	clr := breachMarkerColor
	clr.A = uint8(70 + 80*(0.5+0.5*math.Sin(float64(s.tick)*0.1)))
	for _, b := range s.wm.shipOfState(s).breaches() {
		if b[2] != s.camera.Z || b[0] < s.camera.X || b[0] >= s.camera.X+s.camera.ViewW() || b[1] < s.camera.Y || b[1] >= s.camera.Y+s.camera.ViewH() {
			continue
		}
		sx, sy := s.camera.WorldToScreenF(b[0], b[1])
		vector.StrokeRect(img, float32(sx)+1, float32(sy)+1, tw-2, th-2, 1.5, clr, false)
	}
}
