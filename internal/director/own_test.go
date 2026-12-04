package director

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// asPlayerHive turns hiveDirSite's rival hive into the player's hive in a
// hive run: its settlement "player:test", its bodies the player's faction.
func asPlayerHive(s *Site) {
	const name = "player:test"
	for _, list := range [][]*ecs.Entity{s.Level.Entities, s.Level.StaticEntities} {
		for _, e := range list {
			if e.HasComponent(components.Settlement) {
				e.GetComponent(components.Settlement).(*components.SettlementComponent).Name = name
			}
			if k := components.KinOf(e); k != nil && k.Settlement == s.Colony {
				k.Settlement = name
			}
			if e.HasComponent(components.Storage) {
				sc := e.GetComponent(components.Storage).(*components.StorageComponent)
				if sc.OwnedBy == s.Colony {
					sc.OwnedBy = name
				}
			}
			if e.HasComponent(components.Worker) {
				setFaction(e, "player")
			}
		}
	}
	s.Colony, s.Hostile = name, false
}

// spires puts the settlement's two spires by the centre: one its drones
// built (Kin.Settlement), one materialise placed (Kin.Presence).
func spires(t *testing.T, s *Site) []*ecs.Entity {
	t.Helper()
	s.Presence = "pp"
	built, err := factory.Create("egg_launcher", 21, 20, 0)
	if err != nil {
		t.Fatal(err)
	}
	components.KinOf(built).Settlement = s.Colony
	placed, _ := factory.Create("egg_launcher", 19, 20, 0)
	components.KinOf(placed).Presence = "pp"
	s.Level.AddEntity(built)
	s.Level.AddEntity(placed)
	return []*ecs.Entity{built, placed}
}

// A hive with its spires standing and no biomass never hunts or guards
// against them, and still hunts real prey: the player's hive in a hive run
// (whose spire's faction, hive, is not its own) and a rival hive alike.
func TestHiveNeverHuntsItsOwnSpire(t *testing.T) {
	for _, player := range []bool{true, false} {
		s, o := hiveDirSite(t, []string{"scythe", "viner", "hive_guard"}, 0, 0, "hunt", "guard")
		if player {
			asPlayerHive(s)
		}
		sp := spires(t, s)
		for _, e := range sp {
			if !s.Owns(e) {
				t.Errorf("player %v: the site does not own its spire (%+v)", player, components.KinOf(e))
			}
		}
		d := New(1)
		d.Plan(s, 0)
		if n := logHas(o, "attack:egg_launcher") + logHas(o, "send:egg_launcher"); n != 0 {
			t.Fatalf("player %v: its own spire set upon: %v", player, o.log)
		}
		if hostileNear(s, 12) != nil {
			t.Errorf("player %v: the guard rung sees a hostile with only its own spire near", player)
		}
		yeti, err := factory.Create("yeti", 26, 20, 0)
		if err != nil {
			t.Skip("no yeti blueprint")
		}
		s.Level.AddEntity(yeti)
		d.Plan(s, 30)
		if logHas(o, "attack:yeti")+logHas(o, "send:yeti") == 0 {
			t.Errorf("player %v: orders %v: want the yeti hunted", player, o.log)
		}
		if logHas(o, "attack:egg_launcher")+logHas(o, "send:egg_launcher") != 0 {
			t.Errorf("player %v: its own spire set upon: %v", player, o.log)
		}
	}
}

// A rival hive's spire is still another settlement's: the player's hive
// may hunt it.
func TestHiveHuntsAnotherSettlementsSpire(t *testing.T) {
	s, o := hiveDirSite(t, []string{"scythe", "viner"}, 0, 0, "hunt")
	asPlayerHive(s)
	other, _ := factory.Create("egg_launcher", 22, 20, 0)
	components.KinOf(other).Settlement = hiveColony
	s.Level.AddEntity(other)
	if s.Owns(other) {
		t.Fatal("the player's hive owns a rival's spire")
	}
	New(1).Plan(s, 0)
	if logHas(o, "attack:egg_launcher") != 1 {
		t.Errorf("orders %v: want the rival's spire hunted", o.log)
	}
}

func setFaction(e *ecs.Entity, f string) {
	if e.HasComponent(rlcomponents.Description) {
		e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction = f
	}
}
