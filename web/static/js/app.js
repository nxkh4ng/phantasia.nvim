import { scrollToSourceLine } from "./scroll.js";
import { subscribe } from "./sse.js";
import { applyTheme } from "./theme.js";

const statusEL = document.getElementById("status");
const cursorEL = document.getElementById("cursor");
const previewEL = document.getElementById("preview");

let lastRow = 0;
let lastBuf = 0;
let lastWinline = 0;
let lastContent = null;
let lastEvent = "";

subscribe("/events", {
  onOpen: () => {
    statusEL.textContent = "connected";
  },
  onError: () => {
    statusEL.textContent = "reconnecting...";
  },
  onMessage: (msg) => {
    if (msg.event) {
      lastEvent = msg.event;
    }
    if (msg.theme) {
      applyTheme(msg.theme);
    }
    if (msg.buf !== undefined) {
      lastBuf = msg.buf;
    }
    if (msg.winline !== undefined) {
      lastWinline = msg.winline;
    }

    let contentChanged = false;
    if (msg.content !== undefined && msg.content !== lastContent) {
      lastContent = msg.content;
      previewEL.innerHTML = msg.content;
      contentChanged = true;
    }

    let rowChanged = false;
    if (msg.row !== undefined) {
      lastRow = Number(msg.row);
      rowChanged = true;
    }

    if (lastRow > 0 && (contentChanged || rowChanged)) {
      scrollToSourceLine(previewEL, lastRow);
    }

    cursorEL.textContent =
      `event=${lastEvent} buf=${lastBuf} row=${lastRow} winline=${lastWinline}`;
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
