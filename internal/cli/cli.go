package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/elohimcode/modulr/internal/generate"
	"github.com/elohimcode/modulr/internal/project"
	"github.com/elohimcode/modulr/internal/prompt"
)

const version = "0.1.0"

type IO struct {
	In       io.Reader
	Out, Err io.Writer
}

type commonFlags struct {
	dir, framework, packageManager                 string
	force, dryRun, yes, boilerplate, structureOnly bool
}

func Run(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) error {
	if len(args) == 0 {
		usage(out)
		return nil
	}
	switch args[0] {
	case "--help", "-h", "help":
		usage(out)
		return nil
	case "--version", "version":
		fmt.Fprintln(out, version)
		return nil
	case "init":
		return runInit(ctx, args[1:], IO{in, out, errOut})
	case "module":
		return runModule(ctx, args[1:], IO{in, out, errOut})
	case "add":
		return runModule(ctx, append([]string{"add"}, args[1:]...), IO{in, out, errOut})
	case "table":
		return runTable(ctx, args[1:], IO{in, out, errOut})
	default:
		usage(errOut)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `modulr — framework-aware frontend architecture generator

Usage:
  modulr init [flags]                 Initialize architecture in a project or create a new one
  modulr module add <name> [flags]    Generate a feature module
  modulr add <name> [flags]           Alias for module add
  modulr table init [flags]           Generate the shared, generic DataTable starter

Commands:
  init       Detect an existing project or scaffold a new Vite, Next.js, or TanStack Start app.
  module     Generate client/server/common module structure.
  table      Generate a minimal strongly typed shared DataTable starter.

Run `+"`modulr <command> --help`"+` for command flags.
`)
}

func parseCommon(name string, args []string, defaults commonFlags) (*flag.FlagSet, *commonFlags, error) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	f := defaults
	fs.StringVar(&f.dir, "dir", f.dir, "project directory (default: current directory)")
	fs.StringVar(&f.framework, "framework", f.framework, "framework: auto, vite, next, tanstack")
	fs.StringVar(&f.packageManager, "package-manager", "npm", "package manager for new projects: npm, pnpm, yarn, bun")
	fs.BoolVar(&f.force, "force", false, "overwrite generated files (use with care)")
	fs.BoolVar(&f.dryRun, "dry-run", false, "show planned files without writing them")
	fs.BoolVar(&f.yes, "yes", false, "accept defaults; do not prompt")
	fs.BoolVar(&f.boilerplate, "boilerplate", false, "generate starter source files")
	fs.BoolVar(&f.structureOnly, "structure-only", false, "create directories only")
	// The standard flag package stops parsing at the first positional
	// argument. Reorder known flags so both of these remain valid:
	//   modulr module add announcements --boilerplate --yes
	//   modulr module add --boilerplate --yes announcements
	if err := fs.Parse(reorderCommonFlags(args)); err != nil {
		return nil, nil, err
	}
	if f.boilerplate && f.structureOnly {
		return nil, nil, errors.New("--boilerplate and --structure-only cannot be used together")
	}
	return fs, &f, nil
}

// reorderCommonFlags moves recognized flags before positional arguments while
// preserving their relative order. It supports both --name value and
// --name=value forms and leaves unknown flags for flag.FlagSet to diagnose.
func reorderCommonFlags(args []string) []string {
	valueFlags := map[string]bool{
		"--dir":             true,
		"--framework":       true,
		"--package-manager": true,
	}
	boolFlags := map[string]bool{
		"--force":          true,
		"--dry-run":        true,
		"--yes":            true,
		"--boilerplate":    true,
		"--structure-only": true,
		"-h":               true,
		"--help":           true,
	}
	flags := make([]string, 0, len(args))
	positionals := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		name := arg
		if before, _, ok := strings.Cut(arg, "="); ok {
			name = before
		}
		if valueFlags[name] {
			flags = append(flags, arg)
			if name == arg && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		if boolFlags[name] {
			flags = append(flags, arg)
			continue
		}
		if strings.HasPrefix(arg, "-") {
			flags = append(flags, arg)
			continue
		}
		positionals = append(positionals, arg)
	}
	return append(flags, positionals...)
}

