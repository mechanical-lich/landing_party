package components

import "github.com/mechanical-lich/mlge/ecs"

type NeedsComponent struct {
	// Exhaustion
	Exhaustion    int
	MaxExhaustion int
	LastBedX      int
	LastBedY      int
	LastBedZ      int
	HasKnownBed   bool

	// Hunger (0 = sated, MaxHunger = starving)
	Hunger          int
	MaxHunger       int
	HungerThreshold int // seek food above this
	StarveThreshold int // take damage above this
	HungerRate      int // turns between each +1 hunger tick
	// Unfed counts the turns spent hungry that being fed since has not paid
	// off (Underfed: data/sickness.json; the player's people alone).
	Unfed      int `json:",omitempty"`
	hungerTick int // unexported — not persisted
	fedTick    int // unexported — not persisted (TickFed)
	tireTick   int // unexported — not persisted (TickTire)
}

func (n *NeedsComponent) GetType() ecs.ComponentType { return Needs }

func (n *NeedsComponent) IsHungry() bool   { return n.MaxHunger > 0 && n.Hunger > n.HungerThreshold }
func (n *NeedsComponent) IsStarving() bool { return n.MaxHunger > 0 && n.Hunger > n.StarveThreshold }

func (n *NeedsComponent) Eat(amount int) {
	n.Hunger -= amount
	if n.Hunger < 0 {
		n.Hunger = 0
	}
}

func (n *NeedsComponent) TickHunger() bool { return n.TickHungerBy(1) }

// TickHungerBy is TickHunger for someone who gets hungry faster times as fast
// (a sickness), to the nearest whole turn.
func (n *NeedsComponent) TickHungerBy(faster float64) bool {
	if n.MaxHunger <= 0 {
		return false
	}
	rate := n.HungerRate
	if rate <= 0 {
		rate = 10
	}
	if faster > 1 {
		rate = max(int(float64(rate)/faster+0.5), 1)
	}
	n.hungerTick++
	if n.hungerTick >= rate {
		n.hungerTick = 0
		return true
	}
	return false
}

// TickTire reports whether this working turn adds exhaustion when a point
// takes every turns working turns (1 or less: every turn).
func (n *NeedsComponent) TickTire(every int) bool {
	if every <= 1 {
		return true
	}
	n.tireTick++
	if n.tireTick >= every {
		n.tireTick = 0
		return true
	}
	return false
}

// TickFed reports whether this fed turn takes one off Unfed, when that takes
// every turns fed.
func (n *NeedsComponent) TickFed(every int) bool {
	if n.fedTick++; n.fedTick < every {
		return false
	}
	n.fedTick = 0
	return true
}
