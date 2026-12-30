package main

import (
	"context"
	"entropy/internal/config"
	"entropy/internal/store"
	"errors"
	"flag"
	"strings"
	"time"
)

type options struct {
	target          *targetFeed
	path, world     string
	limit           time.Duration
	ephemeral, demo bool
}

func parse(args []string) (options, error) {
	var o options
	f := flag.NewFlagSet("run", flag.ContinueOnError)
	f.StringVar(&o.path, "config", "entropy.yaml", "configuration file")
	f.StringVar(&o.world, "world", "default", "world name")
	f.DurationVar(&o.limit, "duration", 0, "positive duration starts immediately and exits after this wall time")
	f.BoolVar(&o.ephemeral, "ephemeral", false, "delete temporary world when the dashboard exits")
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if o.limit < 0 || strings.TrimSpace(o.world) == "" || f.NArg() != 0 {
		return o, errors.New("invalid run arguments")
	}
	return o, nil
}

func duration(args []string) (time.Duration, error) { o, err := parse(args); return o.limit, err }

func run(ctx context.Context, args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	if o.limit > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, o.limit)
		defer cancel()
	}
	return runWorld(ctx, o)
}

func withWorld(o options, create bool, fn func(*config.Config, *store.Local) error) error {
	c, err := load(o.path)
	if err != nil {
		return err
	}
	db, err := store.OpenLocal(c.Database.Path, o.world, create, o.ephemeral)
	if err != nil {
		return err
	}
	return errors.Join(fn(c, db), db.Close())
}
