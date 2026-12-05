import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { hooksApi } from '../../api/hooks';
import type { HookExternalRule, HookInventory } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import AgentIcon from '../AgentIcon';
import Button from '../Button';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import {
  commandRules,
  makeRule,
  scopeHooks,
  ruleMatchesRow,
  rulePattern,
  ruleProblem,
  suggestRule,
  type RuleKind,
} from './hooksExternal';
import { commandSummary } from './hooksImport';
import type { ImportRow } from './hooksImport';

interface Props {
  /** The hook the rule is made from: the rule's kind follows its Agent, and the rule must match it. */
  row?: ImportRow;
  agent?: string;
  data: HookInventory;
  /** The hooks.projects root the dialog shows: matches are counted in that scope, as the dialog lists them. */
  project?: string;
  labelOf: (target: string) => string;
  agentOf: (target: string) => string;
  onCancel: () => void;
  onAdded: () => void;
}

/**
 * A hooks.external rule being written: what it matches among the hooks not managed yet, before it is
 * saved. Saving adds the rule to the config at once; nothing else is waiting on it.
 */
export default function HooksExternalForm({
  row,
  agent,
  data,
  project,
  labelOf,
  agentOf,
  onCancel,
  onAdded,
}: Props) {
  const t = useT();
  const initial: HookExternalRule = row && agent ? suggestRule(row, agent) : { command: '' };
  const [kind, setKind] = useState<RuleKind>(initial.file !== undefined ? 'file' : 'command');
  const [pattern, setPattern] = useState(rulePattern(initial));
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const rule = makeRule(kind, pattern);
  // An event can hold the user's own hooks next to the tool's: the user says which command is the tool's.
  const choices = row && kind === 'command' ? commandRules(row) : [];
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
  const count = hooks.length;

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
    <div className="flex flex-col gap-2.5 rounded-[var(--r-ctl)] bg-sunken p-3.5">
      <span className="text-[13px] font-semibold">
        {t(row ? 'hooks.external.formTitle' : 'hooks.external.newRule')}
      </span>
      <span className="text-xs leading-normal text-ink-2">{t('hooks.external.formHint')}</span>
      {choices.length > 1 && (
        <div className="flex flex-wrap items-center gap-1.5 text-xs text-ink-2">
          <span className="mr-1">{t('hooks.external.pickCommand')}</span>
          {choices.map((choice) => {
            const on = rulePattern(choice.rule) === pattern.trim();
            return (
              <button
                key={choice.command}
                type="button"
                className={`ss-tag max-w-[320px] cursor-pointer truncate font-mono ${on ? '!bg-[var(--sel)] !text-ink' : ''}`}
                aria-pressed={on}
                title={choice.command}
                onClick={() => setPattern(rulePattern(choice.rule))}
                disabled={saving}
              >
                {commandSummary(choice.command)}
              </button>
            );
          })}
        </div>
      )}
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
        {problem && pattern
          ? t(problem)
          : t(kind === 'file' ? 'hooks.external.fileHint' : 'hooks.external.commandHint')}
      </span>
      {!problem && (
        <div
          className="flex min-h-6 flex-wrap items-center gap-1.5 text-xs text-ink-2"
          aria-live="polite"
        >
          {match.error ? (
            <span className="text-bad">{(match.error as Error).message}</span>
          ) : match.isFetching && !match.data ? (
            <Spinner size="sm" />
          ) : count === 0 ? (
            <span>{t('hooks.external.matchNone')}</span>
          ) : (
            <>
              <span className="mr-1">
                {t(plural('hooks.external.matchCount', count), { count: String(count) })}
              </span>
              <HookChips hooks={hooks} labelOf={labelOf} agentOf={agentOf} />
            </>
          )}
        </div>
      )}
      {!problem && !ownRow && (
        <span className="text-xs text-bad">{t('hooks.external.notThisHook')}</span>
      )}
      {error && <span className="text-xs text-bad whitespace-pre-wrap">{error}</span>}
      <div className="flex flex-wrap items-center gap-2">
        <span className="min-w-0 flex-1 text-xs text-ink-3">
          {t('hooks.external.saveNote', { file: shortenHome(data.source.configPath) })}
        </span>
        <Button variant="ghost" size="sm" onClick={onCancel} disabled={saving}>
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          size="sm"
          loading={saving}
          disabled={Boolean(problem) || !ownRow}
          onClick={() => void add()}
        >
          {t('hooks.external.add')}
        </Button>
      </div>
    </div>
  );
}

const SHOWN = 6;

/**
 * The matched hooks, each with its Agent's icon, so which target holds one reads without a count
 * beside a name. Past a few, the rest is a number.
 */
export function HookChips({
  hooks,
  labelOf,
  agentOf,
}: {
  hooks: { target: string; name: string }[];
  labelOf: (target: string) => string;
  agentOf: (target: string) => string;
}) {
  const t = useT();
  return (
    <>
      {hooks.slice(0, SHOWN).map((hook, i) => (
        <span
          key={`${hook.target}:${hook.name}:${i}`}
          className="ss-tag font-mono !text-ink"
          title={labelOf(hook.target)}
        >
          <AgentIcon target={agentOf(hook.target)} size={11} />
          {hook.name}
        </span>
      ))}
      {hooks.length > SHOWN && (
        <span className="px-1 text-ink-3">
          {t('hooks.external.more', { count: String(hooks.length - SHOWN) })}
        </span>
      )}
    </>
  );
}
