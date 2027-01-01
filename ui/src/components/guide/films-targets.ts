import { Folder, FolderGit2, Puzzle, RefreshCw, Target, Terminal } from 'lucide-react';
import { saveThenSync, skill, thenSync, turn } from './kit';
import { button, holder, row, sheet, swap, type Meter, type Story } from './story';

const SOURCE = 'settings.mode.demo.from';

/** A skill the tool has of its own */
const own = skill('my-own', { end: 'guide.demo.own' });
/** A tool is picked once; after a sync it has every skill, next to its own. */
export const addTarget: Story = {
  beats: [1800, 900, 500, 800, 500, 900, 900, 500, 2300, 2300, 1300],
  says: [0, 1, 6, 9],
  gap: 120,
  cols: [
    [
      sheet(
        'pick',
        'targets.addTarget',
        [
          row('Codex', { tool: 'codex', words: true, control: { kind: 'radio', press: 2 } }),
          row('Gemini', { tool: 'gemini', words: true, control: { kind: 'radio' } }),
          row('OpenCode', { tool: 'opencode', words: true, control: { kind: 'radio' } }),
        ],
        { icon: Target, w: 250 },
      ),
      button('go', 'targets.addTarget', undefined, {
        next: [
          { from: 2, name: 'targets.add.addNamed', who: 'codex', press: 4 },
          ...thenSync(6, 7).next,
        ],
      }),
    ],
    [holder('src', SOURCE, [skill('code-review'), skill('pdf')], { w: 250 })],
    [
      sheet(
        'codex',
        'Codex',
        [
          { ...own, lit: [9, 10] },
          skill('code-review', { from: 8, wait: 0.5 }),
          skill('pdf', { from: 8, wait: 0.65 }),
        ],
        { tool: 'codex', w: 270, from: 5 },
      ),
    ],
  ],
  links: [
    { from: 'src.0', to: 'codex.1', on: 8 },
    { from: 'src.1', to: 'codex.2', on: 8, wait: 0.15 },
  ],
  look: { 0: '' },
};

const was = { text: 'react', icon: Puzzle };
const edited = { end: 'settings.mode.demo.edited', endTone: 'warn' as const };
/** Merge links each skill, copy makes copies, symlink links the folder; then the source changes. */
export const syncMode: Story = {
  beats: [1500, 2300, 2300, 2300, 1100, 3000, 1400],
  says: [0, 1, 2, 3, 4, 6],
  gap: 200,
  cols: [
    [holder('src', SOURCE, [turn(4, was, edited), skill('vue')], { w: 290 })],
    [
      sheet(
        'merge',
        'merge',
        [
          swap({ ...was, from: 1, until: 5, wait: 0.5 }, { ...was, from: 5, ...edited }),
          skill('vue', { from: 1, wait: 0.65 }),
          own,
        ],
        { tool: 'claude', end: 'settings.mode.demo.link', w: 300 },
      ),
      sheet(
        'copy',
        'copy',
        [
          swap(
            { ...was, from: 2, until: 5, wait: 0.9 },
            { ...was, from: 5, end: 'settings.mode.demo.stale' },
          ),
          skill('vue', { from: 2, wait: 1.05 }),
          own,
        ],
        { tool: 'gemini', end: 'settings.mode.demo.copy', w: 300 },
      ),
      sheet(
        'whole',
        'symlink',
        [
          swap({ ...was, from: 3, until: 5, wait: 0.5 }, { ...was, from: 5, ...edited }),
          skill('vue', { from: 3, wait: 0.5 }),
        ],
        { tool: 'codex', end: 'settings.mode.demo.link', w: 300 },
      ),
    ],
  ],
  links: [
    { from: 'src.0', to: 'merge.0', on: 1 },
    { from: 'src.1', to: 'merge.1', on: 1, wait: 0.15 },
    { from: 'src', to: 'whole', on: 3 },
  ],
  flies: [
    { at: 2, from: 'src.0', to: 'copy.0', text: 'react', icon: Puzzle },
    { at: 2, from: 'src.1', to: 'copy.1', text: 'vue', icon: Puzzle, wait: 0.15 },
  ],
  lookTall: { 0: '', 1: 'src merge', 2: 'copy', 3: 'whole', 4: '' },
  look: { 0: '', 1: 'src merge', 2: 'src copy', 3: 'src whole', 4: '' },
};

