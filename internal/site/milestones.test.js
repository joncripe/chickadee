import assert from "node:assert/strict";
import test from "node:test";
import { findVisit } from "./assets/milestones.js";

const now = Date.parse("2026-12-29T12:00:00Z");
const day = 86400000;

const section = (count, newestAge, title = "Nest") => ({
  title,
  points: Array.from({ length: count }, (_, index) => ({
    date: new Date(now - newestAge * day - (count - 1 - index)),
  })),
});
const visit = (...sections) => findVisit(sections, null, now);

test("a visitor comes for each milestone", () => {
  const birds = [100, 500, 1000, 5000, 10000].map(
    (count) => visit(section(count, 1)).bird,
  );
  assert.deepEqual(birds, [
    "cardinal",
    "blue-jay",
    "cardinal",
    "blue-jay",
    "cardinal",
  ]);
  assert.equal(
    visit(section(1000, 1)).reason,
    "Nest has its 1,000th point, dated Dec 28, 2026. It has other repos to see.",
  );
});

test("nobody comes without a recent milestone", () => {
  assert.equal(visit(section(0, 0)), undefined);
  assert.equal(visit(section(99, 1)), undefined);
  assert.equal(visit(section(100, 7)), undefined);
  assert.equal(visit(section(100, -1)), undefined);
});

test("the newest milestone gets the visitor", () => {
  const sections = [section(100, 3, "Old"), section(500, 1, "New")];
  const { section: found, count } = visit(...sections);
  assert.equal(found, sections[1]);
  assert.equal(count, 500);
});

test("a preview needs no milestone and claims none", () => {
  const sections = [section(0, 0)];
  const { bird, reason } = findVisit(sections, "blue-jay", now);
  assert.equal(bird, "blue-jay");
  assert.match(reason, /you asked/);
  assert.equal(findVisit(sections, "owl", now), undefined);
});
