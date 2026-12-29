package main

import (
	"context"
	"entropy/internal/config"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := execute(ctx, os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const usage = `usage: entropy [command] [flags]

With no command, serve the dashboard and preselect entropy.yaml if available.

  demo       Start the public read-only TransJakarta demo on port 8080
  init       Create a starter entropy.yaml without overwriting files
  validate   Check configuration and data files offline
  dry-run    Preview action weights and inputs for a fresh visitor
  calibrate  Fit behavior defaults offline from training and validation summaries
  run        Serve the local dashboard and wait for Start unless timed
  reconcile  Clear API state, learned rewards, habit and churn after a backend reset
  unblock    Allow one blocked action after checking the backend

Use entropy <command> --help for flags.`

func execute(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return run(ctx, nil)
	}
	switch args[0] {
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	case "init", "validate", "dry-run", "calibrate":
		f := flag.NewFlagSet(args[0], flag.ContinueOnError)
		path := f.String("config", "entropy.yaml", "configuration file")
		var stats string
		if args[0] == "calibrate" {
			f.StringVar(&stats, "stats", "", "YAML file with training and validation p50, p95 and optional leave_rate")
		}
		if err := f.Parse(args[1:]); err != nil {
			return err
		}
		if f.NArg() != 0 {
			return errors.New("unexpected argument")
		}
		if args[0] == "init" {
			return writeStarter(*path)
		}
		if args[0] == "calibrate" && stats == "" {
			return errors.New("calibrate requires --stats")
		}
		c, err := load(*path)
		if err != nil {
			return err
		}
		if args[0] == "calibrate" {
			return calibrate(os.Stdout, c, stats)
		}
		if args[0] == "dry-run" {
			return preview(os.Stdout, c)
		}
		fmt.Printf("Valid configuration (%d users, %d actions)\n", c.Size, len(c.Actions))
		return nil
	case "demo":
		if len(args) != 1 {
			return errors.New("demo takes no arguments")
		}
		return demo(ctx)
	case "run":
		return run(ctx, args[1:])
	case "unblock":
		return unblock(ctx, args[1:])
	case "reconcile":
		return reconcile(ctx, args[1:])
	}
	return errors.New(usage)
}
func load(path string) (*config.Config, error) {
	c, err := config.Load(path)
	if err != nil {
		return nil, err
	}
	for _, w := range c.Warnings {
		fmt.Fprintln(os.Stderr, "warning:", w)
	}
	return c, nil
}
