// Day 1
const common = require("../../common");

function getHeading(input, currentHeading) {
  if (!input) return 0;

  let incrementVal = 0;
  if (input === "L") {
    incrementVal = 3;
  } else if (input === "R") {
    incrementVal = 1;
  }
  return (currentHeading + incrementVal) % 4;
}

function drive(d, pos, head) {
  switch (head) {
    case 0:
      pos.y += d;
      break;
    case 1:
      pos.x += d;
      break;
    case 2:
      pos.y -= d;
      break;
    case 3:
      pos.x -= d;
      break;
  }
}

function solvePuzzlePart1(puzzleInput) {
  let result = 0;
  const currentPosition = { x: 0, y: 0 };
  let currentHeading = 0;

  const instructions = String(puzzleInput)
    .split(", ")
    .map((instruction) => ({
      r: instruction.substring(0, 1),
      d: Number(instruction.substring(1)),
    }))
    .filter(({ d }) => !isNaN(d));

  for (const { r, d } of instructions) {
    currentHeading = getHeading(r, currentHeading);
    drive(d, currentPosition, currentHeading);
  }

  result = common.sum(Object.values(currentPosition), true);
  return result;
}

function solvePuzzlePart2(puzzleInput) {
  const currentPosition = { x: 0, y: 0 };
  let currentHeading = 0;
  const visitedLocations = new Set();

  const instructions = String(puzzleInput)
    .split(", ")
    .map((instruction) => ({
      r: instruction.substring(0, 1),
      d: Number(instruction.substring(1)),
    }))
    .filter(({ d }) => !isNaN(d));

  for (const { r, d } of instructions) {
    currentHeading = getHeading(r, currentHeading);
    for (let step = 0; step < d; step++) {
      drive(1, currentPosition, currentHeading);
      const posKey = `x${currentPosition.x}y${currentPosition.y}`;
      if (visitedLocations.has(posKey)) {
        return common.sum(Object.values(currentPosition), true);
      } else {
        visitedLocations.add(posKey);
      }
    }
  }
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
