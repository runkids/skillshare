import type { useT } from '../i18n';

/** Why an update left a folder of skills as it is, in the dashboard's language. The reasons come from
 * internal/install.FolderInstallChanged; any other one is shown as the server wrote it. */
export function keptFolderReason(message: string, t: ReturnType<typeof useT>): string {
  const both = message.match(/^(its source .+); (.+ taken out of it)$/);
  if (both) return `${keptFolderReason(both[1], t)} ${keptFolderReason(both[2], t)}`;
  const found = (re: RegExp) => message.match(re)?.[1];
  const added =
    found(/^it contains (.+), which /) ??
    found(/^cannot replace ".+": contains installed skill "([^"]+)"; use skillshare move/);
  if (added) return t('update.kept.added', { name: added });
  const lost = found(/^its source no longer has (.+)$/);
  if (lost) return t('update.kept.lost', { name: lost });
  const left = found(/^its source is now one skill, which leaves out (.+)$/);
  if (left) return t('update.kept.oneSkill', { name: left });
  const takenOut = found(/^(.+) (?:was|were) taken out of it$/);
  if (takenOut) return t('update.kept.takenOut', { name: takenOut });
  if (message === 'its source has no skills') return t('update.kept.empty');
  if (message === 'its install record does not list its files') return t('update.kept.noFiles');
  return message;
}
