// A tiny shared toast channel for pages that need to report a one-off result (e.g. About >
// Save diagnostics). App.svelte still owns its own switch/error toasts; this takes priority while shown.
import type { ToastMsg } from '../components/Toast.svelte';

class ToastHub {
  current = $state<ToastMsg | null>(null);

  show(title: string, text: string, scene: ToastMsg['scene'] = 'cozy'): void {
    this.current = { id: Date.now(), scene, title, text };
  }

  clear(): void {
    this.current = null;
  }
}

export const toastHub = new ToastHub();
