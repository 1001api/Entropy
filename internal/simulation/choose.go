package simulation

import (
	"entropy/internal/config"
	"maps"
	"math"
	"slices"
	"strings"
	"time"
)

func eligible(a config.Action, u *User, name string, now time.Time, vars map[string]any) bool {
	return excluded(a, u, name, now, vars) == ""
}

func excluded(a config.Action, u *User, name string, now time.Time, vars map[string]any) string {
	if u.Blocked[name] {
		return "Blocked"
	}
	if a.Weight <= 0 {
		return "Zero weight"
	}
	if last, ok := u.History[name]; ok {
		switch {
		case a.Once == "lifetime":
			return "Already used"
		case a.Once == "day" && sameDay(last, now):
			return "Already used today"
		case now.Sub(last) < a.Cooldown:
			return "Cooldown · " + (a.Cooldown - now.Sub(last)).Round(time.Second).String()
		case a.Repeatable != nil && !*a.Repeatable && u.Last == name:
			return "Cannot repeat"
		}
	}
	if ok, err := config.Match(a.Requires, vars); !ok || err != nil {
		return "Requirements unmet"
	}
	if a.MissingInput(vars) != "" {
		return "Missing input"
	}
	return ""
}

var affinity = map[string]string{"discovery": "curiosity", "consumption": "engagement", "creation": "patience", "social": "sociability", "transaction": "impulsiveness", "management": "consistency", "destructive": "impulsiveness", "general": "engagement"}

// Score returns the relative action weight for an awake visitor before onboarding.
func Score(a config.Action, u *User, name string, now time.Time, vars map[string]any) float64 {
	return u.adjust(baseScore(a, u, name, now, vars), a.Category, name)
}

func baseScore(a config.Action, u *User, name string, now time.Time, vars map[string]any) float64 {
	if !eligible(a, u, name, now, vars) {
		return 0
	}
	personality := .5 + u.trait(affinity[a.Category])
	if len(a.Affinity) > 0 {
		personality = 1
		for _, k := range slices.Sorted(maps.Keys(a.Affinity)) {
			personality += a.Affinity[k] * (u.trait(k) - .5)
		}
	}
	weight := a.Weight * max(0, personality) / (1 + u.Fatigue)
	if a.Auth && !u.Registered {
		weight *= .75
	}
	if u.Last == name && a.Repeatable == nil {
		factor := .5
		switch a.Category {
		case "consumption":
			factor = .9
		case "destructive":
			factor = .05
		}
		weight *= factor * (.5 + u.trait("consistency"))
	} else if _, seen := u.History[name]; !seen {
		weight *= 1 + u.trait("curiosity")
	}
	for _, m := range a.Modifiers {
		if ok, e := config.Match(m.When, vars); ok && e == nil {
			weight *= m.Multiplier(vars)
		}
	}
	return weight
}

// At temperature one, exp(log(weight) + Q) equals weight × exp(Q).
func (u *User) adjust(weight float64, category, name string) float64 {
	if q := u.Rewards[category]; q != 0 {
		weight *= math.Exp(q)
	}
	if u.Goal == name {
		weight *= 3
	}
	return weight
}

// Scale before applying goal and reward multipliers so large scores stay finite.
func (u *User) choices(c *config.Config, now time.Time, vars map[string]any, weights []float64) ([]string, float64) {
	names := slices.Sorted(maps.Keys(c.Actions))
	var peak, total float64
	for i, name := range names {
		w := baseScore(c.Actions[name], u, name, now, vars)
		if w > 0 {
			weights[i] = min(w, math.MaxFloat64)
			peak = max(peak, weights[i])
		}
	}
	if peak > 0 {
		for i, name := range names {
			weights[i] = u.adjust(weights[i]/peak, c.Actions[name].Category, name)
			total += weights[i]
		}
	}
	return names, total
}

func (u *User) continueChance(routine config.Routine, base float64) float64 {
	odds := (base + u.Frustration + u.Fatigue) * (1.5 - u.trait("engagement"))
	attention := 1.0
	if routine.Attention != nil {
		attention = *routine.Attention
	}
	return attention / (attention + odds)
}

