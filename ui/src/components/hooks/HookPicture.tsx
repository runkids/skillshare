import { useState } from 'react';
import type { CSSProperties, KeyboardEvent } from 'react';
import { Check, Webhook } from 'lucide-react';
import { useT } from '../../i18n';
import { Bit } from '../explain/Explain';
import PagePicture from '../explain/PagePicture';
import { useSteps } from '../explain/useSteps';
import { ICON } from './hooksBoardData';

const LEG = 0.24; // seconds from one moment to the next, at one steady speed
const MOMENTS = [
  { event: 'sessionstart', icon: ICON.start, command: 'cat notes.md' },
  { event: 'userpromptsubmit', icon: ICON.send, command: 'date' },
  { event: 'pretooluse', icon: ICON.pre, command: './check-push.sh' },
  { event: 'posttooluse', icon: ICON.post, command: 'npx prettier --write .' },
  { event: 'stop', icon: ICON.stop, command: 'afplay done.wav' },
];
const LAST = MOMENTS.length - 1;
// 1: the conversation runs to the picked moment  2: the hook runs  3: what it did  4: to the end
const WAITS = MOMENTS.map((_, at) => [at * LEG * 1000, 620, 850, 0]);

/** The moments of a conversation; picking one shows a hook that runs there. */
export default function HookPicture() {
  const t = useT();
  const [at, setAt] = useState(2);
  const { box, step, replay } = useSteps(WAITS[at], String(at));
  const reached = step < 1 ? 0 : step < 4 ? at : LAST;
  const legs = step < 4 ? at : LAST - at;
  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    const by = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[e.key];
    if (!by) return;
    e.preventDefault();
    const next = (at + by + MOMENTS.length) % MOMENTS.length;
    setAt(next);
    e.currentTarget.querySelectorAll('button')[next].focus();
  };
  return (
    <PagePicture box={box} onReplay={replay} drawing={false}>
      <div
        className="ss-ex-road"
        role="radiogroup"
        aria-label={t('hooks.demo.moments')}
        onKeyDown={onKeyDown}
      >
        <span
          className={`done ${step >= 1 ? 'go' : ''}`}
          style={{ '--reached': reached / LAST, '--d': `${legs * LEG}s` } as CSSProperties}
        />
        {MOMENTS.map(({ event, icon: Icon }, i) => {
          const past = step >= 1 && reached >= i;
          const wait = step < 1 ? 0 : (step < 4 ? i : Math.max(i - at, 0)) * LEG;
          return (
            <button
              key={event}
              type="button"
              role="radio"
              aria-checked={i === at}
              tabIndex={i === at ? 0 : -1}
              onClick={() => (i === at ? replay() : setAt(i))}
            >
              <span
                className={`stop ${past ? 'past' : ''} ${past && i === at ? 'here' : ''}`}
                style={{ '--d': `${wait}s` } as CSSProperties}
              >
                <Icon size={18} />
              </span>
              {t(`hooks.timeline.moment.${event}`)}
            </button>
          );
        })}
      </div>
      <div className="ss-ex-hang" style={{ '--stop': at } as CSSProperties}>
        <Bit on={step >= 2} className="stem" />
        <Bit on={step >= 2} delay={0.1} className="ss-ex-card what">
          <span className="font-mono font-medium text-ink">
            <Webhook size={14} className="shrink-0 text-ink-2" />
            {MOMENTS[at].command}
          </span>
          <Bit on={step >= 3}>
            <Check size={14} className="shrink-0 text-ok" />
            {t(`hooks.demo.${MOMENTS[at].event}`)}
          </Bit>
        </Bit>
      </div>
    </PagePicture>
  );
}
