package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/systems"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Surrender and the brig (getting_a_ship_plan.md, stage 2; prisoners.go).

// A crew that surrenders at the claim stops fighting at once and for good:
// they leave their crew, are prisoners of the ship's, attack nobody and are
// never attacked, not even by the explicit order.
func TestSurrenderedCrewStopsFightingAndIsNeverAttacked(t *testing.T) {
	c, wm, loc, ms, party := colonyDeckScene(t, 2, 3)
	wm.forceSurrender = "yes"
	crew := presenceBodies(ms.level, "fp778")
	sh := claimNow(t, wm, loc, ms, party[0])
	for _, e := range crew {
		p := components.PrisonerOf(e)
		if p == nil || p.Taken != components.TakenSurrendered || p.Held != sh.name() || p.Faction != "mirror" || p.Presence != "fp778" {
			t.Fatalf("a surrendered crew member: %+v", p)
		}
		if e.HasComponent(components.ScriptedAI) || components.KinOf(e).Presence != "" {
			t.Error("a prisoner keeps their script or their crew")
		}
		if components.IsAttackTarget(e) || components.IsDefaultAttackTarget(e) {
			t.Error("a surrendered prisoner is an attack target")
		}
		inv := bagOf(e)
		if inv.RightHand != nil || inv.LeftHand != nil {
			t.Error("a prisoner keeps a weapon in hand")
		}
		for _, it := range inv.Bag {
			if it.HasComponent(rlcomponents.Weapon) {
				t.Error("a prisoner keeps a weapon in their bag")
			}
		}
		gravelyWounded(t, e)
		if components.IsAttackTarget(e) {
			t.Error("a surrendered prisoner down is an attack target")
		}
		if !wm.spared(sh.level(), party[1], e) {
			t.Error("an attack on a surrendered prisoner goes on")
		}
	}
	if len(presenceBodies(sh.level(), "fp778")) != 0 {
		t.Error("the prisoners still count as the crew")
	}
	// Their weapons are the ship's: in its hold, or on the floor aboard.
	pistols := 0
	for _, o := range sh.level().Entities {
		if o.Blueprint == "laser_pistol" {
			pistols++
		}
		if sc, ok := o.GetComponent(components.Storage).(*components.StorageComponent); ok && sc.OwnedBy == sh.name() {
			for _, it := range sc.Items {
				if it.Blueprint == "laser_pistol" {
					pistols++
				}
			}
		}
	}
	if pistols < 2 {
		t.Errorf("%d of the prisoners' two pistols aboard", pistols)
	}
	if held, fighting := vmPrisoners(wm); len(held) != 2 || fighting != 0 {
		t.Errorf("the vmtest's prisoners %v, %d fighting", held, fighting)
	}
	if eventsOf(c, "faction_ship_claimed") != 1 {
		t.Error("no claim in the Legends")
	}
	// Shown apart from the crew: the crew list and the Ships tab.
	if err := wm.setViewShip(sh.rec.ID); err != nil {
		t.Fatal(err)
	}
	rows := 0
	for _, m := range newCrewPanel(c, wm).crew {
		if m.prisoner {
			rows++
		}
	}
	if rows != 2 {
		t.Errorf("%d prisoners in the crew list, want 2", rows)
	}
	if line := wm.shipLine(sh); !strings.Contains(line, "2 prisoners, 0 in the brig") {
		t.Errorf("the Ships tab row: %s", line)
	}
}

// A crew that fights on keeps fighting; one of them going down is spared by
// the player's people with no order, taken alive as a prisoner, and killed
// only by the explicit Attack order.
func TestFightOnDownedSparedUnlessOrdered(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 2, 3)
	wm.forceSurrender = "no"
	crew := presenceBodies(ms.level, "fp778")
	sh := claimNow(t, wm, loc, ms, party[0])
	for _, e := range crew {
		if components.PrisonerOf(e) != nil || !e.HasComponent(components.ScriptedAI) || !components.IsDefaultAttackTarget(e) {
			t.Fatal("a crew member who fights on is not an enemy")
		}
	}
	down := crew[0]
	gravelyWounded(t, down)
	if !systems.ScriptHeld(sh.level(), down) {
		t.Error("a downed enemy aboard still takes its turns")
	}
	// An attack under way on them ends: they are spared.
	attacker := party[1]
	wc := attacker.GetComponent(components.Worker).(*components.WorkerComponent)
	wc.CurrentTask = &task.Task{Action: task_requests.AttackAction, Data: down}
	if !wm.spared(sh.level(), attacker, down) {
		t.Error("a downed enemy is not spared")
	}
	wm.stepPrisoners()
	p := components.PrisonerOf(down)
	if p == nil || p.Taken != components.TakenFought || down.HasComponent(rlcomponents.Dead) {
		t.Fatalf("the downed enemy not taken alive: %+v", p)
	}
	if components.IsDefaultAttackTarget(down) || !components.IsAttackTarget(down) {
		t.Error("a downed prisoner: a plain click attacks, or the Attack order cannot")
	}
	if !wm.spared(sh.level(), attacker, down) {
		t.Error("a downed prisoner with no order is not spared")
	}
	wm.orderKill(sh.level(), down)
	if !p.KillOrdered || wm.spared(sh.level(), attacker, down) {
		t.Error("the Attack order does not name them")
	}
	if components.PrisonerOf(crew[1]) != nil {
		t.Error("the one still standing is a prisoner")
	}
}

