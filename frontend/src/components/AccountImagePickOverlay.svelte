<script lang="ts">
  import { modalFocus } from "../lib/modalFocus";
  import * as PlatformService from "../../bindings/github.com/equalignorecase/Smurfy/internal/platform/platformservice.js";
  import { t } from "../stores/i18n";
  import {
    AVATAR_PALETTE,
    avatarColorOverrides,
    getAvatarInitials,
    randomizeAvatarColor,
    resolveAvatarPalette,
    setAvatarColor,
  } from "../lib/avatarColors";

  /** When true, overlay is shown */
  export let open = false;
  /** Account unique ID for avatar color persistence */
  export let accountId = "";
  /** Account display name for copy */
  export let accountDisplayName = "";
  /** Show "Remove image" when current avatar is user-set */
  export let showRemoveButton = false;
  export let onClose: () => void;
  export let onApplyPath: (path: string) => Promise<void>;
  export let onRemoveManual: () => Promise<void>;

  let busy = false;
  let closeButtonEl: HTMLButtonElement | undefined;
  let panelEl: HTMLDivElement | undefined;

  function close(): void {
    if (busy) {
      return;
    }
    onClose();
  }

  async function onPickClick(): Promise<void> {
    if (busy) {
      return;
    }
    busy = true;
    try {
      const path = await PlatformService.PickProfileImageFile();
      const p = String(path ?? "").trim();
      if (!p) {
        return;
      }
      await onApplyPath(p);
      onClose();
    } catch {
      /* user cancelled or dialog error — stay open */
    } finally {
      busy = false;
    }
  }

  async function onRemoveClick(): Promise<void> {
    if (busy || !showRemoveButton) {
      return;
    }
    busy = true;
    try {
      await onRemoveManual();
      onClose();
    } finally {
      busy = false;
    }
  }

  $: currentPalette = resolveAvatarPalette(accountId, accountDisplayName, $avatarColorOverrides);
  $: initials = getAvatarInitials(accountDisplayName);

  async function onPickSwatch(index: number): Promise<void> {
    if (busy || !accountId) return;
    setAvatarColor(accountId, index);
    if (showRemoveButton) {
      busy = true;
      try {
        await onRemoveManual();
      } finally {
        busy = false;
      }
    }
  }

  async function onRandomizeColor(): Promise<void> {
    if (busy || !accountId) return;
    randomizeAvatarColor(accountId, accountDisplayName);
    if (showRemoveButton) {
      busy = true;
      try {
        await onRemoveManual();
      } finally {
        busy = false;
      }
    }
  }
</script>

{#if open}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <!-- svelte-ignore a11y-no-static-element-interactions -->
  <!-- `self`: only backdrop clicks — panel/X/button children don't bubble as same target -->
  <div
    class="acc-img-overlay"
    use:modalFocus={{ initialFocus: () => panelEl, onEscape: close }}
    role="presentation"
    on:click|self={close}
  >
    <button
      bind:this={closeButtonEl}
      type="button"
      class="acc-img-overlay__x"
      aria-label={$t("Button_Close")}
      on:click={close}
      >&times;</button
    >
    <div
      bind:this={panelEl}
      class="acc-img-overlay__panel"
      role="dialog"
      aria-modal="true"
      aria-labelledby="acc-img-overlay-title"
      tabindex="-1"
    >
      <h2 id="acc-img-overlay-title" class="acc-img-overlay__title">
        {$t("Overlay_ProfileImageTitle")}
      </h2>
      <p class="acc-img-overlay__hint">
        {$t("Overlay_ProfileImageHint", { name: accountDisplayName || "—" })}
      </p>
      <div class="acc-img-overlay__color-box">
        <div class="acc-img-overlay__color-top">
          <div class="acc-img-overlay__preview" style="background: {currentPalette.bg};" aria-hidden="true">
            {initials}
          </div>
          <div class="acc-img-overlay__color-meta">
            <span class="acc-img-overlay__color-label">{$t("Avatar_ColorSection")}</span>
            <button
              type="button"
              class="acc-img-overlay__rand-btn"
              disabled={busy}
              on:click={() => void onRandomizeColor()}
            >
              {$t("Avatar_RandomizeColor")}
            </button>
          </div>
        </div>
        <div class="acc-img-overlay__swatches" role="group" aria-label={$t("Avatar_ColorSection")}>
          {#each AVATAR_PALETTE as item, idx (item.id)}
            <button
              type="button"
              class="acc-img-overlay__swatch"
              class:acc-img-overlay__swatch--active={currentPalette.id === item.id}
              style="background: {item.bg};"
              aria-label={item.id}
              disabled={busy}
              on:click={() => void onPickSwatch(idx)}
            ></button>
          {/each}
        </div>
      </div>

      <!-- svelte-ignore a11y-click-events-have-key-events -->
      <button
        type="button"
        class="acc-img-overlay__dropzone"
        disabled={busy}
        on:click={() => void onPickClick()}
      >
        <span class="acc-img-overlay__dropicon" aria-hidden="true">
          <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="48" height="48"
            ><path
              fill="currentColor"
              d="M5 20h14v-2H5v2zM19 9h-4V3H9v6H5l7 7 7-7z"
            /></svg
          >
        </span>
        <span class="acc-img-overlay__cta">{$t("Overlay_ProfileImageClickToBrowse")}</span>
      </button>
      {#if showRemoveButton}
        <button type="button" class="acc-img-overlay__remove" disabled={busy} on:click={() => void onRemoveClick()}>
          {$t("Context_RemoveProfileImage")}
        </button>
      {/if}
    </div>
  </div>
{/if}

<style lang="scss">
  .acc-img-overlay__color-box {
    width: 100%;
    padding: 12px 14px;
    border-radius: var(--radius-md);
    background: var(--bg-canvas);
    border: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    gap: 12px;
    margin-bottom: 12px;
  }

  .acc-img-overlay__color-top {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .acc-img-overlay__preview {
    width: 44px;
    height: 44px;
    border-radius: 11px;
    display: grid;
    place-items: center;
    font-size: 16px;
    font-weight: 700;
    color: #ffffff;
    flex-shrink: 0;
    border: 1px solid rgba(255, 255, 255, 0.16);
  }

  .acc-img-overlay__color-meta {
    flex: 1 1 auto;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .acc-img-overlay__color-label {
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--text-primary);
  }

  .acc-img-overlay__rand-btn {
    height: 32px;
    padding: 0 12px;
    border-radius: var(--radius-sm);
    border: 1px solid var(--accent-border);
    background: var(--accent-soft);
    color: #ffffff;
    font-size: var(--text-xs);
    font-weight: 600;
    cursor: pointer;

    &:hover:not(:disabled) {
      background: var(--accent);
    }
  }

  .acc-img-overlay__swatches {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .acc-img-overlay__swatch {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    border: 2px solid transparent;
    cursor: pointer;
    transition: transform 120ms ease, border-color 120ms ease;

    &:hover {
      transform: scale(1.1);
    }

    &--active {
      border-color: #ffffff;
      box-shadow: 0 0 0 2px var(--bg-canvas);
    }
  }
</style>
