import { cards, rareCard, star } from "./cards.js";
import { clueFor } from "./clues.js";
import { onDrag } from "./drag.js";
import { mercuryGlobe, moonGlobe } from "./planets.js";
import { birdShapes, draw, play, reducedMotion } from "./stage.js";
import { offerTilt } from "./tilt.js";

const sway = 36;
const flickSpeed = 500;
const rareChance = 0.1;
const html = document.documentElement;

// Drawings
const badge = (className, sign, title, text) => `
    <button type="button" class="badge ${className}" aria-haspopup="dialog">
      <svg viewBox="0 0 24 22" width="32" height="29" aria-hidden="true">${sign}</svg>
      <span><strong>${title}</strong> ${text}</span>
      <svg class="lookout" viewBox="0 0 48 40" width="36" height="30" aria-hidden="true">${birdShapes}</svg>
    </button>`;

const mercury = {
  name: "Mercury",
  direction: -1,
  globe: mercuryGlobe,
  badge: badge(
    "warning",
    `<path class="sign" d="M12 2 22 20H2Z" />
        <path class="ink" d="M12 6c1 2 2 4 2 6 0 3-4 3-4 0 0-2 1-4 2-6ZM10.7 17.3a1.3 1.3 0 1 0 2.6 0 1.3 1.3 0 1 0-2.6 0" />`,
    "Mercury is in retrograde.",
    "The metrics are fine.",
  ),
};

const moon = {
  name: "The Moon",
  direction: 1,
  globe: moonGlobe,
  badge:
    html.dataset.mercury === "direct"
      ? badge(
          "ice",
          '<path class="frost" d="M12 1V21M3.3 6 20.7 16M3.3 16 20.7 6M9.5 2.5 12 5l2.5-2.5M9.5 19.5 12 17l2.5 2.5" />',
          "Mercury is not in retrograde.",
          "This one's on us.",
        )
      : "",
};

const wanderer = html.dataset.mercury === "retrograde" ? mercury : moon;

const omenDrawing = `
  <section id="omen" aria-label="${wanderer.name}">
    ${wanderer.badge}
    <button type="button" class="tilt" aria-pressed="false" hidden>Tilt to shine</button>
    <dialog id="fortune" aria-describedby="card-fortune card-clue">
      <div class="words">
        <p id="card-fortune"></p>
        <p id="card-clue"></p>
        <button type="button" class="show-me">Show me</button>
        <button type="button" class="put-back" autofocus>Put it back</button>
      </div>
    </dialog>
  </section>`;

const backdropDrawing = `
  <div id="backdrop" aria-hidden="true">
    <div class="drift ${wanderer.direction < 0 ? "backwards" : ""}">${wanderer.globe}</div>
  </div>`;

const tarotDrawing = ({ number, name, picture, isRare }) => `
  <div class="tarot" aria-hidden="true">
    <svg class="back face" viewBox="0 0 100 150">
      <rect class="edge" x="6" y="6" width="88" height="138" rx="5" />
      ${star(50, 75, 2.5)}${star(50, 35, 0.8)}${star(50, 115, 0.8)}${star(24, 75, 0.8)}${star(76, 75, 0.8)}
    </svg>
    <div class="front face">
    <svg viewBox="0 0 100 150">
      <text x="50" y="18" text-anchor="middle">${number}</text>
      ${picture}
      <rect class="edge" x="6" y="6" width="88" height="138" rx="5" />
      <text x="50" y="138" text-anchor="middle">${name}</text>
    </svg>
    ${isRare ? '<div class="foil"></div>' : ""}
    </div>
  </div>`;

let omen;
let backdrop;
let dialog;

// Lazily follow the mouse
function follow({ pointerType, clientX, clientY }) {
  if (pointerType !== "mouse" || reducedMotion.matches || !backdrop) return;
  const isInSky = clientY < omen.getBoundingClientRect().bottom;
  const x = isInSky ? (clientX / innerWidth - 0.5) * 2 * sway : 0;
  const y = isInSky ? sway / 3 : 0;
  backdrop.querySelector(".globe").style.translate = `${x}px ${y}px`;
}

document.addEventListener("pointermove", follow);

// Cards
let drawn = Math.floor(Math.random() * cards.length);
let opener;
let clue;
let isLeaving = false;
let isCardHeld = false;
let levelTilt;
let ending;

const pose = ({ x = 0, y = 0, scale = 1, flip = 0, lean = 0, turn = 0 }) =>
  `perspective(80rem) translate(${x}px, ${y}px) scale(${scale}) rotateY(${flip}deg) rotateX(${lean}deg) rotate(${turn}deg)`;
const held = ({ x, y }) => ({ x, y, flip: x / 8, turn: x / 25 });

function dealtFrom(tarot) {
  const from = opener.getBoundingClientRect();
  return {
    x: from.left + from.width / 2 - tarot.offsetLeft - tarot.offsetWidth / 2,
    y: from.top + from.height / 2 - tarot.offsetTop - tarot.offsetHeight / 2,
    scale: 0.1,
    flip: 180,
  };
}

