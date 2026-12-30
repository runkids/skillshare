import {
  Bot,
  FileCog,
  FilePlus,
  FileText,
  Github,
  Library,
  Puzzle,
  SquareTerminal,
  Trash2,
} from 'lucide-react';
import { file, review, saveThenSync, saveTwice, skill, syncButton, thenSync, turn } from './kit';
import { button, holder, row, sheet, swap, type Story } from './story';

const SOURCE = 'settings.mode.demo.from';

/** A repo without the skill that was unticked: installed once, and a sync takes it to every tool. */
export const install: Story = {
  beats: [500, 1500, 700, 500, 1300, 500, 900, 500, 2400, 800, 500, 2400, 1400],
  says: [0, 4, 8],
  gap: 110,
  cols: [
    [
      sheet(
        'repo',
        'GitHub',
        [
          row('acme/skills', { from: 1, typed: true }),
          skill('code-review', { from: 4, control: { kind: 'tick', on: true } }),
          skill('pdf', { from: 4, wait: 0.1, control: { kind: 'tick', on: true, press: 5 } }),
          skill('release', { from: 4, wait: 0.2, control: { kind: 'tick', on: true } }),
        ],
        { icon: Github, w: 260 },
      ),
      button('go', 'install.url.findSkills', 3, {
        next: [
          { from: 4, name: 'install.url.install', what: 'skill', count: 3 },
          { from: 5, name: 'install.url.install', what: 'skill', count: 2, press: 7 },
          ...thenSync(9, 10).next,
        ],
      }),
    ],
    [
      holder(
        'src',
        SOURCE,
        [skill('code-review', { from: 8, wait: 0.9 }), skill('release', { from: 8, wait: 1.05 })],
        { w: 250 },
      ),
    ],
    ['claude', 'codex'].map((id, i) =>
      sheet(
        id,
        ['Claude', 'Codex'][i],
        [
          skill('code-review', { from: 11, wait: 0.5 + i * 0.1 }),
          skill('release', { from: 11, wait: 0.6 + i * 0.1 }),
        ],
        { tool: id, w: 240 },
      ),
    ),
  ],
  links: ['claude', 'codex'].map((to, i) => ({
    from: 'src',
    to,
    on: 11,
    wait: 0.1 + i * 0.1,
  })),
  flies: [
    { at: 8, from: 'repo.1', to: 'src.0', text: 'code-review', icon: Puzzle },
    { at: 8, from: 'repo.3', to: 'src.1', text: 'release', icon: Puzzle, wait: 0.15 },
  ],
  look: { 0: 'repo go', 8: '' },
};

/** The whole repo stays, with its Git history, and a pull brings what is new. */
export const tracked: Story = {
  beats: [1300, 900, 500, 900, 500, 2600, 1600, 900, 500, 1500, 900, 500, 2200, 1400],
  says: [0, 5, 6, 7],
  gap: 200,
  cols: [
    [
      holder(
        'repo',
        'acme/skills',
        [
          skill('react'),
          skill('vue'),
          skill('svelte', {
            from: 6,
            wait: 0.4,
            end: 'instructions.convert.status.new',
            endTone: 'new',
          }),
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
          skill('vue', { from: 5, wait: 1.05 }),
          skill('svelte', {
            from: 9,
            wait: 0.9,
            end: 'instructions.convert.status.new',
            endTone: 'new',
          }),
        ],
        {
          inner: { name: '_acme-skills', rows: 3, from: 5 },
          tools: [{ id: 'claude', from: 12 }],
          w: 290,
        },
      ),
      button('up', 'update.row.update', 8, { from: 6, ...thenSync(10, 11) }),
    ],
  ],
  links: [{ from: 'repo', to: 'src', on: 5, wait: 0.2 }],
  flies: [
    { at: 5, from: 'repo', to: 'src', text: 'acme/skills', icon: Github },
    { at: 9, from: 'repo.2', to: 'src.2', text: 'svelte', icon: Puzzle },
  ],
  look: { 0: '', 6: 'repo src up' },
};

