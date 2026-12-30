import { FileText, Folder, Github } from 'lucide-react';
import { useT } from '../i18n';
import AgentTile from './AgentTile';
import { Bit, Card, FolderMark, Gap, OnLine, Rail, Row, Token } from './explain/Explain';
import { PlaceCard, Wires } from './explain/Fan';
import PagePicture from './explain/PagePicture';
import { useSteps } from './explain/useSteps';

// 1: it crosses from GitHub  2: it is in the source  3: sync takes it to every tool
const WAITS = [620, 620, 0];
const LINE = 85;
const KINDS = {
  skills: {
    repo: 'acme/skills',
    item: 'code-review',
    tools: [
      { target: 'claude', name: 'Claude' },
      { target: 'codex', name: 'Codex' },
      { target: 'cursor', name: 'Cursor' },
    ],
  },
  // Tools that take agents
  agents: {
    repo: 'acme/agents',
    item: 'reviewer.md',
    tools: [
      { target: 'claude', name: 'Claude' },
      { target: 'cursor', name: 'Cursor' },
      { target: 'opencode', name: 'OpenCode' },
    ],
  },
};

/** One install puts a skill or an agent in the source, and a sync takes it to every tool. */
export default function InstallPicture({ kind }: { kind: keyof typeof KINDS }) {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS, kind);
  const { repo, item, tools } = KINDS[kind];
  const Icon = kind === 'agents' ? FileText : Folder;
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-install">
        <Card icon={<Github size={14} />} name={repo}>
          <Row icon={<Icon size={14} />} name={item} />
        </Card>
        <Gap>
          <Rail on={step >= 1} y={LINE} dashed />
          <Token go={step === 1} there={step > 1} y={LINE}>
            <Icon size={14} />
          </Token>
          <OnLine y={LINE}>
            <Bit on={step >= 2} from="below">
              <span className="ss-ex-pill">{t('resources.install')}</span>
            </Bit>
          </OnLine>
        </Gap>
        <Card icon={<FolderMark open={step >= 2} />} name={t('settings.mode.demo.from')}>
          <Bit on={step >= 2}>
            <Row icon={<Icon size={14} />} name={item} />
          </Bit>
        </Card>
        <Wires
          on={step >= 3}
          width={64}
          runs={tools.map((_, i) => ({ from: LINE, to: 25 + i * 60, delay: i * 0.12 }))}
        />
        <div className="files">
          {tools.map(({ target, name }, i) => (
            <PlaceCard
              key={target}
              on={step >= 3}
              icon={<AgentTile target={target} />}
              name={name}
              wrote={[{ text: item, delay: i * 0.12 }]}
            />
          ))}
        </div>
      </div>
    </PagePicture>
  );
}
