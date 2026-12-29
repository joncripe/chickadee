import assert from "node:assert/strict";
import test from "node:test";
import { findClue } from "./assets/clues.js";
import { withChanges } from "./assets/insights.js";

const now = Date.parse("2026-12-29T12:00:00Z");
const day = 86400000;
const speed = {
  id: "speed",
  title: "Speed",
  unit: "seconds",
  summary: "median",
};
const passing = {
  id: "passing",
  title: "Passing",
  unit: "passed",
  summary: "share",
};

const line = (metric, series, values, newestAge = 1) =>
  values.map((value, index) => ({
    metric,
    series,
    value,
    date: new Date(now - (newestAge + values.length - 1 - index) * day),
  }));
const section = (points, more) => ({
  title: "Nest",
  metrics: [speed, passing],
  points: withChanges(points, [speed, passing]),
  ...more,
});
const text = (card, ...sections) => findClue(card, sections, now)?.text;
const usual = Array(6).fill(60);

test("the Tower finds the biggest jump and the Magician the biggest saving", () => {
  const nest = section([
    ...line("speed", "a", [...usual, 120, 60]),
    ...line("speed", "b", [...usual, 180, 6]),
  ]);
  assert.equal(
    text("tower", nest),
    "b, “Speed”: 3m on Dec 27, 2026. Slower than usual.",
  );
  assert.equal(
    text("magician", nest),
    "b, “Speed”: 6s on Dec 28, 2026. Faster than usual.",
  );
  assert.equal(findClue("tower", [nest], now).point.value, 180);
});

test("old jumps are forgotten", () => {
  const old = section(line("speed", "a", [...usual, 180, 6], 90));
  assert.equal(text("tower", old), undefined);
  assert.equal(text("magician", old), undefined);
});

test("a lower value is only good when it's time or money", () => {
  const birds = { ...speed, unit: "birds" };
  const points = withChanges(line("speed", "a", [...usual, 6]), [birds]);
  assert.equal(
    text("magician", section([], { metrics: [birds], points })),
    undefined,
  );
});

test("the Fool finds the newest name and the Hermit the quietest", () => {
  const nest = section([
    ...line("speed", "a", Array(10).fill(60), 1),
    ...line("speed", "b", [60], 8),
  ]);
  assert.match(text("fool", nest), /^b is the newest.*Dec 21, 2026\.$/);
  assert.match(text("hermit", nest), /^b has been quiet.*Dec 21, 2026\.$/);
  assert.equal(text("fool", section(line("speed", "a", [60]))), undefined);

  const pair = (age) =>
    section([
      ...line("speed", "a", [60], age),
      ...line("speed", "b", [60], age),
    ]);
  assert.equal(text("hermit", pair(6)), undefined);
  assert.equal(text("fool", pair(91)), undefined);
});

test("the Star counts the longest streak still going", () => {
  const nest = section([
    ...line("passing", "a", [1, 1, 1, 1, 1, 0]),
    ...line("passing", "b", [0, 1, 1, null, 1]),
  ]);
  assert.equal(text("star", nest), "b, “Passing”: passed 3 times in a row.");
  assert.equal(text("star", section(line("passing", "a", [1, 1]))), undefined);
});

test("Death finds sections that stopped", () => {
  const points = line("speed", "a", [60]);
  assert.equal(text("death", section(points)), undefined);
  assert.match(
    text("death", section(points, { outOfDate: true })),
    /^Nest is out of date\. Its last point is from Dec 28, 2026\.$/,
  );
  assert.match(
    text("death", section(points, { outOfDate: true, turnedOff: true })),
    /turned off/,
  );
});

test("an empty page has no clues", () => {
  for (const card of ["fool", "magician", "hermit", "death", "tower", "star"])
    assert.equal(text(card, section([])), undefined);
});
