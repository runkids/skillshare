import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api, type DuplicateSet } from '../../api/client';
import { plural, useT } from '../../i18n';
import { repoLabel, sideBySide, skillLabel, type DiffCell } from '../../lib/duplicates';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import SegmentedControl from '../SegmentedControl';
import Spinner from '../Spinner';
import Tabs, { TabButton } from '../Tabs';
import { diffLines } from '../skill-editor/DiffView';

interface Props {
  set: DuplicateSet;
  /** The relPath of the copy kept now. */
  keep: string;
  onKeep: (relPath: string) => void;
  onBack: () => void;
}

/** One copy's file list and SKILL.md; the other files load when their tab opens. */
function useCopy(flatName: string) {
  return useQuery({
    queryKey: queryKeys.skills.detailOfKind(flatName, 'skill'),
    queryFn: () => api.getResource(flatName, 'skill'),
    staleTime: staleTimes.skills,
  });
}

function useFile(flatName: string, file: string, files: string[] | undefined) {
  return useQuery({
    queryKey: queryKeys.skills.file(flatName, file),
    queryFn: () => api.getSkillFile(flatName, file).then((f) => f.content),
    enabled: file !== 'SKILL.md' && !!files?.includes(file),
  });
}

/** Two copies of a duplicated skill side by side, file by file. */
export default function DuplicateCompareDialog({ set, keep, onKeep, onBack }: Props) {
  const t = useT();
  const others = set.copies.filter((c) => c.relPath !== keep);
  const kept = set.copies.find((c) => c.relPath === keep) ?? set.copies[0];
  const [otherPath, setOtherPath] = useState(others[0].relPath);
  const other = others.find((c) => c.relPath === otherPath) ?? others[0];
  const [file, setFile] = useState('SKILL.md');

  const left = useCopy(other.flatName);
  const right = useCopy(kept.flatName);
  const files = useMemo(() => {
    const all = new Set([...(left.data?.files ?? []), ...(right.data?.files ?? [])]);
    all.delete('SKILL.md');
    return ['SKILL.md', ...[...all].sort()];
  }, [left.data, right.data]);
  const leftFile = useFile(other.flatName, file, left.data?.files);
  const rightFile = useFile(kept.flatName, file, right.data?.files);
  const text = (copy: typeof left, content: typeof leftFile) =>
    file === 'SKILL.md'
      ? copy.data?.skillMdContent
      : copy.data?.files.includes(file)
        ? content.data
        : '';
  const a = text(left, leftFile);
  const b = text(right, rightFile);
  const diff = useMemo(
    () =>
      a === undefined || b === undefined
        ? null
        : sideBySide(diffLines(a.split('\n'), b.split('\n'))),
    [a, b],
  );
  const title = t('duplicates.compare.title', { name: skillLabel(set) });

  const head = (path: string, on: boolean) => (
    <div className="ss-gh min-w-0">
      <span className={`ss-chk rad ${on ? 'on' : ''}`} />
      <b dir="ltr" className="min-w-0 truncate font-mono rtl:text-right">
        {path}
      </b>
      <span className={`ss-tag shrink-0 ${on ? 'ok' : ''}`}>
        {t(on ? 'duplicates.keep' : 'duplicates.off')}
      </span>
    </div>
  );
  // One row holds both sides, so a wrapped line keeps the other side level with it.
  const cell = (cell: DiffCell, changed: boolean, tone: 'del' | 'add') => (
    <span className={`flex min-w-0 !m-0 !px-2 ${!changed ? '' : !cell ? 'bg-sunken' : tone}`}>
      <span className="ln w-8 shrink-0 select-none pr-2 text-right">{cell?.n ?? ''}</span>
      <span className="min-w-0 flex-1 whitespace-pre-wrap break-all">{cell?.text || ' '}</span>
    </span>
  );

  return (
    <DialogShell open onClose={onBack} padding="none" maxWidth="5xl" ariaLabel={title}>
      <DialogHeader
        title={title}
        subtitle={`${repoLabel(set.repo)} · ${set.subdir}`}
        subtitleProps={{ className: 'font-mono text-xs text-ink-3' }}
        onClose={onBack}
      />
      <div className="db">
        {others.length > 1 && (
          <SegmentedControl
            value={other.relPath}
            onChange={setOtherPath}
            options={others.map((c) => ({ value: c.relPath, label: c.relPath }))}
          />
        )}
        <Tabs role="tablist" className="!flex-nowrap overflow-x-auto overflow-y-hidden">
          {files.map((f) => (
            <TabButton key={f} on={f === file} onClick={() => setFile(f)}>
              {f}
            </TabButton>
          ))}
        </Tabs>
        {(left.error || right.error || leftFile.error || rightFile.error) && (
          <div className="ss-note bad">
            <span className="flex-1">
              {(left.error ?? right.error ?? leftFile.error ?? rightFile.error)?.message}
            </span>
          </div>
        )}
        {diff && (
          <p className="text-[13px] text-ink-2">
            {diff.changes
              ? t(plural('duplicates.compare.changes', diff.changes), { count: diff.changes })
              : t('duplicates.compare.same')}
          </p>
        )}
        <div className="ss-list !shadow-none">
          <div className="grid grid-cols-2 divide-x divide-line-soft">
            {head(other.relPath, false)}
            {head(kept.relPath, true)}
          </div>
          {diff ? (
            <div className="ss-code !rounded-none !border-0 !px-0 max-h-[55vh] !overflow-auto">
              {diff.rows.map((r, i) => (
                <div key={i} className="grid grid-cols-2 divide-x divide-line-soft">
                  {cell(r.left, r.changed, 'del')}
                  {cell(r.right, r.changed, 'add')}
                </div>
              ))}
            </div>
          ) : (
            <div className="flex justify-center p-6">
              <Spinner size="sm" />
            </div>
          )}
        </div>
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onBack}>
          {t('common.back')}
        </Button>
        <span className="flex-1" />
        <Button variant="secondary" onClick={() => onKeep(other.relPath)}>
          {t('duplicates.compare.keep', { name: other.relPath })}
        </Button>
        <Button variant="primary" onClick={() => onKeep(kept.relPath)}>
          {t('duplicates.compare.keep', { name: kept.relPath })}
        </Button>
      </div>
    </DialogShell>
  );
}
