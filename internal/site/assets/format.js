const locale = "en-US";
export const unnamed = "Other";

// Values
const durations = [
  { size: 86400, name: "d", part: 3600, partName: "h" },
  { size: 3600, name: "h", part: 60, partName: "m" },
  { size: 60, name: "m", part: 1, partName: "s" },
];

function duration(seconds) {
  if (seconds < 10) return `${plain(seconds, 1)}s`;
  for (const { size, name, part, partName } of durations) {
    const rounded = Math.round(seconds / part) * part;
    if (rounded < size) continue;
    const rest = (rounded % size) / part;
    return `${plain(Math.floor(rounded / size))}${name}${rest ? ` ${rest}${partName}` : ""}`;
  }
  return `${Math.round(seconds)}s`;
}

function dollars(amount) {
  const digits =
    amount !== 0 && Math.abs(amount) < 0.0995
      ? { maximumSignificantDigits: 2 }
      : {};
  return amount.toLocaleString(locale, {
    style: "currency",
    currency: "USD",
    ...digits,
  });
}

function plain(number, digits = 2) {
  const isSmall = Math.abs(number) < 1;
  return number.toLocaleString(
    locale,
    isSmall
      ? { maximumSignificantDigits: 2 }
      : { maximumFractionDigits: digits },
  );
}

export function percent(share) {
  const rounded = Math.round(share * 1000) / 10;
  if (share > 0 && share < 1)
    return `${Math.min(99.9, Math.max(0.1, rounded))}%`;
  return `${rounded}%`;
}

export function formatTick(value, { unit, summary }) {
  if (summary === "share") return percent(value);
  if (unit === "seconds") return duration(value);
  if (unit === "dollars") return dollars(value);
  return value.toLocaleString(locale, { notation: "compact" });
}

export function formatValue(value, metric) {
  if (value === null) return "Unknown";
  if (metric.summary === "share") return percent(value);
  if (["seconds", "dollars"].includes(metric.unit))
    return formatTick(value, metric);
  return `${plain(value)} ${metric.unit}`.trim();
}

export function formatPoint({ value }, metric) {
  if (value === null || metric.summary !== "share")
    return formatValue(value, metric);
  return value ? metric.unit : `not ${metric.unit}`;
}

// Dates
const dateStyles = {
  day: { month: "short", day: "numeric" },
  week: { month: "short", day: "numeric" },
  month: { month: "short", year: "numeric" },
  year: { year: "numeric" },
  full: { month: "short", day: "numeric", year: "numeric" },
  time: {
    month: "short",
    day: "numeric",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
  },
};

const dateFormats = Object.fromEntries(
  Object.entries(dateStyles).map(([name, style]) => [
    name,
    new Intl.DateTimeFormat(locale, style),
  ]),
);

export const formatDate = (date, style) => dateFormats[style].format(date);

const ages = [
  ["year", 365 * 86400],
  ["month", 30 * 86400],
  ["day", 86400],
  ["hour", 3600],
  ["minute", 60],
];

export function formatAge(date) {
  const seconds = (Date.now() - date) / 1000;
  const age = ages.find(([, size]) => seconds >= size);
  if (!age) return "just now";
  return new Intl.RelativeTimeFormat("en").format(
    -Math.floor(seconds / age[1]),
    age[0],
  );
}
