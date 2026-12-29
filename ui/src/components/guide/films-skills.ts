import { Bot, FileCog, FilePlus, FileText, Github, Library, Puzzle, Trash2 } from 'lucide-react';
import { file, review, saveTwice, skill, syncButton, thenSync, turn } from './kit';
import { button, holder, row, sheet, swap, type Story } from './story';

const SOURCE = 'settings.mode.demo.from';

/** A repo without the skill that was unticked, into a folder of its own. */
export const options: Story = {
  beats: [900, 900, 500, 1700, 900, 500, 2600, 1500],
  says: [0, 3, 6],
  gap: 190,
  cols: [
    [
      sheet(
        'repo',
        'acme/skills',
        [
          skill('code-review', { control: { kind: 'tick', on: true } }),
          skill('pdf', { control: { kind: 'tick', on: true, press: 2 } }),
          skill('release', { control: { kind: 'tick', on: true } }),
        ],
        { icon: Github, w: 290 },
      ),
      sheet('into', 'install.url.into', [row('work', { from: 3, typed: true })], { w: 290 }),
      button('go', 'install.url.install', undefined, {
        what: 'skill',
        count: 3,
        next: [{ from: 3, name: 'install.url.install', what: 'skill', count: 2, press: 5 }],
      }),
    ],
    [
      holder(
        'src',
        SOURCE,
        [skill('code-review', { from: 6, wait: 0.9 }), skill('release', { from: 6, wait: 1.1 })],
        { inner: { name: 'work', rows: 2, from: 6 } },
      ),
    ],
  ],
  flies: [
    { at: 6, from: 'repo.0', to: 'src.0', text: 'code-review', icon: Puzzle },
    { at: 6, from: 'repo.2', to: 'src.1', text: 'release', icon: Puzzle, wait: 0.2 },
  ],
  look: { 0: '' },
};

/** The whole repo stays, with its Git history, and a pull brings what is new. */
export const tracked: Story = {
  beats: [1300, 900, 500, 900, 500, 2600, 1600, 900, 500, 2200, 1500],
  says: [0, 5, 6, 7],
  gap: 200,
  cols: [
    [
      holder(
        'repo',
        'acme/skills',
        [
          skill('react'),
          turn(6, { text: 'vue', icon: Puzzle }, { end: 'install.url.demo.new', endTone: 'warn' }),
        ],
        { icon: Github },
      ),
      sheet(
        'opt',
        'acme/skills',
        [row('install.url.track', { words: true, control: { kind: 'switch', press: 2 } })],
        { icon: Github, w: 270, until: 6 },
      ),
      button('go', 'install.url.installRepo', 4, { until: 6 }),
    ],
    [
      holder(
        'src',
        SOURCE,
        [
          skill('react', { from: 5, wait: 0.9 }),
          swap(
            { text: 'vue', icon: Puzzle, from: 5, until: 9, wait: 1 },
            {
              text: 'vue',
              icon: Puzzle,
              from: 9,
              wait: 0.9,
              end: 'install.url.demo.new',
              endTone: 'new',
            },
          ),
        ],
        { inner: { name: '_acme-skills', rows: 2, from: 5 }, w: 290 },
      ),
      button('up', 'update.row.update', 8, { from: 6 }),
    ],
  ],
  links: [{ from: 'repo', to: 'src', on: 5, wait: 0.2 }],
  flies: [
    { at: 5, from: 'repo', to: 'src', text: 'acme/skills', icon: Github },
    { at: 9, from: 'repo.1', to: 'src.1', text: 'vue', icon: Puzzle },
  ],
  look: { 0: '', 6: 'repo src up' },
};

