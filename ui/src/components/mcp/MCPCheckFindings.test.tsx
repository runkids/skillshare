import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, it, vi } from 'vitest';
import { I18nProvider } from '../../i18n';
import MCPCheckFindings from './MCPCheckFindings';

// Accepting sends back the revision the user looked at, so a change since then is refused.
it('lists the tools under review and accepts that revision once', async () => {
  const accept = vi.fn();
  render(
    <I18nProvider>
      <MCPCheckFindings
        name="docs"
        findings={[
          {
            level: 'warning',
            check: 'tool-change',
            target: '',
            message:
              "tool definitions changed since they were reviewed: search, write; review them, then run skillshare mcp check 'docs' --live --accept-tools --revision r1 --root '' -g",
          },
        ]}
        reviews={{
          byServer: {
            docs: {
              status: 'changed',
              revision: 'r1',
              changes: [
                {
                  tool: 'search',
                  change: 'changed',
                  fields: ['description', 'inputSchema'],
                  definition: '{\n  "name": "search"\n}',
                  auditFindings: [
                    { severity: 'HIGH', pattern: 'prompt-injection', message: 'Prompt injection' },
                  ],
                },
                { tool: 'write', change: 'removed' },
              ],
            },
          },
          accept,
        }}
      />
    </I18nProvider>,
  );
  expect(screen.getByText('description, inputSchema')).toBeInTheDocument();
  expect(screen.getByText('HIGH: Prompt injection')).toBeInTheDocument();
  expect(screen.getByText('write')).toBeInTheDocument();
  await userEvent.click(screen.getByRole('button', { name: 'Accept these tools' }));
  expect(accept).toHaveBeenCalledTimes(1);
  expect(accept).toHaveBeenCalledWith('docs', 'r1');
});
