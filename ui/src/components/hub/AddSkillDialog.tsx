import { useMemo, useRef, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../../api/client';
import type { DiscoveredSkill } from '../../api/client';
import { hubDrafts, hubRefs } from '../../api/hubDrafts';
import type { HubEntry, HubRefs } from '../../api/hubDrafts';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import Spinner from '../Spinner';
import { Checkbox, Select } from '../Input';
import { inHub, refOptions, skillSource } from './hubShared';
import { queryKeys } from '../../lib/queryKeys';
import { sourceSuggestions } from '../../lib/sourceSuggestions';
import { useSkillsQuery } from '../../hooks/useSharedQueries';
import SourceSuggestInput from '../SourceSuggestInput';
import { useT, plural } from '../../i18n';
import Tabs, { TabButton } from '../Tabs';

interface Props {
  hubName: string;
  /** What the hub already holds, so nothing is added twice. */
  entries: HubEntry[];
  onAdd: (data: HubEntry['data'][]) => void;
  /** Adds an empty row to fill in by hand. */
  onManual: () => void;
  onClose: () => void;
}

interface Found {
  /** What the user pasted. */
  source: string;
  refs: HubRefs;
  version: string;
  /** The pasted source at the chosen version; each skill's source starts from it. */
  root: string;
  skills: DiscoveredSkill[];
}

/** Adds skills from a Git URL, at a chosen version, or from what is installed here. */
export default function AddSkillDialog({ hubName, entries, onAdd, onManual, onClose }: Props) {
  const t = useT();
  const [tab, setTab] = useState<'url' | 'installed'>('url');
  const [url, setURL] = useState('');
  const [found, setFound] = useState<Found | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [picked, setPicked] = useState<string[]>([]);
  const [query, setQuery] = useState('');
  const [installedPicked, setInstalledPicked] = useState<string[]>([]);
  // A pick can start a find while another runs; only the latest one may show its result.
  const lookup = useRef(0);

  const { data: skillsData } = useSkillsQuery();
  // A hub lists git sources, so local folders are not offered.
  const usedSources = useMemo(
    () =>
      sourceSuggestions((skillsData?.resources ?? []).filter((r) => r.kind === 'skill')).filter(
        (s) => !s.local,
      ),
    [skillsData],
  );

  const candidates = useQuery({
    queryKey: queryKeys.hub.candidates,
    queryFn: () => hubDrafts.candidates(),
    enabled: tab === 'installed',
  });

  const foundSource = (skill: DiscoveredSkill) => skillSource(found!.root, skill.path);
  const addable = (skills: DiscoveredSkill[], root: string) =>
    skills.filter((s) => !inHub(entries, skillSource(root, s.path), '', s.name)).map((s) => s.path);

  /** `branch`: the one a source picked from the installed list was installed at; '' finds at the default. */
  async function find(source = url.trim(), branch = '') {
    if (!source) return;
    const id = ++lookup.current;
    setBusy(true);
    setError('');
    try {
      const [refs, discovered] = await Promise.all([
        hubRefs(source),
        branch ? null : api.discover(source),
      ]);
      // A source whose URL cannot pin a version is found at its default branch.
      const version = branch && refs.pinnable ? branch : refs.current;
      // A pasted GitLab or Bitbucket root has no marker between repo and path;
      // the server's rewrite keeps the skill paths joined onto it apart.
      const root = refs.pinnable ? ((await hubRefs(source, version)).source ?? source) : source;
      const skills = discovered?.skills ?? (await api.discover(root, version || undefined)).skills;
      if (id !== lookup.current) return;
      setFound({ source, refs, version, root, skills });
      setPicked(addable(skills, root));
    } catch (e) {
      if (id !== lookup.current) return;
      setFound(null);
      setError((e as Error).message);
    } finally {
      if (id === lookup.current) setBusy(false);
    }
  }

  async function changeVersion(version: string) {
    if (!found) return;
    const id = ++lookup.current;
    setBusy(true);
    setError('');
    try {
      const res = await hubRefs(found.source, version);
      const root = res.source ?? found.source;
      const discovered = await api.discover(root, version || undefined);
      if (id !== lookup.current) return;
      setFound({ ...found, version, root, skills: discovered.skills });
      setPicked(addable(discovered.skills, root));
    } catch (e) {
      if (id === lookup.current) setError((e as Error).message);
    } finally {
      if (id === lookup.current) setBusy(false);
    }
  }

  const shownCandidates = (candidates.data ?? []).filter((c) =>
    `${c.data.name ?? ''} ${c.id}`.toLowerCase().includes(query.toLowerCase()),
  );

  const count = tab === 'url' ? picked.length : installedPicked.length;
  const add = () => {
    if (tab === 'url' && found) {
      onAdd(
        found.skills
          .filter((s) => picked.includes(s.path))
          .map((s) => ({
            name: s.name,
            ...(s.description ? { description: s.description } : {}),
            source: foundSource(s),
          })),
      );
    } else {
      onAdd(
        (candidates.data ?? []).filter((c) => installedPicked.includes(c.id)).map((c) => c.data),
      );
    }
  };

  const toggle = (list: string[], id: string, on: boolean) =>
    on ? [...list, id] : list.filter((x) => x !== id);

  return (
    <DialogShell
      open
      onClose={onClose}
      maxWidth="xl"
      padding="none"
      ariaLabel={t('hubs.addSkill.title', { name: hubName })}
    >
      <DialogHeader title={t('hubs.addSkill.title', { name: hubName })} onClose={onClose} />
      <div className="db">
        <Tabs role="tablist" aria-label={t('hubs.addSkill.how')}>
          {(['url', 'installed'] as const).map((k) => (
            <TabButton key={k} on={tab === k} onClick={() => setTab(k)}>
              {t(k === 'url' ? 'hubs.addSkill.tab.url' : 'hubs.addSkill.tab.installed')}
            </TabButton>
          ))}
        </Tabs>

        {tab === 'url' ? (
          <>
            <form
              className="ss-fld"
              onSubmit={(e) => {
                e.preventDefault();
                void find();
              }}
            >
              <label htmlFor="hub-skill-url">{t('hubs.addSkill.url')}</label>
              <div className="flex gap-2">
                <span className="ss-inp min-w-0 flex-1 font-mono">
                  <SourceSuggestInput
                    id="hub-skill-url"
                    value={url}
                    placeholder="github.com/owner/repo"
                    suggestions={usedSources}
                    countLabel={(n) =>
                      t(n === 1 ? 'resources.count.skill' : 'resources.count.skills', { count: n })
                    }
                    onChange={(value) => {
                      // A lookup still running is for the text that was there before.
                      if (busy) {
                        lookup.current++;
                        setBusy(false);
                      }
                      setURL(value);
                    }}
                    onPick={(row) => {
                      setURL(row.value);
                      void find(row.value, row.branch);
                    }}
                  />
                </span>
                <Button type="submit" variant="secondary" disabled={!url.trim() || busy}>
                  {t('hubs.addSkill.find')}
                </Button>
              </div>
              <span className="hp">{t('hubs.addSkill.urlHint')}</span>
            </form>

            {error && (
              <div role="alert" className="ss-note bad">
                <span className="flex-1 break-words">{error}</span>
              </div>
            )}
            {busy && (
              <div className="flex items-center gap-2 text-[13px] text-ink-2">
                <Spinner size="sm" />
                {t('hubs.browse.loading')}
              </div>
            )}

            {found && (
              <>
                <div className="ss-fld">
                  <Select
                    label={t('hubs.view.version')}
                    className="w-full"
                    value={found.version}
                    onChange={(v) => void changeVersion(v)}
                    options={refOptions(t, found.refs, found.version)}
                    disabled={busy || !found.refs.pinnable}
                  />
                  <span className="hp">
                    {found.refs.pinnable ? t('hubs.addSkill.versionHint') : t('hubs.ref.fixed')}
                  </span>
                </div>

                <div className="flex flex-col gap-2">
                  <div className="flex items-center gap-2">
                    <span className="text-[13px] font-semibold">
                      {t(plural('hubs.addSkill.found', found.skills.length), {
                        count: found.skills.length,
                      })}
                    </span>
                    {found.skills.length > 1 && (
                      <Button
                        variant="link"
                        onClick={() => setPicked(addable(found.skills, found.root))}
                      >
                        {t('hubs.addSkill.selectAll')}
                      </Button>
                    )}
                  </div>
                  {found.skills.length > 0 && (
                    <div className="ss-list max-h-72 overflow-auto">
                      {found.skills.map((s) => {
                        const already = inHub(entries, foundSource(s), '', s.name);
                        return (
                          <div
                            key={s.path}
                            className={`ss-r !min-h-11 !items-start ${already ? 'dim' : ''}`}
                          >
                            <Checkbox
                              label={s.name}
                              hideLabel
                              checked={picked.includes(s.path)}
                              disabled={already}
                              onChange={(on) => setPicked((l) => toggle(l, s.path, on))}
                            />
                            <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                              <span className="nm m font-mono">{s.name}</span>
                              {s.description && (
                                <span className="text-[12.5px] text-ink-2">{s.description}</span>
                              )}
                            </span>
                            {already && (
                              <span className="whitespace-nowrap text-xs text-ink-3">
                                {t('hubs.addSkill.inHub')}
                              </span>
                            )}
                          </div>
                        );
                      })}
                    </div>
                  )}
                </div>
              </>
            )}
          </>
        ) : (
          <>
            <span className="ss-inp">
              <input
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder={t('hubBuilder.filter')}
                aria-label={t('hubBuilder.filter')}
              />
            </span>
            {candidates.isPending && <Spinner size="sm" />}
            {candidates.isError && (
              <div className="ss-note bad">
                <span className="flex-1">{(candidates.error as Error).message}</span>
              </div>
            )}
            {candidates.data?.length === 0 && (
              <p className="text-[13px] text-ink-2">{t('hubBuilder.noInstalled')}</p>
            )}
            {shownCandidates.length > 0 && (
              <div className="ss-list max-h-80 overflow-auto">
                {shownCandidates.map((c) => {
                  const already = inHub(
                    entries,
                    c.data.source ?? '',
                    c.data.skill ?? '',
                    c.data.name ?? '',
                  );
                  return (
                    <div
                      key={c.id}
                      className={`ss-r !min-h-11 !items-start ${already ? 'dim' : ''}`}
                    >
                      <Checkbox
                        label={c.data.name || c.id}
                        hideLabel
                        checked={installedPicked.includes(c.id)}
                        disabled={already}
                        onChange={(on) => setInstalledPicked((l) => toggle(l, c.id, on))}
                      />
                      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                        <span className="nm m font-mono">{c.data.name || c.id}</span>
                        <span
                          dir="ltr"
                          className="truncate font-mono text-[11.5px] text-ink-3 rtl:text-right"
                        >
                          {c.data.source || c.id}
                        </span>
                      </span>
                      {already && (
                        <span className="whitespace-nowrap text-xs text-ink-3">
                          {t('hubs.addSkill.inHub')}
                        </span>
                      )}
                    </div>
                  );
                })}
              </div>
            )}
          </>
        )}
      </div>
      <div className="df">
        <Button
          variant="link"
          className="mr-auto !text-ink-2 underline underline-offset-4"
          onClick={onManual}
        >
          {t('hubs.addSkill.manual')}
        </Button>
        <Button variant="secondary" onClick={onClose}>
          {t('common.cancel')}
        </Button>
        <Button onClick={add} disabled={count === 0 || busy}>
          {t('hubs.addSkill.add', { count })}
        </Button>
      </div>
    </DialogShell>
  );
}
