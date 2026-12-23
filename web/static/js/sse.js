export function subscribe(url, { onOpen, onMessage, onError }) {
  const source = new EventSource(url);

  source.onopen = onOpen;
  source.onerror = onError;
  source.onmessage = (event) => {
    let msg;
    try {
      msg = JSON.parse(event.data);
    } catch (err) {
      console.error("invalid SSE message", err);
      return;
    }

    onMessage(msg);
  };

  return source;
}
