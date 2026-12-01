// Day 1
const common = require("../../common");

function solvePuzzlePart1(puzzleInput) {
  let result = 0;
  const crateIdMap = new Map();

  for (let crateId of common.getInputLines(puzzleInput)) {
    crateIdMap.set(crateId, (crateIdMap.get(crateId) ?? 0) + 1);
  }

  result = common.mult(
    [...crateIdMap]
      .sort(([, countA], [, countB]) => countB - countA)
      .slice(0, 3)
      .map(([id]) => Number(id)),
  );

  return result;
}

function solvePuzzlePart2(puzzleInput) {
  let result = 0;
  const crateIdMap = new Map();

  for (let crateId of common.getInputLines(puzzleInput)) {
    crateIdMap.set(crateId, (crateIdMap.get(crateId) ?? 0) + 1);
  }

  result = common.mult(
    [...crateIdMap]
      .sort(([, countA], [, countB]) => countA - countB)
      .slice(0, 3)
      .map(([id]) => Number(id)),
  );

  return result;
}

function processPuzzle(puzzleInput) {
  const part1 = solvePuzzlePart1(puzzleInput);
  const part2 = solvePuzzlePart2(puzzleInput);

  return { part1, part2 };
}

function main() {
  const start = Date.now();

  const puzzleInput = common.readPuzzleInput(false, __dirname);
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
