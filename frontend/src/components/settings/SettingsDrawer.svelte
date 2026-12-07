<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import { fly, fade } from "svelte/transition";
  import { cubicOut } from "svelte/easing";
  import { t } from "../../stores/i18n";
  import { settingsDrawer, closeSettingsDrawer, setSettingsTab, type SettingsTab } from "../../stores/settingsDrawer";
  import { offlineMode, setUserOfflineMode } from "../../stores/offlineMode";
  import { securityStatus, loadSecurityStatus, setAppPassword, removeAppPassword } from "../../stores/security";
  import { openConfirm, openPasswordSetupModal, openPrompt } from "../../stores/modal";
  import { pushToast } from "../../stores/toast";
  import { checkForUpdatesManually } from "../../lib/checkForUpdates";
  import { formatToastWithError } from "../../lib/formatWailsError";
  import * as PlatformService from "../../../bindings/github.com/equalignorecase/Smurfy/internal/platform/platformservice.js";
  import type { PlatformSettings as PlatformSettingsModel } from "../../../bindings/github.com/equalignorecase/Smurfy/internal/platform/models.js";
  import LanguageSettings from "../LanguageSettings.svelte";
  import PlatformSettingsGenericSection from "./PlatformSettingsGenericSection.svelte";
  import SettingsGroup from "./SettingsGroup.svelte";
  import SettingsToggle from "./SettingsToggle.svelte";
  import HelpAboutModalBody from "../modals/HelpAboutModalBody.svelte";

  const RIOT_PLATFORM = "Riot Games";

  let riotSettings: PlatformSettingsModel | null = null;
  let riotLoadError = "";
  let hasDesktopShortcut = false;
  let trayMinimise = false;
  let trayStartMin = false;
  let updateChecking = false;
  let securityBusy = false;

  $: isOpen = $settingsDrawer.open;
  $: activeTab = $settingsDrawer.tab;

  $: if (isOpen) {
    void loadDrawerData();
  }

  async function loadDrawerData(): Promise<void> {
    riotLoadError = "";
    try {
      const [ps, exitTray, startTray] = await Promise.all([
        PlatformService.GetPlatformSettings(RIOT_PLATFORM),
        PlatformService.GetExitToTray(),
        PlatformService.GetStartTrayWithWindows(),
      ]);
      riotSettings = ps;
      trayMinimise = exitTray;
      trayStartMin = startTray;
      await loadSecurityStatus();
    } catch (e) {
      riotLoadError = e instanceof Error ? e.message : String(e);
    }
  }

  async function saveRiotSettings(): Promise<void> {
    if (!riotSettings) return;
    try {
      await PlatformService.SavePlatformSettings(RIOT_PLATFORM, riotSettings);
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_SaveFailed"), e), duration: 6000 });
    }
  }

  async function toggleTrayMinimise(): Promise<void> {
    trayMinimise = !trayMinimise;
    try {
      await PlatformService.SetExitToTray(trayMinimise);
    } catch (e) {
      trayMinimise = !trayMinimise;
      pushToast({ type: "error", message: formatToastWithError($t("Toast_SaveFailed"), e), duration: 6000 });
    }
  }

  async function toggleTrayStartMin(): Promise<void> {
    trayStartMin = !trayStartMin;
    try {
      await PlatformService.SetStartTrayWithWindows(trayStartMin);
    } catch (e) {
      trayStartMin = !trayStartMin;
      pushToast({ type: "error", message: formatToastWithError($t("Toast_SaveFailed"), e), duration: 6000 });
    }
  }

  async function toggleOffline(): Promise<void> {
    await setUserOfflineMode(!$offlineMode);
  }

  async function onCheckUpdates(): Promise<void> {
    if (updateChecking) return;
    updateChecking = true;
    try {
      await checkForUpdatesManually();
    } finally {
      updateChecking = false;
    }
  }

  async function onOpenDataFolder(): Promise<void> {
    try {
      await PlatformService.OpenUserDataFolder();
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_Failed"), e), duration: 6000 });
    }
  }

  async function onPickRiotExe(): Promise<void> {
    try {
      const current = await PlatformService.ResolvePlatformExeFullPath(RIOT_PLATFORM).catch(() => "");
      const next = await openPrompt({
        title: $t("Button_PickRiotExe"),
        body: "RiotClientServices.exe",
        initialValue: current,
      });
      if (next && next.trim()) {
        await PlatformService.SetPlatformExePath(RIOT_PLATFORM, next.trim());
        riotSettings = await PlatformService.GetPlatformSettings(RIOT_PLATFORM);
        pushToast({ type: "success", message: $t("Toast_Saved"), duration: 3000 });
      }
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_SaveFailed"), e), duration: 6000 });
    }
  }

  async function onResetRiot(): Promise<void> {
    const ok = await openConfirm({
      title: $t("Modal_Title_ResetSettings"),
      body: `<p>${$t("Modal_Body_ResetSettings")}</p>`,
      style: "yesno",
    });
    if (!ok) return;
    try {
      await PlatformService.ResetPlatformSettings(RIOT_PLATFORM);
      riotSettings = await PlatformService.GetPlatformSettings(RIOT_PLATFORM);
      pushToast({ type: "success", message: $t("Toast_SettingsReset"), duration: 3500 });
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_Failed"), e), duration: 6000 });
    }
  }

  async function onSetPassword(): Promise<void> {
    if (securityBusy) return;
    const pw = await openPasswordSetupModal({
      title: $t("Security_SetPassword"),
      confirmLabel: $t("Button_Save"),
    });
    if (!pw) return;
    securityBusy = true;
    try {
      await setAppPassword(pw);
      pushToast({ type: "success", message: $t("Security_PasswordSet"), duration: 4000 });
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_Failed"), e), duration: 6000 });
    } finally {
      securityBusy = false;
    }
  }

  async function onChangePassword(): Promise<void> {
    if (securityBusy) return;
    const next = await openPasswordSetupModal({
      title: $t("Security_NewPassword"),
      confirmLabel: $t("Button_Save"),
    });
    if (!next) return;
    securityBusy = true;
    try {
      await setAppPassword(next);
      pushToast({ type: "success", message: $t("Security_PasswordChanged"), duration: 4000 });
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_Failed"), e), duration: 6000 });
    } finally {
      securityBusy = false;
    }
  }

  async function onRemovePassword(): Promise<void> {
    if (securityBusy) return;
    const current = await openPrompt({
      title: $t("Security_RemovePassword"),
      body: $t("Security_EnterCurrentPassword"),
      inputType: "password",
    });
    if (!current) return;
    securityBusy = true;
    try {
      await removeAppPassword(current);
      pushToast({ type: "success", message: $t("Security_PasswordRemoved"), duration: 4000 });
    } catch (e) {
      pushToast({ type: "error", message: formatToastWithError($t("Toast_Failed"), e), duration: 6000 });
    } finally {
      securityBusy = false;
    }
  }

  function onKeyDown(e: KeyboardEvent) {
    if (isOpen && e.key === "Escape") {
      e.stopPropagation();
      closeSettingsDrawer();
    }
  }

  const tabs: { id: SettingsTab; labelKey: string }[] = [
    { id: "general", labelKey: "Settings_Tab_General" },
    { id: "riot", labelKey: "Settings_Tab_Riot" },
    { id: "security", labelKey: "Settings_Tab_Security" },
    { id: "about", labelKey: "Settings_Tab_About" },
  ];

  onMount(() => {
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  });

  onDestroy(() => {
    window.removeEventListener("keydown", onKeyDown);
  });
