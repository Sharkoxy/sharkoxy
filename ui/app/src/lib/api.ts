// Typed client for the engine's local HTTP API. Inside the app window the page calls its own origin and Go
// forwards /api/* in-process (shell_wails_windows.go), so no token or port is needed here.

export interface NodeView {
  id: string;
  name: string;
  type: string;
  server: string;
  delay: number; // ms; 0 = not tested, -1 = failed
  place: string;
  src: string;
  hasGeo?: boolean;
  lat?: number;
  lon?: number;
  mbps?: number;
  jitter?: number;
  loss?: number;
}

export interface HistPoint {
  d: number; // download, bytes/s
  u: number; // upload, bytes/s
  p: number; // latency, ms
}

export interface ProfileView {
  id: string;
  name: string;
  count: number;
  off?: boolean;
  updated?: string;
  refreshable?: boolean;
}

export interface EngineEvent {
  seq: number;
  t: number; // unix seconds
  kind: string; // ok, info, warn, error, switch
  title: string;
  text?: string;
}

export interface Settings {
  lang: string;
  theme: string;
  bypass: boolean; // true = Smart routing (China direct), false = everything through the proxy
  sysProxy: boolean;
  testUrl: string;
  mirror: string;
  autoStart: boolean;
  autoConnect: boolean;
  autoUpdate: boolean;
  lan: boolean;
  directList: string;
  proxyList: string;
  checkSecs: number;
  selfUpdate: boolean;
  noAnim: boolean;
  linkAll: boolean;
  terms: string;
  /** Tor mode: traffic through Tor, Tor through the server in use */
  tor?: boolean;
  /** while reconnecting, keep programs from going out without protection */
  block?: boolean;
}

export interface EngineState {
  version: string;
  connected: boolean;
  busy: string; // '', 'connecting', 'reconnecting', ...
  testing: boolean;
  error: string;
  pinned: boolean;
  netDown: boolean;
  live: number;
  active: string;
  nodes: NodeView[];
  up: number;
  down: number;
  hist: HistPoint[] | null;
  profiles: ProfileView[] | null;
  core: {
    installed: boolean;
    version: string;
    dir: string;
    downloading: boolean;
    done: number;
    total: number;
    error: string;
  };
  /** Tor mode progress (tor.go) */
  tor?: {
    installed: boolean;
    phase: '' | 'download' | 'start' | 'ready';
    progress: number;
    done: number;
    total: number;
    error?: string;
    version: string;
  };
  settings: Settings;
  checks: { name: string; ms: number }[] | null;
  checking: boolean;
  /** how websites see us (address and two-letter country), empty until known */
  exit?: { ip: string; loc: string };
  /** not connected, and the system proxy was left on so nothing goes out unprotected */
  blocked?: boolean;
  /** since the user connected: unix seconds (0 = offline) and bytes */
  session?: { since: number; up: number; down: number };
  events: EngineEvent[] | null;
  evSeq: number;
  switch?: { seq: number; from: string; to: string; ms: number; dead: boolean };
  import?: { url: string; name: string };
  update: {
    available: string;
    ready: boolean;
    notes: string;
    err: string;
    checking: boolean;
    checked: string;
  };
  whatsNew?: { version: string; notes: string[] | null };
  welcomed: boolean;
  proxy: string;
  controller: string;
  secret: string;
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
  }
}

async function call<T>(path: string, init?: RequestInit): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`/api/${path}`, { cache: 'no-store', ...init });
  } catch {
    throw new ApiError('engine unreachable', 0);
  }
  if (!res.ok) throw new ApiError((await res.text()).trim() || res.statusText, res.status);
  return (await res.json()) as T;
}

const post = <T>(path: string, body?: unknown): Promise<T> =>
  call<T>(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? null : JSON.stringify(body),
  });

export const api = {
  state: () => call<EngineState>('state'),
  connect: () => post<EngineState>('connect'),
  disconnect: () => post<EngineState>('disconnect'),
  post,
};
