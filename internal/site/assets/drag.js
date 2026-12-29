const slack = 6;
const memory = 80;

export function onDrag(node, { move, drop }) {
  let start;
  let trail;
  let isDragging = false;

  const spot = ({ clientX, clientY }) => ({
    x: clientX,
    y: clientY,
    time: performance.now(),
  });
  const from = ({ x, y }) => ({ x: x - start.x, y: y - start.y });
  const speed = () => {
    const recent = trail.filter(
      ({ time }) => performance.now() - time < memory,
    );
    if (recent.length < 2) return { x: 0, y: 0 };
    const [first, last] = [recent[0], recent.at(-1)];
    const seconds = Math.max(last.time - first.time, 8) / 1000;
    return {
      x: (last.x - first.x) / seconds,
      y: (last.y - first.y) / seconds,
    };
  };

  node.addEventListener("pointerdown", (event) => {
    if (event.button !== 0 || !event.isPrimary) return;
    start = spot(event);
    trail = [start];
    isDragging = false;
    node.setPointerCapture(event.pointerId);
  });
  node.addEventListener("pointermove", (event) => {
    if (!start || !event.isPrimary) return;
    const now = spot(event);
    const moved = from(now);
    trail.push(now);
    isDragging ||= Math.hypot(moved.x, moved.y) > slack;
    if (isDragging) move(moved, now);
  });
  const end = (event) => {
    if (!start || !event.isPrimary) return;
    const moved = from(trail.at(-1));
    const velocity = event.type === "pointerup" ? speed() : { x: 0, y: 0 };
    start = undefined;
    if (isDragging) drop(moved, velocity);
  };
  node.addEventListener("pointerup", end);
  node.addEventListener("pointercancel", end);
  node.addEventListener(
    "click",
    (event) => {
      if (isDragging) event.stopImmediatePropagation();
      isDragging = false;
    },
    { capture: true },
  );
}
