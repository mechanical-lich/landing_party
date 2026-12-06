// Package clock holds the length of the colonists' day: the one constant the
// campaign's star date (history.TicksPerDay) and a person's day
// (lives.TicksPerDay) both read. It imports nothing, so any package may use it.
// See docs/brainstorm/day_length_plan.md.
package clock

// TicksPerDay is how many world ticks make one star-date day: 18,000, five
// minutes at default speed (60 ticks a second). Before the day length plan
// (CampaignVersion 21) a day was 750 ticks.
const TicksPerDay = 18000

// TicksPerHour is an hour of a person's day: 750 ticks.
const TicksPerHour = TicksPerDay / 24
