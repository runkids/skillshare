import { act, cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { expect, it, vi } from 'vitest';
import { api, type Skill } from '../../api/client';
import { useGlobalShortcuts } from '../../hooks/useGlobalShortcuts';
import { I18nProvider } from '../../i18n';
import { ToastProvider } from '../Toast';
import SkillEditor from './SkillEditor';

const skill: Skill = {
  name: 'demo',
  kind: 'skill',
  flatName: 'demo',
  relPath: 'demo',
  sourcePath: '/skills/demo',
  isInRepo: false,
};

// The dashboard's own shortcuts are active too: there the key goes to Sync.
function Page({ content }: { content: string }) {
  useGlobalShortcuts({ onToggleHelp: vi.fn() });
  return (
    <SkillEditor
      resource={skill}
      docName="SKILL.md"
      initialContent={content}
      onBack={vi.fn()}
      onSaved={vi.fn()}
    />
  );
}

it('guards browser Back and resumes it after discard', async () => {
  const user = userEvent.setup();
  const router = renderEditor();
  const body = screen.getByRole('textbox', { name: 'Body' });
  await user.type(body, 'edit');
  await act(async () => {
    await router.navigate(-1);
  });
  expect(await screen.findByRole('dialog')).toBeVisible();
  await user.keyboard('{Escape}');
  expect(screen.queryByRole('dialog')).toBeNull();
  expect(body).toHaveValue('Text\nedit');
  await act(async () => {
    await router.navigate(-1);
  });
  await user.click(
    within(await screen.findByRole('dialog')).getByRole('button', { name: 'Discard' }),
  );
  expect(await screen.findByText('Sync page')).toBeVisible();
});

it.each(['{Control>}s{/Control}', '{Meta>}s{/Meta}'])(
  'reviews the edit on %s instead of leaving the page',
  async (keys) => {
    const user = userEvent.setup();
    renderEditor();
    const body = screen.getByRole('textbox', { name: 'Body' });
    await user.type(body, 'my edit');
    await user.keyboard(keys);

    expect(screen.queryByText('Sync page')).toBeNull();
    expect(screen.getByRole('dialog')).toHaveTextContent('my edit');
  },
);

function renderEditor(content = '---\nname: demo\ndescription: Old\n---\nText\n') {
  const router = createMemoryRouter(
    [
      { path: '/skills/demo', element: <Page content={content} /> },
      { path: '/sync', element: <div>Sync page</div> },
    ],
    { initialEntries: ['/sync', '/skills/demo'] },
  );
  render(
    <I18nProvider>
      <ToastProvider>
        <RouterProvider router={router} />
      </ToastProvider>
    </I18nProvider>,
  );
  return router;
}

const FILE = '---\n# keep\nname: "demo"\ndescription: Old\n---\n\nText\n';

it.each([
  ['disable-model-invocation', 1, FILE.replace('Old\n', 'Old\ndisable-model-invocation: true\n')],
  // Claude can be told to hide a skill from the menu, so this `false` has to be written
  ['user-invocable', 2, FILE.replace('Old\n', 'Old\nuser-invocable: false\n')],
])('saves only the line of %s after %i clicks', async (field, clicks, want) => {
  const save = vi.spyOn(api, 'saveSkillContent').mockResolvedValue({} as never);
  const user = userEvent.setup();
  renderEditor(FILE);
  await addSwitch(user, field, clicks);
  await user.click(screen.getByRole('button', { name: 'Save' }));
  await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Save' }));
  expect(save.mock.calls[0][1]).toBe(want);
  save.mockRestore();
});

it.each([
  ['no line', FILE],
  ['false', FILE.replace('Old\n', 'Old\ndisable-model-invocation: false\n')],
])('has nothing to save after switching manual only on and off over %s', async (_, content) => {
  const user = userEvent.setup();
  renderEditor(content);
  await addSwitch(user, 'disable-model-invocation', 2);
  expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
});

it.each([
  ['a line that says False', FILE.replace('Old\n', 'Old\ndisable-model-invocation: False\n')],
  ['no line', FILE],
  ['no header', 'Text\n'],
  ['a line above the others', FILE.replace('# keep\n', 'disable-model-invocation: true\n# keep\n')],
])(
  'gives the file back when manual only is switched twice with a save each: %s',
  async (_, content) => {
    const [first, second] = await switchTwice(content, '');
    expect(first).not.toBe(content);
    expect(second).toBe(content);
  },
);

it('keeps what someone else wrote between two saves', async () => {
  const content = FILE.replace('Old\n', 'Old\ndisable-model-invocation: false\n');
  const [, second] = await switchTwice(content, 'Theirs\n');
  expect(second).toBe(`${FILE}Theirs\n`);
});

/** Switches and saves, then reopens the saved file, with `added` at its end, and does it again. */
async function switchTwice(content: string, added: string) {
  const save = vi.spyOn(api, 'saveSkillContent').mockResolvedValue({} as never);
  const user = userEvent.setup();
  const saved: string[] = [];
  for (const text of [() => content, () => saved[0] + added]) {
    renderEditor(text());
    await addSwitch(user, 'disable-model-invocation', 1);
    await user.click(screen.getByRole('button', { name: 'Save' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Save' }));
    saved.push(save.mock.lastCall![1]);
    cleanup();
  }
  save.mockRestore();
  return saved;
}

it.each([
  ['allowed-tools', 'allowed-tools: Read, Grep'],
  ['when_to_use', 'when_to_use:'],
  ['priority', 'priority: 1'],
  ['level', 'metadata:\n  level: 2'],
])('has nothing to save after typing in %s and taking it back', async (field, line) => {
  const user = userEvent.setup();
  renderEditor(FILE.replace('Old\n', `Old\n${line}\n`));
  const input = screen.getByRole('textbox', { name: field });
  await user.type(input, 'x');
  expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled();
  await user.type(input, '{Backspace}');
  expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
});

async function addSwitch(user: ReturnType<typeof userEvent.setup>, field: string, clicks: number) {
  if (!screen.queryByRole('switch', { name: field })) {
    await user.click(screen.getByRole('button', { name: 'Add field' }));
    await user.click(screen.getByRole('menuitem', { name: new RegExp(`^${field}`) }));
  }
  for (let i = 0; i < clicks; i++) await user.click(screen.getByRole('switch', { name: field }));
}
