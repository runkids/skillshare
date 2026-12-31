import {
  Bot,
  Brain,
  Check,
  FileCog,
  FileText,
  FolderPlus,
  Globe,
  Pencil,
  Target,
} from 'lucide-react';
import { file, leave, saveThenSync, syncButton } from './kit';
import { button, holder, row, sheet, swap, type Says, type Story } from './story';

const [ONE, TWO] = ['extras.demo.shared1', 'extras.demo.shared2'];
const line = (text: string, rest: Omit<Says, 'text'> = {}) => row(text, { words: true, ...rest });

/** One file goes to one place, under the name that tool looks for. */
export const extraFile: Story = {
  beats: [1700, 900, 500, 2700, 1500],
  says: [0, 3],
  gap: 210,
  cols: [
    [holder('src', 'layout.nav.extras', [file('system.md')], { icon: FolderPlus }), syncButton(2)],
    [
      sheet('pi', 'Pi', [file('APPEND_SYSTEM.md', { from: 3, wait: 0.5 })], {
        tool: 'pi',
        w: 290,
      }),
    ],
  ],
  links: [{ from: 'src.0', to: 'pi.0', on: 3 }],
  look: { 0: '' },
};

/** One tool leaves a file out; the other keeps them all. */
export const extraPick: Story = {
  beats: [1600, 900, 500, 900, 500, 800, 400, 800, 500, 2500, 1400],
  says: [0, 7],
  gap: 200,
  cols: [
    [
      holder('src', 'commands', [file('review.md'), file('ship.md'), file('legacy.md')], {
        icon: FolderPlus,
      }),
    ],
    [
      sheet(
        'claude',
        'Claude',
        [file('review.md'), file('ship.md'), leave('legacy.md', FileText, 4, 9, 'row')],
        { tool: 'claude', w: 290 },
      ),
      button('go', 'extras.editTarget', 2, saveThenSync(3, 6)),
      sheet('opencode', 'OpenCode', [file('review.md'), file('ship.md'), file('legacy.md')], {
        tool: 'opencode',
        w: 290,
      }),
    ],
  ],
  links: [
    { from: 'src', to: 'claude', on: 0 },
    { from: 'src', to: 'opencode', on: 0 },
  ],
  look: { 0: '' },
};

/** The same files, but Gemini gets them rewritten on the way. */
export const extraConvert: Story = {
  beats: [2200, 900, 500, 1500, 900, 500, 900, 500, 900, 500, 3300, 1500],
  says: [0, 1, 10, 11],
  gap: 110,
  cols: [
    [
      holder('src', 'commands', [file('review.md'), file('test.md')], { icon: FolderPlus, w: 240 }),
      button('go', 'config.extensions.download', 2, { from: 1, ...saveThenSync(6) }),
    ],
    [
      sheet(
        'claude',
        'Claude',
        [file('review.md', { from: 10, wait: 0.5 }), file('test.md', { from: 10, wait: 0.6 })],
        { tool: 'claude', w: 300 },
      ),
      sheet('ext', 'gemini-commands', [row('.md → .toml')], {
        icon: FileCog,
        end: 'extras.modal.colExtension',
        w: 300,
        from: 3,
      }),
    ],
    [
      sheet(
        'gemini',
        'Gemini',
        [
          row('gemini-commands', { from: 4, control: { kind: 'radio', press: 5 } }),
          file('review.toml', { from: 10, wait: 1.4 }),
          file('test.toml', { from: 10, wait: 1.5 }),
        ],
        { tool: 'gemini', w: 240 },
      ),
    ],
  ],
  links: [{ from: 'src', to: 'claude', on: 10 }],
  flies: [
    { at: 10, from: 'src', to: 'ext', text: 'commands', icon: FileText },
    { at: 10, from: 'ext', to: 'gemini.1', text: '.toml', icon: FileText, wait: 0.8 },
  ],
  look: { 0: '' },
};

