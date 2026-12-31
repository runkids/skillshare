import {
  Anchor,
  Bot,
  Globe,
  Monitor,
  PackageOpen,
  Plug,
  Puzzle,
  Target,
  Terminal,
  Webhook,
} from 'lucide-react';
import { hook, plug, saveThenSync, skill, syncButton, thenSync, turn } from './kit';
import { button, holder, row, sheet, swap, type Story } from './story';

const GLOBAL = 'mcp.projects.globalServers';

/** An MCP that one tool has is taken over, and a sync gives it to the other. */
export const mcpImport: Story = {
  beats: [1700, 900, 500, 900, 500, 2500, 900, 500, 2500, 1500],
  says: [0, 1, 6],
  gap: 110,
  cols: [
    [
      sheet('claude', 'Claude', [plug('github')], { tool: 'claude', w: 240 }),
      sheet(
        'to',
        'layout.nav.targets',
        [row('Codex', { tool: 'codex', words: true, control: { kind: 'tick', press: 2 } })],
        { icon: Target, w: 240 },
      ),
      button('go', 'mcp.importCount.one', 4, { count: 1, ...thenSync(6, 7) }),
    ],
    [holder('mine', 'MCP', [plug('github', { from: 5, wait: 0.9 })], { icon: Plug, w: 250 })],
    [sheet('codex', 'Codex', [plug('github', { from: 8, wait: 0.9 })], { tool: 'codex', w: 240 })],
  ],
  flies: [
    { at: 5, from: 'claude.0', to: 'mine.0', text: 'github', icon: Plug },
    { at: 8, from: 'mine.0', to: 'codex.0', text: 'github', icon: Plug },
  ],
  look: { 0: '' },
};

/** Codex gets no tool that was unticked; OpenCode cannot filter, and keeps them all. */
export const mcpTools: Story = {
  beats: [1500, 500, 1500, 900, 500, 900, 500, 900, 500, 2300, 2600],
  says: [0, 3, 9, 10],
  gap: 190,
  cols: [
    [
      holder(
        'mcp',
        'github',
        [
          row('get_issue', { from: 2, control: { kind: 'tick', on: true } }),
          row('create_issue', { from: 2, control: { kind: 'tick', on: true, press: 4 } }),
        ],
        { icon: Plug },
      ),
      button('go', 'mcp.tools.load', 1, saveThenSync(2, 6)),
    ],
    [
      sheet('codex', 'Codex', [row('get_issue'), row('create_issue', { until: 9 })], {
        tool: 'codex',
        w: 280,
      }),
      sheet('opencode', 'OpenCode', [row('get_issue'), row('create_issue', { lit: [10] })], {
        tool: 'opencode',
        w: 280,
      }),
    ],
  ],
  look: { 0: '' },
};

/** The setup of every MCP is looked over, without starting any. */
export const mcpCheck: Story = {
  beats: [1500, 900, 500, 2600, 2000, 900, 500, 2400],
  says: [0, 3, 4],
  gap: 170,
  cols: [
    [
      holder(
        'mcp',
        'MCP',
        [
          turn(3, { text: 'github', icon: Plug }, { end: 'guide.demo.fine', endTone: 'new' }),
          swap(
            { text: 'postgres', icon: Plug, until: 3 },
            {
              text: 'postgres',
              icon: Plug,
              from: 3,
              until: 7,
              end: 'guide.demo.noCommand',
              endTone: 'bad',
            },
            { text: 'postgres', icon: Plug, from: 7, end: 'guide.demo.fine', endTone: 'new' },
          ),
        ],
        { icon: Plug, w: 330 },
      ),
      button('go', 'mcp.check.button', 2, {
        next: [{ from: 3, name: 'mcp.check.rerun', press: 6 }],
      }),
    ],
    [
      sheet('term', 'guide.demo.terminal', [row('$ brew install uv', { from: 4, typed: true })], {
        icon: Terminal,
        dark: true,
        w: 290,
        from: 4,
      }),
    ],
  ],
  look: { 0: 'mcp go', 4: '' },
};

