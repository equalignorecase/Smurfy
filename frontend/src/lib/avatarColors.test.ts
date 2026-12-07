import { describe, expect, it } from "vitest";
import {
  AVATAR_PALETTE,
  defaultAvatarColorIndex,
  getAvatarInitials,
  randomizeAvatarColor,
  resolveAvatarPalette,
  setAvatarColor,
  avatarColorOverrides,
} from "./avatarColors";
import { get } from "svelte/store";

describe("avatarColors", () => {
  it("extracts 1-2 uppercase initials cleanly", () => {
    expect(getAvatarInitials("Mawin")).toBe("MA");
    expect(getAvatarInitials("Fuzz Player")).toBe("FP");
    expect(getAvatarInitials("A")).toBe("A");
    expect(getAvatarInitials("")).toBe("?");
  });

  it("picks deterministic default color index in range", () => {
    const idx1 = defaultAvatarColorIndex("acct-1");
    const idx2 = defaultAvatarColorIndex("acct-1");
    expect(idx1).toBe(idx2);
    expect(idx1).toBeGreaterThanOrEqual(0);
    expect(idx1).toBeLessThan(AVATAR_PALETTE.length);
  });

  it("sets and randomizes to a different color", () => {
    setAvatarColor("acct-rand", 2);
    expect(resolveAvatarPalette("acct-rand", "Test", get(avatarColorOverrides))).toBe(AVATAR_PALETTE[2]);
    const next = randomizeAvatarColor("acct-rand", "Test");
    expect(next).not.toBe(2);
    expect(get(avatarColorOverrides)["acct-rand"]).toBe(next);
  });
});
