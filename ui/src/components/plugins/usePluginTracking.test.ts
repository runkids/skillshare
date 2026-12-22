import { describe, expect, it } from 'vitest';
import { githubSource } from './usePluginTracking';

describe('githubSource', () => {
  it('offers release tracking for saved Claude folders', () => {
    expect(githubSource('https://github.com/example/plugins/tree/HEAD/plugins/claude')).toBe(true);
  });

  it.each(['tree/main/demo', 'tree/HEAD/', 'tree/HEAD/../demo', 'tree/HEAD/a//b', 'tree/HEAD/a?b'])(
    'rejects unsupported folder URLs ending in %s',
    (path) => {
      expect(githubSource(`https://github.com/example/plugins/${path}`)).toBe(false);
    },
  );
});
