<script lang="ts" module>
  // Simple 20 px line icons drawn for Sharkoxy (stroke = currentColor).
  const paths = {
    home: 'M3.5 9 10 3.5 16.5 9v7a.5.5 0 0 1-.5.5h-3.5v-5h-5v5H4a.5.5 0 0 1-.5-.5z',
    servers: 'M4 3.5h12v5H4zM4 11.5h12v5H4zM7 6h.01M7 14h.01',
    profiles: 'M4.5 3.5h8l3 3v10h-11zM12.5 3.5v3h3M7 10h6M7 13h4',
    activity: 'M2.5 10h3.5l2-5.5 4 11 2-5.5h3.5',
    settings: 'M3.5 6h8M14.5 6h2M3.5 14h2M8.5 14h8M13 4v4M7 12v4',
    about: 'M10 16.5a6.5 6.5 0 1 0 0-13 6.5 6.5 0 0 0 0 13zM10 9v4.5M10 6.5h.01',
    power: 'M10 3v6.5M6.1 5.6a6 6 0 1 0 7.8 0',
    down: 'M10 4v12M5 11l5 5 5-5',
    up: 'M10 16V4M5 9l5-5 5 5',
    pulse: 'M10 16.5a6.5 6.5 0 1 0 0-13 6.5 6.5 0 0 0 0 13zM10 6.5V10l2.5 1.5',
    gauge: 'M3.5 13.5a6.5 6.5 0 1 1 13 0M10 13.5l3-4',
    alert: 'M10 3.5 17 16H3zM10 8.5v3.5M10 14h.01',
    sparkle: 'M8.5 3 9.9 7.1 14 8.5 9.9 9.9 8.5 14 7.1 9.9 3 8.5 7.1 7.1zM15 12.5v4M13 14.5h4',
    sparkleOff: 'M8.5 3 9.9 7.1 14 8.5 9.9 9.9 8.5 14 7.1 9.9 3 8.5 7.1 7.1zM15 12.5v4M13 14.5h4M3 3l14 14',
  } as const;
  export type IconName = keyof typeof paths;
</script>

<script lang="ts">
  let { name, size = 20 }: { name: IconName; size?: number } = $props();
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 20 20"
  fill="none"
  stroke="currentColor"
  stroke-width="1.5"
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"
  focusable="false"
>
  <path d={paths[name]} />
</svg>
