import type { MemoryFinding, MemoryNote } from '../../api/memory';
import { plural, useT } from '../../i18n';
import Button from '../Button';
import FileChange from '../FileChange';
import OptionList from '../OptionList';
import ProblemDialog from '../ProblemDialog';
import Spinner from '../Spinner';
import { useToast } from '../Toast';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { findingText } from './findingText';
import { useNoteFix } from './useNoteFix';
import { useReturnFocus } from './useReturnFocus';

/** Says what is wrong with a note and why it matters, and fixes it only after a yes. */
export default function NoteFixDialog({
  finding,
  notes,
  onEdit,
  onClose,
}: {
  finding: MemoryFinding;
  notes: MemoryNote[];
  onEdit: (path: string) => void;
  onClose: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  useReturnFocus(true);
  const { fixes, fix, pick, loading, ready, error, busy, apply } = useNoteFix(finding, notes);
  const text = findingText(finding, notes, t);
  const changes = fix?.changes ?? [];
  const save = async () => {
    if (!(await apply())) return;
    toast(t('memory.fix.done'), 'success');
    onClose();
  };
  return (
    <ProblemDialog
      title={text.title}
      problem={text.problem}
      reason={text.reason}
      confirmText={fix && text.action(fix)}
      onConfirm={() => void save()}
      onClose={onClose}
      busy={busy}
      disabled={!ready}
      extra={
        <Button
          variant="ghost"
          disabled={busy}
          onClick={() => {
            onClose();
            onEdit(changes[0]?.path ?? finding.path);
          }}
        >
          {t('problem.selfEdit')}
        </Button>
      }
    >
      {error ? (
        <div className="ss-note bad">{instructionsErrorMessage(error, t)}</div>
      ) : loading ? (
        <Spinner className="self-center" />
      ) : (
        <>
          {fixes.length > 1 && fix && (
            <OptionList
              label={t('problem.how')}
              value={fix.id}
              onChange={pick}
              disabled={busy}
              options={fixes.map((item) => ({ value: item.id, ...text.option(item) }))}
            />
          )}
          {changes.length > 0 && (
            <div className="flex flex-col gap-2">
              <h3 className="text-[13px] font-semibold">
                {t(plural('problem.changes', changes.length), { count: changes.length })}
              </h3>
              {changes.map((change) => (
                <FileChange key={change.path} {...change} />
              ))}
            </div>
          )}
        </>
      )}
    </ProblemDialog>
  );
}
