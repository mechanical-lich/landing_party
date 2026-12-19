package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// New Expedition's Vessel, Mission and Crew rows (expedition_setup_plan.md,
// stage 1): under Race, for a human run only. Each starts on Random
// (decision 5); a short line under each says what the choice changes. The
// guided first landing locks them to its colony ship with a standard crew
// (decision 10).

// setupRow is one of the three rows: its choice (0 is Random) and buttons.
type setupRow struct {
	key        string // vessel, mission, crew
	label      string
	pick       int
	prev, next *minui.Button
}

// Row tops (the label sits 6 below, the line under it 31 below).
const (
	setupRowTop  = 562 // below Race's line (titleRaceTop)
	setupRowStep = 46
)

// setupLaunchTop is the Launch button's top, below the rows.
const setupLaunchTop = setupRowTop + 3*setupRowStep + 12

func (ts *TitleState) buildSetupRows() {
	cx := config.Global().ScreenWidth / 2
	for i, r := range []*setupRow{
		{key: "vessel", label: "Vessel:"},   // DRAFT
		{key: "mission", label: "Mission:"}, // DRAFT
		{key: "crew", label: "Crew:"},       // DRAFT
	} {
		y := setupRowTop + i*setupRowStep
		r.prev = minui.NewButton(r.key+"_prev", "<")
		r.prev.SetPosition(cx-20, y)
		r.prev.SetSize(28, 28)
		r.next = minui.NewButton(r.key+"_next", ">")
		r.next.SetPosition(cx+132, y)
		r.next.SetSize(28, 28)
		row := r
		r.prev.OnClick = func() { ts.stepSetup(row, -1) }
		r.next.OnClick = func() { ts.stepSetup(row, 1) }
		ts.setupRows = append(ts.setupRows, r)
	}
}

// setupChoices is how many choices a row has, Random included.
func setupChoices(key string) int {
	d := expedition.Get()
	switch key {
	case "vessel":
		return len(d.Vessels) + 1
	case "mission":
		return len(d.Missions) + 1
	}
	return len(expedition.Sizes) + 1
}

// stepSetup moves a row's choice by d, wrapping through Random.
func (ts *TitleState) stepSetup(r *setupRow, d int) {
	if n := setupChoices(r.key); n > 0 {
		r.pick = ((r.pick+d)%n + n) % n
	}
}

// setupShown reports whether the rows show: a human run (not another
// race, not an observer run), with the data loaded.
func (ts *TitleState) setupShown() bool {
	return !ts.raceIsNotColony() && !config.Global().ObserverMode && len(expedition.Get().Vessels) > 0
}

// setupLocked reports the rows locked by the guided first landing.
func (ts *TitleState) setupLocked() bool { return ts.tutorialToggle.IsOn() }

// setupPicks is the rows' choices (Random as ""); the tutorial's when
// locked.
func (ts *TitleState) setupPicks() expedition.Picks {
	d := expedition.Get()
	if !ts.setupShown() {
		return expedition.Picks{}
	}
	if ts.setupLocked() {
		return d.Tutorial
	}
	var p expedition.Picks
	for _, r := range ts.setupRows {
		if r.pick <= 0 {
			continue
		}
		i := r.pick - 1
		switch r.key {
		case "vessel":
			p.Vessel = d.Vessels[i].ID
		case "mission":
			p.Mission = d.Missions[i].ID
		case "crew":
			p.Crew = expedition.Sizes[i]
		}
	}
	return p
}

// setupValue is a row's shown choice and the line under it.
func (ts *TitleState) setupValue(r *setupRow) (name, blurb string) {
	d := expedition.Get()
	p := ts.setupPicks()
	random := "Random" // DRAFT
	switch r.key {
	case "vessel":
		if v := d.Vessel(p.Vessel); v != nil {
			return v.Name, v.Blurb
		}
	case "mission":
		if m := d.Mission(p.Mission); m != nil {
			return m.Name, m.Blurb
		}
	case "crew":
		if s := d.Size(p.Crew); s != nil {
			name = s.Name
			if v := d.Vessel(p.Vessel); v != nil {
				name = fmt.Sprintf("%s (%d)", s.Name, v.Crew[s.ID]) // DRAFT
			}
			return name, s.Blurb
		}
	}
	return random, d.RandomBlurb
}

// setupNames is the rows' shown choices, for the vmtest state.
func (ts *TitleState) setupNames() []any {
	var out []any
	for _, r := range ts.setupRows {
		n, _ := ts.setupValue(r)
		out = append(out, n)
	}
	return out
}

func (ts *TitleState) updateSetupRows() {
	if !ts.setupShown() || ts.setupLocked() {
		return
	}
	for _, r := range ts.setupRows {
		r.prev.Update()
		r.next.Update()
	}
}

// setupLockedLine is the line under the rows while the guided first
// landing holds them.
const setupLockedLine = "Locked: the guided first landing sails a colony ship with a standard crew." // DRAFT

func (ts *TitleState) drawSetupRows(screen *ebiten.Image) {
	if !ts.setupShown() {
		return
	}
	cx := config.Global().ScreenWidth / 2
	lx := cx - 150
	lbl := color.RGBA{180, 210, 255, 255}
	val := color.RGBA{220, 230, 255, 255}
	sub := color.RGBA{150, 170, 195, 255}
	locked := ts.setupLocked()
	if locked {
		val = color.RGBA{140, 150, 170, 255}
	}
	for i, r := range ts.setupRows {
		y := setupRowTop + i*setupRowStep
		mlge_text.Draw(screen, r.label, 14, lx, y+6, lbl)
		if !locked {
			r.prev.Draw(screen)
			r.next.Draw(screen)
		}
		name, blurb := ts.setupValue(r)
		nw, _ := mlge_text.Measure(name, 14)
		mlge_text.Draw(screen, name, 14, cx+74-int(nw)/2, y+5, val)
		if locked {
			if i == len(ts.setupRows)-1 {
				blurb = setupLockedLine
			} else {
				blurb = ""
			}
		}
		if blurb != "" {
			mlge_text.Draw(screen, blurb, 12, lx, y+31, sub)
		}
	}
}
