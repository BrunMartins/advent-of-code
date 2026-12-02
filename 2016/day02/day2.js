// Day 2
const common = require("../../common");

function move(dir, pos, keypad) {
  const newPos = { ...pos };
  switch (dir) {
    case "U":
      newPos.y -= 1;
      break;
    case "D":
      newPos.y += 1;
      break;
    case "L":
      newPos.x -= 1;
      break;
    case "R":
      newPos.x += 1;
      break;
  }

  if (keypad[newPos.y]?.[newPos.x]) {
    return newPos;
  }

  return pos;
}

function getNextDigit(instructionLine, currPos, keypad) {
  const steps = instructionLine.split("");
  for (const step of steps) {
    Object.assign(currPos, move(step, currPos, keypad));
  }

  return keypad[currPos.y][currPos.x];
}

function solve(puzzleInput, keypad, currPos) {
  const result = [];
  const instructions = common.getInputLines(puzzleInput);
  for (const instruction of instructions) {
    result.push(getNextDigit(instruction, currPos, keypad));
  }

  return result.join("");
}

function solvePuzzlePart1(puzzleInput) {
  const keypad = [
    [1, 2, 3],
    [4, 5, 6],
    [7, 8, 9],
  ];
  let currPos = { x: 1, y: 1 };

  return solve(puzzleInput, keypad, currPos);
}

function solvePuzzlePart2(puzzleInput) {
  const keypad = [
    [null, null, 1, null, null],
    [null, 2, 3, 4, null],
    [5, 6, 7, 8, 9],
    [null, "A", "B", "C", null],
    [null, null, "D", null, null],
  ];
  let currPos = { x: 0, y: 2 };

  return solve(puzzleInput, keypad, currPos);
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
