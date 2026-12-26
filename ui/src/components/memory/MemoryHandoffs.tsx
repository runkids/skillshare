import { useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { ChevronRight, Plus } from 'lucide-react';
import { useAppContext } from '../../context/AppContext';
import { formatDateTime, formatRelativeTime, useI18n, useT } from '../../i18n';
import { fileName } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import Button from '../Button';
import CopyButton from '../CopyButton';
import Spinner from '../Spinner';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import HandoffDialog from './HandoffDialog';
import HandoffStatus from './HandoffStatus';
import NewHandoffDialog from './NewHandoffDialog';
import type { HandoffDraft } from './NewHandoffDialog';
import { handoffGoal } from './memoryView';
import { useMemoryHandoffs } from './useMemoryHandoffs';

// How long a row stays tinted after its handoff changed, as in the filter preview.
const TINT_MS = 700;

/** Unfinished work left for another agent. Kept in this computer's state, beside the notes on the page only. */
export default function MemoryHandoffs({
  id,
  draft,
  setDraft,
}: {
  id: string;
  /** A new handoff being written. The page keeps it: a search takes this section away. */
  draft: HandoffDraft | null;
  setDraft: (draft: HandoffDraft | null) => void;
}) {
  const t = useT();
  const { locale } = useI18n();
  const { isProjectMode } = useAppContext();
  const queryClient = useQueryClient();
  const { data, error } = useMemoryHandoffs();
  const [opened, setOpened] = useState('');
  const [creating, setCreating] = useState(false);
  const [changed, setChanged] = useState('');
  const timer = useRef(0);
  useEffect(() => () => clearTimeout(timer.current), []);
  if (!isProjectMode) return null;

  const refresh = () => invalidate(queryClient, 'memoryHandoffsChanged');
  const tint = (handoff: string) => {
    clearTimeout(timer.current);
    setChanged(handoff);
    timer.current = window.setTimeout(() => setChanged(''), TINT_MS);
  };
  const handoffs = data?.handoffs ?? [];
  const invalid = data?.invalid ?? [];
  const current = handoffs.find((handoff) => handoff.id === opened);
  return (
    <section
      id={id}
      className="flex min-w-0 scroll-mt-6 flex-col gap-3"
      aria-label={t('memory.handoff.title')}
    >
      <div className="flex flex-wrap items-center gap-2 pt-1.5 pl-1">
        <h3 className="text-[15px] font-bold">{t('memory.handoff.title')}</h3>
        <span className="text-[12.5px] text-ink-3">{t('memory.handoff.local')}</span>
        <span className="flex-1" />
        <Button
          variant="secondary"
          size="sm"
          disabled={!data}
          onClick={() => {
            if (!draft) setDraft({ id: '', content: data?.template ?? '' });
            setCreating(true);
          }}
        >
          <Plus size={14} />
          {t('memory.handoff.new')}
        </Button>
      </div>
      {error ? (
        <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
      ) : !data ? (
        <div className="grid min-h-[56px] place-items-center">
          <Spinner size="sm" />
        </div>
      ) : (
        <div className="ss-list">
          {handoffs.length + invalid.length === 0 && (
            <p className="p-4 text-[13px] text-ink-2">{t('memory.handoff.empty')}</p>
          )}
          {handoffs.map((handoff) => (
            <button
              key={handoff.id}
              type="button"
              className={`ss-r link ss-fr !min-h-[56px] w-full text-start ${changed === handoff.id ? 'ss-chg' : ''}`}
              onClick={() => setOpened(handoff.id)}
            >
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="nm m truncate">{handoff.id}</span>
                <span className="truncate text-[12.5px] text-ink-2">
                  <bdi>{handoffGoal(handoff.content)}</bdi>
                </span>
              </span>
              <time
                dateTime={handoff.updated_at}
                title={formatDateTime(handoff.updated_at, locale)}
                className="hidden shrink-0 text-[12.5px] text-ink-3 sm:inline"
              >
                {formatRelativeTime(handoff.updated_at, locale)}
              </time>
              <span className="flex w-[120px] shrink-0">
                <HandoffStatus handoff={handoff} />
              </span>
              <ChevronRight size={14} className="shrink-0 text-ink-3" />
            </button>
          ))}
          {invalid.map((file) => (
            <div key={file.path} className="ss-r !min-h-[56px]">
              <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                <span className="nm m truncate">{fileName(file.path)}</span>
                <span className="text-[12.5px] text-ink-2" title={file.error}>
                  {t('memory.handoff.invalid')}
                </span>
              </span>
              <CopyButton
                value={file.path}
                title={`${t('common.copyPath')}: ${fileName(file.path)}`}
                label={t('common.copyPath')}
                copiedLabel={t('memory.copied')}
                errorMessage={t('memory.copyFailed')}
                unstyled
                className="ss-btn ghost sm shrink-0"
              />
            </div>
          ))}
        </div>
      )}
      {current && (
        <HandoffDialog
          key={current.id}
          handoff={current}
          onClose={() => setOpened('')}
          onRefresh={refresh}
          onClaimed={() => tint(current.id)}
        />
      )}
      {creating && draft && (
        <NewHandoffDialog
          draft={draft}
          template={data?.template ?? ''}
          onDraft={setDraft}
          onClose={() => setCreating(false)}
          onSaved={async (handoff) => {
            await refresh();
            setCreating(false);
            setDraft(null);
            tint(handoff.id);
          }}
        />
      )}
    </section>
  );
}
