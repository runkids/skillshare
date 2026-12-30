import { useRef, useState } from 'react';
import { useBeforeUnload, useBlocker } from 'react-router-dom';
import { ApiError, api } from '../../api/client';
import type { MemoryNote } from '../../api/memory';
import { useT } from '../../i18n';
import Button from '../Button';
import { hasReviewSchedule } from './noteFixes';
import { Select } from '../Select';
import CodeEditor from '../CodeEditor';
import CodeView from '../CodeView';
import ConfirmDialog from '../ConfirmDialog';
import CopyButton from '../CopyButton';
import { useToast } from '../Toast';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { useSaveShortcut } from '../instructions/useSaveShortcut';

/** Edits a whole note where it is read. An unsaved draft is never dropped without a question. */
export default function NoteEditor({
  note,
  hint,
  onSaved,
  onClose,
}: {
  note: MemoryNote;
  /** Something about the note still to deal with. */
  hint?: string;
  onSaved: (note: MemoryNote) => void;
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  // What the draft started from. After a conflict its version is the newer one's.
  const [base, setBase] = useState(note);
  const [start] = useState(note.content ?? '');
  const [draft, setDraft] = useState(start);
  const [latest, setLatest] = useState<string | null>(null);
  /** The note went away meanwhile, so the next save makes it again. */
  const [gone, setGone] = useState(false);
  const [saving, setSaving] = useState(false);
  const [discarding, setDiscarding] = useState(false);
  const [overwriting, setOverwriting] = useState(false);
  const dirty = draft !== start;
  // Set once the note is saved: it may be left now, though this render still has the old text.
  const leaving = useRef(false);

  const save = async () => {
    if (saving || !dirty) return;
    setSaving(true);
    try {
      const saved = await api.writeMemoryNote(note.path, draft, base.version);
      leaving.current = true;
      toast(t('memory.saved'), 'success');
      onSaved({ ...saved, content: draft });
      onClose();
    } catch (err) {
      setSaving(false);
      if (err instanceof ApiError && err.code === 'memory_conflict') {
        try {
          const newer = await api.readMemoryNote(note.path);
          setBase(newer);
          setLatest(newer.content ?? '');
          setGone(false);
          toast(t('memory.conflict'), 'error');
        } catch (reloadError) {
          if (reloadError instanceof ApiError && reloadError.code === 'memory_not_found') {
            setBase({ ...note, version: '' });
            setLatest(null);
            setGone(true);
          } else {
            toast(t('memory.conflict'), 'error');
            toast(instructionsErrorMessage(reloadError, t), 'error');
          }
        }
      } else {
        toast(instructionsErrorMessage(err, t), 'error');
      }
    }
  };
  const requestSave = () => (latest !== null ? setOverwriting(true) : void save());
  useSaveShortcut(requestSave);
  // Another note, another tab and a reload all ask first.
  const blocker = useBlocker(
    ({ currentLocation, nextLocation }) =>
      dirty &&
      !leaving.current &&
      (currentLocation.pathname !== nextLocation.pathname ||
        currentLocation.search !== nextLocation.search),
  );
  useBeforeUnload((e) => {
    if (dirty) {
      e.preventDefault();
      e.returnValue = '';
    }
  });
  const blocked = blocker.state === 'blocked';
  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-3 @min-[700px]:overflow-y-auto">
      <div className="ss-code flex h-[min(560px,70dvh)] @min-[700px]:h-auto @min-[700px]:min-h-[220px] @min-[700px]:flex-1 min-w-0 flex-col !overflow-hidden !p-0 !whitespace-normal">
        <CodeEditor
          value={draft}
          onChange={setDraft}
          ariaLabel={note.title || note.path}
          disabled={saving}
          wrap
          fill
          className="min-h-0 flex-1 !rounded-none !border-0"
        />
      </div>
      {gone && (
        <div role="status" className="ss-note warn">
          {t('memory.noteGone')}
        </div>
      )}
      {latest !== null && (
        <div className="flex min-w-0 flex-col gap-2">
          <div className="ss-note warn">
            <span className="flex-1">{t('memory.compareHint')}</span>
            <CopyButton
              value={draft}
              title={t('memory.copyDraft')}
              label={t('memory.copyDraft')}
              copiedLabel={t('memory.copied')}
              errorMessage={t('memory.copyFailed')}
              unstyled
              className="ss-btn sm shrink-0"
            />
          </div>
          <h3 className="text-[13px] font-semibold">{t('memory.latestSaved')}</h3>
          <CodeView content={latest} lang="md" className="max-h-[35vh]" />
        </div>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <span className="min-w-[140px] flex-1 text-[12.5px] text-ink-3">
          {hint || t('instructions.editor.saveHint')}
        </span>
        {!note.archived && !note.superseded_by && !hasReviewSchedule(draft) && (
          <Select
            size="sm"
            ariaLabel={t('memory.review.schedule')}
            placeholder={t('memory.review.schedule')}
            disabled={saving}
            options={[30, 60, 90, 180].map((count) => ({
              value: String(count),
              label: t('memory.recap.days', { count }),
            }))}
            onChange={(days) => {
              const today = new Date().toLocaleDateString('sv-SE');
              const eol = draft.includes('\r\n') ? '\r\n' : '\n';
              const pair = `> Verified: ${today}${eol}> Review after: ${days}d`;
              setDraft(`${draft}${eol}${eol}${pair}${eol}`);
            }}
          />
        )}
        <Button
          variant="ghost"
          size="sm"
          disabled={saving}
          onClick={() => (dirty ? setDiscarding(true) : onClose())}
        >
          {t('common.cancel')}
        </Button>
        <Button
          variant="primary"
          size="sm"
          loading={saving}
          disabled={!dirty}
          onClick={requestSave}
        >
          {t(latest !== null ? 'memory.saveDraft' : 'common.save')}
        </Button>
      </div>
      <ConfirmDialog
        open={overwriting}
        title={t('memory.saveDraft')}
        message={t('memory.overwriteMessage')}
        confirmText={t('common.save')}
        variant="danger"
        loading={saving}
        onCancel={() => setOverwriting(false)}
        onConfirm={() => {
          setOverwriting(false);
          void save();
        }}
      />
      <ConfirmDialog
        open={discarding || blocked}
        title={t('config.discard.title')}
        message={t('config.discard.message')}
        confirmText={t('config.discard.confirmText')}
        variant="danger"
        onCancel={() => {
          setDiscarding(false);
          if (blocked) blocker.reset();
        }}
        onConfirm={() => {
          if (blocked) {
            blocker.proceed();
            return;
          }
          leaving.current = true;
          onClose();
        }}
      />
    </div>
  );
}
