import type { CSSProperties, ReactNode } from 'react';
import { Bot, FileText, Folder, Folders, Plug } from 'lucide-react';
import { useAppContext } from '../context/AppContext';
import { useT } from '../i18n';
import AgentTile from './AgentTile';
import { Card, FolderMark, Row } from './explain/Explain';
import { PlaceCard, Wires } from './explain/Fan';
import PagePicture from './explain/PagePicture';
import { useSteps } from './explain/useSteps';

const WAITS = [0];
const tile = (target: string) => <AgentTile target={target} />;
const project = (
  <span className="grid h-[30px] w-[30px] flex-none place-items-center text-ink-2">
    <Folders size={18} />
  </span>
);
const KINDS: Record<
  'targets' | 'projects' | 'instructions',
  {
    from: string;
    has: { icon: ReactNode; name: string }[];
    places: { icon: ReactNode; name: string; file?: string; inProject?: string }[];
    wrote: string[];
  }
> = {
  targets: {
    from: 'settings.mode.demo.from',
    has: [
      { icon: <Folder size={14} />, name: 'code-review' },
      { icon: <Folder size={14} />, name: 'pdf' },
    ],
    places: [
      {
        icon: tile('claude'),
        name: 'Claude',
        file: '~/.claude/skills',
        inProject: '.claude/skills',
      },
      { icon: tile('codex'), name: 'Codex', file: '~/.agents/skills', inProject: '.agents/skills' },
      {
        icon: tile('cursor'),
        name: 'Cursor',
        file: '~/.cursor/skills',
        inProject: '.agents/skills',
      },
    ],
    wrote: ['code-review', 'pdf'],
  },
  projects: {
    from: 'targets.add.source',
    has: [
      { icon: <Folder size={14} />, name: 'skills' },
      { icon: <Bot size={14} />, name: 'agents' },
      { icon: <Plug size={14} />, name: 'MCP' },
    ],
    places: [
      { icon: project, name: 'my-app' },
      { icon: project, name: 'api' },
      { icon: project, name: 'website' },
    ],
    wrote: ['skills', 'agents', 'MCP'],
  },
  instructions: {
    from: 'AGENTS.md',
    has: [],
    places: [
      { icon: tile('claude'), name: 'Claude', file: 'CLAUDE.md' },
      { icon: tile('codex'), name: 'Codex', file: 'AGENTS.md' },
      { icon: tile('gemini'), name: 'Gemini', file: 'GEMINI.md' },
    ],
    wrote: ['AGENTS.md'],
  },
};

/** One source, or one shared AGENTS.md, and a line to every tool or project that gets it. */
export default function SourcePicture({ kind }: { kind: keyof typeof KINDS }) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const { box, step, replay } = useSteps(WAITS);
  const on = step >= 1;
  const { from, has, places, wrote } = KINDS[kind];
  const file = kind === 'instructions';
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-fan">
        <Card
          icon={file ? <FileText size={14} /> : <FolderMark open={on} />}
          name={file ? from : t(from)}
          className={file ? '' : 'words'}
        >
          {file && (
            <div className="ss-ex-lines">
              {(['extras.demo.shared1', 'extras.demo.shared2'] as const).map((key, i) => (
                <span key={key} className="line" style={{ '--n': i } as CSSProperties}>
                  {t(key)}
                </span>
              ))}
            </div>
          )}
          {has.map((row) => (
            <Row key={row.name} {...row} />
          ))}
        </Card>
        <Wires
          on={on}
          width={104}
          runs={places.map((_, i) => ({ from: 85, to: 25 + i * 60, delay: i * 0.22 }))}
        />
        <div className="files">
          {places.map(({ inProject, ...place }, i) => (
            <PlaceCard
              key={place.name}
              on={on}
              {...place}
              file={(isProjectMode && inProject) || place.file}
              wrote={wrote.map((text, n) => ({ text, delay: i * 0.22 + n * 0.08 }))}
            />
          ))}
        </div>
      </div>
    </PagePicture>
  );
}
