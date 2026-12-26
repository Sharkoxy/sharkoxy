<script lang="ts">
  let {
    checked = $bindable(false),
    label,
    disabled = false,
    onchange,
  }: { checked?: boolean; label: string; disabled?: boolean; onchange?: (v: boolean) => void } = $props();
</script>

<label class="switch" class:disabled>
  <span class="label">{label}</span>
  <input
    type="checkbox"
    role="switch"
    bind:checked
    {disabled}
    onchange={() => onchange?.(checked)}
    aria-checked={checked}
  />
  <span class="track" aria-hidden="true"><span class="thumb"></span></span>
</label>

<style>
  .switch {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-4);
    min-height: var(--control-height);
  }
  input {
    position: absolute;
    opacity: 0;
    width: 1px;
    height: 1px;
  }
  .track {
    position: relative;
    flex: none;
    width: 40px;
    height: 20px;
    border-radius: var(--radius-pill);
    border: 1px solid var(--color-border-strong);
    background: var(--color-surface-raised);
    transition: background-color var(--duration-fast) var(--ease-standard);
  }
  .thumb {
    position: absolute;
    top: 3px;
    left: 3px;
    width: 12px;
    height: 12px;
    border-radius: 50%;
    background: var(--color-text-muted);
    transition: transform var(--duration-normal) var(--ease-standard);
  }
  input:checked + .track {
    background: var(--color-accent);
    border-color: var(--color-accent);
  }
  input:checked + .track .thumb {
    transform: translateX(20px);
    background: var(--color-on-accent);
  }
  input:focus-visible + .track {
    outline: var(--focus-width) solid var(--color-focus);
    outline-offset: 2px;
  }
  .disabled {
    color: var(--color-text-disabled);
  }
</style>