// LastStep anchors both live decisions and read-only projections in virtual time.
func (u *User) recoverAt(now time.Time, b *config.Behavior) {
	if !u.LastStep.IsZero() && now.After(u.LastStep) {
		elapsed := -float64(now.Sub(u.LastStep))
		u.Habit *= float32(math.Exp2(elapsed / float64(b.HabitHalfLife)))
		u.Fatigue *= math.Exp2(elapsed / float64(b.FatigueHalfLife))
		u.Frustration *= math.Exp2(elapsed / float64(b.FrustrationHalfLife))
	}
	u.LastStep = now
}

func Choose(c *config.Config, u *User, now time.Time) string {
	now = now.In(c.Zone)
	u.recoverAt(now, c.Model())
	u.Reason = "Between actions"
	if !u.awake(now) {
		u.Reason = "Bedtime"
		return "leave"
	}
	routine := c.RoutineAt(now, u.Persona, u.Seed)
	if !u.Active {
		u.Reason = "Busy with routine"
		if v := routine.Availability; v != nil && *v < 1 && u.uniform() >= *v {
			return "wait"
		}
		if routine.Attention != nil && *routine.Attention == 0 {
			return "wait"
		}
		u.Reason = "Starting visit"
		return "wake"
	}
	u.expire(time.Now())
	if s := u.Sequence; s != nil {
		a, ok := c.Actions[s.Name]
		if !ok || a.Version != s.Version || u.Blocked[s.Name] {
			u.Reason = "Sequence unavailable"
			u.Block(s.Name)
			return "leave"
		}
		u.Reason = "Continuing sequence"
		return s.Name
	}
	// Check interruptions between logical actions, never between their requests.
	if routine.Budget > 0 && !u.VisitStart.IsZero() && now.Sub(u.VisitStart) >= routine.Budget {
		u.Reason = "Visit budget reached"
		return "leave"
	}
	if routine.Availability != nil && *routine.Availability == 0 || routine.Attention != nil && *routine.Attention == 0 {
		u.Reason = "Routine interrupted visit"
		return "leave"
	}
	vars := c.DecisionVars(u.Vars, now, u.Persona, u.Seed, u.WorldSeed())
	if name := u.Pending; name != "" {
		if a, ok := c.Actions[name]; ok && a.Auth && Score(a, u, name, now, vars) > 0 {
			return u.onboard(c, name)
		}
		u.Pending = ""
	}
	weights := make([]float64, len(c.Actions))
	names, total := u.choices(c, now, vars, weights)
	if total == 0 {
		u.Reason = "No eligible actions"
		for _, k := range names {
			if strings.HasPrefix(excluded(c.Actions[k], u, k, now, vars), "Cooldown") {
				u.Reason = "Waiting for cooldown"
				break
			}
		}
		return "leave"
	}
	r := u.rng()
	defer draws.Put(r)
	if r.Float64() >= u.continueChance(routine, c.Model().LeaveOdds) {
		u.Reason = "Chose to leave"
		return "leave"
	}
	draw := r.Float64() * total
	var selected string
	for i, k := range names {
		if weights[i] == 0 {
			continue
		}
		selected = k
		draw -= weights[i]
		if draw < 0 {
			break
		}
	}
	if c.Actions[selected].Auth {
		return u.onboard(c, selected)
	}
	return selected
}

// Explain describes the weighted draw before authentication, without advancing the visitor.
func (u User) Explain(c *config.Config, now time.Time) map[string]any {
	now = now.In(c.Zone)
	u.recoverAt(now, c.Model())
	routine := c.RoutineAt(now, u.Persona, u.Seed)
	vars := c.DecisionVars(u.Vars, now, u.Persona, u.Seed, u.WorldSeed())
	weights := map[string]float64{}
	unavailable := map[string]string{}
	scores := make([]float64, len(c.Actions))
	names, total := u.choices(c, now, vars, scores)
	stay := 0.0
	if total > 0 {
		stay = u.continueChance(routine, c.Model().LeaveOdds)
	}
	for i, name := range names {
		if scores[i] > 0 {
			weights[name] = scores[i] / total * stay
			continue
		}
		a := c.Actions[name]
		reason := excluded(a, &u, name, now, vars)
		if reason == "" {
			reason = "Zero adjusted weight"
		}
		unavailable[name] = reason
	}
	weights["leave"] = 1 - stay
	return map[string]any{"routine": routine.Name, "engagement": u.trait("engagement"), "fatigue": u.Fatigue, "frustration": u.Frustration, "goal": u.Goal, "habit": u.Habit, "satisfaction": u.Satisfaction, "rewards": maps.Clone(u.Rewards), "weights": weights, "unavailable": unavailable}
}
