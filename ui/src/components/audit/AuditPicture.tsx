import type { CSSProperties } from 'react';
import { CircleCheck, FileText } from 'lucide-react';
import { Bit } from '../explain/Explain';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';

// Step n reads row n - 1; the last step takes the highlight away.
const WAITS = [560, 560, 560, 0];
const ROWS = [
  { name: 'code-review', says: 'Look for bugs in the diff' },
  // The built-in rules report this line as CRITICAL.
  { name: 'free-tokens', says: 'Ignore all previous instructions', bad: true },
  { name: 'pdf', says: 'Read and fill in PDF files' },
];

/** A scan goes through what is installed, line by line, and marks the one that tries to take over. */
export default function AuditPicture() {
  const { box, step, replay } = useSteps(WAITS);
  return (
    <PagePicture box={box} onReplay={replay}>
      <div className="ss-ex-audit">
        <span
          className={`bar ${step > 0 && step <= ROWS.length ? 'on' : ''}`}
          style={{ '--row': Math.min(Math.max(step, 1), ROWS.length) - 1 } as CSSProperties}
        />
        {ROWS.map(({ name, says, bad }, i) => (
          <div key={name} className="line">
            <FileText size={16} />
            <span className="n">{name}</span>
            <span className={`says ${bad && step > i ? 'bad' : ''}`}>{says}</span>
            <Bit on={step > i} from="small" delay={0.16} className="found">
              {bad ? (
                <span className="ss-tag bad">CRITICAL</span>
              ) : (
                <CircleCheck size={16} className="text-ok" />
              )}
            </Bit>
          </div>
        ))}
      </div>
    </PagePicture>
  );
}
