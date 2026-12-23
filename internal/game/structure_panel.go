package game

import (
	"fmt"
	"math"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/event"
	"github.com/mechanical-lich/mlge/message"
)

// Structure panels (phase F; docs/developer/factions.md, "The interface
// block"): a doctrine's interface.panels maps a structure blueprint to a
// panel of rows, each a row kind over a value source or an action from the
// registries below. The Resin Spire and the Signal Core are two data entries
// over this one implementation.

// panelRowKinds is every panel row kind: readiness (a source's status
// lines), target_list (a source's selectable sites), action (a button that
// runs an action on the selected target), text (the row's label).
// material_select is one toggle per print material, the one the structure's
// prints are made of on (the autonz' fabricator).
var panelRowKinds = map[string]bool{"readiness": true, "target_list": true, "action": true, "text": true, "group_toggles": true, "world_toggle": true, "material_select": true}

// panelSources is every value source a row may read: kind → the sources it
// accepts.
var panelSources = map[string]map[string]bool{
	"readiness":   {"launcher": true, "signal": true},
	"target_list": {"launch_targets": true, "signal_targets": true},
}

// panelActions is every action an action row may run.
// open_station opens the structure's crafting modal (the fabricator's
// prints, by the material chosen).
var panelActions = map[string]bool{"launch_at": true, "transmit_to": true, "load_launcher": true, "open_station": true}

// validateWorldPanel checks the world's panel: a panel's rows, none of
// them an action on the structure it stands for (it stands for none).
func validateWorldPanel(p *campaign.InterfacePanel) error {
	if err := validatePanel(p); err != nil {
		return err
	}
	for i, r := range p.Rows {
		if r.Kind == "action" && (r.Action == "load_launcher" || r.Action == "open_station") || r.Kind == "material_select" {
			return fmt.Errorf("row %d: %q needs a structure", i, r.Action)
		}
	}
	return nil
}

// validatePanel checks one panel's rows against the registries.
func validatePanel(p *campaign.InterfacePanel) error {
	if p == nil {
		return fmt.Errorf("empty")
	}
	for i, r := range p.Rows {
		if !panelRowKinds[r.Kind] {
			return fmt.Errorf("row %d: unknown kind %q", i, r.Kind)
		}
		if srcs, ok := panelSources[r.Kind]; ok && !srcs[r.Source] {
			return fmt.Errorf("row %d: unknown %s source %q", i, r.Kind, r.Source)
		}
		if r.Kind == "action" && !panelActions[r.Action] {
			return fmt.Errorf("row %d: unknown action %q", i, r.Action)
		}
	}
	return nil
}

// panelFor is the player's doctrine's panel for ent's blueprint, nil for
// none.
func (s *MainState) panelFor(ent *ecs.Entity) *campaign.InterfacePanel {
	if ent == nil {
		return nil
	}
	return s.doctrineSettlement().UI().Panels[ent.Blueprint]
}

// playerPresenceHere is the player's presence on this level's location (a
// race run), nil for none.
func (s *MainState) playerPresenceHere() *campaign.FactionPresence {
	if s.campaign == nil {
		return nil
	}
	if loc := s.campaign.Locations[s.locationID]; loc != nil {
		return loc.Presence(campaign.PlayerFaction)
	}
	return nil
}

// openStructurePanel opens ent's panel, its rows resolved from their
// sources (the registry above).
func (s *MainState) openStructurePanel(ent *ecs.Entity) {
	p := s.panelFor(ent)
	if p == nil || s.guiManager == nil {
		return
	}
	s.panelStructure, s.panelWorld, s.panelGuns = ent, false, false
	s.guiManager.OpenStructurePanel(s.panelView(p))
}

// openWorldPanel opens the world's own panel (interface.world_panel: the
// take_over order), on a world the player gives orders on.
func (s *MainState) openWorldPanel() {
	p := s.doctrineSettlement().UI().WorldPanel
	if p == nil || s.guiManager == nil {
		return
	}
	if !s.ordersHere() || s.playerPresenceHere() == nil {
		message.PostMessage("Orders", "Nothing of yours to run here.") // DRAFT
		return
	}
	s.panelStructure, s.panelWorld, s.panelGuns = nil, true, false
	s.guiManager.OpenStructurePanel(s.panelView(p))
}

// refreshStructurePanel redraws the open panel (after an action or a
// toggle).
func (s *MainState) refreshStructurePanel() {
	if s.guiManager == nil || !s.guiManager.StructurePanelVisible() {
		return
	}
	switch {
	case s.panelGuns:
		s.refreshGunPanel() // gun_panel.go
	case s.panelWorld:
		s.openWorldPanel()
	case s.panelStructure != nil:
		s.openStructurePanel(s.panelStructure)
	}
}

