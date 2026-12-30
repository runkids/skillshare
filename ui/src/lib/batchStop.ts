import { plural, type useT } from '../i18n';

type T = ReturnType<typeof useT>;
type ItemError = { name: string; error: string };

const MAX_NAMES = 5;
// The prefixes come from internal/install: ErrNotAttempted and a failed save of the records.
const LEFT = 'not attempted: ';
const SAVE = 'failed to save install metadata: ';

function shortList(names: string[]): string {
  const more = names.length - MAX_NAMES;
  return names.slice(0, MAX_NAMES).join(', ') + (more > 0 ? ` +${more}` : '');
}

/** Joins the errors of a batch, giving a reason that several items share once. */
export function joinItemErrors(errors: ItemError[]): string {
  const byReason = new Map<string, string[]>();
  for (const { name, error } of errors) {
    byReason.set(error, [...(byReason.get(error) ?? []), name]);
  }
  return [...byReason].map(([reason, names]) => `${shortList(names)}: ${reason}`).join('; ');
}

/** What a batch that ended early did with one item: left it out, or changed its files without a
 * record. `detail` is the server's reason of a failed save; without it skillshare was closing. */
function parseStop(error: string): { left: boolean; detail?: string } | undefined {
  const left = error.startsWith(LEFT);
  const cause = left ? error.slice(LEFT.length) : error;
  if (cause.startsWith(SAVE)) return { left, detail: cause.slice(SAVE.length) };
  return left && cause === 'skillshare is shutting down' ? { left } : undefined;
}

/** One item's message in the dashboard's language; any other message stays as the server wrote it. */
export function stoppedItemMessage(message: string | undefined, t: T): string | undefined {
  const stop = message === undefined ? undefined : parseStop(message);
  if (!stop) return message;
  if (stop.detail === undefined) return t('update.stop.closing');
  return t(stop.left ? 'update.stop.saveFailed' : 'update.stop.unsaved', { detail: stop.detail });
}

/** Says once why an install batch ended early and what to do about it, and returns the errors that
 * have another cause. */
export function explainInstallStop(
  errors: ItemError[],
  t: T,
): { message?: string; others: ItemError[] } {
  const others: ItemError[] = [];
  const unsaved: string[] = [];
  let left = 0;
  let detail: string | undefined;
  for (const item of errors) {
    const stop = parseStop(item.error);
    if (!stop) {
      others.push(item);
      continue;
    }
    detail ??= stop.detail;
    if (stop.left) left++;
    else unsaved.push(item.name);
  }
  const lines: string[] = [];
  if (left > 0) {
    const key = detail === undefined ? 'install.stop.closing' : 'install.stop.left';
    lines.push(t(plural(key, left), { count: left }));
  }
  if (unsaved.length > 0) {
    lines.push(
      t('install.stop.unsaved', { names: shortList(unsaved), force: t('install.url.force') }),
    );
  }
  if (detail !== undefined) lines.push(t('install.stop.reason', { detail }));
  return { message: lines.length > 0 ? lines.join('\n') : undefined, others };
}
