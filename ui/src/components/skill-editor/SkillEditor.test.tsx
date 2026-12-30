import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router-dom';
import { expect, it, vi } from 'vitest';
import type { Skill } from '../../api/client';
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
function Page() {
  useGlobalShortcuts({ onToggleHelp: vi.fn() });
  return (
    <SkillEditor
      resource={skill}
      docName="SKILL.md"
      initialContent={'---\nname: demo\ndescription: Old\n---\nText\n'}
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

function renderEditor() {
  const router = createMemoryRouter(
    [
      { path: '/skills/demo', element: <Page /> },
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
