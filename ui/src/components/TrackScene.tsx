import { FileText, Folder, GitBranch, Github } from 'lucide-react';
import { useT } from '../i18n';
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

// 1: it crosses  2: it is here  3: GitHub has a new version  4: the update crosses  5: it is here
const WAITS = [620, 900, 520, 620, 0];
const SKILLS = ['react', 'vue', 'pdf'];
const AGENTS = ['reviewer.md', 'tester.md', 'writer.md'];
const LINE = 57;

/** What tracking a repo leaves in the source, and how each kind of install is updated. */
export default function TrackScene({ track, agents }: { track: boolean; agents: boolean }) {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS, String(track));
  const names = agents ? AGENTS : SKILLS;
  const fresh = track ? 1 : 0; // the one that gets a new version
  const item = (open = false) => (agents ? <FileText size={14} /> : <FolderMark open={open} />);
  const news = (on: boolean, tone: string) => (
    <Bit on={on} from="below">
      <span className={`ss-tag ${tone}`}>{t('install.url.demo.new')}</span>
    </Bit>
  );
  return (
    <Scene
      from="GitHub"
      to={t('install.url.demo.to')}
      caption={t(track ? 'install.url.demo.tracked' : 'install.url.demo.single', {
        name: names[0],
      })}
      box={box}
      onReplay={replay}
    >
      <div className="ss-ex-cols">
        <Card icon={<Github size={14} />} name={agents ? 'acme/agents' : 'acme/skills'}>
          {names.map((name, i) => (
            <Row
              key={name}
              icon={item()}
              name={name}
              end={news(step >= 3 && i === fresh, 'warn')}
            />
          ))}
        </Card>
        <Gap>
          <Rail on={track && step >= 1} y={LINE} />
          <Rail on={!track && step >= 1} y={LINE} dashed />
          <Token go={step === 1} there={step > 1} y={LINE}>
            {track || !agents ? <Folder size={14} /> : <FileText size={14} />}
          </Token>
          <OnLine y={LINE}>
            <Bit on={track && step >= 2} from="below" delay={0.12}>
              <span className="ss-ex-pill">git pull</span>
            </Bit>
            <Bit on={!track && step >= 2} from="below" delay={0.12}>
              <span className="ss-ex-pill">{t('install.url.demo.again')}</span>
            </Bit>
          </OnLine>
          <Token go={step === 4} there={step > 4} y={LINE} />
        </Gap>
        <Stack className="center">
          <Bit on={track && step >= 2}>
            <Card
              icon={<FolderMark open={track && step >= 2} />}
              name={agents ? '_acme-agents' : '_acme-skills'}
              end={
                <span className="ss-tag git inf">
                  <GitBranch size={11} />
                  .git
                </span>
              }
            >
              {names.map((name, i) => (
                <Row
                  key={name}
                  icon={item()}
                  name={name}
                  end={news(track && step >= 5 && i === fresh, 'ok')}
                />
              ))}
            </Card>
          </Bit>
          <Bit on={!track && step >= 2}>
            <div className="ss-ex-card">
              <Row
                icon={item(!track && step >= 2)}
                name={names[0]}
                end={news(!track && step >= 5, 'ok')}
              />
            </div>
          </Bit>
        </Stack>
      </div>
    </Scene>
  );
}
