import assert from "node:assert/strict";
import test from "node:test";
import { findChange, minimumChange, minimumPoints } from "./assets/changes.js";

const now = Date.parse("2026-12-29T12:00:00Z");
const daysAgo = (days) => new Date(now - days * 86400000);

const speed = {
  id: "speed",
  title: "Speed",
  unit: "seconds",
  summary: "median",
};
const passed = {
  id: "passed",
  title: "Checks",
  unit: "passed",
  summary: "share",
};
const eaten = { id: "eaten", title: "Eaten", unit: "seeds", summary: "sum" };

function points(metric, before, after, series = "ci.yml") {
  const make = (values, first) =>
    values.map((value, index) => ({
      metric: metric.id,
      series,
      value,
      date: daysAgo(first - index / 100),
    }));
  return [...make(before, 45), ...make(after, 15)];
}

const many = (value, count = minimumPoints) => Array(count).fill(value);
const section = (metrics, some, more) => ({
  title: "Nest",
  metrics,
  points: some,
  ...more,
});
const speedChange = (before, after) =>
  findChange([section([speed], points(speed, before, after))], now);

test("says what changed with both numbers", () => {
  const one = section([speed], points(speed, many(120), many(190)));
  const found = findChange([one], now);
  assert.equal(found.section, one);
  assert.equal(found.metric, speed);
  assert.equal(found.series, "ci.yml");
  assert.equal(
    found.text,
    "Nest: the median “Speed” for ci.yml went from 2m to 3m 10s in the last 30 days, compared with the 30 days before.",
  );
});

test("describes a share without a series", () => {
  const some = points(passed, many(1), [...many(1, 6), ...many(0, 4)], "");
  assert.match(
    findChange([section([passed], some)], now).text,
    /^Nest: the “Checks” went from 100% passed to 60% passed in/,
  );
});

test("names points without a series beside named ones", () => {
  const some = [
    ...points(speed, many(100), many(200), ""),
    ...points(speed, many(100), many(100)),
  ];
  assert.match(
    findChange([section([speed], some)], now).text,
    /“Speed” for Other went/,
  );
});

test("picks the biggest change in any direction", () => {
  const small = section([speed], points(speed, many(100), many(150)));
  const big = section(
    [speed, passed],
    [
      ...points(speed, many(100), many(130)),
      ...points(speed, many(100), many(20), "nightly.yml"),
      ...points(passed, many(1), many(1)),
    ],
  );
  const found = findChange([small, big], now);
  assert.equal(found.section, big);
  assert.equal(found.series, "nightly.yml");
});

test("handles zero", () => {
  assert.equal(speedChange(many(0), many(5)).size, 1);
  assert.equal(speedChange(many(5), many(0)).size, 1);
  assert.match(speedChange(many(0), many(0)).text, /^No big news/);
});

test("needs enough known points in both periods", () => {
  const few = [...many(100, minimumPoints - 1), null];
  for (const found of [
    speedChange(few, many(200)),
    speedChange(many(100), few),
    speedChange([], many(200)),
    findChange([section([speed], [])], now),
    findChange([], now),
  ]) {
    assert.match(found.text, /^Too early to tell/);
    assert.equal(found.metric, undefined);
  }
});

test("ignores points older than both periods", () => {
  const old = points(speed, many(1, 50), []).map((point) => ({
    ...point,
    date: daysAgo(60),
  }));
  const some = [...old, ...points(speed, many(100), many(100))];
  assert.match(findChange([section([speed], some)], now).text, /^No big news/);
});

test("ignores small changes", () => {
  const least = 100 * (1 - minimumChange);
  assert.match(speedChange(many(100), many(least + 1)).text, /^No big news/);
  assert.equal(speedChange(many(100), many(least - 1)).metric, speed);

  const oneFailed = points(passed, many(1), [...many(1, 9), 0]);
  assert.equal(findChange([section([passed], oneFailed)], now).metric, passed);
});

test("compares totals only over whole periods", () => {
  const some = points(eaten, many(10), many(20));
  const whole = [{ ...some[0], date: daysAgo(61) }, ...some];
  assert.match(
    findChange([section([eaten], whole)], now).text,
    /the total “Eaten” for ci.yml went from 100 seeds to 200 seeds/,
  );
  for (const partial of [
    section([eaten], some),
    section([eaten], whole, { outOfDate: true }),
    section([eaten], whole, { turnedOff: true }),
  ])
    assert.match(findChange([partial], now).text, /^Too early to tell/);
});
