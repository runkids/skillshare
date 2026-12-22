import { useState } from 'react';
import type { PluginTracking } from '../../api/plugins';

export function githubSource(source = '') {
  const value = source.trim();
  const https = /^https:\/\/github\.com\//i;
  const path = value.replace(https, '');
  const marker = '/tree/HEAD/';
  const index = path.indexOf(marker);
  if (index !== -1) {
    if (!https.test(value)) return false;
    const folder = path.slice(index + marker.length);
    if (/[\\:?#\0\r\n]|%(?![\da-f]{2})/i.test(folder)) return false;
    if (folder.split('/').some((part) => !part || part === '.' || part === '..')) return false;
  }
  const base = index === -1 ? path : path.slice(0, index);
  const repo = base.replace(/\/$/, '').replace(/\.git$/, '');
  return /^[a-z0-9][\w.-]*\/[\w.-]+$/i.test(repo) && !/\/\.+$/.test(repo);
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
