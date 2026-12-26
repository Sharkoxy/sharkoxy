<script lang="ts">
  import Icon, { type IconName } from './Icon.svelte';
  let {
    label,
    value,
    unit = '',
    icon,
  }: { label: string; value: string; unit?: string; icon: IconName } = $props();
</script>

<div class="stat">
  <div class="label"><Icon name={icon} size={16} />{label}</div>
  <div class="value num">{value}<span class="unit">{unit}</span></div>
</div>

<style>
  .stat {
    display: grid;
    gap: var(--space-1);
    padding: var(--space-4);
    border-radius: var(--radius-lg);
    background: var(--color-surface-raised);
    border: 1px solid var(--color-border);
    box-shadow: var(--elevation-1);
    min-width: 0;
  }
  .label {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    color: var(--color-text-muted);
    font-size: var(--text-caption);
    line-height: var(--leading-caption);
  }
  .value {
    font-family: var(--font-display);
    font-size: var(--text-subtitle);
    line-height: var(--leading-subtitle);
    font-weight: var(--weight-semibold);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .unit {
    margin-inline-start: var(--space-1);
    font-size: var(--text-body);
    font-weight: var(--weight-regular);
    color: var(--color-text-muted);
  }
</style>
