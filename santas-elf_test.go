package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// chdir switches into dir for the duration of the test.
func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func setToday(t *testing.T, now time.Time) {
	t.Helper()
	old := today
	today = now
	t.Cleanup(func() { today = old })
}

func date(year, day int) time.Time {
	return time.Date(year, time.December, day, 6, 0, 0, 0, time.UTC)
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const fakeToken = "test-session"

// fakeAOC serves a minimal stand-in for adventofcode.com and points the tool at it.
// Like the real site, input and puzzle pages need the session cookie (400
// without it), while the calendar page is served to logged-out visitors too,
// with a "[Log In]" link and no stars. Requested paths are recorded.
type fakeAOCServer struct {
	*httptest.Server
	mu    sync.Mutex
	paths []string
	stars map[int]string
}

// setStars changes the star counts the calendar page shows.
func (f *fakeAOCServer) setStars(stars map[int]string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stars = stars
}

func (f *fakeAOCServer) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

func fakeAOC(t *testing.T, stars map[int]string) *fakeAOCServer {
	t.Helper()
	f := &fakeAOCServer{stars: stars}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.paths = append(f.paths, r.URL.Path)
		f.mu.Unlock()

		c, err := r.Cookie("session")
		loggedIn := err == nil && c.Value == fakeToken
		var year, day int
		var rest string
		switch {
		case !loggedIn && strings.Contains(r.URL.Path, "/day/"):
			http.Error(w, "Puzzle inputs differ by user.  Please log in to get your puzzle input.", http.StatusBadRequest)
		case strings.HasSuffix(r.URL.Path, "/input"):
			fmt.Sscanf(r.URL.Path, "/%d/day/%d/input", &year, &day)
			fmt.Fprintf(w, "input %d-%d\n", year, day)
		case strings.Contains(r.URL.Path, "/day/"):
			fmt.Sscanf(r.URL.Path, "/%d/day/%d%s", &year, &day, &rest)
			fmt.Fprintf(w, "<main><article><h2>--- Day %d: Puzzle %d ---</h2></article></main>", day, day)
		case !loggedIn:
			fmt.Sscanf(r.URL.Path, "/%d", &year)
			fmt.Fprintf(w, `<a href="/%d/auth/login">[Log In]</a><pre class="calendar"></pre>`, year)
		default:
			f.mu.Lock()
			for d, s := range f.stars {
				fmt.Fprintf(w, `<a aria-label="Day %d, %s" href="/x/day/%d">`, d, s, d)
			}
			f.mu.Unlock()
		}
	}))
	t.Cleanup(f.Close)

	old := aocBaseURL
	aocBaseURL = f.URL
	t.Cleanup(func() { aocBaseURL = old })
	return f
}

func TestDaysInEvent(t *testing.T) {
	for year, want := range map[int]int{2015: 25, 2024: 25, 2025: 12, 2026: 12} {
		if got := daysInEvent(year); got != want {
			t.Errorf("daysInEvent(%d) = %d, want %d", year, got, want)
		}
	}
}

func TestResolveDayAndYear(t *testing.T) {
	tests := []struct {
		name              string
		day, year         int
		populate          bool
		now               time.Time
		wantDay, wantYear int
		wantErrContains   string
	}{
		{name: "defaults to today", now: date(2026, 5), wantDay: 5, wantYear: 2026},
		{name: "explicit day and year", day: 7, year: 2016, now: date(2026, 5), wantDay: 7, wantYear: 2016},
		{name: "old years have 25 days", day: 25, year: 2024, now: date(2026, 5), wantDay: 25, wantYear: 2024},
		{name: "new years have 12 days", day: 13, year: 2025, now: date(2026, 5), wantErrContains: "between 1 and 12 for 2025"},
		{name: "default day past end of short event", now: date(2026, 20), wantErrContains: "today is day 20, but 2026 only has 12 puzzles"},
		{name: "default day past end, explicit day ok", day: 3, now: date(2026, 20), wantDay: 3, wantYear: 2026},
		{name: "default day past end, older year ok", year: 2020, now: date(2026, 20), wantDay: 20, wantYear: 2020},
		{name: "populate ignores today's day", populate: true, now: date(2026, 20), wantDay: 0, wantYear: 2026},
		{name: "negative day", day: -1, now: date(2026, 5), wantErrContains: "day must be between"},
		{name: "year before AoC", year: 2014, now: date(2026, 5), wantErrContains: "year must be between 2015 and 2026"},
		{name: "year in the future", year: 2027, now: date(2026, 5), wantErrContains: "year must be between"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			day, year, err := resolveDayAndYear(tt.day, tt.year, tt.populate, tt.now)
			if tt.wantErrContains != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErrContains) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErrContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if day != tt.wantDay || year != tt.wantYear {
				t.Errorf("got day %d year %d, want day %d year %d", day, year, tt.wantDay, tt.wantYear)
			}
		})
	}
}