/** One project goes without a global MCP; the others keep it. */
export const mcpOff: Story = {
  beats: [1900, 1000, 500, 1100, 500, 2600, 1500],
  says: [0, 1, 5],
  gap: 200,
  cols: [
    [holder('all', GLOBAL, [plug('github')], { icon: Globe }), syncButton(4)],
    [
      sheet(
        'in',
        'my-app',
        [
          {
            ...swap(
              { text: 'github', icon: Plug, until: 3 },
              {
                text: 'github',
                icon: Plug,
                from: 3,
                tone: 'dim',
                end: 'mcp.projects.offBadge',
              },
            ),
            control: { kind: 'switch', on: true, press: 2 },
          },
        ],
        { tool: 'claude', w: 320 },
      ),
      sheet('out', 'blog', [plug('github', { lit: [5, 6] })], { tool: 'claude', w: 320 }),
    ],
  ],
  look: { 0: '' },
};

const MOMENTS = [
  ['claude', 'Claude', 'PreToolUse'],
  ['codex', 'Codex', 'PreToolUse'],
  ['gemini', 'Gemini', 'BeforeTool'],
];
/** Every tool writes a hook its own way; here, one hook holds a version for each. */
export const hookFormats: Story = {
  beats: [1500, 700, 700, 1600, 1500, 900, 500, 1200, 500, 2400, 1400],
  says: [0, 1, 4],
  gap: 200,
  cols: [
    [
      holder(
        'hook',
        './check.sh',
        MOMENTS.map(([tool, name, event], i) =>
          row(name, { tool, words: true, from: [4, 7, 9][i], wait: i ? 0.3 : 0.9, end: event }),
        ),
        { icon: Webhook, w: 290 },
      ),
      button('copy', 'hooks.copyFrom', 6, {
        from: 5,
        who: 'Claude',
        next: [{ from: 7, name: 'hooks.copyFrom', who: 'Claude', press: 8 }],
      }),
    ],
    MOMENTS.map(([id, name, event], i) =>
      sheet(id, name, [hook('./check.sh'), row(event, { from: i + 1, tone: 'new' })], {
        tool: id,
        w: 290,
      }),
    ),
  ],
  flies: [{ at: 4, from: 'claude.1', to: 'hook.0', text: MOMENTS[0][2], icon: Anchor }],
  look: { 0: '' },
};

/** Ticked hooks are taken over; the others stay with the tool. */
export const hookImport: Story = {
  beats: [1900, 1000, 500, 900, 500, 2600, 1500],
  says: [0, 1, 5],
  gap: 200,
  cols: [
    [
      sheet(
        'claude',
        'Claude',
        [
          hook('./lint.sh', { control: { kind: 'tick', press: 2 } }),
          hook('./notify.sh', { control: { kind: 'tick' }, lit: [5, 6] }),
        ],
        { tool: 'claude', w: 290 },
      ),
      button('go', 'hooks.importSave', undefined, {
        count: 0,
        next: [{ from: 2, name: 'hooks.importSave', count: 1, press: 4 }],
      }),
    ],
    [holder('mine', 'Hooks', [hook('./lint.sh', { from: 5, wait: 0.9 })], { icon: Webhook })],
  ],
  flies: [{ at: 5, from: 'claude.0', to: 'mine.0', text: './lint.sh', icon: Anchor }],
  look: { 0: '' },
};

/** The program's hook in a tool's file: there from `from`, taken out after the block. */
const written = (from: number, wait = 0) => ({
  says: [
    { text: 'pane-status', icon: Anchor, from, until: 8, wait, tone: 'new' as const },
    { text: 'pane-status', icon: Anchor, from: 8, until: 9, tone: 'struck' as const },
  ],
});

/** A program wrote into two tools by itself; blocked, its hooks go and come back only until a sync. */
export const hookBlock: Story = {
  beats: [900, 2300, 900, 1500, 1100, 700, 1100, 700, 2600, 1500],
  says: [0, 3, 5, 8],
  gap: 190,
  cols: [
    [
      sheet('claude', 'Claude', [hook('./lint.sh'), written(1)], { tool: 'claude', w: 270 }),
      sheet('codex', 'Codex', [written(1, 0.4)], { tool: 'codex', w: 270 }),
    ],
    [
      holder(
        'page',
        'Hooks',
        [
          hook('./lint.sh', { from: 3, end: 'Skillshare' }),
          turn(
            8,
            { text: 'pane-status', icon: Anchor, from: 3, wait: 0.3, tone: 'new', end: 'Pane app' },
            { tone: 'struck', wait: 0, end: 'hooks.board.state.blocked' },
          ),
        ],
        { icon: Webhook, w: 290 },
      ),
      button('go', 'hooks.board.block', 5, {
        from: 4,
        next: [{ from: 6, name: 'hooks.board.blockRemove.other', count: 2, press: 7 }],
      }),
    ],
  ],
  look: { 0: '' },
};

