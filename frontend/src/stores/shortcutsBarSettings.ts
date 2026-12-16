import { writable } from "svelte/store";

const STORAGE_KEY = "bearswitcher.showGameShortcuts";

function readInitialShowGameShortcuts(): boolean {
  try {
    if (typeof window === "undefined" || !window.localStorage) {
      return false;
    }
    return window.localStorage.getItem(STORAGE_KEY) === "true";
  } catch {
    return false;
  }
}

export const showGameShortcuts = writable<boolean>(readInitialShowGameShortcuts());

export function setShowGameShortcuts(enabled: boolean): void {
  const next = Boolean(enabled);
  showGameShortcuts.set(next);
  try {
    if (typeof window !== "undefined" && window.localStorage) {
      window.localStorage.setItem(STORAGE_KEY, next ? "true" : "false");
    }
  } catch {
    // Ignore storage errors (private mode / restricted storage).
  }
}
