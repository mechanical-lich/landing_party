package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
)

// Opinion levels, warmth scaling, a pair's moment once, clashes, grief.
func TestLivesTieRules(t *testing.T) {
	for op, want := range map[int]string{75: "close_friend", 40: "friend", 12: "acquaintance", 0: "stranger", -29: "stranger", -30: "rival", -61: "enemy"} {
		if got := lives.TieLevelOf(op).ID; got != want {
			t.Errorf("opinion %d: %s, want %s", op, got, want)
		}
	}
	warm := &components.LifeComponent{Traits: []string{"warm"}}
	cold := &components.LifeComponent{Traits: []string{"prickly"}}
	if o := lives.ShiftOpinion(warm, "b", "B", 4).Opinion; o != 6 {
		t.Errorf("warm gain: %d", o)
	}
	if o := lives.ShiftOpinion(cold, "b", "B", 4).Opinion; o != 2 {
		t.Errorf("prickly gain: %d", o)
	}
	a, b := &components.LifeComponent{}, &components.LifeComponent{}
	moments := 0
	for i := 0; i < 40; i++ {
		if lives.Event(a, "a", "A", b, "b", "B", lives.TieTalk) == lives.TieCloseFriend {
			moments++
		}
	}
	if moments != 1 || lives.TieOf(a, "b").Opinion != 100 {
		t.Errorf("close friends noted %d times, opinion %d", moments, lives.TieOf(a, "b").Opinion)
	}
	h1 := &components.LifeComponent{Traits: []string{"hothead"}}
	p1 := &components.LifeComponent{Traits: []string{"prickly"}}
	if !lives.Clash(h1, p1) || lives.Clash(a, b) {
		t.Error("clashes wrong")
	}
	loyal := &components.LifeComponent{Traits: []string{"loyal"}}
	tie := &components.Tie{Opinion: 80}
	if v, ticks, ok := lives.GriefFor(loyal, tie); !ok || v != -30 || ticks <= 5250 {
		t.Errorf("loyal grief for a close friend: %d %d %v", v, ticks, ok)
	}
	if _, _, ok := lives.GriefFor(a, &components.Tie{Opinion: -70}); ok {
		t.Error("grief for an enemy")
	}
}

// Free time together at a bench: people talk, and come to know each other.
func TestLivesTalkInFreeTime(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	cx, cy, cz := shipHullCenter()
	placeEntity(t, ms, "bench", cx+2, cy-2, cz)
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		components.LifeOf(e).Chrono = 0 // one evening for all
		workerai.SetJob(e, "labourer")
	}
	sh, _ := lives.ShiftOf(colonistName(crew[0]), components.LifeOf(crew[0]))
	setHour(wm, sh.End)
	shipTicks(wm, 120)
	met := 0
	for _, e := range crew {
		met += len(components.LifeOf(e).Ties)
	}
	if met == 0 {
		t.Fatal("an evening together and nobody talked")
	}
	l := components.LifeOf(crew[0])
	if len(l.Ties) > 0 && !strings.Contains(strings.Join(lives.Lines(lives.Page(colonistName(crew[0]), l)), "\n"), "— Ties —") {
		t.Error("no Ties section on the life page")
	}
}

// A close friend's death is grief for the mourner (and the tie goes);
// becoming close friends is a Legends line.
func TestLivesGriefAndMoment(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	c.History = history.New(1)
	ms := soleShip(wm).ms
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	al, bl := components.LifeOf(a), components.LifeOf(b)
	// No traits that sour or slow a friendship: the seeded crew's rolls move
	// whenever a trait is added (farming stage 3 added two).
	al.Traits, bl.Traits = nil, nil
	for i := 0; i < 30; i++ {
		workerai.TieEvent(a, al, b, bl, lives.TieTalk)
	}
	if len(loreLive(c.History, "became_close_friends")) != 1 {
		t.Fatal("no Legends line for close friends")
	}
	b.AddComponent(&rlcomponents.DeadComponent{})
	ms.cleanUpSystem.Update(ms.level)
	grieving := false
	for _, m := range al.Moods {
		if strings.HasPrefix(m.ID, lives.MoodGrief) && m.Value <= -20 {
			grieving = true
		}
	}
	if !grieving || lives.TieOf(al, components.EnsureStableID(b)) != nil {
		t.Errorf("mourner moods %+v ties %+v", al.Moods, al.Ties)
	}
}