/** The shared rules come in by a line that reads them, or by a copy on top; your own stay. */
export const instructionsOwn: Story = {
  beats: [2000, 900, 500, 2700, 900, 500, 900, 500, 2900, 1700],
  says: [0, 1, 4, 9],
  gap: 190,
  cols: [
    [
      sheet('all', 'AGENTS.md', [line(ONE), line(TWO)], {
        icon: FileText,
        end: 'guide.demo.shared',
        w: 260,
      }),
      sheet(
        'list',
        'layout.nav.targets',
        [
          row('Claude', { tool: 'claude', words: true, control: { kind: 'switch', press: 2 } }),
          row('Codex', { tool: 'codex', words: true, control: { kind: 'switch', press: 5 } }),
        ],
        { icon: Target, w: 260 },
      ),
      button('go', 'instructions.own.confirm', 7, { from: 6 }),
    ],
    [
      sheet(
        'claude',
        'CLAUDE.md',
        [row('@AGENTS.md', { from: 3, wait: 0.5, tone: 'new' }), line('extras.demo.own1')],
        { tool: 'claude', end: 'Claude', w: 290 },
      ),
      sheet(
        'codex',
        'AGENTS.md',
        [
          line(ONE, { from: 8, wait: 0.9, tone: 'new' }),
          line(TWO, { from: 8, wait: 1, tone: 'new' }),
          line('extras.demo.own2'),
        ],
        { tool: 'codex', end: 'Codex', w: 290 },
      ),
    ],
  ],
  links: [{ from: 'all', to: 'claude.0', on: 3 }],
  flies: [{ at: 8, from: 'all', to: 'codex.0', text: 'AGENTS.md', icon: FileText }],
  look: { 0: '' },
};

/** What was in CLAUDE.md moves to AGENTS.md, which other tools read as well. */
export const instructionsConvert: Story = {
  beats: [1800, 900, 500, 3000, 2200, 1400],
  says: [0, 3, 4],
  gap: 110,
  cols: [
    [
      sheet(
        'claude',
        'CLAUDE.md',
        [
          swap(
            { text: ONE, words: true, until: 3 },
            { text: '@AGENTS.md', from: 3, wait: 0.9, tone: 'new' },
          ),
          line(TWO, { until: 3 }),
        ],
        { tool: 'claude', w: 250 },
      ),
      button('go', 'instructions.convert.run', 2),
    ],
    [
      sheet(
        'all',
        'AGENTS.md',
        [line(ONE, { from: 3, wait: 0.9 }), line(TWO, { from: 3, wait: 1 })],
        { icon: FileText, w: 250, from: 3 },
      ),
    ],
    [sheet('codex', 'Codex', [], { tool: 'codex', w: 210, from: 4 })],
  ],
  links: [{ from: 'all', to: 'codex', on: 4 }],
  flies: [{ at: 3, from: 'claude', to: 'all', text: 'CLAUDE.md', icon: FileText }],
  look: { 0: '' },
};

const NOTES = 'guide.chapter.memory';
/** A few lines in each tool's file tell it where the notes are. The notes stay where they are. */
export const memoryConnect: Story = {
  beats: [2200, 900, 500, 1000, 500, 3000, 2300],
  says: [0, 2, 6],
  gap: 200,
  cols: [
    [
      holder('notes', NOTES, [file('index.md'), file('release.md')], { icon: Brain }),
      button('go', 'memory.reads.connect', 2, {
        next: [{ from: 3, name: 'memory.connect.apply.other', count: 2, press: 4 }],
      }),
    ],
    ['claude', 'codex'].map((tool, i) =>
      sheet(
        tool,
        ['CLAUDE.md', 'AGENTS.md'][i],
        [
          line(['extras.demo.own1', 'extras.demo.own2'][i]),
          row('## Shared memory', { from: 5, wait: 0.9 + i * 0.1, tone: 'new' }),
        ],
        { tool, w: 290 },
      ),
    ),
  ],
  flies: ['claude.1', 'codex.1'].map((to, i) => ({
    at: 5,
    from: 'go',
    to,
    text: '## Shared memory',
    wait: i * 0.1,
  })),
  look: { 0: '' },
};

/** A mark goes into the notes; a new conversation that knows it can read them. */
export const memoryCheck: Story = {
  beats: [1100, 500, 2100, 500, 900, 500, 1300, 2600, 500, 900, 500, 2000, 500, 1400],
  says: [0, 4, 7, 9],
  gap: 200,
  cols: [
    [
      holder(
        'notes',
        NOTES,
        [
          file('index.md'),
          swap({
            text: 'ss-4f2a',
            icon: Check,
            from: 2,
            until: 11,
            wait: 0.2,
            end: 'guide.demo.mark',
          }),
        ],
        { icon: Brain },
      ),
      button('go', 'memory.trial.copy', 1, {
        next: [
          { from: 2, name: 'memory.trial.pasted', press: 3 },
          { from: 4, name: 'memory.trial.copy', press: 5 },
          { from: 6, name: 'memory.trial.same', press: 8 },
          { from: 9, name: 'memory.trial.copy', press: 10 },
          { from: 11, name: 'memory.trial.cleaned', press: 12 },
        ],
      }),
    ],
    [
      sheet(
        'chat',
        'Codex',
        [
          line('guide.demo.askMark', { tone: 'me', from: 6, wait: 0.3 }),
          row('ss-4f2a', { from: 7, wait: 0.9, tone: 'new' }),
        ],
        { tool: 'codex', end: 'guide.demo.newChat', w: 300, from: 6 },
      ),
    ],
  ],
  flies: [{ at: 7, from: 'notes.1', to: 'chat.1', text: 'ss-4f2a', icon: Check }],
  look: { 0: '' },
};