func runInit(ctx context.Context, args []string, streams IO) error {
	if wantsHelp(args) {
		commandHelp(streams.Out, "init")
		return nil
	}
	fs, f, err := parseCommon("init", args, commonFlags{dir: "."})
	if err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("init does not accept positional arguments; use --dir")
	}
	root, err := filepath.Abs(f.dir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create target directory: %w", err)
	}
	p := prompt.New(streams.In, streams.Out)
	pkgExists := fileExists(filepath.Join(root, "package.json"))
	if !pkgExists {
		framework := project.Framework(strings.ToLower(f.framework))
		if framework == "" || framework == "auto" {
			if f.yes {
				return errors.New("no package.json found; pass --framework vite|next|tanstack to create a new project")
			}
			choice, e := p.Choose("No frontend project was detected. Which framework should be created?", []string{"vite", "next", "tanstack"}, "1")
			if e != nil {
				return e
			}
			framework = project.Framework(choice)
		}
		if framework != project.FrameworkVite && framework != project.FrameworkNext && framework != project.FrameworkTanStack {
			return fmt.Errorf("unsupported framework %q", framework)
		}
		if !dirIsEmpty(root) {
			return fmt.Errorf("%s is not an existing frontend project and is not empty; choose an empty --dir", root)
		}
		if err := scaffoldProject(ctx, root, framework, f.packageManager, streams); err != nil {
			return err
		}
	}
	info, err := project.Detect(root, project.Framework(strings.ToLower(f.framework)))
	if err != nil {
		return err
	}
	boilerplate, err := chooseBoilerplate(f, p)
	if err != nil {
		return err
	}
	files := generate.AppStructureFiles(info.AppRoot, boilerplate)
	if info.Framework == project.FrameworkVite {
		files = append(files, generate.File{Path: filepath.Join(info.RouteRoot, ".gitkeep")})
	}
	res, err := generate.Apply(info.Root, files, generate.Options{Force: f.force, DryRun: f.dryRun})
	if err != nil {
		return err
	}
	printResult(streams.Out, "Application structure", res, f.dryRun)
	fmt.Fprintf(streams.Out, "Framework: %s\nApplication code: %s\nRoutes: %s\n", info.Framework, info.AppRoot, info.RouteRoot)
	return nil
}

func scaffoldProject(ctx context.Context, root string, framework project.Framework, packageManager string, streams IO) error {
	parent := filepath.Dir(root)
	targetName := filepath.Base(root)
	// Scaffolders create the target directory themselves. For --dir ., scaffold
	// into the current empty directory by passing '.', otherwise pass its basename.
	if filepath.Clean(root) == filepath.Clean(parent) {
		targetName = "."
	}
	var cmd *exec.Cmd
	pm := strings.ToLower(packageManager)
	if pm != "npm" && pm != "pnpm" && pm != "yarn" && pm != "bun" {
		return fmt.Errorf("unsupported package manager %q", packageManager)
	}
	switch framework {
	case project.FrameworkVite:
		switch pm {
		case "npm":
			cmd = exec.CommandContext(ctx, "npm", "create", "vite@latest", targetName, "--", "--template", "react-ts")
		case "pnpm":
			cmd = exec.CommandContext(ctx, "pnpm", "create", "vite", targetName, "--template", "react-ts")
		case "yarn":
			cmd = exec.CommandContext(ctx, "yarn", "create", "vite", targetName, "--template", "react-ts")
		case "bun":
			cmd = exec.CommandContext(ctx, "bun", "create", "vite", targetName, "--template", "react-ts")
		}
	case project.FrameworkNext:
		switch pm {
		case "npm":
			cmd = exec.CommandContext(ctx, "npx", "--yes", "create-next-app@latest", targetName, "--ts", "--eslint", "--app", "--src-dir", "--import-alias", "@/*", "--use-npm", "--no-tailwind")
		case "pnpm":
			cmd = exec.CommandContext(ctx, "pnpm", "create", "next-app", targetName, "--ts", "--eslint", "--app", "--src-dir", "--import-alias", "@/*", "--no-tailwind")
		case "yarn":
			cmd = exec.CommandContext(ctx, "yarn", "create", "next-app", targetName, "--ts", "--eslint", "--app", "--src-dir", "--import-alias", "@/*", "--no-tailwind")
		case "bun":
			cmd = exec.CommandContext(ctx, "bunx", "create-next-app@latest", targetName, "--ts", "--eslint", "--app", "--src-dir", "--import-alias", "@/*", "--no-tailwind")
		}
	case project.FrameworkTanStack:
		cmd = exec.CommandContext(ctx, "npx", "--yes", "@tanstack/cli", "create", targetName, "--framework", "React", "--blank", "-y", "--package-manager", pm)
	default:
		return fmt.Errorf("unsupported framework %q", framework)
	}
	cmd.Dir = parent
	cmd.Stdin = streams.In
	cmd.Stdout = streams.Out
	cmd.Stderr = streams.Err
	fmt.Fprintf(streams.Out, "Creating %s project in %s...\n", framework, root)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("project scaffolding failed: %w", err)
	}
	return nil
}

