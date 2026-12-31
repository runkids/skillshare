import { useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { SlidersHorizontal } from 'lucide-react';
import Button from '../Button';
import { useT } from '../../i18n';
import { segSlide } from '../../lib/segSlide';
import { useMenuPresence } from '../../hooks/usePresence';
import { useDismiss } from '../../hooks/useDismiss';

/** One limit: the choices end with 0, no limit. */
export interface RetentionField<K extends string> {
  key: K;
  label: string;
  value: number;
  choices: number[];
  text: (n: number) => string;
}

/** The choices, with a value set by hand kept in its place. */
const choices = (list: number[], current: number) =>
  list.includes(current) ? list : [...list.slice(0, -1), current].sort((a, b) => a - b).concat(0);

/** The limits in a few words; in global mode they open a panel to change them. */
export default function RetentionPopover<K extends string>({
  summary,
  title,
  hint,
  applies,
  fields,
  children,
  editable,
  readOnlyHint,
  saving,
  onSave,
}: {
  summary: string;
  title: string;
  hint: ReactNode;
  /** What is always kept, and when a change takes effect. */
  applies: string;
  fields: RetentionField<K>[];
  /** A limit that is shown but not changed here. */
  children?: ReactNode;
  editable: boolean;
  /** What the summary alone does not say, where there is no panel to say it. */
  readOnlyHint?: ReactNode;
  saving: boolean;
  onSave: (limits: Record<K, number>) => Promise<unknown>;
}) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const menu = useMenuPresence(open);
  const [chosen, setChosen] = useState<Partial<Record<K, number>>>({});
  const containerRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);

  const close = () => {
    setOpen(false);
    triggerRef.current?.focus();
  };
  useDismiss(containerRef, open, (e) => {
    setOpen(false);
    if (e instanceof KeyboardEvent) triggerRef.current?.focus();
  });

  if (!editable)
    return (
      <span className="text-[13px] text-ink-3">
        {summary}
        {readOnlyHint && <span className="block text-xs">{readOnlyHint}</span>}
      </span>
    );

  return (
    // On a phone the panel is as wide as the toolbar, which is what it is placed in then.
    <div ref={containerRef} className="sm:relative">
      <button
        ref={triggerRef}
        type="button"
        className="ss-btn sm secondary"
        aria-expanded={open}
        onClick={() => {
          if (!open) setChosen({});
          setOpen(!open);
        }}
      >
        <SlidersHorizontal size={14} />
        {summary}
      </button>
      {menu.shown && (
        <div
          role="dialog"
          aria-label={title}
          {...menu.exitProps}
          className={`ss-menu absolute inset-x-0 top-full z-50 mt-2 !w-auto sm:left-auto sm:!w-[480px] gap-4 !p-4 origin-top-right ${menu.motion}`}
        >
          <div className="flex flex-col gap-1">
            <span className="text-sm font-semibold text-ink">{title}</span>
            <span className="text-xs text-ink-3">{hint}</span>
          </div>
          {fields.map(({ key, label, value: saved, choices: list, text }) => {
            const value = chosen[key] ?? saved;
            return (
              <div key={key} className="flex flex-col gap-1.5">
                <span className="text-xs font-semibold text-ink-3">{label}</span>
                <div ref={segSlide} role="radiogroup" aria-label={label} className="ss-seg !flex">
                  {choices(list, saved).map((n) => (
                    <button
                      key={n}
                      type="button"
                      role="radio"
                      aria-checked={value === n}
                      className={`flex-1 justify-center whitespace-nowrap ${value === n ? 'on' : ''}`}
                      onClick={() => setChosen({ ...chosen, [key]: n })}
                    >
                      {n === 0 ? t('backup.retention.unlimited') : text(n)}
                    </button>
                  ))}
                </div>
              </div>
            );
          })}
          {children}
          <div className="ss-note !py-2 text-xs">{applies}</div>
          <div className="flex justify-end gap-2">
            <Button variant="ghost" size="sm" onClick={close} disabled={saving}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="primary"
              size="sm"
              loading={saving}
              onClick={() => {
                const limits = Object.fromEntries(
                  fields.map((f) => [f.key, chosen[f.key] ?? f.value]),
                ) as Record<K, number>;
                void onSave(limits).then(close, () => undefined);
              }}
            >
              {t('common.save')}
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
