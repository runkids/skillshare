import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { I18nProvider } from '../../i18n';
import PathOverlapNotice from './PathOverlapNotice';

describe('Path overlap notice', () => {
  it('says what a target loads from another folder, and how to stop it once per target', () => {
    render(
      <MemoryRouter>
        <I18nProvider>
          <PathOverlapNotice
            items={[
              {
                scanner: 'omp',
                targets: ['claude'],
                path: '/w/.claude/skills',
                skills: ['a'],
                turn_off_skills: true,
              },
              {
                scanner: 'omp',
                targets: ['universal'],
                path: '/w/.agents/skills',
                skills: ['b'],
                turn_off_skills: true,
              },
            ]}
          />
        </I18nProvider>
      </MemoryRouter>,
    );

    expect(
      screen.getByText(/omp also reads universal's \/w\/\.agents\/skills and loads b/),
    ).toBeInTheDocument();
    expect(
      screen.getAllByText(
        "Turn off skill sync for omp to use claude and universal's skills instead",
      ),
    ).toHaveLength(1);
    expect(screen.getAllByRole('link', { name: 'Open omp' })).toHaveLength(1);
  });
});
