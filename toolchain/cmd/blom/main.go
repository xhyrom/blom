// Command blom compiles and runs Blom programs.
//
//	blom run   [flags] <file.blom> [args...]
//	blom build [flags] <file.blom>
//	blom ir    [flags] <file.blom>
//	blom asm   [flags] <file.blom>
package main

import (
	"blom/driver"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const version = "0.1.0-dev"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage(os.Stderr)
		return 2
	}

	command, rest := args[0], args[1:]

	switch command {
	case "run":
		return cmdRun(rest)
	case "build":
		return cmdBuild(rest)
	case "ir":
		return cmdEmit(rest, "ir", driver.EmitIR)
	case "asm":
		return cmdEmit(rest, "asm", driver.EmitAssembly)
	case "std":
		return cmdStd()
	case "version", "-version", "--version":
		fmt.Printf("blom %s\n", version)
		return 0
	case "help", "-h", "-help", "--help":
		usage(os.Stdout)
		return 0
	}

	fmt.Fprintf(os.Stderr, "blom: unknown command %q\n\n", command)
	usage(os.Stderr)
	return 2
}

func usage(w io.Writer) {
	fmt.Fprint(w, `Blom — a small compiled programming language

Usage:
  blom run   [flags] <file.blom> [args...]   compile and run a program
  blom build [flags] <file.blom>             compile to a native executable
  blom ir    [flags] <file.blom>             print the generated QBE IL
  blom asm   [flags] <file.blom>             print the generated assembly
  blom std                                   print the standard library path
  blom version                               print the version

Flags:
  -o <file>        output file (build: defaults to the source name; ir/asm: stdout)
  -I <dir>         add a directory to the module search path (repeatable)
  -std <dir>       standard library directory (default: $BLOM_STD or auto-detected)
  -target <name>   QBE target: amd64_sysv, amd64_apple, amd64_win, arm64, arm64_apple, rv64

Environment:
  BLOM_STD   standard library directory
  QBE, CC    qbe and C compiler executables (default: qbe, cc)
`)
}

type searchPaths []string

func (s *searchPaths) String() string     { return strings.Join(*s, ",") }
func (s *searchPaths) Set(v string) error { *s = append(*s, v); return nil }

type commandFlags struct {
	set     *flag.FlagSet
	output  string
	options driver.Options
	include searchPaths
}

func newFlags(name string) *commandFlags {
	f := &commandFlags{set: flag.NewFlagSet(name, flag.ContinueOnError)}
	f.set.SetOutput(io.Discard)
	f.set.StringVar(&f.output, "o", "", "output file")
	f.set.Var(&f.include, "I", "module search path")
	f.set.StringVar(&f.options.StdPath, "std", "", "standard library directory")
	f.set.StringVar(&f.options.Target, "target", "", "QBE target")
	return f
}

// parse parses flags around a single source file argument and returns the
// file plus any arguments after it (when allowTrailing is set they are
// passed to the program instead of being parsed as flags).
func (f *commandFlags) parse(args []string, allowTrailing bool) (string, []string, error) {
	if err := f.set.Parse(args); err != nil {
		return "", nil, err
	}

	rest := f.set.Args()
	if len(rest) == 0 {
		return "", nil, errors.New("no input file")
	}

	file, trailing := rest[0], rest[1:]

	if !allowTrailing && len(trailing) > 0 {
		// allow flags after the file: `blom build main.blom -o main`
		if err := f.set.Parse(trailing); err != nil {
			return "", nil, err
		}
		if extra := f.set.Args(); len(extra) > 0 {
			return "", nil, fmt.Errorf("unexpected argument %q", extra[0])
		}
		trailing = nil
	}

	f.options.SearchPaths = f.include
	return file, trailing, nil
}

func fail(command string, err error) int {
	fmt.Fprintf(os.Stderr, "blom %s: %v\n", command, err)
	return 1
}

func cmdBuild(args []string) int {
	f := newFlags("build")
	file, _, err := f.parse(args, false)
	if err != nil {
		return fail("build", err)
	}

	output := f.output
	if output == "" {
		output = strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	}

	if err := driver.Build(file, output, f.options); err != nil {
		return fail("build", err)
	}

	return 0
}

func cmdRun(args []string) int {
	f := newFlags("run")
	file, programArgs, err := f.parse(args, true)
	if err != nil {
		return fail("run", err)
	}

	work, err := os.MkdirTemp("", "blom-run-*")
	if err != nil {
		return fail("run", err)
	}
	defer os.RemoveAll(work)

	executable := filepath.Join(work, strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
	if err := driver.Build(file, executable, f.options); err != nil {
		return fail("run", err)
	}

	program := exec.Command(executable, programArgs...)
	program.Stdin = os.Stdin
	program.Stdout = os.Stdout
	program.Stderr = os.Stderr

	if err := program.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if code := exit.ExitCode(); code >= 0 {
				return code
			}

			// killed by a signal: report it like a shell would
			fmt.Fprintf(os.Stderr, "blom run: %v\n", err)
			if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
				return 128 + int(status.Signal())
			}
			return 1
		}

		return fail("run", err)
	}

	return 0
}

func cmdEmit(args []string, name string, emit func(string, driver.Options) (string, error)) int {
	f := newFlags(name)
	file, _, err := f.parse(args, false)
	if err != nil {
		return fail(name, err)
	}

	out, err := emit(file, f.options)
	if err != nil {
		return fail(name, err)
	}

	if f.output == "" {
		fmt.Print(out)
		return 0
	}

	if err := os.WriteFile(f.output, []byte(out), 0o644); err != nil {
		return fail(name, err)
	}

	return 0
}

func cmdStd() int {
	path, err := driver.FindStd()
	if err != nil {
		return fail("std", err)
	}

	fmt.Println(path)
	return 0
}
