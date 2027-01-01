import { describe, expect, it } from 'vitest';
import type { DSHGroup } from '../../api/mcp';
import { findDSH } from './dshView';

const groups: DSHGroup[] = [
  { path: '/h/.dsh/cordis.patch.yml', servers: [{ name: 'internal-docs' }] },
  { profile: 'desktop', path: '/d', servers: [{ name: 'GitHub' }, { name: 'notion' }] },
  { profile: 'web', path: '/w', problem: 'invalid', servers: [] },
];

describe('findDSH', () => {
  it('matches part of a name in any case and keeps a file that could not be used', () => {
    expect(findDSH(groups, ' git ').map((g) => [g.profile, g.servers.map((s) => s.name)])).toEqual([
      ['desktop', ['GitHub']],
      ['web', []],
    ]);
  });

  it('keeps every group without a query', () => {
    expect(findDSH(groups, '')).toEqual(groups);
  });
});