// The rule about the downed is for a boarded or claimed ship only: on a
// world, a downed scripted person is no prisoner, takes their turn and is
// not spared.
func TestDownedRuleOnlyAboardShips(t *testing.T) {
	_, wm, _, ms, party := colonyDeckScene(t, 2, 3)
	world := wm.loaded[wm.Campaign.StartID]
	if world == nil {
		var err error
		if world, err = wm.buildParked(wm.Campaign.StartID); err != nil {
			t.Fatal(err)
		}
	}
	if world.level == nil || wm.boardRule(world.level) {
		t.Fatal("the start world is loaded and not a ship")
	}
	if !wm.boardRule(ms.level) {
		t.Error("the boarded deck is off the rule")
	}
	crewMember := presenceBodies(ms.level, "fp778")[0]
	ms.level.RemoveEntity(crewMember)
	x, y, z := freeLandingTile(world.level, world.level.GetWidth()/2, world.level.GetHeight()/2, world.level.SurfaceZ)
	if pc, ok := entityPos(crewMember); ok {
		pc.SetPosition(x, y, z)
	}
	world.level.AddEntity(crewMember)
	gravelyWounded(t, crewMember)
	if systems.ScriptHeld(world.level, crewMember) {
		t.Error("a downed body on a world is held")
	}
	if wm.spared(world.level, party[0], crewMember) {
		t.Error("a downed body on a world is spared")
	}
	wm.stepPrisoners()
	if components.PrisonerOf(crewMember) != nil {
		t.Error("a downed body on a world is taken prisoner")
	}
}

// The greys never surrender, and none of their crew can be held: claimed,
// whoever is left fights on.
func TestGreysNeverSurrender(t *testing.T) {
	_, wm, loc, ms, party, _ := claimDeckScene(t, 4)
	wm.forceSurrender = "yes"
	t.Cleanup(func() { wm.forceSurrender = "" })
	crew := presenceBodies(ms.level, "fp777")
	sh := claimNow(t, wm, loc, ms, party[0])
	for _, e := range crew {
		if components.PrisonerOf(e) != nil || !e.HasComponent(components.ScriptedAI) {
			t.Error("a grey surrendered")
		}
	}
	if held, _ := vmPrisoners(wm); len(held) != 0 || len(prisonersOn(sh.level())) != 0 {
		t.Error("prisoners from a grey ship")
	}
}

// With no brig the prisoners stay where they are, a makeshift cell that
// holds while one of the player's people is awake aboard; with nobody
// awake aboard they may break out, their crew's again and fighting.
func TestMakeshiftCellBreaksOutOnlyUnguarded(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 2, 3)
	wm.forceSurrender = "yes"
	crew := presenceBodies(ms.level, "fp778")
	sh := claimNow(t, wm, loc, ms, party[0])
	wm.forceBreakOut = "yes"
	onHour(wm)
	wm.stepPrisoners()
	if len(prisonersOn(sh.level())) != 2 {
		t.Fatal("guarded prisoners broke out")
	}
	// Everyone of the player's aboard asleep: unguarded.
	for _, e := range sh.colonists() {
		e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = sleepingTask()
	}
	if guarded(sh.level(), sh.name()) {
		t.Fatal("sleepers guard")
	}
	wm.Campaign.StarTick++ // not on the hour: no roll yet
	wm.stepPrisoners()
	if !wm.unguarded[sh.level()] || len(prisonersOn(sh.level())) != 2 {
		t.Error("unguarded: no alert, or a break-out off the hour")
	}
	onHour(wm)
	wm.stepPrisoners()
	for _, e := range crew {
		if components.PrisonerOf(e) != nil || !e.HasComponent(components.ScriptedAI) || components.KinOf(e).Presence != "fp778" || !components.IsDefaultAttackTarget(e) {
			t.Error("a prisoner did not break out")
		}
	}
}

