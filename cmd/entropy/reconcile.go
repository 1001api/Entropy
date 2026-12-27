package main

import (
	"context"
	"entropy/internal/config"
	"entropy/internal/store"
	"errors"
	"flag"
	"strings"
)

func reconcile(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("reconcile", flag.ContinueOnError)
	path := f.String("config", "entropy.yaml", "configuration file")
	world := f.String("world", "", "world to reset after backend reset")
	if err := f.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*world) == "" || f.NArg() != 0 {
		return errors.New("reconcile requires --world")
	}
	return withWorld(options{path: *path, world: *world}, false, func(_ *config.Config, db *store.Local) error { return db.Reconcile(ctx) })
}

func unblock(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("unblock", flag.ContinueOnError)
	path := f.String("config", "entropy.yaml", "configuration file")
	world := f.String("world", "", "stopped world")
	user := f.Int64("user", 0, "visitor ID")
	action := f.String("action", "", "blocked action name, only after checking the backend for side effects")
	if err := f.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*world) == "" || *user <= 0 || strings.TrimSpace(*action) == "" || f.NArg() != 0 {
		return errors.New("unblock requires --world, --user and --action")
	}
	return withWorld(options{path: *path, world: *world}, false, func(_ *config.Config, db *store.Local) error { return db.Unblock(*user, *action) })
}
