import { useState } from 'react';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { Eye, Undo2, Unlink } from 'lucide-react';
import { ApiError, api } from '../../api/client';
import type { MemoryUpdateMode } from '../../api/memory';
import { useSizeMotion } from '../../hooks/useSizeMotion';
import { SHORT_WAIT, useSlow } from '../../hooks/useSlow';
import { plural, useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { invalidate } from '../../lib/queryEvents';
import { queryKeys } from '../../lib/queryKeys';
import AgentStack from '../AgentStack';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import CopyButton from '../CopyButton';
import { FilePane } from '../FileChange';
import IconButton from '../IconButton';
import OptionList from '../OptionList';
import Reveal from '../Reveal';
import ScrollList from '../ScrollList';
import Spinner from '../Spinner';
import SplitDialog from '../SplitDialog';
import { targetNames } from '../instructions/instructionsView';
import {
  affectedTargets,
  alsoRead,
  canChange,
  fileId,
  guidanceChange,
  guidanceFiles,
  guidanceRequest,
  isMixed,
  settledWay,
} from './guidanceFiles';
import { memoryErrorMessage } from './memoryView';
import type { GuidanceChange, GuidanceFile } from './guidanceFiles';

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
  // Other tabs and the CLI change these files, so a cached copy is never trusted.
  const guidance = useQuery({
    queryKey: queryKeys.memory.guidance,
    queryFn: api.getMemoryGuidance,
    staleTime: 0,
  });
  // What needs a hand comes first.
  const files = guidanceFiles(guidance.data?.targets ?? [])
    .filter(canChange)
    .sort((a, b) => Number(isMixed(b)) - Number(isMixed(a)));
  const [picks, setPicks] = useState<Record<string, boolean>>({});
  const [removing, setRemoving] = useState<string[]>([]);
  const [chosenWay, setWay] = useState<MemoryUpdateMode | null>(null);
  const [focus, setFocus] = useState('');
  const [showFiles, setShowFiles] = useState(!fresh);
  const [created, setCreated] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const picked = (file: GuidanceFile) =>
    picks[fileId(file)] ?? (fresh || file.targets.some((name) => preselect.includes(name)));
  const mixed = files.find((file) => isMixed(file) && picked(file));
  const way =
    chosenWay ??
    (mixed && settledWay(mixed, files)) ??
    (files.find((file) => file.mode && picked(file)) ?? files.find((file) => file.mode))?.mode ??
    'passive';
  // The files a target being settled reads go the same way, also when only an update was asked for.
  const settling = files
    .filter((file) => isMixed(file) && picked(file))
    .flatMap(({ blocks }) => blocks.map((block) => block.file));
  const steps = files.map((file) =>
    // A file that is not connected yet, or has both, has no way of its own.
    guidanceChange(
      file,
      file.mode && !settling.includes(file.file) ? chosenWay : way,
      picked(file),
      removing.includes(fileId(file)),
    ),
  );
  const removable = files.some((file) => file.mode);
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
  const firstPicked = files.find(picked);
  // A new way takes along the other guidance of a file's readers, so a file nobody picked can change too.
  const follows = ({ file, step }: GuidanceChange) =>
    step === null && changes.some((c) => c.path === file.file);
  const shown =
    files.find((file) => fileId(file) === focus) ?? changing[0]?.file ?? firstPicked ?? files[0];
  const unchanged =
    shown?.state === 'configured' &&
    shown.mode &&
    !changing.some(({ file }) => file === shown) &&
    !changes.some((c) => c.path === shown.file)
      ? guidance.data?.instructions[shown.mode]
      : undefined;
  const shownChanges = plan.isPlaceholderData
    ? []
    : changes.filter(
        (c) => c.path === shown?.file || c.targets.some((name) => shown?.targets.includes(name)),
      );
  const views = unchanged
    ? [
        {
          path: shown.file,
          before: unchanged,
          after: unchanged,
          note: t('memory.connect.step.same'),
        },
      ]
    : shownChanges.map(({ path, before, after, created }) => ({
        path,
        before,
        after,
        note: t(created ? 'memory.connect.creates' : 'problem.after'),
      }));
  // Every tick asks for a new preview. The pane keeps what it shows until that is here, so it does not blink.
  const waiting =
    (changing.some(({ file }) => file === shown) || changes.some((c) => c.path === shown?.file)) &&
    (plan.isPending || plan.isPlaceholderData);
  const slow = useSlow(waiting, SHORT_WAIT);
  const [held, setHeld] = useState(views);
  if (!waiting && JSON.stringify(held) !== JSON.stringify(views)) setHeld(views);
  const seen = waiting ? held : views;
  const warnings = changing.length > 0 ? (plan.data?.warnings ?? []) : [];
  const affected = [
    ...new Set([
      ...affectedTargets(changing, warnings),
      ...steps.filter(follows).flatMap(({ file }) => file.targets),
    ]),
  ];
  const list = (names: string[]) => names.join(t('instructions.shared.listSep'));

  const pick = (file: GuidanceFile, on: boolean) => {
    const id = fileId(file);
    setFocus(id);
    setPicks((prev) => ({ ...prev, [id]: on }));
    setRemoving((prev) => prev.filter((f) => f !== id));
  };
  const pickAll = (on: boolean) => {
    setPicks(Object.fromEntries(files.map((file) => [fileId(file), on])));
    setRemoving([]);
  };
  const flipRemove = (file: GuidanceFile) => {
    setFocus(file.file);
    setRemoving((prev) =>
      prev.includes(file.file) ? prev.filter((f) => f !== file.file) : [...prev, file.file],
    );
  };
  const what = (change: GuidanceChange) => {
    const { file, step } = change;
    if (step === 'settle') return t('memory.connect.step.settle', { to: t(`memory.way.${way}`) });
    if (step === 'mode' || follows(change))
      return t('memory.connect.step.mode', { to: t(`memory.way.${way}`) });
    if (step === null && isMixed(file)) return t('memory.connectionDetail.mixed_modes');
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
          : memoryErrorMessage(err, t),
      );
    } finally {
      // Also after a refusal: the preview has to show the files as they are now.
      void invalidate(client, 'managedFilesChanged');
      if (fresh) void invalidate(client, 'memoryNotesChanged');
      setBusy(false);
    }
  };

  const pane =
    seen.length > 0 && !slow ? (
      <div key={seen[0].path} className="ss-swap">
        <FilePane {...seen[0]} />
        {/* Only the first one brings its change into view. */}
        {seen.slice(1).map((view) => (
          <div key={view.path} data-scroll="">
            <FilePane {...view} />
          </div>
        ))}
      </div>
    ) : (
      <div
        key={slow ? 'wait' : 'hint'}
        className="ss-swap grid flex-1 place-items-center p-10 text-center text-[13px] text-ink-3"
      >
        {slow ? <Spinner /> : t('memory.connect.pickHint')}
      </div>
    );
  const title = t(fresh ? 'memory.init' : 'memory.connect.title');
  const count = Math.max(changing.length, ready ? changes.length : 0);
  const applyLabel =
    changing.length === 0
      ? t(
          fresh
            ? 'memory.connect.folderOnly'
            : firstPicked
              ? 'memory.connect.step.same'
              : 'memory.connect.pickFirst',
        )
      : t(plural(fresh ? 'memory.connect.create' : 'memory.connect.apply', count), { count });
  // The button says what it will do, and waits with a spinner: it glides to each width.
  const applyButton = useSizeMotion<HTMLButtonElement>('width', `${applyLabel}\n${busy}`, 200);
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
            ref={applyButton}
            variant="primary"
            onClick={() => void apply()}
            loading={busy}
            disabled={changing.length === 0 ? !fresh : !ready || changes.length === 0}
          >
            {applyLabel}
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
          {memoryErrorMessage(guidance.error ?? plan.error, t)}
        </div>
      )}
      {/* The one part that gives up height, so its list scrolls and the rest stays in view. A narrow
          window stacks the two sides and has no height to share, so the list is capped there. */}
      <div
        className={`flex flex-col gap-2 ${files.length > 3 ? 'min-h-[212px] shrink max-md:max-h-[280px]' : ''}`}
      >
        <div className="flex min-h-7 shrink-0 flex-wrap items-center gap-1">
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
          <ScrollList more={(count) => t(plural('memory.connect.below', count), { count })}>
            {steps.map((change) => {
              const { file } = change;
              const names = targetNames(file.targets, t);
              const gone = removing.includes(fileId(file));
              const others = alsoRead(change, warnings);
              const along = follows(change) && !picked(file);
              const seeable =
                change.step !== null || follows(change) || file.state === 'configured';
              return (
                <div
                  key={file.key}
                  className={`ss-r !min-h-14 transition-[background-color] duration-150 ease-[ease] ${busy ? '' : 'link'} ${showFiles && file === shown ? 'sel' : ''}`}
                  title={file.file}
                >
                  <span className="ss-first">
                    {/* The box's label covers the row, so a click anywhere in it ticks the file. */}
                    <Checkbox
                      hideLabel
                      label={names}
                      className="ss-lead !static after:absolute after:inset-0"
                      checked={(picked(file) || along) && !gone}
                      disabled={busy || along}
                      onChange={(on) => pick(file, on)}
                    />
                    <span className="ss-first">
                      <span className="ss-lead">
                        <AgentStack targets={file.targets} max={3} showRest />
                      </span>
                      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                        <span className="flex flex-wrap items-baseline gap-x-2 text-[13px] font-semibold [overflow-wrap:anywhere]">
                          <span>{names}</span>
                          <span className="font-mono text-[12px] font-normal text-ink-3">
                            {fileName(file.file)}
                          </span>
                        </span>
                        <span
                          className={`text-[12px] text-balance ${isMixed(file) && change.step === null && !follows(change) ? 'text-warn' : 'text-ink-3'}`}
                        >
                          {what(change)}
                        </span>
                        <Reveal open={others.length > 0} still>
                          <span className="mt-1 flex items-center gap-2 text-[12px] text-ink-2">
                            <AgentStack targets={others} max={3} size="sm" showRest />
                            {t('memory.alsoReadBy', { targets: targetNames(others, t) })}
                          </span>
                        </Reveal>
                      </span>
                    </span>
                  </span>
                  {showFiles && (
                    <IconButton
                      icon={<Eye size={15} />}
                      label={t('instructions.peek.label', { target: names })}
                      className={`relative transition-[opacity,visibility] duration-150 ease-[ease] ${seeable && file !== shown ? '' : 'invisible opacity-0 focus-visible:visible focus-visible:opacity-100'}`}
                      onClick={() => setFocus(fileId(file))}
                    />
                  )}
                  {/* An icon, so that in every language the words beside it have the room. */}
                  {file.mode ? (
                    <IconButton
                      icon={gone ? <Undo2 size={15} /> : <Unlink size={15} />}
                      label={t(gone ? 'memory.connect.undo' : 'memory.connect.remove')}
                      className="relative"
                      disabled={busy}
                      onClick={() => flipRemove(file)}
                    />
                  ) : (
                    removable && <span className="w-[30px] shrink-0" />
                  )}
                </div>
              );
            })}
          </ScrollList>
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
      {warnings
        .filter(({ code }) => code !== 'also_read_by')
        .map((warning) => (
          <div
            key={`${warning.code}:${warning.path}:${warning.target ?? ''}`}
            className="ss-note warn"
          >
            {t('memory.overLimit', {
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
            animateWidth
            className="ss-btn ghost sm"
          />
        )}
      </div>
    </SplitDialog>
  );
}