// A real brig: the prisoners are taken to its cells as work, and there they
// need no guard and never break out; one there can be moved to another
// ship's brig.
func TestRealBrigHoldsWithNoGuard(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 2, 3)
	wm.forceSurrender = "yes"
	crew := presenceBodies(ms.level, "fp778")
	sh := claimNow(t, wm, loc, ms, party[0])
	brigOn(t, sh, 2)
	setHour(wm, 10)
	for tick := 0; tick < 4000; tick++ {
		if wm.inCell(sh.level(), crew[0]) && wm.inCell(sh.level(), crew[1]) {
			break
		}
		stepRun(wm, sh.ms, 1)
	}
	for _, e := range crew {
		if !wm.inCell(sh.level(), e) {
			x, y, z, _ := entityXYZ(e)
			t.Fatalf("%s not taken to a cell (at %d,%d,%d)", colonistName(e), x, y, z)
		}
	}
	for _, e := range sh.colonists() {
		e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask = sleepingTask()
	}
	wm.forceBreakOut = "yes"
	onHour(wm)
	wm.stepPrisoners()
	if len(prisonersOn(sh.level())) != 2 || wm.unguarded[sh.level()] {
		t.Error("a real brig's prisoners broke out, or it was said unguarded")
	}
	// Moved to another ship's brig: only to a free cell.
	other := wm.ships[0]
	if err := wm.MovePrisoner(crew[0], other.rec.ID); err == nil {
		t.Error("moved to a ship with no cell")
	}
	brigOn(t, other, 1)
	if err := wm.MovePrisoner(crew[0], other.rec.ID); err != nil {
		t.Fatal(err)
	}
	if !wm.inCell(other.level(), crew[0]) || components.PrisonerOf(crew[0]).Held != other.name() {
		t.Error("moved, not in the other brig's cell or not its prisoner")
	}
}

// Let out, refuse, release and keep (decision 31): one who surrendered
// joins; one taken down fighting may refuse, asked once and kept; a refuser
// cannot be let out; a released prisoner is gone, with a Legends line.
func TestLetOutRefuseReleaseKeep(t *testing.T) {
	c, wm, loc, ms, party := colonyDeckScene(t, 3, 4)
	wm.forceSurrender = "yes"
	crew := presenceBodies(ms.level, "fp778")
	gravelyWounded(t, crew[2]) // down before the helm is taken: taken fighting
	sh := claimNow(t, wm, loc, ms, party[0])
	if components.PrisonerOf(crew[2]).Taken != components.TakenFought || components.PrisonerOf(crew[0]).Taken != components.TakenSurrendered {
		t.Fatal("how the prisoners were taken")
	}
	// Keep: nothing changes.
	wm.prisonerAction(crew[0], "keep")
	if components.PrisonerOf(crew[0]) == nil {
		t.Fatal("kept, no longer a prisoner")
	}
	// Let out, one who surrendered joins.
	before := len(sh.colonists())
	if _, err := wm.LetOut(crew[0]); err != nil {
		t.Fatal(err)
	}
	if components.PrisonerOf(crew[0]) != nil || !components.IsColonyWorker(crew[0], sh.name()) || len(sh.colonists()) != before+1 {
		t.Error("let out, not one of the crew")
	}
	if components.LifeOf(crew[0]) == nil || eventsOf(c, "prisoner_joined") != 1 {
		t.Error("joined with no life or no Legends line")
	}
	if dc := crew[0].GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent); dc.Faction != partyFaction(party) {
		t.Errorf("joined of faction %q", dc.Faction)
	}
	// One taken down fighting refuses: asked once, kept.
	wm.forceRefuse = "yes"
	if _, err := wm.LetOut(crew[2]); err == nil {
		t.Fatal("a refuser was let out")
	}
	wm.forceRefuse = "no"
	if _, err := wm.LetOut(crew[2]); err == nil {
		t.Error("the refusal was not kept")
	}
	if p := components.PrisonerOf(crew[2]); p == nil || !p.Asked || !p.Refused {
		t.Errorf("the refuser: %+v", p)
	}
	// Released: gone, with a Legends line.
	if _, err := wm.Release(crew[2]); err != nil {
		t.Fatal(err)
	}
	for _, e := range sh.level().Entities {
		if e == crew[2] {
			t.Fatal("released, still aboard")
		}
	}
	if eventsOf(c, "prisoner_released") != 1 {
		t.Error("no Legends line for the release")
	}
}

// partyFaction is the faction the player's people carry.
func partyFaction(party []*ecs.Entity) string {
	return party[0].GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction
}

