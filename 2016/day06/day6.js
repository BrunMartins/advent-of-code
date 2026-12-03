// Day 6
const common = require("../../common");

function solvePuzzlePart1(puzzleInput) {
  puzzleInput = common.getInputLines(puzzleInput);
  const n = puzzleInput[0].length;
  const maps = Array.from({ length: n }, () => new Map());

  for (let c = 0; c < n; c++) {
    for (let r = 0; r < puzzleInput.length; r++) {
      maps[c].set(puzzleInput[r][c], (maps[c].get(puzzleInput[r][c]) ?? 0) + 1);
    }
  }

  const sortedMaps = maps.map((m) =>
    [...m].sort(([, countA], [, countB]) => countB - countA),
  );

  const messageParts = [];

  for (const v of sortedMaps) {
    messageParts.push(v.shift()[0]);
  }

  return messageParts.join("");
}

function solvePuzzlePart2(puzzleInput) {
  puzzleInput = common.getInputLines(puzzleInput);
  const n = puzzleInput[0].length;
  const maps = Array.from({ length: n }, () => new Map());

  for (let c = 0; c < n; c++) {
    for (let r = 0; r < puzzleInput.length; r++) {
      maps[c].set(puzzleInput[r][c], (maps[c].get(puzzleInput[r][c]) ?? 0) + 1);
    }
  }

  const sortedMaps = maps.map((m) =>
    [...m].sort(([, countA], [, countB]) => countA - countB),
  );

  const messageParts = [];

  for (const v of sortedMaps) {
    messageParts.push(v.shift()[0]);
  }

  return messageParts.join("");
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
