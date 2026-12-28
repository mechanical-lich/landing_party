package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Wounds and the Medic (wounds_sickness_plan.md, stages 1 and 2;
// docs/developer/wounds.md): the news, the Legends, the person's page, the
// crew's summary.

// setWoundNews points the wound hooks at the message log: every wound shows
// the hurt emote; a grave wound, a wound turned worse and a person back on
// their feet are news for the player's people (those with a life). With no
// campaign there is no news, only the emote.
func setWoundNews(c *campaign.Campaign) {
	wounds.OnWound = func(e *ecs.Entity, w components.Wound) {
		emotes.Set(e, emotes.Hurt, 10, 3)
		if c == nil || components.LifeOf(e) == nil {
			return
		}
		if s, _ := wounds.Get().Severity(w.Severity); s != nil && s.Down {
			message.PostMessage("Crew", fmt.Sprintf("%s is gravely wounded (%s, %s) and down.", colonistName(e),
				strings.ToLower(wounds.KindName(w.Kind)), w.Cause)) // DRAFT
		}
	}
	workerai.OnSickness = nil
	if c != nil {
		workerai.OnSickness = func(e *ecs.Entity, n workerai.SicknessNews) { sicknessNews(c, e, n) }
	}
	workerai.OnWoundChange = func(e *ecs.Entity, res wounds.StepResult) {
		if len(res.Infected) > 0 {
			emotes.Set(e, emotes.Infected, 10, 3)
		}
		if c == nil || components.LifeOf(e) == nil {
			return
		}
		for _, w := range res.Worsened {
			message.PostMessage("Crew", fmt.Sprintf("%s's %s has worsened untreated: it is %s now.", colonistName(e),
				strings.ToLower(wounds.KindName(w.Kind)), wounds.SeverityName(w.Severity))) // DRAFT
		}
		if res.WentDown {
			message.PostMessage("Crew", fmt.Sprintf("%s is down.", colonistName(e))) // DRAFT
		}
		if res.Up {
			message.PostMessage("Crew", fmt.Sprintf("%s is back on their feet.", colonistName(e))) // DRAFT
		}
		// Stage 2: infection, marks, a death.
		for _, w := range res.Infected {
			message.PostMessage("Crew", fmt.Sprintf("%s's %s has turned: it is infected.", colonistName(e),
				strings.ToLower(wounds.KindName(w.Kind)))) // DRAFT
		}
		for _, w := range res.Cleared {
			if !res.Died {
				message.PostMessage("Crew", fmt.Sprintf("The infection in %s's %s has cleared.", colonistName(e),
					strings.ToLower(wounds.KindName(w.Kind)))) // DRAFT
			}
		}
		for _, m := range res.Marks {
			noteMark(c, e, m)
		}
		if res.Died && (woundDeathAboard == nil || !woundDeathAboard(e)) { // aboard a ship, its report says it (ship_reports.go)
			message.PostMessage("Crew", fmt.Sprintf("%s has died of %s.", colonistName(e),
				components.WoundsOf(e).DiedOf)) // DRAFT
		}
	}
}

// noteMark tells of a lasting mark a healed wound left: news, a line of
// their Past and an entry in the Legends.
func noteMark(c *campaign.Campaign, e *ecs.Entity, m wounds.Marked) {
	name := colonistName(e)
	mark := m.ID
	if t := lives.Get().Trait(m.ID); t != nil {
		mark = strings.ToLower(t.Name)
	}
	wound := woundStory(m.Wound)
	message.PostMessage("Crew", fmt.Sprintf("%s's %s has healed, and left its mark: %s.", name, wound, mark)) // DRAFT
	if l := components.LifeOf(e); l != nil {
		l.Past = append(l.Past, fmt.Sprintf("%s: a %s healed and left its mark: %s.", history.FormatDate(c.StarDate), wound, mark)) // DRAFT
	}
	c.RecordLive("marked_by_wound", nil, map[string]string{"colonist": name, "wound": wound, "mark": mark})
}

// woundStory is a wound as a story names it: "cut from a stalker". DRAFT.
func woundStory(w components.Wound) string {
	s := strings.ToLower(wounds.KindName(w.Kind))
	if w.Cause != "" {
		s += " from " + w.Cause
	}
	return s
}

// woundLines is a body's sicknesses and its wounds for its page ("Sickness",
// "Wounds", and a line each), then, apart, its old wounds ("Old wounds" and a line each). nil with
// none of them.
func woundLines(e *ecs.Entity) []string {
	var out []string
	if lines := sickPage(e); len(lines) > 0 {
		out = append(append(out, "— Sickness —"), lines...) // DRAFT
	}
	if lines := heldWoundLines(e); len(lines) > 0 {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(append(out, "— Wounds —"), lines...) // DRAFT
	}
	if old := oldWoundLines(e); len(old) > 0 {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(append(out, "— Old wounds —"), old...) // DRAFT
	}
	return out
}

// heldWoundLines is the wounds a body holds, a line each, and under "Down"
// where their next meal stands while they cannot fetch it (stage 3, piece 1).
func heldWoundLines(e *ecs.Entity) []string {
	wc := components.WoundsOf(e)
	lines := wounds.Lines(wc)
	food := downedFoodLine(e)
	if len(lines) == 0 || food == "" || !wc.Down {
		return lines
	}
	return append([]string{lines[0], food}, lines[1:]...)
}

// downedFoodLine is who is bringing someone who is down their food, or why
// nobody is; "" for anyone else, and while they want none. DRAFT.
func downedFoodLine(e *ecs.Entity) string {
	wc := components.WoundsOf(e)
	if wc == nil || !workerai.IsDown(e) {
		return ""
	}
	switch wc.Food {
	case workerai.FoodComing:
		return "Food: " + wc.FoodBy + " is bringing some" // DRAFT
	case workerai.FoodFed:
		return "Food: fed by " + wc.FoodBy // DRAFT
	case workerai.FoodOwn:
		return "Food: has some with them" // DRAFT
	case workerai.FoodWait:
		return "Food: waiting for someone to bring some" // DRAFT
	case workerai.FoodNone:
		return "Food: none to bring" // DRAFT
	case workerai.FoodNobody:
		return "Food: nobody to bring any" // DRAFT
	case workerai.FoodNoWay:
		return "Food: nobody can get any to them" // DRAFT
	}
	return ""
}

// downedUnfed tells the player that one of their people who is down will
// starve, with no food on the way, and why. Aboard a ship it is the ship's
// report too, and stops a fast forward.
func (wm *WorldManager) downedUnfed(level *world.Level, e *ecs.Entity, why string) {
	if components.LifeOf(e) == nil {
		return // a rival's
	}
	reason := "nobody can get food to them"
	switch why {
	case workerai.FoodNone:
		reason = "there is no food to bring them"
	case workerai.FoodNobody:
		reason = "there is nobody to bring them food"
	}
	wm.reportOn(level, "Alert", fmt.Sprintf("%s is down%s and will starve: %s.", colonistName(e),
		wm.aboardWord(wm.shipOfLevel(level)), reason), true) // DRAFT
}

// oldWoundLines is the lasting marks old wounds left a person (stage 2),
// apart from the wounds they hold now: "Limp: An old wound slows their
// walk.", and the sicknesses they have got over. nil with none.
func oldWoundLines(e *ecs.Entity) []string {
	l := components.LifeOf(e)
	if l == nil {
		return nil
	}
	var out []string
	for _, id := range l.Traits {
		if t := lives.Get().Trait(id); t != nil && t.Group == lives.GroupWound {
			out = append(out, t.Name+": "+t.Description)
		}
	}
	if had := hadLine(e); had != "" {
		out = append(out, had) // stage 3
	}
	return out
}

// woundTag is a crew row's note of their wounds and sickness, after the name:
// " [down]", " [hurt]", " [sick]", " [down, sick]", with ", infected", ", treated" once every wound is treated
// today; and " [old wound]" for a lasting mark (stage 2). "" with neither.
func woundTag(e *ecs.Entity) string {
	old := ""
	if len(lives.WoundMarks(components.LifeOf(e))) > 0 {
		old = " [old wound]" // DRAFT
	}
	wc, sc := components.WoundsOf(e), components.SicknessOf(e)
	hurt, sick := workerai.Hurt(e), workerai.Sick(e)
	if !hurt && !sick {
		return old
	}
	var tags []string
	switch {
	case workerai.IsDown(e):
		tags = append(tags, "down") // DRAFT
	case hurt:
		tags = append(tags, "hurt") // DRAFT
	}
	if sick {
		tags = append(tags, "sick") // DRAFT: Blood fever is the infection, said once
	}
	if wounds.Infected(wc) && !sickness.HasByWound(sc) {
		tags = append(tags, "infected") // DRAFT
	}
	if !wounds.Untreated(wc) && !sickness.Untreated(sc) {
		tags = append(tags, "treated") // DRAFT
	}
	return " [" + strings.Join(tags, ", ") + "]" + old
}

// underfedTag is a crew row's note of long hunger, " [underfed]", "" for
// anyone else. The person's page says how bad.
func underfedTag(e *ecs.Entity) string {
	if nc, ok := e.GetComponent(components.Needs).(*components.NeedsComponent); ok && sickness.UnderfedStep(nc) != nil {
		return " [underfed]" // DRAFT
	}
	return ""
}

// woundSummary is the crew's wounds at a glance for the crew list: who is
// hurt, sick, down and treated today, and the medkits and medicine held (stores
// and bags) on the levels given. "" when nobody is hurt and neither is held.
func woundSummary(levels []*world.Level, people []*ecs.Entity) string {
	hurt, sick, down, treated, infected := 0, 0, 0, 0, 0
	for _, e := range people {
		wc := components.WoundsOf(e)
		isHurt, isSick := workerai.Hurt(e), workerai.Sick(e)
		if !isHurt && !isSick {
			continue
		}
		if isHurt {
			hurt++
		}
		if isSick {
			sick++
		}
		if workerai.IsDown(e) {
			down++
		}
		if wounds.Infected(wc) {
			infected++
		}
		if !wounds.Untreated(wc) && !sickness.Untreated(components.SicknessOf(e)) {
			treated++
		}
	}
	kits, medicine := 0, 0
	for _, lv := range levels {
		kits += heldOn(lv, wounds.Get().Medkit)
		medicine += heldOn(lv, sickness.Get().Medicine)
	}
	if hurt == 0 && sick == 0 && kits == 0 && medicine == 0 {
		return ""
	}
	sum := fmt.Sprintf("Hurt %d  ·  down %d", hurt, down) // DRAFT
	if sick > 0 {
		sum += fmt.Sprintf("  ·  sick %d", sick) // DRAFT
	}
	if infected > 0 {
		sum += fmt.Sprintf("  ·  infected %d", infected) // DRAFT
	}
	return sum + fmt.Sprintf("  ·  treated today %d  ·  medkits %d  ·  medicine %d", treated, kits, medicine) // DRAFT
}

// heldOn counts an item that does not stack (a medkit, a medicine) on a level:
// in containers and in bags.
func heldOn(level *world.Level, item string) int {
	if level == nil || item == "" {
		return 0
	}
	n := 0
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
				for _, it := range sc.Items {
					if it != nil && it.Blueprint == item {
						n++
					}
				}
			}
			if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && !e.HasComponent(components.Storage) {
				for _, it := range inv.Bag {
					if it != nil && it.Blueprint == item {
						n++
					}
				}
			}
		}
	}
	return n
}