/** New versions come in; what you changed yourself is left alone until you say so. */
export const update: Story = {
  beats: [1200, 900, 500, 1600, 900, 500, 2400, 1200, 500, 2500, 1500],
  says: [0, 1, 3, 6, 7],
  gap: 190,
  cols: [
    [
      holder(
        'repo',
        'acme/skills',
        [
          skill('code-review', { end: 'install.url.demo.new' }),
          skill('pdf', { end: 'install.url.demo.new' }),
        ],
        { icon: Github },
      ),
    ],
    [
      holder(
        'mine',
        SOURCE,
        [
          swap(
            { text: 'code-review', icon: Puzzle, until: 3 },
            {
              text: 'code-review',
              icon: Puzzle,
              from: 3,
              until: 6,
              end: 'update.check.updateAvailable',
            },
            {
              text: 'code-review',
              icon: Puzzle,
              from: 6,
              wait: 0.9,
              end: 'update.status.updated',
              endTone: 'new',
            },
          ),
          swap(
            {
              text: 'pdf',
              icon: Puzzle,
              until: 3,
              end: 'settings.mode.demo.edited',
              endTone: 'warn',
            },
            {
              text: 'pdf',
              icon: Puzzle,
              from: 3,
              until: 6,
              end: 'update.check.dirty',
              endTone: 'warn',
            },
            {
              text: 'pdf',
              icon: Puzzle,
              from: 6,
              until: 9,
              wait: 0.5,
              end: 'update.status.skipped',
              endTone: 'warn',
            },
            {
              text: 'pdf',
              icon: Puzzle,
              from: 9,
              wait: 0.9,
              end: 'guide.demo.both',
              endTone: 'new',
            },
          ),
        ],
        { w: 340 },
      ),
      button('go', 'update.tab.checkNow', 2, {
        next: [
          { from: 3, name: 'update.tab.updateAll', press: 5 },
          { from: 7, name: 'update.updating.merge', press: 8 },
        ],
      }),
    ],
  ],
  flies: [
    { at: 6, from: 'repo.0', to: 'mine.0', text: 'code-review', icon: Puzzle },
    { at: 9, from: 'repo.1', to: 'mine.1', text: 'pdf', icon: Puzzle },
  ],
  look: { 0: '' },
};

/** A hub lists skills; one press installs one into the source. */
export const hub: Story = {
  beats: [2000, 1000, 1000, 500, 1000, 500, 900, 500, 2600, 1500],
  says: [0, 1, 4],
  gap: 100,
  cols: [
    [
      sheet(
        'list',
        'Skillshare Hub',
        [
          skill('code-review'),
          {
            says: [
              { text: 'pdf', icon: Puzzle, until: 8 },
              {
                text: 'pdf',
                icon: Puzzle,
                from: 8,
                wait: 0.9,
                end: 'hubs.browse.installed',
                endTone: 'new',
              },
            ],
            control: { kind: 'go', label: 'hubs.browse.install', from: 0, press: 3 },
          },
          skill('release'),
        ],
        { icon: Library, w: 300 },
      ),
    ],
    [
      sheet(
        'pick',
        'acme/skills/pdf',
        [skill('pdf', { from: 6, control: { kind: 'tick', on: true } })],
        { icon: Github, w: 250, from: 4 },
      ),
      button('go', 'install.url.findSkills', 5, {
        from: 4,
        next: [{ from: 6, name: 'install.url.install', what: 'skill', count: 1, press: 7 }],
      }),
    ],
    [holder('src', SOURCE, [skill('pdf', { from: 8, wait: 0.9 })], { w: 240 })],
  ],
  flies: [{ at: 8, from: 'pick.0', to: 'src.0', text: 'pdf', icon: Puzzle }],
  look: { 0: '' },
  lookTall: { 0: 'list pick', 4: 'pick go src' },
};

