import { Folder } from 'lucide-react';
import type { AvailableTarget } from '../../api/client';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';

/**
 * The tool a target folder belongs to: the known target whose home folder (e.g. ~/.claude) holds the
 * path. A home folder several tools share is only the one's it is named after.
 */
export function targetOf(path: string, known: AvailableTarget[]): string | null {
  const plain = (p: string) => shortenHome(p.replace(/[\\/]+$/, '')).replaceAll('\\', '/');
  const p = plain(path);
  const homes = known
    .map(({ name, path: skills }) => ({ name, dir: plain(skills).replace(/\/[^/]+$/, '') }))
    .filter(({ dir }) => dir && (p === dir || p.startsWith(`${dir}/`)));
  const longest = Math.max(0, ...homes.map(({ dir }) => dir.length));
  const best = homes.filter(({ dir }) => dir.length === longest);
  if (best.length < 2) return best[0]?.name ?? null;
  return (
    best.find(({ name, dir }) => dir.endsWith(`/.${name}`) || dir === `.${name}`)?.name ?? null
  );
}

export function TargetMark({ path, known }: { path: string; known: AvailableTarget[] }) {
  const name = targetOf(path, known);
  return (
    <AgentTile target={name ?? undefined} fallback={<Folder size={15} className="text-ink-3" />} />
  );
}
