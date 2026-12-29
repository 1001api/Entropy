package main

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"path/filepath"
	"slices"
	"strings"

	"entropy/internal/dashboard"
	"entropy/internal/store"
)

func (s *simulation) configs() []string {
	if s.opts.demo {
		return []string{s.opts.path}
	}
	paths := []string{}
	// Only offer project configs, never arbitrary paths supplied by the browser.
	_ = filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || path == "." {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || strings.Count(path, string(filepath.Separator)) >= 2 {
				return fs.SkipDir
			}
		} else if (d.Name() == "entropy.yaml" || d.Name() == "sim.yaml") && d.Type().IsRegular() {
			paths = append(paths, path)
		}
		return nil
	})
	if s.opts.path != "entropy.yaml" && !slices.Contains(paths, s.opts.path) {
		paths = append(paths, s.opts.path)
	}
	return paths
}

func (s *simulation) locked() bool {
	return s.opts.demo || s.opts.limit > 0 || (s.opts.ephemeral && s.db != nil)
}

func (s *simulation) selectConfig(path string) error {
	c, err := load(path)
	if err != nil {
		return err
	}
	db := s.db
	if db == nil || c.Database.Path != db.Config.Database.Path {
		db, err = store.OpenLocal(c.Database.Path, s.opts.world, true, s.opts.ephemeral)
		if err != nil {
			return err
		}
	}

	s.drainReaders()
	old := s.db
	db.Config, db.Population = c, c.Size
	s.db, s.path, s.failure = db, path, nil
	s.dashboard = dashboard.LocalHandler(db, path)
	if old != nil && old != db {
		return old.Close()
	}
	return nil
}

func (s *simulation) drainReaders() {
	// No new readers can enter while control holds mu. Wake live streams before waiting.
	s.disconnect()
	s.readers.Wait()
	s.view, s.disconnect = context.WithCancel(s.ctx)
}

func (s *simulation) page(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if s.stale(r) || (s.db == nil && strings.HasPrefix(r.URL.Path, "/api/")) {
		s.mu.Unlock()
		http.Error(w, "Select a configuration and try again", http.StatusConflict)
		return
	}
	handler, view := s.dashboard, s.view
	s.readers.Add(1)
	s.mu.Unlock()
	defer s.readers.Done()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	stop := context.AfterFunc(view, cancel)
	defer stop()
	handler.ServeHTTP(w, r.WithContext(ctx))
}

func (s *simulation) stale(r *http.Request) bool {
	q := r.URL.Query()
	return q.Has("current") && q.Get("current") != s.path
}

func (s *simulation) change(action, path string, paths []string) error {
	if s.state != "stopped" || s.locked() {
		return errors.New("configuration cannot be changed during this run")
	}
	if action == "create" {
		if len(paths) != 0 {
			return errors.New("select an existing configuration")
		}
		path = "entropy.yaml"
		if err := writeStarter(path); err != nil {
			return err
		}
	} else if !slices.Contains(paths, path) {
		return errors.New("unknown configuration")
	}
	return s.selectConfig(path)
}
