const copyTimers = new WeakMap();

function flashButton(button, label) {
  button.textContent = label;
  clearTimeout(copyTimers.get(button));
  const timer = setTimeout(() => {
    copyTimers.delete(button);
    if (button.isConnected) {
      button.textContent = "Copy";
    }
  }, 1500);
  copyTimers.set(button, timer);
}

export function bindCodeBlockCopy(preview) {
  preview.addEventListener("click", async (event) => {
    if (!(event.target instanceof Element)) return;

    const button = event.target.closest(".code-copy");
    if (!button || !preview.contains(button)) return;

    const code = button.closest(".code-block")?.querySelector("pre > code");
    if (!code) return;

    try {
      await navigator.clipboard.writeText(code.textContent);
      flashButton(button, "Copied");
    } catch (err) {
      console.error("copying code block failed", err);
      flashButton(button, "Copy failed");
    }
  });
}
