import { formatDate } from "./format.js";

const visitTime = 7 * 86400000;
const birds = ["cardinal", "blue-jay"];

// 100, 500, 1,000, 5,000
function* milestones(points) {
  let count = 100;
  for (let index = 0; count <= points.length; index++) {
    const isEven = index % 2 === 0;
    yield { count, bird: birds[index % 2], date: points[count - 1].date };
    count *= isEven ? 5 : 2;
  }
}

function recentVisit(sections, now) {
  return sections
    .flatMap((section) =>
      [...milestones(section.points)].map(({ count, bird, date }) => ({
        section,
        bird,
        count,
        date,
        reason: `${section.title} has its ${count.toLocaleString("en-US")}th point, dated ${formatDate(date, "full")}. It has other repos to see.`,
      })),
    )
    .filter(({ date }) => date <= now && now - date < visitTime)
    .sort((a, b) => b.date - a.date || b.count - a.count)[0];
}

export function findVisit(sections, preview, now = Date.now()) {
  if (!birds.includes(preview)) return recentVisit(sections, now);
  return {
    section: sections[0],
    bird: preview,
    reason: "you asked. It usually waits for a milestone.",
  };
}
