import { useState } from 'react';
import { Columns2, Power } from 'lucide-react';
import type { DuplicateCopy, DuplicateSet } from '../../api/client';
import { formatDateTime, plural, useI18n, useT } from '../../i18n';
import {
  copiesToDisable,
  keptCopy,
  pickedCopy,
  repoLabel,
  setKey,
  skillLabel,
  type KeepRule,
} from '../../lib/duplicates';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import DuplicateCompareDialog from './DuplicateCompareDialog';

interface Props {
  sets: DuplicateSet[];
  busy: boolean;
  /** Disables the copies not kept: flat names. */
  onDisable: (names: string[]) => void;
  onClose: () => void;
}

/** Picks one copy of each skill installed more than once; the rest are disabled (#1201). */
export default function DuplicatesDialog({ sets, busy, onDisable, onClose }: Props) {
  const t = useT();
  const { locale } = useI18n();
  const [rule, setRule] = useState<KeepRule>('folder');
  // Copies picked one by one; a set nobody picked follows the rule.
  const [picked, setPicked] = useState<Record<string, string>>({});
  const [comparing, setComparing] = useState<DuplicateSet | null>(null);
  const keep = (s: DuplicateSet) => pickedCopy(s, picked) ?? keptCopy(s, rule).relPath;
  const kept = Object.fromEntries(sets.map((s) => [setKey(s), keep(s)]));
  const disable = copiesToDisable(sets, kept);
  const title = t('duplicates.dialog.title');

  const where = (c: DuplicateCopy) =>
    [
      c.folder ? t('duplicates.copy.inFolder') : t('duplicates.copy.topLevel'),
      c.branch,
      c.installedAt &&
        t('duplicates.copy.installed', {
          date: formatDateTime(c.installedAt, locale, { dateStyle: 'medium' }),
        }),
    ]
      .filter(Boolean)
      .join(' · ');

  return (
    <>
      <DialogShell
        open={!comparing}
        onClose={onClose}
        padding="none"
        maxWidth="2xl"
        ariaLabel={title}
        preventClose={busy}
      >
        <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
        <div className="db">
          <p className="text-[13px] text-ink-2">
            {t(plural('duplicates.dialog.intro', sets.length), { count: sets.length })}
          </p>
          <div className="flex flex-wrap items-center gap-3">
            <span id="dup-rule" className="text-[13px] font-semibold">
              {t('duplicates.dialog.rule')}
            </span>
            <SegmentedControl
              labelledBy="dup-rule"
              value={rule}
              onChange={(v) => {
                setRule(v);
                setPicked({});
              }}
              options={[
                { value: 'folder', label: t('duplicates.rule.folder') },
                { value: 'top', label: t('duplicates.rule.top') },
                { value: 'newest', label: t('duplicates.rule.newest') },
              ]}
            />
          </div>
          <div className="ss-list !shadow-none">
            {sets.map((s) => {
              const name = skillLabel(s);
              return (
                <div key={setKey(s)} role="radiogroup" aria-label={name}>
                  <div className="ss-gh">
                    <b className="font-mono">{name}</b>
                    <span className="min-w-0 truncate font-mono text-xs text-ink-3">
                      {repoLabel(s.repo)} · {s.subdir}
                    </span>
                    {s.differ && (
                      <span className="ss-tag warn shrink-0">{t('duplicates.differ')}</span>
                    )}
                    <span className="flex-1" />
                    <Button variant="ghost" size="sm" onClick={() => setComparing(s)}>
                      <Columns2 size={14} />
                      {t('duplicates.compareButton')}
                    </Button>
                  </div>
                  {s.copies.map((c) => {
                    const on = keep(s) === c.relPath;
                    return (
                      <button
                        key={c.relPath}
                        type="button"
                        role="radio"
                        aria-checked={on}
                        disabled={busy}
                        // No fill on the kept row: the set headers above are grey, and
                        // dimming the copies to disable keeps the two states apart.
                        className="ss-choice"
                        onClick={() => setPicked((p) => ({ ...p, [setKey(s)]: c.relPath }))}
                      >
                        <span className={`ss-chk rad ${on ? 'on' : ''}`} />
                        <span className="flex min-w-0 flex-1 flex-col gap-[3px]">
                          <span className="flex items-center gap-2">
                            <span
                              dir="ltr"
                              className={`truncate font-mono text-[13px] font-semibold ${on ? '' : 'text-ink-3 line-through'}`}
                            >
                              {c.relPath}
                            </span>
                            <span className={`ss-tag shrink-0 ${on ? 'ok' : ''}`}>
                              {t(on ? 'duplicates.keep' : 'duplicates.off')}
                            </span>
                          </span>
                          <span className={`text-[13px] ${on ? 'text-ink-2' : 'text-ink-3'}`}>
                            {where(c)}
                          </span>
                        </span>
                      </button>
                    );
                  })}
                </div>
              );
            })}
          </div>
        </div>
        <div className="df">
          <span className="flex-1" />
          <Button variant="ghost" onClick={onClose} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button variant="primary" loading={busy} onClick={() => onDisable(disable)}>
            <Power size={15} />
            {t(plural('duplicates.dialog.disable', disable.length), { count: disable.length })}
          </Button>
        </div>
      </DialogShell>
      {comparing && (
        <DuplicateCompareDialog
          set={comparing}
          keep={keep(comparing)}
          onKeep={(relPath) => {
            setPicked((p) => ({ ...p, [setKey(comparing)]: relPath }));
            setComparing(null);
          }}
          onBack={() => setComparing(null)}
        />
      )}
    </>
  );
}
