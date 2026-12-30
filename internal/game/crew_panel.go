package game

import (
	"fmt"
	"github.com/mechanical-lich/landing_party/internal/world"
	"image/color"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/state"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// crewPanel is a read-only crew inspector: a roster list on the left (everyone
// aboard the ship plus everyone planetside), and the selected colonist's
// location, vitals, stats, and equipment on the right.
type crewPanel struct {
	campaign *campaign.Campaign
	wm       *WorldManager
	list     *minui.ListBox
	crew     []crewMember
	// summary is the colony at a glance (colonist lives, stage 4); wounds
	// the crew's wounds and medkits (wounds stage 1).
	summary, wounds string
	// levels is where wounds counts what is held, with no ship left.
	levels []*world.Level
}

type crewMember struct {
	ent    *ecs.Entity
	onShip bool
	// prisoner: held, listed apart after the crew (getting a ship, stage 2).
	prisoner bool
	// site is the world a race run's body is on; summary stands for a
	// frozen world's bodies (Tier 1's units), ent nil.
	site, summary string
}

func newCrewPanel(c *campaign.Campaign, wm *WorldManager) *crewPanel {
	p := &crewPanel{campaign: c, wm: wm}
	cfg := config.Global()
	p.list = minui.NewListBox("dash_crew_list", nil)
	p.list.SetBounds(minui.Rect{X: 20, Y: dashContentTop + 16, Width: 360, Height: cfg.ScreenHeight - dashContentTop - 56})
	p.list.Layout()
	p.refresh()
	return p
}

func (p *crewPanel) Enter() { p.refresh() }

func (p *crewPanel) refresh() {
	p.crew = p.crew[:0]
	p.levels = nil
	var labels []string
	if spreadRun() {
		labels = p.raceRows()
		p.setRows(labels)
		return
	}
	if p.wm.noShipLeft() {
		labels = p.colonyRows()
		p.summary = p.colonySummary()
		p.wounds = woundSummary(p.levels, p.people())
		p.setRows(labels)
		return
	}
	// The crew list is the ship in view's and the world it orbits.
	sh := p.wm.viewedShip()
	for _, e := range sh.colonists() {
		p.crew = append(p.crew, crewMember{ent: e, onShip: true})
		labels = append(labels, entityDisplayName(e)+woundTag(e)+underfedTag(e)+crewLifeTag(e)+"  · "+p.wm.shipWord(sh))
	}
	siteName := "Planetside"
	if loc := p.wm.orbitOf(sh); loc != nil && p.wm.Current() != nil {
		siteName = loc.Name
	}
	for _, e := range p.wm.PlanetColonists() {
		p.crew = append(p.crew, crewMember{ent: e, onShip: false})
		labels = append(labels, entityDisplayName(e)+woundTag(e)+underfedTag(e)+crewLifeTag(e)+"  · "+siteName)
	}
	// The young (colonist lives, stage 4): not workers, still crew.
	for i, ms := range []*MainState{sh.state(), p.wm.Current()} {
		if ms == nil || ms.level == nil {
			continue
		}
		where := p.wm.shipWord(sh)
		if i == 1 {
			where = siteName
		}
		for _, e := range ms.level.Entities {
			if components.LifeOf(e) == nil || e.HasComponent(components.Worker) || e.HasComponent(rlcomponents.Dead) {
				continue
			}
			p.crew = append(p.crew, crewMember{ent: e, onShip: i == 0})
			labels = append(labels, colonistName(e)+crewLifeTag(e)+"  · "+where)
		}
	}
	// Prisoners (getting a ship, stage 2): apart, after the crew, on the
	// ship in view and the deck or world it is over.
	for i, ms := range []*MainState{sh.state(), p.wm.Current()} {
		if ms == nil || ms.level == nil || i == 1 && ms == sh.state() {
			continue
		}
		where := p.wm.shipWord(sh)
		if i == 1 {
			where = siteName
		}
		for _, e := range prisonersOn(ms.level) {
			p.crew = append(p.crew, crewMember{ent: e, onShip: i == 0, prisoner: true})
			labels = append(labels, colonistName(e)+prisonerTag(p.wm, ms.level, e)+"  · "+where)
		}
	}
	p.summary = p.colonySummary()
	p.wounds = p.woundSummary()
	p.setRows(labels)
}

// setRows puts labels in the list, keeping the selection.
func (p *crewPanel) setRows(labels []string) {
	if len(labels) == 0 {
		labels = []string{"(no crew)"}
	}
	sel := p.list.SelectedIndex
	p.list.SetItems(labels)
	if sel >= 0 && sel < len(p.crew) {
		p.list.SelectedIndex = sel
	} else if len(p.crew) > 0 {
		p.list.SelectedIndex = 0
	}
}

func (p *crewPanel) selected() (crewMember, bool) {
	i := p.list.SelectedIndex
	if i < 0 || i >= len(p.crew) {
		return crewMember{}, false
	}
	return p.crew[i], true
}

func (p *crewPanel) Update()                          { p.list.Update() }
func (p *crewPanel) Transition() state.StateInterface { return nil }

func (p *crewPanel) Draw(screen *ebiten.Image) {
	p.list.Draw(screen)
	if p.summary != "" {
		mlge_text.Draw(screen, p.summary, 12, 20, dashContentTop, color.RGBA{170, 200, 240, 255})
	}
	if p.wounds != "" {
		mlge_text.Draw(screen, p.wounds, 12, 20, cfgScreenHeight()-34, color.RGBA{240, 190, 170, 255})
	}

	cm, ok := p.selected()
	if !ok {
		mlge_text.Draw(screen, "Select a crew member.", 14, 420, dashContentTop+40, dashBodyColor)
		return
	}
	e := cm.ent
	x := 420
	y := dashContentTop + 20
	hdr := color.RGBA{200, 220, 255, 255}
	if e == nil {
		// A frozen world of a race run: its bodies by type (Tier 1's record).
		mlge_text.Draw(screen, cm.site, 22, x, y, color.RGBA{230, 240, 255, 255})
		mlge_text.Draw(screen, cm.summary, 14, x, y+34, dashBodyColor)
		mlge_text.Draw(screen, "Not loaded: View it to see each one.", 13, x, y+60, color.RGBA{150, 170, 195, 255}) // DRAFT
		return
	}

	mlge_text.Draw(screen, colonistName(e), 22, x, y, color.RGBA{230, 240, 255, 255})
	y += 34

	loc := "Aboard the Ship"
	if p.wm.manyShips() {
		loc = "Aboard " + p.wm.viewedShip().title() // DRAFT
	}
	if cm.site != "" {
		loc = "On " + cm.site
		if line := unitTypeLine(p.campaign, e); line != "" {
			loc = line + "  ·  " + loc
		}
	} else if !cm.onShip {
		loc = "Planetside"
		if l := p.wm.orbitLocation(); l != nil && p.wm.Current() != nil {
			loc = "On " + l.Name
		}
	}
	mlge_text.Draw(screen, loc, 14, x, y, color.RGBA{170, 200, 240, 255})
	y += 36
	if cm.prisoner {
		lvl := p.wm.prisonerLevel(e)
		if lvl != nil {
			for _, line := range p.wm.prisonerLines(lvl, e)[1:] {
				mlge_text.Draw(screen, line, 13, x, y, color.RGBA{240, 210, 150, 255})
				y += 20
			}
			y += 12
		}
	}

	// Who they are (colonist lives, stage 0): age, origin, traits.
	if l := components.LifeOf(e); l != nil {
		mlge_text.Draw(screen, fmt.Sprintf("Age %d  ·  %s", l.Age, lives.OriginName(l.Origin)), 14, x, y, dashBodyColor) // DRAFT
		y += 22
		if l.Job != "" {
			line := fmt.Sprintf("%s  ·  mood %d (%s)", lives.JobName(l.Job), l.Mood, lives.MoodWord(l.Mood)) // DRAFT
			if l.Drafted {
				line += "  ·  drafted" // DRAFT
			}
			mlge_text.Draw(screen, line, 14, x, y, dashBodyColor)
			y += 22
		}
		if ties := lives.TieSummary(l); ties != "" {
			mlge_text.Draw(screen, ties, 13, x, y, color.RGBA{170, 200, 240, 255})
			y += 22
		}
		if names := lives.TraitNames(l); names != "" {
			mlge_text.Draw(screen, names, 13, x, y, color.RGBA{170, 200, 240, 255})
			y += 22
		}
		y += 12
	}

	// Vitals.
	if e.HasComponent(rlcomponents.Health) {
		hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
		mlge_text.Draw(screen, fmt.Sprintf("Health:      %d / %d", hc.Health, hc.MaxHealth), 14, x, y, dashBodyColor)
		y += 22
	}
	// Sickness (stage 3), then wounds (stage 1): each with its kind, severity,
	// cause, day and treatment.
	if sl := sickLines(e); len(sl) > 0 {
		for _, line := range sl {
			mlge_text.Draw(screen, line, 13, x, y, color.RGBA{200, 225, 160, 255})
			y += 20
		}
		y += 6
	}
	if wl := heldWoundLines(e); len(wl) > 0 {
		for _, line := range wl {
			mlge_text.Draw(screen, line, 13, x, y, color.RGBA{240, 190, 170, 255})
			y += 20
		}
		y += 6
	}
	// Old wounds (stage 2): the lasting marks, apart from the wounds held.
	if marks := lives.WoundMarks(components.LifeOf(e)); len(marks) > 0 {
		mlge_text.Draw(screen, "Old wounds: "+strings.Join(marks, ", "), 13, x, y, color.RGBA{200, 170, 160, 255}) // DRAFT
		y += 26
	}
	if had := hadLine(e); had != "" {
		mlge_text.Draw(screen, had, 13, x, y, color.RGBA{200, 170, 160, 255})
		y += 26
	}
	sec := p.sections()
	if sec[gui.SectionNeeds] && e.HasComponent(components.Needs) {
		nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
		mlge_text.Draw(screen, fmt.Sprintf("Hunger:      %d / %d%s", nc.Hunger, nc.MaxHunger, sickness.UnderfedNote(nc)), 14, x, y, dashBodyColor)
		y += 22
		if !gui.NeverTires(nc) {
			mlge_text.Draw(screen, fmt.Sprintf("Exhaustion:  %d / %d", nc.Exhaustion, nc.MaxExhaustion), 14, x, y, dashBodyColor)
			y += 22
		}
	}
	y += 12
	if !sec[gui.SectionStats] {
		return
	}

	// Stats.
	mlge_text.Draw(screen, "Stats", 16, x, y, hdr)
	y += 24
	if e.HasComponent(components.StatProgression) {
		sp := e.GetComponent(components.StatProgression).(*components.StatProgressionComponent)
		mlge_text.Draw(screen, fmt.Sprintf("STR %d      DEX %d      INT %d      CON %d",
			sp.Str.Level, sp.Dex.Level, sp.Int.Level, sp.Con.Level), 14, x, y, dashBodyColor)
		y += 26
	} else {
		mlge_text.Draw(screen, "(no stats)", 13, x, y, dashBodyColor)
		y += 26
	}
	y += 12
	if !sec[gui.SectionEquipment] {
		return
	}

	// Equipment.
	mlge_text.Draw(screen, "Equipment", 16, x, y, hdr)
	y += 24
	shown := 0
	if e.HasComponent(rlcomponents.Inventory) {
		inv := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
		slots := []struct {
			label string
			item  *ecs.Entity
		}{
			{"Right Hand", inv.RightHand},
			{"Left Hand", inv.LeftHand},
			{"Head", inv.Head},
			{"Torso", inv.Torso},
			{"Legs", inv.Legs},
			{"Feet", inv.Feet},
			{"Back", inv.Back},
		}
		for _, s := range slots {
			if s.item == nil {
				continue
			}
			mlge_text.Draw(screen, fmt.Sprintf("%-12s %s", s.label, displayMaterialName(s.item.Blueprint)), 13, x, y, dashBodyColor)
			y += 22
			shown++
		}
	}
	if shown == 0 {
		mlge_text.Draw(screen, "(nothing equipped)", 13, x, y, color.RGBA{150, 170, 195, 255})
	}
}

// colonistName returns a colonist's individual name without the stat suffix
// that entityDisplayName adds for list rows.
func colonistName(e *ecs.Entity) string {
	if e != nil && e.HasComponent(rlcomponents.Description) {
		if dc, ok := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); ok && dc.Name != "" {
			return dc.Name
		}
	}
	return "Colonist"
}

