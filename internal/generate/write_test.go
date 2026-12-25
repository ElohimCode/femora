package generate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyDoesNotOverwriteWithoutForce(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "src", "app", "keep.ts")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Apply(root, []File{{Path: "src/app/keep.ts", Content: "replacement"}, {Path: "src/app/new.ts", Content: "new"}}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skipped) != 1 || res.Skipped[0] != filepath.Join("src", "app", "keep.ts") {
		t.Fatalf("unexpected skipped: %#v", res.Skipped)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "original" {
		t.Fatalf("existing file changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "app", "new.ts")); err != nil {
		t.Fatal(err)
	}
}

func TestApplyRejectsTraversal(t *testing.T) {
	_, err := Apply(t.TempDir(), []File{{Path: "../outside", Content: "bad"}}, Options{})
	if err == nil {
		t.Fatal("expected path traversal to be rejected")
	}
}

func TestModuleFilesBoilerplateAndStructureOnly(t *testing.T) {
	structure := ModuleFiles(ModuleOptions{Name: "announcements", AppRoot: "src/app"})
	boilerplate := ModuleFiles(ModuleOptions{Name: "announcements", AppRoot: "src/app", Boilerplate: true})
	if len(boilerplate) <= len(structure) {
		t.Fatalf("boilerplate should generate more files: %d <= %d", len(boilerplate), len(structure))
	}
}
