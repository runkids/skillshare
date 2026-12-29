import { FileText } from 'lucide-react';
import AgentTile from '../AgentTile';
import { Card, FolderMark, Row } from '../explain/Explain';
import { PlaceCard, Wires } from '../explain/Fan';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

const WAITS = [0];
const EXTRAS = [
  { name: 'rules', file: 'style.md' },
  { name: 'commands', file: 'review.md' },
];
const RUNS = [
  { from: 40, to: 40, delay: 0 },
  { from: 40, to: 130, delay: 0.22 },
  { from: 130, to: 40, delay: 0.44 },
];

/** Two extras, each going to the tools picked for it. */
export default function ExtrasPicture() {
  const { box, step, replay } = useSteps(WAITS);
  const on = step >= 1;
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-fan two">
        <div className="files">
          {EXTRAS.map(({ name, file }) => (
            <Card key={name} icon={<FolderMark open={on} />} name={name}>
              <Row icon={<FileText size={14} />} name={file} />
            </Card>
          ))}
        </div>
        <Wires on={on} width={104} runs={RUNS} />
        <div className="files">
          <PlaceCard
            on={on}
            icon={<AgentTile target="claude" />}
            name="Claude"
            file=".claude"
            wrote={[
              { text: 'rules', delay: RUNS[0].delay },
              { text: 'commands', delay: RUNS[2].delay },
            ]}
          />
          <PlaceCard
            on={on}
            icon={<AgentTile target="cursor" />}
            name="Cursor"
            file=".cursor"
            wrote={[{ text: 'rules', delay: RUNS[1].delay }]}
          />
        </div>
      </div>
    </PagePicture>
  );
}
