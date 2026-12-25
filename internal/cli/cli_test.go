package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleAddAcceptsFlagsAfterName(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(`{"dependencies":{"vite":"*"}}`), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	err := Run(context.Background(), []string{"module", "add", "announcements", "--boilerplate", "--yes", "--dir", root}, strings.NewReader(""), &out, &errOut)
	if err != nil {
		t.Fatalf("Run() error = %v; stderr=%s", err, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(root, "src", "app", "modules", "announcements", "common", "types.ts")); err != nil {
		t.Fatalf("expected generated boilerplate: %v", err)
	}
}

func TestReorderCommonFlags(t *testing.T) {
	got := reorderCommonFlags([]string{"announcements", "--boilerplate", "--dir", "./web", "--yes"})
	want := []string{"--boilerplate", "--dir", "./web", "--yes", "announcements"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got %v, want %v", got, want)
	}
}
