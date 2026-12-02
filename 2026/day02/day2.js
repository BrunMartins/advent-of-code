// Day 2
const common = require("../../common");

const waypointOrder = "roygbv";

function goToNextWaypoint(nextWaypoint, waypoints, currentPosition) {
  let steps = 0;
  for (let i = 0; i < waypoints.length; i++) {
    currentPosition = (currentPosition + 1) % waypoints.length;
    steps++;
    if (nextWaypoint === waypoints[currentPosition]) {
      return [steps, currentPosition];
    }
  }
}

function solve(puzzleInput) {
  let result = 0;
  let pos = 0;

  for (const c of puzzleInput.trim()) {
    const [inc, newPos] = goToNextWaypoint(c, waypointOrder, pos);
    result += inc;
    pos = newPos;
  }

  return result;
}

function solvePuzzlePart1(puzzleInput) {
  return solve(puzzleInput);
}

function solvePuzzlePart2(puzzleInput) {
  const inputSortOrder = "rvbgyo";

  const sortedPuzzleInput = puzzleInput.split("").sort((a, b) => {
    const [aPos, bPos] = [inputSortOrder.indexOf(a), inputSortOrder.indexOf(b)];

    return aPos - bPos;
  });

  console.log(sortedPuzzleInput);

  return solve(sortedPuzzleInput.join(""));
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
