import {
  type CSSProperties,
  Fragment,
  type MouseEvent,
  useCallback,
  useMemo,
  useRef,
  useState,
} from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  AlertTriangle,
  ArrowUpRight,
  CheckCircle2,
  CircleDashed,
  FileText,
  Info,
  Pencil,
  RefreshCw,
  XCircle,
} from 'lucide-react';
import { api, type DoctorCheck, type DuplicateSet } from '../api/client';
import { joinList } from '../components/targets/targetView';
import Button from '../components/Button';
import CopyButton from '../components/CopyButton';
import { PathOverlapItems } from '../components/sync/PathOverlapNotice';
import PageHeader from '../components/PageHeader';
import Skeleton, { PageSkeleton } from '../components/Skeleton';
import { useAppContext } from '../context/AppContext';
import { useI18n, useT, plural } from '../i18n';
import { setKey, skillLabel } from '../lib/duplicates';
import { shortenHome } from '../lib/paths';
import { queryKeys, staleTimes } from '../lib/queryKeys';
import { SettingsTabs } from './SettingsPage';
import { useOverviewQuery, useSkillsQuery } from '../hooks/useSharedQueries';
import { resourceHref } from '../lib/resourceNames';
import { segSlide } from '../lib/segSlide';
import { useUpdatePolicy } from '../hooks/useUpdatePolicy';
import { useStuck } from '../hooks/useStuck';
import { doctorFromChecks, doctorWithUpdatePolicy, withStreamedCheck } from '../lib/doctorUpdates';
import {
  DOCTOR_CATEGORIES,
  doctorCategory,
  findingsByFile,
  groupDoctorChecks,
  type DoctorFilter,
  type DoctorGroup,
  skillForFile,
  problemCount,
} from '../lib/doctorGroups';

const FILTERS: DoctorFilter[] = ['all', 'error', 'warning', 'pass'];
const ICON = {
  pass: CheckCircle2,
  warning: AlertTriangle,
  error: XCircle,
  info: Info,
  pending: CircleDashed,
} as const;
const TONE = {
  pass: 'text-ok',
  warning: 'text-warn',
  error: 'text-bad',
  info: 'text-accent',
  pending: 'text-ink-3',
} as const;
/** The `.ss-st` tone for each status. */
const ST = { pass: 'ok', warning: 'warn', error: 'bad', info: 'off', pending: 'off' } as const;

/** Check names come from the CLI; a missing translation still reads as a phrase. */
const checkLabel = (name: string) => name.replace(/_/g, ' ').replace(/^./, (c) => c.toUpperCase());

