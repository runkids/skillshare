import { useState } from 'react';
import { useQueries, useQuery } from '@tanstack/react-query';
import { Eye, FileText } from 'lucide-react';
import { api } from '../../api/client';
import type { SharedInstructionsFile, SharedInstructionsTarget } from '../../api/client';
import { isolatedPath, plural, useT } from '../../i18n';
import { fileName, shortenHome } from '../../lib/paths';
import { queryKeys } from '../../lib/queryKeys';
import AgentTile from '../AgentTile';
import Button from '../Button';
import { Checkbox } from '../Checkbox';
import CodeEditor from '../CodeEditor';
import { FilePane } from '../FileChange';
import IconButton from '../IconButton';
import OptionList from '../OptionList';
import SplitDialog from '../SplitDialog';
import { useToast } from '../Toast';
import { BoxHeader, InstructionsPreview } from './ViewTabs';
import type { ConnectStep } from './instructionsView';
import {
  connectExtras,
  connectPlan,
  instructionsErrorMessage,
  instructionsWarningMessage,
  isImportLine,
  isOtherExtra,
  lineCount,
  sharedNameProblem,
  takenName,
} from './instructionsView';

/** Creates a shared instruction file, from a target's current file or blank, and connects targets to it. */
export default function NewSharedDialog({
  targets,
  project = false,
  fileLinks = true,
  onClose,
  onCreated,
}: {
  targets: SharedInstructionsTarget[];
  /** A project's shared file is written here: there is no target file to move in. */
  project?: boolean;
  fileLinks?: boolean;
  onClose: () => void;
  /** Resolves once the new file can be shown. */
  onCreated: (name: string) => Promise<void>;
}) {
  const t = useT();
  const { toast } = useToast();
  const [name, setName] = useState('');
  const [from, setFrom] = useState('');
  const [content, setContent] = useState('');
  const [picks, setPicks] = useState<Record<string, boolean>>({});
  const [focus, setFocus] = useState('');
  const [saving, setSaving] = useState(false);
  const [view, setView] = useState<'edit' | 'preview'>('edit');
  const title = t(project ? 'instructions.projectShared.new' : 'instructions.shared.newTitle');
  // Extra names are one namespace: a folder extra takes the name too.
  const extras = useQuery({ queryKey: queryKeys.extras, queryFn: () => api.listExtras() });
  const names = (extras.data?.extras ?? []).map((e) => e.name);
  const problem = sharedNameProblem(name, names);
  const taken = takenName(name, names) ?? name.trim();
  // A target already on a shared file has nothing of its own to move in.
  const sources = targets.filter((tg) => tg.exists && !tg.same_as && tg.assigned.length === 0);
  const candidates = targets.filter((tg) => !tg.same_as);
  const own = sources.filter((tg) => !tg.rider_of);
  const files = useQueries({
    queries: own.map((tg) => ({
      queryKey: queryKeys.instructions.target(tg.name),
      queryFn: () => api.getTargetInstructions(tg.name),
    })),
  });
  const contentOf = (target: string) => files[own.findIndex((tg) => tg.name === target)]?.data;
  const count = (target: string) => {
    const data = contentOf(target);
    return data ? lineCount(data.content) : undefined;
  };

  const source = sources.find((tg) => tg.name === from);
  // Moving an import target's file in leaves its @import lines behind: only the server knows the result.
  const ready = Boolean(source?.import && name.trim() && !problem);
  const body = {
    method: 'import' as const,
    keep_tool_lines: true,
    share_as: name.trim(),
    apply: false,
  };
  const moved = useQuery({
    queryKey: queryKeys.instructions.convert(from, body),
    queryFn: () => api.convertTargetInstructions(from, body),
    enabled: ready,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });

  // The file does not exist yet, so no target uses it: no name keeps every target in the plan.
  const planned = { name: '', chars: contentOf(from)?.content.length ?? 0 };
  const plan = new Map<string, ConnectStep>(
    connectPlan(candidates, planned as SharedInstructionsFile).map((s) => [s.target, s]),
  );
  const held = (tg: SharedInstructionsTarget) => plan.get(tg.name)?.note === 'held';
  // By default only targets with nothing of their own, and no tool that is not a target.
  const picked = (tg: SharedInstructionsTarget) =>
    tg.name === from ||
    (!held(tg) &&
      (picks[tg.name] ??
        (!tg.rider_of && !tg.exists && tg.assigned.length === 0 && !tg.linked_shared)));
  const connecting = candidates.filter(picked);
  const others = connecting.filter((tg) => tg.name !== from);

  const how = (tg: SharedInstructionsTarget) => {
    const step = plan.get(tg.name)!;
    if (tg.name === from) return t('instructions.new.how.source');
    if (step.note === 'held') return t('instructions.plan.held', { other: step.other ?? '' });
    if (step.note === 'tooLong')
      return t('instructions.plan.tooLong', { max: (step.max ?? 0).toLocaleString() });
    if (step.note === 'block') return t('instructions.plan.block');
    if (step.note === 'import')
      return t(tg.exists ? 'instructions.new.how.import' : 'instructions.new.how.newImport');
    if (!tg.exists)
      return t(`instructions.new.how.${fileLinks && step.note === 'link' ? 'link' : 'copy'}`);
    const lines = count(tg.name);
    return lines === undefined
      ? t('instructions.new.how.replaceOwn')
      : t(plural('instructions.new.how.replace', lines), { count: lines });
  };

  const create = async () => {
    const shared = name.trim();
    setSaving(true);
    try {
      await api.createSharedInstructions({
        name: shared,
        ...(from ? { from_target: from } : { content }),
      });
    } catch (err) {
      toast(instructionsErrorMessage(err, t), 'error');
      setSaving(false);
      return;
    }
    // The file exists from here on; a target that fails to connect does not undo it.
    const failed: string[] = [];
    const why: string[] = [];
    for (const tg of others) {
      try {
        const res = await api.assignSharedInstructions([tg.name], connectExtras(tg, shared));
        res.warnings?.forEach((w) => toast(instructionsWarningMessage(w, t), 'warning'));
        if (res.success) continue;
        why.push(...res.errors);
      } catch (err) {
        why.push(instructionsErrorMessage(err, t));
      }
      failed.push(tg.name);
    }
    try {
      await onCreated(shared);
      if (failed.length)
        toast(
          t('instructions.new.failed', {
            name: shared,
            targets: failed.join(t('instructions.shared.listSep')),
            detail: why.join('; '),
          }),
          'error',
        );
      else toast(t('instructions.shared.created', { name: shared }), 'success');
    } catch (err) {
      toast(instructionsErrorMessage(err, t), 'error');
      setSaving(false);
    }
  };

  const nameField = (
    <div className="ss-fld">
      <label htmlFor="shared-name">{t('instructions.shared.name')}</label>
      <span className={`ss-inp ${problem ? 'err' : ''}`}>
        <input
          id="shared-name"
          autoFocus={project}
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder="personal"
          disabled={saving}
        />
      </span>
      <span className={`hp ${problem ? 'text-bad' : ''}`}>
        {problem === 'invalid'
          ? t('instructions.shared.nameInvalid')
          : problem === 'taken'
            ? t(
                isOtherExtra(taken, extras.data?.extras ?? [])
                  ? 'instructions.shared.nameTakenFolder'
                  : 'instructions.convert.nameTaken',
                { name: taken },
              )
            : t('instructions.shared.nameHint')}
      </span>
    </div>
  );

  const newPath = `${name.trim() || '…'}/AGENTS.md`;
  const words = (path: string, lines: string[]) => (
    <>
      <div
        dir="ltr"
        className="bg-sunken px-[18px] py-[11px] font-mono text-[12.5px] font-semibold [border-bottom:var(--sep)] [overflow-wrap:anywhere] rtl:text-right"
      >
        {path}
      </div>
      {lines.map((line) => (
        <p key={line} className="px-[18px] pt-3 text-[13px] leading-relaxed text-ink-2">
          {line}
        </p>
      ))}
    </>
  );
  const focused = candidates.find((tg) => tg.name === focus);
  const sharedPane = () => {
    if (!source) return words(newPath, [t('instructions.new.empty')]);
    if (source.import) {
      const change = moved.data?.changes[0];
      if (change)
        return (
          <FilePane
            path={change.path}
            before=""
            after={change.after}
            note={t('instructions.new.file')}
          />
        );
      return words(newPath, [
        moved.error ? instructionsErrorMessage(moved.error, t) : t('instructions.new.importKept'),
      ]);
    }
    const data = contentOf(from);
    return data ? (
      <FilePane path={newPath} before="" after={data.content} note={t('instructions.new.file')} />
    ) : (
      words(newPath, [t('instructions.new.how.source')])
    );
  };
  const targetPane = (tg: SharedInstructionsTarget) => {
    // The server previews the target being moved in, once the name can be used.
    const change = tg.name === from && source?.import ? moved.data?.changes[1] : undefined;
    if (change) return <FilePane path={change.path} before={change.before} after={change.after} />;
    return words(shortenHome(tg.path), [
      picked(tg) || held(tg) ? how(tg) : t('instructions.row.off'),
      t('instructions.new.inWords'),
    ]);
  };

  const row = (tg: SharedInstructionsTarget) => {
    const fixed = saving || held(tg) || tg.name === from;
    return (
      <div
        key={tg.name}
        title={fileName(tg.path)}
        className={`ss-r !min-h-14 !gap-3 transition-[background-color] duration-150 ease-[ease] ${fixed ? '' : 'link'} ${focus === tg.name ? 'sel' : ''}`}
      >
        <span className="ss-first">
          {/* The box's label covers the row, so a click anywhere in it ticks the target. */}
          <Checkbox
            hideLabel
            label={tg.name}
            className="ss-lead !static after:absolute after:inset-0"
            checked={picked(tg)}
            disabled={fixed}
            onChange={(on) => {
              setPicks((prev) => ({ ...prev, [tg.name]: on }));
              setFocus(tg.name);
            }}
          />
          <span className="ss-first">
            <span className="ss-lead">
              <AgentTile target={tg.name} />
            </span>
            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
              <span className="truncate text-[13px] font-semibold">{tg.name}</span>
              <span className="text-[12px] text-ink-3">{how(tg)}</span>
            </span>
          </span>
        </span>
        <IconButton
          icon={<Eye size={15} />}
          label={t('instructions.peek.label', { target: tg.name })}
          className={`relative transition-[opacity,visibility] duration-150 ease-[ease] ${focus === tg.name ? 'invisible opacity-0 focus-visible:visible focus-visible:opacity-100' : ''}`}
          onClick={() => setFocus(tg.name)}
        />
      </div>
    );
  };
  const sourceOption = (tg: SharedInstructionsTarget) => ({
    value: tg.name,
    label: t('instructions.new.useTarget', { target: tg.name }),
    description: (
      <span className="font-mono text-[12px]">
        {count(tg.name) === undefined
          ? isolatedPath(shortenHome(tg.path))
          : t(plural('instructions.new.lines', count(tg.name)!), {
              path: shortenHome(tg.path),
              count: count(tg.name)!,
            })}
        {tg.rider_of && (
          <span className="font-sans">
            {' '}
            · {t('instructions.hint.riderOf', { name: tg.rider_of })}
          </span>
        )}
      </span>
    ),
  });
  const outside = candidates.filter((tg) => tg.rider_of);

  return (
    <SplitDialog
      title={title}
      busy={saving}
      onClose={onClose}
      pane={project ? undefined : focused ? targetPane(focused) : sharedPane()}
      footer={
        <>
          <span className="min-w-[160px] flex-1 text-[12.5px] text-ink-3">
            {!project && connecting.some((tg) => tg.exists) && t('instructions.new.backup')}
          </span>
          <Button variant="ghost" onClick={onClose} disabled={saving}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            onClick={() => void create()}
            loading={saving}
            disabled={!name.trim() || Boolean(problem)}
          >
            {connecting.length
              ? t(plural('instructions.new.create', connecting.length), {
                  count: connecting.length,
                })
              : t('instructions.shared.create')}
          </Button>
        </>
      }
    >
      {project ? (
        <>
          <p className="text-[13px] text-ink-2">{t('instructions.projectShared.newSubtitle')}</p>
          {nameField}
          <div className="ss-code flex h-[300px] flex-col !overflow-hidden !p-0 !whitespace-normal">
            <BoxHeader content={content} view={view} onChange={setView} />
            {view === 'edit' ? (
              <CodeEditor
                value={content}
                onChange={setContent}
                ariaLabel={t('instructions.shared.content')}
                markLine={isImportLine}
                disabled={saving}
                wrap
                fill
                className="min-h-0 flex-1 !rounded-none !border-0"
                placeholder={t('instructions.shared.contentPlaceholder')}
              />
            ) : (
              <InstructionsPreview content={content} names={[]} />
            )}
          </div>
        </>
      ) : (
        <>
          <OptionList
            label={t('instructions.new.source')}
            value={from}
            onChange={(value) => {
              setFrom(value);
              setFocus('');
            }}
            disabled={saving}
            options={[
              ...own.map(sourceOption),
              {
                value: '',
                label: t('instructions.new.blank'),
                description: t('instructions.new.blankHint'),
              },
              ...sources.filter((tg) => tg.rider_of).map(sourceOption),
            ]}
          />
          {candidates.length > outside.length && (
            <div className="flex flex-col gap-2">
              <h3 className="text-[13px] font-semibold">{t('instructions.new.connect')}</h3>
              <div className="ss-list max-h-[280px] !overflow-y-auto !shadow-none">
                <button
                  type="button"
                  aria-pressed={!focused}
                  onClick={() => setFocus('')}
                  className={`ss-r link w-full !min-h-10 !gap-3 text-start text-[13px] ${focused ? '' : 'sel'}`}
                >
                  <FileText size={15} className="text-ink-3" />
                  {t('instructions.new.seeShared')}
                </button>
                {candidates.filter((tg) => !tg.rider_of).map(row)}
              </div>
            </div>
          )}
          {nameField}
          {outside.length > 0 && (
            <div className="flex flex-col gap-2">
              <h3 className="text-[13px] font-semibold">
                {t('instructions.who.outside', { path: outside[0].rider_path ?? '' })}
              </h3>
              <div className="ss-list !shadow-none">{outside.map(row)}</div>
            </div>
          )}
        </>
      )}
    </SplitDialog>
  );
}
