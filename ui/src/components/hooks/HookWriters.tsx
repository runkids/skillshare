import { useState } from 'react';
import { Target } from 'lucide-react';
import { formatDateTime, plural, useI18n, useT } from '../../i18n';
import AgentTile from '../AgentTile';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import Switch from '../Switch';
import { Mark, type OwnerHandlers } from './HookOwnerParts';
import { whenAll } from './hooksBoardData';
import { sightings, writers, type Writer } from './hookWritersData';
import type { HookExternalRule } from '../../api/hooks';
import { uniq } from '../../lib/uniq';
import type { HookOwner, ModelHook } from './hooksModel';
import { agentOfKey, keyLabel, rootName } from './hooksView';

const Stack = ({ hooks, accounts }: { hooks: ModelHook[]; accounts: Record<string, string> }) => (
  <span className="ss-stack">
    {uniq(hooks.map((h) => h.key)).map((key) => (
      <AgentTile
        key={key}
        target={agentOfKey(accounts, key)}
        iconSize={13}
        title={keyLabel(accounts, key)}
      />
    ))}
  </span>
);

/** Who writes hooks on this computer: each program can be blocked or kept off the page. */
export default function HookWriters({
  owners,
  blocked,
  accounts,
  recorded,
  on,
  onUnblockRules,
  onOpen,
  onRead,
  onImport,
  onClose,
}: {
  owners: HookOwner[];
  blocked: HookExternalRule[];
  accounts: Record<string, string>;
  /** False until the hooks were marked seen once, when a first sighting says nothing. */
  recorded: boolean;
  on: OwnerHandlers & { onShow: (owner: HookOwner) => void };
  onUnblockRules: (rules: HookExternalRule[], name: string) => void;
  onOpen: (owner: HookOwner) => void;
  onRead: (hooks: ModelHook[]) => void;
  /** Absent when no hook can be taken over. */
  onImport?: () => void;
  onClose: () => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const [tab, setTab] = useState<'who' | 'log'>('who');
  const list = writers(owners, blocked);
  const time = (value: string) =>
    formatDateTime(value, locale, { dateStyle: 'medium', timeStyle: 'short' });

  const row = (w: Writer) => {
    const fresh = w.hooks.filter((h) => h.fresh).length;
    const first = w.hooks
      .flatMap((h) => h.native?.firstSeen ?? [])
      .sort()
      .at(-1);
    return (
      <li key={w.id} className="hw-row">
        <div className="hw-who">
          <Mark owner={w.owner} />
          <span className="flex min-w-0 flex-1 flex-col gap-0.5">
            {w.owner && w.hooks.length && !w.owner.hidden ? (
              <button
                type="button"
                className="min-h-6 truncate text-left text-[13px] font-semibold hover:underline"
                onClick={() => onOpen(w.owner!)}
              >
                {w.name}
              </button>
            ) : (
              <b className="truncate text-[13px] font-semibold">{w.name}</b>
            )}
            <span className="text-xs text-ink-2">
              {[
                w.owner?.project && rootName(w.owner.project),
                t(plural('hooks.board.hookCount', w.hooks.length), { count: w.hooks.length }),
                fresh > 0 && t(plural('hooks.board.writers.new', fresh), { count: fresh }),
                recorded && first && t('hooks.board.writers.seen', { time: time(first) }),
                w.owner?.hidden && t('hooks.board.writers.notShown'),
              ]
                .filter(Boolean)
                .join(' · ')}
            </span>
          </span>
          <Stack hooks={w.hooks} accounts={accounts} />
        </div>
        {Boolean(w.rules?.length) && (
          <div className="flex flex-wrap items-center gap-3">
            {w.owner && w.hooks.length > 0 && !w.blocked && (
              <label className="flex items-center gap-2 text-xs text-ink-2">
                <Switch
                  checked={!w.owner.hidden}
                  disabled={on.busy}
                  aria-label={t(
                    w.owner.hidden ? 'hooks.board.writers.show' : 'hooks.board.writers.hide',
                    { name: w.name },
                  )}
                  onChange={(v) => (v ? on.onShow(w.owner!) : on.onHide(w.owner!))}
                />
                {t('hooks.board.writers.onPage')}
              </label>
            )}
            <span className="flex-1" />
            <SegmentedControl<'allow' | 'block'>
              size="sm"
              value={w.blocked ? 'block' : 'allow'}
              onChange={(v) => {
                // The picked side can be pressed again, which asks for nothing.
                if ((v === 'block') === Boolean(w.blocked)) return;
                if (v === 'block') {
                  if (w.owner) on.onBlock(w.owner);
                } else if (w.owner) on.onUnblock(w.owner);
                else onUnblockRules(w.blocked!, w.name);
              }}
              options={[
                { value: 'allow', label: t('hooks.board.writers.allow') },
                { value: 'block', label: t('hooks.board.writers.blocked') },
              ]}
            />
          </div>
        )}
      </li>
    );
  };

  const history = sightings(list);
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      maxWidth="3xl"
      ariaLabel={t('hooks.board.writers.title')}
    >
      <DialogHeader title={t('hooks.board.writers.title')} onClose={onClose} />
      <div className="db">
        <SegmentedControl<'who' | 'log'>
          value={tab}
          onChange={setTab}
          options={[
            { value: 'who', label: t('hooks.board.writers.programs') },
            { value: 'log', label: t('hooks.board.writers.history') },
          ]}
        />
        {tab === 'who' ? (
          list.length ? (
            <ul className="ss-list hw-list">{list.map(row)}</ul>
          ) : (
            <p className="text-[13px] text-ink-2">{t('hooks.board.writers.none')}</p>
          )
        ) : history.length && recorded ? (
          <>
            <p className="text-xs text-ink-3">{t('hooks.board.writers.historyNote')}</p>
            <ul className="ss-list hw-list">
              {history.map((s) => (
                <li key={`${s.writer.id}${s.time}`} className="hw-row">
                  <div className="hw-who">
                    <Mark owner={s.writer.owner} />
                    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                      <b className="truncate text-[13px] font-semibold">{s.writer.name}</b>
                      <span className="text-xs text-ink-2">
                        {time(s.time)} · {whenAll(t, s.hooks)}
                      </span>
                    </span>
                    <Stack hooks={s.hooks} accounts={accounts} />
                    <Button size="sm" variant="ghost" onClick={() => onRead(s.hooks)}>
                      {t('hooks.board.view')}
                    </Button>
                  </div>
                </li>
              ))}
            </ul>
          </>
        ) : (
          <p className="text-[13px] text-ink-2">{t('hooks.board.writers.noHistory')}</p>
        )}
      </div>
      {onImport && (
        <div className="df !justify-start">
          <Button variant="secondary" onClick={onImport}>
            <Target size={14} />
            {t('hooks.import')}
          </Button>
        </div>
      )}
    </DialogShell>
  );
}
