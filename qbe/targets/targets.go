// Package targets drives the qbe binary to compile IL into assembly for one
// of its targets.
package targets

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Target is a qbe code generation target, as passed to qbe -t.
type Target string

const (
	AMD64SysV  Target = "amd64_sysv"
	AMD64Apple Target = "amd64_apple"
	ARM64      Target = "arm64"
	ARM64Apple Target = "arm64_apple"
	RV64       Target = "rv64"
	// AMD64Win needs qbe 1.3 or newer.
	AMD64Win Target = "amd64_win"
)

// All returns every supported target.
func All() []Target {
	return []Target{AMD64SysV, AMD64Apple, AMD64Win, ARM64, ARM64Apple, RV64}
}

// Default returns the target matching the host running the program.
func Default() Target {
	return forHost(runtime.GOOS, runtime.GOARCH)
}

func forHost(goos, goarch string) Target {
	switch goarch {
	case "arm64":
		if goos == "darwin" || goos == "ios" {
			return ARM64Apple
		}
		return ARM64
	case "riscv64":
		return RV64
	}
	switch goos {
	case "darwin":
		return AMD64Apple
	case "windows":
		return AMD64Win
	}
	return AMD64SysV
}

// Parse returns the target named s.
func Parse(s string) (Target, error) {
	for _, t := range All() {
		if string(t) == s {
			return t, nil
		}
	}
	names := make([]string, 0, len(All()))
	for _, t := range All() {
		names = append(names, string(t))
	}
	return "", fmt.Errorf("unknown qbe target %q (want one of %s)", s, strings.Join(names, ", "))
}

// LookPath returns the path of the qbe binary: the QBE environment variable
// when set (a path or a command name), otherwise qbe from PATH.
func LookPath() (string, error) {
	name := "qbe"
	if env := os.Getenv("QBE"); env != "" {
		name = env
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("qbe not found: %w", err)
	}
	return path, nil
}

// Compile runs qbe -t t on il and returns the generated assembly. When qbe
// fails, the error includes its diagnostics.
func Compile(ctx context.Context, il string, t Target) (string, error) {
	if _, err := Parse(string(t)); err != nil {
		return "", err
	}
	path, err := LookPath()
	if err != nil {
		return "", err
	}
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, path, "-t", string(t), "-")
	cmd.Stdin = strings.NewReader(il)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return "", fmt.Errorf("qbe: %w", ctxErr)
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("qbe: %w: %s", err, msg)
		}
		return "", fmt.Errorf("qbe: %w", err)
	}
	return stdout.String(), nil
}
