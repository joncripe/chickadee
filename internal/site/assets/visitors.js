const bird = (name, parts) => `
  <div class="bird ${name}">
    <svg viewBox="0 0 48 40" width="42" height="35">${parts}</svg>
  </div>`;

export const visitorDrawings = {
  cardinal: bird(
    "cardinal",
    `
      <path class="legs" d="M22 32v7m-2 0h5M28 32v7m-2 0h5" />
      <path class="tail" d="M16 21 0 32l3 5 16-8Z" />
      <g class="body">
        <ellipse class="belly" cx="25" cy="25" rx="13" ry="10" />
      </g>
      <path class="wing" d="M28 20c-6-5-15-1-20 9 7 3 17 2 20-3 1-2 1-4 0-6Z" />
      <g class="head">
        <path class="crest" d="M22 15C22 8 22 3 17-3 27-3 35 1 38 7L31 21Z" />
        <circle class="cheek" cx="31" cy="13" r="8.5" />
        <path class="cap" d="M35 8.500C41 8 42 12 41 17c-2 4-6 4-8 1q3-4 2-9.500Z" />
        <path class="beak" d="M37.500 9.500Q45 9 46 14.500 42 18 37.500 17Z" />
        <circle class="cap" cx="33" cy="10" r="1.4" />
      </g>`,
  ),
  "blue-jay": bird(
    "blue-jay",
    `
      <path class="legs" d="M22 32v7m-2 0h5M28 32v7m-2 0h5" />
      <path class="tail" d="M16 21 0 31l3 6 16-9Z" />
      <path class="bars" d="m5 28 3 5" />
      <g class="body">
        <ellipse class="belly" cx="25" cy="25" rx="13" ry="10" />
      </g>
      <g class="wing">
        <path d="M28 20c-6-5-15-1-20 9 7 3 17 2 20-3 1-2 1-4 0-6Z" />
        <path class="bars" d="m15 22.500 3 7M20 20l3 8" />
      </g>
      <g class="head">
        <path class="crest" d="M23 17C22 9 20 4 14 0 26-3 36 0 39.500 8L31 20Z" />
        <circle class="cheek" cx="32" cy="14" r="8" />
        <path class="crest" d="M23 17C22 5 34 2 39.500 9.500 33 8.500 28 11 26.500 19Z" />
        <path class="collar" d="M26 10q-2 9 4 12 5 1.500 9-2" />
        <path class="cap" d="m39 10.500 8 3-8 2.500Z" />
        <circle class="cap" cx="35" cy="12" r="1.4" />
      </g>`,
  ),
};
