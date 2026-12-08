<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import { Events, Window } from "@wailsio/runtime";
  import { t } from "../stores/i18n";
  import { actionBarStatus } from "../stores/fileDrop";
  import { platformActionBusy, triggerPlatformAction } from "../stores/platformPage";
  import { openSettingsDrawer } from "../stores/settingsDrawer";
  import { tooltip } from "../lib/actions/tooltip";
  import { formatAppVersion } from "../lib/checkForUpdates";
  import * as PlatformService from "../../bindings/github.com/equalignorecase/Smurfy/internal/platform/platformservice.js";
  import GameShortcutBar from "./GameShortcutBar.svelte";

  let maximised = false;
  let shortcutsOpen = false;
  let shortcutsAnchor: HTMLDivElement | null = null;
  let appVersion = "";

  function decodeStatus(raw: string, tr: (k: string, vars?: Record<string, string>) => string): string {
    if (!raw.startsWith("i18n:")) return raw;
    const parts = raw.slice(5).split("\x1f");
    const key = parts[0] ?? "";
    if (parts.length === 1) return tr(key);
    if (parts.length === 2) return tr(key, { platform: parts[1] });
    const vars: Record<string, string> = {};
    for (let i = 1; i + 1 < parts.length; i += 2) {
      vars[parts[i]] = parts[i + 1];
    }
    return tr(key, vars);
  }

  $: isActionBusy = $platformActionBusy.busy;
  $: statusText = decodeStatus($actionBarStatus, $t);

  const common = Events.Types.Common;

  async function refreshWindowState() {
    try {
      maximised = await Window.IsMaximised();
    } catch {
      /* ignore */
    }
  }

  function handleDocPointerDown(e: PointerEvent) {
    if (!shortcutsOpen) return;
    if (shortcutsAnchor && !shortcutsAnchor.contains(e.target as Node)) {
      shortcutsOpen = false;
    }
  }

  onMount(() => {
    void refreshWindowState();
    void PlatformService.GetAppVersion()
      .then((v) => {
        if (v && v.trim()) appVersion = formatAppVersion(v);
      })
      .catch(() => {});
    const tracked = [
      common.WindowMaximise,
      common.WindowUnMaximise,
      common.WindowRestore,
      common.WindowFullscreen,
      common.WindowUnFullscreen,
    ] as const;
    const unsubs = tracked.map((ev) => Events.On(ev, () => void refreshWindowState()));
    document.addEventListener("pointerdown", handleDocPointerDown, true);
    return () => {
      for (const off of unsubs) off();
      document.removeEventListener("pointerdown", handleDocPointerDown, true);
    };
  });

  onDestroy(() => {});
</script>

