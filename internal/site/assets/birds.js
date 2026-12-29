import { visitorDrawings } from "./visitors.js";

const storageKey = "chickadee-birds";
const size = { width: 42, height: 35 };
const maxSeeds = 5;
const maxExtraDees = 5;
const nearby = 280;
const hopLimit = 160;
const hopHeight = 8;

const html = document.documentElement;
const main = document.querySelector("main");
const feedButton = document.getElementById("feed-birds");
const birdSwitch = document.getElementById("birds-on");
const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");

const between = (low, high) => low + Math.random() * (high - low);
const clamp = (value, low, high) => Math.max(low, Math.min(high, value));
const distance = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);

function draw(markup) {
  const template = document.createElement("template");
  template.innerHTML = markup.trim();
  return document.adoptNode(template.content.firstElementChild);
}

// Drawings
const birdDrawing = `
  <div class="bird">
    <svg viewBox="0 0 48 40" width="${size.width}" height="${size.height}">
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
      </g>
    </svg>
  </div>`;

const seedDrawing = `
  <svg class="seed" viewBox="0 0 8 12" width="8" height="12">
    <path d="M4 0c2 3 4 6 4 8.500C8 13 0 13 0 8.5 0 6 2 3 4 0Z" />
    <path class="stripe" d="M4 4v5" />
  </svg>`;

const speechDrawing = `
  <div class="speech">
    <svg class="ring" viewBox="0 0 56 56" width="56" height="56">
      <circle cx="28" cy="28" r="24" />
      <circle class="part" cx="28" cy="28" r="24" pathLength="100" transform="rotate(-90 28 28)" />
      <text x="28" y="32" text-anchor="middle"></text>
    </svg>
    <div>
      <div class="song"></div>
      <strong class="headline"></strong>
      <div class="compare"></div>
    </div>
  </div>`;
const barDrawing =
  '<div class="amount"><span></span><span class="track"><i></i></span><span></span></div>';

const leaf = (className) =>
  `<path class="${className}" d="M0 0C3-7 11-8 16-4 12 2 5 4 0 0Z" />`;
const petal = `<path class="piece" d="M0 0C-5-3-4-8 0-7 4-8 5-3 0 0Z" />`;
const blossom = `${[0, 72, 144, 216, 288]
  .map((turn) => `<g transform="rotate(${turn})">${petal}</g>`)
  .join("")}<circle class="accent" r="1.8" />`;

const place = (shapes) =>
  shapes
    .map(
      ([shape, x, y, turn]) =>
        `<g transform="translate(${x} ${y}) rotate(${turn})">${shape}</g>`,
    )
    .join("");
const branch = (shapes) => `
  <svg class="branch" viewBox="0 0 130 34" width="130" height="34">
    <path class="twig" d="M130 21Q88 12 62 18T8 17M94 16l-12-8M52 19l-9 7" />
    ${place(shapes)}
  </svg>`;

const leaves = [
  [leaf("piece"), 10, 17, 200],
  [leaf("accent"), 28, 19, -30],
  [leaf("piece"), 43, 26, 170],
  [leaf("piece"), 62, 18, -40],
  [leaf("accent"), 82, 8, 185],
  [leaf("accent"), 96, 16, 35],
  [leaf("piece"), 108, 17, -35],
];

const drop = (shape) =>
  `<svg class="drop" viewBox="-10 -10 20 20" width="20" height="20">${shape}</svg>`;

const scenes = {
  winter: {
    drops: 32,
    drop: drop('<circle class="piece" r="3" />'),
    card: `
      <svg class="snow" width="100%" height="17">
        <defs>
          <pattern id="snow-0" width="120" height="17" patternUnits="userSpaceOnUse">
            <path class="piece" d="M0 4Q15 1 30 4T60 4 90 4 120 4V9q-8 7-18 1-7 3-14 0-10 9-22 0-8 4-18 1-9 6-20-1-14 5-28-1Z" />
            <path class="edge" d="M120 9q-8 7-18 1-7 3-14 0-10 9-22 0-8 4-18 1-9 6-20-1-14 5-28-1" />
          </pattern>
        </defs>
        <rect width="100%" height="17" fill="url(#snow-0)" />
      </svg>`,
  },
  spring: {
    drops: 18,
    drop: drop(petal),
    card: branch([
      [leaf("leaf"), 24, 18, 20],
      [leaf("leaf"), 72, 16, 200],
      [blossom, 10, 17, 10],
      [blossom, 43, 25, 40],
      [blossom, 58, 17, 0],
      [blossom, 82, 9, 25],
      [blossom, 106, 17, 50],
    ]),
  },
  summer: { drops: 0, card: branch(leaves) },
  autumn: {
    drops: 12,
    drop: drop(leaf("piece")),
    card: branch(leaves.filter((_, index) => index % 3 !== 2)),
  },
};
const scene = scenes[html.dataset.season];

