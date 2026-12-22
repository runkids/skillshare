import { describe, expect, it } from 'vitest';
import type { BundleCheckResult } from '../../api/bundles';
import { bundleChange, editedSkills, removalPlan, updateAvailable } from './bundleView';

const check = (extra: Partial<BundleCheckResult>): BundleCheckResult => ({
  name: 'aws-core',
  source: '/demo/aws-core',
  status: 'up_to_date',
  ...extra,
});

describe('bundleChange', () => {
  it('shows the version arrow when versions differ even though a skill was edited', () => {
    const modified = check({ status: 'modified', currentVersion: '1.4.0', latestVersion: '1.5.0' });

    expect(bundleChange(modified)).toEqual({ from: '1.4.0', to: '1.5.0' });
    expect(updateAvailable(modified)).toBe(true);
  });

  it('shows nothing when the versions match', () => {
    const current = check({ currentVersion: '1.5.0', latestVersion: '1.5.0' });

    expect(bundleChange(current)).toBeNull();
    expect(updateAvailable(current)).toBe(false);
  });

  it('falls back to short commits for a plugin without a version', () => {
    const moved = check({
      status: 'update_available',
      currentCommit: '2c1cdcdd5cc4',
      latestCommit: '07f1be4a1879',
    });

    expect(bundleChange(moved)).toEqual({ from: '2c1cdcd', to: '07f1be4' });
  });

  it('offers no update for a failed check', () => {
    expect(updateAvailable(check({ status: 'error', error: 'offline' }))).toBe(false);
  });
});

describe('editedSkills', () => {
  it('names the skills the update would skip, and no servers', () => {
    const edited = editedSkills(
      check({
        items: [
          { kind: 'skill', name: 'aws-iam', action: 'modified' },
          { kind: 'skill', name: 'aws-s3', action: 'up_to_date' },
          { kind: 'mcp', name: 'aws-mcp', action: 'modified' },
        ],
      }),
    );

    expect([...edited]).toEqual(['aws-iam']);
  });
});

describe('removalPlan', () => {
  it('separates skills that go, servers that leave and edited skills that stay', () => {
    expect(
      removalPlan([
        { kind: 'skill', name: 'aws-cdk', action: 'remove' },
        { kind: 'skill', name: 'aws-iam', action: 'modified' },
        { kind: 'mcp', name: 'aws-mcp', action: 'remove' },
      ]),
    ).toEqual({ skills: ['aws-cdk'], servers: ['aws-mcp'], kept: ['aws-iam'] });
  });
});
