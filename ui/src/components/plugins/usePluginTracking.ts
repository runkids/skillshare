import { useState } from 'react';
import type { PluginTracking } from '../../api/plugins';

export function githubSource(source = '') {
  return (
    /^(?:https:\/\/github\.com\/)?[\w.-]+\/[\w.-]+\/?$/i.test(source.trim()) &&
    !/^\.\.?\//.test(source.trim())
  );
}

export function useTracking(initial?: PluginTracking & { sourceRef?: string }) {
  const [release, setRelease] = useState(initial?.track === 'release');
  const [prefix, setPrefix] = useState(initial?.tagPrefix ?? 'v');
  const [ref, setRef] = useState(initial?.sourceRef ?? '');
  const policy: PluginTracking | undefined = release
    ? {
        track: 'release',
        tagPrefix: prefix === 'v' && initial?.tagPrefix === undefined ? undefined : prefix,
      }
    : undefined;
  return { release, setRelease, prefix, setPrefix, ref, setRef, policy };
}
