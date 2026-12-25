package project

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectNextUsesApplicationOutsideReservedRouteDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src", "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := `{"dependencies":{"next":"16.0.0","react":"19.0.0"}}`
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(write), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err := Detect(root, "")
	if err != nil {
		t.Fatal(err)
	}
	if info.Framework != FrameworkNext {
		t.Fatalf("framework = %q", info.Framework)
	}
	if info.AppRoot != filepath.Join("src", "application") {
		t.Fatalf("app root = %q", info.AppRoot)
	}
	if info.RouteRoot != filepath.Join("src", "app") {
		t.Fatalf("route root = %q", info.RouteRoot)
	}
}

func TestValidateModuleName(t *testing.T) {
	got, err := ValidateModuleName("Announcement Center")
	if err != nil {
		t.Fatal(err)
	}
	if got != "announcement-center" {
		t.Fatalf("got %q", got)
	}
	if _, err := ValidateModuleName("../escape"); err == nil {
		t.Fatal("expected invalid path to be rejected")
	}
}
