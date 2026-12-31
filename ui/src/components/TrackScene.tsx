import { FileText, Folder, FolderGit2, Github } from 'lucide-react';
import type { DiscoveredSkill } from '../api/client';
import { useT } from '../i18n';
import { fileName } from '../lib/paths';
import { tracked, type SourceRepo } from '../lib/sourceRepo';
import {
  Bit,
  Card,
  FolderMark,
  Gap,
  OnLine,
  Rail,
  Row,
  Scene,
  Stack,
  Token,
} from './explain/Explain';
import { useSteps } from './explain/useSteps';

// 1: it crosses  2: it is here  3: the repo has a new version  4: the update crosses  5: it is here
const WAITS = [620, 900, 520, 620, 0];
const LINE = 57;
/** Rows on a side. The line meets the middle of three, so a longer list ends in a count. */
const ROWS = 3;
const EXAMPLE = { host: 'GitHub', repo: 'acme/skills', folder: '_acme-skills' };
const AGENT_EXAMPLE = { host: 'GitHub', repo: 'acme/agents', folder: '_acme-agents' };
const example = (names: string[]) => names.map((name) => ({ name, path: name }));
const SKILLS = example(['react', 'vue', 'pdf']);
const AGENTS = example(['reviewer.md', 'tester.md', 'writer.md']);

type Item = Pick<DiscoveredSkill, 'name' | 'path'>;

/** A switched choice or a list that arrives plays it again; a list dropped by an edit only rests. */
const startAt = (before: string, now: string) =>
  now.endsWith('found') || before.split(' ')[0] !== now.split(' ')[0] ? 0 : WAITS.length;

/**
 * What tracking a repo leaves in the source, and how each kind of install is updated. It draws the
 * repo that is typed and what was found in it, and an example while there is no repo yet.
 */
export default function TrackScene({
  track,
  agents,
  repo,
  found,
  picked,
  finding,
  into,
  name,
}: {
  track: boolean;
  agents: boolean;
  /** The repo that is typed; null draws the example */
  repo: SourceRepo | null;
  /** What the repo holds; null until it was looked up */
  found: Item[] | null;
  /** The ones to install when the repo is not tracked */
  picked: Item[];
  finding: boolean;
  into: string;
  /** The name typed for the install; '' keeps its own */
  name: string;
}) {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS, `${track} ${found ? 'found' : ''}`, startAt);
  const { host, repo: repoName, folder } = repo ?? (agents ? AGENT_EXAMPLE : EXAMPLE);
  // Null is a repo nobody looked into yet.
  const items = repo ? found : agents ? AGENTS : SKILLS;
  const chosen = repo ? picked : (items ?? []).slice(0, 1);
  // Without tracking, nothing is installed until something is picked from what was found.
  const goes = track || chosen.length > 0;
  // The one that gets a new version; one that is installed, so both sides show it.
  const fresh = track ? (items?.[1] ?? items?.[0]) : chosen[0];
  // A short list keeps its order. In a long one, the chosen come first, or they may not show.
  const crosses = new Set(chosen);
  const there =
    items && !track && items.length > ROWS
      ? [...chosen, ...items.filter((i) => !crosses.has(i))]
      : items;

  // An agent keeps its file name, whatever name is typed.
  const label = (item: Item) => (agents ? fileName(item.path) : item.name);
  const renamed = (item: Item) => (name && !agents && chosen.length === 1 ? name : label(item));
  const icon = (open = false) => (agents ? <FileText size={14} /> : <FolderMark open={open} />);
  const news = (on: boolean, tone: string) => (
    <Bit on={on} from="below">
      <span className={`ss-tag ${tone}`}>{t('install.url.demo.new')}</span>
    </Bit>
  );
  const blanks = Array.from({ length: ROWS }, (_, i) => (
    <div key={i} className="ss-ex-row">
      {icon()}
      <span className="ss-ex-blank animate-skeleton motion-reduce:!animate-none" />
    </div>
  ));
  const rows = (
    list: Item[],
    text: (item: Item) => string,
    isNew: boolean,
    tone: string,
    open = false,
  ) => {
    const shown = list.length > ROWS ? list.slice(0, ROWS - 1) : list;
    return (
      <>
        {shown.map((item) => (
          <Row
            key={item.path}
            icon={icon(open)}
            name={text(item)}
            end={item.path === fresh?.path && news(isNew, tone)}
          />
        ))}
        {list.length > shown.length && (
          <Row icon={<span className="w-4 flex-none" />} name={`+${list.length - shown.length}`} />
        )}
      </>
    );
  };
  const here = step >= 2;
  // Blank rows read as loading, so they show only while it looks; before that it says how to start.
  const ask = t('install.url.demo.ask', {
    action: t(agents ? 'install.url.findAgents' : 'install.url.findSkills'),
  });
  const whole = (isNew: boolean, tone: string) => (
    <Row
      icon={<FolderMark open={false} />}
      name={t('install.trackedPart.wholeRepo')}
      end={news(isNew, tone)}
    />
  );
  const caption = track
    ? t('install.url.demo.tracked')
    : !items && !finding
      ? ask
      : chosen.length === 1
        ? t('install.url.demo.single', { name: renamed(chosen[0]) })
        : t('install.url.demo.picked');
  return (
    <Scene
      from={<span className="block truncate">{host}</span>}
      to={
        <span className="block truncate">
          {t('install.url.demo.to')}
          {into && <span className="font-mono">/{into}</span>}
        </span>
      }
      caption={caption}
      box={box}
      onReplay={replay}
    >
      <div className="ss-ex-cols">
        <Card
          icon={host === 'GitHub' ? <Github size={14} /> : <FolderGit2 size={14} />}
          name={repoName}
          className="ss-ex-live full"
        >
          {there ? (
            rows(there, label, goes && step >= 3, 'warn')
          ) : track ? (
            whole(step >= 3, 'warn')
          ) : finding ? (
            blanks
          ) : (
            <p className="ss-ex-ask" dir="auto">
              {ask}
            </p>
          )}
        </Card>
        <Gap>
          <Rail on={track && step >= 1} y={LINE} />
          <Rail on={!track && goes && step >= 1} y={LINE} dashed />
          <Token go={goes && step === 1} there={step > 1} y={LINE}>
            {track || !agents ? <Folder size={14} /> : <FileText size={14} />}
          </Token>
          <OnLine y={LINE}>
            <Bit on={track && here} from="below" delay={0.12}>
              <span className="ss-ex-pill">git pull</span>
            </Bit>
            <Bit on={!track && goes && here} from="below" delay={0.12}>
              <span className="ss-ex-pill">{t('install.url.demo.again')}</span>
            </Bit>
          </OnLine>
          <Token go={goes && step === 4} there={step > 4} y={LINE} />
        </Gap>
        <Stack className="center">
          <Bit on={track && here}>
            <Card
              icon={<FolderMark open={here} />}
              name={name ? tracked(name) : folder}
              className="ss-ex-live full"
              end={<span className="ss-tag git inf">.git</span>}
            >
              {items ? rows(items, label, step >= 5, 'ok') : whole(step >= 5, 'ok')}
            </Card>
          </Bit>
          <Bit on={!track && goes && here}>
            <div className="ss-ex-card ss-ex-live">
              {rows(chosen, renamed, step >= 5, 'ok', here)}
            </div>
          </Bit>
        </Stack>
      </div>
    </Scene>
  );
}
