const seasons = ["winter", "spring", "summer", "autumn"];
const monthsSinceDecember = (new Date().getMonth() + 1) % 12;
const preview = new URLSearchParams(location.search).get("season");
document.documentElement.dataset.season = seasons.includes(preview)
  ? preview
  : seasons[Math.floor(monthsSinceDecember / 3)];
