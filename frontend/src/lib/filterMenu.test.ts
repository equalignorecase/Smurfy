import { describe, expect, it } from "vitest";
import { get } from "svelte/store";
import { buildFilterMenuItems } from "./filterMenu";
import { platformListSort } from "../stores/platformListSort";

function labels(items: { label?: string }[]): string[] {
  return items.map((item) => item.label ?? "");
}

function sortChildren(platformName: string) {
  return buildFilterMenuItems(platformName)[1]?.children ?? [];
}

describe("buildFilterMenuItems", () => {
  it("leads with Search then Sort By", () => {
    for (const platformName of ["", "Riot Games"]) {
      expect(labels(buildFilterMenuItems(platformName))).toEqual([
        "Filter_Search",
        "Filter_SortBy",
      ]);
    }
  });

  it("sorts the home grid by name only", () => {
    expect(labels(sortChildren(""))).toEqual(["Filter_Sort_AZ", "Filter_Sort_ZA"]);
  });

  it("offers last-used ordering on the Riot Games page", () => {
    const rows = sortChildren("Riot Games");
    expect(labels(rows)).toEqual([
      "Filter_Sort_AZ",
      "Filter_Sort_ZA",
      "Filter_Sort_LastUsed",
    ]);
    expect(labels(rows[2]?.children ?? [])).toEqual([
      "Filter_Sort_NewOld",
      "Filter_Sort_OldNew",
    ]);
  });

  it("keeps alphabetical directions clickable leaf rows", () => {
    const [ascending, descending] = sortChildren("Riot Games");
    expect(ascending?.children).toBeUndefined();
    expect(descending?.children).toBeUndefined();
    ascending?.action?.();
    expect(get(platformListSort)?.kind).toBe("alpha_asc");
    descending?.action?.();
    expect(get(platformListSort)?.kind).toBe("alpha_desc");
  });
});
