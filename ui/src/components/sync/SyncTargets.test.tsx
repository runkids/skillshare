import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { I18nProvider } from '../../i18n';
import SyncTargets from './SyncTargets';

const renderTargets = (targets: string[]) =>
  render(
    <I18nProvider>
      <SyncTargets targets={targets} />
    </I18nProvider>,
  );

describe('SyncTargets', () => {
  it('names the one project a change goes to without a count', () => {
    renderTargets(['claude', 'web@claude', 'web@codex']);
    expect(screen.getByRole('img', { name: 'Project: web' })).toHaveTextContent(/^$/);
  });

  it('counts several projects and lists the first six on hover', async () => {
    const projects = ['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'];
    renderTargets(projects.map((p) => `${p}@claude`));
    const pill = screen.getByRole('img', { name: 'Project: a, b, c, d, e, f +2' });
    expect(pill).toHaveTextContent('8');
    await userEvent.hover(pill);
    const tip = await screen.findByRole('tooltip');
    expect(tip).toHaveTextContent(
      'Goes to 8 projectsaclaudebclaudecclaudedclaudeeclaudefclaude2 more projects',
    );
  });
});
