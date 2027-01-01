package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

func runWorld(ctx context.Context, o options) (result error) {
	addr := "127.0.0.1:8080"
	if o.demo {
		addr = ":8080"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return errors.New("cannot open dashboard listener")
	}
	defer listener.Close()
	run, cancel := context.WithCancel(ctx)
	defer cancel()
	s := simulationHandler(run, o)
	if o.target != nil {
		o.target.db.Store(s.db)
	}
	defer func() {
		if s.db != nil {
			result = errors.Join(result, s.db.Close())
		}
	}()
	if o.limit > 0 || o.demo {
		if s.failure != nil {
			return s.failure
		}
		s.fatal = make(chan error, 1)
		if err := s.transition("start"); err != nil {
			return err
		}
	}
	server := http.Server{Handler: s, BaseContext: func(net.Listener) context.Context { return run }, ReadHeaderTimeout: 5 * time.Second}
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(listener) }()
	fmt.Printf("Dashboard http://%s\n", listener.Addr())
	select {
	case <-ctx.Done():
	case err = <-s.fatal:
	case <-failed:
		err = errors.New("dashboard stopped unexpectedly")
	}
	cancel()
	// Drain readers and writers before closing the embedded database.
	shutdownErr := server.Shutdown(context.Background())
	s.mu.Lock()
	defer s.mu.Unlock()
	return errors.Join(err, shutdownErr, s.stop())
}
