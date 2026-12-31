import type { Tool } from './hookMoments';

/** The example conversations; what is said in them is `hooks.compose.line.*`. */
export interface Scene {
  id: 'fix' | 'resume' | 'title' | 'push' | 'blocked' | 'dark' | 'translate';
  you: string;
  say: string;
  /** Every scene uses each tool once, so picking a tool always shows in it. */
  tools: readonly [Tool, string][];
}
const scene = (id: Scene['id'], file: string, command: string, you: string = id): Scene => ({
  id,
  you: `hooks.compose.line.${you}.you`,
  say: `hooks.compose.line.${id}.say`,
  tools: [
    ['read', file],
    ['edit', file],
    ['run', command],
  ],
});

const FIX = scene('fix', 'login.ts', 'npm test');
const BY_MOMENT: Record<string, Scene> = {
  start: scene('resume', 'TODO.md', 'git log --oneline'),
  send: scene('title', 'Home.tsx', 'npm run build'),
  stop: scene('dark', 'colors.css', 'npm run build'),
  compact: scene('translate', 'ja.json', 'npm test'),
};
BY_MOMENT.end = BY_MOMENT.start;
const PUSH = scene('push', 'README.md', 'git push');
const BLOCKED = scene('blocked', 'README.md', 'git push --force', 'push');

/**
 * The conversation where this hook makes the most sense; several moments share the plain one.
 * `guards`: the command is still the ready-made one that stops a force push.
 */
export function sceneFor(taken: readonly string[], tools: readonly Tool[], guards = false): Scene {
  if (taken.length !== 1) return FIX;
  const [at] = taken;
  if (at !== 'pre' && at !== 'post') return BY_MOMENT[at] ?? FIX;
  if (tools.length !== 1 || tools[0] !== 'run') return FIX;
  return guards && at === 'pre' ? BLOCKED : PUSH;
}
