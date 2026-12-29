package config

import (
	"errors"
	"strings"
	"time"
)

type Behavior struct {
	ThinkMedian         time.Duration `yaml:"think_median"`
	ThinkSpread         float64       `yaml:"think_spread"`
	LeaveOdds           float64       `yaml:"leave_odds"`
	FatigueHalfLife     time.Duration `yaml:"fatigue_half_life"`
	FrustrationHalfLife time.Duration `yaml:"frustration_half_life"`
	LearningRate        float64       `yaml:"learning_rate"`
	HabitRate           float64       `yaml:"habit_rate"`
	HabitHalfLife       time.Duration `yaml:"habit_half_life"`
	ZipfExponent        float64       `yaml:"zipf_exponent"`
}

var defaults = Behavior{
	ThinkMedian: 3 * time.Second, ThinkSpread: .7, LeaveOdds: .05,
	FatigueHalfLife: 15 * time.Minute, FrustrationHalfLife: 5 * time.Minute,
	LearningRate: .3, HabitRate: .2, HabitHalfLife: 7 * 24 * time.Hour, ZipfExponent: 1.15,
}

func (c *Config) Model() *Behavior {
	if c.Behavior == nil {
		return &defaults
	}
	return c.Behavior
}

func (b Behavior) validate() error {
	switch {
	case b.ThinkMedian < 250*time.Millisecond || b.ThinkMedian > time.Minute:
		return errors.New("think_median must be between 250ms and 1m")
	case !(b.ThinkSpread >= 0 && b.ThinkSpread <= 5):
		return errors.New("think_spread must be between 0 and 5")
	case !finite(b.LeaveOdds) || b.LeaveOdds < 0:
		return errors.New("leave_odds must be finite and nonnegative")
	case b.FatigueHalfLife <= 0 || b.FrustrationHalfLife <= 0 || b.HabitHalfLife <= 0:
		return errors.New("half-lives must be positive durations")
	case !(b.LearningRate >= 0 && b.LearningRate <= 1 && b.HabitRate >= 0 && b.HabitRate <= 1):
		return errors.New("learning_rate and habit_rate must be between 0 and 1")
	case !(b.ZipfExponent >= 1.01 && b.ZipfExponent <= 5):
		return errors.New("zipf_exponent must be between 1.01 and 5")
	}
	return nil
}

type ThinkTime struct {
	Median     *time.Duration
	Spread     *float64
	From       string
	Multiplier float64
	Cap        time.Duration
}

func (t ThinkTime) validate(a Action) error {
	b := defaults
	if t.Median != nil {
		b.ThinkMedian = *t.Median
	}
	if t.Spread != nil {
		b.ThinkSpread = *t.Spread
	}
	if err := b.validate(); err != nil {
		return err
	}
	if t.From == "" {
		if t.Multiplier != 0 || t.Cap != 0 || t.Median == nil && t.Spread == nil {
			return errors.New("expected median, spread or from")
		}
		return nil
	}
	if !responsePath.MatchString(t.From) || strings.Contains(t.From, "[*]") || !finite(t.Multiplier) || t.Multiplier <= 0 || t.Cap <= 0 || t.Cap > 24*time.Hour {
		return errors.New("from requires a scalar response path, positive multiplier and cap up to 24h")
	}
	if len(a.Steps) > 0 {
		a = a.Steps[len(a.Steps)-1]
	}
	if len(a.Parallel) > 0 {
		return errors.New("from requires a single final response")
	}
	return nil
}

func (t ThinkTime) Extra(data map[string]any) time.Duration {
	v, err := Response(t.From, data)
	n, ok := number(v)
	if err != nil || !ok || n <= 0 {
		return 0
	}
	return time.Duration(min(t.Cap.Seconds(), n*t.Multiplier) * float64(time.Second))
}
