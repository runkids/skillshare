import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import ProjectTools from './ProjectTools';

const tools = ['claude', 'codex', 'cursor', 'pi-roam'].map((name) => ({
  name,
  skillsPath: name === 'pi-roam' ? '.pi/skills' : `.${name}/skills`,
  agentsPath: '',
}));

beforeEach(() => {
  Element.prototype.scrollIntoView = vi.fn();
});

describe('Project targets picker', () => {
  it.each([
    ['cod', 'codex'],
    ['Pi Roam', 'pi-roam'],
  ])('picks %s by label', async (label, key) => {
    const onChange = vi.fn();
    render(
      <I18nProvider>
        <ProjectTools tools={tools} common={[]} selected={[]} onChange={onChange} />
      </I18nProvider>,
    );
    await userEvent.click(screen.getByRole('combobox', { name: 'Targets' }));
    await userEvent.type(
      screen.getByRole('searchbox', { name: 'Search targets' }),
      label + '{Enter}',
    );
    expect(onChange).toHaveBeenCalledWith([key]);
  });
});
