import { ApiError } from '../api/client';
import type { CLIProvider, UpdateResultItem } from '../api/client';
import type { useT } from '../i18n';

/**
 * The CLI a typed install command starts with, or null when the text is a URL, a path or a
 * repository. Only a program name followed by arguments counts, so `owner/repo` and
 * `~/My Skills` stay sources.
 */
export function commandCLI(
  value: string,
  providers: CLIProvider[],
): { label: string; provider?: CLIProvider } | null {
  const [bin, ...args] = value.trim().split(/\s+/);
  if (args.length === 0 || !/^[A-Za-z0-9][\w.-]*$/.test(bin)) return null;
  const provider = providers.find((p) => p.bin === bin.replace(/\.exe$/, ''));
  return { label: provider?.label ?? bin, provider };
}

/** The command a recorded source runs, or null for any other source. */
export function sourceCommand(source?: string): string | null {
  if (!source?.startsWith('command:')) return null;
  return source.slice('command:'.length).replace(/#skill=[^#]*$/, '');
}

/** "Orca and Rex" in the reader's language. */
export function joinNames(names: string[], locale: string): string {
  // Chinese joins the last two with a bare 和, which sticks to the Latin names around it.
  return new Intl.ListFormat(locale, { type: 'conjunction' })
    .formatToParts([...new Set(names)])
    .map(({ value }) => (/^\p{Script=Han}+$/u.test(value) ? ` ${value} ` : value))
    .join('');
}

/** Why an update left the installed copy as it was. */
export interface CLIFailure {
  /** The CLI's own words, or the reason it gave none. */
  message: string;
  /** The CLI is not on this computer, so another command would not help. */
  missing?: boolean;
  /** Not the command's fault, such as an audit block. */
  other?: boolean;
}

/** What went wrong with a CLI's command, or null for a result that has another cause. */
export function commandFailure(
  { code, message, output }: Pick<UpdateResultItem, 'code' | 'message' | 'output'>,
  cli: string,
  t: ReturnType<typeof useT>,
): CLIFailure | null {
  const after = (reason: string) => [reason, output].filter(Boolean).join('\n\n');
  switch (code) {
    case 'command.missing':
      return { message: t('cliSkills.failed.missing', { cli }), missing: true };
    case 'command.timeout':
      return { message: after(t('cliSkills.failed.timeout', { cli })) };
    case 'command.no_skill':
      return { message: after(t('cliSkills.failed.noSkill', { cli })) };
    case 'command.failed':
      return { message: output || message || '' };
    default:
      return null;
  }
}

/** The same for a request that failed as a whole. */
export function requestFailure(e: unknown, cli: string, t: ReturnType<typeof useT>): CLIFailure {
  const { code, params } = e instanceof ApiError ? e : {};
  const { output, reason } = (params ?? {}) as Record<string, string | undefined>;
  const message = (e as Error).message;
  return (
    commandFailure({ code, output, message: reason || message }, cli, t) ?? { message, other: true }
  );
}
