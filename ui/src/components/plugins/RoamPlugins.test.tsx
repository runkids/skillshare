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

it('focuses only the clicked source and keeps built-ins collapsed when cleared', async () => {
  const list = vi.spyOn(pluginsApi, 'roam').mockResolvedValue({
    version: '1.12.0',
    instance: 'default',
    sources: ['npm:demo', 'npm:demo-tools'].map((source) => ({
      source,
      managed: false,
      plugins: [],
      state: { kind: 'ready' },
      listing: { layer: 'app' },
    })),
    plugins: [
      { name: 'pi.auth', state: 'loaded', origin: 'earendil', switch: { kind: 'free', on: true } },
    ],
    plans: [],
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <ToastProvider>
          <RoamPlugins dialog={{ open: true, source: 'npm:demo', setOpen: vi.fn() }} />
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
  expect(await screen.findByText('demo')).toBeTruthy();
  expect(screen.queryByText('demo-tools')).toBeNull();
  await userEvent.clear(screen.getByRole('searchbox'));
  expect(await screen.findByText('demo-tools')).toBeTruthy();
  expect(
    screen
      .getByRole('button', { name: /Built-in and local plugins/ })
      .getAttribute('aria-expanded'),
  ).toBe('false');
  list.mockRestore();
});

it('only manages an external source after confirmation without repeating the plugin list', async () => {
  const source = 'npm:demo';
  const plugins = ['demo.one', 'demo.two'];
  const change = vi.spyOn(pluginsApi, 'roamChange').mockResolvedValue({});
  const list = vi.spyOn(pluginsApi, 'roam').mockResolvedValue({
    version: '1.12.0',
    instance: 'default',
    revision: 'reviewed',
    sources: [
      { source, managed: false, plugins, state: { kind: 'ready' }, listing: { layer: 'app' } },
    ],
    plugins: plugins.map((name) => ({
      name,
      state: 'off',
      origin: 'installed',
      switch: { kind: 'free', on: false },
    })),
    plans: [{ action: 'import', source, argument: source, affected: plugins }],
  });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <I18nProvider>
        <ToastProvider>
          <RoamPlugins dialog={{ open: true, source, setOpen: vi.fn() }} />
        </ToastProvider>
      </I18nProvider>
    </QueryClientProvider>,
  );
  const search = await screen.findByRole('searchbox');
  await userEvent.clear(search);
  await userEvent.type(search, 'demo.one');
  expect(await screen.findByText('demo.two')).toBeTruthy();
  const manage = await screen.findByRole('button', { name: 'Manage with Skillshare' });
  expect(screen.queryByText(plugins.join(', '))).toBeNull();
  await userEvent.click(manage);
  expect(await screen.findByText(/Plugins affected: 2/)).toBeTruthy();
  await userEvent.click(screen.getByRole('button', { name: 'Cancel' }));
  expect(change).not.toHaveBeenCalled();
  await userEvent.click(manage);
  await userEvent.click(await screen.findByRole('button', { name: 'Confirm' }));
  expect(change).toHaveBeenCalledExactlyOnceWith('import', source, 'reviewed');
  list.mockRestore();
  change.mockRestore();
});
