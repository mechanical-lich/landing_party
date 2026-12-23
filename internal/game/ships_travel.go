package game

// Several of the player's ships under way at once (docs/brainstorm/
// multiple_ships_plan.md, stage 3): each journey with its own FTL outcomes,
// the clock's rules over all of them, and their encounters taken in turn.

// underWay is how many of the player's ships are under way.
func (wm *WorldManager) underWay() int {
	n := 0
	for _, sh := range wm.ships {
		if sh.rec.InTransit() {
			n++
		}
	}
	return n
}

// nextQueuedEncounter puts the next encounter another ship met in front
// of the player once none is pending: two ships may arrive with one each.
func (wm *WorldManager) nextQueuedEncounter() {
	c := wm.Campaign
	if c == nil || c.Encounter.Pending() || c.Fight.On() || len(c.EncounterQueue) == 0 {
		return
	}
	e := c.EncounterQueue[0]
	c.EncounterQueue = c.EncounterQueue[1:]
	wm.noteInterception(e)
}
