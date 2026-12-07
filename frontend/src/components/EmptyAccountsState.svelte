<script lang="ts">
  import { createEventDispatcher } from "svelte";
  import { t } from "../stores/i18n";

  export let busy = false;

  const dispatch = createEventDispatcher<{
    saveCurrent: void;
    addNew: void;
  }>();
</script>

<div class="empty-state">
  <div class="empty-state__card">
    <div class="empty-state__icon" aria-hidden="true">
      <svg viewBox="0 0 48 48" fill="none">
        <rect x="4" y="4" width="40" height="40" rx="12" fill="rgba(255,70,85,0.14)" stroke="rgba(255,70,85,0.4)" stroke-width="1.5" />
        <path d="M24 15a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11zM15 33.5c0-3.5 4-5.5 9-5.5s9 2 9 5.5" stroke="#ff4655" stroke-width="2.2" stroke-linecap="round" />
      </svg>
    </div>

    <h2 class="empty-state__title">{$t("Empty_Title")}</h2>
    <p class="empty-state__subtitle">{$t("Empty_Subtitle")}</p>

    <ol class="empty-state__steps">
      <li>
        <span class="empty-state__step-num">1</span>
        <span>{$t("Empty_Step1")}</span>
      </li>
      <li>
        <span class="empty-state__step-num">2</span>
        <span>{$t("Empty_Step2")}</span>
      </li>
    </ol>

    <div class="empty-state__actions">
      <button
        type="button"
        class="empty-btn empty-btn--primary"
        disabled={busy}
        on:click={() => dispatch("saveCurrent")}
      >
        {$t("Button_SaveCurrent")}
      </button>
      <button
        type="button"
        class="empty-btn empty-btn--secondary"
        disabled={busy}
        on:click={() => dispatch("addNew")}
      >
        {$t("Button_AddNew")}
      </button>
    </div>
  </div>
</div>

<style lang="scss">
  .empty-state {
    flex: 1 1 auto;
    display: grid;
    place-items: center;
    padding: 32px 20px;
  }

  .empty-state__card {
    width: 100%;
    max-width: 440px;
    padding: 28px;
    border-radius: var(--radius-lg);
    background: var(--bg-surface);
    border: 1px solid var(--border-subtle);
    box-shadow: var(--shadow-card);
    text-align: center;
  }

  .empty-state__icon {
    display: inline-flex;
    margin-bottom: 14px;

    svg {
      width: 52px;
      height: 52px;
    }
  }

  .empty-state__title {
    margin: 0 0 6px;
    font-size: 18px;
    font-weight: 700;
    color: var(--text-primary);
  }

  .empty-state__subtitle {
    margin: 0 0 20px;
    font-size: var(--text-sm);
    color: var(--text-secondary);
  }

  .empty-state__steps {
    list-style: none;
    margin: 0 0 22px;
    padding: 14px 16px;
    border-radius: var(--radius-md);
    background: var(--bg-canvas);
    border: 1px solid var(--border-subtle);
    display: flex;
    flex-direction: column;
    gap: 10px;
    text-align: left;

    li {
      display: flex;
      align-items: center;
      gap: 10px;
      font-size: var(--text-sm);
      color: var(--text-primary);
    }
  }

  .empty-state__step-num {
    width: 22px;
    height: 22px;
    border-radius: 50%;
    background: var(--accent-soft);
    border: 1px solid var(--accent-border);
    color: var(--accent);
    font-size: 12px;
    font-weight: 700;
    display: grid;
    place-items: center;
    flex-shrink: 0;
  }

  .empty-state__actions {
    display: flex;
    gap: 10px;
    justify-content: center;
  }

  .empty-btn {
    height: 40px;
    padding: 0 18px;
    border-radius: var(--radius-md);
    font-size: var(--text-sm);
    font-weight: 600;
    cursor: pointer;
    border: 1px solid transparent;
    transition: background var(--dur-fast) var(--ease-out), border-color var(--dur-fast) var(--ease-out);

    &--primary {
      background: var(--accent);
      color: var(--on-accent);
      &:hover:not(:disabled) {
        background: var(--accent-hover);
      }
    }

    &--secondary {
      background: var(--bg-surface-elevated);
      border-color: var(--border-default);
      color: var(--text-primary);
      &:hover:not(:disabled) {
        background: var(--bg-surface-hover);
        border-color: var(--border-strong);
      }
    }

    &:disabled {
      opacity: 0.55;
      cursor: not-allowed;
    }
  }
</style>
