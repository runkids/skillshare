import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Plus, Trash2 } from 'lucide-react';
import { hooksApi } from '../../api/hooks';
import type { HookExternalRule, HookInventory } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import Button from '../Button';
import IconButton from '../IconButton';
import Spinner from '../Spinner';
import Tooltip from '../Tooltip';
import { rulePattern, scopeCounts } from './hooksExternal';
import HooksExternalForm from './HooksExternalForm';

interface Props {
  data: HookInventory;
  project?: string;
  labelOf: (target: string) => string;
  agentOf: (target: string) => string;
  /** A rule was added or removed: the inventory and each target's hooks are read again. */
  onChanged: () => void;
}

const SHOWN = 3;

/** The hooks.external rules, each with the hooks of this scope it names, and a form for a new one. */
export default function HooksExternalRules({ data, project, labelOf, agentOf, onChanged }: Props) {
  const t = useT();
  const rules = data.source.external ?? [];
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState('');
  const [error, setError] = useState('');
  const key = JSON.stringify(rules);
  const match = useQuery({
    queryKey: queryKeys.hooksExternalMatch(key),
    queryFn: () => hooksApi.matchExternal(rules),
    enabled: rules.length > 0,
    retry: false,
  });

  const remove = async (rule: HookExternalRule) => {
    const id = JSON.stringify(rule);
    setRemoving(id);
    setError('');
    try {
      await hooksApi.removeExternal(rule);
      onChanged();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setRemoving('');
    }
  };

  return (
    <section
      aria-label={t('hooks.external.title')}
      className="flex min-w-0 flex-1 flex-col gap-3 overflow-y-auto"
    >
      <div className="ss-list flex shrink-0 flex-col">
        <div className="flex h-[50px] shrink-0 items-center gap-3 px-4">
          <span className="shrink-0 font-semibold">{t('hooks.external.title')}</span>
          <span className="min-w-0 flex-1 truncate text-xs text-ink-2">
            {t('hooks.external.subtitle')}
          </span>
          <span className="shrink-0 font-mono text-xs text-ink-3">hooks.external</span>
        </div>
        {rules.length === 0 && (
          <p className="p-4 text-[13px] text-ink-2 [border-top:var(--sep)]">
            {t('hooks.external.empty')}
          </p>
        )}
        {rules.map((rule, i) => {
          const { names, byTarget } = scopeCounts(data, match.data?.[i] ?? [], project);
          const targets = byTarget.map(([target, n]) => `${labelOf(target)} ${n}`);
          const pattern = rulePattern(rule);
          const id = JSON.stringify(rule);
          return (
            <div key={id} className="flex items-start gap-3 py-3 pl-4 pr-3 [border-top:var(--sep)]">
              <span className="ss-tag mt-px w-16 shrink-0 justify-center font-mono">
                {rule.file !== undefined ? 'file' : 'command'}
              </span>
              <span className="flex min-w-0 flex-1 flex-col gap-1.5">
                <span className="font-mono text-[13px] font-semibold [overflow-wrap:anywhere]">
                  {pattern}
                </span>
                {match.isPending ? (
                  <Spinner size="sm" />
                ) : (
                  <span className="text-xs text-ink-2">
                    {names.length === 0
                      ? t('hooks.external.ruleMatchesNone')
                      : t(plural('hooks.external.ruleMatches', names.length), {
                          count: String(names.length),
                          targets: targets.join(t('hooks.importSum.listSep')),
                        })}
                  </span>
                )}
                {names.length > 0 && (
                  <span className="flex flex-wrap gap-1.5">
                    {names.slice(0, SHOWN).map((name, j) => (
                      <span key={`${name}:${j}`} className="ss-tag font-mono">
                        {name}
                      </span>
                    ))}
                    {names.length > SHOWN && (
                      <span className="px-1 text-xs text-ink-3">
                        {t('hooks.external.more', { count: String(names.length - SHOWN) })}
                      </span>
                    )}
                  </span>
                )}
              </span>
              <Tooltip content={t('hooks.external.remove')}>
                <IconButton
                  title={undefined}
                  variant="danger-outline"
                  icon={removing === id ? <Spinner size="sm" /> : <Trash2 size={15} />}
                  label={t('hooks.external.removeRule', { rule: pattern })}
                  onClick={() => void remove(rule)}
                  disabled={removing !== ''}
                />
              </Tooltip>
            </div>
          );
        })}
      </div>
      {error && (
        <div className="ss-note bad" role="alert">
          <span className="flex-1 whitespace-pre-wrap">{error}</span>
        </div>
      )}
      {adding ? (
        <HooksExternalForm
          data={data}
          project={project}
          labelOf={labelOf}
          agentOf={agentOf}
          onCancel={() => setAdding(false)}
          onAdded={() => {
            setAdding(false);
            onChanged();
          }}
        />
      ) : (
        <span className="flex flex-wrap items-center gap-2.5 px-1">
          <Button variant="ghost" size="sm" onClick={() => setAdding(true)}>
            <Plus size={14} />
            {t('hooks.external.newRule')}
          </Button>
          {rules.length > 0 && (
            <span className="text-xs text-ink-3">{t('hooks.external.removeHint')}</span>
          )}
        </span>
      )}
    </section>
  );
}
