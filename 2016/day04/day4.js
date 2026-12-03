// Day 4
const common = require("../../common");

const unicodeShift = 97;

function getComputedChecksum(parts) {
  const map = new Map();
  for (const part of parts) {
    for (const letter of part) {
      map.set(letter, (map.get(letter) ?? 0) + 1);
    }
  }
  return [...map]
    .sort(
      ([letterA, countA], [letterB, countB]) =>
        countB - countA || letterA.charCodeAt(0) - letterB.charCodeAt(0),
    )
    .slice(0, 5)
    .map(([letter]) => letter)
    .join("");
}

function shiftChar(char, key) {
  if (isNaN(Number(key))) throw `Expected 'number' got '${typeof key}'`;
  return String.fromCharCode(
    ((char.charCodeAt(0) - unicodeShift + Number(key)) % 26) + unicodeShift,
  );
}

function decryptRoomName(enc, key) {
  const decryptedStringChars = [];
  for (const char of enc) {
    decryptedStringChars.push(char !== "-" ? shiftChar(char, key) : char);
  }

  return decryptedStringChars.join("");
}

function solvePuzzlePart1(puzzleInput) {
  let result = 0;

  for (const roomName of common.getInputLines(puzzleInput)) {
    const roomNameParts = roomName.split("-");
    let [sectorId, roomNameChecksum] = roomNameParts.pop().split("[");
    roomNameChecksum = roomNameChecksum.split("]").shift();
    if (getComputedChecksum(roomNameParts) === roomNameChecksum) {
      result += Number(sectorId);
    }
  }

  return result;
}

function solvePuzzlePart2(puzzleInput) {
  let result = 0;

  for (const roomName of common.getInputLines(puzzleInput)) {
    const roomNameParts = roomName.split("-");
    let [sectorId, roomNameChecksum] = roomNameParts.pop().split("[");
    roomNameChecksum = roomNameChecksum.split("]").shift();
    if (getComputedChecksum(roomNameParts) === roomNameChecksum) {
      const encryptedRoomName = roomNameParts.join("-");
      const decryptedRoomName = decryptRoomName(encryptedRoomName, sectorId);
      if (decryptedRoomName.includes("north")) {
        result = Number(sectorId);
      }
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
