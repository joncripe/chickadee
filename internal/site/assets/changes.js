import { formatValue, unnamed } from "./format.js";
import { known, summaries, summarize } from "./summaries.js";

export const minimumPoints = 10;
export const minimumChange = 0.1;

const period = 30 * 86400000;
const roundingError = 1e-9;

function isPartial({ outOfDate, turnedOff, points }, start) {
  return outOfDate || turnedOff || points[0].date > start;
}

function changeSize(before, after, { summary }) {
  const difference = Math.abs(after - before);
  if (difference === 0 || summary === "share") return difference;
  return difference / Math.max(Math.abs(before), Math.abs(after));
}

function compare(section, metric, series, points, now) {
  const [middle, start] = [now - period, now - 2 * period];
  const recent = points.filter(({ date }) => date > middle);
  const earlier = points.filter(({ date }) => date > start && date <= middle);
  if ([recent, earlier].some((some) => known(some).length < minimumPoints))
    return [];
  if (metric.summary === "sum" && isPartial(section, start)) return [];

  const [before, after] = [earlier, recent].map((some) =>
    summarize(some, metric),
  );
  const size = changeSize(before, after, metric);
  return [{ section, metric, series, before, after, size }];
}

function describe({ section, metric, series, before, after }) {
  const isShare = metric.summary === "share";
  const name = summaries[metric.summary].name.toLowerCase();
  const hasNames = section.points.some((point) => point.series);
  const [from, to] = [before, after].map((value) =>
    `${formatValue(value, metric)} ${isShare ? metric.unit : ""}`.trim(),
  );
  return [
    `${section.title}: the ${isShare ? "" : `${name} `}“${metric.title}”`,
    ...(hasNames ? [`for ${series || unnamed}`] : []),
    `went from ${from} to ${to} in the last 30 days, compared with the 30 days before.`,
  ].join(" ");
}

export function findChange(sections, now = Date.now()) {
  const compared = sections.flatMap((section) =>
    section.metrics.flatMap((metric) => {
      const points = section.points.filter(
        (point) => point.metric === metric.id,
      );
      return [...Map.groupBy(points, ({ series }) => series)].flatMap(
        ([series, some]) => compare(section, metric, series, some, now),
      );
    }),
  );
  if (compared.length === 0)
    return {
      text: `Too early to tell. Comparing takes up-to-date history, with at least ${minimumPoints} points in each of the last two 30-day periods.`,
    };

  const biggest = compared.reduce((a, b) => (b.size > a.size ? b : a));
  if (biggest.size < minimumChange - roundingError)
    return {
      text: "No big news. In every chart that can be compared, the last 30 days look much like the 30 days before.",
    };
  return { ...biggest, text: describe(biggest) };
}
