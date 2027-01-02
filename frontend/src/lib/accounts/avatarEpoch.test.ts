import { beforeEach, describe, expect, it } from "vitest";
import {
  avatarEpochOf,
  avatarEpochs,
  bumpPlatformAvatarEpochs,
  currentPlatformAvatarEpochs,
  nextAvatarEpochs,
  resetAvatarEpochs,
  setPlatformAvatarEpochs,
} from "./avatarEpoch";
import { get } from "svelte/store";

describe("avatarEpochs", () => {
  beforeEach(() => {
    resetAvatarEpochs();
  });

  // The Steam Guard vault reads the counter the account list writes; a view with
  // its own counters draws the URL from before the refresh.
  it("hands a counter written by one view to another", () => {
    setPlatformAvatarEpochs("Steam", { "76561198000000001": 3 });

    expect(avatarEpochOf(get(avatarEpochs), "Steam", "76561198000000001")).toBe(3);
    expect(currentPlatformAvatarEpochs("Steam")).toEqual({ "76561198000000001": 3 });
  });

  it("keeps platforms apart", () => {
    setPlatformAvatarEpochs("Steam", { shared: 2 });
    setPlatformAvatarEpochs("Epic", { shared: 7 });

    expect(avatarEpochOf(get(avatarEpochs), "Steam", "shared")).toBe(2);
    expect(avatarEpochOf(get(avatarEpochs), "Epic", "shared")).toBe(7);
  });

  it("reports zero for an account nothing has refreshed", () => {
    expect(avatarEpochOf(get(avatarEpochs), "Steam", "unknown")).toBe(0);
  });

  it("returns the original map reference when no valid ids are provided", () => {
    const initial = { a: 2 };
    expect(nextAvatarEpochs(initial, [])).toBe(initial);
    expect(nextAvatarEpochs(initial, ["", "   "])).toBe(initial);
  });

  it("batches multiple ids in one clone, trimming whitespace and preserving duplicate increments", () => {
    const initial = { a: 1, untouched: 5 };
    const next = nextAvatarEpochs(initial, [" a ", "", "b", "a"]);

    expect(next).not.toBe(initial);
    expect(initial).toEqual({ a: 1, untouched: 5 });
    expect(next).toEqual({ a: 3, b: 1, untouched: 5 });
  });

  it("notifies store subscribers only once per batched bump across bad-condition sizes (N=50, 500, 2000)", () => {
    for (const count of [50, 500, 2000]) {
      resetAvatarEpochs();
      const ids = Array.from({ length: count }, (_, i) => `acc-${i}`);
      let notifications = 0;
      const unsub = avatarEpochs.subscribe(() => {
        notifications += 1;
      });
      notifications = 0; // ignore initial synchronous subscription delivery

      const next = bumpPlatformAvatarEpochs("Steam", ids);
      unsub();

      expect(notifications).toBe(1);
      expect(Object.keys(next)).toHaveLength(count);
      expect(avatarEpochOf(get(avatarEpochs), "Steam", "acc-0")).toBe(1);
      expect(avatarEpochOf(get(avatarEpochs), "Steam", `acc-${count - 1}`)).toBe(1);
    }
  });
});
