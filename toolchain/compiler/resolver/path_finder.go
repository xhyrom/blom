package resolver

import (
	"os"
	"path/filepath"
	"strings"
)

// findModulePath locates the file for importPath. Imports starting with
// `std/` come from the standard library; everything else is looked up next to
// the importing file first, then in the configured search paths.
func (r *ModuleResolver) findModulePath(importingFile string, importPath string) (string, error) {
	relative := filepath.FromSlash(importPath) + ".blom"

	if rest, ok := strings.CutPrefix(importPath, "std/"); ok {
		if r.StandardLibPath == "" {
			return "", os.ErrNotExist
		}

		return existing(filepath.Join(r.StandardLibPath, filepath.FromSlash(rest)+".blom"))
	}

	candidates := []string{filepath.Join(filepath.Dir(importingFile), relative)}
	for _, searchPath := range r.SearchPaths {
		candidates = append(candidates, filepath.Join(searchPath, relative))
	}

	for _, candidate := range candidates {
		if path, err := existing(candidate); err == nil {
			return path, nil
		}
	}

	return "", os.ErrNotExist
}

func existing(path string) (string, error) {
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		return "", os.ErrNotExist
	}

	return path, nil
}
