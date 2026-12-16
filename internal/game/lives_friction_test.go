package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

func sour(a, b *ecs.Entity, n int) {
	for i := 0; i < n; i++ {
		workerai.TieEvent(a, components.LifeOf(a), b, components.LifeOf(b), lives.TieSourTalk)
	}
}

// Low opinion and low mood: an argument (both think less, both upset); worse,
// a brawl that injures and never kills, and a Legends line.
func TestLivesArgueAndBrawl(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	c.History = history.New(1)
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	al, bl := components.LifeOf(a), components.LifeOf(b)
	sour(a, b, 5) // -15 each way
	lives.AddMoodValue(al, "test", -20, 0, 0)
	aID, bID := components.EnsureStableID(a), components.EnsureStableID(b)
	if !lives.Argues(al, aID, bl, bID) || lives.Brawls(al, aID, bl, bID) {
		t.Fatalf("argue %v brawl %v (opinions %d %d, moods %d %d)", lives.Argues(al, aID, bl, bID), lives.Brawls(al, aID, bl, bID),
			lives.TieOf(al, bID).Opinion, lives.TieOf(bl, aID).Opinion, al.Mood, bl.Mood)
	}
	before := lives.TieOf(al, bID).Opinion
	workerai.Argue(soleShip(wm).level(), a, al, b, bl, 10)
	if lives.TieOf(al, bID).Opinion >= before || !lives.HasMood(al, lives.MoodArgued) || !lives.HasMood(bl, lives.MoodArgued) {
		t.Errorf("argument: opinion %d (was %d) moods %+v", lives.TieOf(al, bID).Opinion, before, al.Moods)
	}
	sour(a, b, 15) // well below -40
	ha := a.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	ha.Health = 2
	workerai.Argue(soleShip(wm).level(), a, al, b, bl, 20)
	if ha.Health != 1 || !lives.HasMood(al, lives.MoodBrawled) {
		t.Errorf("brawl: health %d moods %+v", ha.Health, al.Moods)
	}
	if len(loreLive(c.History, "brawl")) != 1 {
		t.Error("no Legends line for the brawl")
	}
	if !lives.Feuding(al, bID) {
		t.Errorf("enemies yet not feuding: %d", lives.TieOf(al, bID).Opinion)
	}
}

// A feud: a person will not take a task beside the one they feud with.
func TestLivesFeudAvoidsTask(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	sour(a, b, 40)
	s := settlement.Settlements[soleShip(wm).name()]
	bpc := b.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	near := &task.Task{Action: task_requests.MoveHereAction, X: bpc.GetX(), Y: bpc.GetY(), Z: bpc.GetZ()}
	_ = near
	// A build beside b: a (feuding) passes it over, as the filter says.
	bt := &task.Task{Action: task_requests.BuildAction, X: bpc.GetX() + 1, Y: bpc.GetY(), Z: bpc.GetZ()}
	s.Tasks.AddTask(bt)
	f := workerai.LifeTaskFilterForTest(ms.level, a)
	setHour(wm, 10)
	if f == nil || f(bt) {
		t.Error("a feuding person would take a task beside their enemy")
	}
	if g := workerai.LifeTaskFilterForTest(ms.level, crew[2]); g != nil && !g(bt) && components.LifeOf(crew[2]).Job == "labourer" {
		t.Error("someone with no feud passed it over")
	}
}

// The breaking point: below the break mood a person breaks once a day, and
// letting it out is a mood.
func TestLivesBreakingPoint(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	setHour(wm, 10)
	shipTicks(wm, 30)
	e := soleShip(wm).colonists()[0]
	l := components.LifeOf(e)
	lives.AddMoodValue(l, "test", -60, 0, lives.Now())
	shipTicks(wm, 60)
	if l.BrokeDay == 0 || !lives.HasMood(l, lives.MoodBrokeDown) {
		t.Fatalf("mood %d and no break: %+v", l.Mood, l.Moods)
	}
	day := l.BrokeDay
	shipTicks(wm, 60)
	if l.BrokeDay != day {
		t.Error("broke twice in a day")
	}
}

// The natural path: two rivals at leisure side by side, in a bad mood, talk
// their way into an argument.
func TestLivesTalkBecomesArgument(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	for _, e := range []*ecs.Entity{a, b} {
		workerai.SetJob(e, "labourer")
		components.LifeOf(e).Chrono = 0
	}
	sour(a, b, 15)
	al, bl := components.LifeOf(a), components.LifeOf(b)
	sh, _ := lives.ShiftOf(colonistName(a), al)
	setHour(wm, sh.End)
	lives.AddMoodValue(al, "test", -25, 0, lives.Now())
	lives.AddMoodValue(bl, "test", -25, 0, lives.Now())
	for i := 0; i < 400 && !lives.HasMood(al, lives.MoodArgued); i++ {
		// keep them side by side
		pa := a.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		pb := b.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		if absI(pa.GetX()-pb.GetX()) > 2 || absI(pa.GetY()-pb.GetY()) > 2 {
			x, y, z := freeLandingTile(soleShip(wm).level(), pa.GetX()+1, pa.GetY(), pa.GetZ())
			soleShip(wm).level().RemoveEntity(b)
			pb.SetPosition(x, y, z)
			soleShip(wm).level().AddEntity(b)
		}
		shipTicks(wm, 1)
	}
	if !lives.HasMood(al, lives.MoodArgued) {
		t.Errorf("rivals in a bad mood side by side never argued: %+v", al.Moods)
	}
}
