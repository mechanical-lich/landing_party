package lives

import (
	"math"
	"math/rand"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Roll draws one person from rng: a name, a look, an age, origin (the
// weighted roll among the origins when origin is ""), traits and past. The
// same rng state gives the same person.
func Roll(rng *rand.Rand, origin string) components.Person {
	return RollWith(rng, RollOptions{Origin: origin})
}

// RollOptions is what shapes a roll beyond the seed: the origin ("" rolls
// it by weight), the crew's leaning (nil: none), the line templates that
// replace the origin's own for the first line of the past (the mission's;
// nil: the origin's), and extra fill pools for the templates ({vessel}).
type RollOptions struct {
	Origin string
	Lean   *Lean
	Past   []string
	Fills  map[string][]string
}

// RollWith is Roll shaped by o (expedition_setup_plan.md, stage 1). With no
// lean, past or fills it draws exactly as Roll always has.
func RollWith(rng *rand.Rand, o RollOptions) components.Person {
	d := Get()
	origin := o.Origin
	p := components.Person{Name: lore.RandomNameSeeded(rng, "colonist")}
	look := components.EquipmentAppearanceComponent{Layers: true,
		Build: components.Random, Body: components.Random, Hair: components.Random}
	look.RollLook(rng.Intn)
	if look.Build != components.Random {
		p.Build, p.Body, p.Hair = look.Build, look.Body, look.Hair
	}
	if origin == "" {
		origin = d.rollOrigin(rng)
	}
	p.Life.Origin = origin
	if d.Age.Max >= d.Age.Min && d.Age.Min > 0 {
		p.Life.Age = d.Age.Min + rng.Intn(d.Age.Max-d.Age.Min+1)
	}
	p.Life.Traits = d.rollTraits(rng, o.Lean)
	p.StatBonus = d.rollStatBonus(rng, o.Lean)
	p.Life.Past = d.rollPast(rng, origin, o.Past, o.Fills)
	p.Life.Chrono = RollChrono(p.Name, p.Life.Age) // no draw: the rng stays as stage 0 left it
	RecomputeMood(&p.Life, 0)
	return p
}

// rollOrigin picks an origin by weight (this expedition when none weighs).
func (d *Data) rollOrigin(rng *rand.Rand) string {
	total := 0
	for _, o := range d.Origins {
		total += max(o.Weight, 0)
	}
	if total == 0 {
		return OriginExpedition
	}
	n := rng.Intn(total)
	for _, o := range d.Origins {
		if n -= max(o.Weight, 0); n < 0 {
			return o.ID
		}
	}
	return OriginExpedition
}

// rollTraits picks one work trait, one others trait, then more from either
// up to a count rolled in traits_per_person, never two that exclude each
// other.
func (d *Data) rollTraits(rng *rand.Rand, lean *Lean) []string {
	var picked []string
	clash := func(t Trait) bool {
		for _, id := range picked {
			if id == t.ID {
				return true
			}
			for _, x := range t.Excludes {
				if x == id {
					return true
				}
			}
			o := d.Trait(id)
			if o == nil {
				continue
			}
			for _, x := range o.Excludes {
				if x == t.ID {
					return true
				}
			}
		}
		return false
	}
	pick := func(group string) {
		var pool []Trait
		for _, t := range d.Traits {
			if !Lasting(t.Group) && (group == "" || t.Group == group) && !clash(t) {
				pool = append(pool, t)
			}
		}
		if len(pool) > 0 {
			weights := make([]int, len(pool))
			for i, t := range pool {
				weights[i] = d.traitWeight(lean, t.ID)
			}
			picked = append(picked, pool[weightedIndex(rng, weights)].ID)
		}
	}
	if len(d.Traits) == 0 {
		return nil
	}
	pick(GroupWork)
	pick(GroupOthers)
	n := d.TraitsPerPerson.Min
	if d.TraitsPerPerson.Max > n {
		n += rng.Intn(d.TraitsPerPerson.Max - n + 1)
	}
	for len(picked) < n {
		before := len(picked)
		pick("")
		if len(picked) == before {
			break
		}
	}
	return picked
}

// rollPast is one line from the origin's templates (or own, when given:
// the mission's), then one or two from the shared ones (never the same
// twice), each filled from the pools and extra.
func (d *Data) rollPast(rng *rand.Rand, origin string, own []string, extra map[string][]string) []string {
	var lines []string
	first := own
	if len(first) == 0 {
		if o := d.Origin(origin); o != nil {
			first = o.Past
		}
	}
	if len(first) > 0 {
		lines = append(lines, d.fill(rng, first[rng.Intn(len(first))], extra))
	}
	if len(d.Past) > 0 {
		order := rng.Perm(len(d.Past))
		n := 1 + rng.Intn(2)
		for i := 0; i < n && i < len(order); i++ {
			lines = append(lines, d.fill(rng, d.Past[order[i]], extra))
		}
	}
	return lines
}

// fill replaces each {key} in t, left to right, with a pick from the
// key's pool; an unknown key stays as written so a typo shows.
func (d *Data) fill(rng *rand.Rand, t string, extra map[string][]string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(t, '{')
		if i < 0 {
			b.WriteString(t)
			return b.String()
		}
		j := strings.IndexByte(t[i:], '}')
		if j < 0 {
			b.WriteString(t)
			return b.String()
		}
		key := t[i+1 : i+j]
		b.WriteString(t[:i])
		pool := extra[key]
		if len(pool) == 0 {
			pool = d.Fills[key]
		}
		if len(pool) > 0 {
			b.WriteString(pool[rng.Intn(len(pool))])
		} else {
			b.WriteString(t[i : i+j+1])
		}
		t = t[i+j+1:]
	}
}

// Apply makes e (a fresh colonist) the person p: their name, look and life,
// and their traits' effects. Call it once, after the worker component is
// final (spawnCrewMember replaces it).
func Apply(e *ecs.Entity, p components.Person) {
	if e.HasComponent(rlcomponents.Description) && p.Name != "" {
		e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = p.Name
	}
	if e.HasComponent(components.EquipmentAppearance) && p.Build != "" {
		ea := e.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)
		ea.Build, ea.Body, ea.Hair = p.Build, p.Body, p.Hair
	}
	if len(p.StatBonus) > 0 && e.HasComponent(rlcomponents.Stats) {
		sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		sc.Str += p.StatBonus["Str"]
		sc.Dex += p.StatBonus["Dex"]
		sc.Int += p.StatBonus["Int"]
		sc.Con += p.StatBonus["Con"]
	}
	life := p.Life
	life.Traits = append([]string(nil), p.Life.Traits...)
	life.Past = append([]string(nil), p.Life.Past...)
	life.Moods = append([]components.MoodReason(nil), p.Life.Moods...)
	if life.Mood == 0 && len(life.Moods) == 0 {
		RecomputeMood(&life, 0) // a person rolled before moods
	}
	e.AddComponent(&life)
	ApplyTraits(e)
}

