package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"entropy/internal/config"
	sim "entropy/internal/simulation"
	"entropy/internal/transit"
	"golang.org/x/sync/errgroup"
)

const localTransit = "http://127.0.0.1:18080"

func demoConfig(path, target string) (string, error) {
	size, scale := 10_000, 1.0
	var err error
	if v := os.Getenv("DEMO_POPULATION"); v != "" {
		size, err = strconv.Atoi(v)
		if err != nil || size <= 0 {
			return "", errors.New("DEMO_POPULATION must be a positive integer")
		}
	}
	if v := os.Getenv("DEMO_TIME_SCALE"); v != "" {
		scale, err = strconv.ParseFloat(v, 64)
		if err != nil {
			return "", errors.New("invalid DEMO_TIME_SCALE")
		}
	}
	doc, err := config.ReadEditor(path)
	if err != nil {
		return "", err
	}
	doc, err = config.UpdateEditor(path, doc.Version, []config.Edit{
		{Path: []string{"base_url"}, Value: target},
		{Path: []string{"population", "size"}, Value: size},
		{Path: []string{"simulation", "time_scale"}, Value: scale},
	}, false)
	return doc.YAML, err
}

func demo(ctx context.Context) error {
	target := os.Getenv("DEMO_TARGET_URL")
	if target == "" {
		target = localTransit
	}
	content, err := demoConfig("examples/transjakarta/entropy.yaml", target)
	if err != nil {
		return err
	}
	// Keep the generated YAML beside the persistent .entropy directory.
	f, err := os.CreateTemp(".", "demo-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(content)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	opts := options{path: f.Name(), world: "demo", demo: true}
	if target != localTransit {
		return runWorld(ctx, opts)
	}
	opts.target = &targetFeed{}
	ctx = context.WithValue(ctx, sim.RequestObserverKey{}, sim.RequestObserver(opts.target.observe))
	group, ctx := errgroup.WithContext(ctx)
	listener, err := net.Listen("tcp", "127.0.0.1:18080")
	if err != nil {
		return err
	}
	api := &http.Server{Handler: opts.target.wrap(transit.Handler(".entropy/transit")), ReadHeaderTimeout: 5 * time.Second}
	group.Go(func() error {
		err := api.Serve(listener)
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	})
	err = runWorld(ctx, opts)
	return errors.Join(err, api.Close(), group.Wait())
}