/** New versions come in; what you changed yourself is left alone until you say so. */
export const update: Story = {
  beats: [1200, 900, 500, 1600, 900, 500, 2400, 1200, 500, 2500, 1500],
  says: [0, 1, 4, 6, 7],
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
        { icon: Github, w: 320 },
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

/** A CLI brings its own skill: agree to its command once, and later updates include it. */
export const cliSkill: Story = {
  beats: [2600, 900, 500, 2600, 500, 2500, 1900, 500, 2400, 1400],
  says: [0, 3, 5, 6],
  gap: 110,
  cols: [
    [
      holder('cli', 'Rex', [skill('rex', { end: 'install.url.demo.new', endTone: 'new' })], {
        icon: SquareTerminal,
        w: 250,
      }),
    ],
    [
      sheet(
        'ask',
        'cliSkills.accept.runs',
        [
          row('rex skill setup --agent claude --autostart=false', {
            from: 3,
            typed: true,
            icon: SquareTerminal,
          }),
        ],
        { from: 3, until: 5, w: 500 },
      ),
      button('go', 'cliSkills.setUp', 2, {
        next: [
          { from: 3, name: 'cliSkills.accept.run', press: 4 },
          { from: 6, name: 'update.tab.updateAll', press: 7 },
        ],
      }),
    ],
    [
      holder(
        'src',
        SOURCE,
        [
          swap(
            { text: 'rex', icon: Puzzle, until: 5, end: 'guide.demo.oldVersion', endTone: 'warn' },
            {
              text: 'rex',
              icon: Puzzle,
              from: 5,
              until: 6,
              wait: 0.9,
              end: 'update.status.updated',
              endTone: 'new',
            },
            { text: 'rex', icon: Puzzle, from: 6, until: 8, end: 'cliSkills.checkedOnUpdate' },
            {
              text: 'rex',
              icon: Puzzle,
              from: 8,
              wait: 0.9,
              end: 'update.status.updated',
              endTone: 'new',
            },
          ),
        ],
        { w: 330 },
      ),
    ],
  ],
  flies: [
    { at: 5, from: 'cli.0', to: 'src.0', text: 'rex', icon: Puzzle },
    { at: 8, from: 'cli.0', to: 'src.0', text: 'rex', icon: Puzzle },
  ],
  look: { 0: '' },
};

/** A hub lists skills; one press installs one into the source. */
export const hub: Story = {
  beats: [2000, 1000, 1000, 500, 1000, 500, 900, 500, 2000, 900, 500, 2200, 1300],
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
        next: [
          { from: 6, name: 'install.url.install', what: 'skill', count: 1, press: 7 },
          ...thenSync(9, 10).next,
        ],
      }),
    ],
    [
      holder('src', SOURCE, [skill('pdf', { from: 8, wait: 0.9 })], {
        w: 240,
        tools: [{ id: 'claude', from: 11 }],
      }),
    ],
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
    [
      sheet(
        'claude',
        'Claude',
        [row('extras.demo.own1', { words: true, from: 7, wait: 0.4, tone: 'new' })],
        { tool: 'claude', w: 280, end: 'settings.mode.demo.link' },
      ),
      sheet(
        'codex',
        'Codex',
        [
          swap(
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
        { tool: 'codex', w: 280, end: 'settings.mode.demo.copy' },
      ),
    ],
  ],
  links: [{ from: 'md', to: 'claude', on: 0 }],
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
  beats: [1100, 1000, 500, 900, 500, 1900, 800, 500, 1500, 900, 500, 1900, 700, 500, 1800],
  says: [0, 5, 9],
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
              { text: 'pdf', icon: Puzzle, from: 11, wait: 0.9 },
            ],
            control: { kind: 'go', label: 'resources.contextMenu.uninstall', from: 0, press: 2 },
          },
        ],
        { w: 300 },
      ),
      button('sure', 'resources.contextMenu.uninstall', 4, {
        from: 3,
        next: [...thenSync(6, 7).next, ...thenSync(12, 13).next],
      }),
    ],
    [
      holder(
        'bin',
        'trash.title',
        [
          {
            says: [{ text: 'pdf', icon: Puzzle, from: 5, until: 11, wait: 0.9 }],
            control: { kind: 'go', label: 'trash.actions.restore', from: 9, press: 10 },
          },
        ],
        { icon: Trash2, end: 'guide.demo.days', w: 300 },
      ),
    ],
  ],
  flies: [
    { at: 5, from: 'src.1', to: 'bin.0', text: 'pdf', icon: Puzzle },
    { at: 11, from: 'bin.0', to: 'src.1', text: 'pdf', icon: Puzzle },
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
    ],
  ],
  links: [
    { from: 'file', to: 'claude', on: 0 },
    { from: 'file', to: 'codex', on: 0, until: 10 },
  ],
  look: { 0: '' },
};

