import type { RoamInventory } from '../../api/plugins';

// Keep the source a single shell argument, including local paths with spaces.
export function quoteArg(value: string) {
  return /^[A-Za-z0-9._:/@+-]+$/.test(value) ? value : "'" + value.replaceAll("'", "'\\''") + "'";
}

// Match the forms accepted by the global CLI's RoamInventory.Plan("add", ...).
export function roamAddSource(input: string): string | null {
  const value = input.trim();
  if (/[\p{Cc}]/u.test(value)) return null;
  if (/^\/.+/.test(value)) return value;
  if (/^[a-zA-Z0-9][a-zA-Z0-9._-]*\/[a-zA-Z0-9_][a-zA-Z0-9._-]*$/.test(value))
    return 'git:github.com/' + value;
  if (/^npm:(?:@[\w.-]+\/)?[\w][\w.-]*(?:@[\w.+~-]+)?$/.test(value)) return value;
  if (
    /^(?:git:[A-Za-z0-9.-]+(?::\d+)?|https:\/\/[A-Za-z0-9.-]+)\/[A-Za-z0-9_][A-Za-z0-9@._/+~-]*$/.test(
      value,
    )
  )
    return value;
  return null;
}

// "git:github.com/owner/repo" reads as "repo", with "git · github.com/owner/repo" below it.
export function roamSourceLabel(source: string) {
  const scheme = /^([a-z][a-z0-9+.-]+):(.*)$/i.exec(source);
  const rest = (scheme ? scheme[2] : source)
    .replace(/^\/\/+/, '')
    .replace(/[\\/]+$/, '')
    .replace(/\.git$/, '');
  const name = rest.split(/[\\/]/).pop() || source;
  return { name, detail: scheme ? `${scheme[1]} · ${rest}` : rest };
}

export type RoamSource = RoamInventory['sources'][number];

/** A source goes by its plugin when it has only one; the line under it names the rest. */
export const roamSourceText = ({ source, plugins }: RoamSource) =>
  plugins.length === 1
    ? { title: plugins[0], detail: source }
    : { title: roamSourceLabel(source).name, detail: plugins.join(', ') };

/** From what a source runs to what its update brings; a source without versions goes by commit. */
export function roamMove({ running, update }: RoamSource) {
  const to = update?.result.to;
  return {
    target: 'pi-roam',
    from: running?.version ?? running?.commit?.slice(0, 7),
    to: to?.version ?? to?.commit?.slice(0, 7),
    fromCommit: running?.commit,
    toCommit: to?.commit,
  };
}
