package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Farming, stage 1 (docs/brainstorm/farming_plan.md, docs/developer/
// farming.md): the algae vat, the Farmer, the food line.

// farmEvery is how often (ticks) a level's vats are brought up to date:
// their growth counted, their look set, a Farmer's work queued. Growth is
// by the clock, so the cadence changes only how soon the look and the
// queue catch up.
const farmEvery = 10

// farmJob is the job that tends the vats.
const farmJob = "farmer"

func init() {
	workerai.OnAte = func(level *world.Level, _ *ecs.Entity, amount int) {
		if lives.Now != nil {
			level.Food.NoteEaten(lives.Now()/lives.TicksPerDay, amount)
		}
	}
}

// stepFarms brings the level's vats up to date (from both the live and the
// background step, so a vat grows the same anywhere).
func (s *MainState) stepFarms() {
	if s.level == nil || lives.Now == nil || s.tick%farmEvery != 0 {
		return
	}
	f := lives.Get().Farm
	if f.Vat == "" {
		return
	}
	now := lives.Now()
	day := now / lives.TicksPerDay
	s.level.Food.Roll(day)
	for _, vat := range workerai.Vats(s.level) {
		v := components.VatOf(vat)
		if grew := lives.VatGrow(v, now); grew > 0 {
			s.level.Food.NoteGrown(day, float64(grew)*float64(f.Yield)/float64(f.GrowTicks()))
		}
		setVatLook(vat)
		if s.MainSettlement != nil {
			workerai.QueueVatWork(s.MainSettlement, vat, now)
		}
	}
}

// setVatLook draws a vat empty, growing or ripe.
func setVatLook(vat *ecs.Entity) {
	v := components.VatOf(vat)
	if v == nil || !vat.HasComponent(components.Appearance) {
		return
	}
	at, ok := lives.Get().Farm.Looks[lives.VatLook(v)]
	if !ok {
		return
	}
	ac := vat.GetComponent(components.Appearance).(*components.AppearanceComponent)
	ac.SpriteX, ac.SpriteY = at[0], at[1]
}

// seedVat places the starting hull's algae vat (decision 7: every human
// ship starts with one).
func seedVat(lvl *world.Level, h *ship.Hull) {
	f := lives.Get().Farm
	if f.Vat == "" {
		return
	}
	at := h.VatSpot()
	e, err := factory.Create(f.Vat, at[0], at[1], at[2])
	if err != nil {
		log.Printf("[farm] vat: %v", err)
		return
	}
	lvl.AddEntity(e)
}

// farmersOn counts the people of the level holding the Farmer job.
func farmersOn(level *world.Level) int {
	n := 0
	for _, e := range level.Entities {
		if l := components.LifeOf(e); l != nil && l.Job == farmJob && !e.HasComponent(rlcomponents.Dead) && e.HasComponent(components.Worker) {
			n++
		}
	}
	return n
}

// peopleAwakeOn counts the living people on the level.
func peopleAwakeOn(level *world.Level) int {
	n := 0
	for _, e := range level.Entities {
		if components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			n++
		}
	}
	return n
}

// foodLine is the level's food line for the dashboard (DRAFT): food grown
// against food eaten on the last whole day (today so far before one has
// passed), in meals, and why the vats are not growing when they are not.
// "" for a level with no vats and nobody eating.
func foodLine(where string, level *world.Level) string {
	if level == nil {
		return ""
	}
	vats := workerai.Vats(level)
	f := lives.Get().Farm
	worth := max(1, f.MealWorth)
	led := level.Food
	grown, eaten, when := led.Grown, led.Eaten, "today so far"
	if led.HasPrev {
		grown, eaten, when = led.PrevGrown, led.PrevEaten, "yesterday"
	}
	if len(vats) == 0 && eaten == 0 && grown == 0 {
		return ""
	}
	line := fmt.Sprintf("%s food %s: %.1f meals grown, %.1f eaten", where, when, grown, float64(eaten)/float64(worth)) // DRAFT
	if why := vatTrouble(level, vats); why != "" {
		line += " (" + why + ")"
	}
	return line
}

// vatTrouble is the plain reason a level's vats are not growing (DRAFT),
// "" when they are or there are none.
func vatTrouble(level *world.Level, vats []*ecs.Entity) string {
	if len(vats) == 0 || lives.Now == nil {
		return ""
	}
	now := lives.Now()
	ripe, idle := 0, 0
	for _, vat := range vats {
		v := components.VatOf(vat)
		switch {
		case lives.VatRipe(v):
			ripe++
		case !lives.VatTended(v, now):
			idle++
		}
	}
	if ripe+idle == 0 {
		return ""
	}
	var why []string
	if farmersOn(level) == 0 {
		why = append(why, vatPlural(len(vats), "vat has", "vats have")+" no Farmer")
	} else {
		if ripe > 0 {
			why = append(why, vatPlural(ripe, "vat waits", "vats wait")+" to be harvested")
		}
		if idle > 0 {
			why = append(why, vatPlural(idle, "vat waits", "vats wait")+" to be tended")
		}
	}
	return strings.Join(why, ", ")
}

// vatPlural is "a vat has" for one and "3 vats have" for more.
func vatPlural(n int, one, many string) string {
	if n == 1 {
		return "a " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// dashFoodLine is the dashboard's food line: the ship's, then the current
// site's when it has one.
func (wm *WorldManager) dashFoodLine() string {
	var parts []string
	if wm.shipLevel != nil && wm.shipLevel.level != nil {
		if l := foodLine("Ship", wm.shipLevel.level); l != "" {
			parts = append(parts, l)
		}
	}
	if cur := wm.Current(); cur != nil && cur.level != nil && cur != wm.shipLevel {
		if l := foodLine("Site", cur.level); l != "" {
			parts = append(parts, l)
		}
	}
	return strings.Join(parts, "      ")
}

// vatLines is the entity inspector's Vat section (DRAFT): how far it has
// grown, whether it is growing, and what it waits for.
func vatLines(level *world.Level, e *ecs.Entity) []string {
	v := components.VatOf(e)
	if v == nil {
		return nil
	}
	now := 0
	if lives.Now != nil {
		now = lives.Now()
	}
	f := lives.Get().Farm
	out := []string{fmt.Sprintf("Grown: %d%% (ripe in %d days of tending, %d %s a harvest)", lives.VatPercent(v), f.GrowDays, f.Yield, f.Crop)}
	switch {
	case lives.VatRipe(v):
		out = append(out, "Ripe: waiting for a Farmer to harvest it.")
	case lives.VatTended(v, now):
		out = append(out, "Tended: growing.")
	default:
		out = append(out, "Untended: not growing until a Farmer tends it.")
	}
	if level != nil {
		if n := farmersOn(level); n == 0 {
			out = append(out, "Nobody here is a Farmer.")
		} else {
			out = append(out, fmt.Sprintf("Farmers here: %d", n))
		}
	}
	return out
}
