import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { hooksApi } from '../../api/hooks';
import type { HookInventory } from '../../api/hooks';
import { I18nProvider } from '../../i18n';
import HooksExternalDialog from './HooksExternalDialog';

vi.mock('../../api/hooks', async (load) => ({
  ...(await load<typeof import('../../api/hooks')>()),
  hooksApi: { addExternal: vi.fn(), matchExternal: vi.fn().mockResolvedValue([[]]) },
}));

const data = { source: { configPath: '/home/.config/skillshare/config.yaml' } } as HookInventory;

describe('HooksExternalDialog', () => {
  // A pending edit or removal replaces the events it was made from; a rule added now would set
  // aside part of them, and saving the edit would still rewrite or delete that part.
  it('adds no rule while edits to target hooks are waiting', () => {
    render(
      <QueryClientProvider client={new QueryClient()}>
        <I18nProvider>
          <HooksExternalDialog
            data={data}
            pending
            labelOf={(t) => t}
            agentOf={(t) => t}
            onCancel={() => {}}
            onAdded={() => {}}
          />
        </I18nProvider>
      </QueryClientProvider>,
    );
    fireEvent.change(screen.getByRole('textbox'), { target: { value: '*/moshi-hook *' } });
    fireEvent.click(screen.getByRole('button', { name: 'Add rule' }));
    expect(hooksApi.addExternal).not.toHaveBeenCalled();
  });
});
