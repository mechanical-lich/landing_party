package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Wounds and the Medic (wounds_sickness_plan.md, stage 1;
// docs/developer/wounds.md): the news, the person's page, the crew's
// summary.

// setWoundNews points the wound hooks at the message log: every wound shows
// the hurt emote; a grave wound, a wound turned worse and a person back on
// their feet are news for the player's people (those with a life). With no
// campaign there is no news, only the emote.
func setWoundNews(c *campaign.Campaign) {
	wounds.OnWound = func(e *ecs.Entity, w components.Wound) {
		emotes.Set(e, emotes.Cross, 10, 3)
		if c == nil || components.LifeOf(e) == nil {
			return
		}
		if s, _ := wounds.Get().Severity(w.Severity); s != nil && s.Down {
			message.PostMessage("Crew", fmt.Sprintf("%s is gravely wounded (%s, %s) and down.", colonistName(e),
				strings.ToLower(wounds.KindName(w.Kind)), w.Cause)) // DRAFT
		}
	}
	workerai.OnWoundChange = func(e *ecs.Entity, res wounds.StepResult) {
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
	}
}

// woundLines is a body's wounds for its page ("Wounds" and a line each),
// nil when unhurt.
func woundLines(e *ecs.Entity) []string {
	lines := wounds.Lines(components.WoundsOf(e))
	if len(lines) == 0 {
		return nil
	}
	return append([]string{"— Wounds —"}, lines...) // DRAFT
}

// woundTag is a crew row's note of their wounds, after the name: " [down]",
// " [hurt]", with ", treated" once every wound is treated today. "" when
// unhurt.
func woundTag(e *ecs.Entity) string {
	wc := components.WoundsOf(e)
	if wc == nil || len(wc.List) == 0 {
		return ""
	}
	tag := "hurt" // DRAFT
	if wc.Down {
		tag = "down" // DRAFT
	}
	if !wounds.Untreated(wc) {
		tag += ", treated" // DRAFT
	}
	return " [" + tag + "]"
}

// woundSummary is the crew's wounds at a glance for the crew list: who is
// hurt, down and treated today, and the medkits held (stores and bags) on
// the levels given. "" when nobody is hurt and no medkit is held.
func woundSummary(levels []*world.Level, people []*ecs.Entity) string {
	hurt, down, treated := 0, 0, 0
	for _, e := range people {
		wc := components.WoundsOf(e)
		if wc == nil || len(wc.List) == 0 {
			continue
		}
		hurt++
		if wc.Down {
			down++
		}
		if !wounds.Untreated(wc) {
			treated++
		}
	}
	kits := 0
	for _, lv := range levels {
		kits += medkitsOn(lv)
	}
	if hurt == 0 && kits == 0 {
		return ""
	}
	return fmt.Sprintf("Hurt %d  ·  down %d  ·  treated today %d  ·  medkits %d", hurt, down, treated, kits) // DRAFT
}

// medkitsOn counts the medkits on a level: in containers and in bags.
func medkitsOn(level *world.Level) int {
	if level == nil {
		return 0
	}
	kit := wounds.Get().Medkit
	if kit == "" {
		return 0
	}
	n := 0
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
				for _, it := range sc.Items {
					if it != nil && it.Blueprint == kit {
						n++
					}
				}
			}
			if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok && !e.HasComponent(components.Storage) {
				for _, it := range inv.Bag {
					if it != nil && it.Blueprint == kit {
						n++
					}
				}
			}
		}
	}
	return n
}
