package game

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/mlge/ecs"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The Ships tab's transfer section (multiple ships stage 4): with another
// of the player's ships at the same place as the ship in view, its people
// (awake, or asleep in their pods) and its hold's cargo move across. Shown
// only with two or more ships. DRAFT text.

// transferSection is the Ships tab's transfer controls.
type transferSection struct {
	p      *shipsPanel
	target string // the ship moved to

	otherBtn   *minui.Button
	people     *minui.ListBox
	cargo      *minui.ListBox
	sendPerBtn *minui.Button
	amount     *minui.TextInput
	sendCarBtn *minui.Button

	awake  []*ecs.Entity // people rows: the awake, then the pods
	pods   []*ecs.Entity
	stocks []string // cargo rows' blueprints
}

// transferTop is the section's top.
const transferTop = dashContentTop + 205

func newTransferSection(p *shipsPanel) *transferSection {
	x := &transferSection{p: p}
	x.otherBtn = minui.NewButton("dash_xfer_other", "Other ship") // DRAFT
	x.otherBtn.SetPosition(1030, transferTop-4)
	x.otherBtn.SetSize(100, 22)
	x.otherBtn.OnClick = x.nextTarget
	x.people = minui.NewListBox("dash_xfer_people", nil)
	x.people.SetBounds(minui.Rect{X: 700, Y: transferTop + 26, Width: 210, Height: 200})
	x.people.Layout()
	x.cargo = minui.NewListBox("dash_xfer_cargo", nil)
	x.cargo.SetBounds(minui.Rect{X: 920, Y: transferTop + 26, Width: 210, Height: 200})
	x.cargo.Layout()
	x.sendPerBtn = minui.NewButton("dash_xfer_person", "Send across") // DRAFT
	x.sendPerBtn.SetPosition(700, transferTop+232)
	x.sendPerBtn.SetSize(210, 26)
	x.sendPerBtn.OnClick = x.sendPerson
	x.amount = minui.NewTextInput("dash_xfer_amount", "")
	x.amount.SetPosition(920, transferTop+232)
	x.amount.SetSize(70, 26)
	x.sendCarBtn = minui.NewButton("dash_xfer_cargo_send", "Send cargo") // DRAFT
	x.sendCarBtn.SetPosition(1000, transferTop+232)
	x.sendCarBtn.SetSize(130, 26)
	x.sendCarBtn.OnClick = x.sendCargo
	return x
}

// shown reports the section: two or more ships.
func (x *transferSection) shown() bool { return x.p.wm.manyShips() }

// others is the ships at the ship in view's place.
func (x *transferSection) others() []*playerShip { return x.p.wm.shipsWith(x.p.wm.viewedShip()) }

// to is the ship moved to, nil with none at the place.
func (x *transferSection) to() *playerShip {
	others := x.others()
	for _, o := range others {
		if o.rec.ID == x.target {
			return o
		}
	}
	if len(others) > 0 {
		x.target = others[0].rec.ID
		return others[0]
	}
	return nil
}

// nextTarget moves to the next ship at the place.
func (x *transferSection) nextTarget() {
	others := x.others()
	for i, o := range others {
		if o.rec.ID == x.target {
			x.target = others[(i+1)%len(others)].rec.ID
			x.refresh()
			return
		}
	}
}

func (x *transferSection) refresh() {
	if !x.shown() {
		return
	}
	sh := x.p.wm.viewedShip()
	x.awake, x.pods, x.stocks = sh.transferable(), sh.sleepersAboard(), nil
	var rows []string
	for _, e := range x.awake {
		rows = append(rows, colonistName(e))
	}
	for _, pod := range x.pods {
		rows = append(rows, components.StasisPodOf(pod).Sleeper.Name+" (asleep)") // DRAFT
	}
	x.people.SetItems(rows)
	x.people.SelectedIndex = -1
	hold := storage.Summarize(storage.ShipProvider{Level: sh.level()}, []string{sh.name()})
	for bp, n := range hold {
		if n > 0 {
			x.stocks = append(x.stocks, bp)
		}
	}
	sort.Strings(x.stocks)
	rows = nil
	for _, bp := range x.stocks {
		rows = append(rows, fmt.Sprintf("%s  %d", displayMaterialName(bp), hold[bp]))
	}
	x.cargo.SetItems(rows)
	x.cargo.SelectedIndex = -1
}

func (x *transferSection) update() {
	if !x.shown() {
		return
	}
	ok := x.to() != nil
	x.people.Update()
	x.cargo.Update()
	x.amount.Update()
	x.sendPerBtn.SetEnabled(ok && x.people.SelectedIndex >= 0)
	x.sendCarBtn.SetEnabled(ok && x.cargo.SelectedIndex >= 0)
	x.sendPerBtn.Update()
	x.sendCarBtn.Update()
	if len(x.others()) > 1 {
		x.otherBtn.Update()
	}
}

// sendPerson moves the selected person across.
func (x *transferSection) sendPerson() {
	to, i := x.to(), x.people.SelectedIndex
	if to == nil || i < 0 {
		return
	}
	var err error
	if i < len(x.awake) {
		err = x.p.wm.TransferPerson(x.awake[i], to.rec.ID)
	} else if i-len(x.awake) < len(x.pods) {
		err = x.p.wm.TransferSleeper(x.pods[i-len(x.awake)], to.rec.ID)
	}
	if err != nil {
		x.p.status = "Not moved: " + err.Error() // DRAFT
	} else {
		x.p.status = "Sent across to " + to.title() + "." // DRAFT
	}
	x.p.refresh()
}

// sendCargo moves the amount typed (all of it, with none typed) of the
// selected stock across.
func (x *transferSection) sendCargo() {
	to, i := x.to(), x.cargo.SelectedIndex
	if to == nil || i < 0 || i >= len(x.stocks) {
		return
	}
	sh := x.p.wm.viewedShip()
	bp := x.stocks[i]
	qty, err := strconv.Atoi(x.amount.Text)
	if x.amount.Text == "" {
		qty, err = storage.CountResource(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}, bp), nil
	}
	if err != nil {
		x.p.status = "Not moved: enter a whole number" // DRAFT
		return
	}
	n, err := x.p.wm.TransferCargo(sh.rec.ID, to.rec.ID, bp, qty)
	if err != nil {
		x.p.status = "Not moved: " + err.Error() // DRAFT
	} else {
		x.p.status = fmt.Sprintf("Sent %d %s across to %s.", n, displayMaterialName(bp), to.title()) // DRAFT
	}
	x.amount.SetText("")
	x.p.refresh()
}

func (x *transferSection) draw(screen *ebiten.Image) {
	if !x.shown() {
		return
	}
	to := x.to()
	if to == nil {
		mlge_text.Draw(screen, "No other ship of yours is here to move people or cargo to.", 13, 700, transferTop, dashBodyColor) // DRAFT
		return
	}
	mlge_text.Draw(screen, "Move across to "+to.title(), 14, 700, transferTop, dashTitleColor) // DRAFT
	if len(x.others()) > 1 {
		x.otherBtn.Draw(screen)
	}
	x.people.Draw(screen)
	x.cargo.Draw(screen)
	x.sendPerBtn.Draw(screen)
	x.amount.Draw(screen)
	x.sendCarBtn.Draw(screen)
}
