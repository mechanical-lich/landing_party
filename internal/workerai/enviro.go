package workerai

import (
	"slices"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The enviro outfit (enviro_outfit_plan.md): four armour pieces, helmet,
// suit, pants and boots, tagged enviro. A crew woken aboard wear uniform and
// keep their outfits in the suit locker, a store that takes the enviro
// pieces and nothing else, with no limit.
const (
	EnviroTag             = "enviro"
	EnviroLockerBlueprint = "enviro_locker"
)

// enviroSlots is the slots an outfit covers, in the order it goes on.
var enviroSlots = []rlcomponents.ItemSlot{rlcomponents.HeadSlot, rlcomponents.TorsoSlot, rlcomponents.LegsSlot, rlcomponents.FeetSlot}

// IsEnviroPiece reports whether item is a piece of the enviro outfit.
func IsEnviroPiece(item *ecs.Entity) bool {
	if item == nil || !item.HasComponent(rlcomponents.Armor) {
		return false
	}
	return slices.Contains(item.GetComponent(rlcomponents.Armor).(*rlcomponents.ArmorComponent).Tags, EnviroTag)
}

// IsEnviroLocker reports whether a container is a suit locker: it takes the
// enviro pieces and nothing else.
func IsEnviroLocker(sc *components.StorageComponent) bool {
	return sc != nil && slices.Contains(sc.AllowedTags, EnviroTag)
}

// itemSlot is the slot item is worn in ("" for none).
func itemSlot(item *ecs.Entity) rlcomponents.ItemSlot {
	if item == nil || !item.HasComponent(rlcomponents.Item) {
		return ""
	}
	return item.GetComponent(rlcomponents.Item).(*rlcomponents.ItemComponent).Slot
}

// worn is what inv wears in slot (nil for nothing).
func worn(inv *rlcomponents.InventoryComponent, slot rlcomponents.ItemSlot) *ecs.Entity {
	switch slot {
	case rlcomponents.HeadSlot:
		return inv.Head
	case rlcomponents.TorsoSlot:
		return inv.Torso
	case rlcomponents.LegsSlot:
		return inv.Legs
	case rlcomponents.FeetSlot:
		return inv.Feet
	}
	return nil
}

// inventoryOf is e's inventory, nil when it has none.
func inventoryOf(e *ecs.Entity) *rlcomponents.InventoryComponent {
	if e == nil || !e.HasComponent(rlcomponents.Inventory) {
		return nil
	}
	return e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
}

// WornEnviro is how many enviro pieces e wears (0 to 4).
func WornEnviro(e *ecs.Entity) int {
	inv := inventoryOf(e)
	if inv == nil {
		return 0
	}
	n := 0
	for _, slot := range enviroSlots {
		if IsEnviroPiece(worn(inv, slot)) {
			n++
		}
	}
	return n
}

// StowOutfit takes off every enviro piece e wears and puts it in sc,
// returning how many went in. A piece sc refuses stays worn. Each slot left
// empty takes back the best gear for it from e's bag (what suiting up put
// there).
func StowOutfit(e *ecs.Entity, sc *components.StorageComponent) int {
	inv := inventoryOf(e)
	if inv == nil || sc == nil {
		return 0
	}
	n := 0
	var freed []rlcomponents.ItemSlot
	for _, slot := range enviroSlots {
		item := worn(inv, slot)
		if !IsEnviroPiece(item) || !sc.Accepts(item) || !sc.HasRoom() {
			continue
		}
		inv.Unequip(slot) // into the bag first, then out of it
		if !sc.AddItem(item) {
			inv.Equip(item)
			continue
		}
		inv.RemoveItem(item)
		freed = append(freed, slot)
		n++
	}
	for _, slot := range freed {
		var best *ecs.Entity
		bestDef := -1
		for _, item := range inv.Bag {
			if itemSlot(item) != slot || !components.ItemIsGear(item) || IsEnviroPiece(item) {
				continue
			}
			def := 0
			if item.HasComponent(rlcomponents.Armor) {
				def = item.GetComponent(rlcomponents.Armor).(*rlcomponents.ArmorComponent).DefenseBonus
			}
			if def > bestDef {
				best, bestDef = item, def
			}
		}
		if best != nil {
			inv.Equip(best)
		}
	}
	return n
}

// enviroPieceFor is an enviro piece in sc worn in slot (nil for none).
func enviroPieceFor(sc *components.StorageComponent, slot rlcomponents.ItemSlot) *ecs.Entity {
	for _, item := range sc.Items {
		if IsEnviroPiece(item) && itemSlot(item) == slot {
			return item
		}
	}
	return nil
}

// SuitUpFrom has e put on, from sc, an enviro piece for every slot that has
// none, returning how many went on. What a piece displaces goes to e's bag.
func SuitUpFrom(e *ecs.Entity, sc *components.StorageComponent) int {
	inv := inventoryOf(e)
	if inv == nil || sc == nil {
		return 0
	}
	n := 0
	for _, slot := range enviroSlots {
		if IsEnviroPiece(worn(inv, slot)) {
			continue
		}
		want := enviroPieceFor(sc, slot)
		if want == nil {
			continue
		}
		if item := sc.TakeOne(want.Blueprint); item != nil {
			inv.Equip(item)
			n++
		}
	}
	return n
}

// canSuitFrom reports whether sc holds a piece for a slot e lacks.
func canSuitFrom(e *ecs.Entity, sc *components.StorageComponent) bool {
	inv := inventoryOf(e)
	if inv == nil {
		return false
	}
	for _, slot := range enviroSlots {
		if !IsEnviroPiece(worn(inv, slot)) && enviroPieceFor(sc, slot) != nil {
			return true
		}
	}
	return false
}

// closestOutfitStore is settlement's nearest container on level holding a
// piece e lacks (for Suit up).
func closestOutfitStore(level *world.Level, settlement string, e *ecs.Entity, x, y, z int) *ecs.Entity {
	var best *ecs.Entity
	bestD := 0
	eachStorage(level, settlement, func(s *ecs.Entity, sc *components.StorageComponent) {
		if !canSuitFrom(e, sc) {
			return
		}
		if d := storageDist(s, sc, x, y, z); best == nil || d < bestD {
			best, bestD = s, d
		}
	})
	return best
}

// closestOutfitReturn is where an outfit is hung up: settlement's nearest
// suit locker on level, else its nearest container that takes a worn piece
// and has room.
func closestOutfitReturn(level *world.Level, settlement string, e *ecs.Entity, x, y, z int) *ecs.Entity {
	inv := inventoryOf(e)
	var probe *ecs.Entity
	for _, slot := range enviroSlots {
		if item := worn(inv, slot); IsEnviroPiece(item) {
			probe = item
			break
		}
	}
	if probe == nil {
		return nil
	}
	var best, bestLocker *ecs.Entity
	bestD, bestLockerD := 0, 0
	eachStorage(level, settlement, func(s *ecs.Entity, sc *components.StorageComponent) {
		if !sc.Accepts(probe) || !sc.HasRoom() {
			return
		}
		d := storageDist(s, sc, x, y, z)
		if IsEnviroLocker(sc) {
			if bestLocker == nil || d < bestLockerD {
				bestLocker, bestLockerD = s, d
			}
		} else if best == nil || d < bestD {
			best, bestD = s, d
		}
	})
	if bestLocker != nil {
		return bestLocker
	}
	return best
}

// outfitTaskDone ends an outfit order, with a line for the player when the
// order could not be carried out.
func outfitTaskDone(entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent, why string) {
	if why != "" {
		CompleteTaskWithMessage(entity, wc.CurrentTask, why)
	} else {
		wc.CurrentTask.Complete()
	}
	wc.CurrentTask = nil
	wc.ApproachFailTicks = 0
	aiMemory.State = "idle"
}

// handleOutfitTask carries out Suit up (on) or Stow outfit (off): a walk to
// the store, then the whole outfit on or off there.
func handleOutfitTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent, on bool) {
	settlement := entity.GetComponent(components.Settlement).(*components.SettlementComponent).Name
	pc := entity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	var store *ecs.Entity
	if on {
		if WornEnviro(entity) == len(enviroSlots) {
			outfitTaskDone(entity, wc, aiMemory, "")
			return
		}
		store = closestOutfitStore(level, settlement, entity, pc.GetX(), pc.GetY(), pc.GetZ())
		if store == nil {
			outfitTaskDone(entity, wc, aiMemory, "No enviro outfit in store") // DRAFT
			return
		}
	} else {
		if WornEnviro(entity) == 0 {
			outfitTaskDone(entity, wc, aiMemory, "")
			return
		}
		store = closestOutfitReturn(level, settlement, entity, pc.GetX(), pc.GetY(), pc.GetZ())
		if store == nil {
			outfitTaskDone(entity, wc, aiMemory, "Nowhere to stow the outfit") // DRAFT
			return
		}
	}
	spc := store.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if rlai.WithinRange(pc.GetX(), pc.GetY(), pc.GetZ(), spc.GetX(), spc.GetY(), spc.GetZ(), 1, 1, 0) {
		sc := store.GetComponent(components.Storage).(*components.StorageComponent)
		if on {
			SuitUpFrom(entity, sc)
		} else {
			StowOutfit(entity, sc)
		}
		outfitTaskDone(entity, wc, aiMemory, "")
		return
	}
	moved, found := MoveTowardsTarget(level, entity, spc.GetX(), spc.GetY(), spc.GetZ())
	if moved {
		wc.ApproachFailTicks = 0
		return
	}
	wc.ApproachFailTicks++
	if !found || wc.ApproachFailTicks >= maxApproachFailTicks {
		outfitTaskDone(entity, wc, aiMemory, "Can't reach the suit locker") // DRAFT
	}
}

// FillEmptyFrom has e put on, from sc, an enviro piece in every outfit slot
// that is empty, returning how many went on (beaming down in enviro gear:
// the owner, 2026-12-20, decision 9). Armour already worn stays on; a slot
// with no piece left in sc stays empty, and the pieces not put on stay in
// sc.
func FillEmptyFrom(e *ecs.Entity, sc *components.StorageComponent) int {
	inv := inventoryOf(e)
	if inv == nil || sc == nil {
		return 0
	}
	n := 0
	for _, slot := range enviroSlots {
		if worn(inv, slot) != nil {
			continue
		}
		want := enviroPieceFor(sc, slot)
		if want == nil {
			continue
		}
		if item := sc.TakeOne(want.Blueprint); item != nil {
			inv.Equip(item)
			n++
		}
	}
	return n
}