// PersonOf is e as a Person (for a grave marker).
func PersonOf(e *ecs.Entity) components.Person {
	var p components.Person
	if e.HasComponent(rlcomponents.Description) {
		p.Name = e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
	}
	if e.HasComponent(components.EquipmentAppearance) {
		ea := e.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent)
		p.Build, p.Body, p.Hair = ea.Build, ea.Body, ea.Hair
	}
	if l := components.LifeOf(e); l != nil {
		p.Life = *l
		p.Life.Traits = append([]string(nil), l.Traits...)
		p.Life.Past = append([]string(nil), l.Past...)
		p.Life.Moods = append([]components.MoodReason(nil), l.Moods...)
	}
	return p
}

// Mark gives e the mark id (a marked trait, ftl_travel_plan.md stage 3):
// added to their traits and its effect applied now. False when they have
// it already or it is no trait.
func Mark(e *ecs.Entity, id string) bool {
	l := components.LifeOf(e)
	t := Get().Trait(id)
	if l == nil || t == nil || HasTrait(l, id) {
		return false
	}
	l.Traits = append(l.Traits, id)
	applyEffect(e, t.Effect)
	return true
}

// WalkMult is how fast l's traits let them walk (a limp), 1 for most.
func WalkMult(l *components.LifeComponent) float64 {
	if l == nil || len(l.Traits) == 0 {
		return 1
	}
	m := 1.0
	for _, id := range l.Traits {
		if t := Get().Trait(id); t != nil && t.Effect.Kind == EffectWalk && t.Effect.Mult > 0 {
			m *= t.Effect.Mult
		}
	}
	return m
}

