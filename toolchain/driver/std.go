package driver

import (
	"errors"
	"os"
	"path/filepath"
)

// StdEnv is the environment variable that points at the standard library.
const StdEnv = "BLOM_STD"

// ErrStdNotFound is returned when no standard library directory can be found.
var ErrStdNotFound = errors.New("cannot find the Blom standard library; set " + StdEnv + " to its directory")

// FindStd locates the standard library directory, trying in order:
//
//  1. $BLOM_STD
//  2. next to the executable: <exe>/../std, <exe>/../share/blom/std, <exe>/std
//  3. a `std` directory in the working directory or any of its parents
//     (useful when running from a checkout with `go run`)
func FindStd() (string, error) {
	if env := os.Getenv(StdEnv); env != "" {
		if isStd(env) {
			return filepath.Abs(env)
		}

		return "", errors.New(StdEnv + " does not point at a directory: " + env)
	}

	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}

		dir := filepath.Dir(exe)
		for _, candidate := range []string{
			filepath.Join(dir, "..", "std"),
			filepath.Join(dir, "..", "share", "blom", "std"),
			filepath.Join(dir, "std"),
			// toolchain/bin/blom inside a checkout
			filepath.Join(dir, "..", "..", "std"),
		} {
			if isStd(candidate) {
				return filepath.Abs(candidate)
			}
		}
	}

	if dir, err := os.Getwd(); err == nil {
		for {
			if candidate := filepath.Join(dir, "std"); isStd(candidate) {
				return candidate, nil
			}

			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	return "", ErrStdNotFound
}

// isStd reports whether dir looks like a Blom standard library.
func isStd(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "io.blom"))
	return err == nil && !info.IsDir()
}
