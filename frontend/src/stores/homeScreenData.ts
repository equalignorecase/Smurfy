import { writable } from "svelte/store";
import type { PlatformStartup } from "../../bindings/github.com/equalignorecase/Smurfy/internal/platform/models.js";

export const homeScreenData = writable<PlatformStartup | null>(null);
