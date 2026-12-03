// Day 3
const common = require("../../common");

const tree = "#";

function solvePuzzlePart1(puzzleInput) {
  let result = 0;
  const grid = common.getInputLines(puzzleInput);
  const [rows, cols] = [grid.length, grid[0].length];

  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      if (grid[r][c] !== tree) continue;

      for (let k = 1; r + k < rows && c + k < cols; k++) {
        if (
          grid[r][c + k] === tree &&
          grid[r + k][c] === tree &&
          grid[r + k][c + k] === tree
        )
          result++;
      }
    }
  }

  return result;
}

function solvePuzzlePart2(puzzleInput) {
  let result = 0;
  const grid = common.getInputLines(puzzleInput);
  const [rows, cols] = [grid.length, grid[0].length];
  const treeCoordSet = new Set();

  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < cols; c++) {
      if (grid[r][c] == tree) {
        treeCoordSet.add(`${r},${c}`);
      }
    }
  }

  const treeCoordArray = [...treeCoordSet]
    .map((x) => x.split(","))
    .map((x) => x.map(Number));

  for (let a = 0; a < treeCoordArray.length; a++) {
    for (let b = a + 1; b < treeCoordArray.length; b++) {
      const [rA, cA] = treeCoordArray[a];
      const [rB, cB] = treeCoordArray[b];

      const dr = rB - rA;
      const dc = cB - cA;

      const turns = [
        [dc, -dr], // turn one way
        [-dc, dr], // turn the other way
      ];

      for (const [tr, tc] of turns) {
        const C = `${rB + tr},${cB + tc}`;
        const D = `${rA + tr},${cA + tc}`;
        if (treeCoordSet.has(C) && treeCoordSet.has(D)) {
          result++;
        }
      }
    }
  }

  return result / 4;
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
