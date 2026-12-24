import { bindCodeBlockCopy } from "./code-block.js";
import { scrollToSourceLine } from "./scroll.js";
import { subscribe } from "./sse.js";
import { applyTheme } from "./theme.js";

const connectionEL = document.getElementById("connection");
const connectionLabelEL = connectionEL.querySelector(".connection-label");
const previewEL = document.getElementById("preview");

bindCodeBlockCopy(previewEL);

function setConnection(state, label) {
  connectionEL.dataset.state = state;
  connectionLabelEL.textContent = label;
}

let lastRow = 0;
let lastContent = null;

subscribe("/events", {
  onOpen: () => {
    setConnection("connected", "CONNECTED");
  },
  onError: () => {
    setConnection("disconnected", "DISCONNECTED");
  },
  onMessage: (msg) => {
    if (msg.theme) {
      applyTheme(msg.theme);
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
