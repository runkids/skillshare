import type { Col, Tool } from './hookMoments';

/** Ready-made hooks offered first. Titles and notes are `hooks.compose.recipe.<id>.*`. */
export interface Recipe {
  id: 'status' | 'log' | 'guard' | 'format' | 'types' | 'notify';
  /** The file name of the hook it makes. */
  name: string;
  col: Col;
  tools?: Tool[];
  /** `{message}` is filled in the dashboard's language when the recipe is picked. */
  command: string;
  works: readonly string[];
  fails: readonly string[];
}

/** In the order their moments happen in a conversation. */
export const RECIPES: readonly Recipe[] = [
  {
    id: 'status',
    name: 'git-status',
    col: 'start',
    command: 'git status --short',
    works: ['claude', 'codex', 'droid', 'qwen', 'muse'],
    fails: ['gemini', 'copilot', 'cursor', 'antigravity'],
  },
  {
    id: 'log',
    name: 'log-prompts',
    col: 'send',
    command: '{ cat; echo; } >> "$HOME/agent-prompts.jsonl"',
    works: ['claude', 'codex', 'gemini', 'copilot', 'cursor', 'droid', 'qwen', 'muse'],
    fails: [],
  },
  {
    id: 'guard',
    name: 'no-force-push',
    col: 'pre',
    tools: ['run'],
    command: `if grep -qE 'git push.* (--force|-f)([ "\\\\]|$)'; then echo "{message}" >&2; exit 2; fi`,
    works: ['claude', 'codex', 'gemini', 'copilot', 'cursor', 'droid', 'qwen', 'muse'],
    fails: ['antigravity'],
  },
  {
    id: 'format',
    name: 'format-code',
    col: 'post',
    tools: ['edit'],
    command: 'npx prettier --write . >/dev/null',
    works: ['claude', 'codex', 'gemini', 'copilot', 'droid', 'qwen', 'muse'],
    fails: ['cursor'],
  },
  {
    id: 'types',
    name: 'check-types',
    col: 'post',
    tools: ['edit'],
    command: 'npx tsc --noEmit >&2 || exit 2',
    works: ['claude', 'codex', 'gemini', 'droid', 'qwen', 'muse'],
    fails: ['copilot', 'cursor', 'antigravity'],
  },
  {
    id: 'notify',
    name: 'notify-done',
    col: 'stop',
    command: `osascript -e 'display notification "{message}" with title "Agent"' >/dev/null`,
    works: [
      'claude',
      'codex',
      'gemini',
      'copilot',
      'cursor',
      'droid',
      'qwen',
      'antigravity',
      'muse',
    ],
    fails: [],
  },
];
