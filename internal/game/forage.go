package game

import (
	"image/color"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// Materials stage 1 (docs/brainstorm/materials_plan.md;
// docs/developer/materials.md): wild plants drop what they are (trees wood,
// fruit trees fruit) and are gathered by the forage order; the hive and the
// autonz turn what they gather into biomass in their stores (decisions 4
// and 8).

// convertEvery is how often (ticks) a level's stores make their direct
// conversion.
const convertEvery = 10

// stepConversions turns what a settlement's stores hold into what its
// doctrine converts it to (settlement converts: the hive's wood and fruit
// into biomass), unit for unit. From the live and the background step.
func (s *MainState) stepConversions() {
	if s.level == nil || s.tick%convertEvery != 0 {
		return
	}
	cache := map[string]map[string]string{}
	for _, e := range s.level.Entities {
		if e == nil || !e.HasComponent(components.Storage) {
			continue
		}
		sc := e.GetComponent(components.Storage).(*components.StorageComponent)
		if sc.OwnedBy == "" {
			continue
		}
		conv, ok := cache[sc.OwnedBy]
		if !ok {
			conv = s.settlementConverts(sc.OwnedBy)
			cache[sc.OwnedBy] = conv
		}
		if len(conv) > 0 {
			convertStored(sc, conv)
		}
	}
	// What the settlement's own workers carry converts too (materials stage
	// 2): a viner foraging alien flora holds fibre where it held biomass, and
	// a hive body eats biomass from its bag, so the hive digests what it
	// carries as well as what it stores (decision 8: nothing is lost on the
	// way home).
	for _, e := range s.level.Entities {
		if e == nil || !e.HasComponent(components.Worker) || !e.HasComponent(components.Settlement) ||
			!e.HasComponent(rlcomponents.Inventory) || e.HasComponent(rlcomponents.Dead) {
			continue
		}
		name := e.GetComponent(components.Settlement).(*components.SettlementComponent).Name
		conv, ok := cache[name]
		if !ok {
			conv = s.settlementConverts(name)
			cache[name] = conv
		}
		if len(conv) > 0 {
			convertCarried(e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent),
				e.GetComponent(components.Worker).(*components.WorkerComponent), conv)
		}
	}
}

// convertCarried converts the material stacks in inv's bag by conv, each
// stack in place, unit for unit; a drop-off under way follows the stack.
func convertCarried(inv *rlcomponents.InventoryComponent, wc *components.WorkerComponent, conv map[string]string) {
	for i, it := range inv.Bag {
		if it == nil || !it.HasComponent(components.Material) {
			continue
		}
		to, ok := conv[it.Blueprint]
		if !ok || to == it.Blueprint {
			continue
		}
		n := max(it.GetComponent(components.Material).(*components.MaterialComponent).Quantity, 1)
		e, err := factory.Create(to, 0, 0, 0)
		if err != nil || !e.HasComponent(components.Material) {
			continue
		}
		e.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n
		inv.Bag[i] = e
		if wc.DropOffItem == it {
			wc.DropOffItem = e
		}
	}
}

// settlementConverts is settlement name's conversion: the player's
// doctrine's for the player's own settlement, a faction's doctrine's for
// its ("hive:<loc>"), nil for none.
func (s *MainState) settlementConverts(name string) map[string]string {
	var ds *campaign.DoctrineSettlement
	if name == s.colonyName() {
		ds = s.doctrineSettlement()
	} else if strings.Contains(name, ":") {
		ds = settlementBlock(name)
	}
	if ds == nil {
		return nil
	}
	return ds.Converts
}

// convertStored converts sc's own items by conv. What does not fit (a full
// store refusing the new stack) stays as it was, to convert on a later
// step.
func convertStored(sc *components.StorageComponent, conv map[string]string) {
	for i := 0; i < len(sc.Items); i++ {
		it := sc.Items[i]
		to, ok := conv[it.Blueprint]
		if !ok || to == it.Blueprint {
			continue
		}
		n := 1
		if it.HasComponent(components.Material) {
			n = max(it.GetComponent(components.Material).(*components.MaterialComponent).Quantity, 1)
		}
		sc.Items = append(sc.Items[:i], sc.Items[i+1:]...)
		got := addToStorage(sc, to, n)
		if got >= n {
			i--
			continue
		}
		// The part that did not fit goes back as it was.
		if it.HasComponent(components.Material) {
			it.GetComponent(components.Material).(*components.MaterialComponent).Quantity = n - got
		}
		sc.Items = append(sc.Items[:i], append([]*ecs.Entity{it}, sc.Items[i:]...)...)
	}
}

