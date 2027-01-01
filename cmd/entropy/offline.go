package main

import (
	"bufio"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"entropy/internal/config"
	model "entropy/internal/simulation"
)

//go:embed starter.yaml
var starter string

func writeStarter(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(starter)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	fmt.Printf("Created %s. Check base_url and timezone before running.\n", path)
	return nil
}

func preview(out io.Writer, c *config.Config) error {
	u, err := model.NewUser(c, 1, 94)
	if err != nil {
		return err
	}
	now := time.Now().In(c.Zone)
	vars := c.DecisionVars(u.Vars, now, u.Persona, u.Seed, u.WorldSeed())
	w := bufio.NewWriter(out)
	fmt.Fprintln(w, "Fresh visitor 1 after wake. Zero weight means unavailable or disabled.")
	if clock, ok := vars["time"].(map[string]any); ok {
		fmt.Fprintf(w, "Local time %s activity=%s", clock["now"], clock["activity"])
		periods := clock["periods"].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(periods)) {
			fmt.Fprintf(w, " %s=%t", name, periods[name])
		}
		fmt.Fprintln(w)
		for i := range c.Events {
			e := &c.Events[i]
			_, active := e.ActiveAt(now, u.WorldSeed())
			fmt.Fprintf(w, "Event %s active=%t reached=%t\n", e.Name, active, clock["events"].(map[string]any)[e.Name])
		}
	}
	var inputs func(config.Action, bool)
	inputs = func(a config.Action, later bool) {
		if len(a.Parallel) > 0 {
			fmt.Fprintln(w, " parallel")
			for i, child := range a.Parallel {
				fmt.Fprintf(w, "    request %d %s", i+1, child.Method)
				inputs(child, later)
			}
			return
		}
		fmt.Fprintf(w, " inputs=[%s]", strings.Join(config.Dependencies(a), ", "))
		if ref := a.MissingInput(vars); ref != "" {
			if later {
				fmt.Fprintf(w, " resolved-at-step=%s", ref)
			} else {
				fmt.Fprintf(w, " missing=%s", ref)
			}
		}
		fmt.Fprintln(w)
	}
	for _, name := range slices.Sorted(maps.Keys(c.Actions)) {
		a := c.Actions[name]
		method := a.Method
		if len(a.Parallel) > 0 {
			method = "page"
		}
		if len(a.Steps) > 0 {
			method = "sequence"
		}
		fmt.Fprintf(w, "%s %s weight=%.4g auth=%t", name, method, model.Score(a, &u, name, now, vars), a.Auth)
		if a.Repeat != nil {
			fmt.Fprintf(w, " repeat=%d", *a.Repeat)
		}
		if len(a.Steps) == 0 {
			inputs(a, false)
			continue
		}
		fmt.Fprintln(w)
		for i, step := range a.Steps {
			fmt.Fprintf(w, "  step %d %s", i+1, step.Method)
			if step.Repeat != nil {
				fmt.Fprintf(w, " repeat=%d", *step.Repeat)
			}
			inputs(step, i > 0)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(c.Auth)) {
		a := c.Auth[name]
		fmt.Fprintf(w, "auth.%s %s", name, a.Method)
		inputs(a, false)
	}
	return w.Flush()
}

func calibrate(out io.Writer, c *config.Config, path string) error {
	train, validation, err := config.ReadObservations(path)
	if err != nil {
		return err
	}
	current := *c.Model()
	fit := train.Fit()
	before, after := validation.TimingError(current), validation.TimingError(fit)
	w := bufio.NewWriter(out)
	fmt.Fprintf(w, "# Validation mean absolute log error for p50 and p95: %.6g -> %.6g\n", before, after)
	timing := after < before
	leave := false
	if r := validation.LeaveRate; r != nil {
		baseline := math.Abs(current.LeaveOdds/(1+current.LeaveOdds) - *r)
		candidate := math.Abs(*train.LeaveRate - *r)
		fmt.Fprintf(w, "# Validation absolute leave rate error: %.6g -> %.6g\n", baseline, candidate)
		leave = candidate < baseline
	}
	if timing || leave {
		fmt.Fprintln(w, "simulation:\n  behavior:")
		if timing {
			fmt.Fprintf(w, "    think_median: %s\n    think_spread: %g\n", fit.ThinkMedian, fit.ThinkSpread)
		}
		if leave {
			fmt.Fprintf(w, "    leave_odds: %g\n", fit.LeaveOdds)
		}
	} else {
		fmt.Fprintln(w, "# No improvement on validation data. Keep current settings.")
	}
	return w.Flush()
}
