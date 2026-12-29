const crater = (x, y, size) => {
  const flat = Math.sqrt(1 - Math.min(0.9, Math.hypot(x, y) ** 2 / 32400));
  const turn = (Math.atan2(y, x) * 180) / Math.PI;
  return `
    <g transform="translate(${200 + x} ${200 + y}) rotate(${turn}) scale(${flat} 1) rotate(${-turn})">
      <circle class="rim" r="${size}" />
      <circle class="hole" cx="${size * -0.08}" cy="${size * -0.1}" r="${size * 0.86}" />
      <circle class="floor" cx="${size * 0.12}" cy="${size * 0.16}" r="${size * 0.66}" />
    </g>`;
};

const feather = (turn, size, className) =>
  `<path class="${className}" transform="rotate(${turn}) scale(${size})" d="M0 4C-12-16-13-50-4-76 8-56 12-20 0 4Z" />`;

const wing = (x, y, side) => `
  <g transform="translate(${x} ${y}) scale(${side} 1)">
    ${[-88, -72, -56, -40, -24].map((turn, index) => feather(turn, 0.82 + index * 0.07, "feather")).join("")}
    ${[-80, -60, -40, -20].map((turn) => feather(turn, 0.5, "feather down")).join("")}
    <circle class="clasp" r="7" />
  </g>`;

const patches = (className, flow, seed, cut) => `
  <filter id="${className}" x="0" y="0" width="1" height="1">
    <feTurbulence type="fractalNoise" baseFrequency="${flow}" numOctaves="4" seed="${seed}" />
    <feColorMatrix values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  5 0 0 0 ${cut}" />
    <feComposite in="SourceGraphic" operator="in" />
  </filter>
  <circle class="${className}" cx="200" cy="200" r="172" />`;

const globe = (name, place, ground, marks, wings = "") => `
  <svg class="globe ${name}" viewBox="0 0 400 400" aria-hidden="true">
    <defs>
      <filter id="ground" x="0" y="0" width="1" height="1">
        ${ground}
        <feComposite in2="SourceGraphic" operator="in" />
      </filter>
      <radialGradient id="glow">
        <stop class="lit" offset="0.86" />
        <stop class="lit unlit" offset="1" />
      </radialGradient>
      <clipPath id="round"><circle cx="200" cy="200" r="172" /></clipPath>
    </defs>
    <g transform="${place}">
    <circle cx="200" cy="200" r="200" fill="url(#glow)" />
    <circle class="ball" cx="200" cy="200" r="172" />
    <g clip-path="url(#round)">${marks}</g>
    </g>
    ${wings}
  </svg>`;

// Amber and red, with wings
export const mercuryGlobe = globe(
  "amber",
  "translate(200 215) scale(0.96) translate(-200 -200)",
  `<feTurbulence type="fractalNoise" baseFrequency="0.01 0.03" numOctaves="6" seed="8" />
        <feDiffuseLighting class="lamp" surfaceScale="9">
          <feDistantLight azimuth="235" elevation="52" />
        </feDiffuseLighting>`,
  `${patches("ember", "0.004 0.022", 14, -2)}
    ${crater(-96, -62, 17)}${crater(84, -78, 13)}${crater(20, -52, 9)}${crater(128, -26, 12)}${crater(-30, 20, 22)}`,
  `${wing(108, 92, 1)}${wing(292, 92, -1)}`,
);

// Pale, smooth and patched with dark seas
export const moonGlobe = globe(
  "pale",
  "",
  `<feTurbulence type="fractalNoise" baseFrequency="0.03" numOctaves="5" seed="3" />
        <feDiffuseLighting class="lamp" surfaceScale="3">
          <feDistantLight azimuth="235" elevation="62" />
        </feDiffuseLighting>`,
  `${patches("sea", "0.009 0.012", 21, -2.5)}
    ${crater(66, -96, 13)}${crater(-30, -128, 8)}${crater(-104, -62, 10)}${crater(106, -28, 9)}${crater(14, -60, 6)}`,
);
