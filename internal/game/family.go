package game

import (
	"fmt"
	"hash/fnv"
	"log"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Colonist lives, stage 4: families (docs/developer/lives.md). Pairing,
// births, growing up, minding and feeding the young, on every level that
// steps (live or background); a frozen world stands still.

// stepFamily: every 10 ticks the young move and are minded; once a star
// date the level's pairs, couples and children are weighed.
func (s *MainState) stepFamily() {
	if !lives.Active() || s.level == nil {
		return
	}
	now := lives.Now()
	if s.tick%10 == 0 {
		s.tendYoung(now)
	}
	if day := now/lives.TicksPerDay + 1; day != s.familyDay {
		s.familyDay = day
		s.pairUp(now)
		s.births(now)
		s.growUp(now)
	}
}

// people is the level's living people (any age).
func (s *MainState) people() []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range s.level.Entities {
		if components.LifeOf(e) != nil && !e.HasComponent(rlcomponents.Dead) {
			out = append(out, e)
		}
	}
	return out
}

// pairUp: two adults on the level who both see the other as close friends,
// neither partnered, not kin, become partners after pair_days of it.
func (s *MainState) pairUp(now int) {
	f := lives.Get().Family
	byID := map[string]*ecs.Entity{}
	ps := s.people()
	for _, e := range ps {
		byID[components.EnsureStableID(e)] = e
	}
	for _, a := range ps {
		al := components.LifeOf(a)
		aID := components.EnsureStableID(a)
		if lives.StageOf(al, now) != lives.StageAdult || lives.Partner(al) != "" {
			continue
		}
		for i := range al.Ties {
			t := &al.Ties[i]
			b := byID[t.ID]
			if b == nil || t.ID <= aID { // each pair once, from its lower id
				continue
			}
			bl := components.LifeOf(b)
			tb := lives.TieOf(bl, aID)
			close := tb != nil && lives.TieLevelOf(t.Opinion).ID == lives.TieCloseFriend &&
				lives.TieLevelOf(tb.Opinion).ID == lives.TieCloseFriend
			if !close || lives.StageOf(bl, now) != lives.StageAdult || lives.Partner(bl) != "" || lives.Related(al, t.ID) {
				t.CloseSince = 0
				continue
			}
			if t.CloseSince == 0 {
				t.CloseSince = now + 1
				continue
			}
			if now-(t.CloseSince-1) < f.PairDays*lives.TicksPerDay {
				continue
			}
			an, bn := colonistName(a), colonistName(b)
			lives.AddKin(al, t.ID, bn, lives.RelPartner)
			lives.AddKin(bl, aID, an, lives.RelPartner)
			emotes.Set(a, emotes.Hearts, 10, 2)
			emotes.Set(b, emotes.Hearts, 10, 2)
			message.PostMessage("Crew", fmt.Sprintf("%s and %s are partners now.", an, bn)) // DRAFT
			if s.campaign != nil {
				s.campaign.RecordLive("partnered", s.location(), s.placeVars(map[string]string{"a": an, "b": bn}))
			}
			break
		}
	}
}

// births: a couple on the level may have a child at dawn when the colony is
// fed and housed and a crib is free (the stage 4 design).
func (s *MainState) births(now int) {
	f := lives.Get().Family
	ps := s.people()
	byID := map[string]*ecs.Entity{}
	for _, e := range ps {
		byID[components.EnsureStableID(e)] = e
	}
	for _, a := range ps {
		al := components.LifeOf(a)
		aID := components.EnsureStableID(a)
		pID := lives.Partner(al)
		b := byID[pID]
		if b == nil || pID <= aID || lives.StageOf(al, now) != lives.StageAdult {
			continue
		}
		bl := components.LifeOf(b)
		last := max(al.LastChild, bl.LastChild)
		if last > 0 && now-(last-1) < f.BirthGapDays*lives.TicksPerDay {
			continue
		}
		sname := personSettlement(a)
		crib := s.freeCrib()
		if crib == nil || !s.fedAndHoused(sname) {
			continue
		}
		if int(familyHash(colonistName(a), colonistName(b), now/lives.TicksPerDay)%100) >= f.BirthChance {
			continue
		}
		s.bear(a, al, b, bl, crib, sname, now)
	}
}

