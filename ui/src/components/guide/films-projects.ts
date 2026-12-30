import {
  Anchor,
  Bot,
  Check,
  FileText,
  Folder,
  FolderGit2,
  Folders,
  Globe,
  ListChecks,
  Monitor,
  PackageOpen,
  Plug,
  Plus,
  Puzzle,
  Terminal,
} from 'lucide-react';
import { file, hook, leave, plug, project, skill, thenSync } from './kit';
import { button, holder, row, sheet, type Row, type Story } from './story';

/*
 * A project is a folder one can look into, and what it gets are cards that land in it. Each clip
 * has another project beside it, or another computer, where that does not happen.
 */

const agent = (name: string, rest = {}) => row(name, { icon: Bot, ...rest });
/** What a repo in project mode holds: its settings, and the folders with its own skills and the like. */
const setup = (from: number, wait: number) => [
  file('config.yaml', { from, wait }),
  skill('skills', { from, wait: wait + 0.15 }),
  agent('agents', { from, wait: wait + 0.3 }),
];
/** The two kinds side by side: the setup stays with you, or is in the repo and travels with it. */
export const projectKinds: Story = {
  beats: [2400, 2600, 2600, 2900, 1500, 1500],
  says: [0, 1, 2, 3, 5],
  gap: 100,
  cols: [
    [
      holder('src', 'guide.demo.yours', [file('config.yaml'), skill('skills'), agent('agents')], {
        w: 230,
      }),
    ],
    [
      project('added', 'my-app', [skill('skills', { from: 1, wait: 0.5 })], {
        tools: [{ id: 'claude' }],
        w: 250,
      }),
      project('held', 'team-app', setup(2, 0.4), {
        inner: { name: '.skillshare', rows: 3, from: 2 },
        tools: [{ id: 'claude' }],
        w: 250,
      }),
    ],
    [
      project(
        'added2',
        'my-app',
        [row('guide.demo.noSetup', { words: true, tone: 'dim', from: 4 })],
        { w: 250, from: 3 },
      ),
      project('held2', 'team-app', setup(3, 0.9), {
        inner: { name: '.skillshare', rows: 3, from: 3 },
        w: 250,
        from: 3,
      }),
    ],
  ],
  frames: [
    { name: 'gitSync.demo.here', icon: Monitor, around: 'src added held' },
    { name: 'guide.demo.teammate', icon: Monitor, around: 'added2 held2', from: 3 },
  ],
  links: [{ from: 'src.1', to: 'added.0', on: 1 }],
  flies: [
    { at: 3, from: 'added', to: 'added2', text: 'git clone', icon: FolderGit2 },
    { at: 3, from: 'held', to: 'held2', text: 'git clone', icon: FolderGit2, wait: 0.15 },
  ],
  look: { 0: 'gitSync.demo.here', 3: '' },
  lookTall: { 0: 'src added', 2: 'held', 3: 'guide.demo.teammate' },
};

/** The folder that was added gets the skills; the one next to it does not. */
export const addProject: Story = {
  beats: [1500, 1400, 700, 500, 2400, 900, 500, 2600, 1600],
  says: [0, 1, 4, 6],
  gap: 200,
  cols: [
    [
      holder('src', 'settings.mode.demo.from', [skill('code-review'), skill('pdf')]),
      sheet('form', 'projects.add.folder', [row('~/code/my-app', { from: 1, typed: true })], {
        icon: FolderGit2,
      }),
      button('go', 'projects.add.submit', 3, thenSync(4, 6)),
    ],
    [
      project(
        'mine',
        'my-app',
        [skill('code-review', { from: 7, wait: 0.5 }), skill('pdf', { from: 7, wait: 0.7 })],
        { tools: [{ id: 'claude', from: 4 }], ticked: 4 },
      ),
      project('blog', 'blog', [skill('', { from: 99 })], { faded: 4 }),
    ],
  ],
  links: [
    { from: 'src.0', to: 'mine.0', on: 7 },
    { from: 'src.1', to: 'mine.1', on: 7, wait: 0.2 },
  ],
  look: { 0: '' },
};

