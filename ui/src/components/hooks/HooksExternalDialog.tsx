import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { hooksApi } from '../../api/hooks';
import type { HookExternalRule, HookInventory } from '../../api/hooks';
import { useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import AgentIcon from '../AgentIcon';
import AgentTile from '../AgentTile';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import {
  commandRules,
  makeRule,
  programRule,
  rowCommands,
  ruleFile,
  ruleMatchesRow,
  rulePattern,
  ruleProblem,
  scopeHooks,
  suggestRule,
  type IgnoredHook,
  type RuleKind,
} from './hooksExternal';
import { rowTitle, type ImportRow } from './hooksImport';

interface Props {
  /** The hook the rule is made from: the rule's kind follows its Agent, and the rule must match it. */
  row?: ImportRow;
  /** The file the hook is in, shown with it. */
  path?: string;
  data: HookInventory;
  /** The hooks.projects root the dialog shows: matches are listed in that scope, as the dialog lists them. */
  project?: string;
  labelOf: (target: string) => string;
  agentOf: (target: string) => string;
  /**
   * Edits or removals of target hooks are waiting. Each replaces the events it was made from, so a
   * rule added now would set aside part of them and saving would still rewrite or delete that part.
   */
  pending?: boolean;
  onCancel: () => void;
  onAdded: () => void;
}

/**
 * A hooks.external rule being written, in its own dialog so the hook, the rule and every hook it
 * ignores have room: which Agent, which event or file, and the commands. Saving adds the rule to
 * the config at once; nothing else is waiting on it.
 */
export default function HooksExternalDialog({
  row,
  path,
  data,
  project,
  labelOf,
  agentOf,
  pending = false,
  onCancel,
  onAdded,
}: Props) {
  const t = useT();
  const initial: HookExternalRule = row ? suggestRule(row, agentOf(row.target)) : { command: '' };
  const [kind, setKind] = useState<RuleKind>(initial.file !== undefined ? 'file' : 'command');
  const [pattern, setPattern] = useState(rulePattern(initial));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const rule = makeRule(kind, pattern);
  const problem = ruleProblem(rule);
  const ownRow = !row || ruleMatchesRow(rule, row);
  // Asked once typing pauses, so each key does not read every target's files.
  const ask = problem ? '' : JSON.stringify(rule);
  const [asked, setAsked] = useState(ask);
  useEffect(() => {
    const timer = setTimeout(() => setAsked(ask), 250);
    return () => clearTimeout(timer);
  }, [ask]);
  const match = useQuery({
    queryKey: queryKeys.hooksExternalMatch(asked),
    queryFn: () => hooksApi.matchExternal([JSON.parse(asked) as HookExternalRule]),
    enabled: asked !== '',
    retry: false,
  });
  const hooks = scopeHooks(data, asked && match.data ? match.data[0] : [], project);
  const title = t(row ? 'hooks.external.formTitle' : 'hooks.external.newRule');

  const add = async () => {
    setSaving(true);
    setError('');
    try {
      await hooksApi.addExternal(rule);
      onAdded();
    } catch (e) {
      setError((e as Error).message);
      setSaving(false);
    }
  };

  return (
    <DialogShell
      open
      onClose={onCancel}
      padding="none"
      preventClose={saving}
      ariaLabel={title}
      className="!max-w-[720px]"
    >
      <DialogHeader title={title} onClose={onCancel} closeDisabled={saving} />
      <div className="db">
        <p className="text-[13px] text-ink-2">{t('hooks.external.formHint')}</p>
        {row && (
          <ThisHook
            row={row}
            path={path}
            kind={kind}
            pattern={pattern}
            setPattern={setPattern}
            saving={saving}
            labelOf={labelOf}
          />
        )}
        <div className="ss-fld">
          <span className="text-[13px] font-semibold">{t('hooks.external.patternLabel')}</span>
          <div className="flex flex-wrap items-center gap-2.5">
            {row ? (
              <span className="ss-tag shrink-0 font-mono">{kind}</span>
            ) : (
              <SegmentedControl
                value={kind}
                onChange={setKind}
                options={[
                  { value: 'command', label: 'command' },
                  { value: 'file', label: 'file' },
                ]}
              />
            )}
            <span
              className={`ss-inp min-w-[220px] flex-1 font-mono ${problem && pattern ? 'err' : ''}`}
            >
              <input
                value={pattern}
                onChange={(e) => setPattern(e.target.value)}
                aria-label={t('hooks.external.patternLabel')}
                spellCheck={false}
                disabled={saving}
                autoFocus
              />
            </span>
          </div>
          <span className={`text-xs ${problem && pattern ? 'text-bad' : 'text-ink-3'}`}>
            {problem && pattern ? (
              t(problem)
            ) : (
              <>
                {t(kind === 'file' ? 'hooks.external.fileHint' : 'hooks.external.commandHint')}{' '}
                {/* The wildcard set apart from the words, so it does not read as punctuation. */}
                <code className="rounded bg-[var(--sel)] px-1 font-mono text-ink">*</code>{' '}
                {t('hooks.external.starMeans')}
              </>
            )}
          </span>
        </div>
        {!problem && (
          <div className="ss-fld" aria-live="polite">
            <span className="text-[13px] font-semibold">{t('hooks.external.willIgnore')}</span>
            {match.error ? (
              <span className="text-xs text-bad">{(match.error as Error).message}</span>
            ) : match.isFetching && !match.data ? (
              <Spinner size="sm" />
            ) : hooks.length === 0 ? (
              <span className="text-xs text-ink-3">{t('hooks.external.matchNone')}</span>
            ) : (
              <IgnoredHooks hooks={hooks} labelOf={labelOf} agentOf={agentOf} />
            )}
            {!ownRow && <span className="text-xs text-bad">{t('hooks.external.notThisHook')}</span>}
          </div>
        )}
        {pending && (
          <div className="ss-note warn">
            <span className="flex-1">{t('hooks.external.applyFirst')}</span>
          </div>
        )}
        {error && (
          <div className="ss-note bad" role="alert">
            <span className="flex-1 whitespace-pre-wrap">{error}</span>
          </div>
        )}
      </div>
      <div className="df">
        <span className="min-w-0 flex-1 truncate text-xs text-ink-3" title={data.source.configPath}>
          {t('hooks.external.saveNote', { file: shortenHome(data.source.configPath) })}
        </span>
        <Button variant="ghost" onClick={onCancel} disabled={saving}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          loading={saving}
          disabled={Boolean(problem) || !ownRow || pending}
          onClick={() => void add()}
        >
          {t('hooks.external.add')}
        </Button>
      </div>
    </DialogShell>
  );
}

/**
 * The hook the rule is made from: its Agent, event or file, and the commands it runs. When an
 * event holds the user's own hooks next to a tool's, each command that can make a rule is a choice.
 */
function ThisHook({
  row,
  path,
  kind,
  pattern,
  setPattern,
  saving,
  labelOf,
}: {
  row: ImportRow;
  path?: string;
  kind: RuleKind;
  pattern: string;
  setPattern: (pattern: string) => void;
  saving: boolean;
  labelOf: (target: string) => string;
}) {
  const t = useT();
  const commands = [...new Set(rowCommands(row))];
  const choices = kind === 'command' ? commandRules(row) : [];
  const picking = choices.length > 1;
  const choosable = new Set(choices.map((c) => rulePattern(c.rule)));
  return (
    <div className="ss-fld">
      <span className="text-[13px] font-semibold">
        {t(picking ? 'hooks.external.pickCommand' : 'hooks.external.thisHook')}
      </span>
      <div className="ss-list !shadow-none">
        <div className="flex items-center gap-3 px-3.5 py-2.5">
          <AgentTile target={row.target} />
          <span className="flex min-w-0 flex-1 flex-col gap-px">
            <span className="text-[13px]">
              <span className="font-semibold">{labelOf(row.target)}</span>{' '}
              <span dir="ltr" className="font-mono">
                {kind === 'file' ? ruleFile(row) : rowTitle(row)}
              </span>
            </span>
            {path && (
              <span
                dir="ltr"
                className="truncate font-mono text-xs text-ink-3 rtl:text-right"
                title={path}
              >
                {shortenHome(path)}
              </span>
            )}
          </span>
        </div>
        {kind === 'command' && (
          <div
            role={picking ? 'radiogroup' : undefined}
            aria-label={t('hooks.external.pickCommand')}
          >
            {commands.map((command) => {
              const value = rulePattern(programRule(command));
              const ok = choosable.has(value);
              const on = picking && ok && value === pattern.trim();
              return picking ? (
                <button
                  key={command}
                  type="button"
                  role="radio"
                  aria-checked={on}
                  className={`ss-r w-full !min-h-[40px] text-left ${on ? 'sel' : ''}`}
                  onClick={() => setPattern(value)}
                  disabled={saving || !ok}
                >
                  <span className={`ss-chk rad ${on ? 'on' : ''}`} />
                  <span
                    dir="ltr"
                    className="min-w-0 flex-1 truncate font-mono text-xs rtl:text-right"
                    title={command}
                  >
                    {command}
                  </span>
                </button>
              ) : (
                <div
                  dir="ltr"
                  key={command}
                  className="truncate px-3.5 py-2 font-mono text-xs text-ink-2 [border-top:var(--sep)] rtl:text-right"
                  title={command}
                >
                  {command}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}

const SHOWN = 8;

/**
 * The hooks a rule ignores, one per line: which Agent, which event or file, and the command it
 * runs, so the user sees what is set aside without opening the target's settings.
 */
export function IgnoredHooks({
  hooks,
  labelOf,
  agentOf,
}: {
  hooks: IgnoredHook[];
  labelOf: (target: string) => string;
  agentOf: (target: string) => string;
}) {
  const t = useT();
  return (
    // A grid, so each column lines up across the hooks: Agent, event or file, command.
    <ul className="grid grid-cols-[auto_auto_minmax(0,1fr)] items-center gap-x-4 gap-y-1 text-xs">
      {hooks.slice(0, SHOWN).map((hook, i) => (
        <li key={`${hook.target}:${hook.name}:${i}`} className="contents">
          <span className="flex items-center gap-1.5 text-ink">
            <AgentIcon target={agentOf(hook.target)} size={12} />
            {labelOf(hook.target)}
          </span>
          <span className="font-mono text-ink">{hook.name}</span>
          <span
            dir="ltr"
            className="truncate font-mono text-ink-3 rtl:text-right"
            title={hook.commands.join('\n')}
          >
            {hook.commands.join(' · ')}
          </span>
        </li>
      ))}
      {hooks.length > SHOWN && (
        <li className="col-span-3 text-ink-3">
          {t('hooks.external.more', { count: String(hooks.length - SHOWN) })}
        </li>
      )}
    </ul>
  );
}
