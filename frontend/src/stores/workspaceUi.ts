import { writable } from "svelte/store";

export type AccountViewMode = "grid" | "list";

const VIEW_MODE_KEY = "smurfy_account_view_mode";
const LAUNCH_VALORANT_KEY = "smurfy_launch_valorant_v1";

function loadInitialViewMode(): AccountViewMode {
  if (typeof localStorage === "undefined") return "grid";
  const saved = localStorage.getItem(VIEW_MODE_KEY);
  return saved === "list" ? "list" : "grid";
}

function loadLaunchValorant(): boolean {
  if (typeof localStorage === "undefined") return true;
  const saved = localStorage.getItem(LAUNCH_VALORANT_KEY);
  return saved === null ? true : saved === "true";
}

export const accountSearchQuery = writable<string>("");
export const accountViewMode = writable<AccountViewMode>(loadInitialViewMode());
export const launchValorantOnSwitch = writable<boolean>(loadLaunchValorant());

accountViewMode.subscribe((mode) => {
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(VIEW_MODE_KEY, mode);
  }
});

launchValorantOnSwitch.subscribe((enabled) => {
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(LAUNCH_VALORANT_KEY, String(enabled));
  }
});

let searchInputEl: HTMLInputElement | null = null;

export function registerSearchInput(el: HTMLInputElement | null): void {
  searchInputEl = el;
}

export function focusWorkspaceSearch(): boolean {
  if (!searchInputEl) return false;
  searchInputEl.focus();
  searchInputEl.select();
  return true;
}
