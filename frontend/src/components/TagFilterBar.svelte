<script lang="ts">
  import { collapse, DUR } from "../lib/animation";

  export let label = "";
  export let onClick: (ev: Event) => void = () => {};
  export let disabled = false;
</script>

<!-- The bar only exists while a tag filter is active, and it sits directly above
     the account grid: collapsing its height moves the grid instead of jolting it. -->
<button
  type="button"
  class="tag-filter-bar"
  class:tag-filter-bar--disabled={disabled}
  on:click={disabled ? undefined : onClick}
  disabled={disabled}
  transition:collapse={{ duration: DUR.normal }}
>
  <span class="tag-filter-bar__label">{label}</span>
  <span class="tag-filter-bar__icon" aria-hidden="true">
    <svg
      xmlns="http://www.w3.org/2000/svg"
      viewBox="0 0 24 24"
      width="18"
      height="18"
      fill="currentColor"
    >
      <path d="M10 18h4v-2h-4v2zM3 6v2h18V6H3zm3 7h12v-2H6v2z" />
    </svg>
  </span>
</button>

<style lang="scss">
  .tag-filter-bar {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    margin: 0 0 0.75rem;
    padding: 8px 12px;
    border: 1px solid var(--shell-line, transparent);
    border-radius: 9px;
    background: var(--shell-raised, var(--surface-row-dark));
    color: var(--whiteSecondary);
    font: inherit;
    cursor: pointer;
    box-sizing: border-box;
    box-shadow: none;
    transition:
      border-color 160ms cubic-bezier(0.22, 1, 0.36, 1),
      background-color 160ms cubic-bezier(0.22, 1, 0.36, 1);

    &:hover:not(:disabled) {
      border-color: color-mix(in srgb, var(--accent) 45%, var(--shell-line, transparent));
      background: var(--shell-selected, var(--surface-row-dark));
    }

    &:active:not(:disabled) {
      border-color: var(--accent);
    }
  }

  .tag-filter-bar--disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .tag-filter-bar__label {
    flex: 1;
    text-align: start;
    font-size: 13px;
    font-weight: 500;
  }

  .tag-filter-bar__icon {
    display: flex;
    flex-shrink: 0;
    color: var(--shell-muted, currentColor);
  }
</style>
