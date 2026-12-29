export const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");

export const between = (low, high) => low + Math.random() * (high - low);
export const clamp = (value, low, high) => Math.max(low, Math.min(high, value));
export const distance = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);

export function draw(markup) {
  const template = document.createElement("template");
  template.innerHTML = markup.trim();
  return document.adoptNode(template.content.firstElementChild);
}

// Drawings
export const birdShapes = `
  <path class="legs" d="M22 32v7m-2 0h5M28 32v7m-2 0h5" />
  <path class="tail" d="M15 21 1 28l2 4 15-3Z" />
  <g class="body">
    <ellipse class="fluff" cx="25" cy="25" rx="13" ry="10" />
    <ellipse class="belly" cx="25" cy="25" rx="13" ry="10" />
    <path class="flank" d="M14 30c5 6 17 6 21-1-6 3-14 4-21 1Z" />
  </g>
  <path class="wing" d="M28 20c-6-5-15-1-20 9 7 3 17 2 20-3 1-2 1-4 0-6Z" />
  <g class="head">
    <circle class="cheek" cx="32" cy="13" r="9" />
    <path class="cap" d="M22.8 13C22 0 41 0 41 11.500L31 13q-4 0-7 4Z" />
    <path class="cap" d="M40.5 14.500C40 21 34 24 28 21.500q5-2 7.5-6.500Z" />
    <path class="beak" d="m40 10.5 6 2.7-6 1.800Z" />
    <circle class="glint" cx="36.5" cy="9.5" r="1.2" />
  </g>`;

// Animations
const running = new Set();

export function play(node, frames, options) {
  const animation = node.animate(frames, options);
  running.add(animation);
  if (document.hidden) animation.pause();
  const finished = animation.finished.then(
    () => true,
    () => false,
  );
  finished.then(() => running.delete(animation));
  return { animation, finished };
}

export function stopAll() {
  for (const animation of running) animation.cancel();
}

document.addEventListener("visibilitychange", () => {
  for (const animation of running) {
    if (document.hidden) animation.pause();
    else animation.play();
  }
});
