<script lang="ts">
  import { onMount } from "svelte";
  import { get } from "svelte/store";
  import { Events } from "@wailsio/runtime";
  import { applyAnimationClass } from "./lib/animationClass";
  import { installInputModalityTracking } from "./lib/inputModality";
  import { animationsEnabled, loadAnimationsEnabled } from "./stores/animationSettings";
  import TopBar from "./components/TopBar.svelte";
  import UpdateBar from "./components/UpdateBar.svelte";
  import Platform from "./pages/Platform.svelte";
  import SettingsDrawer from "./components/settings/SettingsDrawer.svelte";
  import AppModal from "./components/AppModal.svelte";
  import Toast from "./components/Toast.svelte";
  import FileDropOverlay from "./components/FileDropOverlay.svelte";
  import UserDataMoveOverlay from "./components/UserDataMoveOverlay.svelte";
  import AppLockOverlay from "./components/AppLockOverlay.svelte";
  import SecurityProgressOverlay from "./components/SecurityProgressOverlay.svelte";
  import ContextMenu from "./components/ContextMenu.svelte";
  import { route } from "./stores/nav";
  import { actionBarStatus } from "./stores/fileDrop";
  import { t } from "./stores/i18n";
  import { NotifyLaunchUpdateCheck } from "../bindings/github.com/equalignorecase/Smurfy/internal/platform/platformservice.js";
  import { pushToast } from "./stores/toast";
  import { formatToastWithError } from "./lib/formatWailsError";
  import { registerSvgRenderBridge } from "./lib/svgRenderBridge";
  import { activeModal, openConfirm } from "./stores/modal";
  import {
    listInterruptedRestores,
    loadSecurityStatus,
    repairInterruptedRestore,
    securityStatus,
    securityStatusLoaded,
  } from "./stores/security";
  import { applyUserDataMoveProgress } from "./stores/userDataMove";
  import { createControllerInputController } from "./lib/controllerInput";
  import { controllerSupportEnabled, loadControllerSupportEnabled } from "./stores/controllerSupport";
  import { preventUnmodifiedBrowserContextMenu } from "./lib/actions/contextMenu";
  import { escapeHtml } from "./lib/html";
  import { focusWorkspaceSearch } from "./stores/workspaceUi";
  import { openSettingsDrawer } from "./stores/settingsDrawer";

  let restoreRepairPromptOpen = false;
  let restoreRepairPromptDismissed = false;

  $: if (
    $securityStatusLoaded &&
    !$securityStatus.appLocked &&
    $securityStatus.interruptedRestorePending &&
    !$activeModal &&
    !restoreRepairPromptOpen &&
    !restoreRepairPromptDismissed
  ) {
    void promptInterruptedRestoreRepair();
  }

  async function promptInterruptedRestoreRepair(): Promise<void> {
    restoreRepairPromptOpen = true;
    try {
      const items = await listInterruptedRestores();
      if (items.length === 0) {
        restoreRepairPromptDismissed = true;
        return;
      }
      const listHtml = items
        .map((item) => `<li>${escapeHtml(item.platformKey)}: ${escapeHtml(item.displayName || item.uniqueId)}</li>`)
        .join("");
      const confirm = await openConfirm({
        title: get(t)("Modal_Title_InterruptedRestore"),
        body: `<p>${get(t)("Modal_Body_InterruptedRestore")}</p><ul>${listHtml}</ul>`,
        style: "yesno",
      });
      if (!confirm) {
        restoreRepairPromptDismissed = true;
        return;
      }
      await repairInterruptedRestore();
      pushToast({ type: "success", message: get(t)("Toast_InterruptedRestoreRepaired"), duration: 5000 });
    } catch (e) {
      pushToast({
        type: "error",
        message: formatToastWithError(get(t)("Toast_InterruptedRestoreFailed"), e),
        duration: 8000,
      });
    } finally {
      restoreRepairPromptOpen = false;
    }
  }

  function isEditableTarget(target: EventTarget | null): boolean {
    if (!(target instanceof HTMLElement)) return false;
    const tag = target.tagName;
    if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return true;
    return target.isContentEditable;
  }

  function handleWindowKeyDown(e: KeyboardEvent): void {
    if (get(securityStatus).appLocked || get(activeModal)) return;
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
      e.preventDefault();
      focusWorkspaceSearch();
      return;
    }
    if ((e.ctrlKey || e.metaKey) && e.key === ",") {
      e.preventDefault();
      openSettingsDrawer("general");
      return;
    }
    if (e.key === "/" && !e.ctrlKey && !e.metaKey && !e.altKey && !isEditableTarget(e.target)) {
      e.preventDefault();
      focusWorkspaceSearch();
    }
  }

  onMount(() => {
    route.set({ page: "platform", platformName: "Riot Games" });
    void loadAnimationsEnabled();
    void loadSecurityStatus();

    const offSvgBridge = registerSvgRenderBridge();
    const offInputModality = installInputModalityTracking();
    let cleanupAnimationsClass = () => {};
    const offAnimationsClass = animationsEnabled.subscribe((enabled) => {
      cleanupAnimationsClass();
      cleanupAnimationsClass = applyAnimationClass(enabled);
    });
    const controllerInput = createControllerInputController();
    const offControllerSupport = controllerSupportEnabled.subscribe((enabled) => {
      controllerInput.setEnabled(enabled);
    });
    void loadControllerSupportEnabled();

    const offToast = Events.On("toast", (ev) => {
      const payload = ev.data as { type?: string; title?: string; message?: string; duration?: number } | null;
      if (!payload) return;
      const tr = get(t);
      const rawMsg = payload.message || payload.title || "";
      const msg = rawMsg.startsWith("i18n:") ? tr(rawMsg.slice(5)) : rawMsg;
      const type = (payload.type === "error" || payload.type === "warning" || payload.type === "success")
        ? payload.type
        : "info";
      pushToast({ type, message: msg, duration: payload.duration ?? 5000 });
    });

    const resolveI18nStatus = (raw: string): string => {
      if (!raw.startsWith("i18n:")) return raw;
      const parts = raw.slice(5).split("\x1f");
      const key = parts[0] ?? "";
      const tr = get(t);
      if (parts.length === 1) return tr(key);
      if (parts.length === 2) return tr(key, { platform: parts[1] });
      const vars: Record<string, string> = {};
      for (let i = 1; i + 1 < parts.length; i += 2) {
        vars[parts[i]] = parts[i + 1];
      }
      return tr(key, vars);
    };

    const offActionStatus = Events.On("action-bar-status", (ev) => {
      const raw = typeof ev.data === "string" ? ev.data : "";
      actionBarStatus.set(resolveI18nStatus(raw));
    });

    const offUserDataMove = Events.On("user-data-move-progress", (ev) => {
      applyUserDataMoveProgress(ev.data as Parameters<typeof applyUserDataMoveProgress>[0]);
    });

    void NotifyLaunchUpdateCheck();
    window.addEventListener("keydown", handleWindowKeyDown);
    window.addEventListener("contextmenu", preventUnmodifiedBrowserContextMenu);

    return () => {
      offSvgBridge();
      offInputModality();
      offAnimationsClass();
      cleanupAnimationsClass();
      offControllerSupport();
      controllerInput.destroy();
      offToast();
      offActionStatus();
      offUserDataMove();
      window.removeEventListener("keydown", handleWindowKeyDown);
      window.removeEventListener("contextmenu", preventUnmodifiedBrowserContextMenu);
    };
  });
</script>

<div class="app-shell">
  <AppModal />
  <Toast />
  <FileDropOverlay />
  <UserDataMoveOverlay />
  <ContextMenu />
  <TopBar />
  <UpdateBar />
  <main id="app-main" class="app-main" tabindex="-1">
    <Platform name="Riot Games" />
  </main>
  <SettingsDrawer />
  <AppLockOverlay />
  <SecurityProgressOverlay />
</div>

<style lang="scss">
  .app-shell {
    display: flex;
    flex-direction: column;
    height: 100vh;
    width: 100vw;
    overflow: hidden;
    background: var(--bg-canvas);
    color: var(--text-primary);
  }

  .app-main {
    flex: 1 1 auto;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    outline: none;
  }
</style>
