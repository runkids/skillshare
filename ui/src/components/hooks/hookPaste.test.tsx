import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react';
import { expect, it, vi } from 'vitest';
import { hooksApi } from '../../api/hooks';
import { usePasted } from './hookPaste';

vi.mock('../../api/hooks', () => ({ hooksApi: { import: vi.fn() } }));

// "Add all" saves what this returns, so an earlier text's hooks must be gone at once.
it('offers no hooks of an earlier text', async () => {
  vi.mocked(hooksApi.import).mockResolvedValue([{ name: 'old' }] as never);
  const { result, rerender } = renderHook((text: string) => usePasted({ agent: 'claude', text }), {
    initialProps: '{"a":1}',
    wrapper: ({ children }) => (
      <QueryClientProvider client={new QueryClient()}>{children}</QueryClientProvider>
    ),
  });
  await waitFor(() => expect(result.current.data).toHaveLength(1));
  rerender('not json');
  expect(result.current.data).toBeUndefined();
});
