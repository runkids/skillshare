import { useEffect, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import { AlertCircle, ArrowDown, Bot, Puzzle, ShieldCheck, TriangleAlert } from 'lucide-react';
import { ApiError, api, type AuditFinding, type AuditResult } from '../api/client';
import RelatedLocations from '../components/audit/RelatedLocations';
import Button from '../components/Button';
import { Checkbox } from '../components/Checkbox';
import ConfirmDialog from '../components/ConfirmDialog';
import EmptyState from '../components/EmptyState';
import AuditPicture from '../components/audit/AuditPicture';
import PageHeader from '../components/PageHeader';
import Reveal from '../components/Reveal';
import { Select } from '../components/Select';
import Spinner from '../components/Spinner';
import { useToast } from '../components/Toast';
import { formatRelativeTime, useI18n, useT, plural } from '../i18n';
import { getCachedAuditResult } from '../lib/auditCache';
import { clearAuditCache } from '../lib/auditCache';
import { invalidate } from '../lib/queryEvents';
import { queryKeys } from '../lib/queryKeys';
import { useOverviewQuery } from '../hooks/useSharedQueries';
import {
  AUDIT_SEVERITIES as SEVERITIES,
  auditSeverityRank as rank,
  auditSourceLinkNote,
  displayAuditFindings,
} from '../lib/auditDisplay';
import { segSlide } from '../lib/segSlide';
import Tabs, { TabLink } from '../components/Tabs';

type Kind = 'skills' | 'agents';
type Severity = AuditFinding['severity'];

const SEV_CLASS: Record<Severity, string> = {
  CRITICAL: 'c',
  HIGH: 'h',
  MEDIUM: 'md',
  LOW: 'l',
  INFO: 'n',
};
// Cross-skill analysis is a derived insight, not a scanned resource.
const CROSS_SKILL = '_cross-skill';
// Findings accepted earlier sort after every open one.
const order = (f: AuditFinding) => rank(f.severity) + (f.acknowledged ? SEVERITIES.length : 0);

export default function AuditPage() {
  const t = useT();
  const { locale } = useI18n();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const overview = useOverviewQuery();

  const [kind, setKind] = useState<Kind>('skills');
  const [only, setOnly] = useState<Severity | null>(null);
  const [minimum, setMinimum] = useState(false);
  const [showAccepted, setShowAccepted] = useState(true);
  const [open, setOpen] = useState<Set<string>>(new Set());
  const [scanning, setScanning] = useState(false);
  const [progress, setProgress] = useState<{ scanned: number; total: number } | null>(null);
  const [error, setError] = useState('');
  const [ignoring, setIgnoring] = useState<AuditFinding | null>(null);
  const [accepting, setAccepting] = useState<{ result: AuditResult; finding: AuditFinding } | null>(
    null,
  );
  const [saving, setSaving] = useState(false);
  const stream = useRef<EventSource | null>(null);
  const [, redraw] = useState(0);

  // Something was changed after the results shown were made.
  const outdated = useRef(new Set<Kind>());
  const left = useRef(false);
  useEffect(() => {
    left.current = false;
    const kinds = outdated.current;
    return () => {
      left.current = true;
      stream.current?.close();
      // Leaving before the scan that follows a change ends: other pages must not show the old results.
      if (kinds.size > 0) clearAuditCache(queryClient);
    };
  }, [queryClient]);

  const counts = {
    skills: overview.data?.variantCount ?? overview.data?.skillCount,
    agents: overview.data?.agentCount,
  };
  const installed = counts[kind];
  const data = getCachedAuditResult(queryClient, kind, installed);
  const sourceLinkNote = data && auditSourceLinkNote(data);
  const scannedAt = queryClient.getQueryState(queryKeys.audit.all(kind))?.dataUpdatedAt;

  /** quiet: the reader has just been told what changed, so the result needs no second toast. */
  const scan = (quiet = false) => {
    setScanning(true);
    setError('');
    setProgress(null);
    stream.current = api.auditAllStream(
      (total) => setProgress({ scanned: 0, total }),
      (scanned) => setProgress((p) => (p ? { ...p, scanned } : null)),
      (res) => {
        outdated.current.delete(kind);
        queryClient.setQueryData(queryKeys.audit.all(kind), res);
        redraw((n) => n + 1);
        setScanning(false);
        setProgress(null);
        if (quiet) return;
        const note = auditSourceLinkNote(res);
        if (res.summary.failed > 0)
          toast(
            t(plural('audit.toast.blocked', res.summary.failed), {
              count: res.summary.failed,
              threshold: res.summary.threshold,
            }),
            'warning',
          );
        else if (res.incomplete && note) toast(t(note.key, { count: note.count }), 'warning');
        else if (res.summary.total > 0 && res.results.every((r) => r.findings.length === 0))
          toast(t('audit.toast.clean'), 'success');
      },
      (err) => {
        setError(err.message);
        setScanning(false);
        setProgress(null);
      },
      kind,
    );
  };

  const rescan = (quiet = false) => {
    // The page was left while the change was being saved.
    if (left.current) return clearAuditCache(queryClient);
    outdated.current.add(kind);
    scan(quiet);
  };

  const setThreshold = async (value: string) => {
    try {
      await api.setAuditThreshold(value);
      void invalidate(queryClient, 'auditPolicyChanged');
      const other = kind === 'skills' ? 'agents' : 'skills'; // scored against the old threshold
      queryClient.removeQueries({ queryKey: queryKeys.audit.all(other), exact: true });
      toast(t('audit.threshold.saved', { threshold: value }), 'success');
      rescan(); // what counts as blocked moves with the threshold, so the results need re-scoring
    } catch (err) {
      toast((err as Error).message, 'error');
    }
  };

  const ignoreRule = async (finding: AuditFinding) => {
    try {
      await api.toggleRule({ id: finding.ruleId, pattern: finding.pattern, enabled: false });
      toast(t('audit.ignore.done'), 'success');
      rescan();
    } catch (err) {
      toast((err as Error).message, 'error');
    }
  };

  const accept = async (result: AuditResult, finding: AuditFinding, accepted: boolean) => {
    setSaving(true);
    try {
      await api.acceptFinding({
        kind: kind === 'agents' ? 'agent' : 'skill',
        path: result.scanTarget ?? '',
        key: finding.acceptKey ?? '',
        accepted,
      });
      toast(
        t(accepted ? 'audit.accept.done' : 'audit.accept.undone', { name: result.skillName }),
        'success',
      );
      void invalidate(queryClient, 'auditFindingAccepted');
      rescan(true);
    } catch (err) {
      if (err instanceof ApiError && err.code === 'finding_changed') {
        toast(t('audit.accept.changed'), 'warning');
        rescan(true);
      } else toast((err as Error).message, 'error');
    } finally {
      setSaving(false);
    }
  };

  const results = (data?.results ?? [])
    .filter(
      (r) => r.skillName !== CROSS_SKILL && (r.findings.length > 0 || (r.skippedFiles ?? 0) > 0),
    )
    .map((r) => ({
      ...r,
      findings: displayAuditFindings(
        r.findings.filter((f) => showAccepted || !f.acknowledged),
        only,
        minimum,
      ).sort((a, b) => order(a) - order(b)),
    }))
    .filter(
      (r) =>
        (minimum && only !== null && r.isBlocked) ||
        r.findings.length > 0 ||
        (!only && (r.skippedFiles ?? 0) > 0),
    )
    .sort(
      (a, b) =>
        (a.findings[0] ? order(a.findings[0]) : 2 * SEVERITIES.length) -
          (b.findings[0] ? order(b.findings[0]) : 2 * SEVERITIES.length) ||
        b.riskScore - a.riskScore,
    );
  const findingCount = (data?.results ?? []).reduce(
    (n, r) => n + (r.skillName === CROSS_SKILL ? 0 : r.findings.length),
    0,
  );
  const accepted = data?.summary.accepted ?? 0;

  const visibleCount = results.reduce(
    (n, r) =>
      n + displayAuditFindings(r.findings, null, false, !!only || open.has(r.skillName)).length,
    0,
  );

  const header = (
    <PageHeader
      className="!mb-0"
      title={t('audit.header.title')}
      subtitle={t('audit.header.subtitle')}
      actions={
        <>
          {data && scannedAt ? (
            <span className="text-[13px] text-ink-3">
              {t(
                plural(
                  `audit.scanned.${kind === 'agents' ? 'agents' : 'skills'}`,
                  data.summary.total,
                ),
                { count: data.summary.total, when: formatRelativeTime(scannedAt, locale) },
              )}
            </span>
          ) : null}
          <Button
            variant={data ? 'secondary' : 'primary'}
            onClick={() => scan()}
            loading={scanning}
            disabled={scanning || installed === 0}
          >
            {!scanning && <ShieldCheck size={15} />}
            {t(data ? 'audit.scanAgain' : 'audit.scan')}
          </Button>
        </>
      }
    />
  );

  return (
    <div className="ss-wrap animate-page-in">
      {header}

      <Tabs slideKey="audit" aria-label={t('audit.header.title')} data-tour="audit-summary">
        <TabLink to="/audit" on count={findingCount > 0 ? findingCount : undefined}>
          {t('audit.tab.findings')}
        </TabLink>
        <TabLink to="/audit/rules" on={false}>
          {t('audit.tab.rules')}
        </TabLink>
      </Tabs>

      <div className="flex flex-wrap items-center gap-3">
        <div ref={segSlide} className="ss-seg" role="tablist">
          {(['skills', 'agents'] as Kind[]).map((k) => (
            <button
              key={k}
              type="button"
              role="tab"
              aria-selected={kind === k}
              className={kind === k ? 'on' : ''}
              disabled={scanning || saving}
              onClick={() => setKind(k)}
            >
              {k === 'skills' ? <Puzzle size={14} /> : <Bot size={14} />}
              {t(k === 'agents' ? 'resources.tab.agents' : 'resources.tab.skills')}
              {counts[k] != null && <span className="ss-cnt">{counts[k]}</span>}
            </button>
          ))}
        </div>
        {data && (
          <>
            {sourceLinkNote && (
              <span className="text-[13px] text-warn">
                {t(sourceLinkNote.key, { count: sourceLinkNote.count })}
              </span>
            )}
            {(data.summary.skippedFiles ?? 0) > 0 && (
              <span className="text-[13px] text-ink-2">
                {t(plural('audit.coverage', data.summary.skippedFiles ?? 0), {
                  skipped: data.summary.skippedFiles ?? 0,
                  binary: data.summary.binaryFiles ?? 0,
                  oversized: data.summary.oversizedFiles ?? 0,
                })}
              </span>
            )}
            <span className="flex-1" />
            <span className="text-[13px] text-ink-2">{t('audit.overallRisk')}</span>
            <span className="ss-prog w-[120px]">
              <i style={{ width: `${data.summary.riskScore}%` }} />
            </span>
            <span className="font-mono text-[13px] font-semibold">
              {data.summary.riskScore} / 100
            </span>
          </>
        )}
      </div>

      {/* The note grows in and shrinks away instead of shoving the results down and back. The negative margin
          cancels the page's 28px flex gap and the padding restores it inside the reveal, so the gap opens with it;
          the right-hand pair leaves room for Playful's offset shadow, which the reveal would otherwise clip.
          It waits 400ms before growing, so a quick rescan (a threshold change) finishes on the button's spinner
          without bobbing the list down and back up. */}
      <Reveal open={scanning} className={`-mb-[28px] -mr-1 ${scanning ? 'delay-[400ms]' : ''}`}>
        <div className="pb-[28px] pr-1">
          <div className="ss-note inf !items-center">
            <Spinner size="sm" />
            <span className="flex-1">
              {t(kind === 'agents' ? 'audit.scanning.agents' : 'audit.scanning.skills')}
            </span>
            {progress && progress.total > 0 && (
              <>
                <span className="ss-prog w-[160px]">
                  <i style={{ width: `${(progress.scanned / progress.total) * 100}%` }} />
                </span>
                <span className="font-mono text-[13px]">
                  {progress.scanned} / {progress.total}
                </span>
              </>
            )}
          </div>
        </div>
      </Reveal>

      {error && (
        <div className="ss-note bad">
          <AlertCircle size={16} />
          <span className="flex-1 break-words">{error}</span>
        </div>
      )}

      {data?.summary.builtinRulesOff && (
        <div className="ss-note warn">
          <TriangleAlert size={16} />
          <div className="flex-1">{t('auditRules.builtin.auditNote')}</div>
        </div>
      )}

      {data && (
        <>
          <div className="flex items-stretch gap-6 max-sm:flex-col max-sm:gap-3">
            <div
              className={`ss-counts flex-1 max-sm:!grid-cols-3 ${accepted > 0 ? '!grid-cols-6' : '!grid-cols-5'}`}
            >
              {SEVERITIES.map((s) => {
                const n =
                  data.summary[s.toLowerCase() as 'critical' | 'high' | 'medium' | 'low' | 'info'];
                return (
                  <button
                    key={s}
                    type="button"
                    className="!py-3.5 text-left"
                    aria-pressed={only === s}
                    aria-label={`${n} ${s}`}
                    disabled={n === 0 && !minimum && only !== s}
                    title={t(
                      only === s
                        ? 'audit.filter.clear'
                        : minimum
                          ? 'audit.filter.minimumHint'
                          : 'audit.filter.only',
                      { severity: s },
                    )}
                    onClick={() => setOnly(only === s ? null : s)}
                  >
                    <span className="flex flex-col items-start gap-1.5">
                      <b className={n === 0 ? 'text-ink-3' : only === s ? 'text-accent' : ''}>
                        {n}
                      </b>
                      <span className={`ss-sev ${SEV_CLASS[s]}`}>{s}</span>
                    </span>
                  </button>
                );
              })}
              {accepted > 0 && (
                <div className="!py-3.5 rounded-r-[10px] bg-ok-bg">
                  <span className="flex flex-col items-start gap-1.5">
                    <b className="text-ok">{accepted}</b>
                    <span className="ss-tag ok">
                      <ShieldCheck size={12} aria-hidden="true" />
                      {t('audit.acceptedCount')}
                    </span>
                  </span>
                </div>
              )}
            </div>
            <div className="ss-box flex w-[300px] flex-col max-sm:w-full justify-center gap-2 !py-3.5">
              <span className="text-[13px] text-ink-2">{t('audit.threshold.label')}</span>
              <Select
                value={data.summary.threshold}
                onChange={setThreshold}
                disabled={scanning}
                options={SEVERITIES.map((s) => ({
                  value: s,
                  label: t(
                    s === 'CRITICAL' ? 'audit.threshold.criticalOnly' : 'audit.threshold.andAbove',
                    { severity: s },
                  ),
                }))}
              />
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-3">
            <Select
              prefix={t('audit.filter.label')}
              ariaLabel={t('audit.filter.label')}
              value={minimum ? 'minimum' : 'exact'}
              onChange={(value) => setMinimum(value === 'minimum')}
              options={[
                { value: 'exact', label: t('audit.filter.exact') },
                { value: 'minimum', label: t('audit.filter.minimum') },
              ]}
            />
            {accepted > 0 && (
              <Checkbox
                size="sm"
                label={t('audit.filter.showAccepted')}
                checked={showAccepted}
                onChange={setShowAccepted}
              />
            )}
            <span className="text-[13px] text-ink-2" aria-live="polite">
              {t('audit.filter.counts', {
                visible: visibleCount,
                hidden: findingCount - visibleCount,
              })}
            </span>
          </div>

          {findingCount === 0 && results.length === 0 ? (
            <EmptyState
              icon={ShieldCheck}
              title={t(kind === 'agents' ? 'audit.empty.clean.agents' : 'audit.empty.clean.skills')}
              description={t('audit.empty.clean.hint', { threshold: data.summary.threshold })}
            />
          ) : (
            results.length > 0 && (
              <div className="ss-list">
                {results.map((r) => (
                  <ResultGroup
                    key={r.skillName}
                    result={r}
                    kind={kind}
                    only={only}
                    expanded={open.has(r.skillName)}
                    onToggle={() =>
                      setOpen((s) => {
                        const next = new Set(s);
                        if (!next.delete(r.skillName)) next.add(r.skillName);
                        return next;
                      })
                    }
                    busy={scanning || saving}
                    onIgnore={setIgnoring}
                    onAccept={(finding) => setAccepting({ result: r, finding })}
                    onUndo={(finding) => void accept(r, finding, false)}
                  />
                ))}
              </div>
            )
          )}

          <p className="flex flex-wrap items-center gap-x-4 gap-y-1.5 text-[13px] text-ink-2">
            {data.summary.passed > 0 && (
              <span className="ss-st ok">
                {t(
                  plural(
                    `audit.passed.${kind === 'agents' ? 'agents' : 'skills'}`,
                    data.summary.passed,
                  ),
                  { count: data.summary.passed },
                )}
              </span>
            )}
            {accepted > 0 && (
              <span className="ss-st ok">
                {t(plural('audit.acceptedSummary', accepted), { count: accepted })}
              </span>
            )}
            {(data.summary.scanErrors ?? 0) > 0 && (
              <span className="ss-st bad">
                {t(plural('audit.scanErrors', data.summary.scanErrors ?? 0), {
                  count: data.summary.scanErrors,
                })}
              </span>
            )}
          </p>
        </>
      )}

      {!data &&
        !scanning &&
        !error &&
        (installed === 0 ? (
          <EmptyState
            picture={<AuditPicture />}
            title={t(kind === 'agents' ? 'audit.empty.none.agents' : 'audit.empty.none.skills')}
            pictureText={t(
              kind === 'agents' ? 'audit.empty.none.hintAgents' : 'audit.empty.none.hintSkills',
            )}
          />
        ) : (
          <EmptyState
            picture={<AuditPicture />}
            title={t(
              kind === 'agents' ? 'audit.empty.notScanned.agents' : 'audit.empty.notScanned.skills',
            )}
            pictureText={t('audit.empty.notScanned.hint')}
            action={
              <Button variant="primary" onClick={() => scan()}>
                <ShieldCheck size={15} />
                {t('audit.scan')}
              </Button>
            }
          />
        ))}

      <ConfirmDialog
        open={ignoring !== null}
        variant="danger"
        title={t('audit.ignore.title')}
        message={t('audit.ignore.message', { rule: ignoring?.ruleId || ignoring?.pattern || '' })}
        confirmText={t('audit.ignore.confirm')}
        onCancel={() => setIgnoring(null)}
        onConfirm={() => {
          const f = ignoring;
          setIgnoring(null);
          if (f) void ignoreRule(f);
        }}
      />
      <ConfirmDialog
        open={accepting !== null}
        title={t('audit.accept.title')}
        message={
          accepting && (
            <div className="flex flex-col gap-3">
              <span>
                {t(
                  accepting.finding.acceptAnyChange
                    ? 'audit.accept.messageAnyChange'
                    : 'audit.accept.message',
                  {
                    name: accepting.result.skillName,
                    rule: accepting.finding.ruleId || accepting.finding.pattern,
                  },
                )}
              </span>
              <span className="font-semibold text-ink">{accepting.finding.message}</span>
              {accepting.finding.snippet && (
                <div
                  dir="ltr"
                  className="ss-code max-h-48 !overflow-y-auto !px-3.5 !py-2.5 !whitespace-pre-wrap [overflow-wrap:anywhere]"
                >
                  <span className="ln">{accepting.finding.line}</span>
                  {accepting.finding.snippet}
                </div>
              )}
              {/* A finding about the resource as a whole has "." for its file. */}
              {accepting.finding.file === '.' ? (
                <span>{t('audit.accept.wholeFolder', { name: accepting.result.skillName })}</span>
              ) : (
                <span dir="ltr" className="break-all font-mono text-[12px] text-ink-3">
                  {accepting.finding.file}:{acceptedLines(accepting.result, accepting.finding)}
                </span>
              )}
            </div>
          )
        }
        confirmText={t('audit.accept.confirm')}
        onCancel={() => setAccepting(null)}
        onConfirm={() => {
          const a = accepting;
          setAccepting(null);
          if (a) void accept(a.result, a.finding, true);
        }}
      />
    </div>
  );
}

/** A changed-file finding is turned off with the whole integrity check, and low analyzability not at all. */
const canIgnore = (f: AuditFinding) => {
  const rule = f.ruleId || f.pattern;
  return !!rule && !rule.startsWith('content-') && rule !== 'low-analyzability';
};

/** Where the findings are that share f's key: they are accepted together. */
const acceptedLines = (result: AuditResult, f: AuditFinding) =>
  [...new Set(result.findings.filter((x) => x.acceptKey === f.acceptKey).map((x) => x.line))].join(
    ', ',
  );

/** One resource with its findings. LOW and INFO stay collapsed unless the reader asks for them. */
function ResultGroup({
  result,
  kind,
  only,
  expanded,
  onToggle,
  busy,
  onIgnore,
  onAccept,
  onUndo,
}: {
  result: AuditResult;
  kind: Kind;
  only: Severity | null;
  expanded: boolean;
  onToggle: () => void;
  /** A scan or a save is running, so what the rows show may be about to change. */
  busy: boolean;
  onIgnore: (f: AuditFinding) => void;
  onAccept: (f: AuditFinding) => void;
  onUndo: (f: AuditFinding) => void;
}) {
  const t = useT();
  // A severity filter shows every match; otherwise LOW and INFO wait behind the expander and grow in under the rest.
  const major = displayAuditFindings(result.findings, null, false, !!only);
  const minor = result.findings.filter((f) => !major.includes(f));
  const accepted = result.findings.filter((f) => f.acknowledged).length;
  const row = (f: AuditFinding, i: number) => (
    <div
      key={`${f.file}:${f.line}:${i}`}
      className={`ss-r !items-start !py-3.5 max-sm:flex-wrap ${f.acknowledged ? 'bg-sunken/40' : ''}`}
    >
      <span className="w-[74px] shrink-0 pt-px">
        <span
          className={`ss-sev ${f.acknowledged ? '!bg-sunken !text-ink-3 line-through' : SEV_CLASS[f.severity]}`}
        >
          {f.severity}
        </span>
      </span>
      <div className={`flex min-w-0 flex-1 flex-col gap-2 ${f.acknowledged ? 'opacity-75' : ''}`}>
        <span className="text-[13.5px] font-semibold">{f.message}</span>
        {f.snippet && (
          <div className="ss-code max-w-full overflow-x-auto !px-3.5 !py-2.5">
            <span className="ln">{f.line}</span>
            {f.snippet}
          </div>
        )}
        {f.severityContext === 'python-inert' && (
          <span className="flex items-start gap-1.5 text-[12px] text-ink-2">
            <ArrowDown size={14} aria-hidden="true" className="mt-0.5 shrink-0" />
            {t('audit.severityContext.pythonInert')}
          </span>
        )}
        {f.acknowledged && (
          <span className="flex items-start gap-1.5 text-[12px] font-medium text-ok">
            <ShieldCheck size={14} aria-hidden="true" className="mt-0.5 shrink-0" />
            {t('audit.accepted')}
          </span>
        )}
        <span className="truncate font-mono text-[12px] text-ink-3" title={f.file}>
          {f.file}:{f.line}
          {(f.ruleId || f.pattern) && ` · ${t('audit.rule', { rule: f.ruleId || f.pattern })}`}
        </span>
        {!!f.relatedLocations?.length && <RelatedLocations locations={f.relatedLocations} />}
      </div>
      <div className="flex shrink-0 justify-end gap-1 max-sm:w-full">
        {f.acceptKey && (
          <Button
            variant="ghost"
            size="sm"
            // Not disabled: that would drop the keyboard focus on every accept and undo.
            aria-disabled={busy}
            className="aria-disabled:cursor-default aria-disabled:opacity-50"
            onClick={() => {
              if (!busy) (f.acknowledged ? onUndo : onAccept)(f);
            }}
          >
            {t(f.acknowledged ? 'audit.accept.undo' : 'audit.accept.button')}
          </Button>
        )}
        {canIgnore(f) && (
          <Button variant="ghost" size="sm" onClick={() => onIgnore(f)}>
            {t('audit.ignore.button')}
          </Button>
        )}
      </div>
    </div>
  );

  return (
    <>
      <div className="ss-gh !min-h-[46px]">
        <span className={`ss-cat sm ${kind === 'agents' ? 'agent' : 'skill'}`}>
          {kind === 'agents' ? <Bot size={14} /> : <Puzzle size={14} />}
        </span>
        <Link
          to={`/${kind === 'agents' ? 'agents' : 'skills'}/${encodeURIComponent(result.skillName)}`}
          className="truncate font-mono font-semibold"
        >
          {result.skillName}
        </Link>
        {result.skillName.startsWith('_') && <span className="ss-tag">tracked</span>}
        <span className="flex-1" />
        {(result.skippedFiles ?? 0) > 0 && (
          <span className="text-[12px] text-ink-2">
            {t(plural('audit.coverage', result.skippedFiles ?? 0), {
              skipped: result.skippedFiles ?? 0,
              binary: result.binaryFiles ?? 0,
              oversized: result.oversizedFiles ?? 0,
            })}
          </span>
        )}
        <span className="font-mono text-[12px] text-ink-3">
          {t('audit.risk', { score: result.riskScore })}
        </span>
        {result.isBlocked && <span className="ss-st bad">{t('audit.blocked')}</span>}
        {accepted > 0 && (
          <span className="ss-tag ok">
            {t(plural('audit.acceptedTag', accepted), { count: accepted })}
          </span>
        )}
      </div>
      {major.map(row)}
      {/* Keyed by the filter so a filter change swaps the rows at once instead of shrinking away a copy of them. */}
      <Reveal key={only ?? ''} open={expanded && minor.length > 0} className="ss-rv">
        {minor.map(row)}
      </Reveal>
      {minor.length > 0 && (
        <button
          type="button"
          className="ss-r w-full text-left text-[13px] text-ink-2"
          aria-expanded={expanded}
          onClick={onToggle}
        >
          <span className="ml-[74px]">
            {t(expanded ? 'audit.minor.hide' : plural('audit.minor.show', minor.length), {
              count: minor.length,
            })}
          </span>
        </button>
      )}
    </>
  );
}
