import { describe, expect, it } from "vitest";
import type { PlatformStartup } from "../../bindings/github.com/equalignorecase/Smurfy/internal/platform/models.js";
import { applySinglePlatformStartupRoute, parseHash, serializeRoute, type Route } from "./routeCodec";

function startup(overrides: Partial<PlatformStartup> = {}): PlatformStartup {
  return {
    homePlatformOrder: ["Riot Games"],
    allPlatformNames: ["Riot Games"],
    disabledPlatformNames: [],
    platformsFileMissing: false,
    ...overrides,
  } as PlatformStartup;
}

describe("applySinglePlatformStartupRoute", () => {
  it("opens Riot Games from the startup home route", () => {
    expect(applySinglePlatformStartupRoute({ page: "home" }, startup())).toEqual({
      page: "platform",
      platformName: "Riot Games",
    });
  });

  it("opens Riot Games when the platforms file is missing", () => {
    expect(
      applySinglePlatformStartupRoute({ page: "home" }, startup({ platformsFileMissing: true }))
    ).toEqual({
      page: "platform",
      platformName: "Riot Games",
    });
  });

  it("preserves an explicit settings route", () => {
    const route: Route = { page: "settings" };
    expect(applySinglePlatformStartupRoute(route, startup())).toBe(route);
  });
});

describe("parseHash Riot-only", () => {
  it("maps empty and home hashes to Riot Games", () => {
    expect(parseHash("#/")).toEqual({ page: "platform", platformName: "Riot Games" });
    expect(parseHash("#/home")).toEqual({ page: "platform", platformName: "Riot Games" });
  });

  it("maps steam routes to Riot Games", () => {
    expect(parseHash("#/steam/confirmations")).toEqual({
      page: "platform",
      platformName: "Riot Games",
    });
  });
});

describe("serializeRoute", () => {
  it("serializes the Riot platform route", () => {
    expect(serializeRoute({ page: "platform", platformName: "Riot Games" })).toBe(
      "#/platform/Riot%20Games"
    );
  });
});
