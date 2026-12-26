import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// Output goes to ui/dist, which the Go binary embeds when built with -tags newui.
export default defineConfig({
  plugins: [svelte()],
  base: './',
  build: {
    outDir: '../dist',
    emptyOutDir: true,
    target: 'chrome120', // WebView2 is evergreen Chromium
    assetsInlineLimit: 0,
  },
  server: { fs: { allow: ['..', '../../i18n'] } },
});