func TestProgressVisualAsString(t *testing.T) {
	tests := []struct {
		total, done int
		want        string
	}{
		{3, 0, "▪□□"},
		{3, 1, "■▪□"},
		{3, 2, "■■▪"},
		{3, 3, "■■■"},
		{3, 5, "■■■"},
	}
	for _, tt := range tests {
		if got := progressVisualAsString(tt.total, tt.done); got != tt.want {
			t.Errorf("progressVisualAsString(%d, %d) = %q, want %q", tt.total, tt.done, got, tt.want)
		}
	}
}

func TestParsePuzzleName(t *testing.T) {
	got, err := parsePuzzleName(`<article class="day-desc"><h2>--- Day 1: Historian Hysteria ---</h2><p>`)
	if err != nil || got != "Day 1: Historian Hysteria" {
		t.Errorf("got %q, %v", got, err)
	}

	if _, err := parsePuzzleName("<html>no title here</html>"); err == nil {
		t.Error("expected an error when the title is missing")
	}
}

func TestParsePuzzleStars(t *testing.T) {
	page := `<a aria-label="Day 1, two stars"></a><a aria-label="Day 2, one star"></a><a aria-label="Day 13, two stars"></a>`
	for day, want := range map[int]string{1: "2", 2: "1", 3: "0", 13: "2"} {
		if got := parsePuzzleStars(page, day); got != want {
			t.Errorf("day %d: got %q, want %q", day, got, want)
		}
	}
}

func TestGetToken(t *testing.T) {
	t.Run("flag wins", func(t *testing.T) {
		t.Setenv(envKey, "from-env")
		if got, _ := getToken("from-flag"); got != "from-flag" {
			t.Errorf("got %q", got)
		}
	})

	t.Run("environment variable", func(t *testing.T) {
		t.Setenv(envKey, "from-env")
		if got, _ := getToken(""); got != "from-env" {
			t.Errorf("got %q", got)
		}
	})

	// The remaining cases need AOC_TOKEN unset, not just empty.
	unsetEnv := func(t *testing.T) {
		t.Setenv(envKey, "")
		os.Unsetenv(envKey)
	}

	t.Run("dotfile", func(t *testing.T) {
		unsetEnv(t)
		dir := t.TempDir()
		chdir(t, dir)
		os.WriteFile(filepath.Join(dir, envFile), []byte("from-file\nignored\n"), 0600)
		if got, err := getToken(""); err != nil || got != "from-file" {
			t.Errorf("got %q, %v", got, err)
		}
	})

	t.Run("empty dotfile", func(t *testing.T) {
		unsetEnv(t)
		dir := t.TempDir()
		chdir(t, dir)
		os.WriteFile(filepath.Join(dir, envFile), nil, 0600)
		if _, err := getToken(""); err == nil {
			t.Error("expected an error")
		}
	})

	t.Run("no token anywhere", func(t *testing.T) {
		unsetEnv(t)
		chdir(t, t.TempDir())
		if _, err := getToken(""); err == nil {
			t.Error("expected an error")
		}
	})
}

func TestCreateFolder(t *testing.T) {
	chdir(t, t.TempDir())

	path, err := createFolder(3, 2024)
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join("2024", "day03") {
		t.Errorf("path = %q", path)
	}
	if ok, _ := dirExists(path); !ok {
		t.Error("folder was not created")
	}

	// Calling it again on an existing folder is fine.
	if _, err := createFolder(3, 2024); err != nil {
		t.Error(err)
	}
}

