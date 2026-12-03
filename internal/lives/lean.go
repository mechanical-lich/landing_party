package lives

import "math/rand"

// A crew's leaning (expedition_setup_plan.md, stage 1): the vessel and the
// mission make some stats run higher and some traits and jobs more common
// among the sleepers, as weights on the same seeded roll, so people stay
// individuals (a military ship still has a dreamer).

// Lean is a leaning, from data/expeditions.json (a vessel's and a
// mission's, added together with Plus).
type Lean struct {
	// StatPoints is how many +1 stat points each person draws, each from
	// Stats' weights (and the favoured jobs' stats). 0 draws none.
	StatPoints int `json:"stat_points,omitempty"`
	// Stats is the weight of each stat (Str, Dex, Int, Con) in those draws.
	Stats map[string]int `json:"stats,omitempty"`
	// Traits is extra weight on a trait (every trait weighs 1 without).
	Traits map[string]int `json:"traits,omitempty"`
	// Jobs is extra weight for a job: its liked traits and its stat weigh
	// that much more, so more people take it (they choose jobs from their
	// stats and traits).
	Jobs map[string]int `json:"jobs,omitempty"`
}

// Plus is l and o added together.
func (l Lean) Plus(o Lean) Lean {
	out := Lean{StatPoints: l.StatPoints + o.StatPoints}
	add := func(dst *map[string]int, src map[string]int) {
		for k, v := range src {
			if *dst == nil {
				*dst = map[string]int{}
			}
			(*dst)[k] += v
		}
	}
	add(&out.Stats, l.Stats)
	add(&out.Stats, o.Stats)
	add(&out.Traits, l.Traits)
	add(&out.Traits, o.Traits)
	add(&out.Jobs, l.Jobs)
	add(&out.Jobs, o.Jobs)
	return out
}

// leanStats is the four stats a lean's points can go to, in draw order.
var leanStats = []string{"Str", "Dex", "Int", "Con"}

// traitWeight is a trait's weight under the lean: 1, plus its own extra,
// plus each favoured job's extra when the job likes it.
func (d *Data) traitWeight(l *Lean, id string) int {
	w := 1
	if l == nil {
		return w
	}
	w += l.Traits[id]
	for job, extra := range l.Jobs {
		if j := d.Job(job); j != nil && hasString(j.Traits, id) {
			w += extra
		}
	}
	return max(w, 0)
}

// statWeight is a stat's weight in a lean's point draws: its own, plus each
// favoured job's extra when it is the job's stat.
func (d *Data) statWeight(l *Lean, stat string) int {
	w := l.Stats[stat]
	for job, extra := range l.Jobs {
		if j := d.Job(job); j != nil && j.Stat == stat {
			w += extra
		}
	}
	return max(w, 0)
}

// rollStatBonus draws the lean's stat points (nil with none).
func (d *Data) rollStatBonus(rng *rand.Rand, l *Lean) map[string]int {
	if l == nil || l.StatPoints <= 0 {
		return nil
	}
	weights := make([]int, len(leanStats))
	for i, s := range leanStats {
		weights[i] = d.statWeight(l, s)
	}
	out := map[string]int{}
	for p := 0; p < l.StatPoints; p++ {
		out[leanStats[weightedIndex(rng, weights)]]++
	}
	return out
}

// weightedIndex picks an index by weight (uniformly when none weighs). With
// every weight 1 it draws exactly as rng.Intn(len(weights)).
func weightedIndex(rng *rand.Rand, weights []int) int {
	total := 0
	for _, w := range weights {
		total += max(w, 0)
	}
	if total == 0 {
		return rng.Intn(len(weights))
	}
	n := rng.Intn(total)
	for i, w := range weights {
		if n -= max(w, 0); n < 0 {
			return i
		}
	}
	return len(weights) - 1
}