/** What matches the pattern is left out of this tool, and of no other. */
export const filter: Story = {
  beats: [1000, 2000, 900, 500, 700, 400, 800, 500, 2300, 2300, 1300],
  says: [0, 4, 9, 10],
  gap: 190,
  cols: [
    [
      holder('src', SOURCE, [skill('team-review'), skill('team-ship'), skill('legacy-ftp')]),
      button('go', 'targetDetail.filter.done', 3, { from: 1, ...saveThenSync(4) }),
    ],
    [
      sheet(
        'claude',
        'Claude',
        [
          skill('team-review'),
          skill('team-ship'),
          {
            says: [
              { text: 'legacy-ftp', icon: Puzzle, until: 2 },
              { text: 'legacy-ftp', icon: Puzzle, from: 2, until: 8, tone: 'struck' },
            ],
          },
          row('targetDetail.exclude', { words: true, tone: 'dim', from: 1 }),
          row('legacy-*', { from: 1, typed: true, tone: 'bad', wait: 0.2 }),
        ],
        { tool: 'claude', w: 290 },
      ),
      sheet('codex', 'Codex', [skill('team-review'), skill('team-ship'), skill('legacy-ftp')], {
        tool: 'codex',
        w: 290,
      }),
    ],
  ],
  links: [
    { from: 'src', to: 'claude', on: 0 },
    { from: 'src', to: 'codex', on: 0 },
  ],
  look: { 0: '' },
};

/** The same skills under the names each choice gives them; the source stays as it is. */
export const naming: Story = {
  beats: [1700, 2400, 900, 500, 700, 400, 700, 400, 2200, 900, 500, 700, 400, 700, 400, 2600, 1400],
  says: [0, 1, 3, 10, 16],
  gap: 90,
  cols: [
    [
      holder('src', SOURCE, [skill('dev')], { inner: { name: 'frontend', rows: 1 }, w: 250 }),
      holder('repo', '_acme-skills', [skill('pdf')], { icon: FolderGit2, w: 250 }),
    ],
    [
      sheet('mode', 'targets.col.mode', [row('copy', { control: { kind: 'radio', on: true } })], {
        w: 210,
      }),
      sheet(
        'pick',
        'targetDetail.naming',
        [
          row('flat', { control: { kind: 'radio', on: true, turns: [3] } }),
          row('standard', { control: { kind: 'radio', press: 3, turns: [10] } }),
          row('prefixed', { control: { kind: 'radio', press: 10 } }),
        ],
        { w: 210 },
      ),
      button('go', 'common.save', 5, {
        from: 4,
        next: [
          { from: 6, name: 'layout.nav.sync', icon: RefreshCw, press: 7 },
          { from: 11, name: 'common.save', press: 12 },
          { from: 13, name: 'layout.nav.sync', icon: RefreshCw, press: 14 },
        ],
      }),
    ],
    [
      holder(
        'tool',
        'Claude',
        [
          swap(
            { text: 'frontend__dev', icon: Puzzle, from: 1, until: 8 },
            { text: 'dev', icon: Puzzle, from: 8 },
          ),
          swap(
            { text: '_acme-skills__pdf', icon: Puzzle, from: 1, until: 8, wait: 0.12 },
            { text: 'pdf', icon: Puzzle, from: 8, until: 15, wait: 0.12 },
            { text: 'acme-skills-pdf', icon: Puzzle, from: 15 },
          ),
        ],
        { tools: [{ id: 'claude' }], w: 270 },
      ),
    ],
  ],
  look: { 0: '' },
};

const room: Meter = {
  kind: 'meter',
  id: 'room',
  name: 'targetDetail.listing.title',
  parts: [
    { size: 26, from: 1 },
    { size: 24, from: 2, text: 'targetDetail.listing.status.within' },
    { size: 26, from: 3, until: 10, tone: 'bad', text: 'targetDetail.listing.status.over' },
    { size: 26, from: 10, text: 'targetDetail.listing.status.within' },
  ],
  marks: [
    { at: 60, from: 0 },
    { at: 88, from: 10 },
  ],
};
/** Every description takes room in the tool's list; past the limit it cuts them, so raise it. */
export const limit: Story = {
  beats: [700, 1000, 1000, 2700, 900, 900, 600, 400, 800, 500, 2700, 1400],
  says: [0, 3, 5],
  gap: 150,
  cols: [
    [
      holder(
        'list',
        'Claude',
        [
          skill('code-review', { from: 1 }),
          skill('pdf', { from: 2 }),
          swap(
            {
              text: 'release',
              icon: Puzzle,
              from: 3,
              until: 10,
              end: 'guide.demo.cut',
              endTone: 'bad',
            },
            { text: 'release', icon: Puzzle, from: 10 },
          ),
        ],
        { tools: [{ id: 'claude' }], w: 300 },
      ),
    ],
    [
      room,
      sheet(
        'set',
        'targetDetail.listing.field',
        [
          {
            says: [
              { text: '1%', until: 5 },
              { text: '2%', from: 5, tone: 'new' },
            ],
          },
        ],
        { w: 330, from: 4 },
      ),
      button('go', 'common.save', 7, { from: 4, ...thenSync(8, 9) }),
    ],
  ],
  look: { 0: 'list room', 4: '' },
};