// raceRows is a race run's crew: every body of the player's on every loaded
// world it holds, grouped by the doctrine's crew_group (the type, or the
// type and tier), then a row per frozen world with its bodies by type.
func (p *crewPanel) raceRows() []string {
	c := p.campaign
	key := campaign.PlayerDoctrine(c).Settlement.UI().CrewGroup
	type row struct {
		m            crewMember
		group, label string
	}
	var rows []row
	var frozen []crewMember
	for _, loc := range c.PlayerSites() {
		ms := p.wm.loaded[loc.ID]
		if ms == nil || ms.level == nil {
			pr := loc.Presence(campaign.PlayerFaction)
			frozen = append(frozen, crewMember{site: loc.Name, summary: fmt.Sprintf("%d: %s", pr.Population, countsLine(pr.Units))})
			continue
		}
		for _, e := range settlementWorkers(ms.level, playerSettlementName(loc.ID)) {
			g := crewGroupKey(c, key, e)
			label := entityDisplayName(e) + "  · " + loc.Name
			if g != "" {
				label = g + "  —  " + label
			}
			rows = append(rows, row{crewMember{ent: e, site: loc.Name}, g, label})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].group < rows[j].group })
	var labels []string
	for _, r := range rows {
		p.crew = append(p.crew, r.m)
		labels = append(labels, r.label)
	}
	for _, m := range frozen {
		p.crew = append(p.crew, m)
		labels = append(labels, m.site+"  · "+m.summary)
	}
	return labels
}

