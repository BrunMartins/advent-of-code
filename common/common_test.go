package common

import (
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// writeTempFile writes a file with the given content and returns it opened.
func writeTempFile(t *testing.T, content string) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

// writeNextToCaller creates a file in this test file's folder, which is where
// OpenPuzzleInput looks (it resolves paths relative to its caller's source file).
func writeNextToCaller(t *testing.T, name, content string) {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(thisFile), name)
	if _, err := os.Stat(path); err == nil {
		t.Skipf("%s already exists, not overwriting it", path)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(path) })
}

func readAll(t *testing.T, f *os.File) string {
	t.Helper()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestOpenPuzzleInput(t *testing.T) {
	t.Setenv("TEST_MODE", "") // nil follows TEST_MODE, so make sure it's off
	writeNextToCaller(t, "puzzleinput.txt", "real input")
	writeNextToCaller(t, "puzzle-test.txt", "test input")

	tests := []struct {
		name     string
		testMode *bool
		want     string
	}{
		{"nil reads the real input", nil, "real input"},
		{"false reads the real input", &Falsy, "real input"},
		{"true reads the test input", &Truthy, "test input"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := OpenPuzzleInput(tt.testMode)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if got := readAll(t, f); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOpenPuzzleInputMissingFile(t *testing.T) {
	// No puzzle-test.txt exists next to this file.
	if f, err := OpenPuzzleInput(&Truthy); err == nil {
		f.Close()
		t.Fatal("expected an error for a missing file")
	}
}

func TestGetInputLineScanner(t *testing.T) {
	scanner := GetInputLineScanner(writeTempFile(t, "a b\n\nc\n"))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if want := []string{"a b", "", "c"}; !reflect.DeepEqual(lines, want) {
		t.Errorf("got %q, want %q", lines, want)
	}
}

func TestGetWholeInputContent(t *testing.T) {
	// Lines are joined without separators.
	if got := GetWholeInputContent(writeTempFile(t, "abc\ndef\r\nghi")); got != "abcdefghi" {
		t.Errorf("got %q", got)
	}
	if got := GetWholeInputContent(writeTempFile(t, "")); got != "" {
		t.Errorf("empty file: got %q", got)
	}
}

func TestSplitString(t *testing.T) {
	got := SplitString("  7 6\t4  2\n1 ")
	if want := []string{"7", "6", "4", "2", "1"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := SplitString("   "); len(got) != 0 {
		t.Errorf("whitespace only: got %q", got)
	}
}

func TestArrayAtoI(t *testing.T) {
	got := ArrayAtoI([]string{"1", "-2", "30"})
	if want := []int{1, -2, 30}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := ArrayAtoI(nil); len(got) != 0 {
		t.Errorf("nil: got %v", got)
	}
}

func TestArrayAtoIPanicsOnBadNumber(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic")
		}
	}()
	ArrayAtoI([]string{"1", "x"})
}

func TestMin(t *testing.T) {
	tests := [][3]int{{1, 2, 1}, {2, 1, 1}, {-3, 3, -3}, {5, 5, 5}}
	for _, tt := range tests {
		if got := Min(tt[0], tt[1]); got != tt[2] {
			t.Errorf("Min(%d, %d) = %d, want %d", tt[0], tt[1], got, tt[2])
		}
	}
}

func TestReverseString(t *testing.T) {
	for in, want := range map[string]string{"": "", "a": "a", "abc": "cba", "héllo": "olléh"} {
		if got := ReverseString(in); got != want {
			t.Errorf("ReverseString(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStringToStringArray(t *testing.T) {
	tests := map[string][]string{
		"":      {},
		"abc":   {"a", "b", "c"},
		"héllo": {"h", "é", "l", "l", "o"},
	}
	for in, want := range tests {
		got := StringToStringArray(in)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("StringToStringArray(%q) = %q, want %q", in, got, want)
		}
		if strings.Join(got, "") != in {
			t.Errorf("StringToStringArray(%q) does not join back to the input", in)
		}
	}
}

func TestStringArrayContains(t *testing.T) {
	slice := []string{"a", "bc"}
	tests := map[string]bool{"a": true, "bc": true, "b": false, "": false}
	for target, want := range tests {
		if got := StringArrayContains(slice, target); got != want {
			t.Errorf("StringArrayContains(%q) = %v, want %v", target, got, want)
		}
	}
	if StringArrayContains(nil, "a") {
		t.Error("nil slice should not contain anything")
	}
}

func TestIsTestMode(t *testing.T) {
	tests := map[string]bool{"true": true, "TRUE": true, " 1 ": true, "false": false, "0": false, "yes": false, "": false}
	for value, want := range tests {
		t.Setenv("TEST_MODE", value)
		if got := IsTestMode(); got != want {
			t.Errorf("TEST_MODE=%q: IsTestMode() = %v, want %v", value, got, want)
		}
	}

	t.Setenv("TEST_MODE", "")
	os.Unsetenv("TEST_MODE")
	if IsTestMode() {
		t.Error("unset TEST_MODE should not be test mode")
	}
}

func TestOpenPuzzleInputFollowsTestMode(t *testing.T) {
	writeNextToCaller(t, "puzzleinput.txt", "real input")
	writeNextToCaller(t, "puzzle-test.txt", "test input")

	tests := []struct {
		name     string
		env      string
		testMode *bool
		want     string
	}{
		{"nil follows TEST_MODE=true", "true", nil, "test input"},
		{"nil follows TEST_MODE=false", "false", nil, "real input"},
		{"Falsy overrides TEST_MODE=true", "true", &Falsy, "real input"},
		{"Truthy overrides TEST_MODE=false", "false", &Truthy, "test input"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_MODE", tt.env)
			f, err := OpenPuzzleInput(tt.testMode)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if got := readAll(t, f); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
