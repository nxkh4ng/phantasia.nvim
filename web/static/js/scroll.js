export function dataLineAnchors(preview) {
  const anchors = [];
  for (const el of preview.querySelectorAll("[data-line]")) {
    const line = Number(el.dataset.line);
    if (!Number.isFinite(line) || line <= 0) continue;
    if (anchors.length > 0 && line <= anchors[anchors.length - 1].line) continue;
    anchors.push({ line, el });
  }
  return anchors;
}

export function scrollToSourceLine(preview, row) {
  if (!Number.isFinite(row) || row <= 0) return;

  const anchors = dataLineAnchors(preview);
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
