package components

import (
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

type WorkerComponent struct {
	Role        string
	CurrentTask *task.Task
	// InteractTicks holds the worker at an interaction (pickup/dropoff) for a
	// few ticks so its work animation has time to play. The handlers increment
	// it while at the target and reset it on completion.
	InteractTicks int
	// ApproachFailTicks counts consecutive ticks a worker has failed to advance
	// toward an equip/unequip task's storage container. When it crosses the
	// cancel threshold the task is abandoned (with a message) so a worker whose
	// storage is walled off doesn't stay pinned to it forever. Reset on progress.
	ApproachFailTicks int
	// DropOffTicks counts the ticks of the current drop-off. Workers crowding
	// a container with one free side swap places forever, each step counting
	// as progress; past a cap the drop-off is given up whatever the moves
	// (workerai.HandleDropOffState). Reset when the worker is idle.
	DropOffTicks int
	// IdleTicks counts a person's idle turns on shift with work queued that
	// their job does not take (colonist lives: they rethink their job).
	IdleTicks int `json:"-"`
	// TableTries counts a person's failed steps toward a dining table.
	TableTries int `json:"-"`
	// LifeTurns counts a person's turns (their every-third-turn chores).
	LifeTurns int `json:"-"`
	// MedicDay is the star date + 1 a person last rethought their job
	// because the hurt had no Medic (wounds stage 1): once a day.
	MedicDay int `json:"-"`
	// PostDay is the star date + 1 a person last rethought their job
	// because a ship's post wanted someone (ship_stations_plan.md, stage
	// 2a): once a day.
	PostDay int `json:"-"`
	// Post is the station a person stands at on shift, its blueprint and
	// tile (ship_stations_plan.md, stage 2a): set as they reach it, read
	// while they still stand beside it. Not saved: they walk back.
	Post                string `json:"-"`
	PostX, PostY, PostZ int    `json:"-"`
	// PostsOut are posts with no way there (behind rubble), passed over
	// until bedtime. Not saved.
	PostsOut [][3]int `json:"-"`
	// AirlockWait counts a person's turns waiting at an airlock for
	// AirlockWhy; Airlocked is that they did this turn
	// (workerai/airlock_use.go). Not saved: they look again.
	AirlockWait    int    `json:"-"`
	AirlockWhy     string `json:"-"`
	Airlocked      bool   `json:"-"`
	LastTaskAction task.TaskAction
	// AvailableTasks is the blueprint-level cap on what this worker is ever
	// capable of doing — the universe of toggles shown in the colonist
	// modal, AND the upper bound enforced at task-pick time. Empty = no
	// cap (all FilterableActions are available). Robots set this to scope
	// their chassis (e.g. excavator -> dig, mine); colonists leave it empty.
	AvailableTasks []task.TaskAction
	// AllowedTasks is the player's current per-worker filter — a subset of
	// AvailableTasks (or of all FilterableActions when AvailableTasks is
	// empty). nil means "no per-worker filter set"; for capped workers the
	// effective accept list defaults to AvailableTasks in that case.
	AllowedTasks []task.TaskAction
	// SwapCooldown prevents a displaced colonist from being swapped again
	// immediately, avoiding oscillation in tight corridors.
	SwapCooldown int
	// Displaced counts down the turns since this worker was swapped back or
	// moved aside for someone; while it runs they displace nobody in turn
	// (workerai.justDisplaced). Not saved: a few turns of walking.
	Displaced int `json:"-"`
	// NoSuitTurns counts down the turns since this worker found no way to a
	// space suit: until then vacuum work is left to others
	// (workerai.canTakeVacuum). Not saved: they try again.
	NoSuitTurns int `json:"-"`
	// WorkCarry accumulates the sub-unit remainder of stat-scaled task progress
	// (see workerai.workStep). A worker advancing a task at e.g. 1.3 steps/tick
	// banks the 0.3 here so fractional speed bonuses aren't lost to truncation.
	WorkCarry float64
	// WorkMult multiplies the worker's work rate (an evolve upgrade: the
	// hive's drone vigour); 0 is 1.
	WorkMult float64 `json:",omitempty"`
	// MineMult multiplies its mining work rate only (the greys' salvage rigs:
	// a develop effect); 0 is 1.
	MineMult float64 `json:",omitempty"`
	// DigMult multiplies its digging work rate only (the greys' tunnelling;
	// a type's dig); 0 is 1.
	DigMult float64 `json:",omitempty"`
	// FarmMult multiplies its farm work (tending and harvesting a vat) only
	// (the green thumb trait: farming_plan.md).
	FarmMult float64 `json:",omitempty"`
	// Bore: a dig it finishes carries on Bore-1 tiles straight through rock
	// (the greys' tunnelling bore; a type's bore); 0 or 1 is none.
	Bore int `json:",omitempty"`
	// DropOffItem is the specific inventory item to deposit when entering the
	// "dropoff" state. Cleared after deposit.
	DropOffItem *ecs.Entity
	// DropOffDestEntity, when non-nil, is the specific storage container the
	// dropoff state must deposit into. When nil the destination is a ground
	// tile at (DropOffX, DropOffY, DropOffZ); the item is placed on the tile
	// (and Worker-bearing entities are deployed into the settlement).
	DropOffDestEntity *ecs.Entity
	DropOffX          int
	DropOffY          int
	DropOffZ          int
	// GatherList is what the worker still needs to fetch for CurrentTask,
	// blueprint -> remaining quantity. Rebuilt when the task starts gathering;
	// entries drop out as items land in the bag. Transient: a loaded worker
	// re-plans on its next tick.
	GatherList map[string]int `json:"-"`
	// GatherTarget is the container the worker is currently walking to, or nil
	// when it needs to pick the next hop. Transient, like GatherList.
	GatherTarget *ecs.Entity `json:"-"`
	// ReturnRetryTicks holds off returning carried materials to storage after an
	// attempt found no room or no way there, counted down while idle.
	ReturnRetryTicks int `json:"-"`
	// LoggedUnassignable records that this worker already logged having no
	// assignable task, so the line prints once per stretch rather than per tick.
	LoggedUnassignable bool `json:"-"`
	// SelfDefend causes the worker to counter-attack when struck, if they have
	// not already used their turn this tick. Defaults to true.
	SelfDefend bool
	// Rooted: the worker never walks or is swapped aside (the hive's
	// Mother Plant, a doctrine type's rooted); it fights what comes into
	// range of where it stands.
	Rooted bool `json:",omitempty"`
	// RogueControlled is true while the player is directly puppeting this
	// colonist in Rogue mode. The worker AI is skipped entirely; the colonist
	// only acts in response to player input.
	RogueControlled bool
	// RogueExtract holds transient dig/mine progress while the player bumps a
	// tile in Rogue mode. Reset when the target tile changes or is cleared.
	RogueExtract *RogueExtractProgress
}

// RogueExtractProgress tracks how far a player-controlled dig or mine has
// progressed against a specific tile.
type RogueExtractProgress struct {
	X, Y, Z  int
	Progress int
	Required int
	Mining   bool // true = mine (ore), false = dig
}

func (w *WorkerComponent) GetType() ecs.ComponentType { return Worker }

// IsTaskAvailable reports whether action is in the worker's chassis cap.
// Empty AvailableTasks means "no cap" — every action is available.
func (w *WorkerComponent) IsTaskAvailable(action task.TaskAction) bool {
	if len(w.AvailableTasks) == 0 {
		return true
	}
	for _, a := range w.AvailableTasks {
		if a == action {
			return true
		}
	}
	return false
}
