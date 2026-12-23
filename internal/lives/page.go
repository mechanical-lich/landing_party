package lives

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
)

// Section is one titled part of a person's Life page. Stage 0 has Who,
// Traits and Past; later stages append Mood (stage 1), Ties (stage 2) and
// Family (stage 4) as further sections, so every place that shows the page
// (the unit modal's life section, the entity inspector for a pod or a
// grave, the crew list) picks them up.
type Section struct {
	Title string
	Lines []string
}

// Page is the Life page of the person named name with life l: Who, Day
// (stage 1: job and hours, when they have a job), Mood (stage 1), Traits,
// Past.
func Page(name string, l *components.LifeComponent) []Section {
	if l == nil {
		return nil
	}
	d := Get()
	who := Section{Title: "Who"}  // DRAFT
	if l.Born == 0 || l.Age > 0 { // the young have their own line below
		who.Lines = append(who.Lines, fmt.Sprintf("Age: %d", l.Age)) // DRAFT
	}
	if o := d.Origin(l.Origin); o != nil {
		who.Lines = append(who.Lines, "Origin: "+o.Name) // DRAFT
		if o.Description != "" {
			who.Lines = append(who.Lines, o.Description)
		}
	} else if l.Origin != "" {
		who.Lines = append(who.Lines, "Origin: "+l.Origin) // DRAFT
	}
	if Now != nil {
		if line := YoungLine(l, Now()); line != "" {
			who.Lines = append(who.Lines, line)
		}
	}
	page := []Section{who}
	if len(l.Kin) > 0 {
		page = append(page, familySection(l))
	}
	if day := daySection(name, l); len(day.Lines) > 0 {
		page = append(page, day)
	}
	if Now != nil && l.Job != "" && len(d.Mood.Reasons) > 0 {
		page = append(page, moodSection(l))
	}
	if len(l.Ties) > 0 {
		page = append(page, tiesSection(l))
	}
	if len(l.Traits) > 0 {
		tr := Section{Title: "Traits"} // DRAFT
		for _, id := range l.Traits {
			if t := d.Trait(id); t != nil {
				tr.Lines = append(tr.Lines, t.Name+": "+t.Description)
			} else {
				tr.Lines = append(tr.Lines, id)
			}
		}
		page = append(page, tr)
	}
	if len(l.Past) > 0 {
		page = append(page, Section{Title: "Past", Lines: append([]string(nil), l.Past...)}) // DRAFT
	}
	return page
}

// Lines flattens a page into text lines, each section under a
// "— Title —" header (the inspector's style), a blank line between.
func Lines(page []Section) []string {
	var out []string
	for i, s := range page {
		if i > 0 {
			out = append(out, "")
		}
		out = append(out, "— "+s.Title+" —")
		out = append(out, s.Lines...)
	}
	return out
}

// Summary is the crew list's short form: "34 · Expedition".
func Summary(l *components.LifeComponent) string {
	if l == nil {
		return ""
	}
	return fmt.Sprintf("%d · %s", l.Age, OriginShort(l.Origin))
}

// TraitNames is l's traits by name, comma separated.
func TraitNames(l *components.LifeComponent) string {
	if l == nil {
		return ""
	}
	d := Get()
	var names []string
	for _, id := range l.Traits {
		if t := d.Trait(id); t != nil {
			names = append(names, t.Name)
		} else {
			names = append(names, id)
		}
	}
	return strings.Join(names, ", ")
}

