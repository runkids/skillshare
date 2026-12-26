import { useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { useQuery } from '@tanstack/react-query';
import { CircleCheck, RefreshCw, Sparkles, TriangleAlert } from 'lucide-react';
import { api } from '../../api/client';
import type { MemoryFinding, MemoryNotesResponse } from '../../api/memory';
import { plural, useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import EmptyState from '../EmptyState';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import MemoryTools from './MemoryTools';
import { findingKey, groupFindings, mergeFindings } from './memoryView';
import { useReturnFocus } from './useReturnFocus';

const NONE: MemoryFinding[] = [];

/** How many things in the notes need a look, opening the list of them. */
export default function MemoryChecks({
  data: memory,
  onOpen,
  onEdit,
  onLinkIndex,
}: {
  data: MemoryNotesResponse;
  onOpen: (path: string) => void;
  onEdit: (path: string) => Promise<void>;
  /** Resolves once the notes are read again, so the next link uses the new INDEX.md. */
  onLinkIndex: (path: string) => Promise<void>;
}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  useReturnFocus(open);
  const [busy, setBusy] = useState(false);
  const again = useRef<HTMLButtonElement>(null);
  const {
    data: findings = NONE,
    error,
    isFetching,
    refetch,
  } = useQuery({
    queryKey: queryKeys.memory.doctor,
    queryFn: async ({ signal }) => (await api.checkMemory(signal)).findings,
    staleTime: staleTimes.extras,
  });
  // The rows since the dialog opened. A fixed one stays among them, closed.
  const [seen, setSeen] = useState(findings);
  const [rows, setRows] = useState(findings);
  if (findings !== seen) {
    setSeen(findings);
    setRows(open ? mergeFindings(rows, findings) : findings);
  }
  const live = new Set(findings.map(findingKey));

  const run = async (change: () => Promise<void>) => {
    setBusy(true);
    try {
      await change();
    } finally {
      setBusy(false);
    }
  };
  const link = async (path: string) => {
    await run(() => onLinkIndex(path));
    // The row's button closes with the row.
    again.current?.focus();
  };
  return (
    <>
      {(findings.length > 0 || error) && (
        <button
          type="button"
          className="ss-more inline-flex items-center gap-1.5"
          onClick={() => {
            setRows(findings);
            setOpen(true);
          }}
        >
          <TriangleAlert size={13} className="shrink-0 text-warn" />
          {error
            ? t('memory.check.failed')
            : t(plural('memory.check.count', findings.length), { count: findings.length })}
        </button>
      )}
      <DialogShell
        open={open}
        onClose={() => setOpen(false)}
        preventClose={busy}
        maxWidth="2xl"
        padding="none"
        ariaLabel={t('memory.check.title')}
      >
        <DialogHeader
          title={t('memory.check.title')}
          onClose={() => setOpen(false)}
          closeDisabled={busy}
        />
        <div className="db !gap-4">
          <p className="text-[13px] text-ink-2">{t('memory.check.hint')}</p>
          {error ? (
            <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
          ) : findings.length === 0 ? (
            <EmptyState icon={CircleCheck} title={t('memory.check.clear')} />
          ) : (
            <div className="ss-list !shadow-none">
              {groupFindings(rows).map((group, g) => {
                const count = group.findings.filter((f) => live.has(findingKey(f))).length;
                return (
                  <Closing key={group.code} shut={count === 0}>
                    <div className={`ss-gh ${g > 0 ? '![border-top:var(--sep)]' : ''}`}>
                      <span className={`ss-st ${group.tone}`}>
                        {t(`memory.check.group.${group.code}`, undefined, group.code)}
                      </span>
                      <span className="ss-cnt">{count}</span>
                    </div>
                    {group.findings.map((f) => (
                      <Closing key={findingKey(f)} shut={!live.has(findingKey(f))}>
                        <Finding
                          finding={f}
                          busy={busy}
                          there={memory.notes.some((note) => note.path === f.path)}
                          onLink={() => void link(f.path)}
                          onEdit={() => void onEdit(f.path)}
                          onOpen={() => {
                            setOpen(false);
                            onOpen(f.path);
                          }}
                        />
                      </Closing>
                    ))}
                  </Closing>
                );
              })}
            </div>
          )}
        </div>
        <div className="df flex-wrap">
          <MemoryTools root={memory.root} disabled={!memory.initialized} start="dream">
            <Sparkles size={14} />
            {t('memory.check.organize')}
          </MemoryTools>
          <span className="flex-1" />
          <Button
            ref={again}
            variant="secondary"
            size="sm"
            loading={isFetching}
            onClick={() => void refetch()}
          >
            <RefreshCw size={14} />
            {t('memory.check.again')}
          </Button>
        </div>
      </DialogShell>
    </>
  );
}

/** Closes over a row once it is dealt with. Unlike Reveal, rows do not grow in when the list opens. */
function Closing({ shut, children }: { shut: boolean; children: ReactNode }) {
  return (
    <div className={`ss-collapse ${shut ? 'grow shut' : ''}`} inert={shut}>
      <div>{children}</div>
    </div>
  );
}

function Finding({
  finding: f,
  busy,
  there,
  onLink,
  onEdit,
  onOpen,
}: {
  finding: MemoryFinding;
  busy: boolean;
  /** The file exists: INDEX.md is also reported when it is missing. */
  there: boolean;
  onLink: () => void;
  onEdit: () => void;
  onOpen: () => void;
}) {
  const t = useT();
  const text = () => {
    switch (f.code) {
      case 'broken_link':
        return t('memory.check.text.broken_link', { target: f.target ?? '' });
      case 'replacement':
        return t(`memory.check.reason.${f.reason}`, undefined, f.detail);
      case 'unindexed':
        return t('memory.check.text.unindexed');
      case 'duplicate':
        return t('memory.check.text.duplicate');
      case 'large_index':
        return t('memory.check.text.large_index', { chars: f.chars ?? 0, limit: f.limit ?? 0 });
      case 'index_error':
        return t('memory.check.text.index_error');
      case 'unreadable':
        return t('memory.check.text.unreadable');
      default:
        return f.detail;
    }
  };
  const [label, onClick] =
    f.code === 'unindexed'
      ? [t('memory.addToIndex'), onLink]
      : f.code === 'broken_link' || f.code === 'large_index'
        ? [t('instructions.edit'), onEdit]
        : [t('memory.check.open'), onOpen];
  return (
    <div className="ss-r [border-top:var(--sep)]">
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span className="nm m [overflow-wrap:anywhere]">
          {f.locations?.map((at) => `${at.path}:${at.start}`).join(', ') ?? f.paths.join(', ')}
        </span>
        <span
          className="text-[12.5px] text-ink-2 [overflow-wrap:anywhere]"
          title={f.code === 'index_error' || f.code === 'unreadable' ? f.detail : undefined}
        >
          {text()}
        </span>
      </span>
      {there && (
        <Button
          variant="ghost"
          size="sm"
          className="shrink-0"
          disabled={busy}
          aria-label={`${label}: ${[f.path, f.target].filter(Boolean).join(', ')}`}
          onClick={onClick}
        >
          {label}
        </Button>
      )}
    </div>
  );
}