/** An agent is one file; it has a source of its own and goes to the tools that take it as it is. */
export const installAgent: Story = {
  beats: [1400, 500, 1100, 500, 2400, 900, 500, 2300, 2600, 1400],
  says: [0, 4, 7, 8],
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
      sheet(
        'codex',
        'Codex',
        [row('guide.demo.needsToml', { words: true, from: 8, tone: 'dim' })],
        { tool: 'codex', w: 240 },
      ),
    ],
  ],
  links: [{ from: 'src.0', to: 'claude.0', on: 7 }],
  flies: [{ at: 4, from: 'repo.0', to: 'src.0', text: 'reviewer.md', icon: FileText }],
  look: { 0: '' },
};

/** Codex reads another format, so once it is set up, a small program rewrites each file on the way there. */
export const agentConvert: Story = {
  beats: [2200, 900, 500, 1200, 1700, 700, 500, 900, 500, 3300, 1500],
  says: [0, 1, 9, 10],
  gap: 110,
  cols: [
    [
      sheet('src', 'reviewer.md', [row('name: reviewer'), row('description: …')], {
        icon: Bot,
        w: 240,
      }),
      button('go', 'config.extensions.download', 2, { from: 1, ...saveThenSync(5) }),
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
          file('reviewer.toml', { from: 9, wait: 1.4 }),
          row('name = "reviewer"', { from: 9, wait: 1.5, tone: 'new' }),
          row('description = "…"', { from: 9, wait: 1.6, tone: 'new' }),
        ],
        { tool: 'codex', w: 250 },
      ),
    ],
  ],
  flies: [
    { at: 9, from: 'src', to: 'ext', text: 'reviewer.md', icon: FileText },
    { at: 9, from: 'ext', to: 'codex.0', text: 'reviewer.toml', icon: FileText, wait: 0.8 },
  ],
  look: { 0: '' },
};

/** A name and a pattern make a SKILL.md to go on from. */
export const newSkill: Story = {
  beats: [900, 1900, 500, 900, 500, 2600, 500, 2400, 600, 500, 900, 500, 800, 500, 2400, 1400],
  says: [0, 5, 6, 12],
  gap: 120,
  cols: [
    [
      sheet(
        'form',
        'newSkill.title',
        [
          row('weekly-report', { icon: Puzzle, from: 1, typed: true }),
          row('newSkill.pattern.none.label', {
            words: true,
            control: { kind: 'radio', on: true, turns: [2] },
          }),
          row('newSkill.pattern.generator.label', {
            words: true,
            control: { kind: 'radio', press: 2 },
          }),
        ],
        { icon: FilePlus, w: 260 },
      ),
      button('go', 'newSkill.createSkill', 4, {
        next: [
          { from: 5, name: 'resourceDetail.actions.edit', press: 6 },
          ...saveTwice(7, 9),
          ...thenSync(12, 13).next,
        ],
      }),
    ],
    [
      sheet(
        'file',
        'SKILL.md',
        [
          row('name: weekly-report', { from: 5, wait: 0.4 }),
          row('description: …', { from: 5, wait: 0.55 }),
          row('guide.demo.report', { words: true, from: 7, typed: true, tone: 'new' }),
          review(9),
        ],
        { icon: FileText, from: 5, w: 280 },
      ),
    ],
    ['claude', 'codex'].map((id, i) =>
      sheet(
        id,
        ['Claude', 'Codex'][i],
        [skill('weekly-report', { from: 14, wait: 0.5 + i * 0.15 })],
        { tool: id, w: 240 },
      ),
    ),
  ],
  links: ['claude', 'codex'].map((to, i) => ({ from: 'file', to, on: 14, wait: i * 0.15 })),
  look: { 0: '' },
};
