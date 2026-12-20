package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/mechanical-lich/landing_party/internal/chatter"
	"github.com/mechanical-lich/landing_party/internal/combat"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/effect"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlentity"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// stepWorld advances the simulation by exactly one round. It is the body that
// used to live inline in Update()'s real-time block, factored out so Rogue
// mode can drive it manually.
func (s *MainState) stepWorld() {
	s.tick++
	s.level.Tick = uint64(s.tick)
	s.gm.Update(s.scenario)
	s.systemManager.UpdateSystems(s.level)
	for _, entity := range s.level.Entities {
		if entity == nil {
			continue
		}
		if entity.HasComponent(rlcomponents.Inanimate) {
			continue
		}
		s.systemManager.UpdateSystemsForEntity(s.level, entity)
	}
	s.cleanUpSystem.Update(s.level)
	// Dispatch this planet's simulation events (kills, structures, research)
	// to its own per-level listeners now that the tick's systems have run.
	if s.level.Events != nil {
		s.level.Events.HandleQueue()
	}
	s.stepDirector()
	s.stepFactionDirectors()
	s.stepWildPatches()
	s.linkPlayerPockets()
	s.stepHull()
	s.stepFamily()      // colonist lives, stage 4
	s.stepFarms()       // farming, stage 1
	s.stepPens()        // farming, stage 3: pens and kept animals
	s.stepGrazers()     // farming, stage 4: wild grazers amble (grazers.go)
	s.stepPhotoPools()  // the hive's photosynthesis pools (photo_pool.go)
	s.stepConversions() // materials, stage 1: the hive's and autonz' stores
	s.stepRegrowth()    // materials: picked fruit trees grow their fruit back
	s.stepSpawnables()  // the biomes' plants and wildlife (spawnables.go)
	s.stepReactors()    // materials, stage 3: a reactor glows while worked
	s.collectDatapads()
	effect.GetEffectManager().Update()
	// A quest target may have just died during cleanup — resolve immediately
	// rather than waiting for the periodic tick (which barely advances in
	// Rogue mode), so the quest completes the moment the kill lands.
	if s.forceQuestEval {
		s.forceQuestEval = false
		s.evaluateQuests()
	}
}

// stepBackground advances this level one tick using only the logic/AI systems
// (no rendering — Lighting, FOV, Emote), for ticking a non-live level like The
// Ship while the player is planetside or on the Star Map. Its per-level event
// bus and cleanup still run; datapads/effects/quest-eval (live-view concerns)
// are skipped. See docs/developer/the_ship.md.
func (s *MainState) stepBackground() {
	if s.level == nil {
		return
	}
	s.level.Background = true
	chatter.SetBackground(true)
	defer func() {
		s.level.Background = false
		chatter.SetBackground(false)
	}()
	s.tick++
	s.level.Tick = uint64(s.tick)
	s.gm.Update(s.scenario) // no-op on the ship (suppressSpawns, no scenario)
	s.bgSystemManager.UpdateSystems(s.level)
	for _, entity := range s.level.Entities {
		if entity == nil || entity.HasComponent(rlcomponents.Inanimate) {
			continue
		}
		s.bgSystemManager.UpdateSystemsForEntity(s.level, entity)
	}
	s.cleanUpSystem.Update(s.level)
	if s.level.Events != nil {
		s.level.Events.HandleQueue()
	}
	s.stepDirector()
	s.stepFactionDirectors()
	s.stepWildPatches()
	s.linkPlayerPockets()
	s.stepHull()
	s.stepFamily()      // colonist lives, stage 4
	s.stepFarms()       // farming, stage 1
	s.stepPens()        // farming, stage 3: pens and kept animals
	s.stepGrazers()     // farming, stage 4: wild grazers amble (grazers.go)
	s.stepPhotoPools()  // the hive's photosynthesis pools (photo_pool.go)
	s.stepConversions() // materials, stage 1: the hive's and autonz' stores
	s.stepRegrowth()    // materials: picked fruit trees grow their fruit back
	s.stepSpawnables()  // the biomes' plants and wildlife (spawnables.go)
	s.stepReactors()    // materials, stage 3: a reactor glows while worked
	s.advanceClock()
	if s.tick%30 == 0 {
		s.purgeCompletedTasks()
		s.loreUpkeep()
	}
}