export default function DoctorPage() {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const [filter, setFilter] = useState<DoctorFilter>('all');
  // The check the user picked; until then, the first problem found.
  const [picked, setPicked] = useState<string | null>(null);
  // On narrow screens the selected check opens in place; tapping it again closes it until another is selected.
  const [closed, setClosed] = useState<string | null>(null);
  const detailRef = useRef<HTMLElement>(null);
  // Checks already found while the first run is still going.
  const [streamed, setStreamed] = useState<DoctorCheck[]>([]);
  // The filter bar sticks to the top; its height places the panes and the file heads under it.
  const [sentinel, stuck] = useStuck();
  const [barHeight, setBarHeight] = useState(0);
  const bar = useCallback((el: HTMLElement | null) => {
    if (!el || typeof ResizeObserver === 'undefined') return;
    const ro = new ResizeObserver(() => setBarHeight(el.offsetHeight));
    ro.observe(el);
    return () => ro.disconnect();
  }, []);

  const overview = useOverviewQuery();
  const policy = useUpdatePolicy();
  const {
    data: rawData,
    isPending,
    error,
    isFetching,
    refetch,
  } = useQuery({
    queryKey: queryKeys.doctor,
    queryFn: ({ signal }) => {
      setStreamed([]);
      return api.doctorStream(
        (check) => setStreamed((prev) => withStreamedCheck(prev, check)),
        signal,
      );
    },
    staleTime: staleTimes.doctor,
  });
  const shown = useMemo(
    () => rawData ?? (streamed.length > 0 ? doctorFromChecks(streamed) : undefined),
    [rawData, streamed],
  );
  const data = useMemo(
    () => shown && doctorWithUpdatePolicy(shown, policy.data?.enabled === true),
    [shown, policy.data?.enabled],
  );

  // Counted per check name, so one check reporting ten broken links counts once, as it shows once.
  const counts = useMemo(() => {
    const checks = data?.checks ?? [];
    const settled = checks.filter((c) => c.status !== 'pending');
    return Object.fromEntries(
      FILTERS.map((f) => [f, groupDoctorChecks(f === 'all' ? checks : settled, f).length]),
    ) as Record<DoctorFilter, number>;
  }, [data]);
  const visible = useMemo(() => groupDoctorChecks(data?.checks ?? [], filter), [data, filter]);
  const selected =
    visible.find((g) => g.name === picked) ??
    visible.find((g) => g.status === 'error') ??
    visible.find((g) => g.status === 'warning') ??
    visible[0];

  const report = useMemo(
    () =>
      (data?.checks ?? [])
        .map((c) =>
          [
            `[${c.status}] ${checkLabel(c.name)}: ${c.message}`,
            ...(c.details ?? []).map((d) => `  ${d}`),
          ].join('\n'),
        )
        .join('\n'),
    [data],
  );

  const pick = (name: string, row: HTMLElement) => {
    if (name === selected?.name) {
      setClosed((was) => (was === name ? null : name));
      return;
    }
    setPicked(name);
    setClosed(null);
    const pane = detailRef.current;
    if (pane?.offsetParent) {
      // Scrolled past the top of a long detail: bring the new one's start into view.
      if (pane.getBoundingClientRect().top < barHeight) pane.scrollIntoView({ block: 'start' });
    } else {
      // On narrow screens a long detail closing above the row can push it out of view.
      requestAnimationFrame(() => row.scrollIntoView({ block: 'nearest' }));
    }
  };

  const header = (
    <>
      <PageHeader
        className="!mb-0"
        title={t('layout.nav.settings')}
        subtitle={`${t(isProjectMode ? 'app.project' : 'app.global')}${overview.data?.configDir ? ` · ${shortenHome(overview.data.configDir)}` : ''}`}
      />
      <SettingsTabs current="doctor" />
    </>
  );

  if (isPending && !data)
    return (
      <div className="ss-wrap animate-page-in">
        {header}
        <PageSkeleton />
      </div>
    );
  if (error) {
    return (
      <div className="ss-wrap animate-page-in">
        {header}
        <div className="ss-note bad">
          <span className="flex-1">{t('doctor.error.failedToLoad', { error: error.message })}</span>
        </div>
      </div>
    );
  }

  return (
    <div className="ss-wrap animate-page-in">
      {header}

      <div ref={sentinel} aria-hidden className="-mb-7 h-0" />
      <div
        ref={bar}
        className={`ss-stickbar -my-3 flex flex-wrap items-center justify-between gap-3 ${stuck ? 'stuck' : ''}`}
      >
        <div
          ref={segSlide}
          className="ss-seg"
          role="radiogroup"
          aria-label={t('doctor.filter.all')}
        >
          {FILTERS.map((f) => (
            <button
              key={f}
              type="button"
              role="radio"
              aria-checked={filter === f}
              className={filter === f ? 'on' : ''}
              disabled={counts[f] === 0 && f !== 'all' && f !== filter}
              onClick={() => setFilter(f)}
            >
              {t(`doctor.filter.${f}`)}
              <span className="ss-cnt">{counts[f]}</span>
            </button>
          ))}
        </div>
        <div className="flex items-center gap-2">
          <CopyButton
            unstyled
            value={report}
            size={14}
            className="ss-btn sm"
            title={t('doctor.copyReport')}
            label={t('doctor.copyReport')}
            copiedLabel={t('doctor.copied')}
          />
          <Button variant="secondary" size="sm" onClick={() => refetch()} loading={isFetching}>
            <RefreshCw size={14} />
            {t('doctor.recheck')}
          </Button>
        </div>
      </div>

      {/* The page scrolls as one; on wide screens both panes stay in view under the filter bar, and the
          list scrolls on its own when taller. The list leaves 56px below it, more than the page's bottom
          padding: a list reaching into that padding could not stay stuck once the page is scrolled to the end. */}
      <div
        className="flex flex-col gap-5 lg:flex-row lg:items-start"
        style={{ '--stick': `${barHeight}px` } as CSSProperties}
      >
        <nav
          aria-label={t('doctor.checks')}
          className="ss-list px-1.5 pb-1.5 [scrollbar-width:none] max-lg:overflow-clip lg:sticky lg:top-[calc(var(--stick)+16px)] lg:max-h-[calc(100vh-var(--stick)-72px)] lg:w-[280px] lg:shrink-0 lg:overflow-y-auto [&::-webkit-scrollbar]:hidden"
        >
          {visible.length === 0 && !isPending && (
            <p className="px-4 py-8 text-center text-[13px] text-ink-3">
              {t('doctor.filter.noMatch')}
            </p>
          )}
          {DOCTOR_CATEGORIES.map((category) => {
            const inCategory = visible.filter((g) => doctorCategory(g.name) === category);
            if (inCategory.length === 0) return null;
            return (
              <Fragment key={category}>
                {/* Labelled like the sidebar's groups, so the only grey rows are the hovered and the current check.
                    The list has no top padding: a label stuck under padding would let rows show above it.
                    A stuck label's last 8px fade, so the row passing under it fades out instead of being cut. */}
                <div className="ss-nvg flex items-center pb-2.5 first:!pt-3 lg:sticky lg:top-0 lg:z-[2] lg:-mx-1.5 lg:bg-[linear-gradient(var(--surface)_calc(100%-8px),transparent)] lg:px-4 lg:pb-3">
                  <span className="flex-1">{t(`doctor.group.${category}`)}</span>
                  <span>{inCategory.length}</span>
                </div>
                {inCategory.map((group) => {
                  const on = group === selected;
                  return (
                    <Fragment key={group.name}>
                      <CheckRow
                        group={group}
                        on={on}
                        onClick={(e) => pick(group.name, e.currentTarget)}
                      />
                      {on && closed !== group.name && (
                        <div className="ss-list stick my-1 lg:hidden">
                          <CheckDetail group={group} inline />
                        </div>
                      )}
                    </Fragment>
                  );
                })}
              </Fragment>
            );
          })}
          {/* A named pending row already shows what is still running. */}
          {isPending && !data?.checks.some((c) => c.status === 'pending') && (
            <div className="ss-nv" aria-hidden="true">
              <Skeleton className="h-4 w-4 shrink-0" />
              <Skeleton className="h-4 flex-1" />
            </div>
          )}
        </nav>

        {selected && (
          <article
            ref={detailRef}
            aria-label={t(`doctor.check.${selected.name}`, {}, checkLabel(selected.name))}
            className="ss-list stick hidden min-w-0 flex-1 scroll-mt-[calc(var(--stick)+16px)] lg:sticky lg:top-[calc(var(--stick)+16px)] lg:block"
          >
            <CheckDetail group={selected} />
          </article>
        )}
      </div>
    </div>
  );
}

