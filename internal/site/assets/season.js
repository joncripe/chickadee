const seasons = ["winter", "spring", "summer", "autumn"];
const monthsSinceDecember = (new Date().getMonth() + 1) % 12;
document.documentElement.dataset.season =
  seasons[Math.floor(monthsSinceDecember / 3)];
