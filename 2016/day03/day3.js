// Day 3
const common = require("../../common");

function isTriangle(m) {
  if (!Array.isArray(m) || m.length !== 3) {
    return false;
  }
  m = m.map(Number);
  if (m.filter(Number).length !== 3) {
    return false;
  }

  return m[0] + m[1] > m[2] && m[0] + m[2] > m[1] && m[1] + m[2] > m[0];
}

function solvePuzzlePart1(puzzleInput) {
  let result = 0;
  const measurementSets = common
    .getInputLines(puzzleInput)
    .map((line) => line.split(" ").filter(Boolean).map(Number));

  for (const mSet of measurementSets) {
    if (isTriangle(mSet)) result++;
  }

  return result;
}

function solvePuzzlePart2(puzzleInput) {
  let result = 0;
  const measurementSets = common
    .getInputLines(puzzleInput)
    .map((line) => line.split(" ").filter(Boolean).map(Number));

  for (let r = 0; r < measurementSets.length; r += 3) {
    for (let c = 0; c < measurementSets[r].length; c++) {
      if (
        isTriangle([
          measurementSets[r][c],
          measurementSets[r + 1][c],
          measurementSets[r + 2][c],
        ])
      )
        result++;
    }
  }

  return result;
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