// sections is the player's doctrine's unit modal sections, which the crew
// panel's detail follows too (needs, stats, equipment).
func (p *crewPanel) sections() map[string]bool {
	list := playerSettlementOf(p.campaign).UI().UnitModal
	if len(list) == 0 {
		return map[string]bool{gui.SectionNeeds: true, gui.SectionStats: true, gui.SectionEquipment: true}
	}
	m := map[string]bool{}
	for _, k := range list {
		m[k] = true
	}
	return m
}

// crewLifeTag is a person's age and origin for their crew list row
// ("  (34 · Expedition)"), "" for one with no life (a robot).
func crewLifeTag(e *ecs.Entity) string {
	if l := components.LifeOf(e); l != nil {
		if lives.Now != nil {
			if st := lives.StageOf(l, lives.Now()); st != lives.StageAdult {
				return fmt.Sprintf("  (%s, %d days)", st, lives.DaysOld(l, lives.Now())) // DRAFT
			}
		}
		tag := "  (" + lives.Summary(l)
		if l.Job != "" {
			tag += " · " + lives.JobName(l.Job)
		}
		return tag + ")"
	}
	return ""
}

// colonySummary is the crew at a glance (the plan's colony page, folded into
// the crew list): couples, children, feuds and the average mood of the
// people listed. "" when nobody has a life.
func (p *crewPanel) colonySummary() string {
	if lives.Now == nil {
		return ""
	}
	now := lives.Now()
	people, mood, couples, young, feuds := 0, 0, 0, 0, 0
	for _, m := range p.crew {
		l := components.LifeOf(m.ent)
		if l == nil {
			continue
		}
		people++
		mood += l.Mood
		if lives.Partner(l) != "" {
			couples++
		}
		if lives.StageOf(l, now) != lives.StageAdult {
			young++
		}
		for _, t := range l.Ties {
			if lives.TieLevelOf(t.Opinion).ID == lives.TieEnemy {
				feuds++
			}
		}
	}
	if people == 0 {
		return ""
	}
	return fmt.Sprintf("Mood %d on average  ·  %d couples  ·  %d young  ·  %d feuds", mood/people, couples/2, young, feuds/2) // DRAFT
}

// woundSummary is the crew's wounds and the medkits and medicine held on the
// ship and the site in view (wounds stages 1 and 3); "" when nobody is hurt and
// neither is held.
func (p *crewPanel) woundSummary() string {
	var levels []*world.Level
	for _, ms := range []*MainState{p.wm.viewedShip().state(), p.wm.Current()} {
		if ms != nil && ms.level != nil && (len(levels) == 0 || levels[0] != ms.level) {
			levels = append(levels, ms.level)
		}
	}
	return woundSummary(levels, p.people())
}

// people is everyone listed.
func (p *crewPanel) people() []*ecs.Entity {
	var out []*ecs.Entity
	for _, m := range p.crew {
		if m.ent != nil {
			out = append(out, m.ent)
		}
	}
	return out
}

func cfgScreenHeight() int { return config.Global().ScreenHeight }
