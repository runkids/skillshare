import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ComponentProps } from 'react';
import { MemoryRouter } from 'react-router-dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { hooksApi } from '../../api/hooks';
import { ApiError } from '../../api/http';
import type { HookCandidate, HookInventory } from '../../api/hooks';
import HookComposer from './HookComposer';
import HookEditor from './HookEditor';
import { HookWindow } from './HookWindow';
import HooksImportDialog from './HooksImportDialog';
import HooksRemoveDialog from './HooksRemoveDialog';
import { ToastProvider } from '../Toast';

vi.mock('../CodeEditor', () => ({
  default: ({
    value,
    onChange,
    ariaLabel,
  }: {
    value: string;
    onChange: (v: string) => void;
    ariaLabel: string;
  }) => (
    <textarea aria-label={ariaLabel} value={value} onChange={(e) => onChange(e.target.value)} />
  ),
}));
vi.mock('../../api/hooks', async (load) => ({
  ...(await load<typeof import('../../api/hooks')>()),
  hooksApi: {
    list: vi.fn(),
    catalog: vi.fn(),
    preview: vi.fn(),
    save: vi.fn(),
    configure: vi.fn(),
    import: vi.fn(),
    previewNative: vi.fn(),
    applyNative: vi.fn(),
  },
}));

const catalog = {
  claude: {
    timeoutUnit: 'seconds' as const,
    events: [
      { name: 'PostToolUse', description: 'After a tool succeeds', matcher: true },
      { name: 'Stop', description: 'When the main agent finishes', matcher: false },
      { name: 'Interrupt', description: 'When an interrupt ends the turn', matcher: true },
    ],
  },
  codex: {
    timeoutUnit: 'seconds' as const,
    events: [{ name: 'Interrupt', description: 'When you interrupt a turn', matcher: false }],
  },
};

// A new hook starts with its first Agent ticked; ticking another opens it.
const tickTarget = async (user: ReturnType<typeof userEvent.setup>, label: string) => {
  const box = screen.getByRole('checkbox', { name: label });
  if (box.getAttribute('aria-checked') !== 'true') await user.click(box);
};

// The page as the window shows it.
const Editor = (props: Omit<ComponentProps<typeof HookEditor>, 'depth' | 'move'>) => (
  <HookWindow>
    <HookEditor {...props} depth={4} move="" />
  </HookWindow>
);

const wrap = (ui: React.ReactNode) =>
  render(
    <MemoryRouter>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <I18nProvider>{ui}</I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );

const openClaude = async (user: ReturnType<typeof userEvent.setup>) => {
  wrap(<Editor existingNames={[]} onClose={vi.fn()} onSaved={vi.fn()} />);
  await user.type(screen.getByLabelText('Name'), 'lint');
  await tickTarget(user, 'Claude');
};

