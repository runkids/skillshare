import { useState } from 'react';
import type { ReactNode } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ApiError, api } from '../../api/client';
import { useAppContext } from '../../context/AppContext';
import { useSettled } from '../../hooks/useSettled';
import { plural, useT } from '../../i18n';
import { queryKeys } from '../../lib/queryKeys';
import { Checkbox } from '../Checkbox';
import CopyButton from '../CopyButton';
import { Input } from '../Input';
import { instructionsErrorMessage } from '../instructions/instructionsView';
import { charCount, parseBudget } from './memoryView';

const DEFAULT_BUDGET = 2000;

/** The Task brief tab: the body and footer of the Memory tools dialog. */
export default function MemoryBrief({ tabs }: { tabs: ReactNode }) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  const [task, setTask] = useState('');
  const [limit, setLimit] = useState(String(DEFAULT_BUDGET));
  const [handoffs, setHandoffs] = useState(false);
  const budget = parseBudget(limit);
  const query = task.trim();
  // Each request reads every note, so it waits for a pause in the typing.
  const asked = useSettled(query);
  const allowed = useSettled(budget);
  const { data, error, isFetching, isPlaceholderData } = useQuery({
    queryKey: queryKeys.memory.brief(asked, allowed ?? 0, handoffs),
    // The limit travels with the text: an old text stays on screen while the next one loads.
    queryFn: async ({ signal }) => ({
      ...(await api.briefMemory(asked, allowed!, handoffs, signal)),
      limit: allowed!,
    }),
    enabled: allowed !== null,
    placeholderData: keepPreviousData,
    // Agents edit the notes on disk: a brief is made fresh each time.
    staleTime: 0,
    // Too much in Pinned stays too much.
    retry: false,
  });
  const ready =
    asked === query &&
    allowed !== null &&
    allowed === budget &&
    !error &&
    !isFetching &&
    !isPlaceholderData &&
    !!data?.text;
  return (
    <>
      <div className="db !gap-5">
        {tabs}
        <p className="text-[14px] leading-relaxed text-ink">{t('memory.brief.hint')}</p>
        <div className="flex flex-wrap items-start gap-3">
          <div className="min-w-[180px] flex-1">
            <Input
              label={t('memory.brief.task')}
              value={task}
              onChange={(e) => setTask(e.target.value)}
            />
          </div>
          <div className="flex w-[130px] flex-col gap-1.5">
            <Input
              label={t('memory.brief.budget')}
              inputMode="numeric"
              value={limit}
              onChange={(e) => setLimit(e.target.value)}
              aria-invalid={budget === null || undefined}
            />
            {budget === null && (
              <p className="text-[12px] text-bad">{t('memory.brief.budgetHint')}</p>
            )}
          </div>
        </div>
        {isProjectMode && (
          <Checkbox
            className="self-start"
            label={t('memory.brief.handoffs')}
            checked={handoffs}
            onChange={setHandoffs}
          />
        )}
        {error ? (
          <div className="ss-note bad">
            <span className="flex-1">
              {error instanceof ApiError && error.code === 'memory_brief_pins_over_budget'
                ? t('memory.brief.pinsOver', { count: error.params?.chars as string })
                : instructionsErrorMessage(error, t)}
            </span>
          </div>
        ) : (
          <div className="ss-list !shadow-none">
            <div className="flex min-h-[38px] flex-wrap items-center gap-x-3 border-b border-line bg-sunken px-4 py-1.5 text-[12.5px] text-ink-2">
              <span className="flex-1 tabular-nums">
                {data && t('memory.brief.size', { count: charCount(data.text), limit: data.limit })}
              </span>
              {!!data?.omitted && (
                <span>
                  {t(plural('memory.brief.omitted', data.omitted), { count: data.omitted })}
                </span>
              )}
            </div>
            <pre
              dir="auto"
              role="region"
              tabIndex={0}
              aria-label={t('memory.brief.title')}
              className="ss-code h-[250px] !overflow-y-auto !rounded-none !border-0 !whitespace-pre-wrap [overflow-wrap:anywhere]"
            >
              {data?.text}
            </pre>
          </div>
        )}
      </div>
      <div className="df justify-end">
        {/* What is copied is always what the fields above ask for. */}
        <CopyButton
          value={data?.text ?? ''}
          disabled={!ready}
          title={t('memory.copyPrompt')}
          label={t('memory.copyPrompt')}
          copiedLabel={t('memory.copied')}
          errorMessage={t('memory.copyFailed')}
          unstyled
          className="ss-btn pri sm"
        />
      </div>
    </>
  );
}
