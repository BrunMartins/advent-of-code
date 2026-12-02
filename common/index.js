const fs = require("fs");
const path = require("path");
const readline = require("readline");

/**
 * JavaScript Common Module for Advent of Code
 * Provides utility functions similar to the Go common module
 */

// Constants
const PUZZLE_INPUT = "puzzleinput.txt";
const PUZZLE_TEST_INPUT = "puzzle-test.txt";
const DEFAULT_TEST_MODE = false;

/**
 * Whether the TEST_MODE environment variable asks for the example input.
 * aoc-run.sh sets it to true by default and to false with --real.
 * @returns {boolean}
 */
function isTestMode() {
  const value = (process.env.TEST_MODE ?? "").trim().toLowerCase();
  return value === "true" || value === "1";
}

/**
 * Read puzzle input file and return as string
 * @param {boolean|null} testMode - true for puzzle-test.txt, false for puzzleinput.txt, null to follow TEST_MODE
 * @param {string} callerDir - Directory of the calling script (use __dirname from caller)
 * @returns {string} - The puzzle input content
 */
function readPuzzleInput(testMode = null, callerDir = null) {
  testMode = testMode ?? isTestMode();
  const filename = testMode ? PUZZLE_TEST_INPUT : PUZZLE_INPUT;
  // Use caller's __dirname if provided, otherwise try current working directory
  const baseDir = callerDir || process.cwd();
  const inputPath = path.join(baseDir, filename);
  try {
    console.log(`Reading from: ${inputPath}`);
    return fs.readFileSync(inputPath, "utf8").trim();
  } catch (error) {
    console.error(`Error reading puzzle input: ${error.message}`);
    console.error(`Attempted to read from: ${inputPath}`);
    process.exit(1);
  }
}

/**
 * Read puzzle input and return as array of lines
 * @param {string|null} puzzleInput - The puzzle input string, or null to read from file
 * @param {boolean|null} testMode - true for puzzle-test.txt, false for puzzleinput.txt, null to follow TEST_MODE
 * @returns {string[]} - Array of input lines
 */
function getInputLines(puzzleInput = null, testMode = null) {
  const input = puzzleInput ?? readPuzzleInput(testMode);
  return input.split("\n").filter((line) => line.length > 0);
}

/**
 * Read puzzle input and return as single string (no line breaks)
 * @param {string|null} puzzleInput - The puzzle input string, or null to read from file
 * @param {boolean|null} testMode - true for puzzle-test.txt, false for puzzleinput.txt, null to follow TEST_MODE
 * @returns {string} - Whole input content without line breaks
 */
function getWholeInputContent(
  puzzleInput = null,
  testMode = null,
) {
  const input = puzzleInput ?? readPuzzleInput(testMode);
  return input.replace(/\n/g, "");
}

/**
 * Split string into array of words (equivalent to Go's strings.Fields)
 * @param {string} data - String to split
 * @returns {string[]} - Array of words
 */
function splitString(data) {
  return data
    .trim()
    .split(/\s+/)
    .filter((word) => word.length > 0);
}

/**
 * Convert array of strings to array of integers
 * @param {string[]} strArray - Array of string numbers
 * @returns {number[]} - Array of integers
 */
function arrayAtoI(strArray) {
  return strArray.map((str) => {
    const num = parseInt(str, 10);
    if (isNaN(num)) {
      throw new Error(`Cannot convert '${str}' to integer`);
    }
    return num;
  });
}

/**
 * Find minimum of two numbers
 * @param {number} a - First number
 * @param {number} b - Second number
 * @returns {number} - Minimum value
 */
function min(a, b) {
  return Math.min(a, b);
}

/**
 * Find maximum of two numbers
 * @param {number} a - First number
 * @param {number} b - Second number
 * @returns {number} - Maximum value
 */
function max(a, b) {
  return Math.max(a, b);
}

/**
 * Reverse a string
 * @param {string} str - String to reverse
 * @returns {string} - Reversed string
 */
function reverseString(str) {
  return Array.from(str).reverse().join("");
}

/**
 * Convert string to array of individual characters
 * @param {string} str - String to convert
 * @returns {string[]} - Array of character strings
 */
function stringToStringArray(str) {
  return Array.from(str);
}

/**
 * Check if array contains a specific string
 * @param {string[]} array - Array to search in
 * @param {string} target - String to search for
 * @returns {boolean} - True if found, false otherwise
 */
function stringArrayContains(array, target) {
  return array.includes(target);
}

/**
 * Create a readline interface for user input
 * @returns {Object} - Readline interface and helper function
 */
function createReadlineInterface() {
  const readline = require("readline");
  const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout,
  });

  const askQuestion = (question) => {
    return new Promise((resolve) => {
      rl.question(question, (answer) => {
        resolve(answer);
      });
    });
  };

  return { rl, askQuestion };
}

/**
 * Clear the console
 */
function clearConsole() {
  console.clear();
}

/**
 * Parse numbers from a string using regex
 * @param {string} str - String containing numbers
 * @param {boolean} includeNegative - Whether to include negative numbers
 * @returns {number[]} - Array of found numbers
 */
function parseNumbers(str, includeNegative = false) {
  const pattern = includeNegative ? /-?\d+/g : /\d+/g;
  const matches = str.match(pattern);
  return matches ? matches.map((num) => parseInt(num, 10)) : [];
}

/**
 * Sum an array of numbers
 * @param {number[]} numbers - Array of numbers to sum
 * @param {boolean} abs - Should the numbers be absolute
 *
 * @returns {number} - Sum of all numbers
 */
function sum(numbers, abs = false) {
  numbers = abs ? numbers.map(Math.abs) : numbers;
  return numbers.reduce((acc, num) => acc + num, 0);
}

/**
 * Multiply an array of numbers
 * @param {number[]} numbers - Array of numbers to multiply
 * @returns {number} - Product of all numbers
 */
function mult(numbers) {
  return numbers.reduce((acc, num) => acc * num, 1);
}

/**
 * Create a 2D grid from input lines
 * @param {string[]} lines - Array of input lines
 * @returns {string[][]} - 2D array representing the grid
 */
function createGrid(lines) {
  return lines.map((line) => line.split(""));
}

/**
 * Measure execution time of a function
 * @param {Function} fn - Function to measure
 * @param {...any} args - Arguments to pass to the function
 * @returns {Object} - Object containing result and execution time
 */
function measureTime(fn, ...args) {
  const start = Date.now();
  const result = fn(...args);
  const elapsed = Date.now() - start;
  return { result, elapsed };
}

/**
 * Ask a single question on stdin/stdout
 * @param {string} question - Prompt to show
 * @returns {Promise<string>} - The answer typed by the user
 */
function askQuestion(question) {
  const { rl, askQuestion: ask } = createReadlineInterface();
  return ask(question).finally(() => rl.close());
}

module.exports = {
  // File I/O
  isTestMode,
  readPuzzleInput,
  getInputLines,
  getWholeInputContent,

  // String utilities
  splitString,
  reverseString,
  stringToStringArray,
  stringArrayContains,
  parseNumbers,

  // Array utilities
  arrayAtoI,
  sum,
  mult,
  createGrid,

  // Math utilities
  min,
  max,

  // Interactive utilities
  createReadlineInterface,
  clearConsole,
  askQuestion,

  // Performance utilities
  measureTime,

  // Constants
  PUZZLE_INPUT,
  PUZZLE_TEST_INPUT,
  DEFAULT_TEST_MODE,
};