func familyHash(a, b string, day int) uint32 {
	h := fnv.New32a()
	h.Write([]byte(a))
	h.Write([]byte{0})
	h.Write([]byte(b))
	h.Write([]byte(fmt.Sprint(day)))
	return h.Sum32()
}

func personSettlement(e *ecs.Entity) string {
	if sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
		return sc.Name
	}
	return ""
}

// freeCrib is a crib on the level no baby lies at (nil none).
func (s *MainState) freeCrib() *ecs.Entity {
	cb := lives.Get().Family.Crib
	for _, list := range [][]*ecs.Entity{s.level.StaticEntities, s.level.Entities} {
		for _, c := range list {
			if c.Blueprint != cb {
				continue
			}
			pc, ok := entityPos(c)
			if !ok {
				continue
			}
			taken := false
			var at []*ecs.Entity
			s.level.GetEntitiesAt(pc.GetX(), pc.GetY(), pc.GetZ(), &at)
			for _, o := range at {
				if o.Blueprint == lives.Get().Family.Baby {
					taken = true
				}
			}
			if !taken {
				return c
			}
		}
	}
	return nil
}

// fedAndHoused: the settlement's stored food items are at least its people,
// and its beds at least its adults.
func (s *MainState) fedAndHoused(sname string) bool {
	people, adults, food, beds := 0, 0, 0, 0
	now := lives.Now()
	for _, list := range [][]*ecs.Entity{s.level.Entities, s.level.StaticEntities} {
		for _, e := range list {
			if l := components.LifeOf(e); l != nil && personSettlement(e) == sname {
				people++
				if lives.StageOf(l, now) == lives.StageAdult {
					adults++
				}
			}
			if e.HasComponent(components.Bed) {
				beds++
			}
			if e.HasComponent(components.Storage) {
				sc := e.GetComponent(components.Storage).(*components.StorageComponent)
				if sc.OwnedBy == sname {
					for _, it := range sc.Items {
						if it != nil && it.HasComponent(rlcomponents.Food) {
							food++
						}
					}
				}
			}
		}
	}
	return food >= people && beds >= adults
}

