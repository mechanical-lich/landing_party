package task_requests

import (
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

type BuildRequest struct {
	Type     string
	X        int
	Y        int
	Z        int
	Progress int
	Required int
	// Delivered is what has already been carried to the task site and consumed
	// from a worker's bag, blueprint -> quantity. The task's cost is satisfied
	// when Delivered covers it.
	Delivered map[string]int
	// Replace repairs: the Repairable entity at the tile gives way to the
	// built one, and sets its flag (a station's generator).
	Replace bool
	// Waited is the turns the done work has waited on someone else standing
	// in the footprint; past maxFootprintWait the builder lets the task go
	// back to the queue (materials kept) rather than wait forever on a
	// worker that never moves (a rival's sentry).
	Waited int `json:",omitempty"`
}

// ConvertRequest turns the tile at X, Y, Z into Tile (a floor tile: the
// conversion economy, wire_placer style) over Required ticks of work (phase
// C2, ConvertAction). The worker stands on or beside it.
type ConvertRequest struct {
	X        int
	Y        int
	Z        int
	Tile     string
	Progress int
	Required int
	// Rate multiplies the worker's work on it (0 or 1: none): the
	// settlement's doctrine's conversion rate from its known techs (the
	// hive's Resin Flow, the autonz' Lattice Weave), as the abstract step
	// reads it.
	Rate float64 `json:",omitempty"`
}

// DeployRequest replaces the worker with the As structure on X, Y, Z once
// it has stood there Required work steps, when the tile's floor is one of
// Floor (none: any). The autonz' relay drone deploying a relay pylon
// (autonz_plan.md).
type DeployRequest struct {
	X        int
	Y        int
	Z        int
	As       string
	Floor    []string
	Progress int
	Required int
	// Into: the structure is a pod and the worker matures into this type
	// in it (hive_rework_plan.md, b); "" for a plain deploy.
	Into string `json:",omitempty"`
}

// ReforgeRequest: the worker carries Cost to its print station at Station
// X, Y, Z, works Required steps there, and comes out made of To (one step
// more metal: autonz_materials_plan.md, "Reforging"); Refund (the biomass
// replaced) goes into its bag.
type ReforgeRequest struct {
	StationX, StationY, StationZ int
	To                           string
	Cost, Refund, Delivered      map[string]int
	Progress, Required           int
}

type DigRequest struct {
	X        int
	Y        int
	Z        int
	Progress int
	Required int
}

type MineRequest struct {
	X        int
	Y        int
	Z        int
	Progress int
	Required int
	// Target is set when mining a Choppable entity (e.g. alien_crystal)
	// instead of a tile. nil means "mine the tile at (X,Y,Z)".
	Target *ecs.Entity
}

type ResearchRequest struct {
	TechKey  string
	Building string
	Progress int
	Required int
	// Delivered is what has already been carried to the task site and consumed
	// from a worker's bag, blueprint -> quantity. The task's cost is satisfied
	// when Delivered covers it.
	Delivered map[string]int
}

type CraftRequest struct {
	RecipeID   string
	WorkbenchX int
	WorkbenchY int
	WorkbenchZ int
	Progress   int
	Required   int
	// Delivered is what has already been carried to the task site and consumed
	// from a worker's bag, blueprint -> quantity. The task's cost is satisfied
	// when Delivered covers it.
	Delivered map[string]int
}

type EquipRequest struct {
	ItemBlueprint string // blueprint name of item to equip
	StorageX      int
	StorageY      int
	StorageZ      int
}

type UnequipRequest struct {
	Slot     string // e.g. "hand", "head", "torso"
	StorageX int
	StorageY int
	StorageZ int
}

type RetrieveRequest struct {
	Item *ecs.Entity // specific item entity to retrieve; nil check at pickup time
	// Dest, when set, forces the drop-off target after pickup instead of the
	// default "first accepting container" search. Used by the Store order so
	// players can dictate exactly which locker an item lands in.
	Dest *ecs.Entity
}

// RelocateRequest moves Qty units of Blueprint from Source to a destination —
// either a specific storage container (DestEntity) or a ground tile
// (DestEntity == nil, position in DestX/Y/Z). Worker phases: walk to source,
// withdraw into bag (Carried tracks the actually-withdrawn amount in case the
// source ran short), walk to destination, deposit.
type RelocateRequest struct {
	Source     *ecs.Entity
	Blueprint  string
	Qty        int
	DestEntity *ecs.Entity // nil → ground drop at DestX/Y/Z
	DestX      int
	DestY      int
	DestZ      int
	PickedUp   bool // true once material is in the worker's bag
	Carried    int  // actual quantity in bag (may be < Qty if source was short)
}

type SleepRequest struct {
	X        int
	Y        int
	Z        int
	Progress int // turns slept in current heal cycle
	Required int // turns per heal cycle (typically 10)
	// Mount state: PrevX/Y/Z is where the worker stood before climbing onto the
	// bed; used to dismount back to that tile when the task completes.
	OnBed bool
	PrevX int
	PrevY int
	PrevZ int
}

// PassoutRequest is used when a colonist collapses from exhaustion with no bed
// available. Recovery is 4× slower than a proper bed.
type PassoutRequest struct {
	Progress int // turns into current recovery cycle
	Required int // turns per recovery cycle (typically 40)
	// Bedroll is true when the rest is a proper sleep in a sleeping bag (in
	// place, bed-quality recovery) rather than an exhaustion collapse.
	Bedroll bool
}

// FilterableAction pairs a task action with the label shown in the colonist UI.
type FilterableAction struct {
	Action task.TaskAction
	Label  string
}

// FilterableActions is the ordered list of task types players can toggle per colonist.
var FilterableActions = []FilterableAction{
	{DigAction, "Dig"},
	{MineAction, "Mine"},
	{ForageAction, "Forage"},
	{BuildAction, "Build"},
	{CraftAction, "Craft"},
	{ResearchAction, "Research"},
	{RetrieveAction, "Retrieve"},
	{AttackAction, "Combat"},
}

const (
	PickupAction   task.TaskAction = "pickup"
	BuildAction    task.TaskAction = "build"
	DigAction      task.TaskAction = "dig"
	MineAction     task.TaskAction = "mine"
	ForageAction   task.TaskAction = "forage"
	AttackAction   task.TaskAction = "attack"
	ResearchAction task.TaskAction = "research"
	CraftAction    task.TaskAction = "craft"
	EquipAction    task.TaskAction = "equip"
	UnequipAction  task.TaskAction = "unequip"
	// OutfitOnAction and OutfitOffAction are the player's Suit up and Stow
	// outfit (enviro_outfit_plan.md): a person walks to the suit locker and
	// puts on, or hangs up, the whole enviro outfit. Assigned directly as
	// equip is, never queued or saved; no Data.
	OutfitOnAction  task.TaskAction = "outfit_on"
	OutfitOffAction task.TaskAction = "outfit_off"
	RetrieveAction  task.TaskAction = "retrieve"
	SleepAction     task.TaskAction = "sleep"
	PassoutAction   task.TaskAction = "passout"
	RelocateAction  task.TaskAction = "relocate"
	ConvertAction   task.TaskAction = "convert"
	// DeployAction: a unit becomes a structure where it stands
	// (DeployRequest).
	DeployAction task.TaskAction = "deploy"
	// ReforgeAction: a unit has its biomass replaced with metal at its
	// print station (ReforgeRequest).
	ReforgeAction task.TaskAction = "reforge"
	// MoveAction walks a worker to the task's tile (the default handler):
	// a director's post, patrol waypoint or the walk to the hive's spire.
	MoveAction task.TaskAction = "move"
	// StasisAction walks a person to a stasis pod aboard the ship and puts
	// them in it (ftl_travel_plan.md, stage 1). Assigned directly, never
	// queued; its Data is a StasisRequest.
	StasisAction task.TaskAction = "stasis"
	// HelmAction walks a person to the helm of a ship that is not the
	// player's and takes it (getting_a_ship_plan.md, stage 1): the player's
	// order, taken by anyone as a ground click is; its Data is a
	// HelmRequest.
	HelmAction task.TaskAction = "helm"
	// The player's orders on an airlock's door (ship_stations_plan.md,
	// "Using the airlock"), taken by anyone who can reach it; the Data of
	// each is a DoorRequest.
	OpenDoorAction  task.TaskAction = "open_door"
	CloseDoorAction task.TaskAction = "close_door"
	ForceDoorAction task.TaskAction = "force_door"
	// MoveHereAction is the player's ground click (no action: the worker
	// walks there and does what the tile offers). A worker with an explicit
	// task list (a type's, the player's filters) still takes it
	// (workerai's task pick).
	MoveHereAction task.TaskAction = ""
	// TendAction and HarvestAction are a Farmer's work at an algae vat
	// (farming_plan.md, stage 1): the task's tile is the vat, its Data a
	// FarmRequest.
	TendAction    task.TaskAction = "tend"
	HarvestAction task.TaskAction = "harvest"
	// SowAction is a Farmer's sowing of a farm plot or grow tray (stage 2):
	// the seed fetched from the stores (Cost) and put in the ground.
	SowAction task.TaskAction = "sow"
	// CarryAction carries a person who is down to a bed or to the pod
	// they were sent to; TreatAction is a Medic's treatment of a
	// patient's wounds (wounds stage 1). Both are assigned directly, never
	// queued; their Data is a *CarryRequest or a *TreatRequest.
	CarryAction task.TaskAction = "carry"
	TreatAction task.TaskAction = "treat"
	// FeedDownedAction brings food to a person who is down (wounds stage 3,
	// piece 1): assigned directly, never queued; its Data is a
	// *FeedDownedRequest. (FeedAction is a Farmer's, at a trough.)
	FeedDownedAction task.TaskAction = "bring_food"
	// EscortAction takes a prisoner to a cell of the brig, walked or carried
	// if down (getting_a_ship_plan.md, stage 2). Assigned directly, never
	// queued; its Data is an *EscortRequest.
	EscortAction task.TaskAction = "escort"
	// CollectAction is a Pool Tender's collecting of the biomass a
	// photosynthesis pool has gathered (the hive's food; day length plan):
	// the task's tile is the pool, its Data a CollectRequest. Hive work,
	// not a Farmer's: bodies with no life take it.
	CollectAction task.TaskAction = "collect"
	// The Farmer's pen work (farming_plan.md, stage 3). CatchAction catches
	// the animal that is its Data (an *ecs.Entity) alive and carries it to
	// a pen; SlaughterAction slaughters the kept animal that is its Data.
	// FeedAction fills the trough on the task's tile (a FarmRequest whose
	// Cost is the feed, fetched from the stores); CollectProduceAction
	// collects what the pen's animals gave (a FarmRequest).
	CatchAction          task.TaskAction = "catch"
	FeedAction           task.TaskAction = "feed"
	CollectProduceAction task.TaskAction = "collect_produce"
	SlaughterAction      task.TaskAction = "slaughter"
)

// CollectRequest is a collecting at the photosynthesis pool on the task's
// tile: Required work steps, then the pool's biomass into the bag.
type CollectRequest struct {
	Progress int
	Required int
}

// FarmRequest is a tend, a harvest or a sowing at the vat or plot on the
// task's tile. Cost is what a sowing takes (one of the crop's seed), and
// Delivered what has reached the plot; empty for a tend or a harvest.
type FarmRequest struct {
	Progress  int
	Required  int
	Cost      map[string]int `json:",omitempty"`
	Delivered map[string]int `json:",omitempty"`
}

// AnimalRequest is a catch's or a slaughter's Data (stage 3): the animal,
// and the work done on it (Progress of Required steps). The catch's walk
// to a pen follows once it is caught.
type AnimalRequest struct {
	Animal   *ecs.Entity
	Progress int
	Required int
}

// IsFarmAction reports a Farmer's action: only people with the job take it.
func IsFarmAction(action task.TaskAction) bool {
	return action == TendAction || action == HarvestAction || action == SowAction || IsPenAction(action)
}

// IsPenAction reports a Farmer's pen work (stage 3).
func IsPenAction(action task.TaskAction) bool {
	return action == CatchAction || action == FeedAction || action == CollectProduceAction || action == SlaughterAction
}

// StasisRequest is a StasisAction's Data: the pod's tile, and the open
// tile beside it the walker heads for (a pod is solid: no path ends on it).
type StasisRequest struct {
	X, Y, Z int
	AX, AY  int
}

// HelmRequest is a HelmAction's Data: the helm's tile, and the open tile
// beside it the walker heads for (a helm is solid: no path ends on it).
type HelmRequest struct {
	X, Y, Z int
	AX, AY  int
}

// DoorRequest is a door order's Data: the work done on a forcing, of
// Required.
type DoorRequest struct {
	Progress int `json:",omitempty"`
	Required int `json:",omitempty"`
}

// IsDoorAction reports an order on an airlock's door.
func IsDoorAction(action task.TaskAction) bool {
	return action == OpenDoorAction || action == CloseDoorAction || action == ForceDoorAction
}

// PlayerSentActions is what the player sends someone to do, which anyone
// takes whatever their job or task list: the ground click, the helm, an
// airlock's doors.
var PlayerSentActions = []task.TaskAction{MoveHereAction, HelmAction, OpenDoorAction, CloseDoorAction, ForceDoorAction}

// PlayerSent reports one of PlayerSentActions.
func PlayerSent(action task.TaskAction) bool {
	return action == MoveHereAction || action == HelmAction || IsDoorAction(action)
}

// HoldHere as a move task's Data: the worker stays on arrival until the task
// is completed by whoever gave it.
const HoldHere = "hold"

// IsInterruptibleAction reports whether the NeedsSystem may preempt a task
// with the given action when a colonist becomes too exhausted.
func IsInterruptibleAction(action task.TaskAction) bool {
	switch action {
	case AttackAction, SleepAction, PassoutAction, EquipAction, UnequipAction, StasisAction, HelmAction:
		return false
	}
	return true
}

// CarryRequest is a CarryAction's Data: whom to carry; once they are taken
// up (Picked), where to (a bed's tile, or the pod's tile and AX, AY the
// open tile beside it).
type CarryRequest struct {
	Target              *ecs.Entity
	Picked              bool
	Bed, Pod            bool
	DestX, DestY, DestZ int
	AX, AY              int
	// Turns counts the carrier's turns at it (a carry that never ends is
	// given up).
	Turns int
}

// EscortRequest is an EscortAction's Data: the prisoner and the cell's
// cot (a cot is solid: no path ends on it, so the escort heads for AX, AY
// beside it and lays the prisoner on it from there). Picked once the
// escort has them.
type EscortRequest struct {
	Target              *ecs.Entity
	DestX, DestY, DestZ int
	AX, AY              int // the open tile beside the cot
	Picked              bool
	Turns               int
}

// FeedDownedRequest is a FeedDownedAction's Data: whom to feed; once it is
// in the bringer's bag (Fetched), what they bring (Item, a blueprint, and N
// of it); the work done beside them, and the bringer's turns at it.
type FeedDownedRequest struct {
	Target   *ecs.Entity
	Fetched  bool
	Item     string
	N        int
	Progress int
	Turns    int
}

// TreatRequest is a TreatAction's Data: the patient, whether the Medic has
// been to the stores for medkits and for medicine yet, and the work done
// beside them.
type TreatRequest struct {
	Target          *ecs.Entity
	Fetched         bool
	FetchedMedicine bool
	Progress        int
}
