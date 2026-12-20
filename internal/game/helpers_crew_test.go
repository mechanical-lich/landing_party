package game

import (
	"slices"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// People aboard: an expedition's crew, waking them, the hour and the ship's
// ticks, placing someone, and what they carry and feel.

// livesExpedition is a human (colony) New Expedition, its crew and pods
// aboard.
func livesExpedition(t *testing.T, seed int64) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	noWakeOnSeed(t)
	useContentTables(t)
	isolateSettlements(t)
	ownSaves(t)
	c, wm, err := newExpedition("Lives", seed, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(soleShip(wm).colonists()) != 0 {
		t.Fatalf("%d awake at the start, want none", len(soleShip(wm).colonists()))
	}
	wakeCrew(t, wm, lives.Get().ExpeditionSleepers) // the ship's crew, as the lives tests were written
	return c, wm
}

// noWakeOnSeed: a new expedition in this test starts as the game does, with
// everyone asleep.
func noWakeOnSeed(t *testing.T) {
	testWakeOnSeed = false
	t.Cleanup(func() { testWakeOnSeed = true })
}

// wakeCrew wakes the first n sleepers aboard (colonist lives, after play: a
// human run starts with nobody awake), for tests written when six started
// awake.
func wakeCrew(t *testing.T, wm *WorldManager, n int) {
	t.Helper()
	for _, p := range soleShip(wm).pods() {
		if n == 0 {
			return
		}
		if components.StasisPodOf(p).Sleeper == nil {
			continue
		}
		if _, err := wm.WakeSleeper(p); err != nil {
			t.Fatalf("wake: %v", err)
		}
		n--
	}
	if n > 0 {
		t.Fatalf("%d short of sleepers to wake", n)
	}
}

// firstSleeperPod is the first pod aboard with someone in it.
func firstSleeperPod(t *testing.T, wm *WorldManager) *ecs.Entity {
	t.Helper()
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Sleeper != nil {
			return p
		}
	}
	t.Fatal("no sleeper aboard")
	return nil
}

// setHour puts the campaign clock at hour h of today.
func setHour(wm *WorldManager, h int) {
	wm.Campaign.StarTick = lives.TickOfHour(h) + 1
}

// shipTicks runs the world n frames with the ship in the background, the
// campaign clock with it.
func shipTicks(wm *WorldManager, n int) {
	for i := 0; i < n; i++ {
		wm.TickBackground(nil)
	}
}

// placeEntity puts a blueprint's entity on the level at a free tile near
// (x, y, z).
func placeEntity(t *testing.T, ms *MainState, bp string, x, y, z int) *ecs.Entity {
	t.Helper()
	x, y, z = freeLandingTile(ms.level, x, y, z)
	e, err := factory.Create(bp, x, y, z)
	if err != nil {
		t.Fatal(err)
	}
	ms.level.AddEntity(e)
	return e
}

func shipHullCenter() (int, int, int) { return ship.HullCenter() }

func colonySettlement(t *testing.T) *campaign.DoctrineSettlement {
	t.Helper()
	d := campaign.PlayerDoctrine(nil)
	if d == nil || d.Settlement == nil || !d.Playable || d.Seedable {
		t.Fatalf("colony doctrine %+v", d)
	}
	if d.CampaignMode() != "ship" {
		t.Errorf("colony campaign mode %q", d.CampaignMode())
	}
	return d.Settlement
}

// colonyWorkers lists the live colony workers on a level.
func colonyWorkers(ms *MainState) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range ms.level.Entities {
		if components.IsColonyWorker(e, ms.colonyName()) {
			out = append(out, e)
		}
	}
	return out
}

func bagOf(e *ecs.Entity) *rlcomponents.InventoryComponent {
	return e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
}

// freePod is the first empty pod aboard.
func freePod(t *testing.T, wm *WorldManager) *ecs.Entity {
	t.Helper()
	for _, p := range soleShip(wm).pods() {
		if components.StasisPodOf(p).Sleeper == nil {
			return p
		}
	}
	t.Fatal("no free pod")
	return nil
}

// hasMood reports whether l carries the mood reason id.
func hasMood(l *components.LifeComponent, id string) bool {
	return l != nil && slices.ContainsFunc(l.Moods, func(m components.MoodReason) bool { return m.ID == id })
}
