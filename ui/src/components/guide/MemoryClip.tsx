import { FileText } from 'lucide-react';
import { BigFolder, Flyer, Line, Thing, World, type Spot } from './Stage';
import { Talk } from './parts';
import { shotAt } from './places';
import { useWords } from './useWords';

/*
 * One tool is told something once. Another day another tool finds it in the notes, and does it.
 * 1 asked  2 the note flies to Memory  3 saved  4 over to the other tool  5 its task
 * 6 the note comes to it  7 it does as it says  8 the whole view  9 end
 */
export default function MemoryClip({ step, tall }: { step: number; tall: boolean }) {
  const t = useWords();
  const at = (i: number): Spot => (tall ? [0, i * 250] : [i * 470, 0]);
  const [mid, end] = [at(1), at(2)];
  const zoom = tall ? 1.05 : 1.45;
  return (
    <World
      shot={shotAt(step, [
        [0, { at: at(0), zoom }],
        [2, { at: tall ? [0, 125] : [235, 0], zoom: tall ? 0.98 : 1.2 }],
        [4, { at: end, zoom }],
        [6, { at: tall ? [0, 375] : [705, 0], zoom: tall ? 0.98 : 1.2 }],
        [8, { at: mid, zoom: tall ? 0.78 : 0.84, lean: tall ? 0 : 8 }],
      ])}
    >
      <Line d={tall ? 'M0 98V146' : 'M170 0H346'} on={step >= 2} />
      <Line d={tall ? 'M0 336V400' : 'M594 0H770'} on={step >= 6} />
      <Talk at={at(0)} on target="claude" name="Claude" day={t('memory.demo.today')}>
        <p className={`me ${step >= 1 ? 'on' : ''}`}>{t('memory.demo.ask')}</p>
        <p className={step >= 3 ? 'on' : ''}>{t('memory.demo.saved')}</p>
      </Talk>
      <Thing at={mid} on={step >= 2}>
        <BigFolder open={step === 2 || step === 6} name={t('memory.title')} />
      </Thing>
      <Talk at={end} on={step >= 4} target="codex" name="Codex" day={t('memory.demo.later')}>
        <p className={`me ${step >= 5 ? 'on' : ''}`}>{t('memory.demo.task')}</p>
        <p className={step >= 7 ? 'on' : ''}>{t('memory.demo.does')}</p>
      </Talk>
      <Flyer
        go={step === 2}
        delay={0.5}
        path={tall ? 'M0 20Q150 120 0 230' : 'M60 0C130 -190 400 -200 470 -30'}
      >
        <FileText size={16} />
        release.md
      </Flyer>
      <Flyer
        go={step === 6}
        delay={0.5}
        path={tall ? 'M0 230Q150 340 0 490' : 'M470 -30C540 -200 810 -190 900 10'}
      >
        <FileText size={16} />
        release.md
      </Flyer>
    </World>
  );
}