</script>

{#if isOpen}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <!-- svelte-ignore a11y-no-static-element-interactions -->
  <div
    class="drawer-backdrop"
    transition:fade={{ duration: 150 }}
    on:click|self={closeSettingsDrawer}
  >
    <aside
      class="drawer"
      role="dialog"
      aria-modal="true"
      aria-label={$t("Title_Settings")}
      transition:fly={{ x: 40, duration: 180, easing: cubicOut }}
    >
      <header class="drawer__header">
        <h2 class="drawer__title">{$t("Title_Settings")}</h2>
        <button
          type="button"
          class="drawer__close"
          aria-label={$t("Aria_WindowClose")}
          on:click={closeSettingsDrawer}
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
          </svg>
        </button>
      </header>

      <div class="drawer__tabs" role="tablist">
        {#each tabs as tab}
          <button
            type="button"
            role="tab"
            class="drawer__tab"
            class:drawer__tab--active={activeTab === tab.id}
            aria-selected={activeTab === tab.id}
            on:click={() => setSettingsTab(tab.id)}
          >
            {$t(tab.labelKey)}
          </button>
        {/each}
      </div>

      <div class="drawer__content">
        {#if activeTab === "general"}
          <div class="drawer__section">
            <LanguageSettings />
          </div>

          <SettingsGroup title={$t("Settings_Tab_General")}>
            <div class="drawer__stack">
              <SettingsToggle
                id="set-tray-min"
                checked={trayMinimise}
                label={$t("Settings_TrayMinimizeToTray")}
                on:change={toggleTrayMinimise}
              />
              <SettingsToggle
                id="set-tray-start"
                checked={trayStartMin}
                label={$t("Settings_TrayStartMinimized")}
                on:change={toggleTrayStartMin}
              />
              <SettingsToggle
                id="set-offline"
                checked={$offlineMode}
                label={$t("Settings_OfflineMode")}
                on:change={toggleOffline}
              />
            </div>
          </SettingsGroup>

          <div class="drawer__actions-row">
            <button type="button" class="drawer__btn" on:click={onOpenDataFolder}>
              {$t("Button_OpenDataFolder")}
            </button>
            <button
              type="button"
              class="drawer__btn drawer__btn--primary"
              disabled={updateChecking || $offlineMode}
              on:click={onCheckUpdates}
            >
              {updateChecking ? $t("Status_CheckingUpdates") : $t("Button_CheckUpdates")}
            </button>
          </div>

        {:else if activeTab === "riot"}
          {#if riotLoadError}
            <p class="drawer__error">{riotLoadError}</p>
          {:else if riotSettings}
            <PlatformSettingsGenericSection
              name={RIOT_PLATFORM}
              genericPS={riotSettings}
              {hasDesktopShortcut}
              closingMethodUiLocked={false}
              on:save={saveRiotSettings}
            />
            <div class="drawer__actions-row">
              <button type="button" class="drawer__btn" on:click={onPickRiotExe}>
                {$t("Button_PickRiotExe")}
              </button>
              <button type="button" class="drawer__btn drawer__btn--danger" on:click={onResetRiot}>
                {$t("Button_ResetSettings")}
              </button>
            </div>
          {/if}

        {:else if activeTab === "security"}
          <SettingsGroup title={$t("Settings_Tab_Security")}>
            <p class="drawer__desc">{$t("Security_AppLockDescription")}</p>
            <div class="drawer__actions-row">
              {#if $securityStatus.passwordConfigured}
                <button type="button" class="drawer__btn" disabled={securityBusy} on:click={onChangePassword}>
                  {$t("Security_ChangePassword")}
                </button>
                <button type="button" class="drawer__btn drawer__btn--danger" disabled={securityBusy} on:click={onRemovePassword}>
                  {$t("Security_RemovePassword")}
                </button>
              {:else}
                <button type="button" class="drawer__btn drawer__btn--primary" disabled={securityBusy} on:click={onSetPassword}>
                  {$t("Security_SetPassword")}
                </button>
              {/if}
            </div>
          </SettingsGroup>

        {:else if activeTab === "about"}
          <div class="drawer__about">
            <HelpAboutModalBody />
          </div>
        {/if}
      </div>
    </aside>
  </div>
{/if}

<style lang="scss">
  .drawer-backdrop {
    position: fixed;
    inset: 0;
    background: var(--bg-overlay);
    backdrop-filter: blur(4px);
    z-index: 120;
    display: flex;
    justify-content: flex-end;
  }

  .drawer {
    width: min(520px, 92vw);
    height: 100%;
    background: var(--bg-surface);
    border-left: 1px solid var(--border-default);
    box-shadow: var(--shadow-popover);
    display: flex;
    flex-direction: column;
  }

  .drawer__header {
    height: 56px;
    padding: 0 18px 0 22px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .drawer__title {
    margin: 0;
    font-size: 16px;
    font-weight: 700;
    color: var(--text-primary);
  }

  .drawer__close {
    width: 34px;
    height: 34px;
    border-radius: var(--radius-md);
    border: 1px solid transparent;
    background: transparent;
    color: var(--text-secondary);
    display: grid;
    place-items: center;
    cursor: pointer;

    svg {
      width: 18px;
      height: 18px;
    }

    &:hover {
      background: var(--bg-surface-hover);
      color: var(--text-primary);
    }
  }

  .drawer__tabs {
    display: flex;
    gap: 4px;
    padding: 10px 18px;
    border-bottom: 1px solid var(--border-subtle);
    flex-shrink: 0;
  }

  .drawer__tab {
    flex: 1 1 0;
    height: 34px;
    border: 1px solid transparent;
    border-radius: var(--radius-md);
    background: transparent;
    color: var(--text-secondary);
    font-size: var(--text-sm);
    font-weight: 600;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);

    &:hover {
      background: var(--bg-surface-elevated);
      color: var(--text-primary);
    }

    &--active {
      background: var(--accent-soft);
      border-color: var(--accent-border);
      color: #ffffff;
    }
  }

  .drawer__content {
    flex: 1 1 auto;
    overflow-y: auto;
    padding: 18px 22px 28px;
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .drawer__stack {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .drawer__desc {
    margin: 0 0 14px;
    font-size: var(--text-sm);
    color: var(--text-secondary);
    line-height: 1.5;
  }

  .drawer__actions-row {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    margin-top: 6px;
  }

  .drawer__btn {
    height: 38px;
    padding: 0 14px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border-default);
    background: var(--bg-surface-elevated);
    color: var(--text-primary);
    font-size: var(--text-sm);
    font-weight: 600;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);

    &:hover:not(:disabled) {
      background: var(--bg-surface-hover);
      border-color: var(--border-strong);
    }

    &--primary {
      background: var(--accent);
      border-color: var(--accent);
      color: var(--on-accent);

      &:hover:not(:disabled) {
        background: var(--accent-hover);
      }
    }

    &--danger {
      background: var(--status-danger-soft);
      border-color: rgba(239, 68, 68, 0.4);
      color: #fca5a5;

      &:hover:not(:disabled) {
        background: rgba(239, 68, 68, 0.25);
        color: #ffffff;
      }
    }

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }

  .drawer__error {
    margin: 0;
    padding: 10px 12px;
    border-radius: var(--radius-md);
    background: var(--status-danger-soft);
    color: #fca5a5;
    font-size: var(--text-sm);
  }
</style>
