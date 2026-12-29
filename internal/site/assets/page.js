import { findChange } from "./changes.js";
import { drawChart } from "./chart.js";
import {
  formatAge,
  formatDate,
  formatPoint,
  formatValue,
  unnamed,
} from "./format.js";
import { editNote, hasNote, loadNotes, noteText } from "./notes.js";
import { known, summaries, summarize, total } from "./summaries.js";

const tableRows = 100;

const byId = (id) => document.getElementById(id);
const status = byId("status");
const changeText = byId("change");
const ranges = [...document.querySelectorAll("#ranges button")];

function element(tag, { text, ...attributes } = {}, children = []) {
  const node = document.createElement(tag);
  if (text !== undefined) node.textContent = text;
  for (const [name, value] of Object.entries(attributes))
    node.setAttribute(name, value);
  node.append(...children);
  return node;
}

function safeLink(link) {
  try {
    return new URL(link).protocol === "https:" ? link : null;
  } catch {
    return null;
  }
}

function readable(point) {
  return { ...point, date: new Date(point.time), url: safeLink(point.link) };
}

function pointLink({ url, label }) {
  return url ? element("a", { href: url, text: label || "Open" }) : label;
}

// Summaries
function counts(points, metric) {
  const values = known(points);
  const unknown = points.length - values.length;
  const count = values.length.toLocaleString("en-US");
  const text = [];
  if (values.length && metric.summary === "share") {
    text.push(
      `${total(values).toLocaleString("en-US")} of ${count} ${metric.unit}`,
    );
  } else if (values.length) {
    text.push(`${summaries[metric.summary].name} of ${count}`);
  }
  if (unknown) text.push(`${unknown.toLocaleString("en-US")} unknown`);
  return text.join(", ");
}

function alsoShown(points, metric) {
  return (metric.alsoShow ?? []).map((summary) => {
    const other = { ...metric, summary };
    return `${summaries[summary].name} ${formatValue(summarize(points, other), other)}`;
  });
}

// Charts
let clearSelected = () => {};

const charts = new Map();
const sizes = new ResizeObserver((entries) => {
  for (const { target } of entries) charts.get(target)?.();
});

function legend({ unit }) {
  return element("p", { class: "legend" }, [
    element("span", { text: unit }),
    element("span", { class: "rest", text: `not ${unit}` }),
  ]);
}

function chart(metric, series, points, from, to) {
  const value = element("strong");
  const note = element("p", { class: "note" });
  const container = element("div", { class: "chart" });
  const stash = element("button", { type: "button", class: "stash" });
  const name = [metric.title, series].filter(Boolean).join(", ");
  const figure = element("div", { class: "metric", "data-metric": metric.id }, [
    element("h3", { text: metric.title }),
    value,
    note,
    container,
    stash,
    ...(metric.summary === "share" ? [legend(metric)] : []),
  ]);

  let period;
  let selected;
  const showStash = (text) => {
    stash.textContent = text ? `Edit note: ${text}` : "Add a note";
  };
  const showSummary = () => {
    value.textContent = formatValue(summarize(points, metric), metric);
    const count = counts(points, metric) + (period ? `, by ${period}` : "");
    note.textContent = [count, ...alsoShown(points, metric)].join(" · ");
    showStash();
  };
  const clear = () => {
    figure.querySelector("[data-selected]")?.removeAttribute("data-selected");
    clearSelected = () => {};
    showSummary();
  };

  const describe = (mark, period) => {
    if (!period) {
      const [point] = mark.points;
      return [
        formatPoint(point, metric),
        point.label,
        formatDate(point.date, "time"),
      ].filter(Boolean);
    }
    const when = formatDate(
      mark.start,
      period === "day" || period === "week" ? "full" : period,
    );
    return [
      formatValue(mark.value, metric),
      period === "week" ? `Week of ${when}` : when,
      counts(mark.points, metric),
      ...alsoShown(mark.points, metric),
    ];
  };

  let width = 0;
  const draw = (focusOn) => {
    if (container.clientWidth === 0 || container.clientWidth === width) return;
    width = container.clientWidth;
    if (figure.querySelector("[data-selected]")) clear();
    period = drawChart(container, {
      points,
      from,
      to,
      metric,
      name,
      summarize: (group) => summarize(group, metric),
      describe: (mark, period) =>
        [...describe(mark, period), noteText(mark.points)].filter(Boolean),
      hasNote,
      focusOn,
      onSelect(node, mark, period) {
        clearSelected();
        clearSelected = clear;
        node.setAttribute("data-selected", "");
        selected = mark.points;
        showStash(noteText(selected));
        const [first, ...rest] = describe(mark, period);
        value.textContent = first;
        const [point] = mark.points;
        const hasLink = mark.points.length === 1 && point.url;
        if (period)
          note.replaceChildren(
            rest.join(" · "),
            ...(hasLink ? [" · ", pointLink(point)] : []),
          );
        else
          note.replaceChildren(
            pointLink(point),
            point.label || point.url ? " · " : "",
            rest.at(-1),
          );
      },
    });
    if (!figure.querySelector("[data-selected]")) showSummary();
  };

  const selectCurrent = () => {
    if (!figure.querySelector("[data-selected]"))
      container
        .querySelector('.mark[tabindex="0"]')
        .dispatchEvent(new FocusEvent("focus"));
  };
  for (const type of ["pointerenter", "focus"])
    stash.addEventListener(type, selectCurrent);
  stash.addEventListener("click", () => {
    selectCurrent();
    editNote({
      name,
      metric,
      points,
      selected,
      onClose(point) {
        width = 0;
        draw(point);
      },
    });
  });

  figure.addEventListener("pointerleave", (event) => {
    if (event.pointerType === "touch") return;
    clearSelected();
    document
      .querySelector(".mark:focus-visible")
      ?.dispatchEvent(new FocusEvent("focus"));
  });
  figure.addEventListener("focusout", (event) => {
    if (
      !figure.contains(event.relatedTarget) &&
      figure.querySelector("[data-selected]")
    )
      clear();
  });

  charts.set(container, draw);
  sizes.observe(container);
  return figure;
}