describe('Git raw YAML dialog', () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(hooksApi.catalog).mockResolvedValue(catalog);
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
  });
  it('adds a pasted hook edited after a failed save beside the one already saved', async () => {
    const user = userEvent.setup();
    const entry = (command: string) => ({
      bindings: { claude: { events: { Stop: [{ hooks: [{ type: 'command', command }] }] } } },
    });
    // The pasted text here is just the command of the first hook.
    vi.mocked(hooksApi.import).mockImplementation(async ({ content }) => [
      { name: 'a', entry: entry(content!), problems: [], warnings: [] },
      { name: 'b', entry: entry('echo b'), problems: [], warnings: [] },
    ]);
    vi.mocked(hooksApi.save)
      .mockResolvedValueOnce({ applied: [], backupIds: [] })
      .mockRejectedValueOnce(new Error('disk full'));
    wrap(<HookComposer existingNames={[]} onClose={vi.fn()} onSaved={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: /^Paste/ }));
    const text = screen.getByRole('textbox');
    await user.click(text);
    await user.paste('echo v1');
    await user.click(await screen.findByRole('button', { name: 'Add these 2' }));
    await screen.findByText('disk full');
    await user.clear(text);
    await user.click(text);
    await user.paste('echo v2');
    await user.click(await screen.findByRole('button', { name: 'Add these 2' }));
    await waitFor(() => expect(hooksApi.save).toHaveBeenCalledTimes(4));
    expect(vi.mocked(hooksApi.save).mock.calls.map(([x]) => x.name)).toEqual([
      'a',
      'b',
      'a-2',
      'b',
    ]);
  });
  it.each([
    ['inline code', undefined, 1],
    ['code kept in a file, which would stop being used', 'lint.pi.ts', 0],
  ])('offers Format for %s: %s', async (_, codeFile, shown) => {
    const entry = { bindings: { pi: { code: 'x', ...(codeFile && { codeFile }) } } };
    wrap(
      <ToastProvider>
        <Editor
          initial={{ name: 'lint', entry }}
          existingNames={['lint']}
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />
      </ToastProvider>,
    );
    await screen.findByRole('textbox', { name: 'Pi Extension code' });
    expect(screen.queryAllByRole('button', { name: 'Format' })).toHaveLength(shown);
  });
  it('stays open with what was typed when the event list fails and then loads', async () => {
    const user = userEvent.setup();
    let load!: (value: typeof catalog) => void;
    vi.mocked(hooksApi.catalog)
      .mockRejectedValueOnce(new Error('offline'))
      .mockReturnValueOnce(new Promise((resolve) => (load = resolve)));
    wrap(<HookComposer existingNames={[]} onClose={vi.fn()} onSaved={vi.fn()} />);
    await user.type(await screen.findByLabelText('Description'), 'Lint it');
    load(catalog);
    await user.click(await screen.findByRole('combobox', { name: 'Event 1' }));
    expect(await screen.findByRole('option', { name: /PostToolUse/ })).toBeVisible();
    expect(screen.getByLabelText('Description')).toHaveValue('Lint it');
  });
  it('asks before half-written native JSON is thrown away', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    wrap(<Editor existingNames={[]} onClose={onClose} onSaved={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Native JSON' }));
    await user.click(screen.getByLabelText('Claude Native JSON'));
    await user.paste('{ "Stop": [');
    await user.click(screen.getByRole('button', { name: 'Close' }));
    expect(await screen.findByRole('button', { name: 'Keep editing' })).toBeVisible();
    expect(onClose).not.toHaveBeenCalled();
  });
  it('asks before a filled Agent that was unticked again is thrown away', async () => {
    const user = userEvent.setup();
    const onClose = vi.fn();
    wrap(
      <Editor
        initial={{ name: 'lint', entry: { bindings: { claude: { events: {} } } } }}
        existingNames={['lint']}
        onClose={onClose}
        onSaved={vi.fn()}
      />,
    );
    await user.click(await screen.findByRole('checkbox', { name: 'Codex' }));
    await user.click(screen.getByLabelText('Command 1'));
    await user.paste('echo codex');
    await user.click(screen.getByRole('checkbox', { name: 'Codex' }));
    await user.click(screen.getByRole('button', { name: 'Close' }));
    expect(await screen.findByRole('button', { name: 'Keep editing' })).toBeVisible();
    expect(onClose).not.toHaveBeenCalled();
  });
  it('removes the binding of an account that is no longer set up only once it is unticked', async () => {
    const user = userEvent.setup();
    const events = { Stop: [{ hooks: [{ type: 'command', command: 'echo hi' }] }] };
    wrap(
      <Editor
        initial={{
          name: 'lint',
          entry: { bindings: { claude: { events }, 'claude-old': { events } } },
        }}
        existingNames={['lint']}
        onClose={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    await user.type(await screen.findByLabelText('Description'), 'Lint');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('claude-old');
    expect(hooksApi.save).not.toHaveBeenCalled();
    // Unticking it is a change by itself.
    await user.clear(screen.getByLabelText('Description'));
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    await user.click(screen.getByRole('checkbox', { name: 'claude-old' }));
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenLastCalledWith({
        name: 'lint',
        entry: { bindings: { claude: { events } } },
      }),
    );
  });
  it('edits and saves commands and files together without Agent event fields', async () => {
    const user = userEvent.setup();
    const binding = {
      commands: {
        'tool.check': { events: ['pre-commit'], command: '{files}/check.sh', parallel: false },
      },
      files: { 'check.sh': '#!/bin/sh\nexit 0\n' },
    };
    wrap(
      <Editor
        initial={{ name: 'guard', entry: { bindings: { git: binding } } }}
        existingNames={['guard']}
        onClose={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    const editor = screen.getByLabelText('Git Binding YAML');
    expect((editor as HTMLTextAreaElement).value).toContain('commands:');
    expect(screen.queryByLabelText('Event 1')).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Fields' })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    await user.type(screen.getByLabelText('Description'), 'Guard');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenCalledWith({
        name: 'guard',
        entry: { description: 'Guard', bindings: { git: binding } },
      }),
    );
  });
});

