<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { t } from "../stores/i18n";
  import type { TagDefRow } from "../lib/accountTagsContext";
  import type { AccountViewMode } from "../stores/workspaceUi";
  import {
    avatarColorOverrides,
    getAvatarInitials,
    resolveAvatarPalette,
  } from "../lib/avatarColors";

  export let id: string;
  export let displayName: string;
  export let imageUrl: string = "";
  export let fallbackUrl: string = "/img/BasicDefault.webp";
  export let isLive: boolean = false;
  export let isBroken: boolean = false;
  export let isSelected: boolean = false;
  export let isBusy: boolean = false;
  export let isSwitchingThis: boolean = false;
  export let note: string = "";
  export let lastUsed: string = "";
  export let tags: TagDefRow[] = [];
  export let viewMode: AccountViewMode = "grid";

  const dispatch = createEventDispatcher<{
    select: { id: string };
    switch: { id: string };
    menu: { id: string; x: number; y: number };
  }>();

  let imgFailed = false;
  $: if (imageUrl) imgFailed = false;
  $: hasCustomImg = !imgFailed && Boolean(imageUrl) && imageUrl !== fallbackUrl && !imageUrl.startsWith(fallbackUrl + "?");
  $: avatarPalette = resolveAvatarPalette(id, displayName, $avatarColorOverrides);
  $: avatarInitials = getAvatarInitials(displayName);

  function onMenuButtonClick(e: MouseEvent) {
    e.stopPropagation();
    const btn = e.currentTarget as HTMLElement;
    const r = btn.getBoundingClientRect();
    dispatch("menu", { id, x: r.left, y: r.bottom + 4 });
  }

  function onSwitchClick(e: MouseEvent) {
    e.stopPropagation();
    dispatch("switch", { id });
  }
</script>

<div
  class="acc-card"
  class:acc-card--list={viewMode === "list"}
  class:acc-card--live={isLive}
  class:acc-card--selected={isSelected}
  class:acc-card--broken={isBroken}
  data-account-id={id}
  role="button"
  tabindex="0"
  aria-label={displayName}
  on:click={() => dispatch("select", { id })}
  on:dblclick={() => dispatch("switch", { id })}
  on:keydown={(e) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      dispatch("switch", { id });
    }
  }}