function selectNewest(card, { id }) {
  const figure = [...card.querySelectorAll(".metric")].find(
    ({ dataset }) => dataset.metric === id,
  );
  charts.get(figure.querySelector(".chart"))();
  const newest = [...figure.querySelectorAll(".mark")].at(-1);
  newest.dispatchEvent(new FocusEvent("focus"));
  figure.scrollIntoView({ block: "nearest" });
}

// Cards
function empty(text = "Nothing in this time range.") {
  return element("p", { class: "empty", text });
}

function fillTable(container, section, points, hasNames) {
  const metrics = new Map(section.metrics.map((metric) => [metric.id, metric]));
  const newest = points
    .filter(({ metric }) => metrics.has(metric))
    .toReversed();
  const row = (point) =>
    element("tr", {}, [
      element("td", { text: formatDate(point.date, "time") }),
      element("td", { text: metrics.get(point.metric).title }),
      ...(hasNames ? [element("td", { text: point.series || unnamed })] : []),
      element("td", { text: formatPoint(point, metrics.get(point.metric)) }),
      element("td", {}, [pointLink(point)]),
    ]);

  const names = hasNames ? ["Name"] : [];
  const headings = ["Date", "Metric", ...names, "Value", "Details"];
  const body = element("tbody");
  const more = element("button", { type: "button", text: "Show more" });
  const scroll = element(
    "div",
    {
      class: "scroll",
      tabindex: 0,
      role: "region",
      "aria-label": `${section.title} table`,
    },
    [
      element("table", {}, [
        element("thead", {}, [
          element(
            "tr",
            {},
            headings.map((text) => element("th", { scope: "col", text })),
          ),
        ]),
        body,
      ]),
    ],
  );

  const addRows = () => {
    const shown = body.rows.length;
    body.append(...newest.slice(shown, shown + tableRows).map(row));
    if (body.rows.length < newest.length) return;
    if (document.activeElement === more) scroll.focus();
    more.hidden = true;
  };
  more.addEventListener("click", addRows);
  addRows();
  container.replaceChildren(scroll, more);
}

// Overview
function latest(section, points) {
  const metric = section.metrics.find(({ summary }) => summary === "share");
  const point = points.findLast(
    (point) => point.metric === metric?.id && point.value !== null,
  );
  return (
    point && { isGood: point.value === 1, text: formatPoint(point, metric) }
  );
}

function square(section, name, points, pick) {
  const state = latest(section, points);
  const lines = section.metrics.flatMap((metric) => {
    const some = points.filter((point) => point.metric === metric.id);
    if (some.length === 0) return [];
    const value = formatValue(summarize(some, metric), metric);
    return [`${metric.title}: ${value}`, ...alsoShown(some, metric)];
  });
  const node = element("button", { type: "button", class: "square" }, [
    element("strong", { text: name || unnamed }),
    ...(state
      ? [
          element("span", {
            text: `${state.isGood ? "✓" : "✕"} Latest: ${state.text}`,
          }),
        ]
      : []),
    ...lines.map((text) => element("span", { text })),
  ]);
  if (state) node.classList.add(state.isGood ? "good" : "bad");
  node.addEventListener("click", () => pick(name));
  return { node, state };
}

function overview(section, bySeries, pick) {
  const squares = [...bySeries].map(([name, points]) =>
    square(section, name, points, pick),
  );
  const rank = ({ state }) => (state ? Number(state.isGood) : 2);
  squares.sort((a, b) => rank(a) - rank(b));
  return element(
    "div",
    { class: "squares" },
    squares.map(({ node }) => node),
  );
}