<header class="topbar" style="--wails-draggable: drag;">
  <div class="topbar__left">
    <div class="topbar__brand" aria-label="Smurfy">
      <img class="topbar__logo" src="/img/smurfy-logo.png" alt="Smurfy" width="26" height="26" draggable="false" />
      <span class="topbar__title">Smurfy</span>
      {#if appVersion}
        <button
          type="button"
          class="topbar__ver"
          style="--wails-draggable: no-drag;"
          title={$t("Settings_Tab_About")}
          aria-label={`${$t("Settings_Tab_About")} ${appVersion}`}
          on:click={() => openSettingsDrawer("about")}
        >
          {appVersion}
        </button>
      {/if}
    </div>
  </div>

  <div class="topbar__spacer"></div>

  <div class="topbar__right" style="--wails-draggable: no-drag;">
    <button
      type="button"
      class="tb-btn tb-btn--primary"
      disabled={isActionBusy}
      use:tooltip={$t("Tooltip_SaveCurrent")}
      on:click={() => triggerPlatformAction("saveCurrent")}
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <path d="M19 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11l5 5v11a2 2 0 0 1-2 2z" />
        <polyline points="17 21 17 13 7 13 7 21" />
        <polyline points="7 3 7 8 15 8" />
      </svg>
      <span>{$t("Button_SaveCurrent")}</span>
    </button>

    <button
      type="button"
      class="tb-btn tb-btn--secondary"
      disabled={isActionBusy}
      use:tooltip={$t("Tooltip_AddNew")}
      on:click={() => triggerPlatformAction("addNew")}
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
        <path d="M12 5v14M5 12h14" stroke-linecap="round" />
      </svg>
      <span>{$t("Button_AddNew")}</span>
    </button>

    <div class="topbar__shortcuts-wrap" bind:this={shortcutsAnchor}>
      <button
        type="button"
        class="tb-icon-btn"
        class:tb-icon-btn--active={shortcutsOpen}
        aria-label={$t("Shortcuts_Title")}
        aria-expanded={shortcutsOpen}
        use:tooltip={$t("Shortcuts_Title")}
        on:click={() => (shortcutsOpen = !shortcutsOpen)}
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <rect x="3" y="3" width="7" height="7" rx="1.5" />
          <rect x="14" y="3" width="7" height="7" rx="1.5" />
          <rect x="3" y="14" width="7" height="7" rx="1.5" />
          <rect x="14" y="14" width="7" height="7" rx="1.5" />
        </svg>
      </button>
      {#if shortcutsOpen}
        <div class="topbar__shortcuts-popover" role="region" aria-label={$t("Shortcuts_Title")}>
          <div class="topbar__shortcuts-title">{$t("Shortcuts_Title")}</div>
          <GameShortcutBar platformName="Riot Games" />
        </div>
      {/if}
    </div>

    <button
      type="button"
      class="tb-icon-btn"
      aria-label={$t("Title_Settings")}
      use:tooltip={$t("Title_Settings")}
      on:click={() => openSettingsDrawer("general")}
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <circle cx="12" cy="12" r="3" />
        <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.604.852.997 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z" />
      </svg>
    </button>

    <span class="topbar__divider" aria-hidden="true"></span>

    <div class="topbar__win-controls">
      <button
        type="button"
        class="win-ctrl"
        aria-label={$t("Aria_WindowMinimise")}
        on:click={() => Window.Minimise()}
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
          <path d="M3 8h10" stroke-linecap="round" />
        </svg>
      </button>
      <button
        type="button"
        class="win-ctrl"
        aria-label={maximised ? $t("Aria_WindowRestore") : $t("Aria_WindowMaximise")}
        on:click={() => Window.ToggleMaximise()}
      >
        {#if maximised}
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">
            <rect x="3.5" y="5" width="7.5" height="7.5" rx="1" />
            <path d="M5.5 5V3.5h7v7H11" />
          </svg>
        {:else}
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true">
            <rect x="3.5" y="3.5" width="9" height="9" rx="1" />
          </svg>
        {/if}
      </button>
      <button
        type="button"
        class="win-ctrl win-ctrl--close"
        aria-label={$t("Aria_WindowClose")}
        on:click={() => Window.Close()}
      >
        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
          <path d="M4 4l8 8M12 4l-8 8" stroke-linecap="round" />
        </svg>
      </button>
    </div>
  </div>
</header>

{#if isActionBusy && statusText}
  <div class="floating-status" role="status" aria-live="polite">
    <span class="floating-status__spinner" aria-hidden="true"></span>
    <span class="floating-status__text">{statusText}</span>
  </div>
{/if}

<style lang="scss">
  .topbar {
    height: var(--topbar-height);
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 0 12px 0 16px;
    background: var(--bg-surface);
    border-bottom: 1px solid var(--border-subtle);
    position: relative;
    z-index: 40;
  }

  .topbar__left {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }

  .topbar__brand {
    display: flex;
    align-items: center;
    gap: 9px;
    flex-shrink: 0;
  }

  .topbar__logo {
    width: 26px;
    height: 26px;
    border-radius: 7px;
    flex-shrink: 0;
  }

  .topbar__title {
    font-size: 15px;
    font-weight: 700;
    letter-spacing: 0.02em;
    color: var(--text-primary);
  }

  .topbar__ver {
    height: 20px;
    padding: 0 7px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border-subtle);
    background: var(--bg-surface-elevated);
    color: var(--text-secondary);
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    line-height: 1;
    display: inline-flex;
    align-items: center;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);

    &:hover {
      background: var(--accent-soft);
      border-color: var(--accent-border);
      color: var(--text-primary);
    }
  }

  .floating-status {
    position: fixed;
    left: 50%;
    bottom: 18px;
    transform: translateX(-50%);
    z-index: 90;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    max-width: min(420px, 88vw);
    padding: 8px 16px;
    border-radius: var(--radius-pill);
    background: var(--bg-surface-elevated);
    border: 1px solid var(--accent-border);
    box-shadow: var(--shadow-popover);
    color: var(--text-primary);
    font-size: var(--text-sm);
    font-weight: 500;
    pointer-events: none;
  }

  .floating-status__text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .floating-status__spinner {
    width: 13px;
    height: 13px;
    border-radius: 50%;
    border: 2px solid rgba(255, 255, 255, 0.25);
    border-top-color: var(--accent);
    animation: spin 0.7s linear infinite;
    flex-shrink: 0;
  }

  .topbar__search {
    flex: 1 1 150px;
    max-width: 260px;
    min-width: 120px;
    position: relative;
    display: flex;
    align-items: center;
  }

  .topbar__search-icon {
    position: absolute;
    left: 11px;
    width: 15px;
    height: 15px;
    color: var(--text-muted);
    pointer-events: none;
  }

  .topbar__search-input {
    width: 100%;
    height: 36px;
    padding: 0 54px 0 34px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border-default);
    background: var(--bg-input);
    color: var(--text-primary);
    font-size: var(--text-sm);
    transition: border-color var(--dur-fast) var(--ease-out), background var(--dur-fast) var(--ease-out);

    &::placeholder {
      color: var(--text-muted);
    }

    &:hover {
      border-color: var(--border-strong);
    }

    &:focus {
      outline: none;
      border-color: var(--accent);
      box-shadow: 0 0 0 3px var(--accent-soft);
    }

    &::-webkit-search-cancel-button {
      display: none;
    }
  }

  .topbar__search-clear {
    position: absolute;
    right: 6px;
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--text-secondary);
    display: grid;
    place-items: center;
    cursor: pointer;

    svg {
      width: 14px;
      height: 14px;
    }

    &:hover {
      background: var(--bg-surface-hover);
      color: var(--text-primary);
    }
  }

  .topbar__kbd {
    position: absolute;
    right: 8px;
    padding: 2px 6px;
    border-radius: 5px;
    border: 1px solid var(--border-default);
    background: var(--bg-surface);
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 10px;
    pointer-events: none;
  }

  .topbar__right {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }

  .tb-btn {
    height: 36px;
    padding: 0 12px;
    border-radius: var(--radius-md);
    font-size: var(--text-sm);
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
    border: 1px solid transparent;
    transition: background var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out), transform var(--dur-fast) var(--ease-out);

    svg {
      width: 15px;
      height: 15px;
      flex-shrink: 0;
      fill: none !important;
      stroke: currentColor;
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }

  .tb-btn--primary {
    background: var(--accent);
    color: var(--on-accent);

    &:hover:not(:disabled) {
      background: var(--accent-hover);
    }
    &:active:not(:disabled) {
      background: var(--accent-active);
    }
  }

  .tb-btn--secondary {
    background: var(--bg-surface-elevated);
    color: var(--text-primary);
    border-color: var(--border-default);

    &:hover:not(:disabled) {
      background: var(--bg-surface-hover);
      border-color: var(--border-strong);
    }
  }

  .tb-icon-btn {
    width: 36px;
    height: 36px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border-subtle);
    background: transparent;
    color: var(--text-secondary);
    display: grid;
    place-items: center;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);

    svg {
      width: 17px;
      height: 17px;
      fill: none !important;
      stroke: currentColor;
    }

    &:hover,
    &--active {
      background: var(--bg-surface-elevated);
      color: var(--text-primary);
      border-color: var(--border-default);
    }
  }

  .topbar__shortcuts-wrap {
    position: relative;
  }

  .topbar__shortcuts-popover {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    min-width: 240px;
    padding: 12px;
    border-radius: var(--radius-lg);
    background: var(--bg-surface-elevated);
    border: 1px solid var(--border-default);
    box-shadow: var(--shadow-popover);
    z-index: 80;
  }

  .topbar__shortcuts-title {
    font-size: var(--text-xs);
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--text-secondary);
    margin-bottom: 8px;
  }

  .topbar__divider {
    width: 1px;
    height: 20px;
    background: var(--border-subtle);
    margin: 0 2px;
  }

  .topbar__win-controls {
    display: flex;
    align-items: center;
    gap: 2px;
  }

  .win-ctrl {
    width: 32px;
    height: 32px;
    border: none;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-secondary);
    display: grid;
    place-items: center;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);

    svg {
      width: 14px;
      height: 14px;
    }

    &:hover {
      background: var(--bg-surface-hover);
      color: var(--text-primary);
    }

    &--close:hover {
      background: var(--window-close-hover);
      color: #ffffff;
    }
  }

  @media (max-width: 640px) {
    .tb-btn span {
      display: none;
    }
    .tb-btn {
      padding: 0 10px;
    }
  }

  @media (max-width: 860px) {
    .topbar__kbd {
      display: none;
    }
    .topbar__search-input {
      padding-right: 30px;
    }
  }
</style>