>
  <div class="acc-card__avatar-wrap">
    {#if hasCustomImg}
      <img
        class="acc-card__avatar"
        src={imageUrl}
        alt={displayName}
        loading="lazy"
        draggable="false"
        on:error={() => (imgFailed = true)}
      />
    {:else}
      <div
        class="acc-card__avatar acc-card__avatar--initials"
        style="background: {avatarPalette.bg};"
        aria-hidden="true"
      >
        {avatarInitials}
      </div>
    {/if}
    {#if isLive}
      <span class="acc-card__live-dot" title={$t("Badge_ActiveSession")} aria-label={$t("Badge_ActiveSession")}></span>
    {/if}
  </div>

  <div class="acc-card__info">
    <div class="acc-card__header">
      <span class="acc-card__name" title={displayName}>{displayName}</span>
      {#if isLive}
        <span class="acc-card__badge acc-card__badge--live">{$t("Badge_ActiveSession")}</span>
      {/if}
      {#if isBroken}
        <span class="acc-card__badge acc-card__badge--warn" title={$t("Tooltip_SavedDataBroken")}>!</span>
      {/if}
    </div>

    {#if note}
      <div class="acc-card__note" title={note}>{note}</div>
    {/if}

    {#if tags.length > 0 || lastUsed}
      <div class="acc-card__meta">
        {#each tags.slice(0, 4) as tag (tag.id)}
          <span
            class="acc-card__tag"
            style={tag.color ? `--tag-color: ${tag.color};` : ""}
          >
            <span class="acc-card__tag-dot" aria-hidden="true"></span>
            {tag.name}
          </span>
        {/each}
        {#if tags.length > 4}
          <span class="acc-card__tag acc-card__tag--more">+{tags.length - 4}</span>
        {/if}
        {#if lastUsed}
          <span class="acc-card__last-used">{lastUsed}</span>
        {/if}
      </div>
    {/if}
  </div>

  <div class="acc-card__actions">
    <button
      type="button"
      class="acc-card__switch-btn"
      class:acc-card__switch-btn--live={isLive}
      disabled={isBusy}
      on:pointerdown|stopPropagation
      on:click={onSwitchClick}
    >
      {#if isSwitchingThis}
        <span class="acc-card__spinner" aria-hidden="true"></span>
      {/if}
      <span>{isLive ? $t("Button_Relaunch") : $t("Button_Switch")}</span>
    </button>

    <button
      type="button"
      class="acc-card__more-btn"
      aria-label={$t("Aria_AccountMenu")}
      on:pointerdown|stopPropagation
      on:click={onMenuButtonClick}
    >
      <svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
        <circle cx="5" cy="12" r="2" />
        <circle cx="12" cy="12" r="2" />
        <circle cx="19" cy="12" r="2" />
      </svg>
    </button>
  </div>
</div>

<style lang="scss">
  .acc-card {
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 14px;
    border-radius: var(--radius-lg);
    background: var(--bg-surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-card);
    cursor: pointer;
    transition:
      background var(--dur-fast) var(--ease-out),
      border-color var(--dur-fast) var(--ease-out),
      transform var(--dur-fast) var(--ease-out);

    &:hover {
      background: var(--bg-surface-elevated);
      border-color: var(--border-default);
      transform: translateY(-1px);
    }

    &--selected {
      border-color: var(--border-strong);
      background: var(--bg-surface-elevated);
    }

    &--live {
      border-color: var(--status-live-border);
      background: linear-gradient(160deg, rgba(34, 197, 94, 0.06) 0%, var(--bg-surface) 60%);
    }

    &--broken {
      border-color: rgba(245, 158, 11, 0.45);
    }
  }

  .acc-card--list {
    flex-direction: row;
    align-items: center;
    padding: 10px 14px;
    gap: 14px;

    &:hover {
      transform: none;
    }

    .acc-card__avatar {
      width: 40px;
      height: 40px;
      border-radius: 10px;
    }

    .acc-card__actions {
      margin-top: 0;
      padding-top: 0;
      border-top: none;
      width: auto;
      flex-shrink: 0;
    }
  }

  .acc-card__avatar-wrap {
    position: relative;
    width: fit-content;
    flex-shrink: 0;
  }

  .acc-card__avatar {
    width: 48px;
    height: 48px;
    border-radius: 12px;
    object-fit: cover;
    display: block;
    background: var(--bg-canvas);
    border: 1px solid var(--border-subtle);
  }

  .acc-card__avatar--initials {
    display: grid;
    place-items: center;
    font-size: 16px;
    font-weight: 700;
    letter-spacing: 0.04em;
    color: #ffffff;
    text-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
    border-color: rgba(255, 255, 255, 0.14);
  }

  .acc-card__live-dot {
    position: absolute;
    right: -2px;
    bottom: -2px;
    width: 13px;
    height: 13px;
    border-radius: 50%;
    background: var(--status-live);
    border: 2.5px solid var(--bg-surface);
  }

  .acc-card__info {
    flex: 1 1 auto;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .acc-card__header {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .acc-card__name {
    font-size: 15px;
    font-weight: 600;
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .acc-card__badge {
    flex-shrink: 0;
    font-size: 11px;
    font-weight: 600;
    padding: 2px 7px;
    border-radius: var(--radius-pill);

    &--live {
      background: var(--status-live-soft);
      color: #4ade80;
      border: 1px solid var(--status-live-border);
    }

    &--warn {
      background: var(--status-warn-soft);
      color: #fbbf24;
    }
  }

  .acc-card__note {
    font-size: var(--text-xs);
    color: var(--text-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .acc-card__meta {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 6px;
    margin-top: 2px;
  }

  .acc-card__tag {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 2px 8px;
    border-radius: var(--radius-pill);
    background: rgba(255, 255, 255, 0.06);
    border: 1px solid var(--border-subtle);
    color: var(--text-secondary);
    font-size: 11px;
    font-weight: 500;
  }

  .acc-card__tag-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: var(--tag-color, var(--accent));
  }

  .acc-card__last-used {
    font-size: 11px;
    color: var(--text-muted);
    margin-left: auto;
  }

  .acc-card__actions {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: auto;
    padding-top: 10px;
    border-top: 1px solid var(--border-subtle);
  }

  .acc-card__switch-btn {
    flex: 1 1 auto;
    height: 36px;
    padding: 0 14px;
    border-radius: var(--radius-md);
    border: 1px solid var(--accent-border);
    background: var(--accent-soft);
    color: #ffffff;
    font-size: var(--text-sm);
    font-weight: 600;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);

    &:hover:not(:disabled) {
      background: var(--accent);
      border-color: var(--accent);
    }

    &--live {
      background: rgba(255, 255, 255, 0.05);
      border-color: var(--border-default);
      color: var(--text-secondary);

      &:hover:not(:disabled) {
        background: var(--bg-surface-hover);
        color: var(--text-primary);
        border-color: var(--border-strong);
      }
    }

    &:disabled {
      opacity: 0.55;
      cursor: not-allowed;
    }
  }

  .acc-card__more-btn {
    width: 36px;
    height: 36px;
    flex-shrink: 0;
    border-radius: var(--radius-md);
    border: 1px solid var(--border-subtle);
    background: transparent;
    color: var(--text-secondary);
    display: grid;
    place-items: center;
    cursor: pointer;
    transition: background var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);

    svg {
      width: 16px;
      height: 16px;
    }

    &:hover {
      background: var(--bg-surface-hover);
      color: var(--text-primary);
      border-color: var(--border-default);
    }
  }

  .acc-card__spinner {
    width: 13px;
    height: 13px;
    border-radius: 50%;
    border: 2px solid rgba(255, 255, 255, 0.3);
    border-top-color: #ffffff;
    animation: spin 0.7s linear infinite;
  }
</style>
