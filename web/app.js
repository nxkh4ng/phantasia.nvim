const statusEL  = document.getElementById("status");
const cursorEL  = document.getElementById("cursor");
const previewEL = document.getElementById("preview");

const source = new EventSource("/events");
source.onopen = () => {
  statusEL.textContent = "connected";
};

let lastContent = null;
source.onmessage = (event) => {
  let msg;
  try {
    msg = JSON.parse(event.data);
  } catch (err) {
    console.error("invalid SSE message", err);
    return;
  }

  cursorEL.textContent = `event=${msg.event} buf=${msg.buf} row=${msg.row} winline=${msg.winline}`;

  const content = msg.content ?? "";
  if (content !== lastContent) {
    lastContent = content;
    previewEL.innerHTML = content;
  }
};

source.onerror = () => {
  statusEL.textContent = "reconnecting...";
};
