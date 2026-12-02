// Tests for the JavaScript common module. Run with: node --test common/
const { test, describe, beforeEach, afterEach } = require("node:test");
const assert = require("node:assert/strict");
const { spawn, spawnSync } = require("node:child_process");
const { once } = require("node:events");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");

const common = require("./index.js");
const MODULE_PATH = path.join(__dirname, "index.js");

// Runs a snippet in a separate node process with the module loaded as `common`.
function runNode(code, input = "") {
  return spawnSync(
    process.execPath,
    ["-e", `const common = require(${JSON.stringify(MODULE_PATH)});\n${code}`],
    { input, encoding: "utf8" }
  );
}

// Run fn with TEST_MODE set to value (undefined unsets it), then restore it.
function withTestMode(value, fn) {
  const original = process.env.TEST_MODE;
  if (value === undefined) delete process.env.TEST_MODE;
  else process.env.TEST_MODE = value;
  try {
    return fn();
  } finally {
    if (original === undefined) delete process.env.TEST_MODE;
    else process.env.TEST_MODE = original;
  }
}

describe("isTestMode", () => {
  const cases = { true: true, TRUE: true, " 1 ": true, false: false, 0: false, yes: false, "": false };
  for (const [value, want] of Object.entries(cases)) {
    test(`TEST_MODE=${JSON.stringify(value)} is ${want}`, () => {
      withTestMode(value, () => assert.equal(common.isTestMode(), want));
    });
  }

  test("unset is false", () => {
    withTestMode(undefined, () => assert.equal(common.isTestMode(), false));
  });
});

describe("readPuzzleInput", () => {
  let dir;
  let originalLog;
  let originalTestMode;

  beforeEach(() => {
    originalTestMode = process.env.TEST_MODE;
    delete process.env.TEST_MODE; // null testMode follows it, so start with it off
    dir = fs.mkdtempSync(path.join(os.tmpdir(), "aoc-common-"));
    fs.writeFileSync(path.join(dir, common.PUZZLE_INPUT), "real input\n\n");
    fs.writeFileSync(path.join(dir, common.PUZZLE_TEST_INPUT), "  test input\n");
    originalLog = console.log;
    console.log = () => {}; // silence "Reading from: ..."
  });

  afterEach(() => {
    if (originalTestMode === undefined) delete process.env.TEST_MODE;
    else process.env.TEST_MODE = originalTestMode;
    console.log = originalLog;
    fs.rmSync(dir, { recursive: true, force: true });
  });

  test("reads and trims the real input from the given folder", () => {
    assert.equal(common.readPuzzleInput(false, dir), "real input");
  });

  test("reads the test input in test mode", () => {
    assert.equal(common.readPuzzleInput(true, dir), "test input");
  });

  test("null follows TEST_MODE", () => {
    withTestMode("true", () => assert.equal(common.readPuzzleInput(null, dir), "test input"));
    withTestMode("false", () => assert.equal(common.readPuzzleInput(null, dir), "real input"));
    withTestMode(undefined, () => assert.equal(common.readPuzzleInput(null, dir), "real input"));
  });

  test("an explicit value overrides TEST_MODE", () => {
    withTestMode("true", () => assert.equal(common.readPuzzleInput(false, dir), "real input"));
    withTestMode("false", () => assert.equal(common.readPuzzleInput(true, dir), "test input"));
  });

  test("getInputLines without input follows TEST_MODE", () => {
    const cwd = process.cwd();
    process.chdir(dir);
    try {
      withTestMode("true", () => assert.deepEqual(common.getInputLines(), ["test input"]));
    } finally {
      process.chdir(cwd);
    }
  });

  test("defaults to the current working directory", () => {
    const cwd = process.cwd();
    process.chdir(dir);
    try {
      assert.equal(common.readPuzzleInput(), "real input");
    } finally {
      process.chdir(cwd);
    }
  });

  test("exits with an error naming the file when it is missing", () => {
    const missing = path.join(dir, "nope");
    const result = runNode(`common.readPuzzleInput(false, ${JSON.stringify(missing)});`);
    assert.equal(result.status, 1);
    assert.match(result.stderr, /Error reading puzzle input: ENOENT/);
    assert.ok(
      result.stderr.includes(`Attempted to read from: ${path.join(missing, common.PUZZLE_INPUT)}`),
      result.stderr
    );
    assert.doesNotMatch(result.stderr, /ReferenceError/);
  });
});

describe("getInputLines", () => {
  test("splits into lines and drops empty ones", () => {
    assert.deepEqual(common.getInputLines("a b\n\nc\n"), ["a b", "c"]);
  });

  test("an empty string gives no lines instead of reading a file", () => {
    assert.deepEqual(common.getInputLines(""), []);
  });
});

