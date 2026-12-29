import { formatDate, formatTick } from "./format.js";

const plotTop = 12;
const axisHeight = 24;
const labelWidth = 64;
const narrowestPoint = 10;
const narrowestPeriod = 6;
const thinnest = 3;
const gap = 2;

function shape(tag, { text, ...attributes }, children = []) {
  const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
  if (text !== undefined) node.textContent = text;
  for (const [name, value] of Object.entries(attributes))
    node.setAttribute(name, value);
  node.append(...children);
  return node;
}

// Points or periods
const periods = [
  { name: "day", days: 1, start: ({ y, m, d }, n) => new Date(y, m, d + n) },
  {
    name: "week",
    days: 7,
    start: ({ y, m, d }, n) =>
      new Date(y, m, d - new Date(y, m, d).getDay() + 7 * n),
  },
  { name: "month", days: 28, start: ({ y, m }, n) => new Date(y, m + n, 1) },
  { name: "year", days: 365, start: ({ y }, n) => new Date(y + n, 0, 1) },
];

function group(points, from, to, width) {
  if (points.length <= width / narrowestPoint) {
    return {
      slots: points.map((point) => ({ start: point.date, points: [point] })),
    };
  }

  const days = (to - from) / 86400000;
  const period =
    periods.find((p) => days / p.days + 1 <= width / narrowestPeriod) ??
    periods.at(-1);
  const startOf = (date, n = 0) =>
    period.start(
      { y: date.getFullYear(), m: date.getMonth(), d: date.getDate() },
      n,
    );
  const slots = new Map();
  for (
    let n = 0, start = startOf(from);
    start <= to;
    start = startOf(from, ++n)
  ) {
    slots.set(start.getTime(), { start, points: [] });
  }
  for (const point of points)
    slots.get(startOf(point.date).getTime()).points.push(point);
  return { slots: [...slots.values()], period: period.name };
}

// Axis
const durationSteps = [
  1, 2, 5, 10, 15, 30, 60, 120, 300, 600, 900, 1800, 3600, 7200, 10800, 21600,
  43200,
];

function step(range, unit) {
  const smallest = range / 3;
  if (unit === "seconds") {
    const found = durationSteps.find((size) => size >= smallest);
    if (found) return found;
    return 86400 * step(range / 86400);
  }
  const power = 10 ** Math.floor(Math.log10(smallest));
  return power * [1, 2, 5, 10].find((size) => size * power >= smallest * 0.999);
}

function ticks(values, { summary, unit }) {
  if (summary === "share") return [0, 0.5, 1];
  const [lowest, highest] = [Math.min(0, ...values), Math.max(0, ...values)];
  if (lowest === highest) return [0, 1];
  const size = step(highest - lowest, unit);
  const first = Math.floor(lowest / size + 0.001);
  const last = Math.ceil(highest / size - 0.001);
  return Array.from(
    { length: last - first + 1 },
    (_, index) => (first + index) * size,
  );
}

// Columns
function column(name, left, right, top, bottom, rounded) {
  const radius = rounded ? Math.min(4, bottom - top, (right - left) / 2) : 0;
  const d = `M${left},${bottom}V${top + radius}q0,${-radius} ${radius},${-radius}H${right - radius}q${radius},0 ${radius},${radius}V${bottom}Z`;
  return shape("path", { class: name, d });
}

function seed(center) {
  const d = "M0,0C2,3 4,5 4,7.5C4,12 -4,12 -4,7.5C-4,5 -2,3 0,0Z";
  return shape("g", { transform: `translate(${center} 0)` }, [
    shape("path", { class: "cache", d }),
    shape("line", { class: "groove", y1: 4, y2: 8.5 }),
  ]);
}