function CheckRow({
  group,
  on,
  onClick,
}: {
  group: DoctorGroup;
  on: boolean;
  onClick: (e: MouseEvent<HTMLButtonElement>) => void;
}) {
  const t = useT();
  const Icon = ICON[group.status];
  const problems = problemCount(group);
  const problem = problems > 0;
  // A sidebar item, not a list row: this list picks one check to show, like the sidebar picks a page,
  // and the blue of a selected list row means rows checked to act on.
  return (
    <button
      type="button"
      className={`ss-nv w-full scroll-my-6 text-left max-lg:scroll-mt-[calc(var(--stick)+16px)] ${on ? 'on' : ''}`}
      aria-current={on || undefined}
      onClick={onClick}
    >
      <Icon size={15} className={`shrink-0 ${TONE[group.status]}`} />
      <span
        className={`min-w-0 flex-1 truncate text-[13px] ${problem || on ? 'font-semibold text-ink' : 'text-ink-2'}`}
      >
        {t(`doctor.check.${group.name}`, {}, checkLabel(group.name))}
      </span>
      {problems > 1 && <span className="ss-cnt">{problems}</span>}
    </button>
  );
}

/**
 * Everything doctor reported under one check name: its findings by file, then its other results.
 * Opened in place under its row, it leaves out the name the row already shows.
 */
