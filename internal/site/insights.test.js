import assert from "node:assert/strict";
import test from "node:test";
import {
  countUnusual,
  fewestPoints,
  insights,
  oddities,
  withChanges,
} from "./assets/insights.js";

const speed = { id: "speed", unit: "seconds", summary: "median" };
const passed = { id: "passed", summary: "share" };

const point = (value, more) => ({
  metric: "speed",
  series: "ci.yml",
  value,
  ...more,
});
const usual = Array(fewestPoints).fill(60);
const lastChange = (values, last) =>
  withChanges(
    [...values.map((value) => point(value)), point(last)],
    [speed],
  ).at(-1);

test("says how far a value is from the recent ones", () => {
  const texts = (value) => insights([lastChange(usual, value)], speed);
  assert.deepEqual(texts(90), ["Slower than usual (+50%)"]);
  assert.deepEqual(texts(30), ["Faster than usual (−50%)"]);
  assert.deepEqual(texts(1260), ["Slower than usual (+2,000%)"]);
  assert.deepEqual(texts(89), []);
});

test("stays quiet when it can't tell", () => {
  assert.equal(lastChange(usual.slice(1), 600).change, 0);
  assert.equal(lastChange([...usual.slice(1), null], 600).change, 0);
  assert.equal(lastChange(usual, null).change, 0);
  assert.equal(lastChange(Array(fewestPoints).fill(0), 5).change, 0);
});

test("only compares a value with the 10 before it", () => {
  assert.equal(lastChange([...usual, ...Array(10).fill(600)], 600).change, 0);
});

test("compares each series and metric apart, and never a share", () => {
  const points = [
    ...usual.map((value) => point(value)),
    point(600, { series: "release.yml" }),
    ...Array(fewestPoints).fill(point(1, { metric: "passed" })),
    point(0, { metric: "passed" }),
  ];
  assert.equal(countUnusual(withChanges(points, [speed, passed])), 0);
});

test("lists a group's newest titles once each", () => {
  const titled = (title) => ({ title, change: 0 });
  const group = ["One", "Two", "Two", undefined, "Three", "Four", "Five"];
  assert.deepEqual(insights(group.map(titled), speed), [
    "Five, Four and 3 more",
  ]);
  assert.deepEqual(insights([titled("One"), titled("Two")], speed), [
    "Two, One",
  ]);
  assert.deepEqual(insights([titled(undefined), titled("")], speed), []);
});

test("counts a group's unusual values and compares the oddest", () => {
  const some = [
    { value: 180, usual: 60, change: 2, label: "#4" },
    { value: 60, usual: 60, change: 0 },
    { value: null, change: 0 },
    { value: 24, usual: 60, change: -0.6 },
  ];
  assert.deepEqual(oddities(some, speed), {
    count: 2,
    total: 3,
    change: 2,
    headline: "1 slower, 1 faster than usual",
    bars: [
      { name: "#4", text: "3m", size: 1 },
      { name: "Usual", text: "1m", size: 1 / 3 },
    ],
  });
  assert.deepEqual(insights(some, speed), [
    "2 of 3 unusual: 1 slower, 1 faster than usual, most of all #4 (+200%)",
  ]);
  assert.equal(oddities(some.slice(1, 3), speed), null);
  const bytes = { unit: "bytes", summary: "median" };
  assert.equal(oddities(some.slice(1), bytes).headline, "1 lower than usual");
});

test("shortens long titles, more so in a group", () => {
  const long = { title: "🐦".repeat(90), change: 0 };
  assert.deepEqual(insights([long], speed), [`${"🐦".repeat(79)}…`]);
  assert.deepEqual(insights([long, long], speed), [`${"🐦".repeat(39)}…`]);
});
