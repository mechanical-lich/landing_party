package lives

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/components"
)

// Stage 4 of colonist lives: families (docs/developer/lives.md).

// FamilyRules is data/lives.json's family block.
type FamilyRules struct {
	PairDays         int      `json:"pair_days"`
	Childhood        Range    `json:"childhood"`
	BirthGapDays     int      `json:"birth_gap_days"`
	BirthChance      int      `json:"birth_chance"`
	KinGrief         KinGrief `json:"kin_grief"`
	TeenWork         float64  `json:"teen_work"`
	AdultAge         int      `json:"adult_age"`
	MindReach        int      `json:"mind_reach"`
	ChildHungerTicks int      `json:"child_hunger_ticks"`
	Crib             string   `json:"crib"`
	ToyChest         string   `json:"toy_chest"`
	Baby             string   `json:"baby"`
	Child            string   `json:"child"`
}

// KinGrief is a partner's, child's or parent's death: the mood, how long,
// and how long they stop working.
type KinGrief struct {
	Value     int `json:"value"`
	Ticks     int `json:"ticks"`
	Withdrawn int `json:"withdrawn"`
}

// Kin relations.
const (
	RelPartner = "partner"
	RelParent  = "parent"
	RelChild   = "child"
	RelSibling = "sibling"
)

// Mood reasons of stage 4.
const (
	MoodPartnerNear = "partner_near"
	MoodWorried     = "worried"
	MoodKinGrief    = "kin_grief"
)

// Life stages.
const (
	StageAdult = ""
	StageBaby  = "baby"
	StageChild = "child"
	StageTeen  = "teen"
)

// StageOf is a person's stage now: adult (born grown, or past their
// childhood), else baby, child or teen by even thirds of it.
func StageOf(l *components.LifeComponent, now int) string {
	if l.Born == 0 || l.Childhood <= 0 {
		return StageAdult
	}
	days := DaysOld(l, now)
	switch {
	case days >= l.Childhood:
		return StageAdult
	case days*3 < l.Childhood:
		return StageBaby
	case days*3 < 2*l.Childhood:
		return StageChild
	}
	return StageTeen
}

// bornEpoch offsets Life.Born so a birth before the campaign's tick 0 (a
// script ageing a child) still reads as born, and 0 stays "arrived grown".
const bornEpoch = 1_000_000_000

// BornAt is the Life.Born of someone born at star tick now.
func BornAt(now int) int { return now + bornEpoch }

// DaysOld is a child's age in days.
func DaysOld(l *components.LifeComponent, now int) int {
	if l.Born == 0 {
		return 0
	}
	return max(0, (now+bornEpoch-l.Born)/TicksPerDay)
}

// Young reports a baby or child (minded, not working).
func Young(stage string) bool { return stage == StageBaby || stage == StageChild }

// KinOf is l's kin entry for id, or nil.
func KinOf(l *components.LifeComponent, id string) *components.Family {
	for i := range l.Kin {
		if l.Kin[i].ID == id {
			return &l.Kin[i]
		}
	}
	return nil
}

// AddKin records that id (name) is rel to l, replacing any entry for id.
func AddKin(l *components.LifeComponent, id, name, rel string) {
	if k := KinOf(l, id); k != nil {
		k.Name, k.Rel = name, rel
		return
	}
	l.Kin = append(l.Kin, components.Family{ID: id, Name: name, Rel: rel})
}

// Partner is l's living partner's id ("" none).
func Partner(l *components.LifeComponent) string {
	for _, k := range l.Kin {
		if k.Rel == RelPartner && !k.Dead {
			return k.ID
		}
	}
	return ""
}

// Related reports any kin tie between l and id.
func Related(l *components.LifeComponent, id string) bool { return KinOf(l, id) != nil }

// RollChildhood is a child's childhood in days, from a number (a hash).
func RollChildhood(n uint32) int {
	r := Get().Family.Childhood
	if r.Max <= r.Min {
		return max(1, r.Min)
	}
	return r.Min + int(n%uint32(r.Max-r.Min+1))
}

// Inherit is a child's traits: one from each parent where it can (by n, a
// hash), never two that exclude each other, then a third from either
// parent if they have more; at least the default count's worth from the
// data when the parents have too few.
func Inherit(a, b *components.LifeComponent, n uint32) []string {
	d := Get()
	var out []string
	ok := func(id string) bool {
		t := d.Trait(id)
		if t == nil || t.Group == GroupMarked { // a mark is not inherited
			return false
		}
		for _, have := range out {
			if have == id {
				return false
			}
			o := d.Trait(have)
			for _, x := range t.Excludes {
				if x == have {
					return false
				}
			}
			for _, x := range o.Excludes {
				if x == id {
					return false
				}
			}
		}
		return true
	}
	take := func(from []string, k uint32) {
		if len(from) == 0 {
			return
		}
		for i := range from {
			id := from[(int(k)+i)%len(from)]
			if ok(id) {
				out = append(out, id)
				return
			}
		}
	}
	take(a.Traits, n)
	take(b.Traits, n>>8)
	if n>>16%2 == 1 {
		take(append(append([]string(nil), a.Traits...), b.Traits...), n>>3)
	}
	for i := 0; len(out) < d.TraitsPerPerson.Min && i < len(d.Traits); i++ {
		if id := d.Traits[(int(n)+i)%len(d.Traits)].ID; ok(id) {
			out = append(out, id)
		}
	}
	return out
}

// RelName is a relation as words, for the Family section.
func RelName(rel string) string {
	switch rel {
	case RelPartner:
		return "partner" // DRAFT
	case RelParent:
		return "parent" // DRAFT
	case RelChild:
		return "child" // DRAFT
	case RelSibling:
		return "sibling" // DRAFT
	}
	return rel
}

// YoungLine is a child's line on the Life page: "A child, 12 days old,
// grown at 50."
func YoungLine(l *components.LifeComponent, now int) string {
	stage := StageOf(l, now)
	if stage == StageAdult {
		return ""
	}
	return fmt.Sprintf("A %s, %d days old, grown at %d.", stage, DaysOld(l, now), l.Childhood) // DRAFT
}