// A prisoner grows hungry and eats from their holder's stores, starving as
// anyone does with none; hurt, they are the Medic's patient and no camp
// tends them.
func TestPrisonersEatAndAreTreated(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 1, 2)
	wm.forceSurrender = "yes"
	e := presenceBodies(ms.level, "fp778")[0]
	sh := claimNow(t, wm, loc, ms, party[0])
	if bag := bagOf(e); bag != nil {
		bag.Bag = nil // nothing of their own to eat
	}
	nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
	nc.Hunger = nc.MaxHunger - 1
	hx, hy, hz := sh.hull().Center()
	store := placeEntity(t, sh.ms, "storage_locker", hx, hy, hz)
	sc := store.GetComponent(components.Storage).(*components.StorageComponent)
	sc.OwnedBy = sh.name()
	stock := func(n int) {
		for range n {
			ration := placeEntity(t, sh.ms, "ration_pack", 0, 0, 0)
			sh.level().RemoveEntity(ration)
			sc.AddItem(ration)
		}
	}
	// Food short (no more than the crew aboard): the crew's.
	people, food := len(sh.colonists()), 0
	for _, o := range sh.level().Entities {
		if c, ok := o.GetComponent(components.Storage).(*components.StorageComponent); ok && c.OwnedBy == sh.name() {
			for _, it := range c.Items {
				if it.HasComponent(rlcomponents.Food) {
					food++
				}
			}
		}
	}
	if food > people {
		t.Fatalf("%d food aboard already for %d people", food, people)
	}
	stock(people - food)
	workerai.TickPrisoner(sh.level(), e)
	if !nc.IsHungry() {
		t.Error("a prisoner ate when the food was short")
	}
	stock(1)
	workerai.TickPrisoner(sh.level(), e)
	if nc.IsHungry() {
		t.Errorf("a hungry prisoner did not eat from the stores: hunger %d", nc.Hunger)
	}
	// Hurt: untreated (no camp care), a patient of the ship's.
	wounds.Inflict(e, "cut", wounds.Serious(), "a test", 0)
	for range 20 {
		workerai.TickPrisoner(sh.level(), e)
	}
	if !wounds.Untreated(components.WoundsOf(e)) {
		t.Error("a prisoner's wound was tended by a camp")
	}
	// The Medic on shift treats them, as anyone hurt aboard.
	placeEntity(t, sh.ms, "treatment_bed", hx+2, hy+1, hz)
	setHour(wm, 10)
	for _, p := range sh.colonists() {
		workerai.SetJob(p, "labourer")
	}
	workerai.SetJob(party[1], workerai.MedicJob)
	if components.LifeOf(party[1]).Job != workerai.MedicJob {
		t.Fatal("no Medic's job aboard the claimed ship")
	}
	for i := 0; i < 3000 && wounds.Untreated(components.WoundsOf(e)); i++ {
		stepRun(wm, sh.ms, 1)
	}
	if wounds.Untreated(components.WoundsOf(e)) {
		t.Error("the Medic never treated the prisoner")
	}
}

// Prisoners are saved with the ship: how each was taken, held, asked and
// refused, in a makeshift cell and in the brig.
func TestPrisonersSaved(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 3, 4)
	wm.forceSurrender = "yes"
	crew := presenceBodies(ms.level, "fp778")
	gravelyWounded(t, crew[2])
	sh := claimNow(t, wm, loc, ms, party[0])
	id := sh.rec.ID
	wm.forceRefuse = "yes"
	wm.LetOut(crew[2])
	cots := brigOn(t, sh, 1)
	x, y, z, _ := entityXYZ(cots[0])
	sh.level().PlaceEntity(x, y, z, crew[1])
	loaded := reloadCampaign(t, wm)
	lsh := loaded.shipByID(id)
	if lsh == nil {
		t.Fatal("the claimed ship after a load")
	}
	held := prisonersOn(lsh.level())
	if len(held) != 3 {
		t.Fatalf("%d prisoners after a load, want 3", len(held))
	}
	var fought, inCell int
	for _, e := range held {
		p := components.PrisonerOf(e)
		if p.Held != lsh.name() || p.Presence != "fp778" {
			t.Errorf("after a load: %+v", p)
		}
		if p.Fought() {
			fought++
			if !p.Asked || !p.Refused {
				t.Error("the refusal is lost in the save")
			}
		}
		if loaded.inCell(lsh.level(), e) {
			inCell++
		}
		if e.HasComponent(components.ScriptedAI) {
			t.Error("a prisoner armed after a load")
		}
	}
	if fought != 1 || inCell != 1 {
		t.Errorf("after a load: %d taken fighting, %d in a cell", fought, inCell)
	}
}
