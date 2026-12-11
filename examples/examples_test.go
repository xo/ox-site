// Package examples holds the programs that the pages of the site show. Each
// folder is a program, with the command lines of runs.txt and the transcript
// of those runs in output.txt. The directive ::program of a page shows the
// program and its transcript, and ::run shows one run (docs/CONTENT.md).
//
// TestExamples builds each program, runs its command lines, and compares the
// transcript with output.txt. Write the files again with:
//
//	go test ./examples -update
package examples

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

var update = flag.Bool("update", false, "write output.txt again")

// home is the home folder of each run. It does not exist, so a program reads
// no config file of the computer, and a path in its output is the same on
// each computer.
const home = "/home/gopher"

func TestExamples(t *testing.T) {
	t.Parallel()
	dirs, err := filepath.Glob("*/main.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatal("expected programs, got none")
	}
	bin := t.TempDir()
	for _, file := range dirs {
		dir := filepath.Dir(file)
		t.Run(dir, func(t *testing.T) {
			t.Parallel()
			runs, err := ReadRuns(filepath.Join(dir, "runs.txt"))
			if err != nil {
				t.Fatal(err)
			}
			exe := filepath.Join(bin, runs[0].Name)
			build := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", exe, ".")
			build.Dir = dir
			build.Env = append(os.Environ(), "GOWORK=off")
			if out, err := build.CombinedOutput(); err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			var buf bytes.Buffer
			for _, run := range runs {
				if run.Name != runs[0].Name {
					t.Fatalf("%s: expected the program %s, got: %s", run.Line, runs[0].Name, run.Name)
				}
				buf.WriteString("$ " + run.Line + "\n")
				buf.Write(run.Run(t, exe, dir))
			}
			path := filepath.Join(dir, "output.txt")
			if *update {
				if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v. Write it with: go test ./examples -update", err)
			}
			if got := buf.String(); got != string(want) {
				t.Errorf("%s differs from the runs. Write it again with: go test ./examples -update\n\ngot:\n%s", path, got)
			}
		})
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