// advancePlayerTurn is called after the player commits an action in Rogue
// mode. It advances the world by the controlled colonist's full recharge
// period so every other entity recharges by exactly that amount and faster
// entities get proportionally more turns.
func (s *MainState) advancePlayerTurn() {
	rounds := 1
	if s.rogueEntity != nil && s.rogueEntity.HasComponent(rlcomponents.Initiative) {
		ic := s.rogueEntity.GetComponent(rlcomponents.Initiative).(*rlcomponents.InitiativeComponent)
		period := ic.DefaultValue
		if ic.OverrideValue > 0 {
			period = ic.OverrideValue
		}
		rounds = period // the speed keys do not apply to a turn-based world
		if rounds < 1 {
			rounds = 1
		}
	}
	for i := 0; i < rounds; i++ {
		s.stepWorld()
		// Rounds of the turn-based world are live ticks: the rest of it keeps pace.
		if s.wm != nil {
			s.wm.TickBackground(s)
		}
	}
}

// rogueKeyActive returns true on the first frame a key is pressed and again
// after RogueKeyRepeatDelay frames, then every RogueKeyRepeatInterval frames.
func (s *MainState) rogueKeyActive(key ebiten.Key) bool {
	d := inpututil.KeyPressDuration(key)
	if d == 1 {
		return true
	}
	delay := config.Global().RogueKeyRepeatDelay
	interval := config.Global().RogueKeyRepeatInterval
	if delay <= 0 {
		delay = 20
	}
	if interval <= 0 {
		interval = 4
	}
	return d >= delay && (d-delay)%interval == 0
}

// rogueComputePath recomputes roguePath from the colonist's current position
// to the move target and stores the tile coordinates for rendering.
func (s *MainState) rogueComputePath() {
	s.roguePath = s.roguePath[:0]
	if s.rogueEntity == nil {
		return
	}
	pc := s.rogueEntity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	sx, sy, sz := pc.GetX(), pc.GetY(), pc.GetZ()
	fromTile := s.level.GetTilePtr(sx, sy, sz)
	toTile := s.level.GetTilePtr(s.rogueMoveTargetX, s.rogueMoveTargetY, s.rogueMoveTargetZ)
	if fromTile == nil || toTile == nil {
		return
	}
	steps := fspath.GetPossiblePathForEntity(s.level, s.rogueEntity, fromTile, toTile, nil)
	if len(steps) < 2 {
		return
	}
	for _, idx := range steps[1:] { // skip index 0 (current tile)
		t := s.level.Level.GetTilePtrIndex(idx)
		x, y, _ := t.Coords()
		s.roguePath = append(s.roguePath, [2]int{x, y})
	}
}

// rogueStepToward takes one pathfound step toward (tx,ty,tz) and advances
// the player turn. Clears the move target if arrived or no path exists.
func (s *MainState) rogueStepToward(tx, ty, tz int) {
	ent := s.rogueEntity
	if s.rogueDown() {
		return
	}
	pc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	sx, sy, sz := pc.GetX(), pc.GetY(), pc.GetZ()
	if sx == tx && sy == ty && sz == tz {
		s.rogueMoveActive = false
		return
	}
	fromTile := s.level.GetTilePtr(sx, sy, sz)
	toTile := s.level.GetTilePtr(tx, ty, tz)
	if fromTile == nil || toTile == nil {
		s.rogueMoveActive = false
		return
	}
	steps := fspath.GetPossiblePathForEntity(s.level, ent, fromTile, toTile, nil)
	if len(steps) < 2 {
		s.rogueMoveActive = false
		return
	}
	next := s.level.Level.GetTilePtrIndex(steps[1])
	nx, ny, _ := next.Coords()
	dx, dy := nx-sx, ny-sy
	if s.rogueAct(dx, dy) {
		s.advancePlayerTurn()
	}
	// Re-read position after move; clear target if arrived, otherwise refresh path.
	pc2 := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if pc2.GetX() == tx && pc2.GetY() == ty {
		s.rogueMoveActive = false
		s.roguePath = s.roguePath[:0]
	} else {
		s.rogueComputePath()
	}
}

