import { get } from "svelte/store";
import { t } from "../stores/i18n";
import { openSearchOverlay } from "../stores/searchOverlay";
import { triggerPlatformSort } from "../stores/platformListSort";
import type { MenuItemDef } from "../stores/contextMenu";

type Translate = (key: string, params?: Record<string, unknown>) => string;

function alphaSortEntries(tr: Translate): MenuItemDef[] {
  return [
    {
      label: tr("Filter_Sort_AZ"),
      action: () => triggerPlatformSort("alpha_asc"),
    },
    {
      label: tr("Filter_Sort_ZA"),
      action: () => triggerPlatformSort("alpha_desc"),
    },
  ];
}

/**
 * Search and Sort By, shared by the action bar's Filter button and the right-click
 * menu on empty space in an account list. Pass an empty platform name for the home
 * platform grid, which sorts by name only.
 */
export function buildFilterMenuItems(platformName: string): MenuItemDef[] {
  const tr = get(t) as Translate;
  const sortChildren = alphaSortEntries(tr);
  if (platformName !== "") {
    sortChildren.push({
      label: tr("Filter_Sort_LastUsed"),
      children: [
        {
          label: tr("Filter_Sort_NewOld"),
          action: () => triggerPlatformSort("lastused_new_old"),
        },
        {
          label: tr("Filter_Sort_OldNew"),
          action: () => triggerPlatformSort("lastused_old_new"),
        },
      ],
    });
  }

  return [
    {
      label: tr("Filter_Search"),
      action: () => openSearchOverlay(""),
    },
    {
      label: tr("Filter_SortBy"),
      children: sortChildren,
    },
  ];
}
