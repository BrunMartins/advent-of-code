// Day 1
const common = require("../../common");

function getInputLines(puzzleInput) {
  return puzzleInput.split("\n");
}

function solvePuzzlePart1(puzzleInput) {
  let result = 0;
  const crateIdList = [];

  // console.log(getInputLines(puzzleInput))
  for (let crateId of getInputLines(puzzleInput)) {
    crateId = Number(crateId);
    if (!crateIdList[crateId]) {
      crateIdList[crateId] = 0;
    }
    crateIdList[crateId] += 1;
  }

  console.log(
    crateIdList
      .map((id, index) => ({ count: id, id: index }))
      .filter((item) => Boolean(item.count))
      .sort((a, b) => b.count - a.count)
      .slice(0, 3)
      .map((item) => item.id)
      .reduce((prev, curr) => curr * prev),
  );

  return result;
}

function solvePuzzlePart2(puzzleInput) {
  let result = 0;
  const crateIdList = [];

  // console.log(getInputLines(puzzleInput))
  for (let crateId of getInputLines(puzzleInput)) {
    crateId = Number(crateId);
    if (!crateIdList[crateId]) {
      crateIdList[crateId] = 0;
    }
    crateIdList[crateId] += 1;
  }

  console.log(
    crateIdList
      .map((id, index) => ({ count: id, id: index }))
      .filter((item) => Boolean(item.count))
      .sort((a, b) => a.count - b.count)
      .slice(0, 3)
      .map((item) => item.id)
      .reduce((prev, curr) => curr * prev),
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