/** Saved once, a change is in every linked tool; a copy waits for the next sync. */
export const edit: Story = {
  beats: [1100, 500, 1700, 700, 500, 900, 500, 2600, 1600, 500, 1900, 1400],
  says: [0, 7, 8],
  gap: 190,
  cols: [
    [
      sheet(
        'md',
        'SKILL.md',
        [
          row('name: code-review'),
          row('extras.demo.own1', { words: true, from: 2, typed: true, tone: 'new' }),
          review(4),
        ],
        { icon: FileText, w: 300 },
      ),
      button('go', 'resourceDetail.actions.edit', 1, {
        next: [...saveTwice(2, 4), ...thenSync(8, 9).next],
      }),
    ],
    ['claude', 'codex', 'cursor'].map((id, i) =>
      sheet(
        id,
        ['Claude', 'Codex', 'Cursor'][i],
        [
          i < 2
            ? row('extras.demo.own1', { words: true, from: 7, wait: 0.4, tone: 'new' })
            : swap(
                {
                  text: 'settings.mode.demo.stale',
                  words: true,
                  from: 7,
                  until: 10,
                  wait: 0.6,
                  tone: 'dim',
                },
                { text: 'extras.demo.own1', words: true, from: 10, wait: 0.4, tone: 'new' },
              ),
        ],
        { tool: id, w: 280, end: i < 2 ? 'settings.mode.demo.link' : 'settings.mode.demo.copy' },
      ),
    ),
  ],
  links: [
    { from: 'md', to: 'claude', on: 0 },
    { from: 'md', to: 'codex', on: 0 },
  ],
  look: { 0: '' },
};

/** Off, a skill stays in the source, and the next sync takes it out of the tools. */
export const disable: Story = {
  beats: [1300, 1000, 500, 1300, 1000, 500, 2300, 2400],
  says: [0, 5, 7],
  gap: 200,
  cols: [
    [
      holder(
        'src',
        SOURCE,
        [
          skill('code-review'),
          {
            ...turn(3, { text: 'pdf', icon: Puzzle }, { tone: 'dim' }),
            control: { kind: 'switch', on: true, press: 2 },
          },
        ],
        { w: 290 },
      ),
      syncButton(5),
    ],
    [
      sheet('claude', 'Claude', [skill('code-review'), skill('pdf', { until: 6 })], {
        tool: 'claude',
        w: 280,
      }),
    ],
  ],
  links: [
    { from: 'src.0', to: 'claude.0', on: 0 },
    { from: 'src.1', to: 'claude.1', on: 0, until: 6 },
  ],
  look: { 0: '' },
};

/** Uninstalled, a skill goes to the trash, and comes back from there. */
export const uninstall: Story = {
  beats: [1100, 1000, 500, 900, 500, 2300, 1500, 1000, 500, 2200, 1400],
  says: [0, 5, 6],
  gap: 190,
  cols: [
    [
      holder(
        'src',
        SOURCE,
        [
          skill('code-review'),
          {
            says: [
              { text: 'pdf', icon: Puzzle, until: 5 },
              { text: 'pdf', icon: Puzzle, from: 9, wait: 0.9 },
            ],
            control: { kind: 'go', label: 'resources.contextMenu.uninstall', from: 0, press: 2 },
          },
        ],
        { w: 300 },
      ),
      button('sure', 'resources.contextMenu.uninstall', 4, { from: 3, until: 5 }),
    ],
    [
      holder(
        'bin',
        'trash.title',
        [
          {
            says: [{ text: 'pdf', icon: Puzzle, from: 5, until: 9, wait: 0.9 }],
            control: { kind: 'go', label: 'trash.actions.restore', from: 6, press: 8 },
          },
        ],
        { icon: Trash2, end: 'guide.demo.days', w: 300 },
      ),
    ],
  ],
  flies: [
    { at: 5, from: 'src.1', to: 'bin.0', text: 'pdf', icon: Puzzle },
    { at: 9, from: 'bin.0', to: 'src.1', text: 'pdf', icon: Puzzle },
  ],
  look: { 0: '' },
};