// WoundMarks is the names of l's lasting marks of old wounds (group
// wound), in the order gained.
func WoundMarks(l *components.LifeComponent) []string {
	if l == nil {
		return nil
	}
	var out []string
	for _, id := range l.Traits {
		if t := Get().Trait(id); t != nil && t.Group == GroupWound {
			out = append(out, t.Name)
		}
	}
	return out
}

// HasTrait reports whether l has the trait id.
func HasTrait(l *components.LifeComponent, id string) bool {
	if l == nil {
		return false
	}
	for _, x := range l.Traits {
		if x == id {
			return true
		}
	}
	return false
}

// Behaves reports whether l holds a trait with the behaviour target.
func Behaves(l *components.LifeComponent, target string) bool {
	if l == nil {
		return false
	}
	for _, id := range l.Traits {
		if t := Get().Trait(id); t != nil && t.Effect.Kind == EffectBehaviour && t.Effect.Target == target {
			return true
		}
	}
	return false
}

// Marks is every marked trait, in data order.
func (d *Data) Marks() []Trait {
	var out []Trait
	for _, t := range d.Traits {
		if t.Group == GroupMarked {
			out = append(out, t)
		}
	}
	return out
}

// ApplyTraits applies the stat, need and work effects of e's traits to e.
// The tie and mood effects wait for stages 2 and 1.
func ApplyTraits(e *ecs.Entity) {
	l := components.LifeOf(e)
	if l == nil {
		return
	}
	d := Get()
	for _, id := range l.Traits {
		t := d.Trait(id)
		if t == nil {
			continue
		}
		applyEffect(e, t.Effect)
	}
}

func applyEffect(e *ecs.Entity, ef Effect) {
	switch ef.Kind {
	case EffectStat:
		if ef.Target == "MaxHealth" {
			if e.HasComponent(rlcomponents.Health) {
				hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
				hc.MaxHealth += ef.Add
				hc.Health = max(1, hc.Health+ef.Add)
			}
			return
		}
		if !e.HasComponent(rlcomponents.Stats) {
			return
		}
		sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
		switch ef.Target {
		case "Str":
			sc.Str += ef.Add
		case "Dex":
			sc.Dex += ef.Add
		case "Int":
			sc.Int += ef.Add
		case "Con":
			sc.Con += ef.Add
		}
	case EffectNeed:
		if !e.HasComponent(components.Needs) {
			return
		}
		nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
		switch ef.Target {
		case "hunger_rate":
			rate := nc.HungerRate
			if rate <= 0 {
				rate = 10 // TickHunger's default
			}
			nc.HungerRate = max(1, int(math.Round(float64(rate)*ef.Mult)))
		case "max_exhaustion":
			if nc.MaxExhaustion > 0 {
				nc.MaxExhaustion = max(1, int(math.Round(float64(nc.MaxExhaustion)*ef.Mult)))
			}
		}
	case EffectWork:
		if !e.HasComponent(components.Worker) {
			return
		}
		wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
		mul := func(f *float64) {
			if *f <= 0 {
				*f = 1
			}
			*f *= ef.Mult
		}
		switch ef.Target {
		case "all":
			mul(&wc.WorkMult)
		case "mine":
			mul(&wc.MineMult)
		case "dig":
			mul(&wc.DigMult)
		case "farm":
			mul(&wc.FarmMult)
		}
	}
}
