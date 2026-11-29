package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// The playable hive's maturing (docs/brainstorm/hive_rework_plan.md, j):
// the unit modal's mature section lists the unit's edges with their costs
// (a locked one says what it needs) and, for a Mother Plant, its spawn
// line; choosing an edge turns the cursor into a pod placement, and the
// click orders the pod there. The cancel order on a pod gives the unit back.

// matureAction is the unit modal's action ID for maturing into typ.
func matureAction(typ string) string { return "mature:" + typ }

// unitExtras is the mature section's lines and actions for the player's
// unit e (nil, nil for a doctrine that does not mature, or a body not of
// the player's settlement here). DRAFT words.
func (s *MainState) unitExtras(e *ecs.Entity) ([]string, []gui.UnitAction) {
	d := campaign.PlayerDoctrine(s.campaign)
	k := components.KinOf(e)
	if d == nil || d.Settlement == nil || k == nil || k.Type == "" || s.MainSettlement == nil ||
		!components.IsColonyWorker(e, s.MainSettlement.Name) {
		return nil, nil
	}
	name := s.MainSettlement.Name
	var lines []string
	var acts []gui.UnitAction
	if sp := d.Settlement.Spawn; sp != nil && sp.From == k.Type {
		if p := s.playerPresenceHere(); p != nil {
			loc := s.campaign.Locations[s.locationID]
			b, cap, nodes, state := hiveSpawnState(s.level, d, p, s.MainSettlement, crewCap(s.campaign, loc, d, p))
			lines = append(lines, fmt.Sprintf("Plants %d / %d  ·  nodes %d  ·  %s", b, cap, nodes, state)) // DRAFT
		}
	}
	if d.Settlement.Pod == nil || workerai.IsRooted(e) {
		return lines, acts
	}
	techs := settlementKnows(d, name)
	for _, into := range d.MatureEdges(k.Type) {
		t := d.Types[into]
		label := t.Name
		if label == "" {
			label = into
		}
		if d.CanMature(k.Type, into, techs, typeCount(s.level, name, into)) {
			acts = append(acts, gui.UnitAction{ID: matureAction(into),
				Label: fmt.Sprintf("Mature into %s (%d biomass)", label, t.MatureCost), Enabled: true}) // DRAFT
			continue
		}
		need := t.Unlock
		if r, ok := research.GetTech(t.Unlock); ok && r.Name != "" {
			need = r.Name
		}
		acts = append(acts, gui.UnitAction{ID: matureAction(into), Label: fmt.Sprintf("%s: needs %s", label, need)}) // DRAFT
	}
	return lines, acts
}

// onUnitAction handles a mature-section button: a mature choice arms the
// pod placement for the unit.
func (s *MainState) onUnitAction(e *ecs.Entity, id string) {
	if s.onJobAction(e, id) {
		return
	}
	into, ok := strings.CutPrefix(id, "mature:")
	if !ok || e == nil {
		return
	}
	s.matureUnit, s.matureInto = e, into
	s.CursorMode = gui.CursorModeMature
	message.PostMessage("Orders", "Click lichen where the pod should grow.") // DRAFT
}

// matureAt orders the armed unit into a pod at (x, y, z); the cursor goes
// back to the default either way, and a refusal says why.
func (s *MainState) matureAt(x, y, z int) {
	unit, into := s.matureUnit, s.matureInto
	s.matureUnit, s.matureInto = nil, ""
	s.CursorMode = gui.CursorModeDefault
	if unit == nil {
		return
	}
	if why := canMatureHere(s.level, unit, into, x, y, z); why != "" {
		message.PostMessage("Orders", "It cannot mature there: "+why+".") // DRAFT
		return
	}
	orderMature(s.level, unit, into, x, y, z)
}

// cancelPodAt cancels the player's pod at (x, y, z), if one stands there:
// its unit comes back as it went in. Reports whether it did.
func (s *MainState) cancelPodAt(x, y, z int) bool {
	if s.MainSettlement == nil {
		return false
	}
	for _, e := range hivePods(s.level, s.MainSettlement.Name) {
		if pc, ok := entityPos(e); ok && pc.GetX() == x && pc.GetY() == y && pc.GetZ() == z {
			return cancelPod(s.level, e) != nil
		}
	}
	return false
}
