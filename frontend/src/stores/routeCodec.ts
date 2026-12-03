import type { PlatformStartup } from "../../bindings/TcNo-Acc-Switcher/internal/platform/models.js";

export type Route =
  | { page: "home" }
  | { page: "settings" }
  | { page: "preview-css" }
  | { page: "manage-platforms" }
  | { page: "platform"; platformName: string }
  | { page: "platform-settings"; platformName: string }
  | { page: "steam-advanced-clearing" }
  | { page: "steam-confirmations" };

const RIOT_PLATFORM = "Riot Games";

export function serializeRoute(r: Route): string {
  switch (r.page) {
    case "home":
      return "#/";
    case "settings":
      return "#/settings";
    case "preview-css":
      return "#/preview-css";
    case "manage-platforms":
      return "#/manage-platforms";
    case "platform":
      return "#/platform/" + encodeURIComponent(r.platformName);
    case "platform-settings":
      return "#/platform-settings/" + encodeURIComponent(r.platformName);
    case "steam-advanced-clearing":
      return "#/steam/advanced-clearing";
    case "steam-confirmations":
      return "#/steam/confirmations";
    default:
      return "#/";
  }
}

type RouteParser = (parts: string[]) => Route | null;

const ROUTE_PARSERS: Record<string, RouteParser> = {
  "":                  () => ({ page: "home" }),
  home:                () => ({ page: "home" }),
  settings:            () => ({ page: "settings" }),
  "preview-css":       () => ({ page: "preview-css" }),
  test:                () => ({ page: "preview-css" }),
  "manage-platforms":   () => ({ page: "manage-platforms" }),
  platform:             (p) => p[1] ? { page: "platform", platformName: decodeURIComponent(p[1]) } : null,
  "platform-settings":  (p) => p[1] ? { page: "platform-settings", platformName: decodeURIComponent(p[1]) } : null,
  steam:                () => ({ page: "platform", platformName: RIOT_PLATFORM }),
};

export function parseHash(hash: string): Route | null {
  let h = (hash.startsWith("#") ? hash.slice(1) : hash).trim();
  if (!h || h === "/" || h.toLowerCase() === "home") {
    return { page: "platform", platformName: RIOT_PLATFORM };
  }

  const parts = h.split("/").filter((p) => p.length > 0);
  const head = decodeURIComponent(parts[0] || "").toLowerCase();

  const parser = ROUTE_PARSERS[head];
  return parser ? parser(parts) : null;
}

export function validateRoute(r: Route, startup: PlatformStartup): Route {
  if (startup.platformsFileMissing) {
    return { page: "platform", platformName: RIOT_PLATFORM };
  }

  const disabled = new Set(startup.disabledPlatformNames || []);

  const nameOk = (name: string) => {
    const n = name.trim();
    if (!n) return false;
    if (!(startup.allPlatformNames || []).includes(n)) return false;
    if (disabled.has(n)) return false;
    return true;
  };

  switch (r.page) {
    case "platform":
    case "platform-settings":
      return nameOk(r.platformName) ? r : { page: "platform", platformName: RIOT_PLATFORM };
    case "steam-advanced-clearing":
    case "steam-confirmations":
    case "manage-platforms":
    case "home":
      return { page: "platform", platformName: RIOT_PLATFORM };
    default:
      return r;
  }
}

export function applySinglePlatformStartupRoute(r: Route, startup: PlatformStartup): Route {
  if (startup.platformsFileMissing) {
    return { page: "platform", platformName: RIOT_PLATFORM };
  }
  if (r.page === "home" || r.page === "manage-platforms" || r.page === "steam-advanced-clearing" || r.page === "steam-confirmations") {
    return validateRoute({ page: "platform", platformName: RIOT_PLATFORM }, startup);
  }
  const enabled = startup.homePlatformOrder ?? [];
  if (enabled.length === 1 && r.page === "home") {
    return validateRoute({ page: "platform", platformName: enabled[0] }, startup);
  }
  return r;
}
