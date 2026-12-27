import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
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

it.each(['{Control>}s{/Control}', '{Meta>}s{/Meta}'])(
  'reviews the edit on %s instead of leaving the page',
  async (keys) => {
    const user = userEvent.setup();
    render(
      <I18nProvider>
        <ToastProvider>
          <MemoryRouter initialEntries={['/skills/demo']}>
            <Routes>
              <Route path="/skills/demo" element={<Page />} />
              <Route path="/sync" element={<div>Sync page</div>} />
            </Routes>
          </MemoryRouter>
        </ToastProvider>
      </I18nProvider>,
    );
    const body = screen.getByRole('textbox', { name: 'Body' });
    await user.type(body, 'my edit');
    await user.keyboard(keys);

    expect(screen.queryByText('Sync page')).toBeNull();
    expect(screen.getByRole('dialog')).toHaveTextContent('my edit');
  },
);
