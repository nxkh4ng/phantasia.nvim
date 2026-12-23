import { scrollToSourceLine } from "./scroll.js";
import { subscribe } from "./sse.js";
import { applyTheme } from "./theme.js";

const statusEL = document.getElementById("status");
const cursorEL = document.getElementById("cursor");
const previewEL = document.getElementById("preview");

let lastRow = 0;
let lastContent = null;

subscribe("/events", {
  onOpen: () => {
    statusEL.textContent = "connected";
  },
  onError: () => {
    statusEL.textContent = "reconnecting...";
  },
  onMessage: (msg) => {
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
      scrollToSourceLine(previewEL, row);
    }
  },
});

document.addEventListener(
  "load",
  () => {
    if (lastRow > 0) {
      scrollToSourceLine(previewEL, lastRow);
    }
  },
  true,
);
