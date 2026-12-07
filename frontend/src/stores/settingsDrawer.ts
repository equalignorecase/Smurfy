import { writable } from "svelte/store";

export type SettingsTab = "general" | "riot" | "security" | "about";

export interface SettingsDrawerState {
  open: boolean;
  tab: SettingsTab;
}

export const settingsDrawer = writable<SettingsDrawerState>({
  open: false,
  tab: "general",
});

export function openSettingsDrawer(tab: SettingsTab = "general"): void {
  settingsDrawer.set({ open: true, tab });
}

export function closeSettingsDrawer(): void {
  settingsDrawer.update((s) => ({ ...s, open: false }));
}

export function setSettingsTab(tab: SettingsTab): void {
  settingsDrawer.update((s) => ({ ...s, tab }));
}
