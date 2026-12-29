import { clamp } from "./stage.js";

const furthest = 30;

const isHandheld = matchMedia("(pointer: coarse)");

const isIOS = CSS.supports("-webkit-touch-callout", "none");

const isReal = ({ beta, gamma }) => beta !== null && gamma !== null;

export function offerTilt(button, lean, signal) {
  const needsPermission =
    typeof globalThis.DeviceOrientationEvent?.requestPermission === "function";
  let level;
  let isOn = false;

  const forget = () => {
    level = undefined;
  };

  function tilt(event) {
    if (!isReal(event)) return;
    level ??= event;
    const across = event.gamma - level.gamma;
    const along = event.beta - level.beta;
    const turn = ((screen.orientation?.angle ?? 0) * Math.PI) / 180;
    const part = (degrees) => clamp(degrees / furthest, -1, 1);
    lean({
      x: part(across * Math.cos(turn) + along * Math.sin(turn)),
      y: part(along * Math.cos(turn) - across * Math.sin(turn)),
    });
  }

  async function toggle() {
    if (needsPermission && !isOn) {
      const answer = await DeviceOrientationEvent.requestPermission().catch(
        () => "denied",
      );
      if (signal.aborted) return;
      if (answer !== "granted") {
        button.hidden = true;
        return;
      }
    }
    isOn = !isOn;
    button.setAttribute("aria-pressed", isOn);
    if (isOn) addEventListener("deviceorientation", tilt, { signal });
    else removeEventListener("deviceorientation", tilt);
  }

  function find(event) {
    if (!isReal(event)) return;
    button.hidden = false;
    removeEventListener("deviceorientation", find);
  }

  if (!isHandheld.matches) return forget;
  button.addEventListener("click", toggle);
  if (isIOS && needsPermission) button.hidden = false;
  else addEventListener("deviceorientation", find, { signal });

  return forget;
}
