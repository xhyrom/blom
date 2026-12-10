// Package tests runs Blom programs end to end: every testdata/*.blom file is
// compiled with the real `blom` binary (through qbe and cc) and executed.
//
// Expectations live next to the program:
//
//   - <name>.out holds the expected standard output (missing = empty)
//   - a `// expect-exit: N` line sets the expected exit code (default 0)
//   - a `// expect-error: text` line marks a program that must fail to
//     compile with an error message containing text (repeatable)
//   - a `// args: a b c` line passes arguments to the program
//   - a `// stdin: text` line feeds text (with \n escapes) to its input
//
// The programs in the repository's examples/ directory run too; their
// expected output lives in examples/<name>.out next to this file.
//
// Run `go test ./tests -update` to rewrite the .out files from actual output.
package tests

import (
	"blom/driver"
	"bufio"
	"bytes"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// The binary is built in a subprocess, which `go test` caching can't see.
// Importing the driver ties this test's cache entry to the compiler sources.
var _ = driver.FindStd

var update = flag.Bool("update", false, "rewrite .out files with the actual output")

var blom string

func TestMain(m *testing.M) {
	flag.Parse()

	dir, err := os.MkdirTemp("", "blom-e2e-*")
	if err != nil {
		panic(err)
	}

	blom = filepath.Join(dir, "blom")
	build := exec.Command("go", "build", "-o", blom, "../cmd/blom")
	build.Stdout = os.Stdout
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}

	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type expectation struct {
	exit   int
	errors []string
	args   []string
	stdin  string
}

var directive = regexp.MustCompile(`^//\s*(expect-exit|expect-error|args|stdin):\s*(.*)$`)

func parseExpectation(t *testing.T, file string) expectation {
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var exp expectation
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		match := directive.FindStringSubmatch(strings.TrimSpace(scanner.Text()))
		if match == nil {
			continue
		}

		switch match[1] {
		case "expect-exit":
			exp.exit, err = strconv.Atoi(strings.TrimSpace(match[2]))
			if err != nil {
				t.Fatalf("bad expect-exit: %v", err)
			}
		case "expect-error":
			exp.errors = append(exp.errors, strings.TrimSpace(match[2]))
		case "args":
			exp.args = strings.Fields(match[2])
		case "stdin":
			exp.stdin += strings.ReplaceAll(match[2], `\n`, "\n")
		}
	}

	return exp
}

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func requireTools(t *testing.T) {
	t.Helper()

	for _, tool := range []string{"qbe", "cc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
}

func TestPrograms(t *testing.T) {
	requireTools(t)

	type program struct{ source, golden string }
	var programs []program

	tests, err := filepath.Glob(filepath.Join("testdata", "*.blom"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range tests {
		programs = append(programs, program{file, strings.TrimSuffix(file, ".blom") + ".out"})
	}

	examples, err := filepath.Glob(filepath.Join("..", "..", "examples", "*.blom"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range examples {
		name := strings.TrimSuffix(filepath.Base(file), ".blom")
		programs = append(programs, program{file, filepath.Join("examples", name+".out")})
	}

	std, err := filepath.Abs(filepath.Join("..", "..", "std"))
	if err != nil {
		t.Fatal(err)
	}

	for _, p := range programs {
		file, golden := p.source, p.golden
		name := strings.TrimSuffix(filepath.Base(file), ".blom")
		if strings.HasPrefix(file, filepath.Join("..", "..", "examples")) {
			name = "examples/" + name
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			exp := parseExpectation(t, file)
			executable := filepath.Join(t.TempDir(), name)

			var stderr bytes.Buffer
			build := exec.Command(blom, "build", "-std", std, "-o", executable, file)
			build.Stderr = &stderr
			buildErr := build.Run()
			message := ansi.ReplaceAllString(stderr.String(), "")
			// Error excerpts quote the source, including its expectation
			// comments. Exclude those directives so an expectation cannot
			// pass merely because its text appears in the excerpt.
			var diagnostic strings.Builder
			for _, line := range strings.Split(message, "\n") {
				if !strings.Contains(line, "expect-error:") {
					diagnostic.WriteString(line + "\n")
				}
			}
			message = diagnostic.String()

			if len(exp.errors) > 0 {
				if buildErr == nil {
					t.Fatalf("expected compilation to fail with %q, but it succeeded", exp.errors)
				}

				for _, want := range exp.errors {
					if !strings.Contains(message, want) {
						t.Errorf("compiler error does not mention %q:\n%s", want, message)
					}
				}

				return
			}

			if buildErr != nil {
				t.Fatalf("compilation failed: %v\n%s", buildErr, message)
			}

			var stdout bytes.Buffer
			program := exec.Command(executable, exp.args...)
			program.Stdin = strings.NewReader(exp.stdin)
			program.Stdout = &stdout
			program.Stderr = os.Stderr

			exit := 0
			if err := program.Run(); err != nil {
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					t.Fatalf("running program: %v", err)
				}
				exit = exitErr.ExitCode()
				if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
					exit = 128 + int(status.Signal()) // like a shell reports it
				}
			}

			if exit != exp.exit {
				t.Errorf("exit code = %d, want %d", exit, exp.exit)
			}

			if *update {
				if stdout.Len() == 0 {
					os.Remove(golden)
				} else if err := os.WriteFile(golden, stdout.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}

			want, err := os.ReadFile(golden)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}

			if got := stdout.String(); got != string(want) {
				t.Errorf("stdout mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
			}
		})
	}
}