// daySection is a person's job and hours (stage 1).
func daySection(name string, l *components.LifeComponent) Section {
	sec := Section{Title: "Day"} // DRAFT
	switch l.Chrono {
	case -1:
		sec.Lines = append(sec.Lines, "An early riser.") // DRAFT
	case 1:
		sec.Lines = append(sec.Lines, "A night owl.") // DRAFT
	}
	j := Get().Job(l.Job)
	if j == nil {
		return sec
	}
	who := "their own choice" // DRAFT
	if l.JobSetBy != "" {
		who = "set by you" // DRAFT
	}
	sec.Lines = append(sec.Lines, fmt.Sprintf("Job: %s (%s)", j.Name, who)) // DRAFT
	if s, ok := ShiftOf(name, l); ok {
		bed := Bedtime(s)
		sec.Lines = append(sec.Lines, fmt.Sprintf("Works %02d:00 to %02d:00, free until %02d:00, then sleeps.", s.Start, s.End, bed)) // DRAFT
	}
	if Now != nil && l.Withdrawn > Now() {
		sec.Lines = append(sec.Lines, "Keeping to themselves for now.") // DRAFT
	}
	if l.Drafted {
		sec.Lines = append(sec.Lines, "Drafted: the day is set aside.") // DRAFT
	} else if c := Get().Job(l.Called); c != nil {
		sec.Lines = append(sec.Lines, "Now: called to work as "+c.Name+".") // DRAFT
	} else if Now != nil {
		sec.Lines = append(sec.Lines, "Now: "+PhaseAt(name, l, HourNow()).String()) // DRAFT
	}
	return sec
}

// moodSection is a person's mood and its reasons (stage 1).
func moodSection(l *components.LifeComponent) Section {
	sec := Section{Title: "Mood"}                                                         // DRAFT
	sec.Lines = append(sec.Lines, fmt.Sprintf("Mood: %d (%s)", l.Mood, MoodWord(l.Mood))) // DRAFT
	d := Get()
	for _, id := range l.Traits {
		if t := d.Trait(id); t != nil && t.Effect.Kind == EffectMood && t.Effect.Target == moodTraitBaseKey && t.Effect.Add != 0 {
			sec.Lines = append(sec.Lines, fmt.Sprintf("%+d %s", t.Effect.Add, t.Name))
		}
	}
	for _, m := range l.Moods {
		label := m.Label
		if label == "" {
			label = MoodLabel(m.ID)
		}
		sec.Lines = append(sec.Lines, fmt.Sprintf("%+d %s", m.Value, label))
	}
	return sec
}

// MoodWord is a mood in a word.
func MoodWord(mood int) string {
	switch {
	case mood < 20:
		return "miserable" // DRAFT
	case mood < 40:
		return "unhappy" // DRAFT
	case mood < 60:
		return "content" // DRAFT
	case mood < 80:
		return "happy" // DRAFT
	}
	return "elated" // DRAFT
}

// tiesSection is a person's ties, strongest first (stage 2).
func tiesSection(l *components.LifeComponent) Section {
	sec := Section{Title: "Ties"} // DRAFT
	for _, t := range TiesByStrength(l) {
		line := fmt.Sprintf("%s: %s (%d)", t.Name, TieLevelOf(t.Opinion).Name, t.Opinion)
		if TieLevelOf(t.Opinion).ID == TieEnemy {
			line += ", feuding" // DRAFT
		}
		sec.Lines = append(sec.Lines, line)
	}
	return sec
}

// familySection is a person's kin (stage 4): partner, children, parents,
// siblings.
func familySection(l *components.LifeComponent) Section {
	sec := Section{Title: "Family"} // DRAFT
	for _, rel := range []string{RelPartner, RelChild, RelParent, RelSibling} {
		for _, k := range l.Kin {
			if k.Rel != rel {
				continue
			}
			line := fmt.Sprintf("%s: %s", RelName(k.Rel), k.Name)
			if k.Dead {
				line += " (died)" // DRAFT
			}
			sec.Lines = append(sec.Lines, line)
		}
	}
	return sec
}

// TieSummary is the crew list's line of ties: the closest friend and the
// worst foe ("" when neither).
func TieSummary(l *components.LifeComponent) string {
	var friend, foe *components.Tie
	for i := range l.Ties {
		t := &l.Ties[i]
		lv := TieLevelOf(t.Opinion).ID
		if IsFriend(lv) && (friend == nil || t.Opinion > friend.Opinion) {
			friend = t
		}
		if IsFoe(lv) && (foe == nil || t.Opinion < foe.Opinion) {
			foe = t
		}
	}
	var parts []string
	if friend != nil {
		parts = append(parts, TieLevelOf(friend.Opinion).Name+" of "+friend.Name) // DRAFT
	}
	if foe != nil {
		parts = append(parts, TieLevelOf(foe.Opinion).Name+" of "+foe.Name) // DRAFT
	}
	return strings.Join(parts, "  ·  ")
}
