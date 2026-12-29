export const total = (numbers) =>
  numbers.reduce((sum, number) => sum + number, 0);
const mean = (numbers) => total(numbers) / numbers.length;

function median(numbers) {
  const sorted = numbers.toSorted((a, b) => a - b);
  const middle = sorted.length / 2;
  return (sorted[Math.ceil(middle) - 1] + sorted[Math.floor(middle)]) / 2;
}

export const summaries = {
  median: { name: "Median", combine: median },
  mean: { name: "Average", combine: mean },
  sum: { name: "Total", combine: total },
  share: { name: "Share", combine: mean },
};

export const known = (points) =>
  points.map(({ value }) => value).filter((value) => value !== null);

export function summarize(points, metric) {
  const values = known(points);
  return values.length ? summaries[metric.summary].combine(values) : null;
}