// enterRogueMode hands direct control of the given colonist to the player.
func (s *MainState) enterRogueMode(ent *ecs.Entity) {
	if !s.ordersHere() || !components.IsColonyWorker(ent, s.colonyName()) || !ent.HasComponent(rlcomponents.Position) {
		return
	}
	if workerai.IsDown(ent) {
		message.AddMessage(rlentity.GetName(ent) + " is down and cannot be taken in hand.") // DRAFT
		return
	}
	wc := ent.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
		wc.CurrentTask.ReQueue()
	}
	wc.CurrentTask = nil
	wc.RogueControlled = true
	wc.RogueExtract = nil
	if ent.HasComponent(rlcomponents.AIMemory) {
		ent.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State = "idle"
	}

	s.rogueEntity = ent
	s.followEntity = ent
	s.CursorMode = gui.CursorModeRogue
	s.guiManager.CloseModal("colonistModal")
	s.guiManager.SetSidebarVisible(false)
	s.guiManager.ShowRogueExit()
	s.guiManager.SetSelectionLabel("Rogue Mode — "+rlentity.GetName(ent),
		"WASD move/attack/dig.  Click to fire.  X to exit.")
	message.AddMessage("Now controlling " + rlentity.GetName(ent) + ".")
}

// exitRogueMode returns the controlled colonist to autonomous work.
func (s *MainState) exitRogueMode() {
	if s.rogueEntity != nil && s.rogueEntity.HasComponent(components.Worker) {
		wc := s.rogueEntity.GetComponent(components.Worker).(*components.WorkerComponent)
		wc.RogueControlled = false
		wc.RogueExtract = nil
		if s.rogueEntity.HasComponent(rlcomponents.AIMemory) {
			s.rogueEntity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State = "idle"
		}
		message.AddMessage(rlentity.GetName(s.rogueEntity) + " resumed normal duties.")
	}
	s.rogueEntity = nil
	s.followEntity = nil
	s.rogueMoveActive = false
	s.roguePath = s.roguePath[:0]
	s.CursorMode = gui.CursorModeDefault
	s.guiManager.SetSidebarVisible(true)
	s.guiManager.HideRogueExit()
	s.guiManager.SetSelectionLabel("", "")
}