func TestCreateFileOverwriteRules(t *testing.T) {
	dir := t.TempDir()

	// Scripts are created once and never overwritten.
	if err := createScript(dir, "first", "day1.go", false); err != nil {
		t.Fatal(err)
	}
	if err := createScript(dir, "second", "day1.go", false); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "day1.go")); got != "first" {
		t.Errorf("script was overwritten: %q", got)
	}

	// Input files are replaced, including shorter content (no leftover bytes).
	if err := createInputFile(dir, "long content", "completed", true); err != nil {
		t.Fatal(err)
	}
	if err := createInputFile(dir, "2", "completed", true); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "completed")); got != "2" {
		t.Errorf("input file = %q, want %q", got, "2")
	}
}

func TestAocGet(t *testing.T) {
	var gotPath, gotAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotAgent = r.URL.Path, r.UserAgent()
		if c, err := r.Cookie("session"); err != nil || c.Value != fakeToken {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	old := aocBaseURL
	aocBaseURL = srv.URL
	defer func() { aocBaseURL = old }()

	body, err := aocGet(fakeToken, 2024, "/day/5/input")
	if err != nil || body != "ok" {
		t.Fatalf("got %q, %v", body, err)
	}
	if gotPath != "/2024/day/5/input" {
		t.Errorf("path = %q", gotPath)
	}
	if gotAgent != aocUserAgent {
		t.Errorf("user agent = %q", gotAgent)
	}

	if _, err := aocGet("bad-token", 2024, "/day/5/input"); err == nil {
		t.Error("expected an error for a non-200 response")
	}
}

func TestHandleDay(t *testing.T) {
	fakeAOC(t, map[int]string{4: "two stars"})
	chdir(t, t.TempDir())

	dir := filepath.Join("2024", "day04")
	os.MkdirAll(dir, 0755)
	os.WriteFile(filepath.Join(dir, "day4.go"), []byte("// my solution"), 0644)

	if err := handleDay(fakeToken, 4, 2024, false); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		"day4.go":       "// my solution", // existing solution kept
		puzzleInputFile: "input 2024-4\n",
		"puzzleName":    "Day 4: Puzzle 4",
		"completed":     "2",
	}
	for file, content := range want {
		if got := readFile(t, filepath.Join(dir, file)); got != content {
			t.Errorf("%s = %q, want %q", file, got, content)
		}
	}
	if got := readFile(t, filepath.Join(dir, "day4.js")); !strings.HasPrefix(got, "// Day 4\n") {
		t.Errorf("day4.js has unexpected content: %q", got[:min(len(got), 40)])
	}
}

func TestHandleDayPlaceholder(t *testing.T) {
	fakeAOC(t, nil)
	chdir(t, t.TempDir())

	if err := handleDay(fakeToken, 2, 2024, true); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("2024", "day02")
	if got := readFile(t, filepath.Join(dir, puzzleInputFile)); got != "" {
		t.Errorf("placeholder input = %q, want empty", got)
	}
	if got := readFile(t, filepath.Join(dir, "completed")); got != "0" {
		t.Errorf("completed = %q, want 0", got)
	}
}

func TestHandleDayBadTokenWritesNothing(t *testing.T) {
	fakeAOC(t, nil)
	chdir(t, t.TempDir())

	if err := handleDay("expired", 1, 2024, false); err == nil {
		t.Fatal("expected an error")
	}
	if _, err := os.Stat(filepath.Join("2024", "day01", puzzleInputFile)); !os.IsNotExist(err) {
		t.Error("an error page was saved as the puzzle input")
	}
}

func TestHandlePopulate(t *testing.T) {
	tests := []struct {
		name     string
		now      time.Time
		year     int
		wantDays int
	}{
		{"old year has 25 days", date(2026, 20), 2016, 25},
		{"finished short year has 12 days", date(2026, 20), 2025, 12},
		{"running year stops at today", date(2026, 3), 2026, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeAOC(t, nil)
			setToday(t, tt.now)
			chdir(t, t.TempDir())

			handlePopulate(fakeToken, tt.year, false)

			entries, err := os.ReadDir(fmt.Sprint(tt.year))
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != tt.wantDays {
				t.Errorf("created %d day folders, want %d", len(entries), tt.wantDays)
			}
		})
	}
}

