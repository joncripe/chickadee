const repo = document.getElementById("repo");
const status = document.getElementById("status");

try {
  const response = await fetch("data.json", { cache: "no-cache" });
  if (!response.ok) throw new Error(`data.json returned ${response.status}`);
  const data = await response.json();

  repo.textContent = data.repo;
  repo.href = `https://github.com/${data.repo}`;
  repo.hidden = false;
  status.textContent = `Updated ${new Date(data.updatedAt).toLocaleString()}`;
} catch (error) {
  console.error(error);
  status.textContent = "The data didn't load. Try refreshing the page.";
}
