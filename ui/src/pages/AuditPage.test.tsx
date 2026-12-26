import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import { expect, it, vi } from 'vitest';
import userEvent from '@testing-library/user-event';
import type { AuditAllResponse } from '../api/client';
import { I18nProvider } from '../i18n';
import { queryKeys } from '../lib/queryKeys';
import { ToastProvider } from '../components/Toast';
import AuditPage from './AuditPage';

vi.mock('../hooks/useSharedQueries', () => ({ useOverviewQuery: () => ({ data: {} }) }));

function renderAudit(result: AuditAllResponse) {
  const queryClient = new QueryClient();
  queryClient.setQueryData(queryKeys.audit.all('skills'), result);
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
