import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { it, expect, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import { pluginsApi } from '../../api/plugins';
import { projectMCPClients } from '../../api/mcp';
import { ToastProvider } from '../Toast';
import RoamPlugins from './RoamPlugins';

it('chooses one project MCP writer when both Pi tools are selected', () => {
  expect(projectMCPClients(['pi', 'pi-roam', 'codex'])).toEqual(['codex', 'pi-roam']);
  expect(projectMCPClients(['pi'])).toEqual(['pi']);
});

it('queries on demand and names disabled siblings in the source command preview', async () => {
  const source = 'dir:/tmp/My plugins';
  const plugins = ['demo.one', 'demo.two'];
  const list = vi.spyOn(pluginsApi, 'roam').mockResolvedValue({
    version: '1.12.0',
    instance: 'default',
    sources: [
      { source, managed: true, plugins, state: { kind: 'ready' }, listing: { layer: 'app' } },
    ],
    plugins: plugins.map((name, i) => ({
      name,
      origin: 'yours',
      state: i ? 'off' : 'loaded',
      switch: { kind: 'free', on: !i },
    })),
    plans: [{ action: 'remove', argument: source, source, affected: plugins }],
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <ToastProvider>
          <RoamPlugins />
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
  expect(list).not.toHaveBeenCalled();
  await userEvent.click(screen.getByRole('button', { name: /Pi Roam/ }));
  await userEvent.click(await screen.findByRole('button', { name: /My plugins/ }));
  await userEvent.click(await screen.findByText('Remove'));
  expect(screen.getByText('demo.one, demo.two')).toBeTruthy();
  expect(
    screen.getByText("skillshare plugin remove 'dir:/tmp/My plugins' --target pi-roam -g"),
  ).toBeTruthy();
  expect(list).toHaveBeenCalledTimes(1);
  list.mockRestore();
});