const PROMPTS = 'claude-prompts';
/** The skill says itself which tools it is for; the others lose it on the next sync. */
export const skillTargets: Story = {
  beats: [2300, 500, 900, 1500, 700, 500, 900, 500, 900, 500, 2600, 1700],
  says: [0, 1, 10, 11],
  gap: 190,
  cols: [
    [
      sheet(
        'file',
        'SKILL.md',
        [
          row(`name: ${PROMPTS}`),
          row('metadata:', { from: 2, typed: true }),
          row('targets: [claude]', { from: 3, typed: true, tone: 'new', indent: 1 }),
          review(5),
        ],
        { icon: FileText, w: 300 },
      ),
      button('go', 'resourceDetail.actions.edit', 1, {
        next: [...saveTwice(2, 5), ...thenSync(8, 9).next],
      }),
    ],
    [
      sheet('claude', 'Claude', [skill(PROMPTS)], { tool: 'claude', w: 270 }),
      sheet('codex', 'Codex', [skill(PROMPTS, { until: 10 })], { tool: 'codex', w: 270 }),
      sheet('gemini', 'Gemini', [skill(PROMPTS, { until: 10 })], { tool: 'gemini', w: 270 }),
    ],
  ],
  links: [
    { from: 'file', to: 'claude', on: 0 },
    { from: 'file', to: 'codex', on: 0, until: 10 },
    { from: 'file', to: 'gemini', on: 0, until: 10 },
  ],
  look: { 0: '' },
};

/** An agent is one file; it has a source of its own and goes to the tools that take agents. */
export const installAgent: Story = {
  beats: [1400, 500, 1100, 500, 2400, 900, 500, 2300, 1500],
  says: [0, 4, 6],
  gap: 110,
  cols: [
    [
      sheet(
        'repo',
        'acme/agents',
        [file('reviewer.md', { from: 2, control: { kind: 'tick', on: true } })],
        {
          icon: Github,
          w: 250,
        },
      ),
      button('go', 'install.url.findAgents', 1, {
        next: [
          { from: 2, name: 'install.url.install', what: 'agent', count: 1, press: 3 },
          ...thenSync(5, 6).next,
        ],
      }),
    ],
    [
      holder('src', 'layout.nav.agents', [file('reviewer.md', { from: 4, wait: 0.9 })], {
        icon: Bot,
        w: 250,
      }),
    ],
    [
      sheet('claude', 'Claude', [file('reviewer.md', { from: 7, wait: 0.5 })], {
        tool: 'claude',
        w: 240,
      }),
      sheet('cursor', 'Cursor', [file('reviewer.md', { from: 7, wait: 0.65 })], {
        tool: 'cursor',
        w: 240,
      }),
    ],
  ],
  links: [
    { from: 'src.0', to: 'claude.0', on: 7 },
    { from: 'src.0', to: 'cursor.0', on: 7, wait: 0.15 },
  ],
  flies: [{ at: 4, from: 'repo.0', to: 'src.0', text: 'reviewer.md', icon: FileText }],
  look: { 0: '' },
};

const TAKES = [
  ['claude', 'Claude'],
  ['cursor', 'Cursor'],
  ['opencode', 'OpenCode'],
];
/** Tools with a folder for agents get them; the others go without. */
export const agentSupport: Story = {
  beats: [1800, 2600, 2600, 2600, 1400],
  says: [0, 1, 2, 3],
  gap: 200,
  cols: [
    [holder('src', 'layout.nav.agents', [file('reviewer.md'), file('writer.md')], { icon: Bot })],
    [
      ...TAKES.map(([id, name], i) =>
        sheet(
          id,
          name,
          [row('reviewer.md, writer.md', { icon: FileText, from: 1, wait: 0.5 + i * 0.12 })],
          { tool: id, w: 290 },
        ),
      ),
      sheet(
        'codex',
        'Codex',
        [
          swap(
            { text: 'guide.demo.needsToml', words: true, from: 2, until: 3, tone: 'dim' },
            { text: 'reviewer.toml, writer.toml', icon: FileText, from: 3, wait: 0.5 },
          ),
        ],
        { tool: 'codex', w: 290 },
      ),
    ],
  ],
  links: TAKES.map(([to], i) => ({ from: 'src', to, on: 1, wait: 0.1 + i * 0.12 })),
  look: { 0: '' },
};

