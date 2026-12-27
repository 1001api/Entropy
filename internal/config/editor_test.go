package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadEditorExample(t *testing.T) {
	doc, err := ReadEditor("../../examples/shop/entropy.yaml")
	if err != nil || doc.Version == "" || doc.Config["features"] == nil {
		t.Fatal(err)
	}
}

func TestEditorUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	original := prefix + "# keep me\n" + inline + "\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := ReadEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := UpdateEditor(path, doc.Version, []Edit{{Path: []string{"population", "size"}, Value: 3}, {Path: []string{"features", "p", "actions", "show"}, Value: map[string]any{"method": "GET", "path": "/show"}}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(preview.YAML, "# keep me") || preview.Config["population"].(map[string]any)["size"] != 3 {
		t.Fatal("preview did not retain comments or edit")
	}
	if got, _ := os.ReadFile(path); string(got) != original {
		t.Fatal("preview changed source")
	}
	saved, err := UpdateEditor(path, doc.Version, []Edit{{Path: []string{"population", "size"}, Value: 3}}, true)
	if err != nil {
		t.Fatal(err)
	}
	backup, err := os.ReadFile(path + ".bak")
	if err != nil || string(backup) != original {
		t.Fatal("backup", err)
	}
	if _, err = UpdateEditor(path, doc.Version, nil, false); err != ErrEditorConflict {
		t.Fatalf("stale edit: %v", err)
	}
	if saved.Version == doc.Version {
		t.Fatal("version did not change")
	}
}

func TestEditorRejectsInvalidAndUnsupported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "entropy.yaml")
	if err := os.WriteFile(path, []byte(prefix+inline), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := ReadEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, edit := range []Edit{{Path: []string{"population", "size"}, Value: 0}, {Path: []string{"database", "path"}, Value: "other"}} {
		if _, err := UpdateEditor(path, doc.Version, []Edit{edit}, true); err == nil {
			t.Fatal("accepted invalid edit", edit)
		}
	}
	if got, _ := os.ReadFile(path); !strings.Contains(string(got), "size: 1") {
		t.Fatal("invalid edit changed source")
	}
}

func TestEditorReferencedFeatures(t *testing.T) {
	path := "../../examples/shop/entropy.yaml"
	doc, err := ReadEditor(path)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := UpdateEditor(path, doc.Version, []Edit{{Path: []string{"simulation", "time_scale"}, Value: 2}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(preview.YAML, "products: ./products.yaml") || !strings.Contains(preview.YAML, "time_scale: 2") {
		t.Fatal(preview.YAML)
	}
	_, err = UpdateEditor(path, doc.Version, []Edit{{Path: []string{"features", "products", "actions", "browse", "weight"}, Value: 3}}, false)
	if err == nil {
		t.Fatal("accepted an edit inside an external feature file")
	}
}
