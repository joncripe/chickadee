import { formatValue } from "./format.js";
import { known, summaries } from "./summaries.js";

export const recentPoints = 10;
export const fewestPoints = 5;
export const unusualChange = 0.5;

const mostTitles = 2;
const titleLength = 80;
const groupedTitleLength = 40;

// Unusual values
function compare(recent, value) {
  if (value === null || recent.length < fewestPoints) return { change: 0 };
  const usual = summaries.median.combine(recent);
  const change = usual > 0 ? value / usual - 1 : 0;
  return { usual, change: Math.abs(change) < unusualChange ? 0 : change };
}

export function withChanges(points, metrics) {
  const shares = new Set(
    metrics.filter(({ summary }) => summary === "share").map(({ id }) => id),
  );
  const recent = new Map();
  return points.map((point) => {
    const { metric, series, value } = point;
    if (shares.has(metric)) return { ...point, change: 0 };
    const key = JSON.stringify([metric, series]);
    const values = recent.get(key) ?? [];
    if (value !== null)
      recent.set(key, [...values, value].slice(-recentPoints));
    return { ...point, ...compare(values, value) };
  });
}

const words = {
  seconds: ["slower", "faster"],
  dollars: ["pricier", "cheaper"],
};

const unusual = (points) => points.filter(({ change }) => change);
export const countUnusual = (points) => unusual(points).length;

function headline(found, total, [more, less]) {
  const above = found.filter(({ change }) => change > 0).length;
  const parts = [
    [above, more],
    [found.length - above, less],
  ].filter(([count]) => count);
  const text = parts.map(([count, word]) => `${count} ${word}`).join(", ");
  if (total > 1) return `${text} than usual`;
  const [[, word]] = parts;
  return `${word[0].toUpperCase()}${word.slice(1)} than usual`;
}

export function oddities(points, metric) {
  const found = unusual(points);
  if (found.length === 0) return null;
  const { value, usual, change, label } = found.reduce((a, b) =>
    Math.abs(b.change) > Math.abs(a.change) ? b : a,
  );
  const total = known(points).length;
  const largest = Math.max(value, usual);
  const bar = (name, amount) => ({
    name,
    text: formatValue(amount, metric),
    size: Math.max(0, amount / largest),
  });
  return {
    count: found.length,
    total,
    change,
    headline: headline(found, total, words[metric.unit] ?? ["higher", "lower"]),
    bars: [bar(label || "This one", value), bar("Usual", usual)],
  };
}

function reason(points, metric) {
  const odd = oddities(points, metric);
  if (!odd) return "";
  const size = Math.round(Math.abs(odd.change) * 100).toLocaleString("en-US");
  const percent = `${odd.change > 0 ? "+" : "−"}${size}%`;
  if (odd.total === 1) return `${odd.headline} (${percent})`;
  return `${odd.count} of ${odd.total} unusual: ${odd.headline}, most of all ${odd.bars[0].name} (${percent})`;
}

// Titles
function shorten(title, length) {
  const letters = [...title];
  return letters.length > length
    ? `${letters.slice(0, length - 1).join("")}…`
    : title;
}

function titlesText(points) {
  if (points.length === 1) return shorten(points[0].title ?? "", titleLength);
  const titles = [
    ...new Set(points.map(({ title }) => title).filter(Boolean)),
  ].toReversed();
  const more = titles.length - mostTitles;
  const shown = titles
    .slice(0, mostTitles)
    .map((title) => shorten(title, groupedTitleLength))
    .join(", ");
  return more > 0 ? `${shown} and ${more} more` : shown;
}

export function insights(points, metric) {
  return [reason(points, metric), titlesText(points)].filter(Boolean);
}
