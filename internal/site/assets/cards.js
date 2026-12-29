import { birdShapes } from "./stage.js";

const at = (x, y, scale, shapes, turn = 0) =>
  `<g transform="translate(${x} ${y}) rotate(${turn}) scale(${scale})">${shapes}</g>`;

// Shapes
const bird = (x, y, scale = 1.2, extra = "") =>
  at(x, y, scale, birdShapes + extra);
const seed = (x, y) =>
  `<path class="wood" d="M${x} ${y}c2 3 4 6 4 8.5 0 4.5-8 4.5-8 0 0-2.5 2-5.5 4-8.5Z" />`;
export const star = (x, y, scale) =>
  at(
    x,
    y,
    scale,
    '<path class="gold" d="M0-10 2.5-2.5 10 0 2.5 2.5 0 10-2.5 2.5-10 0-2.5-2.5Z" />',
  );
const flake = (x, y, scale = 1) =>
  at(
    x,
    y,
    scale,
    '<path class="line" d="M0-5V5M-4.3-2.5 4.3 2.5M-4.3 2.5 4.3-2.5" />',
  );
const flower = (x, y, scale = 1) =>
  at(
    x,
    y,
    scale,
    `${[0, 72, 144, 216, 288]
      .map((turn) => at(0, 0, 1, '<circle class="rest" cy="-4" r="3" />', turn))
      .join("")}<circle class="gold" r="2.5" />`,
  );
const leaf = (x, y, turn, className = "piece") =>
  at(
    x,
    y,
    0.8,
    `<path class="${className}" d="M0 0C3-7 11-8 16-4 12 2 5 4 0 0Z" />`,
    turn,
  );
const drops = (...spots) =>
  `<path class="line" d="${spots.map(([x, y]) => `M${x} ${y}l-2 6`).join("")}" />`;
const sun = (x, y) => `
  <circle class="gold" cx="${x}" cy="${y}" r="8" />
  ${at(x, y, 1, '<path class="ray" d="M0-12v-4M0 12v4M12 0h4M-12 0h-4M8.5-8.5l3-3M8.5 8.5l3 3M-8.5 8.5l-3 3M-8.5-8.5l-3-3" />')}`;
const cloud = (x, y) =>
  at(
    x,
    y,
    1,
    '<path class="cloud" d="M4 14q-8-2-3-9 3-3 6-1 3-9 12-6 6 2 6 7 8 0 6 6-1 3-5 3Z" />',
  );
const hill = '<path class="hill" d="M6 117Q46 105 94 117v7H6Z" />';
const table =
  '<path class="wood" d="M12 96h76v7H12ZM19 103h5v20h-5ZM76 103h5v20h-5Z" />';
const branch =
  '<path class="wood" d="M6 111Q32 107 62 113l-3 7Q32 114 6 120Z" />';
const bundle = `
  <path class="line thick" d="M28 80 74 36" />
  <path class="gold" d="M70 40C57 43 55 58 63 62q8 3 15 0C87 57 83 43 70 40ZM70 40Q59 38 59 29q8 1 11 11 3-10 12-9 0 8-12 9Z" />
  <path class="smile" d="M66 40.5h8M67 45q-4 6-3 12M73 45q5 5 4 12" />`;
const magic = `
  <path class="line thick" d="M50 32c-5-7-14-7-14 0s9 7 14 0 14-7 14 0-9 7-14 0Z" />
  ${bird(12, 48)}
  <path class="line thick" d="M20 76 15 46" />
  ${star(15, 42, 0.7)}`;
const lantern = `
  <path class="line thick" d="M80 50v64M80 52H70v6" />
  <path class="line" d="M64 58h12v15H64Z" />
  ${star(70, 65.5, 0.6)}`;
const house = (extra = "") => `
  <path class="wood" d="M46 88h8v36h-8Z" />
  ${at(
    50,
    88,
    1,
    `<path class="house" d="M-20-30 0-46l20 16V2h-40Z" />
     <path class="line thick" d="M-25-26 0-47l25 21" />
     <circle class="ink" cy="-19" r="8" />${extra}`,
    8,
  )}`;