func TestTemplates(t *testing.T) {
	goSrc := fmt.Sprintf(goScriptInitialContent, 7)
	if _, err := parser.ParseFile(token.NewFileSet(), "day7.go", goSrc, 0); err != nil {
		t.Errorf("Go template does not parse: %v\n%s", err, goSrc)
	}
	for _, want := range []string{"//Day7\n", "common.OpenPuzzleInput(nil)", "common.IsTestMode()"} {
		if !strings.Contains(goSrc, want) {
			t.Errorf("Go template does not contain %q", want)
		}
	}

	jsSrc := fmt.Sprintf(jsScriptInitialContent, 7)
	for _, want := range []string{"// Day 7\n", "common.readPuzzleInput(null, __dirname)"} {
		if !strings.Contains(jsSrc, want) {
			t.Errorf("JS template does not contain %q", want)
		}
	}
}

func TestRefreshProgress(t *testing.T) {
	srv := fakeAOC(t, map[int]string{1: "two stars", 2: "one star"})
	chdir(t, t.TempDir())

	// 2016/day01 has no puzzle name yet; 2024/day02 already has one.
	writeTestFile(t, filepath.Join("2016", "day01", puzzleInputFile), "my input", 0644)
	writeTestFile(t, filepath.Join("2016", "day01", "completed"), "0", 0644)
	writeTestFile(t, filepath.Join("2024", "day02", "puzzleName"), "Day 2: Already Known", 0644)
	writeTestFile(t, filepath.Join("2024", "day02", "day2.go"), "// my solution", 0644)
	os.MkdirAll("notayear", 0755)

	if err := refreshProgress(fakeToken, nil); err != nil {
		t.Fatal(err)
	}

	want := map[string]string{
		filepath.Join("2016", "day01", "completed"):     "2",
		filepath.Join("2016", "day01", "puzzleName"):    "Day 1: Puzzle 1",
		filepath.Join("2016", "day01", puzzleInputFile): "my input", // inputs untouched
		filepath.Join("2024", "day02", "completed"):     "1",
		filepath.Join("2024", "day02", "puzzleName"):    "Day 2: Already Known", // not refetched
		filepath.Join("2024", "day02", "day2.go"):       "// my solution",
	}
	for file, content := range want {
		if got := readFile(t, file); got != content {
			t.Errorf("%s = %q, want %q", file, got, content)
		}
	}

	// One calendar request per year, plus the one missing puzzle name.
	wantRequests := []string{"/2016", "/2016/day/1", "/2024"}
	if got := srv.requests(); !reflect.DeepEqual(got, wantRequests) {
		t.Errorf("requests = %v, want %v", got, wantRequests)
	}

	// No folders were created for days that don't exist locally.
	if entries, _ := os.ReadDir("2024"); len(entries) != 1 {
		t.Errorf("2024 should still have only day02, got %d folders", len(entries))
	}
}

func TestRefreshProgressSingleYear(t *testing.T) {
	srv := fakeAOC(t, map[int]string{1: "one star"})
	chdir(t, t.TempDir())
	writeTestFile(t, filepath.Join("2016", "day01", "puzzleName"), "x", 0644)
	writeTestFile(t, filepath.Join("2024", "day01", "puzzleName"), "x", 0644)

	if err := refreshProgress(fakeToken, []int{2024}); err != nil {
		t.Fatal(err)
	}
	if got := srv.requests(); !reflect.DeepEqual(got, []string{"/2024"}) {
		t.Errorf("requests = %v, want only /2024", got)
	}
}

func TestRefreshProgressExpiredToken(t *testing.T) {
	fakeAOC(t, map[int]string{1: "two stars"})
	chdir(t, t.TempDir())
	writeTestFile(t, filepath.Join("2024", "day01", "puzzleName"), "x", 0644)
	writeTestFile(t, filepath.Join("2024", "day01", "completed"), "2", 0644)

	err := refreshProgress("expired", nil)
	if err == nil || !strings.Contains(err.Error(), "2024") {
		t.Fatalf("expected an error naming 2024, got %v", err)
	}
	// The logged-out calendar shows no stars; that must not reset the count.
	if got := readFile(t, filepath.Join("2024", "day01", "completed")); got != "2" {
		t.Errorf("completed = %q, want it left at 2", got)
	}
}
