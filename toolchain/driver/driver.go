// Package driver turns Blom source files into QBE IL, assembly and native
// executables. It is shared by the `blom` command and the end-to-end tests.
package driver

import (
	"context"

	"blom/compiler"
	"blom/compiler/codegen"
	"blom/parser"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/xhyrom/blom/qbe/targets"
)

// Options configure a compilation.
type Options struct {
	// StdPath overrides standard library discovery (see FindStd).
	StdPath string
	// SearchPaths are extra directories searched for imported modules.
	SearchPaths []string
	// CC is the C compiler used to assemble and link; defaults to $CC, then "cc".
	CC string
	// Target is the QBE target (amd64_sysv, arm64_apple, ...); empty means
	// the host.
	Target string
}

// EmitIR compiles file to QBE IL.
func EmitIR(file string, options Options) (string, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}

	std := options.StdPath
	if std == "" {
		// A missing std is only an error once a program imports from it.
		std, _ = FindStd()
	}

	program := parser.New(file).AST(file, string(content))

	comp := compiler.New(file, codegen.New(codegen.QBE), compiler.Options{
		StdPath:     std,
		SearchPaths: options.SearchPaths,
	})

	return comp.Compile(program)
}

// EmitAssembly compiles file to assembly for the configured target.
func EmitAssembly(file string, options Options) (string, error) {
	il, err := EmitIR(file, options)
	if err != nil {
		return "", err
	}

	return assemble(il, options)
}

// Build compiles file into a native executable at output.
func Build(file string, output string, options Options) error {
	asm, err := EmitAssembly(file, options)
	if err != nil {
		return err
	}

	work, err := os.MkdirTemp("", "blom-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)

	asmFile := filepath.Join(work, "out.s")
	if err := os.WriteFile(asmFile, []byte(asm), 0o644); err != nil {
		return err
	}

	if dir := filepath.Dir(output); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}

	cc := exec.Command(tool(options.CC, "CC", "cc"), asmFile, "-o", output, "-lm")
	var stderr bytes.Buffer
	cc.Stderr = &stderr

	if err := cc.Run(); err != nil {
		return fmt.Errorf("linking failed: %w\n%s", err, stderr.String())
	}

	return nil
}

func assemble(il string, options Options) (string, error) {
	target := targets.Default()
	if options.Target != "" {
		parsed, err := targets.Parse(options.Target)
		if err != nil {
			return "", err
		}
		target = parsed
	}

	if _, err := targets.LookPath(); err != nil {
		return "", fmt.Errorf("qbe not found: install it from https://c9x.me/compile/ or set $QBE")
	}

	asm, err := targets.Compile(context.Background(), il, target)
	if err != nil {
		return "", fmt.Errorf("qbe rejected the generated IL (this is a compiler bug): %w", err)
	}

	return asm, nil
}

func tool(explicit string, env string, fallback string) string {
	if explicit != "" {
		return explicit
	}

	if value := os.Getenv(env); value != "" {
		return value
	}

	return fallback
}