const bolt = '<path class="gold" d="M88 26 72 46h8l-7 14 19-20h-9l9-14Z" />';
const feeder = `
  <path class="line thick" d="M80 118V32H66v8" />
  <path class="line" d="M56 56h20v28H56Z" />
  <path class="wood" d="M50 57 66 40l16 17ZM50 84h32v5H50Z" />`;
const reaper = `
  <path class="line thick" d="M15 116V56" />
  <path class="gold" d="M12 58Q26 36 50 52 32 48 17 62Z" />
  ${bird(10, 69, 1.1)}`;

// Decks
const names = {
  fool: ["0", "The Fool"],
  magician: ["I", "The Magician"],
  hermit: ["IX", "The Hermit"],
  death: ["XIII", "Death"],
  tower: ["XVI", "The Tower"],
  star: ["XVII", "The Star"],
};

const decks = {
  winter: {
    fool: [
      "The ice will hold. You weigh less than a letter.",
      `${flake(20, 34)}${flake(40, 28, 0.7)}${flake(82, 78)}${flake(76, 98, 0.7)}
       ${branch}<path class="snowy" d="M6 109Q32 104 63 111q-3 5-8 2-5 4-11 0-6 4-13 0-7 4-13 0-5 4-12 1Z" />
       ${bundle}${bird(20, 63)}`,
    ],
    magician: [
      "You will make a snowball disappear. Stay near the heater.",
      `${magic}${table}
       <path class="line" d="M64 92a10 10 0 1 1 14 0Z" />
       <path class="wood" d="M61 91h20v5H61Z" />
       <path class="leaf" d="M71 78l5 11H66Z" />
       ${flake(66, 81, 0.3)}${flake(77, 82, 0.3)}`,
    ],
    hermit: [
      "You will be snowed in with forty seeds. Tell no one.",
      `${star(18, 34, 0.5)}${flake(34, 40, 0.7)}${flake(88, 36, 0.7)}
       <path class="snowy" d="M8 122C8 30 92 30 92 122Z" />
       <path class="hill" d="M22 122C22 56 78 56 78 122Z" />
       ${bird(24, 78, 0.95, "")}
       ${seed(70, 98)}${seed(66, 108)}${seed(74, 108)}`,
    ],
    death: [
      "The feeder is empty. The seeds are inside. So are you.",
      `${hill}${feeder}
       <path class="snowy" d="M48 57 66 38l18 19q-4 3-7-1-4 4-8 0-5 4-9 0-6 4-12 1Z" />
       ${flake(34, 32, 0.7)}${flake(90, 100, 0.6)}${flake(52, 104, 0.6)}${reaper}`,
    ],
    tower: [
      "The roof will hold the snow. The squirrel will not hold the roof.",
      `${flake(80, 34)}${flake(88, 56, 0.7)}${flake(14, 84, 0.8)}${flake(84, 92)}
       ${house(`<path class="snowy" d="M-28-25 0-50l28 25q-4 4-7 0-3 4-7-1L0-38l-14 12q-4 5-7 1-3 4-7 0Z" />
         <path class="snowy" d="M-19-22h4l-2 9ZM12-22h4l-2 11Z" />`)}
       ${bird(6, 21, 0.8)}`,
    ],
    star: [
      "Follow the brightest star. It is directly above the feeder.",
      `${flake(18, 40, 0.8)}${flake(38, 58, 0.6)}${flake(86, 82, 0.6)}
       <path class="wood" d="M64 106h8v12h-8Z" />
       <path class="leaf" d="M68 44 80 66h-6l10 18h-7l11 22H48l11-22h-7l10-18h-6Z" />
       ${star(68, 40, 1.2)}${hill}${bird(8, 77, 1)}`,
    ],
  },
  spring: {
    fool: [
      "You will leave the nest today. You will be back for lunch.",
      `${branch}${bundle}${bird(20, 65)}
       ${flower(14, 110)}${flower(30, 116, 0.8)}${leaf(8, 104, -60, "leaf")}
       ${flower(20, 36, 0.8)}${flower(84, 88, 0.6)}`,
    ],
    magician: [
      "You will pull a flower from a hat. The worm would like it back.",
      `${magic}${table}
       <path class="leaf" d="M71 80q-9-2-9-9 9 0 9 9 0-9 9-9 0 7-9 9Z" />
       ${flower(71, 69, 1)}
       <path class="ink" d="M62 78h18v14h5v4H57v-4h5Z" />
       <path class="rest" d="M62 87h18v3H62Z" />`,
    ],
    hermit: [
      "You will wait out the rain. The rain has nowhere to be.",
      `${cloud(14, 32)}${cloud(56, 30)}
       ${drops([16, 52], [90, 54], [10, 70], [91, 74], [12, 90], [90, 94])}
       ${hill}<path class="line thick" d="M62 60v44q0 6-6 5" />
       <path class="rest" d="M22 74Q30 48 60 48t38 26q-6-5-12 0-7-5-13 0-7-5-13 0-7-5-13 0-7-5-13 0-6-5-12 0Z" transform="translate(-6 0)" />
       ${bird(12, 72, 1.05)}`,
    ],
    death: [
      "The feeder is empty. Something is growing in it. Good.",
      `${hill}${feeder}
       <path class="leaf" d="M65 84V70h2v14ZM66 80q-7 0-7-6 7 0 7 6 0-6 7-6 0 6-7 6Z" />
       ${flower(66, 67, 0.9)}${flower(38, 112, 0.6)}${flower(90, 112, 0.7)}${reaper}`,
    ],
    tower: [
      "The storm will pass. The nest will need new carpet.",
      `${house()}${bolt}${cloud(58, 26)}${bird(8, 25, 0.8)}
       ${drops([16, 76], [24, 92], [82, 72], [88, 88], [78, 100], [14, 106])}`,
    ],
    star: [
      "Make a wish. Something green will come up. It may be lettuce.",
      `${star(50, 44, 1.8)}${star(20, 34, 0.5)}${star(80, 34, 0.5)}
       ${hill}${bird(14, 70, 1.1)}
       <path class="leaf" d="M77 114V96h2v18ZM87 116v-12h2v12Z" />
       ${flower(78, 93, 1.1)}${flower(88, 102, 0.8)}${flower(10, 113, 0.7)}`,
    ],
  },
  summer: {
    fool: [
      "You will fly toward the sun. Please stop at the tree.",
      `${sun(24, 40)}${branch}${leaf(10, 110, -40)}${leaf(24, 116, 40, "accent")}
       ${bundle}${bird(20, 65)}`,
    ],
    magician: [
      "You will turn lemons into lemonade, and lemonade into a nap.",
      `${magic}${table}
       <path class="gold" d="M66 82h14l-2 13H68Z" />
       <path class="line" d="M65 76h16l-3 20H68ZM75 76l4-10" />
       <circle class="gold" cx="59" cy="91" r="4.5" />`,
    ],
    hermit: [
      "You will seek quiet. Forty fireflies will come too.",
      `${hill}${bird(14, 69)}${lantern}
       ${[
         [18, 36],
         [32, 48],
         [46, 32],
         [58, 44],
         [22, 62],
         [90, 38],
         [88, 84],
         [12, 96],
       ]
         .map(([x, y]) => `<circle class="gold" cx="${x}" cy="${y}" r="1.8" />`)
         .join("")}`,
    ],
    death: [
      "The feeder is empty. The birdbath is lukewarm. Act now.",
      `${sun(32, 34)}${hill}${feeder}${leaf(86, 114, -50)}${reaper}`,
    ],
    tower: [
      "The sandcastle will fall. The tide sends its regards.",
      `${sun(77, 36)}
       <path class="wave" d="M6 110q7-6 14 0t15 0 15 0 15 0 15 0 14 0v14H6Z" />
       <path class="sand" d="M22 112V74h6v5h6v-5h6v5h4V58h5v5h5v-5h5v5h5v-5h5v21h4v-5h6v5h6v-5h4v38Z" />
       <path class="ink" d="M48 112V98q6-10 13 0v14ZM52 70h5v8h-5ZM29 88h5v7h-5ZM76 88h5v7h-5Z" />
       ${bird(22, 26, 0.8)}<path class="line" d="M66 58V44" /><path class="rest" d="M66 43l-10 4 10 4Z" />`,
    ],
    star: [
      "The sunflower follows the sun. You follow the sunflower.",
      `<path class="leaf" d="M69 60h3v58h-3ZM70 100q-14 0-14-12 14 0 14 12ZM71 92q14 0 14-12-14 0-14 12Z" />
       ${[0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330]
         .map((turn) =>
           at(
             70,
             52,
             1,
             '<path class="gold" d="M0-9q-5-7 0-13 5 6 0 13Z" />',
             turn,
           ),
         )
         .join("")}
       <circle class="ink" cx="70" cy="52" r="10" />
       ${star(20, 36, 0.6)}${star(36, 48, 0.4)}${hill}${bird(10, 73, 1.05)}`,
    ],
  },
  autumn: {
    fool: [
      "You will jump in the leaves. There may be a rake.",
      `${branch}${bundle}${bird(20, 65)}
       ${leaf(12, 40, 20)}${leaf(30, 32, -40, "accent")}${leaf(80, 82, 60)}${leaf(70, 98, -20, "accent")}
       ${leaf(64, 122, 0)}${leaf(74, 123, -30, "accent")}${leaf(80, 124, 10)}`,
    ],
    magician: [
      "The seed is under one of three cups. You have already forgotten which.",
      `${magic}${table}
       <path class="gold" d="M56 96l2-10h6l2 10ZM68 96l2-10h6l2 10ZM74 84l2-10h6l2 10Z" transform="translate(-1 0)" />
       ${at(84, 86, 0.8, '<path class="wood" d="M0 0c2 3 4 6 4 8.5 0 4.5-8 4.5-8 0 0-2.5 2-5.5 4-8.5Z" />')}`,
    ],
    hermit: [
      "You will remember where you hid one seed. Not the good one.",
      `${star(20, 36, 0.5)}${star(44, 30, 0.4)}${star(62, 42, 0.5)}
       <path class="hill" d="M6 118Q42 94 94 114v10H6Z" />
       ${bird(9, 69, 1.05)}
       <path class="line thick" d="M85 46v68M85 48H75v6" />
       <path class="piece" d="M75 57C68 54 62 58 62 65s6 11 13 9c7 2 13-2 13-9s-6-11-13-8Z" />
       <path class="wood" d="M73 53h4v5h-4Z" />
       <path class="gold" d="M67 64l3-4 3 4ZM77 64l3-4 3 4ZM67 67h16q-2 4-8 4t-8-4Z" />`,
    ],
    death: [
      "The feeder is empty. This card means change. Please change it.",
      `${hill}${feeder}${leaf(32, 34, 10)}${leaf(86, 100, 70, "accent")}
       ${leaf(48, 116, -10)}${leaf(58, 118, 10, "accent")}${reaper}`,
    ],
    tower: [
      "The pumpkins will stand. The squirrel will not.",
      `${bolt}
       ${[
         [50, 109, 1.5],
         [48, 86, 1.15],
         [52, 68, 0.85],
       ]
         .map(([x, y, scale]) =>
           at(
             x,
             y,
             scale,
             '<path class="piece" d="M0-9C-8-13-20-9-20 0S-8 12 0 10C8 12 20 9 20 0S8-13 0-9Z" /><path class="rib" d="M0-9V10M-7-8q-7 8 0 17M7-8q7 8 0 17" /><path class="wood" d="M-2-13h4v5h-4Z" />',
           ),
         )
         .join("")}
       ${bird(31, 28, 0.8)}${leaf(12, 118, 0, "accent")}${leaf(16, 60, 40)}`,
    ],
    star: [
      "Your wish will come true. It was more seeds, right?",
      `${star(50, 44, 1.8)}${star(20, 34, 0.5)}${star(80, 34, 0.5)}
       ${leaf(12, 62, 30)}${leaf(80, 66, -40, "accent")}
       ${hill}${bird(12, 70, 1.1)}
       ${seed(67, 105)}${seed(77, 105)}${seed(87, 105)}${seed(72, 95)}${seed(82, 95)}${seed(77, 85)}`,
    ],
  },
};

const deck = Object.entries(decks[document.documentElement.dataset.season]).map(
  ([id, [fortune, picture]]) => {
    const [number, name] = names[id];
    return { id, number, name, fortune, picture, isRare: id === "death" };
  },
);
export const cards = deck.filter(({ isRare }) => !isRare);
export const rareCard = deck.find(({ isRare }) => isRare);
