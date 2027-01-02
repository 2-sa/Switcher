import { describe, expect, it, vi } from "vitest";
import type { AccountRowProjection } from "../../components/PlatformAccountAdapter";

vi.mock("../../stores/streamerMode", () => ({
  censorName: (text: string) => text,
}));

vi.mock("../accountAvatarSrc", () => ({
  accountAvatarSrc: () => "",
}));

import {
  applyAccountPatches,
  createAccountPatchCoalescer,
  hasActiveAccountTags,
  mergeGameStatsByAccount,
} from "./accountPageModel";

type Row = {
  id: string;
  name?: string;
  imageUrl?: string;
  note?: string;
  tags?: { id: string; name: string; color: string }[];
};

const rows = {
  id: (row: Row) => row.id,
  name: (row: Row) => row.name ?? row.id,
  tags: (row: Row) => row.tags,
  visualKey: (row: Row) => `${row.id}|${row.name ?? ""}|${row.imageUrl ?? ""}|${row.note ?? ""}`,
} as AccountRowProjection<Row>;

describe("accountPageModel", () => {
  it("reports active tags only when a loaded account has at least one tag", () => {
    expect(hasActiveAccountTags([], rows)).toBe(false);
    expect(hasActiveAccountTags([{ id: "a" }, { id: "b", tags: [] }], rows)).toBe(false);
    expect(hasActiveAccountTags([{ id: "a", tags: [{ id: "tag1", name: "Tagged", color: "#333333" }] }], rows)).toBe(true);
  });

  it("retains other accounts when one account's game stats refresh", () => {
    const current = {
      accountA: { Game: { wins: { statValue: "1", indicatorMarkup: "" } } },
      accountB: { Game: { wins: { statValue: "2", indicatorMarkup: "" } } },
    };
    const patch = {
      accountA: { Game: { wins: { statValue: "3", indicatorMarkup: "" } } },
    };

    expect(mergeGameStatsByAccount(current, patch)).toEqual({
      accountA: patch.accountA,
      accountB: current.accountB,
    });
  });

  describe("applyAccountPatches", () => {
    it("returns original references when patches are empty, unknown, or visually unchanged", () => {
      const accounts: Row[] = [
        { id: "a", name: "Alpha", imageUrl: "/a.png" },
        { id: "b", name: "Beta", imageUrl: "/b.png" },
      ];
      const versions = { a: 1 };
      const epochs = { a: 2 };

      const empty = applyAccountPatches(accounts, versions, epochs, rows, new Map());
      expect(empty.changed).toBe(false);
      expect(empty.accounts).toBe(accounts);
      expect(empty.rowVersions).toBe(versions);
      expect(empty.avatarEpoch).toBe(epochs);

      const noop = applyAccountPatches(
        accounts,
        versions,
        epochs,
        rows,
        new Map<string, Row>([
          ["missing", { id: "missing", name: "Ghost" }],
          ["a", { id: "a", name: "Alpha", imageUrl: "/a.png" }],
        ]),
      );
      expect(noop.changed).toBe(false);
      expect(noop.accounts).toBe(accounts);
      expect(noop.rowVersions).toBe(versions);
      expect(noop.avatarEpoch).toBe(epochs);
    });

    it("applies multiple patches in one pass and only bumps avatarEpoch for avatar changes", () => {
      const accounts: Row[] = [
        { id: "a", name: "Alpha", imageUrl: "/a.png" },
        { id: "b", name: "Beta", imageUrl: "/b.png" },
        { id: "c", name: "Gamma", imageUrl: "/c.png" },
      ];
      const versions = { a: 1 };
      const epochs = { b: 4 };

      const nonAvatar = applyAccountPatches(
        accounts,
        versions,
        epochs,
        rows,
        new Map<string, Row>([
          ["a", { id: "a", name: "Alpha Updated", imageUrl: "/a.png" }],
        ]),
      );
      expect(nonAvatar.changed).toBe(true);
      expect(nonAvatar.changedIds).toEqual(new Set(["a"]));
      expect(nonAvatar.accounts[0].name).toBe("Alpha Updated");
      expect(nonAvatar.rowVersions).toEqual({ a: 2 });
      expect(nonAvatar.avatarEpoch).toBe(epochs);

      const mixed = applyAccountPatches(
        accounts,
        versions,
        epochs,
        rows,
        new Map<string, Row>([
          ["a", { id: "a", name: "Alpha2", imageUrl: "/a.png" }],
          ["b", { id: "b", name: "Beta", imageUrl: "/b-new.png" }],
        ]),
      );
      expect(mixed.changed).toBe(true);
      expect(mixed.changedIds).toEqual(new Set(["a", "b"]));
      expect(mixed.rowVersions).toEqual({ a: 2, b: 1 });
      expect(mixed.avatarEpoch).toEqual({ b: 5 });
    });

    it("handles bad-condition burst batches across N=50, 500, 2000 accounts in one pass", () => {
      for (const count of [50, 500, 2000]) {
        const accounts: Row[] = Array.from({ length: count }, (_, i) => ({
          id: `acc-${i}`,
          name: `User ${i}`,
          imageUrl: `/img/${i}.png`,
        }));
        const patches = new Map<string, Row>();
        for (let i = 0; i < count; i++) {
          patches.set(`acc-${i}`, {
            id: `acc-${i}`,
            name: `User ${i} patched`,
            imageUrl: i % 2 === 0 ? `/img/${i}-v2.png` : `/img/${i}.png`,
          });
        }

        const result = applyAccountPatches(accounts, {}, {}, rows, patches);
        expect(result.changed).toBe(true);
        expect(result.changedIds.size).toBe(count);
        expect(result.accounts[0].name).toBe("User 0 patched");
        expect(result.accounts[count - 1].name).toBe(`User ${count - 1} patched`);
        expect(result.rowVersions["acc-0"]).toBe(1);
        expect(result.avatarEpoch["acc-0"]).toBe(1);
        expect(result.avatarEpoch["acc-1"]).toBeUndefined();
      }
    });
  });

  describe("createAccountPatchCoalescer", () => {
    it("coalesces burst events into one frame flush and composes multiple patches to the same id", () => {
      let scheduled: (() => void) | null = null;
      let nextHandle = 1;
      const flushes: ReadonlyMap<string, Row>[] = [];
      const current = new Map<string, Row>([
        ["a", { id: "a", name: "Old", note: "" }],
        ["b", { id: "b", name: "Beta", note: "" }],
      ]);

      const coalescer = createAccountPatchCoalescer<Row>({
        onFlush: (batch) => flushes.push(batch),
        scheduleFrame: (cb) => {
          scheduled = cb;
          return nextHandle++;
        },
        cancelFrame: () => {
          scheduled = null;
        },
      });

      coalescer.enqueue("a", () => current.get("a"), (prev) => ({ ...prev, name: "New" }));
      coalescer.enqueue("a", () => current.get("a"), (prev) => ({ ...prev, note: "Pinned" }));
      coalescer.enqueue("b", () => current.get("b"), (prev) => ({ ...prev, name: "Beta2" }));
      coalescer.enqueue("missing", () => current.get("missing"), (prev) => prev);

      expect(coalescer.pendingCount()).toBe(2);
      expect(flushes).toHaveLength(0);
      expect(scheduled).not.toBeNull();

      scheduled!();

      expect(coalescer.pendingCount()).toBe(0);
      expect(flushes).toHaveLength(1);
      expect(flushes[0].get("a")).toEqual({ id: "a", name: "New", note: "Pinned" });
      expect(flushes[0].get("b")).toEqual({ id: "b", name: "Beta2", note: "" });
    });

    it("discards queued patches and cancels the frame so stale patches never overwrite a fresh load or fire after destroy", () => {
      let scheduled: (() => void) | null = null;
      const cancelFrame = vi.fn(() => {
        scheduled = null;
      });
      const onFlush = vi.fn();
      const current = new Map<string, Row>([["a", { id: "a", name: "Old" }]]);

      const coalescer = createAccountPatchCoalescer<Row>({
        onFlush,
        scheduleFrame: (cb) => {
          scheduled = cb;
          return 42;
        },
        cancelFrame,
      });

      coalescer.enqueue("a", () => current.get("a"), (prev) => ({ ...prev, name: "Stale" }));
      expect(coalescer.pendingCount()).toBe(1);
      const staleCallback = scheduled!;

      coalescer.discard();

      expect(cancelFrame).toHaveBeenCalledWith(42);
      expect(coalescer.pendingCount()).toBe(0);

      // Even if a stale frame callback fires late, it must be a no-op.
      staleCallback();
      expect(onFlush).not.toHaveBeenCalled();
    });
  });
});
