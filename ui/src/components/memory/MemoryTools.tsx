import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { ArrowRight, CalendarClock, FileText, FlaskConical, ListChecks, Plus } from 'lucide-react';
import { api } from '../../api/client';
import { useT } from '../../i18n';
import { queryKeys, staleTimes } from '../../lib/queryKeys';
import Button from '../Button';
import EmptyState from '../EmptyState';
import type { MemoryDialog } from './memoryDialog';
import MemoryPicture from './MemoryPicture';

const TOOLS = [
  { kind: 'trial', icon: FlaskConical, label: 'memory.trial', hint: 'memory.tool.trial' },
  { kind: 'brief', icon: FileText, label: 'memory.brief.title', hint: 'memory.tool.brief' },
  { kind: 'organize', icon: ListChecks, label: 'memory.tidy', hint: 'memory.tool.tidy' },
  { kind: 'recap', icon: CalendarClock, label: 'memory.recap', hint: 'memory.tool.recap' },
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
  // Until memory is set up there is nothing to use them on.
  if (!data?.initialized) return null;
  return (
    <section className="@container" aria-label={t('memory.tools')}>
      {/* Every cell draws its top and left rule; the clipped frame hides the outer ones. */}
      <div className="ss-list grid grid-cols-1 @min-[500px]:grid-cols-2 @min-[960px]:grid-cols-4">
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

/** The Memory tab before there is any memory. */
export function FirstMemory({ onInit }: { onInit: () => void }) {
  const t = useT();
  return (
    <EmptyState
      picture={<MemoryPicture />}
      title={t('memory.empty')}
      pictureText={t('memory.picture')}
      action={
        <Button variant="primary" onClick={onInit}>
          <Plus size={15} />
          {t('memory.init')}
        </Button>
      }
    />
  );
}