// panelView resolves p's rows.
func (s *MainState) panelView(p *campaign.InterfacePanel) gui.PanelView {
	v := gui.PanelView{Title: p.Title}
	pr := s.playerPresenceHere()
	for _, r := range p.Rows {
		row := gui.PanelRowView{Kind: r.Kind, Label: r.Label, Action: r.Action}
		switch r.Kind {
		case "readiness":
			row.Lines = s.readinessLines(r.Source, pr)
		case "target_list":
			row.Targets = s.panelTargets(r.Source, pr)
		case "world_toggle":
			// One switch for every group: the player runs this world.
			all := pr != nil && len(s.doctrineSettlement().UI().Groups) > 0
			for _, g := range s.doctrineSettlement().UI().Groups {
				all = all && pr.Manual(g.ID)
			}
			row.Toggles = []gui.PanelToggle{{ID: worldToggle, Label: r.Label, On: all}}
		case "material_select":
			row.Toggles = s.materialToggles(s.panelStructure)
		case "group_toggles":
			for _, g := range s.doctrineSettlement().UI().Groups {
				row.Toggles = append(row.Toggles, gui.PanelToggle{ID: g.ID, Label: g.Label, On: pr != nil && pr.Manual(g.ID)})
			}
		}
		v.Rows = append(v.Rows, row)
	}
	return v
}

// spreadStatus is the player's presence here's launcher or signal status.
func (s *MainState) spreadStatus(source string, pr *campaign.FactionPresence) (campaign.SpreadStatus, bool) {
	if pr == nil || s.campaign == nil || s.wm == nil {
		return campaign.SpreadStatus{}, false
	}
	loc := s.campaign.Locations[s.locationID]
	switch source {
	case "launcher", "launch_targets":
		return s.campaign.LaunchStatus(loc, pr, s.wm.IsLoaded), true
	case "signal", "signal_targets":
		return s.campaign.SignalStatus(loc, pr, s.wm.IsLoaded), true
	}
	return campaign.SpreadStatus{}, false
}

// readinessLines are a launcher's or signal's status lines (DRAFT words,
// the same for every doctrine: the source is the mechanic, not the race).
func (s *MainState) readinessLines(source string, pr *campaign.FactionPresence) []string {
	st, ok := s.spreadStatus(source, pr)
	if !ok {
		return []string{"Nothing of yours here."} // DRAFT
	}
	yes := func(b bool) string {
		if b {
			return "yes"
		}
		return "not yet"
	}
	lines := []string{
		fmt.Sprintf("Numbers: %d / %d", st.Pop, st.Threshold),                     // DRAFT
		"Grown enough: " + yes(st.StageOK),                                        // DRAFT
		"Structure standing: " + yes(!st.StructureLost),                           // DRAFT
		fmt.Sprintf("Range: %.0f, %d worlds in reach", st.Range, len(st.Targets)), // DRAFT
	}
	if st.CooldownLeft > 0 {
		lines = append(lines, fmt.Sprintf("Recovering: %d days", st.CooldownLeft)) // DRAFT
	} else {
		lines = append(lines, "Recovered") // DRAFT
	}
	if pr.LaunchTarget != "" {
		lines = append(lines, "Aimed at "+s.locName(pr.LaunchTarget)) // DRAFT
	} else {
		lines = append(lines, "Aim: none (it will not fire until you aim it)") // DRAFT
	}
	return lines
}

// panelTargets are the sites a launcher or signal could found on now.
func (s *MainState) panelTargets(source string, pr *campaign.FactionPresence) []gui.PanelTarget {
	st, ok := s.spreadStatus(source, pr)
	if !ok || s.campaign == nil {
		return nil
	}
	loc := s.campaign.Locations[s.locationID]
	var out []gui.PanelTarget
	for _, t := range st.Targets {
		label := fmt.Sprintf("%s  (%.0f)", t.Name, math.Hypot(t.X-loc.X, t.Y-loc.Y))
		if pr.LaunchTarget == t.ID {
			label += "  · aimed" // DRAFT
		}
		out = append(out, gui.PanelTarget{ID: t.ID, Label: label})
	}
	return out
}

func (s *MainState) locName(id string) string {
	if s.campaign != nil {
		if l := s.campaign.Locations[id]; l != nil {
			return l.Name
		}
	}
	return id
}

