export function applyTheme(theme, root = document.documentElement) {
  if (!theme) return;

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