/** Every Git repo in a folder is found and becomes a project; a plain folder is passed over. */
export const scanProjects: Story = {
  beats: [1400, 800, 900, 500, 700, 700, 1300, 500, 1000, 700, 500, 2500, 1500],
  says: [0, 4, 7, 10],
  gap: 130,
  cols: [
    [
      sheet(
        'box',
        'projects.add.title',
        [row('projects.scan.toggle', { words: true, control: { kind: 'tick', press: 2 } })],
        { icon: Folders, w: 340 },
      ),
      button('go', 'projects.add.submit', undefined, {
        next: [
          { from: 2, name: 'projects.scan.review', press: 3 },
          { from: 5, name: 'projects.scan.submit.other', count: 2, press: 7 },
          ...thenSync(9, 10).next,
        ],
      }),
    ],
    [
      project('a', 'app-a', [skill('code-review', { from: 11, wait: 0.9 })], {
        tools: [{ id: 'claude', from: 8 }],
        ticked: 4,
      }),
      project('b', 'app-b', [skill('code-review', { from: 11, wait: 1.05 })], {
        tools: [{ id: 'claude', from: 8 }],
        ticked: 5,
      }),
      holder('docs', 'docs', [], { icon: Folder, end: 'projects.scan.demo.noGit', faded: 6 }),
    ],
  ],
  frames: [{ name: '~/code', icon: Folders, around: 'a b docs' }],
  flies: [
    { at: 11, from: 'go', to: 'a.0', text: 'code-review', icon: Puzzle },
    { at: 11, from: 'go', to: 'b.0', text: 'code-review', icon: Puzzle, wait: 0.15 },
  ],
  look: { 0: '' },
};

/** Two projects with the same skills; each leaves out the one it has no use for. */
export const projectPick: Story = {
  beats: [1600, 900, 500, 700, 400, 900, 500, 700, 400, 900, 500, 1800, 1500],
  says: [0, 9],
  gap: 180,
  cols: [
    [
      holder('src', 'settings.mode.demo.from', [
        skill('frontend'),
        skill('database'),
        skill('pdf'),
      ]),
      button('go', 'common.save', 4, {
        from: 3,
        next: [{ from: 5, name: 'common.save', press: 8 }, ...thenSync(9, 10).next],
      }),
    ],
    [
      project(
        'web',
        'website',
        [skill('frontend'), leave('database', Puzzle, 2, 11), skill('pdf')],
        {
          tools: [{ id: 'claude' }],
        },
      ),
      project('api', 'api', [leave('frontend', Puzzle, 6, 11), skill('database'), skill('pdf')], {
        tools: [{ id: 'claude' }],
      }),
    ],
  ],
  links: [
    { from: 'src', to: 'web', on: 0 },
    { from: 'src', to: 'api', on: 0 },
  ],
  look: { 0: '' },
};

/** One switch on the Skills page takes a skill out of every project. */
const notWanted = (): Row => ({
  says: [
    { text: 'figma', icon: Puzzle, until: 5 },
    { text: 'figma', icon: Puzzle, from: 5, until: 7, tone: 'struck' },
  ],
});
export const projectSwitch: Story = {
  beats: [2200, 1300, 500, 1000, 500, 1100, 500, 2400, 1500],
  says: [0, 1, 7],
  gap: 190,
  cols: [
    [
      sheet(
        'menu',
        'resources.setTargets',
        [
          skill('figma'),
          row('resources.groupTargets.allProjects', {
            icon: Folders,
            words: true,
            // Pressed at 2, but off only once that is confirmed.
            control: { kind: 'switch', on: true, press: 2, turns: [2, 5] },
          }),
          ...['my-app', 'blog', 'shop'].map((name) =>
            row(name, { icon: Folder, control: { kind: 'switch', on: true, turns: [5] } }),
          ),
        ],
        { icon: ListChecks, w: 290 },
      ),
      button('stop', 'resources.groupTargets.stop', 4, { from: 3, ...thenSync(5, 6) }),
    ],
    [
      project('app', 'my-app', [notWanted(), skill('pdf')], { tools: [{ id: 'claude' }] }),
      project('blog', 'blog', [notWanted()], { tools: [{ id: 'claude' }] }),
      project('shop', 'shop', [notWanted(), skill('pdf')], { tools: [{ id: 'claude' }] }),
    ],
  ],
  look: { 0: '' },
};

