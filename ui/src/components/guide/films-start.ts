import { Plug, Puzzle, RefreshCw } from 'lucide-react';
import { plug, skill, syncButton } from './kit';
import { holder, sheet, swap, type Story } from './story';

const TOOLS = [
  ['claude', 'Claude'],
  ['codex', 'Codex'],
] as const;
/** The same skill and MCP set up in every tool; then once in skillshare, for all of them. */
export const how: Story = {
  beats: [3000, 3000, 3000, 900, 500, 2800, 2600, 1400],
  says: [0, 1, 2, 3, 6],
  gap: 210,
  cols: [
    [
      holder(
        'src',
        'skillshare',
        [
          swap(
            { text: 'code-review', icon: Puzzle, from: 2, until: 6, wait: 0.9, end: 'Skill' },
            {
              text: 'code-review',
              icon: Puzzle,
              from: 6,
              end: 'settings.mode.demo.edited',
              endTone: 'new',
            },
          ),
          plug('github', { from: 2, wait: 1.05, end: 'MCP' }),
        ],
        { from: 2, w: 290 },
      ),
      { ...syncButton(4), from: 2 },
    ],
    TOOLS.map(([id, name], i) => {
      const first = i ? { from: 1, wait: i * 0.4 } : {};
      return sheet(
        id,
        name,
        [
          swap(
            { text: 'code-review', icon: Puzzle, end: 'Skill', until: 2, ...first },
            { text: 'code-review', icon: Puzzle, from: 5, until: 6, wait: 0.5 + i * 0.12 },
            {
              text: 'code-review',
              icon: Puzzle,
              from: 6,
              end: 'settings.mode.demo.edited',
              endTone: 'new',
              wait: 0.5 + i * 0.1,
            },
          ),
          swap(
            { text: 'github', icon: Plug, end: 'MCP', until: 2, ...first },
            { text: 'github', icon: Plug, from: 5, wait: 0.9 + i * 0.12 },
          ),
        ],
        { tool: id, w: 290, from: i ? 1 : 0 },
      );
    }),
  ],
  links: TOOLS.map(([id], i) => ({ from: 'src.0', to: `${id}.0`, on: 5, wait: 0.2 + i * 0.12 })),
  flies: [
    { at: 2, from: 'claude.0', to: 'src.0', text: 'code-review', icon: Puzzle },
    { at: 2, from: 'claude.1', to: 'src.1', text: 'github', icon: Plug, wait: 0.15 },
    ...TOOLS.map(([id], i) => ({
      at: 5,
      from: 'src.1',
      to: `${id}.1`,
      text: 'github',
      icon: Plug,
      wait: i * 0.12,
    })),
  ],
  look: { 0: 'claude', 1: 'claude codex', 2: '' },
};

/** Sync lists what it is about to do; the tools only change once it is pressed. */
export const syncPreview: Story = {
  beats: [1500, 2600, 1300, 900, 500, 2600, 1500],
  says: [0, 2, 5],
  gap: 200,
  cols: [
    [
      sheet(
        'list',
        'layout.nav.sync',
        [
          skill('pdf', { from: 1, until: 5, end: 'guide.demo.willAdd', endTone: 'new' }),
          skill('old-notes', {
            from: 1,
            until: 5,
            wait: 0.15,
            end: 'guide.demo.willRemove',
            endTone: 'warn',
          }),
        ],
        { icon: RefreshCw, w: 300 },
      ),
      syncButton(4),
    ],
    [
      sheet(
        'claude',
        'Claude',
        [
          skill('code-review'),
          swap(
            { text: 'old-notes', icon: Puzzle, until: 5 },
            { text: 'pdf', icon: Puzzle, from: 5, wait: 0.5, tone: 'new' },
          ),
        ],
        { tool: 'claude', w: 270, lit: [2, 3] },
      ),
    ],
  ],
  look: { 0: '' },
};