/** A tool that is not in the list: its folder is all there is to say. */
export const customTarget: Story = {
  beats: [1700, 1300, 1900, 900, 500, 1100, 900, 500, 2400, 1400],
  says: [0, 2, 8],
  gap: 120,
  cols: [
    [
      sheet(
        'form',
        'targets.add.customTitle',
        [
          row('my-tool', { from: 1, typed: true }),
          row('~/.my-tool/skills', { icon: Folder, from: 2, typed: true }),
        ],
        { icon: Target, w: 270 },
      ),
      button('go', 'targets.addTarget', 4, thenSync(6, 7)),
    ],
    [holder('src', SOURCE, [skill('code-review'), skill('pdf')], { w: 250 })],
    [
      sheet(
        'tool',
        'my-tool',
        [skill('code-review', { from: 8, wait: 0.5 }), skill('pdf', { from: 8, wait: 0.65 })],
        { icon: Terminal, from: 5, w: 250 },
      ),
    ],
  ],
  links: [
    { from: 'src.0', to: 'tool.0', on: 8 },
    { from: 'src.1', to: 'tool.1', on: 8, wait: 0.15 },
  ],
  look: { 0: '' },
};

/** The same tool twice, each with a config folder of its own. */
export const account: Story = {
  beats: [1900, 1300, 900, 500, 1100, 900, 500, 2100, 1200, 500, 1800, 2000],
  says: [0, 1, 7, 8, 9],
  gap: 120,
  cols: [
    [
      sheet(
        'form',
        'targets.add.accountTitle',
        [
          row('Claude', { tool: 'claude', words: true }),
          row('~/.claude-work', { icon: Folder, from: 1, typed: true }),
        ],
        { icon: Target, w: 260 },
      ),
      button('go', 'targets.addTarget', undefined, {
        next: [
          { from: 1, name: 'targets.add.addNamed', who: 'claude-work', press: 3 },
          ...thenSync(5, 6).next,
        ],
      }),
    ],
    [holder('src', SOURCE, [skill('code-review')], { w: 250 })],
    [
      sheet('home', '~/.claude', [skill('code-review')], { tool: 'claude', w: 270 }),
      sheet('work', '~/.claude-work', [skill('code-review', { from: 7, wait: 0.5 })], {
        tool: 'claude',
        from: 4,
        w: 270,
      }),
    ],
    [
      sheet(
        'list',
        'layout.nav.targets',
        [
          row('claude', { tool: 'claude' }),
          row('claude-work', {
            tool: 'claude',
            control: { kind: 'go', label: 'targets.col.run', press: 9 },
          }),
        ],
        { icon: Target, from: 8, w: 300 },
      ),
      sheet(
        'term',
        'guide.demo.terminal',
        [
          row('$ skillshare run claude-work', { from: 10, wait: 0.9 }),
          row('Claude · claude-work', { tool: 'claude', words: true, from: 11 }),
        ],
        { icon: Terminal, dark: true, from: 8, w: 300 },
      ),
    ],
  ],
  links: [
    { from: 'src', to: 'home', on: 0 },
    { from: 'src', to: 'work', on: 7 },
  ],
  flies: [{ at: 10, from: 'list.1', to: 'term.0', text: 'skillshare run claude-work' }],
  look: { 0: 'form go src home work', 8: 'work list term' },
};

/** Written inside one tool, copied into the source, and then there for the others. */
export const collect: Story = {
  beats: [2000, 900, 500, 2400, 900, 500, 2400, 1400],
  says: [0, 1, 6],
  gap: 120,
  cols: [
    [
      sheet(
        'claude',
        'Claude',
        [
          turn(
            3,
            { text: 'weekly-report', icon: Puzzle, end: 'guide.demo.onlyHere' },
            { end: undefined },
          ),
        ],
        {
          tool: 'claude',
          w: 290,
        },
      ),
      button('go', 'collectDialog.run.skill.one', 2, { count: 1, ...thenSync(4, 5) }),
    ],
    [holder('src', SOURCE, [skill('weekly-report', { from: 3, wait: 0.9 })], { w: 250 })],
    [
      sheet('codex', 'Codex', [skill('weekly-report', { from: 6, wait: 0.5 })], {
        tool: 'codex',
        w: 240,
      }),
    ],
  ],
  links: [{ from: 'src', to: 'codex', on: 6 }],
  flies: [{ at: 3, from: 'claude.0', to: 'src.0', text: 'weekly-report', icon: Puzzle }],
  look: { 0: '' },
};