function CheckDetail({ group, inline = false }: { group: DoctorGroup; inline?: boolean }) {
  const t = useT();
  const Icon = ICON[group.status];
  const { files, others } = findingsByFile(group.checks);
  // Doctor names a file by its skill's folder; the skill list says where that folder ends.
  // Installed-twice sets come with the skill list, which knows whether the copies differ.
  const dupCheck = group.name === 'duplicate_installs' && group.status === 'warning';
  const { data: skillList } = useSkillsQuery({ enabled: files.length > 0 || dupCheck });
  const skills = (skillList?.resources ?? []).filter((r) => r.kind === 'skill');
  const duplicates = dupCheck ? (skillList?.duplicates ?? []) : [];
  const rules = [...new Set(files.flatMap((f) => f.findings.map((x) => x.rule)))];
  const single = group.checks.length === 1 ? group.checks[0] : null;
  const counts = (['error', 'warning'] as const)
    .map((status) => {
      const n = group.checks.filter((c) => c.status === status).length;
      return (
        n > 0 &&
        t(plural(`doctor.summary.${status === 'error' ? 'errors' : 'warnings'}`, n), { count: n })
      );
    })
    .filter(Boolean)
    .join(', ');
  const message = (check: DoctorCheck) =>
    check.status === 'pending'
      ? t('update.check.checking')
      : // One detail line per set of copies; the Go message is English.
        check.name === 'duplicate_installs' && check.details?.length
        ? t(plural('doctor.duplicates.summary', check.details.length), {
            count: check.details.length,
          })
        : check.overlaps?.length
          ? t(plural('doctor.overlap.summary', scannerCount(check.overlaps)), {
              count: scannerCount(check.overlaps),
            })
          : check.message;
  // One check speaks for itself; several are summed up, and listed one by one below.
  const summary = single && files.length === 0 ? message(single) : counts;

  return (
    <>
      <div className={`flex items-start gap-3 px-4 py-3.5 ${inline ? 'pl-11' : ''}`}>
        {!inline && <Icon size={16} className={`mt-0.5 shrink-0 ${TONE[group.status]}`} />}
        <div className="flex min-w-0 flex-1 flex-col gap-1">
          {(!inline || rules.length > 0) && (
            <div className="flex flex-wrap items-center gap-2">
              {!inline && (
                <h2 className="ss-h2">
                  {t(`doctor.check.${group.name}`, {}, checkLabel(group.name))}
                </h2>
              )}
              {rules.map((rule) => (
                <span key={rule} className="ss-tag">
                  {rule}
                </span>
              ))}
            </div>
          )}
          {summary && <p className="text-[13px] break-words text-ink-2">{summary}</p>}
        </div>
        {duplicates.length > 0 && (
          <Link to="/skills?dedupe=1" className="ss-btn sm shrink-0">
            {t('duplicates.choose')}
          </Link>
        )}
      </div>

      {files.map((file) => {
        const skill = skillForFile(file.path, skills);
        return (
          <Fragment key={file.path}>
            <div className="ss-gh group/fh sticky top-[var(--stick,0px)] z-[2]">
              <FileText size={14} className="shrink-0 text-ink-3" />
              <span className="min-w-0 flex-1 font-mono text-[12.5px] break-all">
                {skill ? (
                  <>
                    <b className="font-semibold">{skill.relPath}</b>
                    <span className="text-ink-3">{file.path.slice(skill.relPath.length)}</span>
                  </>
                ) : (
                  file.path
                )}
              </span>
              <span className="ss-cnt">{file.findings.length}</span>
              {skill && (
                <Link
                  to={resourceHref(skill)}
                  // Shown while the pointer is over the file's head or its findings; a keyboard focus or a
                  // touch screen always shows it.
                  className="ss-btn sm shrink-0 opacity-0 transition-opacity group-hover/fh:opacity-100 focus-visible:opacity-100 [.ss-gh:has(+div:hover)_&]:opacity-100 [@media(hover:none)]:opacity-100"
                >
                  {t('resources.tree.pane.openSkill')}
                  <ArrowUpRight size={14} />
                </Link>
              )}
            </div>
            {/* Its findings in one box, so hovering any of them counts as hovering the file. */}
            <div>
              {file.findings.map((finding, i) => {
                const StatusIcon = ICON[finding.status];
                return (
                  <div
                    key={`${finding.line}-${i}`}
                    className="ss-r !min-h-0 !items-start !py-2 text-[13px]"
                  >
                    <StatusIcon
                      size={13}
                      role="img"
                      className={`mt-0.5 shrink-0 ${TONE[finding.status]}`}
                      aria-label={t(
                        `doctor.filter.${finding.status === 'error' ? 'error' : 'warning'}`,
                      )}
                    />
                    <span className="w-10 shrink-0 text-right font-mono text-[12px] text-ink-3">
                      {finding.line}
                    </span>
                    <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                      <span className="font-mono text-[12.5px] break-all text-ink-2">
                        {finding.text}
                      </span>
                      {finding.snippet && (
                        <span
                          className="truncate font-mono text-[12px] text-ink-3"
                          title={finding.snippet}
                        >
                          {finding.snippet.trim()}
                        </span>
                      )}
                    </span>
                  </div>
                );
              })}
            </div>
          </Fragment>
        );
      })}

      {others.map((check, i) => {
        // Overlaps word their detail lines and suggestions in the dashboard's language.
        const overlaps = check.overlaps ?? [];
        const details = (check.details ?? []).slice(
          0,
          (check.details?.length ?? 0) - overlaps.length,
        );
        // Without a fix of their own for every overlap, the CLI's suggestions stay.
        const fixed = overlaps.length > 0 && overlaps.every((o) => o.turn_off_skills || o.skip_var);
        const suggestions = fixed ? [] : (check.suggestions ?? []);
        const showMessage = !single;
        if (
          !showMessage &&
          details.length === 0 &&
          suggestions.length === 0 &&
          overlaps.length === 0 &&
          check.name !== 'skillignore'
        )
          return null;
        return (
          <div
            key={`${check.message}-${i}`}
            className="flex flex-col gap-3 border-t border-line-soft px-4 py-3.5 pl-11"
          >
            {showMessage && (
              <span className={`ss-st wrap ${ST[check.status]}`}>{message(check)}</span>
            )}
            {overlaps.length > 0 && <PathOverlapItems items={overlaps} />}
            {check.name === 'duplicate_installs' && duplicates.length > 0 ? (
              <DuplicateDetails sets={duplicates} />
            ) : (
              details.length > 0 && <DetailList name={check.name} details={details} />
            )}
            {check.name === 'skillignore' && (
              <Link to="/config?tab=skillignore" className="ss-btn sm self-start">
                <Pencil size={14} />
                {t('sync.ignored.edit')}
              </Link>
            )}
            {suggestions.length > 0 && (
              <div className="flex flex-col gap-1.5">
                <span className="text-[12px] font-semibold text-ink-3">
                  {t('doctor.suggestions')}
                </span>
                <ul className="flex flex-col gap-1 text-[13px] text-ink-2">
                  {suggestions.map((s) => (
                    <li key={s}>→ {s}</li>
                  ))}
                </ul>
              </div>
            )}
          </div>
        );
      })}
    </>
  );
}

