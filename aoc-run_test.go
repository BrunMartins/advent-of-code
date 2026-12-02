package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The script's "today" in tests, provided by a fake date command.
const fakeTodayYear, fakeTodayDay = 2026, 20

// runAOCScript copies aoc-run.sh into a fresh temp folder (so it only sees the
// solutions a test sets up) and returns a function that runs it there, with a
// fake date command on PATH so that "today" is fixed.
func runAOCScript(t *testing.T) (dir string, run func(args ...string) (string, int)) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}

	dir = t.TempDir()
	script, err := os.ReadFile("aoc-run.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "aoc-run.sh"), script, 0755); err != nil {
		t.Fatal(err)
	}

	realDate, err := exec.LookPath("date")
	if err != nil {
		t.Skip("date not available")
	}
	binDir := t.TempDir()
	fakeDate := fmt.Sprintf("#!/bin/sh\ncase \"$1\" in\n  +%%Y) echo %d ;;\n  +%%d) echo %02d ;;\n  *) exec %q \"$@\" ;;\nesac\n",
		fakeTodayYear, fakeTodayDay, realDate)
	if err := os.WriteFile(filepath.Join(binDir, "date"), []byte(fakeDate), 0755); err != nil {
		t.Fatal(err)
	}
	path := binDir + string(os.PathListSeparator) + os.Getenv("PATH")

	return dir, func(args ...string) (string, int) {
		t.Helper()
		cmd := exec.Command("bash", append([]string{"./aoc-run.sh"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "PATH="+path)
		out, err := cmd.CombinedOutput()
		code := 0
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		return string(out), code
	}
}

// writeSolution creates <year>/dayNN/day<N>.<ext>, padded past the 50 lines
// the script uses to auto-detect which languages have a real solution, plus a
// puzzle-test.txt so the default test mode has an example input to run on.
func writeSolution(t *testing.T, root string, year, day int, ext, code string, padded bool) {
	t.Helper()
	dir := filepath.Join(root, fmt.Sprint(year), fmt.Sprintf("day%02d", day))
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if padded {
		code += strings.Repeat("//\n", 60)
	}
	if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("day%d.%s", day, ext)), []byte(code), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "puzzle-test.txt"), []byte("example\n"), 0644); err != nil {
		t.Fatal(err)
	}
}

func requireTool(t *testing.T, name string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("%s not available", name)
	}
}

const (
	// Both print the TEST_MODE they were run with.
	goHello = "package main\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() { fmt.Println(\"hello from go, TEST_MODE=\" + os.Getenv(\"TEST_MODE\")) }\n"
	jsHello = "console.log('hello from js, TEST_MODE=' + process.env.TEST_MODE);\n"
)

func TestRunAOCArguments(t *testing.T) {
	_, run := runAOCScript(t)

	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
	}{
		{"help", []string{"--help"}, 0, "Usage:"},
		{"short help", []string{"-h"}, 0, "Usage:"},
		{"unknown option", []string{"--bogus"}, 1, "Unknown option: --bogus"},
		{"day too high", []string{"-d", "26", "-y", "2024"}, 1, "Day must be between 1 and 25 for 2024, got 26"},
		{"day 25 ok before 2025", []string{"-d", "25", "-y", "2024"}, 1, "No solution files found at 2024/day25"},
		{"day 12 ok from 2025", []string{"-d", "12", "-y", "2025"}, 1, "No solution files found at 2025/day12"},
		{"day 13 too high from 2025", []string{"-d", "13", "-y", "2025"}, 1, "Day must be between 1 and 12 for 2025, got 13"},
		{"today past end of short event", nil, 1, "Today is day 20, but 2026 only has 12 puzzles. Use --day to pick one"},
		{"today past end, older year ok", []string{"-y", "2020"}, 1, "No solution files found at 2020/day20"},
		{"explicit day defaults to this year", []string{"-d", "3"}, 1, "No solution files found at 2026/day03"},
		{"year too early", []string{"-d", "1", "-y", "2014"}, 1, "Year must be 2015 or later"},
		{"no solution files", []string{"-d", "1", "-y", "2024"}, 1, "No solution files found at 2024/day01"},
		{"missing go file", []string{"-d", "1", "-y", "2024", "-l", "go"}, 1, "Go file does not exist at 2024/day01/day1.go"},
		{"missing js file", []string{"-d", "1", "-y", "2024", "-l", "js"}, 1, "JavaScript file does not exist at 2024/day01/day1.js"},
		{"unsupported language", []string{"-d", "1", "-y", "2024", "-l", "rust"}, 1, "Unsupported language"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, code := run(tt.args...)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d\n%s", code, tt.wantCode, out)
			}
			if !strings.Contains(out, tt.wantOut) {
				t.Errorf("output does not contain %q:\n%s", tt.wantOut, out)
			}
		})
	}
}

