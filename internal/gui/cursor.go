package gui

type CursorModeType string

const (
	CursorModeDefault               CursorModeType = "default"
	CursorModeBuild                 CursorModeType = "build"
	CursorModeDig                   CursorModeType = "dig"
	CursorModeMine                  CursorModeType = "mine"
	CursorModeForage                CursorModeType = "forage"
	CursorModeCatch                 CursorModeType = "catch"
	CursorModePatch                 CursorModeType = "patch"
	CursorModeTakeApart             CursorModeType = "take_apart"
	CursorModeHelm                  CursorModeType = "helm"
	CursorModeForceDoor             CursorModeType = "force_door"
	CursorModeAttack                CursorModeType = "attack"
	CursorModeSleep                 CursorModeType = "sleep"
	CursorModeCancel                CursorModeType = "cancel"
	CursorModeSetSettlementLocation CursorModeType = "setSettlementLocation"
	CursorModeFollow                CursorModeType = "follow"
	CursorModeRogue                 CursorModeType = "rogue"
	CursorModeRelocate              CursorModeType = "relocate"
	CursorModeStore                 CursorModeType = "store"
	CursorModeDrop                  CursorModeType = "drop"
	CursorModePickup                CursorModeType = "pickup"
)
