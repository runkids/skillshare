import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { beforeEach, expect, it, vi } from 'vitest';
import PluginOptionsDialog from './PluginOptionsDialog';
import { loadedDrafts, payload, same } from './pluginOptions';
import { pluginsApi, type PluginOption } from '../../api/plugins';
import { ApiError } from '../../api/http';

vi.mock('../Toast', () => ({ useToast: () => ({ toast: vi.fn() }) }));
vi.mock('../../i18n', async (original) => ({
  ...(await original<typeof import('../../i18n')>()),
  useT: () => (key: string) => key,
}));
vi.mock('../../api/plugins', async (original) => ({
  ...(await original<typeof import('../../api/plugins')>()),
  pluginsApi: { options: vi.fn(), preview: vi.fn(), apply: vi.fn() },
}));

const options: PluginOption[] = [
  {
    key: 'refGuard',
    type: 'boolean',
    title: 'Reference guard',
    default: true,
    declared: null,
    current: null,
    configured: false,
  },
  {
    key: 'limit',
    type: 'number',
    title: 'Limit',
    min: 0,
    max: 10,
    declared: 8,
    current: 5,
    configured: true,
  },
  {
    key: 'mode',
    type: 'string',
    title: 'Mode',
    choices: ['a', 'b'],
    declared: 'b',
    current: null,
    configured: false,
  },
  {
    key: 'tags',
    type: 'string',
    title: 'Tags',
    multiple: true,
    declared: ['x', 'y'],
    current: 'x, y',
    configured: true,
  },
  {
    key: 'endpoint',
    type: 'string',
    title: 'Endpoint',
    default: 'https://default.example',
    declared: null,
    current: null,
    configured: false,
  },
  {
    key: 'token',
    type: 'string',
    title: 'Token',
    sensitive: true,
    declared: null,
    current: null,
    configured: true,
  },
];
const show = () => {
  vi.mocked(pluginsApi.options).mockResolvedValue({ id: 'demo@market', options });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PluginOptionsDialog name="demo" target="claude" label="Claude Code" onClose={vi.fn()} />
    </QueryClientProvider>,
  );
  return screen.findByText('Limit');
};
beforeEach(() => {
  vi.clearAllMocks();
  vi.mocked(pluginsApi.preview).mockResolvedValue({
    revision: 'r1',
    blocked: false,
    changes: [{ name: 'demo', target: 'claude', id: 'demo@market', action: 'options' }],
  });
  vi.mocked(pluginsApi.apply).mockResolvedValue({ result: { results: [] }, failure: '' });
});

it('saves only the options config.yaml manages, after the preview', async () => {
  await show();
  expect(screen.getByRole('button', { name: 'common.save' })).toBeDisabled();
  // Stop managing Limit, and start managing Endpoint by typing into it.
  fireEvent.click(screen.getAllByRole('button', { name: 'plugins.options.unmanage' })[0]);
  fireEvent.change(screen.getByLabelText('Endpoint'), { target: { value: 'https://x.test' } });
  fireEvent.click(screen.getByRole('button', { name: 'common.save' }));
  const request = {
    action: 'options',
    name: 'demo',
    targets: ['claude'],
    options: { mode: 'b', tags: ['x', 'y'], endpoint: 'https://x.test' },
  };
  await waitFor(() => expect(pluginsApi.apply).toHaveBeenCalledWith(request, 'r1'));
  expect(pluginsApi.preview).toHaveBeenCalledWith(request);
});

it('keeps an option out of range from being saved', async () => {
  await show();
  fireEvent.change(screen.getByLabelText('Limit'), { target: { value: '11' } });
  expect(screen.getByRole('button', { name: 'common.save' })).toBeDisabled();
});

it('shows a coded preview error and sends nothing', async () => {
  vi.mocked(pluginsApi.preview).mockRejectedValue(
    new ApiError(400, 'x', { code: 'plugins.error.optionNotNumber' }),
  );
  await show();
  fireEvent.change(screen.getByLabelText('Limit'), { target: { value: '3' } });
  fireEvent.click(screen.getByRole('button', { name: 'common.save' }));
  expect(await screen.findByText('plugins.error.optionNotNumber')).toBeInTheDocument();
  expect(pluginsApi.apply).not.toHaveBeenCalled();
});

it('gives a sensitive option a command, never an input', async () => {
  await show();
  expect(screen.getByText('/plugin configure demo@market')).toBeInTheDocument();
  expect(screen.queryByLabelText('Token')).not.toBeInTheDocument();
});

it('keeps an empty string config.yaml declares when another option is saved', () => {
  const note: PluginOption = {
    key: 'note',
    type: 'string',
    declared: '',
    current: null,
    configured: false,
  };
  const drafts = { ...loadedDrafts([...options, note]), mode: 'b' };
  expect(payload([...options, note], drafts)).toMatchObject({ note: '' });
});

it('loads a single declared value of a list option as a list', () => {
  const tags: PluginOption = {
    key: 'tags',
    type: 'string',
    multiple: true,
    declared: 'a',
    current: null,
    configured: false,
  };
  expect(loadedDrafts([tags])).toEqual({ tags: ['a'] });
});

it('counts dropping a declared empty string as a change', () => {
  expect(same(undefined, '')).toBe(false);
  expect(same('', undefined)).toBe(true);
});
