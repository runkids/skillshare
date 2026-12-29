import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ArrowRight, FileText, FlaskConical, Plus, Sparkles } from 'lucide-react';
import { api } from '../../api/client';
import { useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import type { MemoryDialog } from './memoryDialog';

const TOOLS = [
  { kind: 'trial', icon: FlaskConical, label: 'memory.trial', hint: 'memory.tool.trial' },
  { kind: 'brief', icon: FileText, label: 'memory.brief.title', hint: 'memory.tool.brief' },
  { kind: 'organize', icon: Sparkles, label: 'memory.tidy', hint: 'memory.tool.tidy' },
] as const;

/** What the notes can be used for, in plain sight at the top of the Memory tab. */
export default function MemoryTools({ onOpen }: { onOpen: (dialog: MemoryDialog) => void }) {
  const t = useT();
  const { data } = useQuery({
    queryKey: queryKeys.memory.list,
    queryFn: () => api.listMemoryNotes(),
    staleTime: staleTimes.extras,
  });
  // Set up while this tab was open: the tools then arrive one by one. On a later visit they are just there.
  const [arriving, setArriving] = useState(false);
  if (data && !data.initialized && !arriving) setArriving(true);
  // Until memory is set up, FirstMemory lists the same tools.
  if (!data?.initialized) return null;
  return (
    <section className="@container" aria-label={t('memory.tools')}>
      {/* Every cell draws its top and left rule; the clipped frame hides the outer ones. */}
      <div className="ss-list grid grid-cols-1 @min-[700px]:grid-cols-3">
        {TOOLS.map(({ kind, icon: Icon, label, hint }, i) => (
          <button
            key={kind}
            type="button"
            className={`group ss-r link !bg-transparent focus-visible:!-outline-offset-2 -ml-px -mt-px !items-start !px-4 !py-3 text-start ![border-left:var(--sep)] ![border-top:var(--sep)] ${arriving ? 'transition-[opacity,translate] duration-300 ease-[cubic-bezier(0.23,1,0.32,1)] starting:opacity-0 motion-safe:starting:translate-y-2' : ''}`}
            // The first waits for the dialog that set memory up to clear.
            style={arriving ? { transitionDelay: `${200 + i * 60}ms` } : undefined}
            onClick={() => onOpen({ kind })}
          >
            <span className="flex min-w-0 items-start gap-2.5 transition-[scale] duration-[120ms] ease-[cubic-bezier(0.23,1,0.32,1)] motion-safe:group-active:scale-[0.97]">
              <Icon
                size={16}
                aria-hidden
                className="mt-0.5 shrink-0 text-ink-2 transition-colors duration-150 group-hover:text-ink"
              />
              <span className="flex min-w-0 flex-col gap-0.5">
                <span className="flex items-center gap-1.5 text-[13px] font-semibold">
                  {t(label)}
                  <ArrowRight
                    size={13}
                    aria-hidden
                    className="shrink-0 opacity-0 transition-[opacity,translate] duration-150 ease-[cubic-bezier(0.23,1,0.32,1)] group-hover:opacity-100 group-focus-visible:opacity-100 motion-safe:-translate-x-1 motion-safe:group-hover:translate-x-0 motion-safe:group-focus-visible:translate-x-0 rtl:rotate-180"
                  />
                </span>
                <span className="text-[12.5px] text-ink-2">{t(hint)}</span>
              </span>
            </span>
          </button>
        ))}
      </div>
    </section>
  );
}

/** The Memory tab before there is any memory: what it is for, and the tools that come with it. */
export function FirstMemory({ onInit }: { onInit: () => void }) {
  const t = useT();
  return (
    <div className="ss-empty !items-stretch !gap-x-14 !gap-y-8 !p-9 !text-start @min-[700px]:!flex-row">
      <div className="flex flex-1 flex-col items-start gap-2">
        <h3 className="font-semibold text-ink">{t('memory.empty')}</h3>
        <p className="max-w-sm text-[13px]">{t('memory.startHint')}</p>
        <Button variant="primary" className="mt-2" onClick={onInit}>
          <Plus size={15} />
          {t('memory.init')}
        </Button>
      </div>
      <div className="flex flex-1 flex-col gap-2.5">
        <h4 className="text-[13px] font-semibold">{t('memory.toolsAfter')}</h4>
        <ul className="[border-bottom:var(--sep)]">
          {TOOLS.map(({ kind, icon: Icon, label, hint }) => (
            <li key={kind} className="flex items-start gap-3 py-3 [border-top:var(--sep)]">
              <Icon size={16} aria-hidden className="mt-0.5 shrink-0 text-ink-3" />
              <span className="flex min-w-0 flex-col gap-0.5 text-[13px]">
                <span className="font-semibold text-ink">{t(label)}</span>
                <span>{t(hint)}</span>
              </span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
