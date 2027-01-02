import { useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { Plus } from 'lucide-react';
import type { MemoryHandoff } from '../../api/memory';
import { useAppContext } from '../../context/AppContext';
import { isolatedPath, formatRelativeTime, useI18n, useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import Button from '../Button';
import CopyButton from '../CopyButton';
import Reveal from '../Reveal';
import RevealList from '../RevealList';
import Spinner from '../Spinner';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import ClosedHandoffs from './ClosedHandoffs';
import CopyForAgent from './CopyForAgent';
import HandoffDialog from './HandoffDialog';
import NewHandoffDialog from './NewHandoffDialog';
import type { HandoffDraft } from './NewHandoffDialog';
import { emptyHandoffForm, handoffSummary } from './handoffForm';
import { useMemoryHandoffs } from './useMemoryHandoffs';

/** Two projects can use the same name, so a name alone does not say which handoff it is. */
const handoffKey = ({ id, project = '' }: MemoryHandoff) => `${project}\n${id}`;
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
  /** Where the last deletion can be undone: one file's backups, or the list after several. */
  const [backups, setBackups] = useState('');
  const restoreLink = useRef<HTMLAnchorElement>(null);
  const newButton = useRef<HTMLButtonElement>(null);
  const focusNext = () => restoreLink.current ?? newButton.current;
  const timer = useRef(0);
  useEffect(() => () => clearTimeout(timer.current), []);

  const refresh = () => invalidate(queryClient, 'memoryHandoffsChanged');
  const tint = (handoff: string) => {
    clearTimeout(timer.current);
    setChanged(handoff);
    timer.current = window.setTimeout(() => setChanged(''), TINT_MS);
  };
  const handoffs = data?.handoffs ?? [];
  const invalid = data?.invalid ?? [];
  const closed = data?.completed ?? [];
  const all = [...handoffs, ...closed];
  const folders = [...new Set(all.map((handoff) => handoff.project ?? ''))].map(fileName);
  /** Two projects whose folders have one name are told apart by their paths. */
  const projectName = ({ project = '' }: MemoryHandoff) =>
    folders.filter((name) => name === fileName(project)).length > 1
      ? isolatedPath(shortenHome(project))
      : fileName(project);
  const place = (handoff: MemoryHandoff) =>
    isProjectMode ? '' : handoff.project ? projectName(handoff) : t('app.global');
  const current = all.find((handoff) => handoffKey(handoff) === opened);
  // It went away. Another one saved under its name later must not open by itself.
  if (opened && data && !current) setOpened('');
  // With nothing to list, the heading is all there is, on one line.
  const empty = !!data && !error && all.length + invalid.length === 0;
  return (
    <section
      id={id}
      className="flex min-w-0 scroll-mt-6 flex-col"
      aria-label={t('memory.handoff.title')}
    >
      {/* One tree for both, so the focus stays on the button when the last handoff goes. */}
      <div
        className={`flex flex-wrap items-center gap-2 ${empty ? 'ss-list px-4 py-2.5' : 'pt-1.5 pl-1'}`}
      >
        <h3 className="text-[15px] font-bold">{t('memory.handoff.title')}</h3>
        <span className={`text-[12.5px] text-ink-3 ${empty ? 'min-w-0 flex-[1_1_260px]' : ''}`}>
          {t(isProjectMode || empty ? 'memory.handoff.about' : 'memory.handoff.aboutGlobal')}
        </span>
        {empty ? (
          <span className="text-[12.5px] text-ink-2">{t('memory.handoff.empty')}</span>
        ) : (
          <span className="flex-1" />
        )}
        <Button
          ref={newButton}
          variant="secondary"
          size="sm"
          disabled={!data}
          onClick={() => {
            if (!draft) setDraft({ id: '', ...emptyHandoffForm });
            setCreating(true);
          }}
        >
          <Plus size={14} />
          {t('memory.handoff.new')}
        </Button>
      </div>
      {error ? (
        <div className="ss-note bad mt-3">{instructionsErrorMessage(error, t)}</div>
      ) : !data ? (
        <div className="mt-3 grid min-h-[56px] place-items-center">
          <Spinner size="sm" />
        </div>
      ) : (
        // The space around the list is for its shadow, which the fold would cut off.
        <Reveal open={!empty} still className="-mx-1.5">
          <div className="px-1.5 pt-3 pb-1.5">
            <div className="ss-list">
              <Reveal open={handoffs.length + invalid.length === 0} still>
                <p className="p-4 text-[13px] text-ink-2">{t('memory.handoff.empty')}</p>
              </Reveal>
              <RevealList items={handoffs} keyOf={handoffKey}>
                {(handoff) => {
                  const { goal, next } = handoffSummary(handoff.content);
                  const key = handoffKey(handoff);
                  const second = next && next !== goal ? t('memory.handoff.nextIs', { next }) : '';
                  return (
                    <div
                      className={`ss-r link !min-h-[56px] flex-wrap ${changed === key ? 'ss-chg' : ''}`}
                    >
                      {/* Its ::after covers the row, so a press anywhere else on the row opens it too. */}
                      <button
                        type="button"
                        className="flex min-w-0 flex-[1_1_260px] flex-col gap-0.5 text-start after:absolute after:inset-0"
                        title={handoff.id}
                        onClick={() => setOpened(key)}
                      >
                        <bdi className="max-w-full self-start truncate text-[14px] font-semibold">
                          {goal || handoff.id}
                        </bdi>
                        <span className="max-w-full truncate text-[12.5px] text-ink-3">
                          {!isProjectMode && (
                            <span className="text-ink-2" title={handoff.project}>
                              {place(handoff)}
                              {' · '}
                            </span>
                          )}
                          {second || formatRelativeTime(handoff.updated_at, locale)}
                        </span>
                      </button>
                      {handoff.project_missing ? (
                        <span className="ss-st warn" title={handoff.project}>
                          {t('memory.handoff.projectGone')}
                        </span>
                      ) : (
                        <span
                          className={`ss-st min-w-0 max-w-[200px] ${handoff.owner ? 'ok' : 'off'}`}
                          title={handoff.owner}
                        >
                          <span className="truncate">
                            {handoff.owner
                              ? t('memory.handoff.takenBy', { owner: handoff.owner })
                              : t('memory.handoff.waiting')}
                          </span>
                        </span>
                      )}
                      {!handoff.owner && !handoff.project_missing && (
                        <CopyForAgent handoff={handoff} className="relative z-10" />
                      )}
                    </div>
                  );
                }}
              </RevealList>
              <RevealList items={invalid} keyOf={(file) => file.path}>
                {(file) => (
                  <div className="ss-r !min-h-[56px]">
                    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                      <span dir="ltr" className="nm m truncate rtl:text-right">
                        {fileName(file.path)}
                      </span>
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
                )}
              </RevealList>
              <Reveal open={closed.length > 0} still className="ss-rv">
                <ClosedHandoffs
                  handoffs={closed}
                  keyOf={handoffKey}
                  place={place}
                  onOpen={(handoff) => setOpened(handoffKey(handoff))}
                  onDeleted={(paths) => setBackups(paths.length === 1 ? paths[0] : 'all')}
                  onRefresh={refresh}
                  focusNext={focusNext}
                />
              </Reveal>
            </div>
          </div>
        </Reveal>
      )}
      {backups && (
        <Link
          ref={restoreLink}
          className="ss-more mt-3 self-start"
          to={`/backup?tab=files${backups === 'all' ? '' : `&path=${encodeURIComponent(backups)}`}`}
        >
          {t('memory.handoff.restore')}
        </Link>
      )}
      {current && (
        <HandoffDialog
          key={opened}
          handoff={current}
          onClose={() => setOpened('')}
          onDeleted={() => setBackups(current.path)}
          onRefresh={refresh}
          focusNext={focusNext}
        />
      )}
      {creating && draft && (
        <NewHandoffDialog
          draft={draft}
          onDraft={setDraft}
          onClose={() => setCreating(false)}
          onSaved={async (handoff) => {
            await refresh();
            setCreating(false);
            setDraft(null);
            tint(handoffKey(handoff));
          }}
        />
      )}
    </section>
  );
}
