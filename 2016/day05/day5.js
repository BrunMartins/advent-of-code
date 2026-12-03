// Day 5
const common = require("../../common");
const crypto = require("node:crypto");

function hashString(val) {
  return crypto.hash("md5", val);
}

function solvePuzzlePart1(puzzleInput) {
  let password = "";
  let count = 0;
  while (password.length < 8) {
    const hash = hashString(`${puzzleInput}${count}`);
    if (hash.startsWith("00000")) {
      password += hash[5];
    }
    count++;
  }

  return password;
}

function solvePuzzlePart2(puzzleInput) {
  let password = new Array(8);
  let count = 0;
  while (password.filter(Boolean).length < 8) {
    const hash = hashString(`${puzzleInput}${count}`);
    if (hash.startsWith("00000")) {
      if (hash[5] <= 7) {
        if (!Boolean(password[hash[5]])) password[hash[5]] = hash[6];
      }
    }
    count++;
  }

  return password.join("");
}

function processPuzzle(puzzleInput) {
  const part1 = solvePuzzlePart1(puzzleInput);
  const part2 = solvePuzzlePart2(puzzleInput);

  return { part1, part2 };
}

function main() {
  const start = Date.now();

  const puzzleInput = common.readPuzzleInput(null, __dirname);
  console.log("Puzzle input loaded");

  const { part1, part2 } = processPuzzle(puzzleInput);

  const elapsed = Date.now() - start;
  console.log(`Execution took ${elapsed}ms`);

  console.info("The solution according to part 1 rules is: ", part1);
  console.info("The solution according to part 2 rules is: ", part2);
}

if (require.main === module) {
  main();
}
