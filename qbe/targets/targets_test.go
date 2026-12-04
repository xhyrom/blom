package targets_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xhyrom/blom/qbe/targets"
)

func TestParse(t *testing.T) {
	for _, tgt := range targets.All() {
		got, err := targets.Parse(string(tgt))
		if err != nil || got != tgt {
			t.Errorf("Parse(%q) = %q, %v", tgt, got, err)
		}
	}
	if _, err := targets.Parse("amd64_win"); err == nil || !strings.Contains(err.Error(), "amd64_sysv") {
		t.Errorf("Parse(amd64_win) error = %v, want one listing valid targets", err)
	}
}

func TestDefault(t *testing.T) {
	want := targets.AMD64SysV
	switch {
	case runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "ios"):
		want = targets.ARM64Apple
	case runtime.GOARCH == "arm64":
		want = targets.ARM64
	case runtime.GOARCH == "riscv64":
		want = targets.RV64
	case runtime.GOOS == "darwin":
		want = targets.AMD64Apple
	}
	if got := targets.Default(); got != want {
		t.Errorf("Default() = %q, want %q", got, want)
	}
}

func TestLookPathEnv(t *testing.T) {
	t.Setenv("QBE", filepath.Join(t.TempDir(), "no-such-qbe"))
	if _, err := targets.LookPath(); err == nil {
		t.Error("LookPath() succeeded with a missing $QBE")
	}
	if _, err := targets.Compile(context.Background(), "", targets.AMD64SysV); err == nil {
		t.Error("Compile() succeeded with a missing $QBE")
	}

	if runtime.GOOS == "windows" {
		return
	}
	fake := filepath.Join(t.TempDir(), "fake-qbe")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\necho \"args: $*\"\ncat\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QBE", fake)
	got, err := targets.LookPath()
	if err != nil || got != fake {
		t.Fatalf("LookPath() = %q, %v; want %q", got, err, fake)
	}
	out, err := targets.Compile(context.Background(), "IL", targets.RV64)
	if err != nil {
		t.Fatal(err)
	}
	if want := "args: -t rv64 -\nIL"; out != want {
		t.Errorf("Compile() = %q, want %q", out, want)
	}
}

func lookQBE(t *testing.T) {
	t.Helper()
	if _, err := targets.LookPath(); err != nil {
		t.Skip(err)
	}
}

func TestCompileError(t *testing.T) {
	lookQBE(t)
	il := "function w $f() {\n@start\n\t%x =w bogus 1\n\tret %x\n}\n"
	_, err := targets.Compile(context.Background(), il, targets.AMD64SysV)
	if err == nil {
		t.Fatal("Compile() accepted invalid IL")
	}
	if !strings.Contains(err.Error(), "bogus") {
		t.Errorf("error %q does not include qbe's diagnostic", err)
	}
}

func TestCompileUnknownTarget(t *testing.T) {
	if _, err := targets.Compile(context.Background(), "", targets.Target("pdp11")); err == nil {
		t.Error("Compile() accepted an unknown target")
	}
}

func TestCompileCanceled(t *testing.T) {
	lookQBE(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := targets.Compile(ctx, "", targets.AMD64SysV); err == nil {
		t.Error("Compile() succeeded with a canceled context")
	}
}