func TestRunAOCRunsGo(t *testing.T) {
	requireTool(t, "go")
	dir, run := runAOCScript(t)
	writeSolution(t, dir, 2024, 3, "go", goHello, false)

	out, code := run("--day", "3", "--year", "2024", "--lang", "go")
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	for _, want := range []string{"Running Day 3, Year 2024 (Go)", "hello from go", "Total execution time:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func TestRunAOCRunsJS(t *testing.T) {
	requireTool(t, "node")
	dir, run := runAOCScript(t)
	writeSolution(t, dir, 2024, 3, "js", jsHello, false)

	out, code := run("-d", "3", "-y", "2024", "-l", "JavaScript")
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, out)
	}
	for _, want := range []string{"Running Day 3, Year 2024 (JavaScript)", "hello from js"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

func TestRunAOCAutoDetect(t *testing.T) {
	requireTool(t, "go")
	requireTool(t, "node")

	t.Run("only real solutions run", func(t *testing.T) {
		dir, run := runAOCScript(t)
		writeSolution(t, dir, 2024, 3, "go", goHello, true)  // real solution
		writeSolution(t, dir, 2024, 3, "js", jsHello, false) // short starter file

		out, code := run("-d", "3", "-y", "2024")
		if code != 0 {
			t.Fatalf("exit code %d:\n%s", code, out)
		}
		if !strings.Contains(out, "hello from go") || strings.Contains(out, "hello from js") {
			t.Errorf("expected only the Go solution to run:\n%s", out)
		}
	})

	t.Run("both languages", func(t *testing.T) {
		dir, run := runAOCScript(t)
		writeSolution(t, dir, 2024, 3, "go", goHello, true)
		writeSolution(t, dir, 2024, 3, "js", jsHello, true)

		out, code := run("-d", "3", "-y", "2024")
		if code != 0 {
			t.Fatalf("exit code %d:\n%s", code, out)
		}
		goAt, jsAt := strings.Index(out, "hello from go"), strings.Index(out, "hello from js")
		if goAt < 0 || jsAt < 0 {
			t.Errorf("expected both solutions to run:\n%s", out)
		}
	})

	t.Run("comma separated languages", func(t *testing.T) {
		dir, run := runAOCScript(t)
		writeSolution(t, dir, 2024, 3, "go", goHello, false)
		writeSolution(t, dir, 2024, 3, "js", jsHello, false)

		out, code := run("-d", "3", "-y", "2024", "-l", "go,js")
		if code != 0 {
			t.Fatalf("exit code %d:\n%s", code, out)
		}
		if !strings.Contains(out, "hello from go") || !strings.Contains(out, "hello from js") {
			t.Errorf("expected both solutions to run:\n%s", out)
		}
	})
}

func TestRunAOCTestMode(t *testing.T) {
	requireTool(t, "go")
	requireTool(t, "node")

	tests := []struct {
		name      string
		flags     []string
		wantMode  string
		wantInput string
	}{
		{"example input by default", nil, "TEST_MODE=true", "Input: puzzle-test.txt (test mode)"},
		{"real input with -r", []string{"-r"}, "TEST_MODE=false", "Input: puzzleinput.txt (real)"},
		{"real input with --real", []string{"--real"}, "TEST_MODE=false", "Input: puzzleinput.txt (real)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir, run := runAOCScript(t)
			writeSolution(t, dir, 2024, 3, "go", goHello, false)
			writeSolution(t, dir, 2024, 3, "js", jsHello, false)

			out, code := run(append([]string{"-d", "3", "-y", "2024", "-l", "go,js"}, tt.flags...)...)
			if code != 0 {
				t.Fatalf("exit code %d:\n%s", code, out)
			}
			for _, want := range []string{
				"hello from go, " + tt.wantMode,
				"hello from js, " + tt.wantMode,
				tt.wantInput,
			} {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
		})
	}
}

func TestRunAOCMissingExampleInput(t *testing.T) {
	requireTool(t, "node")

	for _, content := range map[string]*string{"missing": nil, "empty": new(string)} {
		dir, run := runAOCScript(t)
		writeSolution(t, dir, 2024, 3, "js", jsHello, false)
		testInput := filepath.Join(dir, "2024", "day03", "puzzle-test.txt")
		if content == nil {
			os.Remove(testInput)
		} else {
			os.WriteFile(testInput, []byte(*content), 0644)
		}

		out, code := run("-d", "3", "-y", "2024", "-l", "js")
		if code != 1 || !strings.Contains(out, "No example input at 2024/day03/puzzle-test.txt") || !strings.Contains(out, "use -r") {
			t.Errorf("expected the missing example error, got exit %d:\n%s", code, out)
		}
		if strings.Contains(out, "hello from js") {
			t.Errorf("the solution should not have run:\n%s", out)
		}

		// --real does not need the example input.
		out, code = run("-d", "3", "-y", "2024", "-l", "js", "-r")
		if code != 0 || !strings.Contains(out, "hello from js, TEST_MODE=false") {
			t.Errorf("--real should run without an example input, got exit %d:\n%s", code, out)
		}
	}
}