// bear puts a baby of a and b on the crib: a name, a look from its parents,
// traits from each, a childhood, kin both ways, a Legends line.
func (s *MainState) bear(a *ecs.Entity, al *components.LifeComponent, b *ecs.Entity, bl *components.LifeComponent, crib *ecs.Entity, sname string, now int) {
	f := lives.Get().Family
	pc, _ := entityPos(crib)
	baby, err := factory.Create(f.Baby, pc.GetX(), pc.GetY(), pc.GetZ())
	if err != nil {
		log.Printf("[lives] baby: %v", err)
		return
	}
	aID, bID := components.EnsureStableID(a), components.EnsureStableID(b)
	// From the parents' names, not their stable ids (random): a seed plays
	// the same family.
	h := familyHash(colonistName(a), colonistName(b), now/lives.TicksPerDay)
	rng := rand.New(rand.NewSource(int64(h)))
	name := lore.RandomNameSeeded(rng, "colonist")
	used := map[string]bool{}
	for _, e := range s.people() {
		used[colonistName(e)] = true
	}
	for i := 0; i < 20 && used[name]; i++ { // not a name already among them
		name = lore.RandomNameSeeded(rng, "colonist")
	}
	baby.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = name
	body, hair := lookOf(a).Body, lookOf(b).Hair
	l := &components.LifeComponent{
		Origin:    lives.OriginBorn,
		Born:      lives.BornAt(now),
		Childhood: lives.RollChildhood(h >> 4),
		Traits:    lives.Inherit(al, bl, h),
		LookBody:  body,
		LookHair:  hair,
	}
	l.Chrono = lives.RollChrono(name, int(h%50))
	lives.RecomputeMood(l, now)
	baby.AddComponent(l)
	baby.AddComponent(&components.SettlementComponent{Name: sname})
	setBabySprite(baby, body)
	id := components.EnsureStableID(baby)
	an, bn := colonistName(a), colonistName(b)
	lives.AddKin(l, aID, an, lives.RelParent)
	lives.AddKin(l, bID, bn, lives.RelParent)
	for _, parent := range []*components.LifeComponent{al, bl} {
		for _, k := range parent.Kin {
			if k.Rel == lives.RelChild && !k.Dead && lives.KinOf(l, k.ID) == nil {
				lives.AddKin(l, k.ID, k.Name, lives.RelSibling)
				if sib := s.personByID(k.ID); sib != nil {
					lives.AddKin(components.LifeOf(sib), id, name, lives.RelSibling)
				}
			}
		}
		lives.AddKin(parent, id, name, lives.RelChild)
		parent.LastChild = now + 1
	}
	s.level.AddEntity(baby)
	emotes.Set(a, emotes.Hearts, 10, 2)
	emotes.Set(b, emotes.Hearts, 10, 2)
	message.PostMessage("Crew", fmt.Sprintf("%s and %s have a child: %s.", an, bn, name)) // DRAFT
	if s.campaign != nil {
		s.campaign.RecordLive("child_born", s.location(), s.placeVars(map[string]string{"a": an, "b": bn, "child": name}))
	}
}

// lookOf is a person's layered look (body, hair), or a baby's carried one.
func lookOf(e *ecs.Entity) components.Person {
	var p components.Person
	if ea, ok := e.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ok {
		p.Build, p.Body, p.Hair = ea.Build, ea.Body, ea.Hair
	}
	if l := components.LifeOf(e); l != nil && p.Body == "" {
		p.Body, p.Hair = l.LookBody, l.LookHair
	}
	return p
}

// setBabySprite picks the baby sheet's column for the skin tone (the
// manifest's Bodies order, two frames each).
func setBabySprite(baby *ecs.Entity, body string) {
	m := paperdoll.Get()
	ac, ok := baby.GetComponent(components.Appearance).(*components.AppearanceComponent)
	if !ok || m == nil {
		return
	}
	ac.SpriteX = m.Bodies[body] * 64
}

// personByID is the living person with that stable id on the level, or nil.
func (s *MainState) personByID(id string) *ecs.Entity {
	for _, e := range s.people() {
		if components.EnsureStableID(e) == id {
			return e
		}
	}
	return nil
}

// growUp moves each young person to their stage: baby to a child (a
// layered youngster), child to a teen (a labourer of the teen build), teen
// to an adult (an adult build, Age 18, their own job).
func (s *MainState) growUp(now int) {
	f := lives.Get().Family
	for _, e := range s.people() {
		l := components.LifeOf(e)
		if l.Born == 0 {
			continue
		}
		stage := lives.StageOf(l, now)
		switch {
		case stage == lives.StageChild && e.Blueprint == f.Baby:
			s.becomeChild(e, l)
		case stage == lives.StageTeen && e.Blueprint == f.Child:
			s.becomeTeen(e, l)
		case stage == lives.StageAdult && l.Age == 0:
			s.becomeAdult(e, l)
		}
	}
}

// swapBody replaces e with a fresh entity of blueprint at its tile, keeping
// its stable id (ties and kin name it), name, life, settlement and health's
// share.
func (s *MainState) swapBody(e *ecs.Entity, blueprint string) *ecs.Entity {
	pc, ok := entityPos(e)
	if !ok {
		return nil
	}
	n, err := factory.Create(blueprint, pc.GetX(), pc.GetY(), pc.GetZ())
	if err != nil {
		log.Printf("[lives] grow: %v", err)
		return nil
	}
	n.AddComponent(&components.StableIDComponent{ID: components.EnsureStableID(e)})
	n.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = colonistName(e)
	n.AddComponent(components.LifeOf(e))
	if sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent); ok {
		n.AddComponent(&components.SettlementComponent{Name: sc.Name})
	}
	s.level.RemoveEntity(e)
	s.level.AddEntity(n)
	return n
}

