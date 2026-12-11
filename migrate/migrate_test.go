// Package migrate holds the programs of the pages on moving to ox. Each
// folder is one program, written with ox and with the packages that a
// program moves from, such as notes/cobra and notes/ox. The command lines of
// runs.txt run with each of them.
//
// TestMigrate builds each program and runs each command line. A command line
// that starts with "~ " can print what the package prints, such as its help,
// so its output differs by package. Each other command line must print the
// same with each package, so that the programs do the same thing. The test
// writes the transcript of each program in output-NAME.txt, which the pages
// show with ::compare (docs/CONTENT.md). Write the files again with:
//
//	go test ./... -update
//
// The runner is a copy of the one in examples/examples_test.go, because this
// is a module of its own. Change both together.
package migrate

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write output-NAME.txt again")

// home is the home folder of each run. See examples/examples_test.go.
const home = "/home/gopher"

func TestMigrate(t *testing.T) {
	t.Parallel()
	apps, err := filepath.Glob("*/runs.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(apps) == 0 {
		t.Fatal("expected programs, got none")
	}
	bin := t.TempDir()
	for _, file := range apps {
		app := filepath.Dir(file)
		t.Run(app, func(t *testing.T) {
			t.Parallel()
			runs, err := ReadRuns(file)
			if err != nil {
				t.Fatal(err)
			}
			mains, err := filepath.Glob(filepath.Join(app, "*", "main.go"))
			if err != nil {
				t.Fatal(err)
			}
			if len(mains) < 2 {
				t.Fatalf("expected two programs or more, got %d", len(mains))
			}
			// the output of each run, by package
			outs := make(map[string][][]byte)
			for _, main := range mains {
				pkg := filepath.Base(filepath.Dir(main))
				exe := filepath.Join(bin, app+"-"+pkg, runs[0].Name)
				build := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", exe, "./"+filepath.Dir(main))
				build.Env = append(os.Environ(), "GOWORK=off")
				if out, err := build.CombinedOutput(); err != nil {
					t.Fatalf("build %s: %v\n%s", main, err, out)
				}
				var buf bytes.Buffer
				for _, run := range runs {
					out := run.Run(t, exe, app)
					outs[pkg] = append(outs[pkg], out)
					buf.WriteString("$ " + run.Line + "\n")
					buf.Write(out)
				}
				check(t, filepath.Join(app, "output-"+pkg+".txt"), buf.Bytes())
			}
			for i, run := range runs {
				if run.Differs {
					continue
				}
				want := outs["ox"][i]
				for pkg, out := range outs {
					if !bytes.Equal(out[i], want) {
						t.Errorf("%s: %s prints what ox does not:\n%s\nox prints:\n%s", run.Line, pkg, out[i], want)
					}
				}
			}
		})
	}
}

// check compares got with the file path, or writes the file with -update.
func check(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v. Write it with: go test ./... -update", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the runs. Write it again with: go test ./... -update\n\ngot:\n%s", path, got)
	}
}

// Run is a command line of runs.txt.
type Run struct {
	// Line is the line as runs.txt holds it.
	Line string
	// Env holds the variables before the name, such as SERVE_LOG_LEVEL=debug.
	Env []string
	// Name is the name of the program.
	Name string
	// Args are the args after the name.
	Args []string
	// Head is the number of lines to keep, from a last "| head -N", or 0 to
	// keep each line.
	Head int
	// Differs is true for a line that starts with "~ ": its output can
	// differ by package.
	Differs bool
}

// ReadRuns reads the command lines of a runs.txt. A line is
// "[NAME=VALUE ...] program [args ...] [| head -N]". The words are split at
// spaces, and a word in single quotes keeps its spaces.
func ReadRuns(path string) ([]Run, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var runs []Run
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		run := Run{Line: line}
		if rest, ok := strings.CutPrefix(line, "~ "); ok {
			run.Line, run.Differs, line = rest, true, rest
		}
		if cmd, n, ok := strings.Cut(line, " | head -"); ok {
			if run.Head, err = strconv.Atoi(n); err != nil || run.Head < 1 {
				return nil, errors.New(path + ": bad head: " + line)
			}
			line = cmd
		}
		words, err := split(line)
		if err != nil {
			return nil, errors.New(path + ": " + err.Error() + ": " + line)
		}
		for len(words) != 0 && strings.Contains(words[0], "=") {
			run.Env, words = append(run.Env, words[0]), words[1:]
		}
		if len(words) == 0 {
			return nil, errors.New(path + ": no program: " + line)
		}
		run.Name, run.Args = words[0], words[1:]
		runs = append(runs, run)
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(runs) == 0 {
		return nil, errors.New(path + ": no runs")
	}
	return runs, nil
}

// split splits a line into words at spaces. A word in single quotes keeps
// its spaces.
func split(line string) ([]string, error) {
	var words []string
	var word strings.Builder
	in, quoted := false, false
	for _, r := range line {
		switch {
		case r == '\'':
			quoted, in = !quoted, true
		case r == ' ' && !quoted:
			if in {
				words, in = append(words, word.String()), false
				word.Reset()
			}
		default:
			word.WriteRune(r)
			in = true
		}
	}
	if quoted {
		return nil, errors.New("a quote is not closed")
	}
	if in {
		words = append(words, word.String())
	}
	return words, nil
}

// Run runs the command line with the program exe in dir, and returns what it
// writes to standard output and standard error, in order. A run that exits
// with an error ends with the exit status, as a shell shows it with $?.
func (run Run) Run(t *testing.T, exe, dir string) []byte {
	t.Helper()
	cmd := exec.Command(exe, run.Args...)
	// the name of the program, as a shell gives it, and not the path of exe
	cmd.Args[0] = run.Name
	cmd.Dir = dir
	// the same environment on each computer
	cmd.Env = append([]string{"HOME=" + home, "PATH=/usr/bin:/bin", "LANG=C.UTF-8", "COLUMNS=80"}, run.Env...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		t.Fatalf("%s: %v", run.Line, err)
	}
	b := out.Bytes()
	if run.Head != 0 {
		lines := bytes.SplitAfter(b, []byte("\n"))
		if len(lines) > run.Head {
			b = bytes.Join(lines[:run.Head], nil)
		}
	}
	if len(b) != 0 && b[len(b)-1] != '\n' {
		b = append(b, '\n')
	}
	if ee != nil {
		b = append(b, "(exit status "+strconv.Itoa(ee.ExitCode())+")\n"...)
	}
	return b
}