// handleRogueKeys processes player input while a colonist is controlled.
func (s *MainState) handleRogueKeys() {
	if s.rogueEntity == nil {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyX) {
		s.exitRogueMode()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyP) {
		if s.roguePickup() {
			s.advancePlayerTurn()
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		if s.rogueStair(1) {
			s.advancePlayerTurn()
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		if s.rogueStair(-1) {
			s.advancePlayerTurn()
		}
		return
	}
	dx, dy := 0, 0
	switch {
	case s.rogueKeyActive(ebiten.KeyW):
		dy = -1
	case s.rogueKeyActive(ebiten.KeyS):
		dy = 1
	case s.rogueKeyActive(ebiten.KeyA):
		dx = -1
	case s.rogueKeyActive(ebiten.KeyD):
		dx = 1
	}
	if dx != 0 || dy != 0 {
		s.rogueMoveActive = false
		if s.rogueAct(dx, dy) {
			s.advancePlayerTurn()
		}
	}
}

// rogueAct resolves a directional command into move / bump-attack / dig / mine
// against the destination tile. Returns true if a turn was consumed.
func (s *MainState) rogueAct(dx, dy int) bool {
	ent := s.rogueEntity
	if s.rogueDown() {
		return false
	}
	pc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	tx, ty, tz := pc.GetX()+dx, pc.GetY()+dy, pc.GetZ()

	// Bump to attack: hostile entity with health on the destination tile.
	if target := s.level.GetEntityAt(tx, ty, tz); components.IsDefaultAttackTarget(target) {
		rlentity.Face(ent, dx, dy)
		combat.MeleeAttack(s.level, ent, tx, ty, tz)
		return true
	}

	// Bump to dig / mine: solid Middle slot on the destination tile.
	tileI := s.level.GetTileAt(tx, ty, tz)
	if tileI != nil {
		tile := tileI.(*world.Tile)
		if !tile.Middle.IsEmpty() {
			def := world.TileDefinitions[tile.Middle.Type]
			mining := def.Name == "ore_deposit" || def.Name == "crystal_vein" || def.Name == "radioactive_ore"
			if mining || def.Solid {
				rlentity.Face(ent, dx, dy)
				s.rogueExtract(tx, ty, tz, tile, mining)
				return true
			}
		}
	}

	// Otherwise move — swapping with a friendly colonist if one is in the way.
	ent.GetComponent(components.Worker).(*components.WorkerComponent).RogueExtract = nil
	if s.rogueSwap(tx, ty, tz) {
		rlentity.Face(ent, dx, dy)
		return true
	}
	rlentity.HandleMovement(s.level, ent, dx, dy, 0)
	// Footstep for the player's step, by the destination floor's material.
	npc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	s.level.EmitSoundClip(npc.GetX(), npc.GetY(), npc.GetZ(), 2, world.SoundTagFootstep,
		components.FootstepClipKey(s.level.FloorMaterialAt(npc.GetX(), npc.GetY(), npc.GetZ())), ent)
	return true
}

// rogueSwap exchanges positions with a friendly same-settlement colonist
// occupying the destination tile, mirroring the autonomous colonist swap.
// Returns true if a swap happened.
func (s *MainState) rogueSwap(tx, ty, tz int) bool {
	ent := s.rogueEntity
	blocker := s.level.GetSolidEntityAt(tx, ty, tz)
	if blocker == nil || blocker == ent {
		return false
	}
	if !blocker.HasComponent(components.Worker) || !blocker.HasComponent(components.Settlement) ||
		!ent.HasComponent(components.Settlement) {
		return false
	}
	if ent.GetComponent(components.Settlement).(*components.SettlementComponent).Name !=
		blocker.GetComponent(components.Settlement).(*components.SettlementComponent).Name {
		return false
	}
	pc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	myX, myY, myZ := pc.GetX(), pc.GetY(), pc.GetZ()
	s.level.PlaceEntity(tx, ty, tz, ent)
	s.level.PlaceEntity(myX, myY, myZ, blocker)
	if blocker.HasComponent(rlcomponents.AIMemory) {
		blocker.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).CurrentSteps = nil
	}
	return true
}

// roguePickup picks up an item lying on the controlled colonist's tile.
// Returns true if an item was taken (a turn was consumed).
func (s *MainState) roguePickup() bool {
	ent := s.rogueEntity
	if !ent.HasComponent(rlcomponents.Inventory) {
		return false
	}
	pc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	item := s.level.GetEntityAt(pc.GetX(), pc.GetY(), pc.GetZ())
	if item == nil || !item.HasComponent(rlcomponents.Item) {
		return false
	}
	workerai.PickupItemFromTile(s.level, ent, pc.GetX(), pc.GetY(), pc.GetZ())
	return true
}

// rogueStair moves the controlled colonist up (dz>0) or down (dz<0) a level,
// but only while standing on a matching stair tile. Returns true if a turn
// was consumed.
func (s *MainState) rogueStair(dz int) bool {
	ent := s.rogueEntity
	pc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	tileI := s.level.GetTileAt(pc.GetX(), pc.GetY(), pc.GetZ())
	if tileI == nil {
		return false
	}
	tile := tileI.(*world.Tile)
	if tile.Middle.IsEmpty() {
		return false
	}
	def := world.TileDefinitions[tile.Middle.Type]
	if dz > 0 && !def.StairsUp {
		return false
	}
	if dz < 0 && !def.StairsDown {
		return false
	}
	rlentity.HandleMovement(s.level, ent, 0, 0, dz)
	return true
}

// rogueExtract accumulates dig/mine progress against a tile, clearing it (and
// dropping ore when mining) once enough bumps have landed.
func (s *MainState) rogueExtract(tx, ty, tz int, tile *world.Tile, mining bool) {
	wc := s.rogueEntity.GetComponent(components.Worker).(*components.WorkerComponent)
	pc := s.rogueEntity.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)

	rp := wc.RogueExtract
	if rp == nil || rp.X != tx || rp.Y != ty || rp.Z != tz || rp.Mining != mining {
		required := 5
		if mining {
			required = 50
		}
		rp = &components.RogueExtractProgress{X: tx, Y: ty, Z: tz, Required: required, Mining: mining}
		wc.RogueExtract = rp
	}
	rp.Progress++

	// Mining yields ore every 10 bumps so partial work isn't wasted.
	if mining && rp.Progress%10 == 0 {
		var blueprint string
		switch world.TileDefinitions[tile.Middle.Type].Name {
		case "ore_deposit":
			blueprint = "metal_ore"
		case "crystal_vein":
			blueprint = "crystal"
		case "radioactive_ore":
			blueprint = "radioactive_material"
		}
		if blueprint != "" {
			if ore, err := factory.Create(blueprint, pc.GetX(), pc.GetY(), pc.GetZ()); err == nil {
				s.level.AddEntity(ore)
				if s.MainSettlement != nil {
					s.MainSettlement.Tasks.AddTask(&task.Task{
						Action: task_requests.RetrieveAction,
						Data:   task_requests.RetrieveRequest{Item: ore},
						X:      pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
					})
				}
			}
		}
	}

	if rp.Progress >= rp.Required {
		tile.Radiation = 0
		s.level.ClearMiddle(tx, ty, tz)
		s.level.InvalidateSunColumn(tx, ty)
		wc.RogueExtract = nil
		if mining {
			message.AddMessage("Mined out deposit.")
		} else {
			message.AddMessage("Dug out tile.")
		}
	}
}

// rogueFire fires the controlled colonist's equipped ranged weapon at a tile.
func (s *MainState) rogueFire(tx, ty int) {
	ent := s.rogueEntity
	if !ent.HasComponent(rlcomponents.Inventory) {
		return
	}
	pc := ent.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	inv := ent.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	var weapon *ecs.Entity
	for _, item := range []*ecs.Entity{inv.LeftHand, inv.RightHand} {
		if item != nil && item.HasComponent(rlcomponents.Weapon) {
			if item.GetComponent(rlcomponents.Weapon).(*rlcomponents.WeaponComponent).Ranged {
				weapon = item
				break
			}
		}
	}
	if weapon == nil {
		return
	}
	rlentity.Face(ent, tx-pc.GetX(), ty-pc.GetY())
	if combat.Shoot(s.level, ent, tx, ty, pc.GetZ(), weapon) {
		s.advancePlayerTurn()
	}
}

// rogueDown: the controlled person went down with a grave wound (wounds
// stage 1): control ends, and they lie where they are.
func (s *MainState) rogueDown() bool {
	if s.rogueEntity == nil || !workerai.IsDown(s.rogueEntity) {
		return false
	}
	s.rogueMoveActive = false
	s.exitRogueMode()
	return true
}