func (s *MainState) becomeChild(e *ecs.Entity, l *components.LifeComponent) {
	n := s.swapBody(e, lives.Get().Family.Child)
	if n == nil {
		return
	}
	if ea, ok := n.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ok {
		if l.LookBody != "" {
			ea.Body = l.LookBody
		}
		if l.LookHair != "" {
			ea.Hair = l.LookHair
		}
	}
}

func (s *MainState) becomeTeen(e *ecs.Entity, l *components.LifeComponent) {
	look := lookOf(e)
	n := s.swapBody(e, personBlueprint)
	if n == nil {
		return
	}
	// A teen grows into uniform, with no outfit from nowhere (decision 5):
	// the pieces the new body was made in are taken away. The pistol and
	// ration it was made with stay, as before.
	stripVacuumGear(n)
	if ea, ok := n.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ok {
		ea.Build = "teen"
		if look.Body != "" {
			ea.Body, ea.Hair = look.Body, look.Hair
		}
	}
	tagColonistSettlement(n, personSettlement(n))
	workerai.SetJob(n, "labourer")
	l.JobSetBy = ""                                                                // a teen holds labourer by their stage, not by the player
	message.PostMessage("Crew", fmt.Sprintf("%s is a teen now.", colonistName(n))) // DRAFT
}

func (s *MainState) becomeAdult(e *ecs.Entity, l *components.LifeComponent) {
	l.Age = lives.Get().Family.AdultAge
	l.Job, l.JobSetBy = "", "" // they choose their own job
	if ea, ok := e.GetComponent(components.EquipmentAppearance).(*components.EquipmentAppearanceComponent); ok && paperdoll.Get() != nil {
		if builds := paperdoll.Get().AdultBuilds(); len(builds) > 0 {
			ea.Build = builds[familyHash(colonistName(e), "", l.Childhood)%uint32(len(builds))]
		}
	}
	message.PostMessage("Crew", fmt.Sprintf("%s is grown.", colonistName(e))) // DRAFT
	if s.campaign != nil {
		s.campaign.RecordLive("came_of_age", s.location(), s.placeVars(map[string]string{"colonist": colonistName(e)}))
	}
}

// tendYoung: every 10 ticks a baby or child is minded (a minder on shift,
// else a parent, within reach), fed from the colony's store when hungry and
// minded, hungry over time, starving like anyone; an unminded child worries
// its parents. A child walks about its minder or the toy chest.
func (s *MainState) tendYoung(now int) {
	f := lives.Get().Family
	ps := s.people()
	for _, e := range ps {
		l := components.LifeOf(e)
		if !lives.Young(lives.StageOf(l, now)) {
			continue
		}
		nc, _ := e.GetComponent(components.Needs).(*components.NeedsComponent)
		if nc != nil && f.ChildHungerTicks > 0 && s.tick%f.ChildHungerTicks < 10 && nc.Hunger < nc.MaxHunger {
			nc.Hunger++
		}
		if nc != nil && nc.IsStarving() && s.tick%100 < 10 {
			if hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent); ok {
				hc.Health--
				if hc.Health <= 0 {
					e.AddComponent(&rlcomponents.DeadComponent{})
				}
			}
		}
		minder := s.minderOf(e, l, ps, now)
		if minder != nil && nc != nil && nc.IsHungry() {
			if s.feedFromStore(e, nc) {
				emotes.Set(e, emotes.FaceHappy, 5, 1)
			}
		}
		for _, k := range l.Kin {
			if k.Rel != lives.RelParent || k.Dead {
				continue
			}
			if p := s.personByID(k.ID); p != nil {
				pl := components.LifeOf(p)
				if minder == nil {
					lives.AddMood(pl, lives.MoodWorried, now)
				} else {
					lives.DropMood(pl, lives.MoodWorried, now)
				}
			}
		}
		if e.Blueprint == f.Child {
			s.childWander(e, minder)
		}
	}
}

