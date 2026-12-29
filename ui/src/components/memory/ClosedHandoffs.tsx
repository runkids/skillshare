import { useState } from 'react';
import { ChevronRight } from 'lucide-react';
import { api } from '../../api/client';
import type { MemoryHandoff } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { formatRelativeTime, plural, useI18n, useT } from '../../i18n';
import Button from '../Button';
import ConfirmDialog from '../ConfirmDialog';
import Reveal from '../Reveal';
import { useToast } from '../Toast';
import { handoffSummary } from './handoffForm';
import { handoffErrorMessage } from './memoryView';

const titleOf = (handoff: MemoryHandoff) => handoffSummary(handoff.content).goal || handoff.id;

/** The closed handoffs, folded at the end of the list. Opening one shows it and offers to delete it;
 *  all of them can go at once, since they pile up. */
export default function ClosedHandoffs({
  handoffs,
  keyOf,
  place,
  onOpen,
  onDeleted,
  onRefresh,
  focusNext,
}: {
  handoffs: MemoryHandoff[];
  keyOf: (handoff: MemoryHandoff) => string;
  /** The project it belongs to, or nothing where every one belongs to the same. */
  place: (handoff: MemoryHandoff) => string;
  onOpen: (handoff: MemoryHandoff) => void;
  /** The files that went. */
  onDeleted: (paths: string[]) => void;
  onRefresh: () => Promise<unknown>;
  /** Where the focus goes when this list is gone. */
  focusNext: () => HTMLElement | null;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const { isProjectMode } = useAppContext();
  const [open, setOpen] = useState(false);
  /** The ones the dialog lists. Another one closed meanwhile was not in the question. */
  const [asked, setAsked] = useState<MemoryHandoff[]>([]);
  const [busy, setBusy] = useState(false);
  const newestFirst = [...handoffs].sort(
    (a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at),
  );

  const removeAll = async () => {
    if (busy) return;
    setBusy(true);
    const gone: string[] = [];
    let failed: unknown;
    for (const { id, version, project, path } of asked) {
      try {
        await api.deleteMemoryHandoff(id, version, isProjectMode ? undefined : project);
        gone.push(path);
      } catch (err) {
        failed = err;
      }
    }
    if (gone.length > 0) onDeleted(gone);
    await onRefresh();
    setBusy(false);
    setAsked([]);
    const left = asked.length - gone.length;
    if (left > 0) {
      const error = handoffErrorMessage(failed, t);
      toast(t(plural('memory.handoff.deleteFailed', left), { count: left, error }), 'error');
    } else {
      toast(t(plural('memory.handoff.deletedAll', gone.length), { count: gone.length }), 'success');
    }
  };
  return (
    <>
      <div className="ss-r link !min-h-[44px]">
        <button
          type="button"
          className="flex min-w-0 flex-1 items-center gap-1.5 text-start text-[13px] text-ink-2 after:absolute after:inset-0"
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          <ChevronRight
            size={14}
            aria-hidden
            className={`shrink-0 text-ink-3 transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : 'rtl:rotate-180'}`}
          />
          {t('memory.handoff.closed')}
          <span className="text-[12px] text-ink-3">{handoffs.length}</span>
        </button>
        {open && (
          <Button
            variant="ghost"
            size="sm"
            className="relative z-10"
            onClick={() => setAsked(newestFirst)}
          >
            {t('memory.handoff.deleteAll')}
          </Button>
        )}
      </div>
      <Reveal open={open}>
        <div className="max-h-[320px] overflow-y-auto [border-top:var(--sep)]">
          {newestFirst.map((handoff) => (
            <div key={keyOf(handoff)} className="ss-r link !min-h-[48px]">
              <button
                type="button"
                className="flex min-w-0 flex-1 flex-col gap-0.5 ps-5 text-start after:absolute after:inset-0"
                title={handoff.id}
                onClick={() => onOpen(handoff)}
              >
                <bdi className="max-w-full self-start truncate text-[13.5px] text-ink-2">
                  {titleOf(handoff)}
                </bdi>
                <span className="max-w-full truncate text-[12px] text-ink-3">
                  {[place(handoff), formatRelativeTime(handoff.updated_at, locale)]
                    .filter(Boolean)
                    .join(' · ')}
                </span>
              </button>
            </div>
          ))}
        </div>
      </Reveal>
      <ConfirmDialog
        open={asked.length > 0}
        focusNext={focusNext}
        title={t(plural('memory.handoff.deleteAllTitle', asked.length), { count: asked.length })}
        message={
          <div className="flex flex-col gap-3">
            <p className="leading-relaxed">{t('memory.handoff.deleteAllHint')}</p>
            <ul className="ss-list max-h-[240px] !overflow-y-auto">
              {asked.map((handoff) => (
                <li key={keyOf(handoff)} className="ss-r !min-h-[40px] gap-3">
                  <bdi className="min-w-0 flex-1 truncate text-[13px] text-ink">
                    {titleOf(handoff)}
                  </bdi>
                  <span className="max-w-[40%] shrink-0 truncate text-[12px] text-ink-3">
                    {place(handoff)}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        }
        confirmText={t(plural('memory.handoff.deleteCount', asked.length), { count: asked.length })}
        variant="danger"
        loading={busy}
        onCancel={() => setAsked([])}
        onConfirm={() => void removeAll()}
      />
    </>
  );
}
