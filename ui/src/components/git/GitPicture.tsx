import type { ReactNode } from 'react';
import { CircleCheck, Folder, Github, Monitor } from 'lucide-react';
import { useT } from '../../i18n';
import AgentTile from '../AgentTile';
import { Bit, Card, FolderMark, Gap, OnLine, Rail, Row, Token } from '../explain/Explain';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

// 1: push  2: the repo holds the skills  3: pull  4: the other computer holds them
// 5: and its tools are synced
const WAITS = [620, 420, 620, 520, 0];
const SKILLS = ['react', 'vue'];
const LINE = 48;

const tools = (
  <div className="ss-ex-row">
    <AgentTile target="claude" size="sm" />
    <AgentTile target="codex" size="sm" />
    <span className="ss-ex-end text-ok">
      <CircleCheck size={15} />
    </span>
  </div>
);

/** The source goes up from one computer and comes down on another, which then syncs its tools. */
export default function GitPicture() {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS);
  const skills = (on: boolean) =>
    SKILLS.map((name, i) => (
      <Bit key={name} on={on} delay={i * 0.08}>
        <Row icon={<FolderMark open={false} />} name={name} />
      </Bit>
    ));
  const trip = (from: number, label: ReactNode) => (
    <Gap>
      <Rail on={step >= from} y={LINE} />
      <Token go={step === from} there={step > from} y={LINE}>
        <Folder size={14} />
      </Token>
      <OnLine y={LINE}>
        <Bit on={step > from} from="below">
          <span className="ss-ex-pill">{label}</span>
        </Bit>
      </OnLine>
    </Gap>
  );
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-git">
        <Card icon={<Monitor size={14} />} name={t('gitSync.demo.here')}>
          {skills(true)}
          {tools}
        </Card>
        {trip(1, 'push')}
        <Card icon={<Github size={14} />} name="GitHub">
          {skills(step >= 2)}
        </Card>
        {trip(3, 'pull')}
        <Card icon={<Monitor size={14} />} name={t('gitSync.demo.there')}>
          {skills(step >= 4)}
          <Bit on={step >= 5}>{tools}</Bit>
        </Card>
      </div>
    </PagePicture>
  );
}
