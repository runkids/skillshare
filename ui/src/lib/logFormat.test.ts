import { describe, expect, it } from 'vitest';
import type { LogEntry } from '../api/client';
import { formatLogDetail } from './logFormat';

const entry = (cmd: string, args: Record<string, unknown>, msg?: string): LogEntry =>
  ({ ts: '2026-01-01T00:00:00Z', cmd, args, status: 'ok', msg }) as LogEntry;

describe('formatLogDetail', () => {
  it('shows cleanup statistics and distinguishes same-name trash deletions', () => {
    const summary = 'cleanup: removed 1, freed 3 B';
    expect(formatLogDetail(entry('backup', { action: 'cleanup', summary }))).toBe(summary);
    for (const kind of ['skill', 'agent']) {
      const args = { action: 'delete', name: 'same', kind };
      expect(formatLogDetail(entry('trash', args))).toBe(`delete ${kind} same`);
    }
  });

  it('shows which project changed and how', () => {
    expect(
      formatLogDetail(entry('project', { action: 'edit', root: '~/work/app', scope: 'cli' })),
    ).toBe('edit ~/work/app, scope=cli');
  });

  it('lists the targets a project conversion found', () => {
    expect(
      formatLogDetail(
        entry(
          'project',
          { action: 'convert', root: '~/work/app', targets: ['claude', 'cursor'], scope: 'ui' },
          'partial',
        ),
      ),
    ).toBe('convert ~/work/app, targets=claude, cursor, scope=ui — partial');
  });

  it('says which projects a skills switch changed, and which way', () => {
    expect(
      formatLogDetail(
        entry('project', {
          action: 'turn-off',
          roots: ['~/work/app', '~/work/web'],
          skills: 3,
          scope: 'ui',
        }),
      ),
    ).toBe('turn-off, projects=~/work/app, ~/work/web, skills=3, scope=ui');
  });

  it('names the project a sync touched', () => {
    expect(
      formatLogDetail(
        entry('sync', { action: 'sync', root: '~/work/app', targets_total: 2, scope: 'cli' }),
      ),
    ).toBe('root=~/work/app, targets=2, scope=cli');
  });

  it('counts findings accepted earlier apart from the severities', () => {
    expect(
      formatLogDetail(
        entry('audit', { scope: 'all', scanned: 2, passed: 2, critical: 0, accepted: 3 }),
      ),
    ).toBe('all-skills, scanned=2, passed=2, 3 accepted');
  });

  it('shows audit rule mutations with target, severity, and scope', () => {
    expect(
      formatLogDetail(
        entry('audit-rules', { action: 'disable', ids: ['dangling-link'], scope: 'project' }),
      ),
    ).toBe('disable, ids=dangling-link, scope=project');
    expect(
      formatLogDetail(
        entry('audit-rules', {
          action: 'severity',
          pattern: 'prompt-injection',
          severity: 'medium',
          scope: 'global',
        }),
      ),
    ).toBe('severity, pattern=prompt-injection, severity=MEDIUM, scope=global');
    expect(
      formatLogDetail(entry('audit-rules', { action: 'builtin', state: 'off', scope: 'global' })),
    ).toBe('builtin, state=off, scope=global');
    expect(formatLogDetail(entry('audit-rules', { action: 'reset', scope: 'global' }))).toBe(
      'reset, scope=global',
    );
  });
});