function updatedText({ lastSuccess, outOfDate, turnedOff }) {
  const updated = lastSuccess
    ? `Updated ${formatAge(new Date(lastSuccess))}`
    : "No complete update yet";
  if (turnedOff) return `Turned off. ${updated}`;
  return outOfDate ? `Out of date. ${updated}` : updated;
}

function byCount(points) {
  return new Map(
    [...Map.groupBy(points, ({ series }) => series)].sort(
      ([a, some], [b, others]) =>
        others.length - some.length || a.localeCompare(b),
    ),
  );
}

function card(section, pick) {
  const all = section.points;
  const content = element("div");
  const table = element("div");
  const tableToggle = element("details", {}, [
    element("summary", { text: "Show as a table" }),
    table,
  ]);
  const node = element(
    "section",
    {
      class:
        section.outOfDate && !section.turnedOff ? "card out-of-date" : "card",
    },
    [
      element("h2", { text: section.title }),
      element("p", { class: "updated", text: updatedText(section) }),
      element("p", { class: "description", text: section.description }),
      content,
      tableToggle,
    ],
  );

  let points = [];
  let isOverview = true;
  const showTable = () =>
    tableToggle.open && fillTable(table, section, points, isOverview);
  tableToggle.addEventListener("toggle", showTable);

  function metricChart(metric, name, from, to) {
    const some = points.filter((point) => point.metric === metric.id);
    if (some.length) return chart(metric, name, some, from, to);
    return element("div", { class: "metric" }, [
      element("h3", { text: metric.title }),
      empty(),
    ]);
  }

  function update({ days, name }) {
    isOverview = name === undefined;
    node.hidden = !isOverview && !all.some(({ series }) => series === name);
    const start = new Date(Date.now() - days * 86400000);
    const inRange =
      days === Infinity ? all : all.filter(({ date }) => date >= start);
    points = isOverview
      ? inRange
      : inRange.filter(({ series }) => series === name);

    tableToggle.hidden = points.length === 0;
    if (points.length === 0) {
      content.replaceChildren(all.length ? empty() : empty("No data yet."));
      return;
    }
    if (isOverview) {
      content.replaceChildren(overview(section, byCount(points), pick));
    } else {
      const from = inRange[0].date;
      const to = new Date(Math.max(Date.now(), inRange.at(-1).date));
      content.replaceChildren(
        element(
          "div",
          { class: "charts" },
          section.metrics
            .filter(({ id }) =>
              all.some(
                ({ metric, series }) => metric === id && series === name,
              ),
            )
            .map((metric) => metricChart(metric, name, from, to)),
        ),
      );
    }
    showTable();
  }
  return { node, update };
}

// Page
function start(sections) {
  const picker = byId("picker");
  const names = [...byCount(sections.flatMap(({ points }) => points)).keys()];
  const view = { days: 90, name: undefined };

  const show = () => {
    changeText.textContent = "";
    clearSelected();
    sizes.disconnect();
    charts.clear();
    for (const button of ranges)
      button.setAttribute(
        "aria-pressed",
        Number(button.dataset.days) === view.days,
      );
    for (const { update } of cards) update(view);
  };
  const cards = sections.map((section) =>
    card(section, (name) => {
      picker.value = names.indexOf(name);
      view.name = name;
      show();
      picker.focus();
    }),
  );

  picker.append(
    element("option", { value: -1, text: "Overview" }),
    ...names.map((name, index) =>
      element("option", { value: index, text: name || unnamed }),
    ),
  );
  picker.addEventListener("change", () => {
    view.name = names[picker.value];
    show();
  });
  for (const button of ranges)
    button.addEventListener("click", () => {
      view.days = Number(button.dataset.days);
      show();
    });
  byId("find-change").addEventListener("click", () => {
    const { text, section, metric, series } = findChange(sections);
    if (metric) {
      picker.value = names.indexOf(series);
      view.name = series;
      view.days = Math.max(view.days, 90);
      show();
    }
    changeText.textContent = text;
    if (metric) selectNewest(cards[sections.indexOf(section)].node, metric);
  });
  document.querySelector("main").append(...cards.map(({ node }) => node));
  show();
}

try {
  const response = await fetch("data.json", { cache: "no-cache" });
  if (!response.ok) throw new Error(`data.json returned ${response.status}`);
  const data = await response.json();

  const repo = byId("repo");
  repo.textContent = data.repo;
  repo.href = `https://github.com/${data.repo}`;
  repo.hidden = false;
  document.title = `Project metrics: ${data.repo}`;

  loadNotes(data.repo);
  if (data.sections.length > 0) {
    start(
      data.sections.map((section) => ({
        ...section,
        points: (section.points ?? []).map((point) => ({
          ...readable(point),
          noteKey: `${section.id} ${point.id}`,
        })),
      })),
    );
    byId("controls").hidden = false;
    status.hidden = true;
  } else {
    status.textContent =
      "The first seeds are still being gathered. Metrics will land here soon.";
  }
} catch (error) {
  console.error(error);
  status.textContent = "The data didn't load. Try refreshing the page.";
}