/** A chat in the browser cannot read files of this computer, so what the notes say about the task is pasted in. */
export const memoryPrompt: Story = {
  beats: [900, 1300, 2300, 1900, 1500, 2300, 500, 2400, 2200, 1200],
  says: [0, 3, 5, 7],
  gap: 180,
  cols: [
    [
      sheet(
        'brief',
        'memory.brief.next',
        [
          line('memory.demo.task', { from: 3, typed: true }),
          // The smallest size is the one it starts with; a larger one holds more notes.
          {
            says: [
              { text: 'memory.brief.size', words: true, end: '2,000', until: 5 },
              { text: 'memory.brief.size', words: true, end: '6,000', endTone: 'new', from: 5 },
            ],
            control: { kind: 'row', press: 5 },
          },
        ],
        { icon: Pencil, from: 3, w: 290 },
      ),
      holder(
        'notes',
        NOTES,
        [file('release.md', { control: { kind: 'tick', turns: [4] } }), file('style.md')],
        { icon: Brain, w: 290 },
      ),
      button('go', 'memory.brief.copy', 6, { from: 4 }),
    ],
    [
      sheet(
        'chat',
        'ChatGPT',
        [
          line('memory.demo.task', { from: 1, tone: 'me' }),
          line('guide.demo.askHow', { from: 2 }),
          file('release.md', { from: 7, wait: 0.9, tone: 'me' }),
          line('memory.demo.does', { from: 8, tone: 'new' }),
        ],
        { icon: Globe, end: 'guide.demo.browser', w: 300 },
      ),
    ],
  ],
  flies: [{ at: 7, from: 'notes.0', to: 'chat.2', text: 'release.md', icon: FileText }],
  look: { 0: '' },
};

/** Agents follow the links from the index. The map walks the same way and shows the note it never gets to. */
export const memoryGraph: Story = {
  beats: [2300, 900, 500, 3000, 900, 500, 2300, 900, 500, 3000],
  says: [0, 3, 6, 9],
  gap: 120,
  cols: [
    [
      sheet(
        'index',
        'index.md',
        [file('release.md'), file('ports.md', { from: 9, wait: 0.5, tone: 'new' })],
        { icon: Brain, w: 260 },
      ),
      button('go', 'memory.graph.walk', 2, {
        until: 9,
        who: 'index.md',
        next: [
          { from: 4, name: 'memory.graph.each', press: 5 },
          { from: 7, name: 'memory.fix.unindexed.action', who: 'index.md', press: 8 },
        ],
      }),
    ],
    [
      sheet('release', 'release.md', [], { icon: FileText, w: 230 }),
      sheet(
        'ports',
        'ports.md',
        [
          swap(
            { text: 'guide.demo.noLink', words: true, tone: 'warn', from: 3, until: 9, wait: 1.5 },
            {
              text: 'guide.demo.linked',
              words: true,
              tone: 'new',
              from: 9,
              icon: Check,
              wait: 0.9,
            },
          ),
        ],
        { icon: FileText, w: 230, lit: [6, 7, 8] },
      ),
    ],
    [sheet('ci', 'ci.md', [], { icon: FileText, w: 180 })],
  ],
  links: [
    { from: 'index.0', to: 'release', on: 3 },
    { from: 'release', to: 'ci', on: 3, wait: 0.7 },
    { from: 'index.1', to: 'ports', on: 9, wait: 0.6 },
  ],
  look: { 0: '' },
};

