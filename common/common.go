package common

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type StringOrStringArray interface {
	string | []string
}

var (
	puzzleInput     = "puzzleinput.txt"
	puzzleTestInput = "puzzle-test.txt"
	Truthy          = true
	Falsy           = false
)

func GetInputLineScanner(puzzleInput *os.File) *bufio.Scanner {
	fileScanner := bufio.NewScanner(puzzleInput)
	fileScanner.Split(bufio.ScanLines)

	return fileScanner
}

func GetWholeInputContent(puzzleInput *os.File) string {
	fileScanner := bufio.NewScanner(puzzleInput)
	fileScanner.Split(bufio.ScanLines)

	content := ""
	for fileScanner.Scan() {
		content += fileScanner.Text()
	}

	return content
}

func SplitString(data string) []string {
	splitString := strings.Fields(data)

	return splitString
}

func createPathToPuzzleInput(file string) (*string, error) {
	_, path, _, ok := runtime.Caller(2)

	if !ok {
		return nil, errors.New("unable to get caller information")
	}

	dir := filepath.Dir(path)
	finalPath := filepath.Join(dir, file)
	return &finalPath, nil
}

// IsTestMode reports whether the TEST_MODE environment variable asks for the
// example input. aoc-run.sh sets it to true by default and to false with --real.
func IsTestMode() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("TEST_MODE"))) {
	case "true", "1":
		return true
	}
	return false
}

// OpenPuzzleInput opens puzzleinput.txt, or puzzle-test.txt in test mode, from
// the folder of the calling source file. A nil testMode follows IsTestMode;
// &Truthy or &Falsy override it.
func OpenPuzzleInput(testMode *bool) (*os.File, error) {
	useTest := IsTestMode()
	if testMode != nil {
		useTest = *testMode
	}

	name := puzzleInput
	if useTest {
		name = puzzleTestInput
	}

	file, err := createPathToPuzzleInput(name)
	if err != nil {
		return nil, err
	}

	return os.Open(*file)
}

func ArrayAtoI(report []string) []int {
	var report2 = []int{}

	for _, i := range report {
		j, err := strconv.Atoi(i)
		if err != nil {
			panic(err)
		}
		report2 = append(report2, j)
	}
	return report2
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func ReverseString(str string) string {
	runes := []rune(str)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func StringToStringArray(str string) []string {
	runes := []rune(str)
	strs := make([]string, len(runes))
	for i, r := range runes {
		strs[i] = string(r)
	}
	return strs
}

func StringArrayContains(slice []string, target string) bool {
	for _, item := range slice {
		if item == target {
			return true
		}
	}
	return false
}