/** What all projects have, and what only this one has. */
export const projectMcp: Story = {
  beats: [800, 2600, 1300, 900, 500, 900, 500, 2400, 1500],
  says: [0, 2, 7],
  gap: 200,
  cols: [
    [
      holder('all', 'mcp.projects.globalServers', [plug('github', { end: 'MCP' })], {
        icon: Globe,
      }),
      project(
        'own',
        'my-app',
        [plug('postgres', { end: 'MCP' }), hook('./lint.sh', { end: 'Hook' })],
        { from: 2 },
      ),
      button('go', 'common.save', 4, { from: 3, ...thenSync(5, 6) }),
    ],
    [
      sheet(
        'in',
        'Claude',
        [
          plug('github', { from: 1, wait: 0.9 }),
          plug('postgres', { from: 7, wait: 0.9, tone: 'new' }),
          hook('./lint.sh', { from: 7, wait: 1.05, tone: 'new' }),
        ],
        { tool: 'claude', end: 'my-app', w: 290 },
      ),
      sheet('out', 'Claude', [plug('github', { from: 1, wait: 1.05 })], {
        tool: 'claude',
        end: 'blog',
        w: 290,
      }),
    ],
  ],
  flies: [
    { at: 1, from: 'all.0', to: 'in.0', text: 'github', icon: Plug },
    { at: 1, from: 'all.0', to: 'out.0', text: 'github', icon: Plug, wait: 0.15 },
    { at: 7, from: 'own.0', to: 'in.1', text: 'postgres', icon: Plug },
    { at: 7, from: 'own.1', to: 'in.2', text: './lint.sh', icon: Anchor, wait: 0.15 },
  ],
  look: { 0: '' },
};

/** A project kept on this computer does not show up on the other one. */
export const projectLocal: Story = {
  beats: [1700, 1000, 500, 900, 500, 1700, 2800, 1300],
  says: [0, 5, 6],
  gap: 110,
  cols: [
    [
      sheet(
        'save',
        'my-app',
        [
          row('projects.add.savedTo', { words: true, tone: 'dim' }),
          row('config.yaml', { control: { kind: 'radio', on: true, turns: [2] } }),
          row('projects.add.storageLocal', {
            words: true,
            control: { kind: 'radio', press: 2 },
          }),
        ],
        { icon: FolderGit2, w: 270 },
      ),
      button('go', 'projects.add.submit', 4, { icon: Plus }),
    ],
    [
      project('h1', 'website', [file('config.yaml')], { w: 250 }),
      project('h2', 'my-app', [row('projects.origin.local', { icon: Monitor, words: true })], {
        w: 250,
        from: 5,
      }),
    ],
    [
      project('t1', 'website', [file('config.yaml')], { w: 250, from: 6 }),
      project('t2', '', [], { w: 250, from: 99 }),
    ],
  ],
  frames: [
    { name: 'gitSync.demo.here', icon: Monitor, around: 'h1 h2' },
    { name: 'gitSync.demo.there', icon: Monitor, around: 't1 t2' },
  ],
  flies: [{ at: 6, from: 'h1', to: 't1', text: 'website', icon: FolderGit2 }],
  look: { 0: 'save go gitSync.demo.here', 6: 'gitSync.demo.here gitSync.demo.there' },
};

/** Ticked, git status lists only your own changes again. */
export const gitExclude: Story = {
  beats: [900, 2000, 1000, 900, 500, 700, 400, 2400, 1300],
  says: [0, 3],
  gap: 110,
  cols: [
    [
      project('app', 'my-app', [file('index.ts'), skill('code-review'), skill('pdf')], {
        tools: [{ id: 'claude' }],
      }),
    ],
    [
      sheet(
        'term',
        'git status',
        [
          row('index.ts', { from: 1 }),
          row('.claude/skills/code-review', { from: 1, until: 7, tone: 'bad', wait: 0.15 }),
          row('.claude/skills/pdf', { from: 1, until: 7, tone: 'bad', wait: 0.3 }),
        ],
        { icon: Terminal, dark: true, w: 380 },
      ),
      sheet(
        'opt',
        'my-app',
        [row('projects.gitExclude', { words: true, control: { kind: 'tick', press: 4 } })],
        { icon: FolderGit2, w: 380, from: 2 },
      ),
      button('go', 'common.save', 6, { from: 2 }),
    ],
  ],
  look: { 0: 'app term', 2: '' },
};

