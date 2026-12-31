import { useCallback, useEffect, useEffectEvent, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { CalendarDays, ChevronLeft, ChevronRight } from 'lucide-react';
import { DayPicker, type DayPickerProps } from 'react-day-picker';
import { useI18n, useT } from '../i18n';
import { firstWeekday, formatDateTime, formatNumber } from '../i18n/format';
import { useDismiss } from '../hooks/useDismiss';
import { useMenuPresence } from '../hooks/usePresence';
import { dateOf, dayOf } from '../lib/day';
import Button from './Button';
import FocusTrap from './FocusTrap';

const WIDTH = 288;
const HEIGHT = 348;
/** The stored day is Gregorian, so the calendar is too, whatever the language uses by itself. */
const GREGORIAN = { calendar: 'gregory' } as const;

const COMPONENTS: DayPickerProps['components'] = {
  Chevron: ({ orientation }) => {
    const Icon = orientation === 'left' ? ChevronLeft : ChevronRight;
    return <Icon size={16} className="rtl:-scale-x-100" />;
  },
};

interface DateFieldProps {
  label: string;
  /** A day as YYYY-MM-DD, or empty. */
  value: string;
  onChange: (value: string) => void;
  /** The first day that can be picked. An earlier `value` stays until another one is picked. */
  min: string;
  disabled?: boolean;
}

/** A day: a button that looks like the other fields and opens a month to pick from. */
export default function DateField({ label, value, onChange, min, disabled }: DateFieldProps) {
  const t = useT();
  const { locale } = useI18n();
  const id = useId();
  const [open, setOpen] = useState(false);
  const menu = useMenuPresence(open);
  /** Counts the openings: one that comes while the last is still fading out starts anew. */
  const [turn, setTurn] = useState(0);
  const [pos, setPos] = useState<{ left: number; top?: number; bottom?: number }>({ left: 0 });
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);

  const place = useCallback(() => {
    const box = trigger.current?.getBoundingClientRect();
    if (!box) return;
    const up = box.bottom + HEIGHT > innerHeight && box.top > innerHeight - box.bottom;
    const rtl = getComputedStyle(trigger.current!).direction === 'rtl';
    const inside = (at: number, size: number, room: number) =>
      Math.max(8, Math.min(at, room - size - 8));
    setPos({
      left: inside(rtl ? box.right - WIDTH : box.left, WIDTH, innerWidth),
      [up ? 'bottom' : 'top']: inside(
        up ? innerHeight - box.top + 4 : box.bottom + 4,
        HEIGHT,
        innerHeight,
      ),
    });
  }, []);
  useEffect(() => {
    if (!open) return;
    window.addEventListener('scroll', place, true);
    window.addEventListener('resize', place);
    return () => {
      window.removeEventListener('scroll', place, true);
      window.removeEventListener('resize', place);
    };
  }, [open, place]);

  const close = () => {
    setOpen(false);
    trigger.current?.focus();
  };
  useDismiss(panel, open, (e) => e.type === 'mousedown' && setOpen(false), trigger);
  const escape = useEffectEvent((e: KeyboardEvent) => {
    if (e.key !== 'Escape') return;
    // The month takes the key, wherever a press on its plain parts left the focus; the dialog
    // around the field stays.
    e.preventDefault();
    e.stopPropagation();
    close();
  });
  useEffect(() => {
    if (!open) return;
    document.addEventListener('keydown', escape, true);
    return () => document.removeEventListener('keydown', escape, true);
  }, [open]);
  const pick = (day: string) => {
    onChange(day);
    close();
  };

  const format = (day: Date, options: Intl.DateTimeFormatOptions) =>
    formatDateTime(day, locale, { ...GREGORIAN, ...options });
  const first = dateOf(min);
  return (
    <div className="ss-fld">
      <label id={`${id}l`} htmlFor={id}>
        {label}
      </label>
      <button
        ref={trigger}
        id={id}
        type="button"
        disabled={disabled}
        aria-labelledby={`${id}l ${id}v`}
        aria-haspopup="dialog"
        aria-expanded={open}
        onClick={() => {
          place();
          setOpen(!open);
          if (!open) setTurn(turn + 1);
        }}
        className={`ss-inp w-full cursor-pointer justify-between text-start outline-none disabled:cursor-not-allowed disabled:opacity-50 ${open ? 'border-accent' : ''}`}
      >
        <span id={`${id}v`} className={`truncate ${value ? '' : 'text-ink-3'}`}>
          {value ? format(dateOf(value), { dateStyle: 'medium' }) : t('date.none')}
        </span>
        <CalendarDays size={15} aria-hidden className="shrink-0 text-ink-3" />
      </button>
      {menu.shown &&
        createPortal(
          <div
            key={turn}
            ref={panel}
            role="dialog"
            aria-labelledby={`${id}l`}
            {...menu.exitProps}
            className={`ss-menu ss-cal fixed z-[9999] ${menu.motion}`}
            style={{
              ...pos,
              width: WIDTH,
              transformOrigin: pos.top === undefined ? 'bottom' : 'top',
            }}
          >
            <FocusTrap inside={panel}>
              <DayPicker
                autoFocus
                required
                mode="single"
                selected={value ? dateOf(value) : undefined}
                onSelect={(day) => pick(dayOf(day))}
                defaultMonth={value > min ? dateOf(value) : first}
                startMonth={first}
                disabled={{ before: first }}
                showOutsideDays
                fixedWeeks
                dir={document.documentElement.dir}
                lang={locale}
                weekStartsOn={firstWeekday(locale)}
                formatters={{
                  formatCaption: (day) => format(day, { year: 'numeric', month: 'long' }),
                  formatWeekdayName: (day) => format(day, { weekday: 'narrow' }),
                  formatDay: (day) => formatNumber(day.getDate(), locale),
                }}
                labels={{
                  labelNav: () => label,
                  labelGrid: (day) => format(day, { year: 'numeric', month: 'long' }),
                  labelWeekday: (day) => format(day, { weekday: 'long' }),
                  labelDayButton: (day) => format(day, { dateStyle: 'full' }),
                  labelPrevious: () => t('date.previous'),
                  labelNext: () => t('date.next'),
                }}
                components={COMPONENTS}
              />
              {value && (
                <div className="foot">
                  <Button variant="ghost" size="sm" onClick={() => pick('')}>
                    {t('date.clear')}
                  </Button>
                </div>
              )}
            </FocusTrap>
          </div>,
          document.body,
        )}
    </div>
  );
}
