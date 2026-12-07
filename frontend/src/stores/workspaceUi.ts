import { writable } from "svelte/store";

export type AccountViewMode = "grid" | "list";

const VIEW_MODE_KEY = "smurfy_account_view_mode";

function loadInitialViewMode(): AccountViewMode {
  if (typeof localStorage === "undefined") return "grid";
  const saved = localStorage.getItem(VIEW_MODE_KEY);
  return saved === "list" ? "list" : "grid";
}

export const accountSearchQuery = writable<string>("");
export const accountViewMode = writable<AccountViewMode>(loadInitialViewMode());

accountViewMode.subscribe((mode) => {
  if (typeof localStorage !== "undefined") {
    localStorage.setItem(VIEW_MODE_KEY, mode);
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
