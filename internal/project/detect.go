package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Framework string

const (
	FrameworkUnknown  Framework = "unknown"
	FrameworkVite     Framework = "vite"
	FrameworkNext     Framework = "next"
	FrameworkTanStack Framework = "tanstack"
)

type PackageJSON struct {
	Name            string            `json:"name"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
	PackageManager  string            `json:"packageManager"`
	Scripts         map[string]string `json:"scripts"`
}

type Info struct {
	Root           string
	SourceRoot     string
	Framework      Framework
	PackageManager string
	Package        PackageJSON
	AppRoot        string // application code root, not necessarily the framework route root
	RouteRoot      string
}

func Detect(root string, override Framework) (Info, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return Info{}, fmt.Errorf("resolve project directory: %w", err)
	}
	b, err := os.ReadFile(filepath.Join(abs, "package.json"))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Info{}, fmt.Errorf("%s does not contain package.json; run `modulr init` first", abs)
		}
		return Info{}, fmt.Errorf("read package.json: %w", err)
	}
	var pkg PackageJSON
	if err := json.Unmarshal(b, &pkg); err != nil {
		return Info{}, fmt.Errorf("parse package.json: %w", err)
	}
	deps := map[string]string{}
	for k, v := range pkg.Dependencies {
		deps[k] = v
	}
	for k, v := range pkg.DevDependencies {
		deps[k] = v
	}

	framework := FrameworkUnknown
	switch {
	case has(deps, "next"):
		framework = FrameworkNext
	case has(deps, "@tanstack/react-start") || has(deps, "@tanstack/start") || has(deps, "@tanstack/react-router"):
		framework = FrameworkTanStack
	case has(deps, "vite"):
		framework = FrameworkVite
	}
	if override == FrameworkVite || override == FrameworkNext || override == FrameworkTanStack {
		if framework != FrameworkUnknown && framework != override {
			return Info{}, fmt.Errorf("detected %s from package.json, which conflicts with --framework=%s", framework, override)
		}
		framework = override
	}
	if framework == FrameworkUnknown {
		return Info{}, errors.New("could not identify the framework from package.json; pass --framework vite|next|tanstack")
	}

	source := ""
	if isDir(filepath.Join(abs, "src")) {
		source = "src"
	}
	appRoot, routeRoot := filepath.Join(source, "app"), filepath.Join(source, "routes")
	switch framework {
	case FrameworkNext:
		// Next.js reserves app/ or pages/ for routing. Keep framework-independent
		// application code outside that directory to avoid route collisions.
		appRoot = filepath.Join(source, "application")
		if isDir(filepath.Join(abs, source, "pages")) && !isDir(filepath.Join(abs, source, "app")) {
			routeRoot = filepath.Join(source, "pages")
		} else {
			routeRoot = filepath.Join(source, "app")
		}
	case FrameworkVite:
		appRoot = filepath.Join(source, "app")
		routeRoot = filepath.Join(appRoot, "pages")
	case FrameworkTanStack:
		appRoot = filepath.Join(source, "app")
		routeRoot = filepath.Join(source, "routes")
	}
	pm := packageManager(pkg.PackageManager)
	return Info{Root: abs, SourceRoot: source, Framework: framework, PackageManager: pm, Package: pkg, AppRoot: appRoot, RouteRoot: routeRoot}, nil
}

func has(m map[string]string, key string) bool { _, ok := m[key]; return ok }
func isDir(p string) bool                      { st, err := os.Stat(p); return err == nil && st.IsDir() }
func packageManager(value string) string {
	if value == "" {
		return "npm"
	}
	name := strings.SplitN(value, "@", 2)[0]
	switch name {
	case "npm", "pnpm", "yarn", "bun":
		return name
	}
	return "npm"
}

func ValidateModuleName(name string) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return "", errors.New("module name cannot be empty")
	}
	var out strings.Builder
	lastDash := false
	for _, r := range name {
		valid := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if valid {
			out.WriteRune(r)
			lastDash = false
			continue
		}
		if r == '-' || r == '_' || r == ' ' {
			if out.Len() > 0 && !lastDash {
				out.WriteByte('-')
				lastDash = true
			}
			continue
		}
		return "", fmt.Errorf("invalid character %q in module name; use letters, numbers, spaces, '-' or '_'", r)
	}
	result := strings.Trim(out.String(), "-")
	if result == "" {
		return "", errors.New("module name must contain at least one letter or number")
	}
	return result, nil
}