// minderOf is who minds a young one now: a Minder on shift within reach,
// else a parent within reach (nil: nobody).
func (s *MainState) minderOf(child *ecs.Entity, l *components.LifeComponent, ps []*ecs.Entity, now int) *ecs.Entity {
	reach := lives.Get().Family.MindReach
	cpc, ok := entityPos(child)
	if !ok {
		return nil
	}
	near := func(o *ecs.Entity) bool {
		opc, ok := entityPos(o)
		return ok && opc.GetZ() == cpc.GetZ() && absI(opc.GetX()-cpc.GetX()) <= reach && absI(opc.GetY()-cpc.GetY()) <= reach
	}
	var parent *ecs.Entity
	for _, o := range ps {
		ol := components.LifeOf(o)
		if o == child || lives.StageOf(ol, now) != lives.StageAdult || !near(o) {
			continue
		}
		if ol.Job == "minder" && workerai.PhaseOf(o) == lives.PhaseWork {
			return o
		}
		if k := lives.KinOf(l, components.EnsureStableID(o)); k != nil && k.Rel == lives.RelParent {
			parent = o
		}
	}
	return parent
}

// feedFromStore gives a hungry young one a food item from the colony's
// nearest store on the level.
func (s *MainState) feedFromStore(e *ecs.Entity, nc *components.NeedsComponent) bool {
	pc, ok := entityPos(e)
	if !ok {
		return false
	}
	st := workerai.FindClosestStorageWithComponent(s.level, personSettlement(e), rlcomponents.Food, pc.GetX(), pc.GetY(), pc.GetZ())
	if st == nil {
		return false
	}
	it := st.GetComponent(components.Storage).(*components.StorageComponent).TakeOneWithComponent(rlcomponents.Food)
	if it == nil {
		return false
	}
	nc.Eat(it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
	workerai.NoteAte(s.level, e, it, it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
	return true
}

// childWander steps a child toward its minder, else the toy chest, else a
// crib, stopping beside it.
func (s *MainState) childWander(e *ecs.Entity, minder *ecs.Entity) {
	target := minder
	if target == nil {
		pc, _ := entityPos(e)
		target = nearestBlueprint(s.level, []string{lives.Get().Family.ToyChest, lives.Get().Family.Crib}, pc.GetX(), pc.GetY(), pc.GetZ())
	}
	tpc, ok := entityPos(target)
	if target == nil || !ok {
		return
	}
	pc, _ := entityPos(e)
	if absI(pc.GetX()-tpc.GetX()) <= 1 && absI(pc.GetY()-tpc.GetY()) <= 1 {
		return
	}
	workerai.MoveTowardsTarget(s.level, e, tpc.GetX(), tpc.GetY(), tpc.GetZ())
}

// nearestBlueprint is the nearest entity of one of the blueprints on z.
func nearestBlueprint(level *world.Level, bps []string, x, y, z int) *ecs.Entity {
	want := map[string]bool{}
	for _, b := range bps {
		want[b] = true
	}
	var best *ecs.Entity
	bestD := 1 << 30
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			pc, ok := entityPos(e)
			if !want[e.Blueprint] || !ok || pc.GetZ() != z {
				continue
			}
			if d := absI(pc.GetX()-x) + absI(pc.GetY()-y); d < bestD {
				best, bestD = e, d
			}
		}
	}
	return best
}

// placeVars names the ship as the place of a Legends line aboard (it has
// no location).
func (s *MainState) placeVars(v map[string]string) map[string]string {
	if s.location() == nil && s.aboardShip() {
		v["place"] = "the ship"
	}
	return v
}
