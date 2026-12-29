import { formatDate, formatPoint, formatValue } from "./format.js";
import { oddities } from "./insights.js";

const day = 86400000;
const recentTime = 90 * day;
const quietTime = 7 * day;
const shortestStreak = 3;
const lowIsGood = ["seconds", "dollars"];

const pickMost = (items, amount) =>
  items.reduce(
    (best, item) => (best && amount(best) >= amount(item) ? best : item),
    undefined,
  );

function lines(sections) {
  return sections.flatMap((section) =>
    section.metrics.flatMap((metric) => {
      const points = section.points.filter(
        ({ metric: id }) => id === metric.id,
      );
      return [...Map.groupBy(points, ({ series }) => series)].map(
        ([series, some]) => ({ section, metric, series, points: some }),
      );
    }),
  );
}

const nameOf = ({ section, series }) => series || section.title;

// Unusual points
function unusual(sections, now, isWanted) {
  const found = lines(sections).flatMap((line) =>
    line.points
      .filter(({ date }) => date <= now && now - date < recentTime)
      .filter(({ change }) => isWanted(change, line.metric))
      .map((point) => ({ ...line, point })),
  );
  const most = pickMost(found, ({ point }) => Math.abs(point.change));
  if (!most) return;
  const { point, metric } = most;
  const { headline } = oddities([point], metric);
  const value = formatValue(point.value, metric);
  const when = formatDate(point.date, "full");
  return {
    ...most,
    text: `${nameOf(most)}, “${metric.title}”: ${value} on ${when}. ${headline}.`,
  };
}

// Oldest and newest names
function byName(sections) {
  const names = Map.groupBy(
    lines(sections).filter(({ series }) => series),
    ({ series }) => series,
  );
  return names.size > 1 ? [...names.values()] : [];
}

function newest(sections, now) {
  const firsts = byName(sections).map((some) =>
    pickMost(
      some.map((line) => ({ ...line, point: line.points[0] })),
      ({ point }) => -point.date,
    ),
  );
  const found = pickMost(firsts, ({ point }) => point.date);
  if (!found || now - found.point.date > recentTime) return;
  const when = formatDate(found.point.date, "full");
  return {
    ...found,
    text: `${nameOf(found)} is the newest name here. Its first point is from ${when}.`,
  };
}

function quietest(sections, now) {
  const lasts = byName(sections).map((some) =>
    pickMost(
      some.map((line) => ({ ...line, point: line.points.at(-1) })),
      ({ point }) => point.date,
    ),
  );
  const found = pickMost(lasts, ({ point }) => -point.date);
  if (!found || now - found.point.date < quietTime) return;
  const when = formatDate(found.point.date, "full");
  return {
    ...found,
    text: `${nameOf(found)} has been quiet the longest. Its last point is from ${when}.`,
  };
}

// Streaks
function streak(sections) {
  const found = lines(sections)
    .filter(({ metric }) => metric.summary === "share")
    .map((line) => {
      const known = line.points.filter(({ value }) => value !== null);
      const lastMiss = known.findLastIndex(({ value }) => value !== 1);
      return {
        ...line,
        count: known.length - 1 - lastMiss,
        point: known.at(-1),
      };
    });
  const longest = pickMost(found, ({ count }) => count);
  if (!longest || longest.count < shortestStreak) return;
  const result = formatPoint(longest.point, longest.metric);
  return {
    ...longest,
    text: `${nameOf(longest)}, “${longest.metric.title}”: ${result} ${longest.count.toLocaleString("en-US")} times in a row.`,
  };
}

// Stopped sections
function stopped(sections) {
  const lasts = lines(
    sections.filter(({ outOfDate, turnedOff }) => outOfDate || turnedOff),
  ).map((line) => ({ ...line, point: line.points.at(-1) }));
  const found = pickMost(lasts, ({ point }) => point.date);
  if (!found) return;
  const { title, turnedOff } = found.section;
  return {
    ...found,
    text: `${title} is ${turnedOff ? "turned off" : "out of date"}. Its last point is from ${formatDate(found.point.date, "full")}.`,
  };
}

const finders = {
  fool: newest,
  magician: (sections, now) =>
    unusual(
      sections,
      now,
      (change, { unit }) => change < 0 && lowIsGood.includes(unit),
    ),
  hermit: quietest,
  death: stopped,
  tower: (sections, now) => unusual(sections, now, (change) => change > 0),
  star: streak,
};

export const findClue = (card, sections, now = Date.now()) =>
  finders[card](sections, now);

// From the page to the cards
let page;

export function shareClues(sections, show) {
  page = { sections, show };
}

export function clueFor(card) {
  const clue = page && findClue(card, page.sections);
  return clue && { text: clue.text, show: () => page.show(clue) };
}
