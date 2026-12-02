#!/bin/bash

# Advent of Code Runner Script
# Supports both Go and JavaScript solutions

show_usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -d, --day <day>       Puzzle day (1-25, or 1-12 from 2025)"
    echo "  -y, --year <year>     Puzzle year"
    echo "  -l, --lang <lang>     Language (go|js|javascript). If not specified, auto-detect"
    echo "  -r, --real            Run on your real input (puzzleinput.txt)."
    echo "                        Without it, solutions run on the example input (puzzle-test.txt)"
    echo "  -h, --help            Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0 --day 1 --year 2024 --lang go"
    echo "  $0 --day 1 --year 2024 --lang go,js"
    echo "  $0 -d 5 -y 2025 -l js"
    echo "  $0 --day 3                    # Auto-detect language for current year"
    echo "  $0                            # Run current day with auto-detect"
    echo "  $0 -d 3 -r                    # Run day 3 on your real input"
    echo ""
    echo "Auto-detection priority: Go > JavaScript"
    echo ""
    echo "Solutions are told which input to read through the TEST_MODE environment"
    echo "variable (true by default, false with --real)."
}

# Default values
DAY=0
YEAR=0
SOLUTION_LANG=""
TEST_MODE=true

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -d|--day)
            DAY="$2"
            shift 2
            ;;
        -y|--year)
            YEAR="$2"
            shift 2
            ;;
        -l|--lang)
            SOLUTION_LANG="$2"
            shift 2
            ;;
        -r|--real)
            TEST_MODE=false
            shift
            ;;
        -h|--help)
            show_usage
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            show_usage
            exit 1
            ;;
    esac
done

# Set defaults if not provided
if [ $YEAR -eq 0 ]; then
    YEAR=$(date +%Y)
fi

if [ $YEAR -lt 2015 ]; then
    echo "Error: Year must be 2015 or later, got $YEAR"
    exit 1
fi

# From 2025 onwards the event only has 12 days
if [ $YEAR -ge 2025 ]; then
    MAX_DAY=12
else
    MAX_DAY=25
fi

if [ $DAY -eq 0 ]; then
    DAY=$(date +%d | sed 's/^0*//')  # Remove leading zeros
    if [ $DAY -gt $MAX_DAY ]; then
        echo "Error: Today is day $DAY, but $YEAR only has $MAX_DAY puzzles. Use --day to pick one"
        exit 1
    fi
fi

# Validate inputs
if [ $DAY -lt 1 ] || [ $DAY -gt $MAX_DAY ]; then
    echo "Error: Day must be between 1 and $MAX_DAY for $YEAR, got $DAY"
    exit 1
fi

# Build paths
DAY_FOLDER=$(printf "day%02d" $DAY)
YEAR_FOLDER="$YEAR"
GO_FILE="day${DAY}.go"
JS_FILE="day${DAY}.js"
DIR_PATH="${YEAR_FOLDER}/${DAY_FOLDER}"
GO_PATH="${DIR_PATH}/${GO_FILE}"
JS_PATH="${DIR_PATH}/${JS_FILE}"
TEST_INPUT_PATH="${DIR_PATH}/puzzle-test.txt"

# Tell the solutions (through the common libraries) which input to read
export TEST_MODE
if [ "$TEST_MODE" = true ]; then
    INPUT_DESCRIPTION="puzzle-test.txt (test mode)"
else
    INPUT_DESCRIPTION="puzzleinput.txt (real)"
fi

# In test mode, stop early if there is no example input to run on.
# An empty file counts as missing, since it would silently give a wrong answer.
check_test_input() {
    if [ "$TEST_MODE" = true ] && [ ! -s "$TEST_INPUT_PATH" ]; then
        echo "Error: No example input at $TEST_INPUT_PATH"
        echo "Paste the example from the puzzle there, or use -r to run on your real input"
        exit 1
    fi
}

# Function to run Go solution
# Runs in a subshell so the cd below doesn't affect the next language
run_go() (
    if [ ! -f "$GO_PATH" ]; then
        echo "Error: Go file does not exist at $GO_PATH"
        exit 1
    fi
    
    check_test_input

    echo "Running Day $DAY, Year $YEAR (Go)"
    echo "File: $GO_PATH"
    echo "Input: $INPUT_DESCRIPTION"
    echo "Directory: $DIR_PATH"
    echo "=================================================="
    
    cd "$DIR_PATH" || exit 1
    start_time=$(date +%s%3N)
    
    if go run "$GO_FILE"; then
        end_time=$(date +%s%3N)
        elapsed=$((end_time - start_time))
        echo ""
        echo "Total execution time: ${elapsed}ms"
    else
        echo ""
        echo "Error running Go file"
        exit 1
    fi
)

# Function to run JavaScript solution
# Runs in a subshell so the cd below doesn't affect the next language
run_js() (
    if [ ! -f "$JS_PATH" ]; then
        echo "Error: JavaScript file does not exist at $JS_PATH"
        exit 1
    fi
    
    check_test_input

    echo "Running Day $DAY, Year $YEAR (JavaScript)"
    echo "File: $JS_PATH"
    echo "Input: $INPUT_DESCRIPTION"
    echo "Directory: $DIR_PATH"
    echo "=================================================="
    
    cd "$DIR_PATH" || exit 1
    start_time=$(date +%s%3N)
    
    if node "$JS_FILE"; then
        end_time=$(date +%s%3N)
        elapsed=$((end_time - start_time))
        echo ""
        echo "Total execution time: ${elapsed}ms"
    else
        echo ""
        echo "Error running JavaScript file"
        exit 1
    fi
)

# Auto-detect language if not specified
if [ -z "$SOLUTION_LANG" ]; then
  GO_LINES=$(wc -l < "$GO_PATH" 2>/dev/null | tr -d ' ')
  JS_LINES=$(wc -l < "$JS_PATH" 2>/dev/null | tr -d ' ')
  
  if [[ $GO_LINES -gt 50 ]]; then
    SOLUTION_LANG="${SOLUTION_LANG}${SOLUTION_LANG:+,}go"
  fi

  if [[ $JS_LINES -gt 50 ]]; then
    SOLUTION_LANG="${SOLUTION_LANG}${SOLUTION_LANG:+,}js"
  fi

  if [ -z "$SOLUTION_LANG" ]; then
    echo "Error: No solution files found at $DIR_PATH"
    echo "Looking for: $GO_FILE or $JS_FILE"
    exit 1
  fi
fi

# Normalize language parameter
SOLUTION_LANG=$(echo "$SOLUTION_LANG" | tr '[:upper:]' '[:lower:]') # Convert to lowercase
IFS=, read -ra SOLUTION_LANGS <<< "$SOLUTION_LANG"
for l in "${SOLUTION_LANGS[@]}"; do
  case $l in  
      go|golang)
          run_go || exit 1
          ;;
      js|javascript|node)
          run_js || exit 1
          ;;
      *)
          echo "Error: Unsupported language '$SOLUTION_LANG'. Use 'go' or 'js'"
          exit 1
          ;;
  esac
done