/** Each skill installed more than once, under the repo it came from. */
function DuplicateDetails({ sets }: { sets: DuplicateSet[] }) {
  const t = useT();
  const { locale } = useI18n();
  const repos = [...new Set(sets.map((s) => s.repo))];
  return (
    <div className="flex flex-col gap-3">
      {repos.map((repo) => {
        const list = sets.filter((s) => s.repo === repo);
        const twice = list.every((s) => s.copies.length === 2);
        return (
          <div key={repo} className="flex flex-col gap-1.5">
            <span className="text-[12px] font-semibold text-ink-3">
              {t(twice ? 'doctor.duplicates.twice' : 'doctor.duplicates.more', { repo })}
            </span>
            <ul className="flex flex-col gap-1.5">
              {list.map((s) => (
                <li key={setKey(s)} className="flex flex-wrap items-center gap-x-2 gap-y-1">
                  <span className="w-[110px] shrink-0 truncate font-mono text-[12.5px] font-semibold text-ink">
                    {skillLabel(s)}
                  </span>
                  <span className="font-mono text-[12.5px] text-ink-2">
                    {joinList(
                      s.copies.map((c) => c.relPath),
                      locale,
                    )}
                  </span>
                  {s.differ && <span className="ss-tag warn">{t('duplicates.differ')}</span>}
                </li>
              ))}
            </ul>
          </div>
        );
      })}
    </div>
  );
}

function DetailList({ name, details }: { name: string; details: string[] }) {
  const t = useT();
  // The skillignore check packs two lists into one array, separated by "---".
  const sep = details.indexOf('---');
  if (name === 'skillignore' && sep !== -1) {
    const groups: [string, string[]][] = [
      [t('doctor.skillignore.patterns'), details.slice(0, sep)],
      [t('doctor.skillignore.ignoredSkills'), details.slice(sep + 1)],
    ];
    return (
      <div className="flex flex-col gap-3">
        {groups
          .filter(([, items]) => items.length > 0)
          .map(([title, items]) => (
            <div key={title} className="flex flex-col gap-1.5">
              <span className="text-[12px] font-semibold text-ink-3">{title}</span>
              <div className="flex flex-wrap gap-1.5">
                {items.map((item) => (
                  <span key={item} className="ss-tag font-mono">
                    {item}
                  </span>
                ))}
              </div>
            </div>
          ))}
      </div>
    );
  }
  return (
    <ul className="flex flex-col gap-1 text-[13px] break-words text-ink-2">
      {details.map((d) => (
        <li key={d}>· {d}</li>
      ))}
    </ul>
  );
}

/** Targets that read another target's folder, each counted once. */
function scannerCount(overlaps: { scanner?: string }[]) {
  return new Set(overlaps.map((o) => o.scanner)).size;
}
