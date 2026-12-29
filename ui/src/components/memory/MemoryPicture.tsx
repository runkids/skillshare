import type { ReactNode } from 'react';
import { FileText, FolderOpen } from 'lucide-react';
import { useT } from '../../i18n';
import AgentTile from '../AgentTile';
import { Bit, Card, Gap, Rail, Row, Token } from '../explain/Explain';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

// 1: what was said leaves for the notes  2: it is a note  3: another day, another tool is asked
// 4: that one reads the index  5: and opens the one note it needs  6: and does as it says
const WAITS = [620, 1100, 800, 800, 700, 0];
const FILES = ['INDEX.md', 'design.md', 'release.md'];
const TOP = 50;
const ROW = 27;
const INDEX = TOP;
const NOTE = TOP + 2 * ROW;

function Talk({
  target,
  name,
  day,
  children,
}: {
  target: string;
  name: string;
  day: string;
  children: ReactNode;
}) {
  return (
    <Card icon={<AgentTile target={target} size="sm" />} name={name} end={day} className="words">
      <div className="talk">{children}</div>
    </Card>
  );
}

/** One tool is told something once. Another day another tool finds it in the notes, and does it. */
export default function MemoryPicture() {
  const t = useT();
  const { box, step, replay } = useSteps(WAITS);
  const lit = [step >= 4, false, step >= 5];
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-memory">
        <Talk target="claude" name="Claude" day={t('memory.demo.today')}>
          <span className="me">{t('memory.demo.ask')}</span>
          <Bit on={step >= 2} from="below">
            {t('memory.demo.saved')}
          </Bit>
        </Talk>
        <Gap>
          <Rail on={step >= 1} y={NOTE} />
          <Token go={step === 1} there={step > 1} y={NOTE}>
            <FileText size={14} />
          </Token>
        </Gap>
        <Card icon={<FolderOpen size={14} />} name={t('memory.title')} className="words">
          {FILES.map((file, i) => (
            <div key={file} className={`note ${lit[i] ? 'lit' : ''}`}>
              <Bit on={i < 2 || step >= 2}>
                <Row icon={<FileText size={14} />} name={file} />
              </Bit>
            </div>
          ))}
        </Card>
        <Gap>
          <Rail on={step >= 4} y={INDEX} />
          <Rail on={step >= 5} y={NOTE} />
          <Token go={step === 5} there={step > 5} y={NOTE}>
            <FileText size={14} />
          </Token>
        </Gap>
        <Bit on={step >= 3} from="right">
          <Talk target="codex" name="Codex" day={t('memory.demo.later')}>
            <span className="me">{t('memory.demo.task')}</span>
            <Bit on={step >= 6} from="below">
              {t('memory.demo.does')}
            </Bit>
          </Talk>
        </Bit>
      </div>
    </PagePicture>
  );
}
