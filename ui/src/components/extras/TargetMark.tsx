import { Folder } from 'lucide-react';
import type { AvailableTarget } from '../../api/client';
import { shortenHome } from '../../lib/paths';
import AgentTile from '../AgentTile';

/** The tool a target folder belongs to: the known target whose home folder (e.g. ~/.claude) holds the path. */
export function targetOf(path: string, known: AvailableTarget[]): string | null {
  const p = shortenHome(path.replace(/\/+$/, ''));
  let best: { name: string; len: number } | null = null;
  for (const k of known) {
    const dir = shortenHome(k.path).replace(/\/[^/]+\/?$/, '');
    if (dir && (p === dir || p.startsWith(`${dir}/`)) && dir.length > (best?.len ?? 0))
      best = { name: k.name, len: dir.length };
  }
  return best?.name ?? null;
}

export function TargetMark({ path, known }: { path: string; known: AvailableTarget[] }) {
  const name = targetOf(path, known);
  return (
    <AgentTile target={name ?? undefined} fallback={<Folder size={15} className="text-ink-3" />} />
  );
}