describe("getWholeInputContent", () => {
  test("joins lines without separators", () => {
    assert.equal(common.getWholeInputContent("abc\ndef\nghi"), "abcdefghi");
  });

  test("an empty string stays empty instead of reading a file", () => {
    assert.equal(common.getWholeInputContent(""), "");
  });
});

describe("splitString", () => {
  test("splits on any whitespace", () => {
    assert.deepEqual(common.splitString("  7 6\t4  2\n1 "), ["7", "6", "4", "2", "1"]);
  });

  test("whitespace only gives an empty array", () => {
    assert.deepEqual(common.splitString("   "), []);
  });
});

describe("arrayAtoI", () => {
  test("converts strings to integers", () => {
    assert.deepEqual(common.arrayAtoI(["1", "-2", "30"]), [1, -2, 30]);
  });

  test("throws on a value that is not a number", () => {
    assert.throws(() => common.arrayAtoI(["1", "x"]), /Cannot convert 'x' to integer/);
  });
});

describe("string helpers", () => {
  test("reverseString", () => {
    assert.equal(common.reverseString(""), "");
    assert.equal(common.reverseString("abc"), "cba");
    assert.equal(common.reverseString("a⭐b"), "b⭐a");
    assert.equal(common.reverseString("a🎄b"), "b🎄a");
  });

  test("stringToStringArray", () => {
    assert.deepEqual(common.stringToStringArray(""), []);
    assert.deepEqual(common.stringToStringArray("abc"), ["a", "b", "c"]);
    assert.deepEqual(common.stringToStringArray("a🎄"), ["a", "🎄"]);
  });

  test("stringArrayContains", () => {
    assert.equal(common.stringArrayContains(["a", "bc"], "bc"), true);
    assert.equal(common.stringArrayContains(["a", "bc"], "b"), false);
    assert.equal(common.stringArrayContains([], "a"), false);
  });

  test("parseNumbers", () => {
    assert.deepEqual(common.parseNumbers("move 3 from -1 to 22"), [3, 1, 22]);
    assert.deepEqual(common.parseNumbers("move 3 from -1 to 22", true), [3, -1, 22]);
    assert.deepEqual(common.parseNumbers("no numbers"), []);
  });
});

describe("array and math helpers", () => {
  test("sum", () => {
    assert.equal(common.sum([]), 0);
    assert.equal(common.sum([1, 2, -3, 10]), 10);
  });

  test("sum absolute", () => {
    assert.equal(common.sum([1, 2, -3, 10], true), 16);
  })

  test("createGrid", () => {
    assert.deepEqual(common.createGrid(["ab", "cd"]), [
      ["a", "b"],
      ["c", "d"],
    ]);
  });

  test("min and max", () => {
    assert.equal(common.min(3, -1), -1);
    assert.equal(common.max(3, -1), 3);
  });

  test("measureTime returns the result and a duration", () => {
    const { result, elapsed } = common.measureTime((a, b) => a + b, 2, 3);
    assert.equal(result, 5);
    assert.ok(Number.isInteger(elapsed) && elapsed >= 0);
  });
});

describe("interactive helpers", () => {
  test("askQuestion resolves with the typed answer", () => {
    const result = runNode(
      `common.askQuestion("Name? ").then((a) => console.log("answer=" + a));`,
      "Rudolph\n"
    );
    assert.equal(result.status, 0, result.stderr);
    assert.match(result.stdout, /Name\? /);
    assert.match(result.stdout, /answer=Rudolph/);
  });

  test("createReadlineInterface asks questions until closed", async () => {
    // Answer each prompt as it appears, like a person typing. Piping all the
    // answers up front would lose the ones sent before their question is asked.
    const answers = { "1? ": "x\n", "2? ": "y\n" };
    const child = spawn(process.execPath, [
      "-e",
      `const common = require(${JSON.stringify(MODULE_PATH)});
       const { rl, askQuestion } = common.createReadlineInterface();
       (async () => {
         const a = await askQuestion("1? ");
         const b = await askQuestion("2? ");
         rl.close();
         console.log("answers=" + a + "," + b);
       })();`,
    ]);

    let stdout = "";
    child.stdout.setEncoding("utf8");
    child.stdout.on("data", (chunk) => {
      stdout += chunk;
      for (const [prompt, answer] of Object.entries(answers)) {
        if (chunk.includes(prompt)) child.stdin.write(answer);
      }
    });

    const [code] = await once(child, "close");
    assert.equal(code, 0);
    assert.match(stdout, /answers=x,y/);
  });
});