describe('hook dialog', () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(hooksApi.catalog).mockResolvedValue(catalog);
    // jsdom has no scrollIntoView, which the dropdown calls on its focused option.
    HTMLElement.prototype.scrollIntoView = vi.fn();
  });

  it('keeps invalid JSON and says why when switching back to fields', async () => {
    const user = userEvent.setup();
    await openClaude(user);
    await user.click(screen.getByRole('button', { name: 'Native JSON' }));
    const editor = screen.getByLabelText('Claude Native JSON');
    const broken = '{\n  "Stop": [\n    { "hooks": [] }\n    { "hooks": [] }\n  ]\n}';
    await user.clear(editor);
    await user.click(editor);
    await user.paste(broken);
    expect(screen.getByRole('button', { name: /Native JSON/ })).toHaveTextContent('1');
    await user.click(screen.getByRole('button', { name: 'Fields' }));
    expect(screen.getByRole('alert')).toHaveTextContent(
      'Fix the JSON before switching to fields. Line 4:',
    );
    expect(screen.getByLabelText('Claude Native JSON')).toHaveValue(broken);
  });

  it.each([
    { from: 'PostToolUse', matcher: 'Bash', to: 'Interrupt' },
    { from: 'Interrupt', matcher: 'system', to: 'PostToolUse' },
  ])('does not save the old $from matcher when switching to $to', async ({ from, matcher, to }) => {
    const user = userEvent.setup();
    const hooks = [{ type: 'command', command: 'echo done' }];
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    wrap(
      <Editor
        initial={{
          name: 'notify',
          entry: { bindings: { claude: { events: { [from]: [{ matcher, hooks }] } } } },
        }}
        existingNames={['notify']}
        onClose={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    await user.click(screen.getByRole('combobox', { name: 'Event 1' }));
    await user.click(await screen.findByRole('option', { name: new RegExp(`^${to}`) }));
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenCalledWith({
        name: 'notify',
        entry: { bindings: { claude: { events: { [to]: [{ hooks }] } } } },
      }),
    );
  });

  it('makes copying an Interrupt hook without its filter an explicit choice', async () => {
    const user = userEvent.setup();
    const hooks = [{ type: 'command', command: 'echo done' }];
    const claude = { events: { Interrupt: [{ matcher: 'system', hooks }] } };
    let resolveCatalog!: (value: typeof catalog) => void;
    vi.mocked(hooksApi.catalog).mockReturnValue(
      new Promise((resolve) => {
        resolveCatalog = resolve;
      }),
    );
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    wrap(
      <Editor
        initial={{ name: 'notify', entry: { bindings: { claude } } }}
        existingNames={['notify']}
        onClose={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    await tickTarget(user, 'Codex');
    const start = screen.getByRole('button', { name: 'Start from scratch' });
    expect(screen.queryByRole('button', { name: /^Copy/ })).not.toBeInTheDocument();
    start.focus();
    resolveCatalog(catalog);
    const copy = await screen.findByRole('button', { name: 'Copy without listed filters' });
    expect(start).toHaveFocus();
    await user.click(copy);
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenCalledWith({
        name: 'notify',
        entry: { bindings: { claude, codex: { events: { Interrupt: [{ hooks }] } } } },
      }),
    );
  });
});

