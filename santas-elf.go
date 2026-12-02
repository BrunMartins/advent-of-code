package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	envKey                 = "AOC_TOKEN"
	envFile                = "." + envKey
	puzzleInputFile        = "puzzleinput.txt"
	firstAOCYear           = 2015
	shortEventFirstYear    = 2025 // From 2025 onwards the event only has 12 days
	shortEventDays         = 12
	fullEventDays          = 25
	yearFolderName         = "%d"
	dayFolderName          = "day%02d"
	progressBarChar        = "■"
	progressInProgChar     = "▪"
	progressEmptyChar      = "□"
	goScriptInitialContent = "//Day%d\npackage main\n\nimport (\n\t\"advent-of-code/common\"\n\t\"bufio\"\n\t\"os\"\n\t\"time\"\n\t\"log\"\n)\n\nvar (\n\tpuzzleInput *os.File\n)\n\nfunc getInputLineScanner() *bufio.Scanner {\n\tfileScanner := bufio.NewScanner(puzzleInput)\n\tfileScanner.Split(bufio.ScanLines)\n\n\treturn fileScanner\n}\n\nfunc processPuzzle(input *os.File) {\n\t// TODO: Solve puzzle\n}\n\nfunc main() {\n\tstart := time.Now()\n\n\tvar err error\n\tpuzzleInput, err = common.OpenPuzzleInput(nil)\n\n\tif err != nil {\n\t\tpanic(err)\n\t}\n\n\tif common.IsTestMode() {\n\t\tlog.Println(\"Using the example input (puzzle-test.txt)\")\n\t}\n\n\tprocessPuzzle(puzzleInput)\n\n\telapsed := time.Since(start)\n\tlog.Printf(\"Binomial took %%s\", elapsed)\n}"
	jsScriptInitialContent = "// Day %d\nconst common = require('../../common');\n\nfunction solvePuzzlePart1(puzzleInput) {\n\tlet result = 0;\n\t// TODO: Solve part 1\n\t\n\treturn result;\n}\n\nfunction solvePuzzlePart2(puzzleInput) {\n\tlet result = 0;\n\t// TODO: Solve part 2\n\t\n\treturn result;\n}\n\nfunction processPuzzle(puzzleInput) {\n\tconst part1 = solvePuzzlePart1(puzzleInput);\n\tconst part2 = solvePuzzlePart2(puzzleInput);\n\t\n\treturn { part1, part2 };\n}\n\nfunction main() {\n\tconst start = Date.now();\n\t\n\tconst puzzleInput = common.readPuzzleInput(null, __dirname);\n\tconsole.log('Puzzle input loaded');\n\t\n\tconst { part1, part2 } = processPuzzle(puzzleInput);\n\t\n\tconst elapsed = Date.now() - start;\n\tconsole.log(`Execution took ${elapsed}ms`);\n\t\n\tconsole.info('The solution according to part 1 rules is: ', part1);\n\tconsole.info('The solution according to part 2 rules is: ', part2);\n}\n\nif (require.main === module) {\n\tmain();\n}"
)

var (
	today = time.Now()
)

func getToken(argumentInput string) (string, error) {
	if argumentInput != "" {
		fmt.Println("Using token passed via --token")
		return argumentInput, nil
	}

	if envVar, ok := os.LookupEnv(envKey); ok {
		fmt.Printf("Using token found in environment variable %s\n", envKey)
		return envVar, nil
	}

	fmt.Printf("Using token found in file %s\n", envFile)
	file, err := os.Open(envFile)
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
		return scanner.Text(), nil
	}

	return "", errors.New("token file is empty")
}

func createFolder(day, year int) (string, error) {
	path := filepath.Join(".", fmt.Sprintf(yearFolderName, year), fmt.Sprintf(dayFolderName, day))

	if exists, _ := dirExists(path); exists {
		return path, nil
	}

	err := os.MkdirAll(path, os.ModePerm)
	return path, err
}

func dirExists(path string) (bool, error) {
	_, err := os.Stat(path)

	if err == nil {
		return true, nil
	}

	if os.IsNotExist(err) {
		return false, nil
	}

	return false, err
}
func createInputFile(path, data, filename string, overwrite bool) error {
	mode := os.O_WRONLY | os.O_CREATE
	if overwrite {
		mode |= os.O_TRUNC
	} else {
		mode |= os.O_EXCL
	}

	file, err := os.OpenFile(filepath.Join(path, filename), mode, 0644)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	_, err = io.WriteString(file, data)
	return err
}