/** Codex reads another format, so once it is set up, a small program rewrites each file on the way there. */
export const agentConvert: Story = {
  beats: [2200, 900, 500, 1200, 2600, 900, 500, 3300, 1500],
  says: [0, 1, 7, 8],
  gap: 110,
  cols: [
    [
      sheet('src', 'reviewer.md', [row('name: reviewer'), row('description: …')], {
        icon: Bot,
        w: 240,
      }),
      button('go', 'config.extensions.download', 2, { from: 1, ...thenSync(5, 6) }),
    ],
    [
      sheet(
        'set',
        'config.yaml',
        [
          row('agents:', { from: 4, wait: 0.3 }),
          row('path: ~/.codex/agents', { from: 4, wait: 0.5, tone: 'new', indent: 1 }),
          row('extension: codex-agents', { from: 4, wait: 0.8, tone: 'new', indent: 1 }),
        ],
        { icon: FileText, w: 280, from: 4 },
      ),
      sheet('ext', 'codex-agents', [row('.md → .toml')], {
        icon: FileCog,
        end: 'extras.modal.colExtension',
        w: 280,
        from: 3,
      }),
    ],
    [
      sheet(
        'codex',
        'Codex',
        [
          file('reviewer.toml', { from: 7, wait: 1.4 }),
          row('name = "reviewer"', { from: 7, wait: 1.5, tone: 'new' }),
          row('description = "…"', { from: 7, wait: 1.6, tone: 'new' }),
        ],
        { tool: 'codex', w: 250 },
      ),
    ],
  ],
  flies: [
    { at: 7, from: 'src', to: 'ext', text: 'reviewer.md', icon: FileText },
    { at: 7, from: 'ext', to: 'codex.0', text: 'reviewer.toml', icon: FileText, wait: 0.8 },
  ],
  look: { 0: '' },
};

/** A name and a pattern make a SKILL.md to go on from. */
export const newSkill: Story = {
  beats: [900, 1900, 900, 500, 2600, 500, 2400, 600, 500, 900, 500, 800, 500, 2400, 1400],
  says: [0, 4, 5, 11],
  gap: 120,
  cols: [
    [
      sheet(
        'form',
        'newSkill.title',
        [
          row('weekly-report', { icon: Puzzle, from: 1, typed: true }),
          row('Generator', { words: true, control: { kind: 'radio', on: true } }),
          row('Reviewer', { words: true, control: { kind: 'radio' } }),
        ],
        { icon: FilePlus, w: 260 },
      ),
      button('go', 'newSkill.createSkill', 3, {
        next: [
          { from: 4, name: 'resourceDetail.actions.edit', press: 5 },
          ...saveTwice(6, 8),
          ...thenSync(11, 12).next,
        ],
      }),
    ],
    [
      sheet(
        'file',
        'SKILL.md',
        [
          row('name: weekly-report', { from: 4, wait: 0.4 }),
          row('description: …', { from: 4, wait: 0.55 }),
          row('guide.demo.report', { words: true, from: 6, typed: true, tone: 'new' }),
          review(8),
        ],
        { icon: FileText, from: 4, w: 280 },
      ),
    ],
    ['claude', 'codex'].map((id, i) =>
      sheet(
        id,
        ['Claude', 'Codex'][i],
        [skill('weekly-report', { from: 13, wait: 0.5 + i * 0.15 })],
        { tool: id, w: 240 },
      ),
    ),
  ],
  links: ['claude', 'codex'].map((to, i) => ({ from: 'file', to, on: 13, wait: i * 0.15 })),
  look: { 0: '' },
};
