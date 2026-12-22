import { ref } from "vue";

const STORAGE_KEY = "blog_theme";

function readInitialTheme() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === "dark" || saved === "light") return saved;
  } catch {
    // ignore storage errors
  }
  if (typeof window !== "undefined" && window.matchMedia?.("(prefers-color-scheme: dark)").matches) {
    return "dark";
  }
  return "light";
}

export const theme = ref(readInitialTheme());

let initialized = false;

function applyTheme(value) {
  const next = value === "dark" ? "dark" : "light";
  theme.value = next;
  if (typeof document !== "undefined") {
    document.documentElement.dataset.theme = next;
    document.documentElement.style.colorScheme = next;
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", next === "dark" ? "#100c15" : "#fff4f9");
  }
}

export function initTheme() {
  if (initialized) return;
  initialized = true;
  applyTheme(readInitialTheme());
}

export function toggleTheme() {
  const next = theme.value === "dark" ? "light" : "dark";
  applyTheme(next);
  try {
    localStorage.setItem(STORAGE_KEY, next);
  } catch {
    // ignore storage errors
  }
}
