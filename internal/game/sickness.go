package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Sickness (wounds_sickness_plan.md, stage 3, pieces 2 and 4; docs/developer/wounds.md,
// "Sickness"): its news and what a person's page and the crew list say of it. A
// death of it is told where a wound's is (wounds.go, ship_reports.go,
// lore_recorder.go), by WoundsComponent.DiedOf.

// sicknessNews tells the player of one of their people falling sick, getting
// worse, going down with it and getting over it.
func sicknessNews(camp *campaign.Campaign, e *ecs.Entity, n workerai.SicknessNews) {
	name := colonistName(e)
	say := func(format string, a ...any) { message.PostMessage("Crew", fmt.Sprintf(format, a...)) }
	told := caughtNews(camp, e, n, say)
	if components.LifeOf(e) == nil {
		return // a prisoner: their page says it
	}
	for _, c := range n.Began {
		if told[c.Kind] {
			continue
		}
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
	if n.Mark != "" {
		noteSickMark(camp, e, n.Marks[0], n.Mark)
	}
}

// caughtNews tells of a sickness caught: from a world's air (its first case
// there goes into the Legends, and names it on the Star Map), from someone
// near, or from a burst. It returns the kinds told of. Of a prisoner it tells
// only a world's first case.
func caughtNews(camp *campaign.Campaign, e *ecs.Entity, n workerai.SicknessNews, say func(string, ...any)) map[string]bool {
	told := map[string]bool{}
	name := colonistName(e)
	for _, c := range n.Caught {
		told[c.Kind] = true
		sick := sickness.Name(c.Kind)
		loc := (*campaign.Location)(nil)
		if camp != nil && c.By == components.CaughtFromAir {
			loc = camp.Locations[c.Site]
		}
		switch {
		case loc != nil && camp.NoteAirSickness(loc, name, c.Kind):
			say("%s has %s, the first on %s.", name, sick, loc.Name) // DRAFT
		case components.LifeOf(e) == nil:
		case c.By == components.CaughtFromAir:
			say("%s has %s from the air of %s.", name, sick, c.Cause) // DRAFT
		case c.By == components.CaughtFromPerson:
			say("%s has %s, caught %s.", name, sick, c.Cause) // DRAFT
		default:
			say("%s has %s from %s.", name, sick, c.Cause) // DRAFT
		}
	}
	return told
}

// noteSickMark tells of the lasting mark a sickness left: news, a line of their
// Past and an entry in the Legends, as a wound's (noteMark).
func noteSickMark(camp *campaign.Campaign, e *ecs.Entity, c components.Sick, mark string) {
	if t := lives.Get().Trait(mark); t != nil {
		mark = strings.ToLower(t.Name)
	}
	name, sick := colonistName(e), sickness.Name(c.Kind)
	message.PostMessage("Crew", fmt.Sprintf("%s's %s has left its mark: %s.", name, sick, mark)) // DRAFT
	if camp == nil {
		return
	}
	if l := components.LifeOf(e); l != nil {
		l.Past = append(l.Past, fmt.Sprintf("%s: %s left its mark: %s.", history.FormatDate(camp.StarDate), sick, mark)) // DRAFT
	}
	camp.RecordLive("marked_by_wound", nil, map[string]string{"colonist": name, "wound": sick, "mark": mark})
}

// setSickAir marks the level of a location just loaded with the sickness in
// its air, if it has one.
func (wm *WorldManager) setSickAir(id string, ms *MainState) {
	if wm.Campaign == nil || ms == nil || ms.level == nil {
		return
	}
	ms.level.Sick = nil
	loc := wm.Campaign.Locations[id]
	if kind := wm.Campaign.AirSickness(loc); kind != "" {
		ms.level.Sick = &world.SickAir{Kind: kind, Site: loc.ID, Place: loc.Name}
	}
}

// airLine is the Star Map's line on a sick world, "" for any other. It does
// not name the sickness until someone has had it from there.
func airLine(c *campaign.Campaign, loc *campaign.Location) string {
	kind := c.AirSickness(loc)
	switch {
	case kind == "":
		return ""
	case c.AirSicknessKnown(loc):
		return "Air: carries " + sickness.Name(kind) + ". Enviro gear advised." // DRAFT
	}
	return "Air: carries a sickness. Enviro gear advised." // DRAFT
}

// airWarning is what is said of someone beamed down to a sick world who could
// fall sick there as they are, "" for anyone else.
func airWarning(level *world.Level, e *ecs.Entity) string {
	if !workerai.AirRisk(level, e) {
		return ""
	}
	return "Down without the full enviro outfit: the air here carries a sickness." // DRAFT
}

// catchingWarning is what is said of beaming up someone whose sickness passes
// on, "" for anyone else.
func catchingWarning(e *ecs.Entity) string {
	kinds := sickness.Passing(components.SicknessOf(e))
	if len(kinds) == 0 {
		return ""
	}
	return fmt.Sprintf("%s has %s. It passes to people nearby.", colonistName(e), sickness.Name(kinds[0])) // DRAFT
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
