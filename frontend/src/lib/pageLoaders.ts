import type { ComponentType, SvelteComponent } from "svelte";
import type { Route } from "../stores/routeCodec";

type PageModule = { default: ComponentType<SvelteComponent> };

const RIOT_PLATFORM = "Riot Games";

function cacheKey(route: Route): string {
  if ("platformName" in route && route.platformName) {
    return `${route.page}:${route.platformName}`;
  }
  return route.page;
}

function loaderFor(route: Route): () => Promise<PageModule> {
  switch (route.page) {
    case "home":
      return () => import("../pages/Home.svelte");
    case "settings":
      return () => import("../pages/Settings.svelte");
    case "preview-css":
      return () => import("../pages/PreviewCss.svelte");
    case "platform":
      return () => import("../pages/Platform.svelte");
    case "platform-settings":
      return () => import("../pages/PlatformSettings.svelte");
    case "steam-advanced-clearing":
    case "steam-confirmations":
    case "manage-platforms":
      // Riot-only: unused routes fall back to the Riot account list.
      return () => import("../pages/Platform.svelte");
  }
}

const pageCache = new Map<string, Promise<PageModule>>();

/** Load a page module, deduplicating concurrent requests. */
export function loadPageModule(route: Route): Promise<PageModule> {
  const key = cacheKey(route);
  let cached = pageCache.get(key);
  if (!cached) {
    cached = loaderFor(route)();
    pageCache.set(key, cached);
  }
  return cached;
}

/** Warm the cache for a route without navigating. */
export function prefetchPage(route: Route): void {
  void loadPageModule(route);
}

/** Prefetch routes users open often. */
export function prefetchCommonPages(): void {
  prefetchPage({ page: "settings" });
  prefetchPage({ page: "platform", platformName: RIOT_PLATFORM });
  void import("../components/GeneralSettingsBlock.svelte");
}

/** Warm the Riot account page after startup. */
export function prefetchPlatformPages(): void {
  prefetchPage({ page: "platform", platformName: RIOT_PLATFORM });
  void import("../pages/Platform.svelte");
}
