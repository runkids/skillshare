import { useState } from 'react';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import type { MemoryUpdateMode } from '../../api/memory';
import { plural, useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import AgentStack from '../AgentStack';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import CopyButton from '../CopyButton';
import { FilePane } from '../FileChange';
import OptionList from '../OptionList';
import Spinner from '../Spinner';
import SplitDialog from '../SplitDialog';
import { instructionsErrorMessage, targetNames } from '../instructions/instructionsView';
import { canChange, guidanceChange, guidanceFiles, guidanceRequest } from './guidanceFiles';
import type { GuidanceChange, GuidanceFile } from './guidanceFiles';
import { useReturnFocus } from './useReturnFocus';

const WAYS: MemoryUpdateMode[] = ['passive', 'active'];
// Past this many files, picking them one by one gets long.
const MANY = 6;

/** Writes the reading guidance into instruction files, switches how it saves, or takes it out. */
export default function ConnectDialog({
  fresh = false,
  preselect = [],
  onClose,
}: {
  /** The memory folder does not exist yet: it is made first, and no target has to be picked. */
  fresh?: boolean;
  /** Targets whose files start picked. */
  preselect?: string[];
  onClose: () => void;
}) {
  const t = useT();
  const client = useQueryClient();
  useReturnFocus(true);
  // Other tabs and the CLI change these files, so a cached copy is never trusted.
  const guidance = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    staleTime: 0,
  });
  const files = guidanceFiles(guidance.data?.targets ?? []).filter(canChange);
  const [picks, setPicks] = useState<Record<string, boolean>>({});
  const [removing, setRemoving] = useState<string[]>([]);
  const [chosenWay, setWay] = useState<MemoryUpdateMode | null>(null);
  const [focus, setFocus] = useState('');
  const [showFiles, setShowFiles] = useState(!fresh);
  const [created, setCreated] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const picked = (file: GuidanceFile) =>
    picks[file.file] ?? (fresh || file.targets.some((name) => preselect.includes(name)));
  const way =
    chosenWay ??
    (files.find((file) => file.mode && picked(file)) ?? files.find((file) => file.mode))?.mode ??
    'passive';
  const steps = files.map((file) =>
    // A file that is not connected yet has no way of its own.
    guidanceChange(file, file.mode ? chosenWay : way, picked(file), removing.includes(file.file)),
  );
  const changing = steps.filter(({ step }) => step !== null);
  const request = guidanceRequest(steps);
  const plan = useQuery({
    queryKey: queryKeys.memory.guidancePlan(request),
    queryFn: ({ signal }) => api.planMemoryGuidance(request, signal),
    enabled: changing.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  // The token must be the one for what is picked now, never for the picks before.
  const ready = !!plan.data && !plan.isPlaceholderData && !plan.isFetching && !plan.error;
  const changes = changing.length > 0 ? (plan.data?.changes ?? []) : [];
  const shown = files.find((file) => file.file === focus) ?? changing[0]?.file ?? files[0];
  const change = changes.find((c) => c.path === shown?.file);
  const affected = changing.flatMap(({ file }) => file.targets);
  const list = (names: string[]) => names.join(t('instructions.shared.listSep'));

  const pick = (file: GuidanceFile, on: boolean) => {
    setFocus(file.file);
    setPicks((prev) => ({ ...prev, [file.file]: on }));
    setRemoving((prev) => prev.filter((f) => f !== file.file));
  };
  const pickAll = (on: boolean) => {
    setPicks(Object.fromEntries(files.map((file) => [file.file, on])));
    setRemoving([]);
  };
  const flipRemove = (file: GuidanceFile) => {
    setFocus(file.file);
    setRemoving((prev) =>
      prev.includes(file.file) ? prev.filter((f) => f !== file.file) : [...prev, file.file],
    );
  };
  const what = ({ file, step, way }: GuidanceChange) => {
    if (step === 'mode')
      return t('memory.connect.step.mode', {
        from: t(`memory.way.${file.mode ?? 'passive'}`),
        to: t(`memory.way.${way}`),
      });
    if (step) return t(`memory.connect.step.${step}`);
    if (file.state === 'unconfigured') return t('memory.connect.step.leave');
    return t(picked(file) ? 'memory.connect.step.same' : 'memory.connect.step.keep');
  };

  const apply = async () => {
    if (busy || (changing.length > 0 && !ready)) return;
    setBusy(true);
    setError('');
    try {
      let token = plan.data?.token ?? '';
      if (fresh && !created) {
        await api.initMemory();
        setCreated(true);
        if (changing.length > 0) {
          // The folder is now in the config, which the token covers. Ask again, and go on only
          // when it is still what the preview showed.
          const again = await api.planMemoryGuidance(request);
          if (JSON.stringify(again.changes) !== JSON.stringify(changes)) {
            // Pressing again writes the new version, so what is different now has to be on screen.
            const before = new Map(changes.map((c) => [c.path, JSON.stringify(c)]));
            const moved = again.changes.find((c) => before.get(c.path) !== JSON.stringify(c));
            setShowFiles(true);
            if (moved) setFocus(moved.path);
            setError(t('memory.guidanceStale'));
            return;
          }
          token = again.token;
        }
      }
      if (changing.length > 0) {
        const result = await api.applyMemoryGuidance(request, token);
        if (!result.success) {
          setError(
            result.errors
              .map(
                ({ path, error, code }) =>
                  `${shortenHome(path)}: ${code === 'memory_guidance_stale' ? t('memory.guidanceStale') : error}`,
              )
              .join('\n'),
          );
          return;
        }
      }
      onClose();
    } catch (err) {
      setError(
        err instanceof ApiError && err.code === 'memory_guidance_stale'
          ? t('memory.guidanceStale')
          : instructionsErrorMessage(err, t),
      );
    } finally {
      // Also after a refusal: the preview has to show the files as they are now.
      void invalidate(client, 'managedFilesChanged');
      if (fresh) void invalidate(client, 'memoryNotesChanged');
      setBusy(false);
    }
  };

  const pane = change ? (
    <FilePane
      path={change.path}
      before={change.before}
      after={change.after}
      note={t(change.created ? 'memory.connect.creates' : 'problem.after')}
    />
  ) : (
    <div className="grid flex-1 place-items-center p-10 text-center text-[13px] text-ink-3">
      {changing.length > 0 && plan.isFetching ? <Spinner /> : t('memory.connect.pickHint')}
    </div>
  );
  const title = t(fresh ? 'memory.init' : 'memory.connect.title');
  return (
    <SplitDialog
      title={title}
      busy={busy}
      onClose={onClose}
      pane={showFiles ? pane : undefined}
      footer={
        <>
          <span className="min-w-[160px] flex-1 text-[13px]">
            {affected.length > 0 && (
              <>
                <span className="text-ink-2">{t('memory.connect.affects')}</span>{' '}
                <b>
                  {affected.length > MANY
                    ? t(plural('instructions.shared.count', affected.length), {
                        count: affected.length,
                      })
                    : list(affected)}
                </b>
              </>
            )}
          </span>
          <Button variant="ghost" onClick={onClose} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            onClick={() => void apply()}
            loading={busy}
            disabled={changing.length === 0 ? !fresh : !ready || changes.length === 0}
          >
            {changing.length === 0
              ? t(fresh ? 'memory.connect.folderOnly' : 'memory.connect.pickFirst')
              : t(
                  plural(fresh ? 'memory.connect.create' : 'memory.connect.apply', changing.length),
                  {
                    count: changing.length,
                  },
                )}
          </Button>
        </>
      }
    >
      {error && (
        <div role="alert" className="ss-note bad whitespace-pre-wrap">
          {error}
        </div>
      )}
      {(guidance.error || plan.error) && (
        <div role="alert" className="ss-note bad">
          {instructionsErrorMessage(guidance.error ?? plan.error, t)}
        </div>
      )}
      <div className="flex flex-col gap-2">
        <div className="flex min-h-7 flex-wrap items-center gap-1">
          <h3 className="flex-1 text-[13px] font-semibold">
            {t(fresh ? 'memory.connect.who' : 'memory.connect.where')}
          </h3>
          {files.length > MANY && (
            <>
              <span className="text-[12px] text-ink-3">
                {t('memory.connect.picked', {
                  count: files.filter(picked).length,
                  total: files.length,
                })}
              </span>
              <Button variant="ghost" size="sm" disabled={busy} onClick={() => pickAll(true)}>
                {t('memory.connect.all')}
              </Button>
              <Button variant="ghost" size="sm" disabled={busy} onClick={() => pickAll(false)}>
                {t('memory.connect.none')}
              </Button>
            </>
          )}
        </div>
        {guidance.isPending ? (
          <Spinner className="self-center" />
        ) : files.length === 0 ? (
          <p className="text-[13px] text-ink-3">{t('memory.noTargets')}</p>
        ) : (
          <div
            className={`ss-list !shadow-none ${files.length > MANY ? 'max-h-[236px] !overflow-y-auto' : ''}`}
          >
            {steps.map((change) => {
              const { file } = change;
              const names = targetNames(file.targets, t);
              const gone = removing.includes(file.file);
              return (
                <div
                  key={file.key}
                  className={`ss-r !min-h-14 ${showFiles && file === shown ? 'sel' : ''}`}
                >
                  <Checkbox
                    hideLabel
                    label={names}
                    checked={picked(file) && !gone}
                    disabled={busy}
                    onChange={(on) => pick(file, on)}
                  />
                  <button
                    type="button"
                    className="flex min-w-0 flex-1 items-center gap-3 text-start"
                    onClick={() => setFocus(file.file)}
                    title={file.file}
                  >
                    <AgentStack targets={file.targets} max={3} showRest />
                    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                      <span className="text-[13px] font-semibold [overflow-wrap:anywhere]">
                        {names}
                        <span className="ms-2 font-mono text-[12px] font-normal text-ink-3">
                          {fileName(file.file)}
                        </span>
                      </span>
                      <span className="text-[12px] text-ink-3">
                        {what(change)}
                        {file.targets.length > 1 && t('memory.connect.together')}
                      </span>
                    </span>
                  </button>
                  {file.state !== 'unconfigured' && (
                    <Button
                      variant="ghost"
                      size="sm"
                      disabled={busy}
                      onClick={() => flipRemove(file)}
                    >
                      {t(gone ? 'memory.connect.undo' : 'memory.connect.remove')}
                    </Button>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
      <OptionList
        label={t(fresh ? 'memory.connect.whenAsk' : 'memory.connect.when')}
        value={way}
        onChange={setWay}
        disabled={busy}
        options={WAYS.map((value) => ({
          value,
          label: t(`memory.way.${value}`),
          description: t(`memory.wayHint.${value}`),
        }))}
      />
      {changing.length > 0 &&
        (plan.data?.warnings ?? []).map((warning) => (
          <div
            key={`${warning.code}:${warning.path}:${warning.target ?? ''}`}
            className="ss-note warn"
          >
            {warning.code === 'also_read_by'
              ? t('memory.alsoReadBy', { targets: list(warning.targets ?? []) })
              : t('memory.overLimit', {
                  target: warning.target ?? '',
                  limit: warning.limit ?? 0,
                  chars: warning.chars ?? 0,
                })}
          </div>
        ))}
      {changing.length > 0 &&
        (plan.data?.skipped ?? []).map((item) => (
          <div key={item.target} className="ss-note warn">
            {item.target}: {t(`memory.skipped.${item.reason}`, undefined, item.reason)}
          </div>
        ))}
      <div className="flex flex-wrap items-center gap-1">
        {fresh && files.length > 0 && (
          <Button variant="ghost" size="sm" onClick={() => setShowFiles(!showFiles)}>
            {t(showFiles ? 'memory.connect.hideFiles' : 'memory.connect.showFiles')}
          </Button>
        )}
        {!fresh && guidance.data && (
          <CopyButton
            value={guidance.data.instructions[way]}
            title={t('memory.copyInstructions')}
            label={t('memory.copyInstructions')}
            copiedLabel={t('memory.copied')}
            errorMessage={t('memory.copyFailed')}
            unstyled
            className="ss-btn ghost sm"
          />
        )}
      </div>
    </SplitDialog>
  );
}
