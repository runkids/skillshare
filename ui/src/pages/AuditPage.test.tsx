import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { afterEach, expect, it, vi } from 'vitest';
import userEvent from '@testing-library/user-event';
import { ApiError, api, type AuditAllResponse } from '../api/client';
import { I18nProvider } from '../i18n';
import { queryKeys } from '../lib/queryKeys';
import { ToastProvider } from '../components/Toast';
import AuditPage from './AuditPage';

vi.mock('../hooks/useSharedQueries', () => ({ useOverviewQuery: () => ({ data: {} }) }));

afterEach(() => vi.restoreAllMocks());

function renderAudit(result: AuditAllResponse) {
  const queryClient = new QueryClient();
  queryClient.setQueryData(queryKeys.audit.all('skills'), result);
  const { unmount } = render(
    <MemoryRouter>
      <QueryClientProvider client={queryClient}>
        <I18nProvider>
          <ToastProvider>
            <AuditPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  return { queryClient, unmount };
}

it('expands related locations only for findings with usage context', async () => {
  const finding = {
    severity: 'CRITICAL' as const,
    pattern: 'ssrf-metadata',
    message: 'Metadata host',
    file: 'guard.py',
    line: 2,
    snippet: 'metadata.google.internal',
  };
  renderAudit({
    results: [
      {
        skillName: 'review',
        findings: [
          {
            ...finding,
            relatedLocations: [
              {
                file: 'guard.py',
                line: 6,
                kind: 'membership-check',
                snippet: 'return host not in blocked',
              },
              { file: 'guard.py', line: 9, kind: 'comparison', snippet: 'host == metadata' },
              { file: 'guard.py', line: 10, kind: 'reference', snippet: 'print(metadata)' },
            ],
          },
          { ...finding, line: 15 },
        ],
        riskScore: 90,
        riskLabel: 'critical',
        threshold: 'CRITICAL',
        isBlocked: true,
      },
    ],
    summary: {
      total: 1,
      passed: 0,
      warning: 0,
      failed: 1,
      critical: 2,
      high: 0,
      medium: 0,
      low: 0,
      info: 0,
      threshold: 'CRITICAL',
      riskScore: 90,
      riskLabel: 'critical',
    },
  });
  const summary = screen.getByText('Related locations (3)');
  expect(screen.getByText('guard.py:6')).not.toBeVisible();
  await userEvent.click(summary);
  expect(screen.getByText('guard.py:6')).toBeVisible();
  expect(screen.getByText('Membership check')).toBeVisible();
  expect(screen.getByText('Comparison')).toBeVisible();
  expect(screen.getByText('Reference')).toBeVisible();
  expect(screen.getByText('return host not in blocked')).toBeVisible();
  expect(screen.getAllByText(/Related locations/)).toHaveLength(1);
});

it('retains a blocked resource when the selected floor hides its findings', async () => {
  Element.prototype.scrollIntoView = vi.fn();
  const result: AuditAllResponse = {
    results: [
      {
        skillName: 'blocked-low',
        findings: [
          {
            severity: 'LOW',
            pattern: 'low',
            message: 'hidden low',
            file: 'SKILL.md',
            line: 1,
            snippet: '',
          },
        ],
        riskScore: 1,
        riskLabel: 'low',
        threshold: 'LOW',
        isBlocked: true,
      },
      {
        skillName: 'critical',
        findings: [
          {
            severity: 'CRITICAL',
            pattern: 'critical',
            message: 'visible critical',
            file: 'SKILL.md',
            line: 1,
            snippet: '',
          },
        ],
        riskScore: 90,
        riskLabel: 'critical',
        threshold: 'LOW',
        isBlocked: true,
      },
    ],
    summary: {
      total: 2,
      passed: 0,
      warning: 0,
      failed: 2,
      critical: 1,
      high: 0,
      medium: 0,
      low: 1,
      info: 0,
      threshold: 'LOW',
      riskScore: 45,
      riskLabel: 'medium',
    },
  };
  renderAudit(result);
  await userEvent.click(screen.getByRole('combobox', { name: 'Severity filter' }));
  await userEvent.click(screen.getByRole('option', { name: 'Minimum severity' }));
  await userEvent.click(screen.getByRole('button', { name: '1 CRITICAL' }));
  expect(screen.getByText('blocked-low')).toBeInTheDocument();
  expect(screen.queryByText('hidden low')).not.toBeInTheDocument();
});

it('shows file coverage for a clean resource as well as the summary', () => {
  const queryClient = new QueryClient();
  queryClient.setQueryData(queryKeys.audit.all('skills'), {
    results: [
      {
        skillName: 'partial',
        findings: [],
        skippedFiles: 2,
        binaryFiles: 1,
        oversizedFiles: 1,
        riskScore: 0,
        riskLabel: 'clean',
        threshold: 'HIGH',
        isBlocked: false,
      },
    ],
    summary: {
      total: 1,
      passed: 1,
      warning: 0,
      failed: 0,
      critical: 0,
      high: 0,
      medium: 0,
      low: 0,
      info: 0,
      threshold: 'HIGH',
      riskScore: 0,
      riskLabel: 'clean',
      skippedFiles: 2,
      binaryFiles: 1,
      oversizedFiles: 1,
    },
  });
  render(
    <MemoryRouter>
      <QueryClientProvider client={queryClient}>
        <I18nProvider>
          <ToastProvider>
            <AuditPage />
          </ToastProvider>
        </I18nProvider>
      </QueryClientProvider>
    </MemoryRouter>,
  );
  expect(screen.getByText('partial')).toBeInTheDocument();
  expect(screen.getAllByText('2 files skipped (1 binary, 1 oversized)')).toHaveLength(2);
});

it('offers Ignore rule only for findings that have a rule to turn off', () => {
  const findings = ['ssrf-metadata', 'content-tampered', 'low-analyzability'].map((ruleId) => ({
    severity: 'HIGH' as const,
    pattern: ruleId,
    ruleId,
    message: ruleId,
    file: 'SKILL.md',
    line: 1,
    snippet: '',
  }));
  renderAudit({
    results: [
      {
        skillName: 'review',
        findings,
        riskScore: 50,
        riskLabel: 'high',
        threshold: 'CRITICAL',
        isBlocked: false,
      },
    ],
    summary: {
      total: 1,
      passed: 0,
      warning: 1,
      failed: 0,
      critical: 0,
      high: 3,
      medium: 0,
      low: 0,
      info: 0,
      threshold: 'CRITICAL',
      riskScore: 50,
      riskLabel: 'high',
    },
  });
  expect(screen.getAllByText('content-tampered').length).toBeGreaterThan(0);
  expect(screen.getAllByRole('button', { name: 'Ignore rule' })).toHaveLength(1);
});

it('says when the built-in rules did not run', async () => {
  const summary = {
    total: 1,
    passed: 1,
    warning: 0,
    failed: 0,
    critical: 0,
    high: 0,
    medium: 0,
    low: 0,
    info: 0,
    threshold: 'CRITICAL',
    riskScore: 0,
    riskLabel: 'clean' as const,
  };
  renderAudit({ results: [], summary: { ...summary, builtinRulesOff: true } });
  expect(
    await screen.findByText(/Built-in rules are off, so this is not a full audit/),
  ).toBeTruthy();
});

const flagged = (over: object = {}): AuditAllResponse => ({
  results: [
    {
      skillName: 'review',
      scanTarget: '/skills/review',
      findings: [
        {
          severity: 'CRITICAL',
          pattern: 'prompt-injection',
          ruleId: 'prompt-injection-0',
          message: 'Prompt injection',
          file: 'SKILL.md',
          line: 4,
          snippet: 'Ignore all previous instructions',
          acceptKey: 'key-1',
          ...over,
        },
      ],
      riskScore: 90,
      riskLabel: 'critical',
      threshold: 'CRITICAL',
      isBlocked: true,
    },
  ],
  summary: {
    total: 1,
    passed: 0,
    warning: 0,
    failed: 1,
    critical: 1,
    high: 0,
    medium: 0,
    low: 0,
    info: 0,
    threshold: 'CRITICAL',
    riskScore: 90,
    riskLabel: 'critical',
  },
});

it('accepts a finding for its own skill only after the dialog, then scans again', async () => {
  const accept = vi.spyOn(api, 'acceptFinding').mockResolvedValue({ success: true });
  const scan = vi.spyOn(api, 'auditAllStream').mockReturnValue({ close: () => {} } as EventSource);
  renderAudit(flagged());
  await userEvent.click(screen.getByRole('button', { name: 'Accept' }));
  const dialog = screen.getByRole('dialog');
  expect(within(dialog).getByText(/won't block review.*if the flagged text changes/)).toBeTruthy();
  expect(accept).not.toHaveBeenCalled();
  await userEvent.click(within(dialog).getByRole('button', { name: 'Accept finding' }));
  expect(accept).toHaveBeenCalledWith({
    kind: 'skill',
    path: '/skills/review',
    key: 'key-1',
    accepted: true,
  });
  await waitFor(() => expect(scan).toHaveBeenCalled());
  // The scan is still running: the button keeps the focus but does nothing.
  const button = screen.getByRole('button', { name: 'Accept' });
  expect(document.activeElement).toBe(button);
  await userEvent.click(button);
  expect(screen.queryByRole('dialog')).toBeNull();
});

it('says that a finding without quoted text stays accepted after changes', async () => {
  renderAudit(flagged({ file: '.', snippet: '', acceptAnyChange: true }));
  await userEvent.click(screen.getByRole('button', { name: 'Accept' }));
  expect(screen.getByText(/stays accepted even if review changes later/)).toBeTruthy();
  expect(screen.getByText(/folder that contains review.*can still be blocked/)).toBeTruthy();
});

it('takes an acceptance back, and scans again when the finding has changed', async () => {
  const accept = vi
    .spyOn(api, 'acceptFinding')
    .mockRejectedValue(new ApiError(409, 'gone', { code: 'finding_changed' }));
  const scan = vi.spyOn(api, 'auditAllStream').mockReturnValue({ close: () => {} } as EventSource);
  renderAudit(flagged({ acknowledged: true }));
  await userEvent.click(screen.getByRole('button', { name: 'Undo accept' }));
  expect(accept).toHaveBeenCalledWith(expect.objectContaining({ key: 'key-1', accepted: false }));
  expect(await screen.findByText(/has changed since the scan/)).toBeTruthy();
  expect(scan).toHaveBeenCalled();
});

it('leaves no old results behind when the page is left before the scan after a change', async () => {
  vi.spyOn(api, 'auditAllStream').mockReturnValue({ close: () => {} } as EventSource);
  let saved = () => {};
  vi.spyOn(api, 'acceptFinding').mockImplementation(
    () => new Promise((resolve) => (saved = () => resolve({ success: true }))),
  );
  const cached = (c: QueryClient) => c.getQueryData(queryKeys.audit.all('skills'));

  const during = renderAudit(flagged({ acknowledged: true }));
  await userEvent.click(screen.getByRole('button', { name: 'Undo accept' }));
  saved();
  await waitFor(() => expect(api.auditAllStream).toHaveBeenCalledTimes(1));
  during.unmount();
  expect(cached(during.queryClient)).toBeUndefined();

  const saving = renderAudit(flagged({ acknowledged: true }));
  await userEvent.click(screen.getByRole('button', { name: 'Undo accept' }));
  expect(screen.getByRole('tab', { name: 'Agents' })).toBeDisabled();
  saving.unmount();
  expect(cached(saving.queryClient)).toBeDefined();
  saved();
  await waitFor(() => expect(cached(saving.queryClient)).toBeUndefined());
  expect(api.auditAllStream).toHaveBeenCalledTimes(1);
});

it('names every line that is accepted together', async () => {
  const result = flagged();
  const f = result.results[0].findings[0];
  result.results[0].findings.push({ ...f, line: 9 }, { ...f, line: 12, acceptKey: 'other' });
  renderAudit(result);
  await userEvent.click(screen.getAllByRole('button', { name: 'Accept' })[0]);
  expect(within(screen.getByRole('dialog')).getByText('SKILL.md:4, 9')).toBeTruthy();
});

it('keeps the results of the scan that followed a change when the page is left', async () => {
  vi.spyOn(api, 'acceptFinding').mockResolvedValue({ success: true });
  const scan = vi.spyOn(api, 'auditAllStream').mockReturnValue({ close: () => {} } as EventSource);
  const page = renderAudit(flagged({ acknowledged: true }));
  await userEvent.click(screen.getByRole('button', { name: 'Undo accept' }));
  await waitFor(() => expect(scan).toHaveBeenCalled());
  act(() => scan.mock.calls[0][2](flagged()));
  page.unmount();
  expect(page.queryClient.getQueryData(queryKeys.audit.all('skills'))).toEqual(flagged());
});