/** Git runs the check before it commits, and does not commit when it fails. */
export const hookGit: Story = {
  beats: [1000, 2000, 2200, 2700, 1500],
  says: [0, 2, 3],
  gap: 190,
  cols: [
    [
      sheet(
        'term',
        'my-app',
        [
          row('$ git commit', { from: 1, typed: true }),
          row('guide.demo.noCommit', { words: true, from: 3, tone: 'bad', wait: 0.4 }),
        ],
        { icon: Terminal, dark: true, w: 290 },
      ),
    ],
    [
      holder(
        'hook',
        'pre-commit',
        [
          swap(
            { text: './check.sh', icon: Anchor, until: 3 },
            {
              text: './check.sh',
              icon: Anchor,
              from: 3,
              end: 'guide.demo.failed',
              endTone: 'bad',
            },
          ),
        ],
        { icon: Webhook, from: 2, w: 290 },
      ),
    ],
  ],
  links: [{ from: 'term', to: 'hook', on: 2 }],
  look: { 0: '' },
};

const kit = (rest = {}) => row('review-kit', { icon: PackageOpen, ...rest });
/** One package with several things in it, installed from here into both tools at once. */
export const plugins: Story = {
  beats: [2800, 1200, 700, 500, 1000, 500, 800, 500, 900, 500, 900, 500, 2600, 1500],
  says: [0, 1, 10],
  gap: 90,
  cols: [
    [
      holder(
        'box',
        'review-kit',
        [
          skill('code-review', { end: 'Skill' }),
          plug('github', { end: 'MCP' }),
          hook('./test.sh', { end: 'Hook' }),
        ],
        { icon: PackageOpen, w: 270 },
      ),
    ],
    [
      sheet(
        'add',
        'plugins.add',
        [
          row('acme/review-kit', { icon: PackageOpen, from: 1, typed: true }),
          row('Claude', {
            tool: 'claude',
            words: true,
            from: 4,
            control: { kind: 'tick', press: 5 },
          }),
          row('Codex', {
            tool: 'codex',
            words: true,
            from: 4,
            control: { kind: 'tick', press: 7 },
          }),
        ],
        { icon: PackageOpen, w: 270, from: 1 },
      ),
      button('go', 'plugins.discover', 3, {
        from: 1,
        next: [
          { from: 4, name: 'plugins.preview', press: 9 },
          { from: 10, name: 'plugins.apply', press: 11 },
        ],
      }),
    ],
    ['claude', 'codex'].map((id, i) =>
      sheet(id, ['Claude', 'Codex'][i], [kit({ from: 12, wait: 0.9 + i * 0.15 })], {
        tool: id,
        w: 250,
      }),
    ),
  ],
  flies: ['claude.0', 'codex.0'].map((to, i) => ({
    at: 12,
    from: 'box',
    to,
    text: 'review-kit',
    icon: PackageOpen,
    wait: i * 0.15,
  })),
  look: { 0: 'box', 1: '' },
};

/** A plugin a tool has joins the list, and nothing about it changes in the tool. */
export const pluginImport: Story = {
  beats: [1900, 900, 500, 900, 500, 2800, 1600],
  says: [0, 1],
  gap: 200,
  cols: [
    [
      sheet('claude', 'Claude', [kit({ control: { kind: 'tick', press: 2 } })], {
        tool: 'claude',
        w: 270,
      }),
      button('go', 'plugins.importSelected', undefined, {
        count: 0,
        next: [{ from: 2, name: 'plugins.importSelected', count: 1, press: 4 }],
      }),
    ],
    [
      holder('mine', 'Plugins', [kit({ from: 5, wait: 0.9, end: 'Claude' })], {
        icon: PackageOpen,
        w: 290,
      }),
    ],
  ],
  flies: [{ at: 5, from: 'claude.0', to: 'mine.0', text: 'review-kit', icon: PackageOpen }],
  look: { 0: '' },
};