func createScript(path, data, filename string, overwrite bool) error {
	mode := os.O_WRONLY | os.O_CREATE
	if overwrite {
		mode |= os.O_TRUNC
	} else {
		mode |= os.O_EXCL
	}

	file, err := os.OpenFile(filepath.Join(path, filename), mode, 0644)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	_, err = io.WriteString(file, data)
	return err
}

var (
	aocBaseURL   = "https://adventofcode.com"
	titleRegex   = regexp.MustCompile(`<h2>-{3}(.+)-{3}</h2>`)
	aocUserAgent = "https://github.com/brunMartins/advent-of-code"
)

// aocGet fetches a page for the given year (path is appended after /<year>)
// using the session token, and fails on any non-200 response so error pages
// (e.g. an expired token) are never saved as puzzle data.
func aocGet(token string, year int, path string) (string, error) {
	url := fmt.Sprintf("%s/%d%s", aocBaseURL, year, path)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	req.AddCookie(&http.Cookie{Name: "session", Value: token})
	req.Header.Set("User-Agent", aocUserAgent)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return string(body), nil
}

func aocInputRequest(token string, day, year int) (string, error) {
	return aocGet(token, year, fmt.Sprintf("/day/%d/input", day))
}

func aocPuzzleNameRequest(token string, day, year int) (string, error) {
	body, err := aocGet(token, year, fmt.Sprintf("/day/%d", day))
	if err != nil {
		return "", err
	}
	return parsePuzzleName(body)
}

func parsePuzzleName(body string) (string, error) {
	matches := titleRegex.FindStringSubmatch(body)
	if matches == nil {
		return "", errors.New("could not find puzzle title")
	}
	return strings.TrimSpace(matches[1]), nil
}

func aocPuzzleStarsRequest(token string, day, year int) (string, error) {
	body, err := aocGet(token, year, "")
	if err != nil {
		return "0", err
	}
	return parsePuzzleStars(body, day), nil
}

// parsePuzzleStars reads the star count for a day from the year's calendar
// page, where completed days carry an aria-label like "Day 3, two stars".
func parsePuzzleStars(body string, day int) string {
	starsRegex := regexp.MustCompile(fmt.Sprintf(`Day %d,\s(\w+\s\w+)`, day))
	matches := starsRegex.FindStringSubmatch(body)
	switch {
	case matches == nil:
		return "0"
	case strings.Contains(matches[1], "two"):
		return "2"
	default:
		return "1"
	}
}

func handleDay(token string, day, year int, placeholder bool) error {
	path, err := createFolder(day, year)
	if err != nil {
		return err
	}

	var data = ""
	if !placeholder {
		data, err = aocInputRequest(token, day, year)
	}

	if err != nil {
		return err
	}

	puzzleName := ""
	puzzleName, err = aocPuzzleNameRequest(token, day, year)

	if err != nil {
		return err
	}

	puzzleStars := "0"
	puzzleStars, err = aocPuzzleStarsRequest(token, day, year)

	if err != nil {
		return err
	}

	if err = createScript(path, fmt.Sprintf(goScriptInitialContent, day), fmt.Sprintf("day%d.go", day), false); err != nil {
		return err
	}

	if err = createScript(path, fmt.Sprintf(jsScriptInitialContent, day), fmt.Sprintf("day%d.js", day), false); err != nil {
		return err
	}

	if err = createInputFile(path, puzzleName, "puzzleName", true); err != nil {
		return err
	}

	if err = createInputFile(path, puzzleStars, "completed", true); err != nil {
		return err
	}

	if err = createInputFile(path, data, puzzleInputFile, true); err != nil {
		return err
	}

	return nil
}

func handlePopulate(token string, year int, placeholder bool) {
	lastDay := daysInEvent(year)
	if year == today.Year() && today.Day() < lastDay {
		lastDay = today.Day()
	}

	for i := 1; i <= lastDay; i++ {
		fmt.Printf("%02d/%02d : %s : Working\n", i, lastDay, progressVisualAsString(lastDay, i-1))
		err := handleDay(token, i, year, placeholder)
		if err != nil {
			fmt.Printf("Error handling day %d: %v\n", i, err)
		}
	}
	fmt.Printf("%02d/%02d : %s : Done\n", lastDay, lastDay, progressVisualAsString(lastDay, lastDay))
}

func daysInEvent(year int) int {
	if year >= shortEventFirstYear {
		return shortEventDays
	}
	return fullEventDays
}

