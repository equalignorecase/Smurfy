<script lang="ts">
  export let label = "";
  export let onClick: (ev: Event) => void = () => {};
  export let disabled = false;
</script>

<button
  type="button"
  class="tag-filter-more"
  class:tag-filter-more--disabled={disabled}
  title={label}
  aria-label={label}
  on:click={disabled ? undefined : onClick}
  {disabled}
>
  <svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
    <path d="M4 6h16M7 12h10M10 18h4" stroke-linecap="round" />
  </svg>
</button>

<style lang="scss">
  .tag-filter-more {
    height: 30px;
    width: 30px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--border-subtle);
    background: var(--bg-surface);
    color: var(--text-secondary);
    display: grid;
    place-items: center;
    cursor: pointer;
    flex-shrink: 0;
    transition: background var(--dur-fast) var(--ease-out), color var(--dur-fast) var(--ease-out);

    &:hover:not(:disabled) {
      background: var(--bg-surface-hover);
      color: var(--text-primary);
      border-color: var(--border-default);
    }

    &--disabled {
      opacity: 0.45;
      cursor: not-allowed;
    }
  }
</style>
