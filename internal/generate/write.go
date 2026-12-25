package generate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Options struct {
	Force  bool
	DryRun bool
}
type Result struct {
	Created []string
	Skipped []string
}

type File struct {
	Path    string
	Content string
}

func Apply(root string, files []File, opts Options) (Result, error) {
	var result Result
	// Validate the complete plan before writing anything. This prevents partial
	// output when a later path is unsafe or an existing file would be overwritten.
	for _, f := range files {
		if filepath.IsAbs(f.Path) {
			return result, fmt.Errorf("refusing absolute output path %q", f.Path)
		}
		clean := filepath.Clean(f.Path)
		if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return result, fmt.Errorf("refusing unsafe output path %q", f.Path)
		}
		if err := rejectSymlinkParents(root, clean); err != nil {
			return result, err
		}
		full := filepath.Join(root, clean)
		if _, err := os.Lstat(full); err == nil && !opts.Force {
			result.Skipped = append(result.Skipped, clean)
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return result, fmt.Errorf("inspect %s: %w", clean, err)
		}
	}
	if opts.DryRun {
		for _, f := range files {
			if contains(result.Skipped, filepath.Clean(f.Path)) {
				continue
			}
			result.Created = append(result.Created, filepath.Clean(f.Path))
		}
		return result, nil
	}
	for _, f := range files {
		clean := filepath.Clean(f.Path)
		if contains(result.Skipped, clean) {
			continue
		}
		full := filepath.Join(root, clean)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return result, fmt.Errorf("create directory for %s: %w", clean, err)
		}
		// Write to a temporary sibling then rename, so readers never see a partial file.
		tmp, err := os.CreateTemp(filepath.Dir(full), ".modulr-*")
		if err != nil {
			return result, fmt.Errorf("create temporary file for %s: %w", clean, err)
		}
		name := tmp.Name()
		if _, err = tmp.WriteString(f.Content); err == nil {
			err = tmp.Sync()
		}
		closeErr := tmp.Close()
		if err == nil {
			err = closeErr
		}
		if err == nil {
			err = os.Chmod(name, 0o644)
		}
		if err == nil {
			err = os.Rename(name, full)
		}
		if err != nil {
			_ = os.Remove(name)
			return result, fmt.Errorf("write %s: %w", clean, err)
		}
		result.Created = append(result.Created, clean)
	}
	sort.Strings(result.Created)
	sort.Strings(result.Skipped)
	return result, nil
}

func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

// rejectSymlinkParents prevents a generated relative path from escaping the
// target project through a pre-existing symlink in one of its parent folders.
func rejectSymlinkParents(root, relative string) error {
	parts := strings.Split(filepath.Clean(relative), string(filepath.Separator))
	current := root
	for _, part := range parts[:len(parts)-1] {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect output parent %s: %w", current, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to write through symlinked directory %s", current)
		}
	}
	return nil
}
