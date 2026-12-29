const today = new Date();
const preview = new URLSearchParams(location.search);
const page = document.documentElement;

const seasons = ["winter", "spring", "summer", "autumn"];
const monthsSinceDecember = (today.getMonth() + 1) % 12;
page.dataset.season = seasons.includes(preview.get("season"))
  ? preview.get("season")
  : seasons[Math.floor(monthsSinceDecember / 3)];

// See https://bonniesorsby.com/retrograde-dates/
const retrogrades = [
  ["2027-02-09", "2027-03-03"],
  ["2027-06-10", "2027-07-04"],
  ["2027-10-07", "2027-10-28"],
  ["2028-01-24", "2028-02-14"],
  ["2028-05-21", "2028-06-14"],
  ["2028-09-19", "2028-10-11"],
  ["2029-01-07", "2029-01-27"],
  ["2029-05-01", "2029-05-25"],
  ["2029-09-02", "2029-09-24"],
  ["2029-12-22", "2030-01-11"],
  ["2030-04-12", "2030-05-06"],
  ["2030-08-15", "2030-09-08"],
  ["2030-12-05", "2030-12-25"],
  ["2031-03-25", "2031-04-18"],
  ["2031-07-29", "2031-08-22"],
  ["2031-11-19", "2031-12-09"],
  ["2032-03-07", "2032-03-30"],
  ["2032-07-09", "2032-08-03"],
  ["2032-11-02", "2032-11-22"],
];
const next = retrogrades.find(
  ([, last]) => today <= new Date(`${last}T23:59:59.999`),
);
if (["retrograde", "direct"].includes(preview.get("mercury")))
  page.dataset.mercury = preview.get("mercury");
else if (next)
  page.dataset.mercury =
    today >= new Date(`${next[0]}T00:00`) ? "retrograde" : "direct";
