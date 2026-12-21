const statusEL = document.getElementById("status");
const cursorEL = document.getElementById("cursor");
const previewEL = document.getElementById("preview");

const source = new EventSource("/events");
source.onopen = () => {
  statusEL.textContent = "connected";
};

let lastRow = 0;
let lastContent = null;
source.onmessage = (event) => {
  let msg;
  try {
    msg = JSON.parse(event.data);
  } catch (err) {
    console.error("invalid SSE message", err);
    return;
  }

  if (msg.theme) {
    applyTheme(msg.theme);
  }

  cursorEL.textContent = `event=${msg.event} buf=${msg.buf} row=${msg.row} winline=${msg.winline}`;

  const content = msg.content ?? "";
  if (content !== lastContent) {
    lastContent = content;
    previewEL.innerHTML = content;
  }

  const row = Number(msg.row ?? 0);
  if (row > 0 && (msg.event !== "theme" || row !== lastRow)) {
    lastRow = row;
    scrollToSourceLine(row);
  }
};

document.addEventListener(
  "load",
  () => {
    if (lastRow > 0) {
      scrollToSourceLine(lastRow);
    }
  },
  true,
);

source.onerror = () => {
  statusEL.textContent = "reconnecting...";
};

function dataLineAnchors() {
  const anchors = [];
  for (const el of previewEL.querySelectorAll("[data-line]")) {
    const line = Number(el.dataset.line);
    if (!Number.isFinite(line) || line <= 0) continue;
    if (anchors.length > 0 && line <= anchors[anchors.length - 1].line) continue;
    anchors.push({ line, el });
  }
  return anchors;
}

function scrollToSourceLine(row) {
  if (!Number.isFinite(row) || row <= 0) return;

  const anchors = dataLineAnchors();
  if (anchors.length === 0) return;

  const topOf = (el) => el.getBoundingClientRect().top + window.scrollY;

  let prev = { line: 0, top: 0 };
  let next = null;
  for (const anchor of anchors) {
    const top = topOf(anchor.el);
    if (anchor.line <= row) {
      prev = { line: anchor.line, top };
    } else {
      next = { line: anchor.line, top };
      break;
    }
  }

  let y = prev.top;
  if (next && next.line > prev.line) {
    const ratio = (row - prev.line) / (next.line - prev.line);
    y = prev.top + (next.top - prev.top) * ratio;
  }

  const max = Math.max(0, document.documentElement.scrollHeight - window.innerHeight);
  const target = Math.max(0, Math.min(y - window.innerHeight / 2, max));
  window.scrollTo(0, target);
}

function applyTheme(theme) {
  if (!theme) return;

  const root = document.documentElement;
  const dark = theme.background !== "light";
  root.style.colorScheme = dark ? "dark" : "light";

  root.style.setProperty("--bg", theme.bg || (dark ? "#000000" : "#e0e0e0"));
  root.style.setProperty("--fg", theme.fg || (dark ? "#e0e0e0" : "#000000"));

  if (theme.selection_bg) {
    root.style.setProperty("--selection-bg", theme.selection_bg);
  } else {
    root.style.removeProperty("--selection-bg");
  }

  if (theme.selection_fg) {
    root.style.setProperty("--selection-fg", theme.selection_fg);
  } else if (theme.selection_bg) {
    root.style.removeProperty("--selection-fg");
  } else {
    root.style.setProperty("--selection-fg", "HighlightText");
  }

  for (const [key, value] of Object.entries(theme.groups ?? {})) {
    const prop = `--fg-${key.replaceAll("_", "-")}`;
    if (value) {
      root.style.setProperty(prop, value);
    } else {
      root.style.removeProperty(prop);
    }
  }
}