// forageHint is the default cursor's hint over a wild plant: who gathers
// it and what it gives. DRAFT.
func forageHint(e *ecs.Entity) string {
	what := ""
	if e.HasComponent(components.Drops) {
		var names []string
		for _, bp := range e.GetComponent(components.Drops).(*components.DropsComponent).Items {
			n := itemDisplayName(bp)
			if !containsStr(names, n) {
				names = append(names, n)
			}
		}
		what = strings.Join(names, ", ")
	}
	if what == "" {
		return "Order a Labourer to gather this." // DRAFT
	}
	return "Order a Labourer to gather this: " + what + "." // DRAFT
}

// itemDisplayName is a blueprint's Description name, or the blueprint.
func itemDisplayName(bp string) string {
	e, err := factory.Create(bp, 0, 0, 0)
	if err != nil || !e.HasComponent(rlcomponents.Description) {
		return bp
	}
	return e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
}

// leaveGathered puts a foraged plant's gathered look (its Choppable's
// Gathered blueprint: a stump, a picked fruit tree) where it stood, its
// regrowth counted from now by the campaign clock.
func leaveGathered(level *world.Level, plant *ecs.Entity) {
	if !components.IsForageable(plant) {
		return
	}
	bp := plant.GetComponent(components.Choppable).(*components.ChoppableComponent).Gathered
	x, y, z, ok := entityXYZ(plant)
	if bp == "" || !ok {
		return
	}
	e, err := factory.Create(bp, x, y, z)
	if err != nil {
		return
	}
	if g := components.GatheredOf(e); g != nil && g.RegrowInto != "" {
		g.ReadyAt = gatherNow(level) + g.RegrowDays*lives.TicksPerDay
	}
	level.AddEntity(e)
}

// gatherNow is the clock regrowth counts by: the campaign's (lives.Now),
// else the level's own tick (a level with no campaign).
func gatherNow(level *world.Level) int {
	if lives.Now != nil {
		return lives.Now()
	}
	return int(level.Tick)
}

// regrowEvery is how often (ticks) a level's gathered plants are checked
// for regrowth.
const regrowEvery = 150

// stepRegrowth turns a gathered plant whose time has come back into the
// plant it was (a picked fruit tree into a fruit tree, a stump into its
// tree), where its ground is still natural (spawnables.go, naturalGround):
// never on a player's or a faction's built floor. By the campaign
// clock, so a level frozen or in the background catches up when it next
// steps.
func (s *MainState) stepRegrowth() {
	if s.level == nil || s.tick%regrowEvery != 0 {
		return
	}
	now := gatherNow(s.level)
	var ready []*ecs.Entity
	for _, list := range [][]*ecs.Entity{s.level.StaticEntities, s.level.Entities} {
		for _, e := range list {
			if g := components.GatheredOf(e); g != nil && g.RegrowInto != "" && now >= g.ReadyAt {
				ready = append(ready, e)
			}
		}
	}
	for _, e := range ready {
		x, y, z, ok := entityXYZ(e)
		if !ok {
			continue
		}
		if !naturalGround(s.level, x, y, z) {
			continue // built over (a floor, the hive's resin): it stays as it is
		}
		grown, err := factory.Create(components.GatheredOf(e).RegrowInto, x, y, z)
		if err != nil {
			continue
		}
		s.level.RemoveEntity(e)
		s.level.AddEntity(grown)
	}
}

// resourceIcons caches the resource bar's slot icons (gui.ResourceIcon).
var resourceIcons = map[string]*minui.Icon{}

func init() { gui.ResourceIcon = resourceIcon }

// resourceIcon is a resource bar slot's icon: its item's sprite (the food
// slot shows a meal's), nil for a slot that is no item (the hive's brood).
func resourceIcon(id string) *minui.Icon {
	if icon, ok := resourceIcons[id]; ok {
		return icon
	}
	bp := id
	if id == "food" {
		bp = "meal"
	}
	var icon *minui.Icon
	if e, err := factory.Create(bp, 0, 0, 0); err == nil && e.HasComponent(rlcomponents.Item) && e.HasComponent(components.Appearance) {
		ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
		size := ac.SpriteSize
		if size <= 0 {
			size = 16
		}
		icon = minui.NewIcon(ac.Resource, ac.SpriteX, ac.SpriteY, size, size)
		icon.Tint = color.RGBA{ac.R, ac.G, ac.B, 255}
	}
	resourceIcons[id] = icon
	return icon
}