// Animations
const running = new Set();

function play(node, frames, options) {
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

const wait = (node, duration) => play(node, null, duration).finished;

document.addEventListener("visibilitychange", () => {
  for (const animation of running) {
    if (document.hidden) animation.pause();
    else animation.play();
  }
});

// Scenery
let sky;
let layer;

function addSky() {
  sky = draw('<div id="sky" aria-hidden="true"></div>');
  for (let index = 0; index < scene.drops; index++) {
    const node = draw(scene.drop);
    const scale = between(0.7, 1.3);
    const turn = between(0, 360);
    node.style.left = `${between(0, 100)}%`;
    sky.append(node);
    if (reducedMotion.matches) {
      node.style.top = `${between(0, 100)}%`;
      node.style.transform = `rotate(${turn}deg) scale(${scale})`;
      continue;
    }
    const duration = between(14000, 26000);
    const at = (y, x, spin) =>
      `translate(${x}px, ${y}vh) rotate(${turn + spin}deg) scale(${scale})`;
    play(
      node,
      {
        transform: [
          at(-5, 0, 0),
          at(30, between(-40, 40), 120),
          at(65, between(-40, 40), 200),
          at(105, between(-40, 40), 360),
        ],
      },
      { duration, delay: -between(0, duration), iterations: Infinity },
    );
  }
  document.body.append(sky);
}

let decorated = 0;
function decorate(card) {
  if (card.querySelector(".decoration")) return;
  const node = draw('<div class="decoration" aria-hidden="true"></div>');
  node.append(draw(scene.card.replaceAll("snow-0", `snow-${++decorated}`)));
  card.append(node);
}

// Birds
let birds = [];
let seeds = [];
let guide;

function put(bird, { x, y }) {
  bird.x = x;
  bird.y = y;
  bird.node.style.transform = `translate(${x - size.width / 2}px, ${y - size.height}px)`;
}

function look(bird, target, turn = 0) {
  if (Math.abs(target.x - bird.x) > 2)
    bird.svg.style.scale = target.x < bird.x ? "-1 1" : "1 1";
  bird.head.style.rotate = `${turn}deg`;
}

function stopMoving(bird) {
  if (!bird.move) return;
  const { m41, m42 } = new DOMMatrix(getComputedStyle(bird.node).transform);
  for (const animation of bird.move) animation.cancel();
  bird.move = undefined;
  put(bird, { x: m41 + size.width / 2, y: m42 + size.height });
}

const isLevel = (a, b) => Math.abs(a.y - b.y) <= hopHeight + 1;

async function go(bird, target) {
  const from = { x: bird.x, y: bird.y };
  const length = distance(from, target);
  look(bird, target);
  put(bird, target);
  if (reducedMotion.matches || length < 1) return;

  const isHop = length <= hopLimit || isLevel(from, target);
  const hops = isHop ? Math.ceil(length / 40) : 1;
  const height = isHop ? hopHeight : Math.min(110, length * 0.3);
  const duration = isHop
    ? Math.min(900, hops * 170)
    : clamp(length * 1.6, 500, 1600);
  const steps = hops * 10;
  const transform = Array.from({ length: steps + 1 }, (_, index) => {
    const part = index / steps;
    const lift = height * Math.abs(Math.sin(Math.PI * part * hops));
    const x = from.x + (target.x - from.x) * part - size.width / 2;
    const y = from.y + (target.y - from.y) * part - size.height - lift;
    return `translate(${x}px, ${Math.max(0, y)}px)`;
  });
  const travel = play(bird.node, { transform }, duration);
  bird.move = [travel.animation];
  if (!isHop)
    bird.move.push(
      play(
        bird.wing,
        { rotate: ["0deg", "75deg", "0deg"] },
        { duration: 150, iterations: Math.ceil(duration / 150) },
      ).animation,
    );
  if (await travel.finished) bird.move = undefined;
}

async function peck(bird, seed) {
  look(bird, seed);
  if (reducedMotion.matches) return wait(bird.node, 600);
  const down = bird.svg.style.scale.startsWith("-") ? "-32deg" : "32deg";
  const { animation, finished } = play(
    bird.svg,
    { rotate: ["0deg", down, "0deg"] },
    { duration: 280, iterations: 3 },
  );
  bird.move = [animation];
  if (await finished) bird.move = undefined;
}

function besideSeed(bird, seed) {
  const reach = 20;
  const isFree = (x) =>
    x > size.width / 2 && x < layer.clientWidth - size.width / 2;
  const [near, far] =
    bird.x < seed.x
      ? [seed.x - reach, seed.x + reach]
      : [seed.x + reach, seed.x - reach];
  return { x: isFree(near) ? near : far, y: Math.max(size.height, seed.y + 6) };
}

function belowPoint(hit) {
  const box = hit.getBoundingClientRect();
  return {
    x: box.left + box.width / 2 + scrollX,
    y: box.bottom + scrollY + size.height + hopHeight,
  };
}

// Around the chart
function pathToPoint(bird) {
  if (isLevel(bird, bird.point)) return [bird.point];
  const { left, right } = main.getBoundingClientRect();
  const middle = (left + right) / 2 + scrollX;
  const side = clamp(
    (bird.x < middle ? left : right) + scrollX,
    size.width / 2,
    layer.clientWidth - size.width / 2,
  );
  return [{ x: side, y: bird.y }, { x: side, y: bird.point.y }, bird.point];
}

function removeCall(bird) {
  bird.call?.remove();
  bird.call = undefined;
}

const countLate = () =>
  main.querySelectorAll(".card.out-of-date:not([hidden])").length;

const song = (extraDees) =>
  `chick-a-dee${"-dee".repeat(Math.min(extraDees, maxExtraDees))}`;

async function call(bird) {
  removeCall(bird);
  const node = draw('<span class="call"></span>');
  node.textContent = song(countLate());
  bird.call = node;
  layer.append(node);
  const x = bird.x - size.width / 2 - 6 - node.offsetWidth;
  node.style.transform = `translate(${Math.max(0, x)}px, ${bird.y - 31}px)`;
  await wait(node, 3500);
  if (bird.call === node) removeCall(bird);
}

function explain(bird) {
  const odd = JSON.parse(bird.mark.dataset.odd);
  if (!odd) return;
  const node = draw(speechDrawing);
  const write = (selector, text) => {
    node.querySelector(selector).textContent = text;
  };
  write(".song", `${song(Math.ceil(Math.abs(odd.change) * 2))}!`);
  write(".headline", odd.headline);
  if (odd.total > 1) {
    const share = Math.max(5, (odd.count / odd.total) * 100);
    node
      .querySelector(".part")
      .setAttribute("stroke-dasharray", `${share} 100`);
    write(".ring text", `${odd.count}/${odd.total}`);
  } else node.querySelector(".ring").remove();
  for (const { name, text, size } of odd.bars) {
    const row = draw(barDrawing);
    row.children[0].textContent = name;
    row.children[1].firstChild.style.width = `${size * 100}%`;
    row.children[2].textContent = text;
    node.querySelector(".compare").append(row);
  }
  bird.call = node;
  layer.append(node);
  const half = node.offsetWidth / 2;
  const middle = clamp(bird.x, half + 4, layer.clientWidth - half - 4);
  node.style.left = `${middle - half}px`;
  node.style.top = `${bird.y + 10}px`;
  node.style.setProperty("--tail", `${bird.x - middle + half}px`);
  if (!reducedMotion.matches)
    play(
      node,
      { scale: [0.5, 1.08, 1] },
      { duration: 220, easing: "ease-out" },
    );
}

async function act(bird) {
  stopMoving(bird);
  removeCall(bird);
  const turn = ++bird.turn;
  const isStale = () => turn !== bird.turn;
  bird.isPerched = false;
  bird.isEating = false;
  bird.node.classList.remove("fluffed");

  if (bird === guide) {
    for (const stop of pathToPoint(bird)) {
      await go(bird, stop);
      if (isStale()) return;
    }
    bird.head.style.rotate = "-22deg";
    explain(bird);
    return;
  }

  const hadSeeds = seeds.some((seed) => seed.bird === bird);
  bird.isEating = hadSeeds;
  for (;;) {
    const seed = seeds.find((candidate) => candidate.bird === bird);
    if (!seed) break;
    await go(bird, besideSeed(bird, seed));
    if (isStale()) return;
    await peck(bird, seed);
    if (isStale()) return;
    seed.node.remove();
    seeds = seeds.filter((other) => other !== seed);
  }
  bird.isEating = false;

  await go(bird, bird.perch);
  if (isStale()) return;
  bird.isPerched = true;
  bird.node.classList.toggle("fluffed", bird.perch.isLate);
  if (hadSeeds && bird === birds[0]) call(bird);
}

async function idle(bird) {
  if ((await wait(bird.node, 1500)) && bird.isPerched && bird === birds[0])
    call(bird);
  while (
    !reducedMotion.matches &&
    (await wait(bird.node, between(2500, 7000)))
  ) {
    if (!bird.isPerched) continue;
    const choice = Math.random();
    if (choice < 0.2 && bird === birds[0]) call(bird);
    else if (choice < 0.6)
      play(
        bird.svg,
        { translate: ["0 0", "0 -9px", "0 0", "0 -5px", "0 0"] },
        { duration: 420, easing: "ease-out" },
      );
    else bird.head.style.rotate = `${between(-18, 18)}deg`;
  }
}

function addBird(perch, drawing = birdDrawing, from = perch) {
  const node = draw(drawing);
  const [svg, head, wing] = ["svg", ".head", ".wing"].map((selector) =>
    node.querySelector(selector),
  );
  const bird = { node, svg, head, wing, perch, turn: 0 };
  layer.append(node);
  put(bird, from);
  look(bird, { x: 0 });
  act(bird);
  return bird;
}

function perches(cards) {
  const isLate = (card) => card.classList.contains("out-of-date");
  const chosen = cards.toSorted((a, b) => isLate(b) - isLate(a)).slice(0, 2);
  return [0, 1].map((index) => {
    const card = chosen[index] ?? chosen[0];
    const box = card.getBoundingClientRect();
    const x = chosen[index] ? box.right - 50 : box.left + box.width * 0.2;
    return {
      card,
      isLate: isLate(card),
      x: x + scrollX,
      y: box.top + scrollY + 1,
    };
  });
}

// Visitors
let visitor;

function refreshVisitor() {
  const note = main.querySelector(".visit");
  if (!note) return;
  const card = note.closest(".card");
  if (visitor) visitor.node.hidden = card.hidden;
  if (card.hidden) return;

  const box = card.getBoundingClientRect();
  const perch = {
    isLate: false,
    x: box.left + box.width * 0.4 + scrollX,
    y: box.top + scrollY + 1,
  };
  if (!visitor) {
    const x = layer.clientWidth + size.width;
    const y = Math.max(size.height, perch.y - 200);
    const drawing = visitorDrawings[note.dataset.bird];
    visitor = addBird(perch, drawing, { x, y });
    idle(visitor);
  }
  if (distance(visitor.perch, perch) < 1) return;
  visitor.perch = perch;
  if (visitor.isPerched) put(visitor, perch);
  else act(visitor);
}

function showVisitNote(isOn) {
  const note = main.querySelector(".visit");
  if (note) note.hidden = !isOn;
}

function follow(hit) {
  if (!hit) {
    const bird = guide;
    guide = undefined;
    if (bird) act(bird);
    return;
  }
  const point = belowPoint(hit);
  if (!guide) {
    guide = birds.toSorted(
      (a, b) => distance(a, point) - distance(b, point),
    )[0];
    guide.point = undefined;
    const other = birds.find((bird) => bird !== guide);
    const left = seeds.filter((seed) => seed.bird === guide);
    for (const seed of left) seed.bird = other;
    if (left.length && !other.isEating) act(other);
  }
  if (guide.point && distance(guide.point, point) < 1) return;
  guide.point = point;
  guide.mark = hit.parentNode;
  act(guide);
}

function refresh() {
  if (!layer) return;
  showVisitNote(true);
  const cards = [...main.querySelectorAll(".card")];
  cards.forEach(decorate);
  const shown = cards.filter((card) => !card.hidden);
  feedButton.hidden = shown.length === 0;
  if (shown.length === 0) return;

  refreshVisitor();
  const spots = perches(shown);
  if (birds.length === 0) {
    birds = spots.map((spot) => addBird(spot));
    birds.forEach(idle);
  }
  birds.forEach((bird, index) => {
    const old = bird.perch;
    const perch = spots[index];
    bird.perch = perch;
    const isSameCard = old.card === perch.card;
    const isSamePlace = isSameCard && distance(old, perch) < 1;
    if (bird === guide || bird.isEating || isSamePlace) return;
    if (bird.isPerched && isSameCard) {
      removeCall(bird);
      put(bird, perch);
    } else act(bird);
  });
  follow(main.querySelector(".mark[data-selected] .hit"));
}

// Feeding
function feed(x, y) {
  if (birds.length === 0 || seeds.length >= maxSeeds) return;
  const node = draw(seedDrawing);
  node.style.transform = `translate(${x - 4}px, ${y - 6}px)`;
  layer.append(node);
  if (!reducedMotion.matches)
    play(
      node,
      { translate: ["0 -24px", "0 0"] },
      { duration: 220, easing: "ease-in" },
    );
  const [bird] = birds
    .filter((candidate) => candidate !== guide)
    .toSorted((a, b) => distance(a, { x, y }) - distance(b, { x, y }));
  seeds.push({ node, x, y, bird });
  if (!bird.isEating) act(bird);
}

const background = [
  "html",
  "body",
  "header",
  "#controls",
  "main",
  "footer",
].map((selector) => document.querySelector(selector));
let canFeed = false;
document.addEventListener("pointerdown", (event) => {
  canFeed =
    background.includes(event.target) && document.getSelection().isCollapsed;
});
for (const node of background)
  node.addEventListener("click", (event) => {
    if (event.target !== node || !canFeed) return;
    if (document.getSelection().isCollapsed) feed(event.pageX, event.pageY);
  });

feedButton.addEventListener("click", () => {
  const box = main.querySelector(".card:not([hidden])").getBoundingClientRect();
  const x = box.left + box.width * between(0.1, 0.7);
  feed(x + scrollX, box.top + scrollY - 6);
});

document.addEventListener("pointermove", (event) => {
  if (event.pointerType !== "mouse") return;
  const mouse = { x: event.pageX, y: event.pageY };
  for (const bird of birds) {
    if (!bird.isPerched || distance(bird, mouse) > nearby) continue;
    const rise = bird.y - size.height / 2 - mouse.y;
    const turn = Math.atan2(-rise, Math.abs(mouse.x - bird.x) + 20);
    look(bird, mouse, clamp((turn * 180) / Math.PI, -35, 25));
  }
});

// Switch
function turnOff() {
  for (const animation of running) animation.cancel();
  for (const bird of birds) bird.turn++;
  if (visitor) visitor.turn++;
  showVisitNote(false);
  sky?.remove();
  layer?.remove();
  for (const node of main.querySelectorAll(".decoration")) node.remove();
  birds = [];
  seeds = [];
  guide = undefined;
  visitor = undefined;
  layer = undefined;
  feedButton.hidden = true;
}

function turnOn() {
  addSky();
  layer = draw('<div id="birds" aria-hidden="true"></div>');
  document.body.append(layer);
  refresh();
}

function remembered() {
  try {
    return localStorage.getItem(storageKey) !== "off";
  } catch {
    return true;
  }
}

function remember(isOn) {
  try {
    localStorage.setItem(storageKey, isOn ? "on" : "off");
  } catch {}
}

birdSwitch.checked = remembered();
birdSwitch.addEventListener("change", () => {
  remember(birdSwitch.checked);
  if (birdSwitch.checked) turnOn();
  else turnOff();
});
reducedMotion.addEventListener("change", () => {
  if (!birdSwitch.checked) return;
  turnOff();
  turnOn();
});

new MutationObserver(refresh).observe(main, {
  childList: true,
  subtree: true,
  attributeFilter: ["data-selected", "hidden"],
});
const layout = new ResizeObserver(refresh);
layout.observe(main);
layout.observe(document.body);

birdSwitch.closest("[hidden]").hidden = false;
if (birdSwitch.checked) turnOn();