// panelAction runs an action row's action.
func (s *MainState) panelAction(action, target string) {
	if s.gunPanelAction(action) {
		return
	}
	pr := s.playerPresenceHere()
	if pr == nil || !s.ordersHere() {
		return
	}
	switch action {
	case "launch_at", "transmit_to":
		if target == "" {
			message.PostMessage("Orders", "Choose a world first.") // DRAFT
			return
		}
		pr.LaunchTarget = target
		message.PostMessage("Orders", "Aimed at "+s.locName(target)+".") // DRAFT
	case "open_station":
		if st := s.panelStructure; st != nil && st.HasComponent(components.CraftingStation) {
			s.guiManager.CloseStructurePanel()
			event.GetQueuedInstance().QueueEvent(gui.StationClickedEvent{Station: st})
		}
		return
	case "load_launcher":
		// Loading is the launch rung's walk by hand: it takes the launch over.
		pr.SetManual(campaign.GroupLaunch, true)
		n := s.loadLauncher(s.panelStructure)
		message.PostMessage("Orders", fmt.Sprintf("%d sent to load it.", n)) // DRAFT
	}
	s.refreshStructurePanel()
}

// panelToggle takes a rung group over on the player's presence here, or
// gives it back.
func (s *MainState) panelToggle(group string, on bool) {
	pr := s.playerPresenceHere()
	if pr == nil || !s.ordersHere() {
		return
	}
	if m, ok := strings.CutPrefix(group, materialToggle); ok {
		if on {
			setStationMaterial(s.panelStructure, m) // "" is As available
		}
		s.refreshStructurePanel()
		return
	}
	if group == worldToggle {
		for _, g := range s.doctrineSettlement().UI().Groups {
			pr.SetManual(g.ID, on)
		}
		s.refreshStructurePanel()
		return
	}
	pr.SetManual(group, on)
	s.refreshStructurePanel()
}

// directorSkip is the rung groups the player took over on p. The launch
// rung (the walk to the Spire or Core) runs only toward the player's aim
// anyway (campaign.LaunchReady); taken over, the player loads it by hand.
func directorSkip(p *campaign.FactionPresence) map[string]bool {
	if p == nil || len(p.TakenOver) == 0 {
		return nil
	}
	m := map[string]bool{}
	for _, g := range p.TakenOver {
		m[g] = true
	}
	return m
}

// worldToggle is the world_toggle row's id: every group at once.
const worldToggle = "*"

// materialToggle prefixes a material_select toggle's id ("material_flesh").
const materialToggle = "material_"

// materialToggles are the material_select row's toggles for station: one per
// print material of the player's doctrine, on for the station's.
func (s *MainState) materialToggles(station *ecs.Entity) []gui.PanelToggle {
	d := campaign.PlayerDoctrine(s.campaign)
	if d == nil || d.Materials == nil {
		return nil
	}
	cur := stationMaterial(station)
	var out []gui.PanelToggle
	if d.Settlement != nil && d.Settlement.Director != nil && d.Settlement.Director.PrintMaterials != nil {
		// As available: the director's rule, the default ("").
		out = append(out, gui.PanelToggle{ID: materialToggle, Label: "As available", On: cur == ""}) // DRAFT
	} else if cur == "" {
		cur = d.BaseMaterial()
	}
	for _, m := range d.Materials.Kinds {
		out = append(out, gui.PanelToggle{ID: materialToggle + m.ID, Label: materialName(d, m.ID), On: m.ID == cur})
	}
	return out
}

// stationMaterial is a crafting station's chosen print material ("" none).
func stationMaterial(station *ecs.Entity) string {
	if station == nil || !station.HasComponent(components.CraftingStation) {
		return ""
	}
	return station.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).Material
}

// setStationMaterial chooses what station's prints are made of.
func setStationMaterial(station *ecs.Entity, material string) {
	if station == nil || !station.HasComponent(components.CraftingStation) {
		return
	}
	station.GetComponent(components.CraftingStation).(*components.CraftingStationComponent).Material = material
}

// printVariants is recipes with each print of a doctrine with materials
// replaced by its variant made of the station's material, or with none
// chosen (As available) the director's rule over stock: one entry a type,
// costed by what the station prints from.
func printVariants(recipes []crafting.Recipe, station *ecs.Entity, stock map[string]int) []crafting.Recipe {
	mat := stationMaterial(station)
	out := make([]crafting.Recipe, 0, len(recipes))
	for _, r := range recipes {
		if d := campaign.MaterialDoctrineOfRecipe(r.Key); d != nil {
			key := d.PrintVariant(r.Key, mat)
			if mat == "" {
				key = d.AvailablePrint(r.Key, stock)
			}
			if v, ok := crafting.GetRecipe(key); ok {
				r = v
			}
		}
		out = append(out, r)
	}
	return out
}
