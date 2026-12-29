package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := execute(t.Context(), []string{"init"}); err != nil {
		t.Fatal(err)
	}
	c, err := load("entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(c.Database.Path) != ".entropy" {
		t.Fatal(c.Database.Path)
	}
	if err := os.Rename("entropy.yaml", "sim.yaml"); err != nil {
		t.Fatal(err)
	}
	s := simulation{opts: options{path: "entropy.yaml"}}
	if paths := s.configs(); len(paths) != 1 || paths[0] != "sim.yaml" {
		t.Fatal(paths)
	}
}

func TestStarter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	args := []string{"init", "--config", path}
	if err := execute(t.Context(), args); err != nil {
		t.Fatal(err)
	}
	if err := execute(t.Context(), []string{"dry-run", "--config", path}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("keep me"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := execute(t.Context(), args); !os.IsExist(err) {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "keep me" {
		t.Fatal("overwrote existing file", err)
	}
}

func TestShopPreview(t *testing.T) {

	c, err := load("../../examples/shop/entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	c.Database.Path = "never-print"
	var buf bytes.Buffer
	if err := preview(&buf, c); err != nil {
		t.Fatal(err)
	}
	s := buf.String()
	for _, want := range []string{"products.list GET weight=", "products.detail GET weight=0 auth=false inputs=[$session.products.preferred] missing=$session.products.preferred", "orders.checkout POST weight=0 auth=true", "auth.login POST inputs=[$user.email, $user.password]"} {
		if !strings.Contains(s, want) {
			t.Error(s)
		}
	}
	if strings.Contains(s, "never-print") || strings.Contains(s, "products.list GET weight=0 ") {
		t.Error(s)
	}
}

func TestCalibrate(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := writeStarter("entropy.yaml"); err != nil {
		t.Fatal(err)
	}
	c, err := load("entropy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	run := func(stats string) error {
		buf.Reset()
		if err := os.WriteFile("stats.yaml", []byte(stats), 0600); err != nil {
			t.Fatal(err)
		}
		return calibrate(&buf, c, "stats.yaml")
	}
	train := "training: {p50: 5s, p95: 10s, leave_rate: 0.2}\n"
	if err := run(train + "validation: {p50: 5s, p95: 10s, leave_rate: 0.21}"); err != nil || !strings.Contains(buf.String(), "think_median: 5s") || !strings.Contains(buf.String(), "think_spread: 0.4214") || !strings.Contains(buf.String(), "leave_odds: 0.25") {
		t.Fatal(err, buf.String())
	}
	if err := execute(t.Context(), []string{"calibrate", "--stats", "stats.yaml"}); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile("entropy.yaml"); err != nil || string(data) != starter {
		t.Fatal("modified scenario", err)
	}
	if err := run(train + "validation: {p50: 3s, p95: 9500ms, leave_rate: 0.05}"); err != nil || strings.Contains(buf.String(), "behavior:") {
		t.Fatal(err, buf.String())
	}
	if err := run(train + "validation: {p50: 5s, p95: 10s, leave_rate: 0.05}"); err != nil || !strings.Contains(buf.String(), "think_median:") || strings.Contains(buf.String(), "leave_odds:") {
		t.Fatal(err, buf.String())
	}
	if err := run("training: {p50: 5s, p95: 10s}\nvalidation: {p50: 5s, p95: 10s}"); err != nil || !strings.Contains(buf.String(), "think_median:") || strings.Contains(buf.String(), "leave_odds:") {
		t.Fatal(err, buf.String())
	}
	for _, s := range []string{train, train + "validation: {p50: 1s, p95: 2s}", train + "validation: {p50: 5s, p95: 1s, leave_rate: 0.5}", train + "validation: {p50: 5s, p95: 10s, leave_rate: .nan}"} {
		if run(s) == nil {
			t.Error(s)
		}
	}
}