/** The agent says what it would tidy; the notes change once you agree. */
export const memoryTidy: Story = {
  beats: [1700, 900, 500, 2600, 1100, 500, 2300, 1400],
  says: [0, 2, 3, 5],
  gap: 200,
  cols: [
    [
      holder(
        'notes',
        NOTES,
        [file('release.md'), file('release-2.md', { until: 6 }), file('old-api.md', { until: 6 })],
        { icon: Brain },
      ),
      button('go', 'memory.copyPrompt', 2),
    ],
    [
      sheet(
        'chat',
        'Claude',
        [
          line('guide.demo.merge', { from: 3, wait: 0.9 }),
          line('guide.demo.drop', { from: 3, wait: 1.1 }),
          {
            says: [
              { text: 'guide.demo.ok', words: true, from: 4, until: 6 },
              { text: 'guide.demo.done', words: true, from: 6, tone: 'new' },
            ],
            control: { kind: 'go', label: 'guide.demo.agree', from: 4, press: 5 },
          },
        ],
        { tool: 'claude', w: 320 },
      ),
    ],
  ],
  flies: [{ at: 3, from: 'go', to: 'chat', text: 'memory.dream', icon: Bot }],
  look: { 0: '' },
};

/** A keyword still brings up the retired runner. Keep the note without recommending it. */
export const memoryArchive: Story = {
  beats: [950, 1300, 1250, 650, 750, 1600, 650, 2300, 1000, 750, 2900, 2100, 2600, 3000],
  says: [0, 3, 7, 9, 11, 13],
  cols: [
    [
      sheet(
        'search',
        'memory.searchShort',
        [
          row('CI', { typed: true }),
          file('release.md', { from: 1, tone: 'new' }),
          file('runner.md', { from: 1, until: 7, control: { kind: 'row', press: 2 } }),
        ],
        { icon: Brain, until: 10 },
      ),
      button('recent', 'memory.recap', 9, { from: 8, until: 10 }),
    ],
    [
      sheet(
        'note',
        'runner.md',
        [
          row('> Keywords: CI'),
          swap(
            { text: 'guide.demo.retired', words: true, typed: true, from: 5, until: 7 },
            { text: 'memory.archived', words: true, tone: 'new', from: 7 },
          ),
        ],
        { from: 3, until: 10, icon: FileText },
      ),
      button('actions', 'instructions.shared.more', 3, {
        from: 3,
        until: 10,
        next: [
          { from: 4, name: 'memory.archive', press: 4 },
          { from: 5, name: 'memory.archive.confirm', press: 6 },
          { from: 7, name: 'memory.archive.restore' },
        ],
      }),
    ],
    [
      sheet(
        'changes',
        'memory.recap',
        [file('runner.md', { end: 'memory.recap.kind.archived', tone: 'new' })],
        { from: 10, until: 11, w: 310 },
      ),
      sheet(
        'review',
        'release.md',
        [
          swap(
            { text: 'memory.properties.interval', words: true, until: 12 },
            {
              text: 'memory.fix.review_due.notice',
              words: true,
              from: 12,
              until: 13,
              tone: 'warn',
            },
            { text: 'x-skillshare-watch: docs/ci.md', from: 13 },
          ),
          swap(
            { text: 'x-skillshare-review-interval: 90d', until: 12 },
            { text: 'memory.fix.review_due.action', words: true, from: 12, until: 13, icon: Check },
            // A reminder the note asked for itself, in a project: the file it names has changed.
            { text: 'guide.demo.sourceChanged', words: true, from: 13, tone: 'warn' },
          ),
        ],
        { from: 11, w: 350 },
      ),
    ],
  ],
  look: {
    0: 'search',
    2: 'search note actions',
    8: 'search recent note actions',
    10: 'changes',
    11: 'review',
  },
};

/** Half-done work becomes a note, and another conversation goes on from it. */
export const handoff: Story = {
  beats: [900, 1700, 2600, 1300, 500, 2400, 1700],
  says: [0, 2, 3],
  gap: 110,
  cols: [
    [
      sheet(
        'one',
        'Claude',
        [
          line('guide.demo.half', { from: 1 }),
          line('guide.demo.next', { from: 1, tone: 'dim', wait: 0.3 }),
        ],
        { tool: 'claude', w: 260 },
      ),
    ],
    [
      holder('note', 'memory.handoff.title', [file('login.md', { from: 2, wait: 0.9 })], {
        icon: Brain,
        w: 240,
      }),
      button('go', 'memory.handoff.copyForAgent', 4, { from: 3 }),
    ],
    [
      sheet(
        'two',
        'Codex',
        [
          file('login.md', { from: 5, wait: 0.9 }),
          line('guide.demo.next', { from: 6, tone: 'new' }),
        ],
        { tool: 'codex', w: 260, end: 'guide.demo.newChat', from: 3 },
      ),
    ],
  ],
  flies: [
    { at: 2, from: 'one', to: 'note.0', text: 'login.md', icon: FileText },
    { at: 5, from: 'note.0', to: 'two.0', text: 'login.md', icon: FileText },
  ],
  look: { 0: '' },
};