func progressVisualAsString(total, done int) string {
	if done >= total {
		return strings.Repeat(progressBarChar, total)
	}
	return strings.Repeat(progressBarChar, done) +
		progressInProgChar +
		strings.Repeat(progressEmptyChar, total-done-1)
}

// resolveDayAndYear fills in defaults (today's day and year) for values not
// given on the command line and checks they point at an existing puzzle.
// When populating, day is left as 0 since every day of the year is handled.
func resolveDayAndYear(day, year int, populate bool, now time.Time) (int, int, error) {
	if year == 0 {
		year = now.Year()
	}
	if year < firstAOCYear || year > now.Year() {
		return 0, 0, fmt.Errorf("year must be between %d and %d, got %d", firstAOCYear, now.Year(), year)
	}

	maxDay := daysInEvent(year)
	if day == 0 && !populate {
		day = now.Day()
		if day > maxDay {
			return 0, 0, fmt.Errorf("today is day %d, but %d only has %d puzzles. Use --day to pick one", day, year, maxDay)
		}
	}

	if day < 0 || day > maxDay {
		return 0, 0, fmt.Errorf("day must be between 1 and %d for %d, got %d", maxDay, year, day)
	}

	return day, year, nil
}

func showUsage() {
	out := flag.CommandLine.Output()
	name := filepath.Base(os.Args[0])
	if strings.HasPrefix(name, "go-build") || name == "santas-elf" || name == "exe" {
		name = "go run santas-elf.go"
	}

	fmt.Fprintf(out, `Santa's Elf - Advent of Code helper

Sets up the folder for an Advent of Code puzzle (<year>/dayNN): downloads the
puzzle input, saves the puzzle name and star count, and creates Go and
JavaScript starter scripts (existing scripts are never overwritten).

Usage: %s [OPTIONS]

Options:
  -d, --day <day>        Puzzle day (1-25, or 1-%d from %d). Defaults to today
  -y, --year <year>      Puzzle year (%d-%d). Defaults to the current year
  -p, --populate         Set up every day of the year (up to today while the
                         current year's event is running)
      --placeholder      Create the files without downloading the puzzle input
  -t, --token <token>    AOC session token
  -h, --help             Show this help message

Token lookup order:
  1. --token flag
  2. %s environment variable
  3. %s file in the current directory

Examples:
  %s                          # Set up today's puzzle
  %s --day 3                  # Set up day 3 of the current year
  %s -d 5 -y 2024             # Set up day 5 of 2024
  %s --populate --year 2016   # Set up all of 2016
  %s -p --placeholder         # Create this year's files without inputs
`,
		name,
		shortEventDays, shortEventFirstYear,
		firstAOCYear, today.Year(),
		envKey, envFile,
		name, name, name, name, name)
}

func main() {
	var (
		day         int
		year        int
		populate    bool
		placeholder bool
		tokenArg    string
	)

	flag.IntVar(&day, "day", 0, "Puzzle day")
	flag.IntVar(&day, "d", 0, "Puzzle day (shorthand)")
	flag.IntVar(&year, "year", 0, "Puzzle year")
	flag.IntVar(&year, "y", 0, "Puzzle year (shorthand)")
	flag.BoolVar(&populate, "populate", false, "Populate a whole year")
	flag.BoolVar(&populate, "p", false, "Populate a whole year (shorthand)")
	flag.BoolVar(&placeholder, "placeholder", false, "Create the file structure without downloading puzzle inputs")
	flag.StringVar(&tokenArg, "token", "", "AOC session token")
	flag.StringVar(&tokenArg, "t", "", "AOC session token (shorthand)")
	flag.CommandLine.SetOutput(os.Stdout)
	flag.Usage = showUsage
	flag.Parse()

	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "Unknown argument: %s\n\n", flag.Arg(0))
		flag.Usage()
		os.Exit(2)
	}

	day, year, err := resolveDayAndYear(day, year, populate, today)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}

	token, err := getToken(tokenArg)
	if err != nil {
		fmt.Printf("Error retrieving token: %v\n", err)
		os.Exit(1)
	}

	if populate {
		fmt.Printf("Populating %d with %s\n", year, map[bool]string{true: "placeholders", false: "puzzle inputs"}[placeholder])
		handlePopulate(token, year, placeholder)
	} else {
		fmt.Printf("Fetching puzzle input for %02d/%d\n", day, year)
		err := handleDay(token, day, year, placeholder)
		if err != nil {
			fmt.Printf("Error handling day: %v\n", err)
		}
	}
}