/** The setup is in the repo, so a teammate who clones it has it too, in another tool. */
export const team: Story = {
  beats: [2600, 1100, 1000, 1500, 1300, 1000, 1000, 1300, 2500, 1300, 1700, 1300, 2400, 1400],
  says: [0, 1, 8, 9, 12],
  gap: 150,
  cols: [
    [
      project(
        'mine',
        'my-app',
        [file('config.yaml', { from: 2, wait: 0.5 }), skill('pdf', { from: 4, wait: 0.3 })],
        {
          inner: { name: '.skillshare', rows: 2, from: 2 },
          tools: [{ id: 'claude' }],
          ticked: 5,
          w: 340,
        },
      ),
      sheet(
        'term',
        'my-app',
        [
          row('$ skillshare init -p', { from: 1, typed: true }),
          row('claude, codex', { from: 2, icon: Check, tone: 'new' }),
          row('$ skillshare install acme/pdf -p', { from: 3, typed: true }),
          row('$ skillshare sync --all', { from: 4, typed: true }),
          row('$ git add .skillshare', { from: 6, typed: true }),
          row('$ git commit && git push', { from: 7, typed: true }),
        ],
        { icon: Terminal, dark: true, w: 340 },
      ),
    ],
    [
      project(
        'mate',
        'my-app',
        [file('config.yaml', { from: 8, wait: 0.9 }), skill('pdf', { from: 10, wait: 0.3 })],
        {
          inner: { name: '.skillshare', rows: 2, from: 8 },
          tools: [{ id: 'codex' }],
          ticked: 12,
          w: 300,
        },
      ),
      sheet(
        'term2',
        'my-app',
        [
          row('$ skillshare install -p', { from: 9, typed: true }),
          row('$ skillshare sync --all', { from: 11, typed: true }),
        ],
        { icon: Terminal, dark: true, w: 300 },
      ),
    ],
  ],
  frames: [
    { name: 'gitSync.demo.here', icon: Monitor, around: 'mine term' },
    { name: 'guide.demo.teammate', icon: Monitor, around: 'mate term2' },
  ],
  flies: [{ at: 8, from: 'mine', to: 'mate', text: 'git clone', icon: FolderGit2 }],
  look: { 0: '', 1: 'gitSync.demo.here', 8: '' },
  lookTall: { 0: '', 1: 'gitSync.demo.here', 8: 'guide.demo.teammate' },
};

/** What the settings of a repo say, and what a sync makes of them. */
export const projectConfig: Story = {
  beats: [2200, 1200, 1700, 900, 900, 1700, 1300, 1900, 2900, 1500],
  says: [0, 1, 6, 9],
  gap: 200,
  cols: [
    [
      sheet(
        'yaml',
        'config.yaml',
        [
          row('targets:', { from: 1, end: 'claude' }),
          row('skills:', { from: 2, end: 'pdf' }),
          row('mcp:', { from: 3, end: 'postgres' }),
          row('hooks:', { from: 4, end: './lint.sh' }),
          row('plugins:', { from: 5, end: 'review-kit' }),
        ],
        { icon: FileText, end: '.skillshare', w: 370 },
      ),
      sheet(
        'term',
        'my-app',
        [
          row('$ skillshare install -p', { from: 6, typed: true }),
          row('$ skillshare sync --all --plugins', { from: 7, typed: true }),
        ],
        { icon: Terminal, dark: true, w: 370, from: 6 },
      ),
    ],
    [
      sheet(
        'claude',
        'Claude',
        [
          skill('pdf', { from: 8, wait: 0.9 }),
          plug('postgres', { from: 8, wait: 1.05 }),
          hook('./lint.sh', { from: 8, wait: 1.2 }),
          row('review-kit', { icon: PackageOpen, from: 8, wait: 1.35 }),
        ],
        { tool: 'claude', end: 'my-app', w: 290, from: 1 },
      ),
    ],
  ],
  flies: [
    { at: 8, from: 'yaml.1', to: 'claude.0', text: 'pdf', icon: Puzzle },
    { at: 8, from: 'yaml.2', to: 'claude.1', text: 'postgres', icon: Plug, wait: 0.15 },
    { at: 8, from: 'yaml.3', to: 'claude.2', text: './lint.sh', icon: Anchor, wait: 0.3 },
    { at: 8, from: 'yaml.4', to: 'claude.3', text: 'review-kit', icon: PackageOpen, wait: 0.45 },
  ],
  look: { 0: 'yaml', 6: '' },
};
