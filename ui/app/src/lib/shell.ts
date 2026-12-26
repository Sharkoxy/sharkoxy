// The few things only the native window can do (Wails bindings). In a plain browser they are no-ops.

export interface ShellInfo {
  version: string;
  backdrop: boolean;
  sysLang: string;
  /** Windows "Show animations" is off */
  noAnim?: boolean;
}

interface WailsWindow {
  go?: {
    main?: {
      Shell?: {
        Info(): Promise<ShellInfo>;
        Prefs?(): Promise<string>;
        SetPrefs?(s: string): Promise<void>;
      };
    };
  };
  runtime?: {
    WindowSetLightTheme(): void;
    WindowSetDarkTheme(): void;
    WindowSetSystemDefaultTheme(): void;
    BrowserOpenURL?(url: string): void;
  };
}

const w = window as unknown as WailsWindow;

export async function shellInfo(): Promise<ShellInfo> {
  try {
    const info = await w.go?.main?.Shell?.Info();
    if (info) return info;
  } catch {
    /* fall through: plain browser */
  }
  return { version: '', backdrop: false, sysLang: '' };
}

/** Matches the native title bar to the page theme. */
export function setTitleBar(mode: 'light' | 'dark' | 'system'): void {
  const r = w.runtime;
  if (!r) return;
  if (mode === 'light') r.WindowSetLightTheme();
  else if (mode === 'dark') r.WindowSetDarkTheme();
  else r.WindowSetSystemDefaultTheme();
}

/** True while the window is hidden in the tray: Go sets data-paused around hide and show. */
export function isPaused(): boolean {
  return document.documentElement.dataset.paused === '1';
}

/** Opens a mailto: or https: address in the system's own program, never inside the app window. */
export function openExternal(url: string): void {
  if (w.runtime?.BrowserOpenURL) w.runtime.BrowserOpenURL(url);
  else window.open(url, '_blank', 'noopener');
}

/** Paints the native caption and border in the look's own colours (Windows 11; Go: Shell.TitleBar). */
export function titleBarLook(look: string): void {
  const sh = (w as unknown as { go?: { main?: { Shell?: { TitleBar?(l: string): Promise<void> } } } }).go
    ?.main?.Shell;
  void sh?.TitleBar?.(look)?.catch(() => undefined);
}

/** ui-prefs.json from the shell (localStorage in a plain browser); null when there is none yet. */
export async function loadPrefs(): Promise<string | null> {
  const sh = w.go?.main?.Shell;
  if (sh?.Prefs) {
    try {
      return (await sh.Prefs()) || null;
    } catch {
      return null;
    }
  }
  return localStorage.getItem('sx.prefs');
}

export function savePrefs(json: string): void {
  const sh = w.go?.main?.Shell;
  if (sh?.SetPrefs) void sh.SetPrefs(json).catch(() => undefined);
  else localStorage.setItem('sx.prefs', json);
}