describe('hooks import', () => {
  beforeEach(() => vi.resetAllMocks());

  const candidate = (name: string, command: string): HookCandidate => ({
    name,
    problems: [],
    warnings: [],
    entry: {
      bindings: { claude: { events: { Stop: [{ hooks: [{ type: 'command', command }] }] } } },
    },
  });
  const data = {
    source: { path: '/s.yaml', configPath: '/s.yaml', entries: {} },
    targets: [],
    backups: [],
    plan: null,
    previewError: '',
    paths: { claude: '/home/u/.claude/settings.json' },
    unmanaged: [
      {
        target: 'claude',
        path: '/home/u/.claude/settings.json',
        names: ['notify', 'format'],
        importable: true,
      },
    ],
  } as unknown as HookInventory;

  it('saves only the checked candidates, one hook each, taking over their registrations', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.import).mockResolvedValue([
      candidate('notify', './notify.sh'),
      candidate('format', './format.sh'),
    ]);
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    const onImported = vi.fn();
    wrap(
      <HooksImportDialog
        data={data}
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={onImported}
      />,
    );
    const group = await screen.findByRole('region', { name: 'Claude' });
    expect(within(group).getByTitle('/home/u/.claude/settings.json')).toBeInTheDocument();
    // Nothing is imported unless it was picked.
    expect(await within(group).findByRole('checkbox', { name: 'Import format' })).not.toBeChecked();
    expect(screen.getByRole('button', { name: 'Import 0' })).toBeDisabled();
    await user.click(within(group).getByRole('checkbox', { name: 'Import notify' }));
    expect(screen.getByText('1 selected, from 1 target')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Import 1' }));
    await waitFor(() => expect(onImported).toHaveBeenCalledWith(1, 0));
    expect(hooksApi.import).toHaveBeenCalledWith({ from: 'claude' });
    expect(hooksApi.save).toHaveBeenCalledTimes(1);
    expect(hooksApi.save).toHaveBeenCalledWith(
      expect.objectContaining({ entry: candidate('notify', './notify.sh').entry, adopt: true }),
    );
  });

  it("keeps an Antigravity block's own name, since the block is the hook", async () => {
    const user = userEvent.setup();
    const block: HookCandidate = {
      name: 'lint',
      problems: [],
      warnings: [],
      entry: { bindings: { antigravity: { events: { Stop: [{ command: './run-lint.sh' }] } } } },
    };
    vi.mocked(hooksApi.import).mockResolvedValue([block]);
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    const agy = {
      ...data,
      paths: { antigravity: '/home/u/.gemini/config/hooks.json' },
      unmanaged: [
        {
          target: 'antigravity',
          path: '/home/u/.gemini/config/hooks.json',
          names: ['lint'],
          importable: true,
        },
      ],
    } as unknown as HookInventory;
    wrap(
      <HooksImportDialog data={agy} onClose={vi.fn()} onChanged={vi.fn()} onImported={vi.fn()} />,
    );
    await user.click(await screen.findByRole('button', { expanded: false }));
    const name = screen.getByRole('textbox', { name: 'Name for lint' });
    expect(name).toHaveValue('lint');
    expect(name).toBeDisabled();
    await user.click(screen.getByRole('checkbox', { name: 'Import lint' }));
    await user.click(screen.getByRole('button', { name: 'Import 1' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenCalledWith(
        expect.objectContaining({ name: 'lint', adopt: true }),
      ),
    );
  });

  it('keeps <target>-<event> names when multiple candidates share a dispatcher binary', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.import).mockResolvedValue([
      candidate('claude-pretooluse', '~/.local/bin/hyp hook claude pre-tool-use'),
      candidate('claude-stop', '~/.local/bin/hyp hook claude stop'),
    ]);
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    wrap(
      <HooksImportDialog
        data={{
          ...data,
          unmanaged: [
            {
              target: 'claude',
              path: '/home/u/.claude/settings.json',
              names: ['claude-pretooluse', 'claude-stop'],
              importable: true,
            },
          ],
        }}
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={vi.fn()}
      />,
    );
    const group = await screen.findByRole('region', { name: 'Claude' });
    await user.click(
      await within(group).findByRole('checkbox', { name: 'Import claude-pretooluse' }),
    );
    await user.click(within(group).getByRole('checkbox', { name: 'Import claude-stop' }));
    await user.click(screen.getByRole('button', { name: 'Import 2' }));
    await waitFor(() => expect(hooksApi.save).toHaveBeenCalledTimes(2));
    expect(hooksApi.save).toHaveBeenNthCalledWith(
      1,
      expect.objectContaining({ name: 'claude-pretooluse', adopt: true }),
    );
    expect(hooksApi.save).toHaveBeenNthCalledWith(
      2,
      expect.objectContaining({ name: 'claude-stop', adopt: true }),
    );
  });

  it('passes adoptSource when importing a code-agent extension file', async () => {
    const user = userEvent.setup();
    const ext: HookCandidate = {
      name: 'activity',
      source: 'activity.ts',
      problems: [],
      warnings: [],
      entry: { bindings: { pi: { code: 'export default function () {}\n' } } },
    };
    vi.mocked(hooksApi.import).mockResolvedValue([ext]);
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    wrap(
      <HooksImportDialog
        data={
          {
            ...data,
            paths: { pi: '/home/u/.pi/agent/extensions' },
            unmanaged: [
              {
                target: 'pi',
                path: '/home/u/.pi/agent/extensions',
                names: ['activity.ts'],
                importable: true,
              },
            ],
          } as unknown as HookInventory
        }
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={vi.fn()}
      />,
    );
    await user.click(await screen.findByRole('checkbox', { name: 'Import activity' }));
    await user.click(screen.getByRole('button', { name: 'Import 1' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenCalledWith(
        expect.objectContaining({
          name: 'activity',
          adopt: true,
          adoptSource: 'activity.ts',
        }),
      ),
    );
  });

  it('shows the retirement warning when an in-place skillshare-* file is renamed in the dialog', async () => {
    const user = userEvent.setup();
    const ext: HookCandidate = {
      name: 'foo',
      source: 'skillshare-foo.ts',
      problems: [],
      warnings: [
        'saving the import takes over the existing registrations in place; sync leaves them as they are instead of adding duplicates',
      ],
      entry: { bindings: { pi: { code: 'export default function () {}\n' } } },
    };
    vi.mocked(hooksApi.import).mockResolvedValue([ext]);
    wrap(
      <HooksImportDialog
        data={
          {
            ...data,
            paths: { pi: '/home/u/.pi/agent/extensions' },
            unmanaged: [
              {
                target: 'pi',
                path: '/home/u/.pi/agent/extensions',
                names: ['skillshare-foo.ts'],
                importable: true,
              },
            ],
          } as unknown as HookInventory
        }
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={vi.fn()}
      />,
    );
    await user.click(await screen.findByRole('button', { expanded: false }));
    await user.click(screen.getByRole('checkbox', { name: 'Import foo' }));
    expect(screen.queryByText(/deletes the original/)).not.toBeInTheDocument();
    const nameInput = screen.getByRole('textbox', { name: 'Name for foo' });
    await user.clear(nameInput);
    await user.type(nameInput, 'bar');
    expect(
      await screen.findByText(/adopts skillshare-foo\.ts.*deletes the original/),
    ).toBeInTheDocument();
  });

  const editable = (name: string, command: string): HookCandidate => ({
    ...candidate(name, command),
    editable: true,
  });
  const nativePlan = {
    revision: 'r1',
    fingerprint: 'r1',
    sourcePath: '/s.yaml',
    blocked: false,
    changes: [],
    files: [],
  };

  it('removes only the file it was asked to, when two Copilot files read as the same name', async () => {
    const user = userEvent.setup();
    const file = (source: string, command: string): HookCandidate => ({
      name: 'lint',
      source,
      editable: true,
      problems: [],
      warnings: [],
      entry: {
        bindings: { copilot: { events: { sessionStart: [{ type: 'command', bash: command }] } } },
      },
    });
    vi.mocked(hooksApi.import).mockResolvedValue([
      file('lint.json', './a.sh'),
      file('skillshare-lint.json', './b.sh'),
    ]);
    vi.mocked(hooksApi.previewNative).mockResolvedValue(nativePlan);
    const copilot = {
      ...data,
      paths: { copilot: '/home/u/.copilot/hooks' },
      unmanaged: [
        {
          target: 'copilot',
          path: '/home/u/.copilot/hooks',
          names: ['lint.json', 'skillshare-lint.json'],
          importable: true,
        },
      ],
    } as unknown as HookInventory;
    wrap(
      <HooksImportDialog
        data={copilot}
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={vi.fn()}
      />,
    );
    await user.click(
      (await screen.findAllByRole('button', { name: 'Remove lint from the target' }))[0],
    );
    await user.click(screen.getByRole('button', { name: 'Review changes' }));
    await waitFor(() =>
      expect(hooksApi.previewNative).toHaveBeenCalledWith([
        {
          target: 'copilot',
          source: 'lint.json',
          before: file('lint.json', './a.sh').entry.bindings.copilot.events,
        },
      ]),
    );
  });

  it('writes a removal only after the review, and before importing the rest', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.import).mockResolvedValue([
      editable('notify', './notify.sh'),
      editable('format', './format.sh'),
    ]);
    vi.mocked(hooksApi.previewNative).mockResolvedValue(nativePlan);
    vi.mocked(hooksApi.applyNative).mockResolvedValue({ applied: [], backupIds: [] });
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    const onImported = vi.fn();
    wrap(
      <HooksImportDialog
        data={data}
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={onImported}
      />,
    );
    await user.click(await screen.findByRole('checkbox', { name: 'Import format' }));
    await user.click(screen.getByRole('button', { name: 'Remove notify from the target' }));
    expect(screen.getByRole('checkbox', { name: 'Import notify' })).toBeDisabled();
    expect(screen.queryByRole('button', { name: /^Import \d/ })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Review changes' }));
    const edits = [
      { target: 'claude', before: editable('notify', './notify.sh').entry.bindings.claude.events },
    ];
    await waitFor(() => expect(hooksApi.previewNative).toHaveBeenCalledWith(edits));
    expect(hooksApi.applyNative).not.toHaveBeenCalled();
    expect(hooksApi.save).not.toHaveBeenCalled();
    await user.click(await screen.findByRole('button', { name: 'Apply changes' }));
    await waitFor(() => expect(onImported).toHaveBeenCalledWith(1, 1));
    expect(hooksApi.applyNative).toHaveBeenCalledWith(edits, 'r1');
    expect(hooksApi.save).toHaveBeenCalledTimes(1);
    expect(hooksApi.save).toHaveBeenCalledWith(
      expect.objectContaining({ entry: candidate('format', './format.sh').entry, adopt: true }),
    );
    expect(vi.mocked(hooksApi.applyNative).mock.invocationCallOrder[0]).toBeLessThan(
      vi.mocked(hooksApi.save).mock.invocationCallOrder[0],
    );
  });

  it('sends an edited hook as it was read and as edited, and leaves an untouched one alone', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.catalog).mockResolvedValue(catalog);
    vi.mocked(hooksApi.import).mockResolvedValue([editable('notify', './notify.sh')]);
    vi.mocked(hooksApi.previewNative).mockResolvedValue(nativePlan);
    wrap(
      <HooksImportDialog data={data} onClose={vi.fn()} onChanged={vi.fn()} onImported={vi.fn()} />,
    );
    await user.click(await screen.findByRole('checkbox', { name: 'Import notify' }));
    await user.click(screen.getByRole('button', { name: 'Edit notify' }));
    await user.click(screen.getByRole('button', { name: 'Done' }));
    expect(screen.getByRole('button', { name: 'Import 1' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Edit notify' }));
    await user.type(screen.getByLabelText('Command 1'), ' --fast');
    await user.click(screen.getByRole('button', { name: 'Done' }));
    await user.click(screen.getByRole('button', { name: 'Review changes' }));
    await waitFor(() =>
      expect(hooksApi.previewNative).toHaveBeenCalledWith([
        {
          target: 'claude',
          before: { Stop: [{ hooks: [{ type: 'command', command: './notify.sh' }] }] },
          after: { Stop: [{ hooks: [{ type: 'command', command: './notify.sh --fast' }] }] },
        },
      ]),
    );
  });

  it('after a write went through and an import failed, sends neither the change nor that hook again', async () => {
    const user = userEvent.setup();
    vi.mocked(hooksApi.catalog).mockResolvedValue(catalog);
    vi.mocked(hooksApi.import)
      .mockResolvedValueOnce([editable('notify', './notify.sh'), editable('format', './format.sh')])
      // Read again, the edit may sit under other rows than the one it was made in: an edit can move a
      // command to another event, and candidates are listed per event.
      .mockResolvedValue([
        editable('notify', './notify.sh'),
        editable('moved', './notify.sh --fast'),
        editable('format', './format.sh'),
      ]);
    vi.mocked(hooksApi.previewNative).mockResolvedValue(nativePlan);
    vi.mocked(hooksApi.applyNative).mockResolvedValue({ applied: [], backupIds: [] });
    vi.mocked(hooksApi.save)
      .mockRejectedValueOnce(new Error('name taken'))
      .mockResolvedValue({ applied: [], backupIds: [] });
    const onChanged = vi.fn();
    const onImported = vi.fn();
    wrap(
      <HooksImportDialog
        data={data}
        onClose={vi.fn()}
        onChanged={onChanged}
        onImported={onImported}
      />,
    );
    await user.click(await screen.findByRole('checkbox', { name: 'Import format' }));
    await user.click(screen.getByRole('button', { name: 'Edit notify' }));
    await user.type(screen.getByLabelText('Command 1'), ' --fast');
    await user.click(screen.getByRole('button', { name: 'Done' }));
    await user.click(screen.getByRole('button', { name: 'Review changes' }));
    await user.click(await screen.findByRole('button', { name: 'Apply changes' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('name taken');
    expect(onChanged).toHaveBeenCalled();
    // The file now holds the edit, so nothing is pending, and neither the edited hook nor a row the edit
    // produced is picked up as an import.
    await screen.findByRole('checkbox', { name: 'Import moved' });
    expect(screen.queryByRole('button', { name: 'Review changes' })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Import 1' }));
    await waitFor(() => expect(onImported).toHaveBeenCalledWith(1, 0));
    expect(hooksApi.applyNative).toHaveBeenCalledTimes(1);
    expect(hooksApi.save).toHaveBeenLastCalledWith(
      expect.objectContaining({ entry: candidate('format', './format.sh').entry }),
    );
  });

  it('reads no Agent whose unmanaged hooks can only be listed', async () => {
    vi.mocked(hooksApi.import).mockResolvedValue([]);
    const inline = { target: 'codex', path: '/home/u/.codex/config.toml', names: ['Stop'] };
    const listed = {
      ...data,
      unmanaged: [...data.unmanaged, { ...inline, importable: false }],
    } as unknown as HookInventory;
    wrap(
      <HooksImportDialog
        data={listed}
        onClose={vi.fn()}
        onChanged={vi.fn()}
        onImported={vi.fn()}
      />,
    );
    await waitFor(() => expect(hooksApi.import).toHaveBeenCalledWith({ from: 'claude' }));
    expect(hooksApi.import).toHaveBeenCalledTimes(1);
  });

  it('keeps the changes of a file a failed write did not reach', async () => {
    const user = userEvent.setup();
    const geminiPath = '/home/u/.gemini/settings.json';
    const both = {
      ...data,
      paths: { ...data.paths, gemini: geminiPath },
      unmanaged: [
        ...data.unmanaged,
        { target: 'gemini', path: geminiPath, names: ['cleanup'], importable: true },
      ],
    } as unknown as HookInventory;
    const cleanup: HookCandidate = {
      name: 'cleanup',
      problems: [],
      warnings: [],
      editable: true,
      entry: {
        bindings: {
          gemini: {
            events: { SessionEnd: [{ hooks: [{ type: 'command', command: './cleanup.sh' }] }] },
          },
        },
      },
    };
    let written = false;
    vi.mocked(hooksApi.catalog).mockResolvedValue(catalog);
    vi.mocked(hooksApi.import).mockImplementation(async ({ from }) =>
      from === 'gemini' ? [cleanup] : written ? [] : [editable('notify', './notify.sh')],
    );
    vi.mocked(hooksApi.previewNative).mockResolvedValue(nativePlan);
    vi.mocked(hooksApi.applyNative).mockImplementation(async () => {
      written = true;
      throw new ApiError(
        409,
        'permission denied; already applied: /home/u/.claude/settings.json; backup IDs: b1',
        { params: { applied: ['/home/u/.claude/settings.json'] } },
      );
    });
    wrap(
      <HooksImportDialog data={both} onClose={vi.fn()} onChanged={vi.fn()} onImported={vi.fn()} />,
    );
    await user.click(await screen.findByRole('button', { name: 'Remove notify from the target' }));
    await user.click(screen.getByRole('button', { name: /Gemini/ }));
    await user.click(await screen.findByRole('button', { name: 'Remove cleanup from the target' }));
    await user.click(screen.getByRole('button', { name: 'Review changes' }));
    await user.click(await screen.findByRole('button', { name: 'Apply changes' }));
    expect(await screen.findByRole('alert')).toHaveTextContent('permission denied');
    await user.click(await screen.findByRole('button', { name: 'Review changes' }));
    await waitFor(() =>
      expect(hooksApi.previewNative).toHaveBeenLastCalledWith([
        { target: 'gemini', before: cleanup.entry.bindings.gemini.events },
      ]),
    );
  });
});

describe('hooks remove', () => {
  beforeEach(() => vi.resetAllMocks());

  it('stops managing without syncing, and says the source-only choice still deletes on the next sync', async () => {
    const user = userEvent.setup();
    const path = '/home/u/.claude/settings.json';
    vi.mocked(hooksApi.preview).mockImplementation(async (m) => ({
      revision: m?.unmanage ? 'kept' : 'r',
      fingerprint: 'fp',
      sourcePath: '/s.yaml',
      blocked: false,
      changes: m?.unmanage ? [] : [{ target: 'claude', path, name: 'guard', action: 'remove' }],
    }));
    vi.mocked(hooksApi.configure).mockResolvedValue({ applied: [], backupIds: [] });
    const onSaved = vi.fn();
    wrap(<HooksRemoveDialog name="guard" onClose={vi.fn()} onSaved={onSaved} />);
    const sourceOnly = screen.getByRole('button', { name: 'Remove from source only' });
    await waitFor(() =>
      expect(sourceOnly).toHaveAccessibleDescription(
        'Leaves the files for now, but the next sync also deletes it from the Claude settings files.',
      ),
    );
    await user.hover(sourceOnly);
    expect(await screen.findByRole('tooltip')).toHaveTextContent(
      'Leaves the files for now, but the next sync also deletes it from the Claude settings files.',
    );
    await user.click(screen.getByRole('button', { name: 'Stop managing' }));
    await waitFor(() => expect(onSaved).toHaveBeenCalledWith(true));
    expect(hooksApi.configure).toHaveBeenCalledWith(
      { name: 'guard', remove: true, unmanage: true },
      'kept',
      false,
    );
  });
});

describe('account hook bindings', () => {
  beforeEach(() => {
    vi.resetAllMocks();
    vi.mocked(hooksApi.catalog).mockResolvedValue({
      codex: {
        timeoutUnit: 'seconds',
        events: [{ name: 'SessionStart', description: 'When a session starts', matcher: false }],
      },
    });
    vi.mocked(hooksApi.save).mockResolvedValue({ applied: [], backupIds: [] });
    HTMLElement.prototype.scrollIntoView = vi.fn();
  });

  it('offers the account with its Agent catalog and saves under the account key', async () => {
    const user = userEvent.setup();
    wrap(
      <Editor
        accounts={{ 'codex-2': 'codex' }}
        existingNames={[]}
        onClose={vi.fn()}
        onSaved={vi.fn()}
      />,
    );
    await user.type(screen.getByLabelText('Name'), 'account');
    await tickTarget(user, 'codex-2 (Codex)');
    await user.click(screen.getByRole('checkbox', { name: 'Claude' }));
    await user.click(screen.getByRole('combobox', { name: 'Event 1' }));
    await user.click(await screen.findByRole('option', { name: /^SessionStart/ }));
    await user.type(screen.getByLabelText('Command 1'), 'echo account');
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() =>
      expect(hooksApi.save).toHaveBeenCalledWith({
        name: 'account',
        entry: {
          bindings: {
            'codex-2': {
              events: { SessionStart: [{ hooks: [{ type: 'command', command: 'echo account' }] }] },
            },
          },
        },
      }),
    );
  });
});
