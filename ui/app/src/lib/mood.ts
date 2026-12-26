// Which mascot mood fits the engine's real state. No timers here; Home adds the one-shot celebrate.
import type { Phase } from './engine.svelte';

export type Mood = 'idle' | 'connecting' | 'connected' | 'error' | 'sleeping' | 'celebrate';

export function moodOf(phase: Phase, reachable: boolean, problem: boolean): Mood {
  if (!reachable) return 'sleeping'; // the engine is not answering
  if (problem || phase === 'netDown') return 'error';
  if (phase === 'connecting' || phase === 'reconnecting') return 'connecting';
  return phase === 'connected' ? 'connected' : 'idle';
}
