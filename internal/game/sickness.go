package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Sickness (wounds_sickness_plan.md, stage 3, piece 2; docs/developer/wounds.md,
// "Sickness"): its news and what a person's page and the crew list say of it. A
// death of it is told where a wound's is (wounds.go, ship_reports.go,
// lore_recorder.go), by WoundsComponent.DiedOf.

// sicknessNews tells the player of one of their people falling sick, getting
// worse, going down with it and getting over it.
func sicknessNews(e *ecs.Entity, n workerai.SicknessNews) {
	if components.LifeOf(e) == nil {
		return // a prisoner: their page says it
	}
	name := colonistName(e)
	say := func(format string, a ...any) { message.PostMessage("Crew", fmt.Sprintf(format, a...)) }
	for _, c := range n.Began {
		s, _ := sickness.Get().Severity(c.Severity)
		stays := ""
		if s != nil && s.Bed && !s.Down {
			stays = ", and is keeping to bed" // DRAFT
		}
		say("%s has %s from %s: %s%s.", name, sickness.Name(c.Kind), c.Cause, wounds.SeverityName(c.Severity), stays) // DRAFT
	}
	for _, c := range n.Worsened {
		say("%s's %s has worsened: it is %s now.", name, sickness.Name(c.Kind), wounds.SeverityName(c.Severity)) // DRAFT
	}
	if n.WentDown {
		say("%s is down.", name) // DRAFT
	}
	for _, c := range n.Over {
		say("%s is over the %s.", name, sickness.Name(c.Kind)) // DRAFT
	}
}

// sickLines is a body's sicknesses for its page: "Down" when it is a sickness
// alone that keeps them down, each sickness with the player's line on it, and
// that they keep to bed. nil with none.
func sickLines(e *ecs.Entity) []string {
	sc, wc := components.SicknessOf(e), components.WoundsOf(e)
	lines := sickness.Lines(sc, wc)
	if len(lines) == 0 {
		return nil
	}
	var out []string
	if sc.Down && (wc == nil || !wc.Down) {
		out = append(out, "Down: cannot work or walk") // DRAFT
		if food := downedFoodLine(e); food != "" {
			out = append(out, food)
		}
	}
	out = append(out, lines...)
	if sickness.WantsBed(sc) && !workerai.IsDown(e) {
		out = append(out, "Too sick to work: keeps to bed until it eases") // DRAFT
	}
	return out
}

// sickPage is sickLines with the player's line on each kind after it, for the
// person's own page, which has the room.
func sickPage(e *ecs.Entity) []string {
	out := sickLines(e)
	if len(out) == 0 {
		return nil
	}
	for _, c := range components.SicknessOf(e).List {
		if k := sickness.Get().Kind(c.Kind); k != nil && k.Line != "" {
			out = append(out, `"`+k.Line+`"`)
		}
	}
	return out
}

// hadLine is the sicknesses a person has got over: "Has had: Blood fever", ""
// for none. DRAFT.
func hadLine(e *ecs.Entity) string {
	names := sickness.HadNames(components.SicknessOf(e))
	if len(names) == 0 {
		return ""
	}
	return "Has had: " + strings.Join(names, ", ") // DRAFT
}
