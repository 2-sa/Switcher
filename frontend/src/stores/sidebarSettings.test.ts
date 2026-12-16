import { get } from "svelte/store";
import { beforeEach, describe, expect, it, vi } from "vitest";

function installMemoryLocalStorage() {
  const data = new Map<string, string>();
  const storage = {
    getItem: (k: string) => (data.has(k) ? data.get(k)! : null),
    setItem: (k: string, v: string) => {
      data.set(k, String(v));
    },
    removeItem: (k: string) => {
      data.delete(k);
    },
    clear: () => {
      data.clear();
    },
  };
  Object.defineProperty(globalThis, "window", {
    value: { localStorage: storage },
    configurable: true,
    writable: true,
  });
  return storage;
}

describe("sidebarSettings store", () => {
  beforeEach(() => {
    vi.resetModules();
    installMemoryLocalStorage();
  });

  it("defaults to hidden (false) when no preference is stored", async () => {
    const { showSidebar } = await import("./sidebarSettings");
    expect(get(showSidebar)).toBe(false);
  });

  it("persists enabled state to localStorage and reloads it", async () => {
    const mod1 = await import("./sidebarSettings");
    mod1.setShowSidebar(true);
    expect(get(mod1.showSidebar)).toBe(true);
    expect(window.localStorage.getItem("bearswitcher.showSidebar")).toBe("true");

    vi.resetModules();
    const mod2 = await import("./sidebarSettings");
    expect(get(mod2.showSidebar)).toBe(true);

    mod2.setShowSidebar(false);
    expect(get(mod2.showSidebar)).toBe(false);
    expect(window.localStorage.getItem("bearswitcher.showSidebar")).toBe("false");
  });
});

describe("searchButtonSettings store", () => {
  beforeEach(() => {
    vi.resetModules();
    installMemoryLocalStorage();
  });

  it("defaults to hidden (false) when no preference is stored", async () => {
    const { showSearchButton } = await import("./searchButtonSettings");
    expect(get(showSearchButton)).toBe(false);
  });

  it("persists enabled state to localStorage and reloads it", async () => {
    const mod1 = await import("./searchButtonSettings");
    mod1.setShowSearchButton(true);
    expect(get(mod1.showSearchButton)).toBe(true);
    expect(window.localStorage.getItem("bearswitcher.showSearchButton")).toBe("true");

    vi.resetModules();
    const mod2 = await import("./searchButtonSettings");
    expect(get(mod2.showSearchButton)).toBe(true);
  });
});

describe("shortcutsBarSettings store", () => {
  beforeEach(() => {
    vi.resetModules();
    installMemoryLocalStorage();
  });

  it("defaults to hidden (false) when no preference is stored", async () => {
    const { showGameShortcuts } = await import("./shortcutsBarSettings");
    expect(get(showGameShortcuts)).toBe(false);
  });

  it("persists enabled state to localStorage and reloads it", async () => {
    const mod1 = await import("./shortcutsBarSettings");
    mod1.setShowGameShortcuts(true);
    expect(get(mod1.showGameShortcuts)).toBe(true);
    expect(window.localStorage.getItem("bearswitcher.showGameShortcuts")).toBe("true");

    vi.resetModules();
    const mod2 = await import("./shortcutsBarSettings");
    expect(get(mod2.showGameShortcuts)).toBe(true);
  });
});
