import { FolderGit2, Globe, Puzzle, RefreshCw } from 'lucide-react';
import { skill, syncButton } from './kit';
import { holder, row, sheet, swap, type Story } from './story';

const TOOLS = [
  ['claude', 'Claude'],
  ['codex', 'Codex'],
  ['cursor', 'Cursor'],
] as const;
/** What a skill is, why a copy in every tool is a nuisance, and one copy linked into all of them. */
export const how: Story = {
  beats: [3000, 3600, 3200, 900, 500, 2800, 1300, 2300, 1400],
  says: [0, 1, 2, 3, 6],
  gap: 200,
  cols: [
    [
      sheet(
        'doc',
        'code-review',
        [
          row('guide.demo.skill1', { words: true }),
          swap(
            { text: 'guide.demo.skill2', words: true, until: 6 },
            { text: 'guide.demo.skill3', words: true, from: 6, tone: 'new' },
          ),
        ],
        { icon: Puzzle, w: 290 },
      ),
      holder('src', 'settings.mode.demo.from', [skill('code-review', { from: 2, wait: 0.9 })], {
        from: 2,
        w: 290,
      }),
      { ...syncButton(4), from: 2 },
    ],
    TOOLS.map(([id, name], i) =>
      sheet(
        id,
        name,
        [
          swap(
            {
              text: 'code-review',
              icon: Puzzle,
              from: 1,
              until: 2,
              wait: 0.9 + i * 0.35,
              end: 'settings.mode.demo.copy',
              endTone: 'warn',
            },
            { text: 'code-review', icon: Puzzle, from: 5, until: 7, wait: 0.5 + i * 0.12 },
            {
              text: 'code-review',
              icon: Puzzle,
              from: 7,
              end: 'settings.mode.demo.edited',
              endTone: 'new',
              wait: i * 0.1,
            },
          ),
        ],
        { tool: id, w: 290, from: 1 },
      ),
    ),
  ],
  links: TOOLS.map(([to], i) => ({ from: 'src', to, on: 5, wait: 0.2 + i * 0.12 })),
  flies: [
    ...TOOLS.map(([to], i) => ({
      at: 1,
      from: 'doc',
      to: `${to}.0`,
      text: 'code-review',
      icon: Puzzle,
      wait: i * 0.35,
    })),
    { at: 2, from: 'doc', to: 'src.0', text: 'code-review', icon: Puzzle },
  ],
  look: { 0: 'doc', 1: 'doc claude codex cursor', 2: '' },
};

/** What is global works in every folder; what a repo holds itself works only in there. */
export const mode: Story = {
  beats: [800, 2800, 1500, 2400, 1600],
  says: [0, 2],
  gap: 200,
  cols: [
    [
      holder('g', 'app.global', [skill('pdf')], { icon: Globe }),
      holder('p', 'my-app', [skill('deploy')], {
        icon: FolderGit2,
        inner: { name: '.skillshare', rows: 1 },
        from: 2,
      }),
    ],
    [
      sheet(
        'in',
        'Claude',
        [
          skill('pdf', { from: 1, wait: 0.5 }),
          skill('deploy', { from: 3, wait: 0.5, tone: 'new' }),
        ],
        { tool: 'claude', end: 'my-app', w: 290 },
      ),
      sheet('out', 'Claude', [skill('pdf', { from: 1, wait: 0.65 })], {
        tool: 'claude',
        end: 'blog',
        w: 290,
      }),
    ],
  ],
  links: [
    { from: 'g.0', to: 'in.0', on: 1 },
    { from: 'g.0', to: 'out.0', on: 1, wait: 0.15 },
    { from: 'p.0', to: 'in.1', on: 3 },
  ],
  look: { 0: '' },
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
