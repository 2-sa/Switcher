import { writable } from "svelte/store";

const STORAGE_KEY = "bearswitcher.showSidebar";

function readInitialShowSidebar(): boolean {
  try {
    if (typeof window === "undefined" || !window.localStorage) {
      return false;
    }
    return window.localStorage.getItem(STORAGE_KEY) === "true";
  } catch {
    return false;
  }
}

export const showSidebar = writable<boolean>(readInitialShowSidebar());

export function setShowSidebar(enabled: boolean): void {
  const next = Boolean(enabled);
  showSidebar.set(next);
  try {
    if (typeof window !== "undefined" && window.localStorage) {
      window.localStorage.setItem(STORAGE_KEY, next ? "true" : "false");
    }
  } catch {
    // Ignore storage errors (private mode / restricted storage).
  }
}
