import { formatDate, formatPoint } from "./format.js";

const byId = (id) => document.getElementById(id);
const editor = byId("note-editor");
const picker = byId("note-point");
const input = byId("note-text");
const problem = byId("note-problem");
const removeButton = byId("note-remove");

// Storage
let storageKey;
let notes = new Map();

function read() {
  try {
    return new Map(JSON.parse(localStorage.getItem(storageKey)));
  } catch {
    return new Map();
  }
}

export function loadNotes(repo) {
  storageKey = `chickadee-notes:${repo}`;
  notes = read();
}

export const hasNote = ({ noteKey }) => notes.has(noteKey);

export function noteText(points) {
  const noted = points.filter(hasNote);
  if (noted.length === 0) return "";
  const text = notes.get(noted.at(-1).noteKey);
  return noted.length > 1 ? `${text} (and ${noted.length - 1} more)` : text;
}

// Editor
let choices = [];
let draft = "";
const chosen = () => choices[picker.value];

function showNote() {
  input.value = notes.get(chosen().noteKey) ?? draft;
  removeButton.hidden = !hasNote(chosen());
  problem.hidden = true;
}

function save(text) {
  const changed = read();
  if (text) changed.set(chosen().noteKey, text);
  else changed.delete(chosen().noteKey);
  try {
    localStorage.setItem(storageKey, JSON.stringify([...changed]));
  } catch {
    problem.hidden = false;
    return;
  }
  notes = changed;
  editor.close();
}

export function editNote({ name, metric, points, selected, onClose }) {
  notes = read();
  choices = points;
  draft = "";
  byId("note-chart").textContent = name;
  picker.replaceChildren(
    ...points.map((point, index) => {
      const details = [
        formatDate(point.date, "time"),
        formatPoint(point, metric),
        point.label,
        hasNote(point) && "has a note",
      ];
      return new Option(details.filter(Boolean).join(" · "), index);
    }),
  );
  picker.value = points.indexOf(selected.findLast(hasNote) ?? selected.at(-1));
  showNote();
  editor.addEventListener("close", () => onClose(chosen()), { once: true });
  editor.showModal();
}

picker.addEventListener("change", showNote);
input.addEventListener("input", () => {
  draft = input.value;
});
editor.querySelector("form").addEventListener("submit", (event) => {
  event.preventDefault();
  save(input.value.trim());
});
removeButton.addEventListener("click", () => save(""));
byId("note-cancel").addEventListener("click", () => editor.close());