async function glide(tarot, from, to, options) {
  dialog.classList.add("moving");
  const transform = [pose(from), pose(to)];
  if (await play(tarot, { transform }, options).finished)
    dialog.classList.remove("moving");
}

function drag(tarot, moved) {
  if (isLeaving) return;
  if (!isCardHeld)
    for (const animation of tarot.getAnimations()) animation.cancel();
  isCardHeld = true;
  dialog.classList.add("moving");
  tarot.style.transform = pose(held(moved));
}

function fade(opacity, duration) {
  play(dialog.querySelector(".words"), { opacity }, duration);
  play(dialog, { opacity }, { duration, pseudoElement: "::backdrop" });
}

async function leave(from, to, options) {
  if (isLeaving) return;
  isLeaving = true;
  const tarot = dialog.querySelector(".tarot");
  if (!reducedMotion.matches) {
    fade([1, 0], options.duration);
    await glide(tarot, from, to, options);
  }
  if (!tarot.isConnected) return;
  dialog.close();
  isLeaving = false;
}

function putBack(event) {
  event.preventDefault();
  const to = dealtFrom(dialog.querySelector(".tarot"));
  return leave({}, to, { duration: 350, easing: "ease-in" });
}

async function showClue(event) {
  event.stopPropagation();
  if (isLeaving) return;
  const { show } = clue;
  await putBack(event);
  show();
}

function dropCard(tarot, moved, velocity) {
  if (isLeaving) return;
  const speed = Math.hypot(velocity.x, velocity.y);
  tarot.style.transform = "";
  isCardHeld = false;
  if (speed < flickSpeed) {
    glide(tarot, held(moved), {}, { duration: 350, easing: "ease-out" });
    return;
  }
  const reach = (innerWidth + innerHeight) / speed;
  const to = {
    x: moved.x + velocity.x * reach,
    y: moved.y + velocity.y * reach,
    turn: velocity.x < 0 ? -540 : 540,
  };
  leave(held(moved), to, { duration: 600, easing: "ease-out" });
}

function nextCard() {
  if (Math.random() < rareChance) return rareCard;
  drawn += 1 + Math.floor(Math.random() * (cards.length - 1));
  drawn %= cards.length;
  return cards[drawn];
}

function shine(x, y) {
  const { style } = dialog.querySelector(".tarot");
  style.setProperty("--shine-x", `${x * 100}%`);
  style.setProperty("--shine-y", `${y * 100}%`);
}

function tiltCard({ x, y }) {
  if (!dialog.open || isCardHeld) return;
  shine((1 + x) / 2, (1 + y) / 2);
  const tarot = dialog.querySelector(".tarot");
  tarot.style.transform = pose({ flip: x * 25, lean: y * -25 });
}

function turnCard(event) {
  const card = nextCard();
  const tarot = draw(tarotDrawing(card));
  dialog.querySelector(".tarot")?.remove();
  dialog.prepend(tarot);
  dialog.ariaLabel = card.name;
  dialog.querySelector("#card-fortune").textContent = card.fortune;
  clue = clueFor(card.id);
  dialog.querySelector("#card-clue").textContent = clue?.text ?? "";
  dialog.querySelector(".show-me").hidden = !clue;
  opener = event.currentTarget;
  isLeaving = false;
  dialog.showModal();
  if (reducedMotion.matches) return;
  isCardHeld = false;
  levelTilt();
  onDrag(tarot, {
    move: (moved) => drag(tarot, moved),
    drop: (moved, velocity) => dropCard(tarot, moved, velocity),
  });
  fade([0, 1], 800);
  glide(
    tarot,
    dealtFrom(tarot),
    {},
    {
      duration: 800,
      easing: "cubic-bezier(0.2, 1.2, 0.4, 1)",
    },
  );
}

// Coming and going
export function showWanderer() {
  omen = draw(omenDrawing);
  dialog = omen.querySelector("#fortune");
  document.querySelector("header").after(omen);
  backdrop = draw(backdropDrawing);
  document.body.prepend(backdrop);
  omen.querySelector(".badge")?.addEventListener("click", turnCard);
  dialog.querySelector(".show-me").addEventListener("click", showClue);
  dialog.addEventListener("click", putBack);
  dialog.addEventListener("cancel", putBack);
  if (reducedMotion.matches) return;
  dialog.addEventListener("pointermove", ({ clientX, clientY }) =>
    shine(clientX / innerWidth, clientY / innerHeight),
  );
  ending = new AbortController();
  levelTilt = offerTilt(omen.querySelector(".tilt"), tiltCard, ending.signal);
}

export function hideWanderer() {
  ending?.abort();
  omen?.remove();
  backdrop?.remove();
  omen = undefined;
  backdrop = undefined;
}
