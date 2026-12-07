import { get, writable } from "svelte/store";

export interface AvatarPaletteItem {
  id: string;
  bg: string;
  swatch: string;
}

export const AVATAR_PALETTE: AvatarPaletteItem[] = [
  { id: "crimson", bg: "linear-gradient(135deg, #ff4655 0%, #b91c1c 100%)", swatch: "#ff4655" },
  { id: "indigo", bg: "linear-gradient(135deg, #6366f1 0%, #3730a3 100%)", swatch: "#6366f1" },
  { id: "emerald", bg: "linear-gradient(135deg, #10b981 0%, #047857 100%)", swatch: "#10b981" },
  { id: "amber", bg: "linear-gradient(135deg, #f59e0b 0%, #b45309 100%)", swatch: "#f59e0b" },
  { id: "cyan", bg: "linear-gradient(135deg, #06b6d4 0%, #0e7490 100%)", swatch: "#06b6d4" },
  { id: "violet", bg: "linear-gradient(135deg, #8b5cf6 0%, #5b21b6 100%)", swatch: "#8b5cf6" },
  { id: "rose", bg: "linear-gradient(135deg, #f43f5e 0%, #9f1239 100%)", swatch: "#f43f5e" },
  { id: "teal", bg: "linear-gradient(135deg, #14b8a6 0%, #0f766e 100%)", swatch: "#14b8a6" },
  { id: "orange", bg: "linear-gradient(135deg, #f97316 0%, #c2410c 100%)", swatch: "#f97316" },
  { id: "sky", bg: "linear-gradient(135deg, #0ea5e9 0%, #0369a1 100%)", swatch: "#0ea5e9" },
];

const STORAGE_KEY = "smurfy_avatar_colors_v1";

function loadOverrides(): Record<string, number> {
  if (typeof localStorage === "undefined") return {};
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return {};
    const parsed = JSON.parse(raw);
    if (parsed && typeof parsed === "object") return parsed as Record<string, number>;
  } catch {
    /* ignore */
  }
  return {};
}

export const avatarColorOverrides = writable<Record<string, number>>(loadOverrides());

avatarColorOverrides.subscribe((map) => {
  if (typeof localStorage !== "undefined") {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(map));
    } catch {
      /* ignore */
    }
  }
});

export function defaultAvatarColorIndex(seed: string): number {
  let h = 2166136261;
  const s = (seed || "smurfy").toLowerCase();
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return (h >>> 0) % AVATAR_PALETTE.length;
}

export function resolveAvatarPalette(
  accountId: string,
  displayName: string,
  overrides: Record<string, number>,
): AvatarPaletteItem {
  const custom = overrides[accountId];
  const idx =
    typeof custom === "number" && custom >= 0 && custom < AVATAR_PALETTE.length
      ? custom
      : defaultAvatarColorIndex(accountId || displayName);
  return AVATAR_PALETTE[idx];
}

export function setAvatarColor(accountId: string, index: number): void {
  if (!accountId) return;
  const clamped = ((index % AVATAR_PALETTE.length) + AVATAR_PALETTE.length) % AVATAR_PALETTE.length;
  avatarColorOverrides.update((m) => ({ ...m, [accountId]: clamped }));
}

export function randomizeAvatarColor(accountId: string, displayName = ""): number {
  const currentMap = get(avatarColorOverrides);
  const currentIdx =
    typeof currentMap[accountId] === "number"
      ? currentMap[accountId]
      : defaultAvatarColorIndex(accountId || displayName);
  const next = (currentIdx + 1 + Math.floor(Math.random() * (AVATAR_PALETTE.length - 1))) % AVATAR_PALETTE.length;
  setAvatarColor(accountId, next);
  return next;
}

export function getAvatarInitials(name: string): string {
  const cleaned = (name || "").trim();
  if (!cleaned) return "?";
  const words = cleaned.split(/[\s_#-]+/).filter(Boolean);
  if (words.length >= 2) {
    const a = Array.from(words[0])[0] ?? "";
    const b = Array.from(words[1])[0] ?? "";
    return (a + b).toUpperCase();
  }
  const chars = Array.from(cleaned);
  return chars.slice(0, 2).join("").toUpperCase();
}
