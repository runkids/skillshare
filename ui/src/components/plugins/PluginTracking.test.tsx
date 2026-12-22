import { render } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { ReleaseDetails } from './PluginTracking';

vi.mock('../../i18n', () => ({ useT: () => (key: string) => key }));

const commit = '0123456789abcdef0123456789abcdef01234567';
const binding = { track: 'release' as const, tagPrefix: 'codex-v', commit };
const released = { ...binding, releaseTag: 'codex-v1.2.0' };

describe('ReleaseDetails', () => {
  it('names only the release on a row and keeps the full commit in its title', () => {
    const { container } = render(<ReleaseDetails show="row" binding={released} />);
    expect(container.textContent).toBe('codex-v1.2.0');
    expect(container.firstElementChild).toHaveAttribute(
      'title',
      `plugins.trackRelease · plugins.tagPrefix "codex-v" · codex-v1.2.0 · ${commit}`,
    );
  });

  it('shows only the installed tag and short commit under the policy checkbox', () => {
    const { container } = render(<ReleaseDetails show="installed" binding={released} />);
    expect(container.textContent).toBe('codex-v1.2.0 · 0123456');
    expect(container.firstElementChild).toHaveAttribute('title', `codex-v1.2.0 · ${commit}`);
  });

  // A disabled binding keeps what was applied before its saved policy.
  it.each([
    ['codex-v', undefined],
    ['codex-v', 'v1.0.0'],
    // Every tag starts with the empty prefix, but that one selects bare versions only.
    ['', 'v1.0.0'],
  ])(
    'does not present a commit as the release of prefix "%s" when its tag is %s',
    (tagPrefix, releaseTag) => {
      const saved = { ...binding, tagPrefix, releaseTag };
      const row = render(<ReleaseDetails show="row" binding={saved} />);
      expect(row.container.textContent).toBe(`${tagPrefix}*`);
      expect(row.container.innerHTML).not.toContain('0123456');
      const full = render(<ReleaseDetails binding={saved} />);
      expect(full.container.textContent).toBe(
        `plugins.trackRelease · plugins.tagPrefix "${tagPrefix}"`,
      );
      expect(render(<ReleaseDetails show="installed" binding={saved} />).container.innerHTML).toBe(
        '',
      );
    },
  );
});