export function drawChart(
  container,
  {
    points,
    from,
    to,
    metric,
    name,
    summarize,
    describe,
    hasNote,
    focusOn,
    onSelect,
  },
) {
  const width = container.clientWidth;
  const height = container.clientHeight;
  const { slots, period } = group(points, from, to, width - labelWidth);
  const marks = slots.map((slot) => ({
    ...slot,
    value: summarize(slot.points),
  }));

  const steps = ticks(
    marks.map(({ value }) => value),
    metric,
  );
  const labels = steps.map((value) => formatTick(value, metric));
  const plot = {
    left: Math.max(...labels.map((label) => label.length)) * 8 + 8,
    right: width - 2,
    top: plotTop,
    bottom: height - axisHeight,
  };
  const y = (value) =>
    plot.bottom -
    ((value - steps[0]) / (steps.at(-1) - steps[0])) * (plot.bottom - plot.top);
  const band = (plot.right - plot.left) / marks.length;
  const thickness = Math.min(24, band * 0.75);

  const svg = shape("svg", {
    width,
    height,
    role: "group",
    "aria-label": name,
  });
  steps.forEach((value, index) => {
    svg.append(
      shape("line", {
        class: "grid",
        x1: plot.left,
        x2: plot.right,
        y1: y(value),
        y2: y(value),
      }),
      shape("text", {
        x: plot.left - 8,
        y: y(value) + 4,
        "text-anchor": "end",
        text: labels[index],
      }),
    );
  });

  const isLong = marks.at(-1).start - marks[0].start > 300 * 86400000;
  const dateStyle = isLong && period !== "year" ? "month" : (period ?? "day");
  let labeled = -labelWidth;
  let previousText;
  const nodes = [];
  marks.forEach((mark, index) => {
    const center = plot.left + band * (index + 0.5);
    const text = formatDate(mark.start, dateStyle);
    if (
      text !== previousText &&
      center - labeled >= labelWidth &&
      center + labelWidth / 2 <= width
    ) {
      svg.append(
        shape("text", {
          x: center,
          y: height - 6,
          "text-anchor": "middle",
          text,
        }),
      );
      labeled = center;
    }
    previousText = text;
    if (mark.points.length === 0) return;

    const [left, right] = [center - thickness / 2, center + thickness / 2];
    const shapes = [
      shape("rect", {
        class: "hit",
        x: center - band / 2,
        y: plot.top,
        width: band,
        height: plot.bottom - plot.top,
      }),
    ];
    if (mark.value === null) {
      const radius = Math.min(4, thickness / 2);
      shapes.push(
        shape("circle", {
          class: "unknown",
          cx: center,
          cy: y(0) - radius - 2,
          r: radius,
        }),
      );
    } else if (metric.summary === "share") {
      const split = Math.min(
        plot.bottom - thinnest,
        Math.max(plot.top + thinnest + gap, y(mark.value)),
      );
      if (mark.value === 1)
        shapes.push(column("main", left, right, plot.top, plot.bottom, true));
      else if (mark.value === 0)
        shapes.push(column("rest", left, right, plot.top, plot.bottom, true));
      else {
        shapes.push(column("main", left, right, split, plot.bottom, false));
        shapes.push(column("rest", left, right, plot.top, split - gap, true));
      }
    } else if (mark.value < 0) {
      shapes.push(
        column(
          "main",
          left,
          right,
          y(0),
          Math.max(y(mark.value), y(0) + thinnest),
          false,
        ),
      );
    } else {
      shapes.push(
        column(
          "main",
          left,
          right,
          Math.min(y(mark.value), y(0) - thinnest),
          y(0),
          true,
        ),
      );
    }

    if (mark.points.some(hasNote)) shapes.push(seed(center));

    const link = mark.points.length === 1 && mark.points[0].url;
    const node = shape(
      link ? "a" : "g",
      {
        class: "mark",
        tabindex: -1,
        "data-time": mark.points[0].time,
        "aria-label": describe(mark, period).join(", "),
        ...(link ? { href: link } : { role: "img" }),
      },
      shapes,
    );
    node.addEventListener("focus", () => select(node));
    nodes.push({ node, center, mark });
    svg.append(node);
  });

  // Selected point
  let current = nodes.at(-1);
  current.node.setAttribute("tabindex", 0);

  function select(node) {
    const found = nodes.find((candidate) => candidate.node === node);
    current.node.setAttribute("tabindex", -1);
    current = found;
    current.node.setAttribute("tabindex", 0);
    onSelect(node, found.mark, period);
  }

  let isTouch = false;
  const point = (event) => {
    isTouch = event.pointerType === "touch";
    const x = event.clientX - svg.getBoundingClientRect().left;
    const nearest = nodes.reduce((a, b) =>
      Math.abs(b.center - x) < Math.abs(a.center - x) ? b : a,
    );
    if (!nearest.node.hasAttribute("data-selected")) select(nearest.node);
  };
  svg.addEventListener("pointermove", point);
  svg.addEventListener("pointerdown", point);
  svg.addEventListener("click", (event) => {
    if (isTouch && event.detail > 0) event.preventDefault();
  });
  svg.addEventListener("keydown", (event) => {
    if (event.key === "Enter" && event.repeat) event.preventDefault();
    const index = nodes.indexOf(current);
    const target = {
      ArrowLeft: index - 1,
      ArrowRight: index + 1,
      Home: 0,
      End: nodes.length - 1,
    }[event.key];
    if (target === undefined || event.altKey || event.ctrlKey || event.metaKey)
      return;
    event.preventDefault();
    nodes[target]?.node.focus();
  });

  const focused = container.querySelector(".mark:focus")?.dataset.time;
  container.replaceChildren(svg);
  if (focusOn)
    nodes.find(({ mark }) => mark.points.includes(focusOn))?.node.focus();
  else if (focused)
    nodes
      .find(({ mark }) => mark.points.some(({ time }) => time === focused))
      ?.node.focus();
  return period;
}