func runModule(ctx context.Context, args []string, streams IO) error {
	if len(args) == 0 || args[0] != "add" {
		if wantsHelp(args) {
			commandHelp(streams.Out, "module")
			return nil
		}
		return errors.New("usage: modulr module add <name> [flags]")
	}
	if wantsHelp(args[1:]) {
		commandHelp(streams.Out, "module add")
		return nil
	}
	fs, f, err := parseCommon("module add", args[1:], commonFlags{dir: "."})
	if err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: modulr module add <name> [flags]")
	}
	name, err := project.ValidateModuleName(fs.Arg(0))
	if err != nil {
		return err
	}
	info, err := project.Detect(f.dir, project.Framework(strings.ToLower(f.framework)))
	if err != nil {
		return err
	}
	p := prompt.New(streams.In, streams.Out)
	boilerplate, err := chooseBoilerplate(f, p)
	if err != nil {
		return err
	}
	files := generate.ModuleFiles(generate.ModuleOptions{Name: name, AppRoot: info.AppRoot, Boilerplate: boilerplate})
	res, err := generate.Apply(info.Root, files, generate.Options{Force: f.force, DryRun: f.dryRun})
	if err != nil {
		return err
	}
	printResult(streams.Out, "Module "+name, res, f.dryRun)
	fmt.Fprintf(streams.Out, "Location: %s\n", filepath.Join(info.AppRoot, "modules", name))
	return nil
}

func runTable(ctx context.Context, args []string, streams IO) error {
	if len(args) == 0 || args[0] != "init" {
		if wantsHelp(args) {
			commandHelp(streams.Out, "table")
			return nil
		}
		return errors.New("usage: modulr table init [flags]")
	}
	if wantsHelp(args[1:]) {
		commandHelp(streams.Out, "table init")
		return nil
	}
	fs, f, err := parseCommon("table init", args[1:], commonFlags{dir: "."})
	if err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("table init does not accept positional arguments")
	}
	info, err := project.Detect(f.dir, project.Framework(strings.ToLower(f.framework)))
	if err != nil {
		return err
	}
	files := generate.TableFiles(info.AppRoot)
	res, err := generate.Apply(info.Root, files, generate.Options{Force: f.force, DryRun: f.dryRun})
	if err != nil {
		return err
	}
	printResult(streams.Out, "DataTable starter", res, f.dryRun)
	fmt.Fprintln(streams.Out, "Note: this is a dependency-free typed rendering baseline; add sorting, filtering, pagination, and selection as explicit capabilities.")
	return nil
}

func chooseBoilerplate(f *commonFlags, p *prompt.Reader) (bool, error) {
	if f.boilerplate {
		return true, nil
	}
	if f.structureOnly {
		return false, nil
	}
	if f.yes {
		return false, nil
	}
	return p.Confirm("Generate starter boilerplate files? (Choose no for folder structure only)", false)
}
func printResult(w io.Writer, label string, res generate.Result, dry bool) {
	verb := "Created"
	if dry {
		verb = "Would create"
	}
	fmt.Fprintf(w, "%s: %d files\n", label, len(res.Created))
	for _, p := range res.Created {
		fmt.Fprintf(w, "  %s %s\n", verb, p)
	}
	for _, p := range res.Skipped {
		fmt.Fprintf(w, "  Skipped (already exists): %s\n", p)
	}
}
func fileExists(p string) bool { st, err := os.Stat(p); return err == nil && !st.IsDir() }
func dirIsEmpty(p string) bool {
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	_, err = f.Readdirnames(1)
	return err == io.EOF
}

func wantsHelp(args []string) bool {
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			return true
		}
	}
	return false
}

func commandHelp(w io.Writer, command string) {
	fmt.Fprintf(w, "Usage: modulr %s [flags]\n\nFlags:\n  --dir <path>             Project directory (default: .)\n  --framework <name>       auto, vite, next, tanstack\n  --package-manager <pm>   npm, pnpm, yarn, bun (new projects)\n  --boilerplate            Generate starter source files\n  --structure-only         Generate directories only\n  --yes                    Accept defaults without prompting\n  --dry-run                Preview generated paths\n  --force                  Overwrite existing generated files\n  -h, --help               Show this help\n", command)
}