/** One command that adds the plugin, for somebody else to run. */
export const pluginShare: Story = {
  beats: [1600, 900, 500, 2400, 1300, 900, 500, 1000, 500, 1800, 1500],
  says: [0, 1, 4],
  gap: 170,
  cols: [
    [
      holder('mine', 'Plugins', [kit()], { icon: PackageOpen, w: 280 }),
      button('go', 'plugins.copyShare', 2),
    ],
    [
      sheet(
        'term',
        'guide.demo.terminal',
        [row('$ skillshare plugin add …', { from: 3, wait: 0.9 })],
        {
          icon: Terminal,
          dark: true,
          w: 300,
        },
      ),
      holder(
        'mate',
        'Plugins',
        [
          kit({ from: 4, wait: 0.4 }),
          {
            says: [
              { text: 'Claude', tool: 'claude', words: true, from: 4, until: 9, wait: 0.6 },
              {
                text: 'Claude',
                tool: 'claude',
                words: true,
                from: 9,
                end: 'plugins.outcome.installed',
                endTone: 'new',
              },
            ],
            control: { kind: 'tick', press: 6 },
          },
        ],
        { icon: PackageOpen, w: 300 },
      ),
      button('apply', 'Apply', 8, { from: 7 }),
    ],
  ],
  frames: [
    { name: 'gitSync.demo.here', icon: Monitor, around: 'mine go' },
    { name: 'guide.demo.teammate', icon: Monitor, around: 'term mate apply' },
  ],
  flies: [{ at: 3, from: 'go', to: 'term.0', text: 'skillshare plugin add …', icon: Terminal }],
  look: { 0: '' },
};

/** An agent that sync does not reach reads the skills through an MCP instead. */
export const mcpServe: Story = {
  beats: [2200, 1500, 500, 800, 500, 2600, 1200, 2600, 1500],
  says: [0, 1, 6],
  gap: 230,
  cols: [
    [
      holder(
        'src',
        'settings.mode.demo.from',
        [skill('code-review'), skill('pdf', { from: 6, tone: 'new' })],
        { w: 270 },
      ),
      sheet('add', 'mcp.addServer', [plug('skillshare', { from: 1 })], { icon: Plug }),
      button('go', 'common.save', 2, thenSync(3, 4)),
    ],
    [
      sheet(
        'agent',
        'context.mcp.agent',
        [
          plug('skillshare', { from: 5, end: 'MCP' }),
          skill('code-review', { from: 5, wait: 0.9 }),
          skill('pdf', { from: 7, wait: 0.5, tone: 'new' }),
        ],
        { icon: Bot, w: 290 },
      ),
    ],
  ],
  links: [{ from: 'src', to: 'agent.0', on: 5, wait: 0.4, dash: true }],
  look: { 0: '' },
};

/** Two things out of a package, kept like the skills and MCPs one already has. */
export const pluginUnpack: Story = {
  beats: [1500, 900, 500, 900, 500, 900, 500, 900, 500, 2000, 900, 500, 2200, 1300],
  says: [0, 1, 9],
  gap: 200,
  cols: [
    [
      sheet(
        'box',
        'review-kit',
        [
          skill('code-review', { control: { kind: 'tick', press: 2 } }),
          skill('changelog', { control: { kind: 'tick' } }),
          plug('github', { control: { kind: 'tick', press: 4 } }),
        ],
        { icon: PackageOpen, w: 290 },
      ),
      button('go', 'plugins.preview', 6, {
        next: [{ from: 7, name: 'plugins.apply', press: 8 }, ...thenSync(10, 11).next],
      }),
    ],
    [
      holder('src', 'settings.mode.demo.from', [skill('code-review', { from: 9, wait: 0.9 })], {
        w: 270,
        tools: [{ id: 'claude', from: 12 }],
      }),
      holder('servers', 'MCP', [plug('github', { from: 9, wait: 1.05 })], {
        icon: Plug,
        w: 270,
        tools: [{ id: 'claude', from: 12 }],
      }),
    ],
  ],
  flies: [
    { at: 9, from: 'box.0', to: 'src.0', text: 'code-review', icon: Puzzle },
    { at: 9, from: 'box.2', to: 'servers.0', text: 'github', icon: Plug, wait: 0.15 },
  ],
  look: { 0: '' },
};
