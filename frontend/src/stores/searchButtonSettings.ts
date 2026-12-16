import { writable } from "svelte/store";

const STORAGE_KEY = "bearswitcher.showSearchButton";

function readInitialShowSearchButton(): boolean {
  try {
    if (typeof window === "undefined" || !window.localStorage) {
      return false;
    }
    return window.localStorage.getItem(STORAGE_KEY) === "true";
  } catch {
    return false;
  }
}

export const showSearchButton = writable<boolean>(readInitialShowSearchButton());

export function setShowSearchButton(enabled: boolean): void {
  const next = Boolean(enabled);
  showSearchButton.set(next);
  try {
    if (typeof window !== "undefined" && window.localStorage) {
      window.localStorage.setItem(STORAGE_KEY, next ? "true" : "false");
    }
  } catch {
    // Ignore storage errors (private mode / restricted storage).
  }
}
