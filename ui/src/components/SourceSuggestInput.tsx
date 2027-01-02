import {
  Fragment,
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type InputHTMLAttributes,
  type ReactNode,
} from 'react';
import { createPortal } from 'react-dom';
import { Folder, GitBranch, Github, Link as LinkIcon } from 'lucide-react';
import { useT } from '../i18n';
import { useMenuPresence } from '../hooks/usePresence';
import {
  suggestionRows,
  type SourceSuggestion,
  type SuggestionRow,
} from '../lib/sourceSuggestions';

interface Props extends Omit<
  InputHTMLAttributes<HTMLInputElement>,
  'value' | 'onChange' | 'role' | 'onPaste'
> {
  value: string;
  /** Typing or pasting; a pick goes to `onPick` instead. */
  onChange: (value: string) => void;
  suggestions: SourceSuggestion[];
  onPick: (row: SuggestionRow) => void;
  /** Enter with no row chosen. */
  onEnter?: () => void;
  /** Caption for a row's item count, e.g. "3 skills". */
  countLabel?: (count: number) => string;
}

interface Pos {
  left: number;
  width: number;
  top?: number;
  bottom?: number;
}

const MAX_HEIGHT = 320;

function marked(text: string, needle: string): ReactNode {
  const at = needle ? text.toLowerCase().indexOf(needle) : -1;
  if (at < 0) return text;
  return (
    <>
      {text.slice(0, at)}
      <b className="font-bold text-ink">{text.slice(at, at + needle.length)}</b>
      {text.slice(at + needle.length)}
    </>
  );
}

/**
 * A text input that offers sources used before. The list opens on a click in the empty field,
 * on ↓, or while typing text that matches; a paste closes it, and only a click or ↓ then Enter fills anything in.
 * Render it inside the `.ss-inp` box the list should line up under.
 */
export default function SourceSuggestInput({
  value,
  onChange,
  suggestions,
  onPick,
  onEnter,
  countLabel,
  onKeyDown,
  onFocus,
  onBlur,
  ...inputProps
}: Props) {
  const t = useT();
  const listId = useId();
  const [open, setOpen] = useState(false);
  const [active, setActive] = useState(-1);
  const [pos, setPos] = useState<Pos | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const pasted = useRef(false);
  const needle = value.trim().toLowerCase();
  const rows = suggestionRows(suggestions, value);
  const showing = open && rows.length > 0;
  const menu = useMenuPresence(showing);

  const computePos = useCallback(() => {
    const box = inputRef.current?.parentElement;
    if (!box) return;
    const rect = box.getBoundingClientRect();
    const up = window.innerHeight - rect.bottom < MAX_HEIGHT + 8 && rect.top > MAX_HEIGHT;
    setPos({
      left: rect.left,
      width: rect.width,
      top: up ? undefined : rect.bottom + 4,
      bottom: up ? window.innerHeight - rect.top + 4 : undefined,
    });
  }, []);

  const show = () => setOpen(true);
  const close = () => {
    setOpen(false);
    setActive(-1);
  };
  const pick = (row: SuggestionRow) => {
    close();
    onPick(row);
  };

  // Measured after mount, since autoFocus opens the list before the ref is set, and again
  // when the dialog around the field finishes its entrance animation.
  useLayoutEffect(() => {
    if (!showing) return;
    computePos();
    const events = ['scroll', 'resize', 'animationend', 'transitionend'] as const;
    for (const name of events) window.addEventListener(name, computePos, true);
    return () => {
      for (const name of events) window.removeEventListener(name, computePos, true);
    };
  }, [showing, computePos]);

  useEffect(() => {
    if (active >= 0)
      document.getElementById(`${listId}-${active}`)?.scrollIntoView({ block: 'nearest' });
  }, [active, listId]);

  const keyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    // A paste that changes nothing fires no change event to clear this.
    pasted.current = false;
    onKeyDown?.(e);
    if (e.defaultPrevented) return;
    switch (e.key) {
      case 'ArrowDown':
        e.preventDefault();
        if (!showing) {
          show();
          setActive(0);
        } else setActive(Math.min(active + 1, rows.length - 1));
        return;
      case 'ArrowUp':
        if (!showing) return;
        e.preventDefault();
        setActive(Math.max(active - 1, -1));
        return;
      case 'Enter':
        if (showing && rows[active]) {
          e.preventDefault();
          pick(rows[active]);
        } else {
          close();
          onEnter?.();
        }
        return;
      case 'Escape':
        // Closes the list, not the dialog around it.
        if (showing) {
          e.preventDefault();
          close();
        }
    }
  };

  const groupLabel = (row: SuggestionRow) =>
    t(row.local ? 'sourceSuggest.local' : 'sourceSuggest.git');
  const icon = (row: SuggestionRow) =>
    row.local ? (
      <Folder size={15} />
    ) : row.value.startsWith('github.com/') ? (
      <Github size={15} />
    ) : (
      <LinkIcon size={15} />
    );

  return (
    <>
      <input
        ref={inputRef}
        {...inputProps}
        // A source is a path or URL; an empty field shows its translated hint.
        dir={value ? 'ltr' : undefined}
        value={value}
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={showing}
        aria-controls={showing ? listId : undefined}
        aria-activedescendant={showing && active >= 0 ? `${listId}-${active}` : undefined}
        // Focus alone never opens the list: a dialog focuses the field when it opens and when
        // it takes focus back, and the list would then cover the form unasked.
        onFocus={onFocus}
        // Mouse down, not click: a click on the field's label is passed on to the field as a
        // click, and should not open the list.
        onMouseDown={(e) => {
          inputProps.onMouseDown?.(e);
          if (!value.trim()) show();
        }}
        onBlur={(e) => {
          onBlur?.(e);
          close();
        }}
        onPaste={() => {
          pasted.current = true;
        }}
        onChange={(e) => {
          setActive(-1);
          if (pasted.current) {
            pasted.current = false;
            setOpen(false);
          } else show();
          onChange(e.target.value);
        }}
        onKeyDown={keyDown}
      />
      {menu.shown &&
        pos &&
        createPortal(
          <div
            {...menu.exitProps}
            // Clicks keep focus in the field.
            onMouseDown={(e) => e.preventDefault()}
            className={`ss-menu fixed z-[9999] flex flex-col text-[13px] ${menu.motion}`}
            style={{ ...pos, maxHeight: MAX_HEIGHT }}
          >
            {/* Only the rows scroll; the key hints stay at the bottom. */}
            <ul id={listId} role="listbox" className="flex min-h-0 flex-col overflow-auto">
              {rows.map((row, i) => (
                <Fragment key={`${row.value}\n${row.branch}\n${row.sub}`}>
                  {(i === 0 || rows[i - 1].local !== row.local) && (
                    <>
                      {i > 0 && (
                        <li
                          role="presentation"
                          className="mx-1.5 my-1 h-px shrink-0 bg-line-soft"
                        />
                      )}
                      <li
                        role="presentation"
                        className="px-2 pt-2 pb-1 text-xs font-semibold text-ink-3"
                      >
                        {groupLabel(row)}
                      </li>
                    </>
                  )}
                  <li
                    id={`${listId}-${i}`}
                    role="option"
                    aria-selected={i === active}
                    onMouseMove={() => i !== active && setActive(i)}
                    onClick={() => pick(row)}
                    className={`flex min-h-9 shrink-0 cursor-pointer items-center gap-2 rounded-[var(--r-in)] px-2 py-1.5 ${row.sub ? 'pl-[30px]' : ''} ${i === active ? 'bg-sel text-sel-ink' : 'text-ink-2'}`}
                  >
                    {!row.sub && (
                      <span className="flex shrink-0 items-center text-ink-3">{icon(row)}</span>
                    )}
                    <span dir="ltr" className="min-w-0 truncate font-mono">
                      {marked(row.sub ? row.label : row.value, needle)}
                    </span>
                    {row.branch && (
                      <span className="ss-tag shrink-0">
                        <GitBranch size={11} aria-hidden />
                        {row.branch}
                      </span>
                    )}
                    {row.tracked && !row.sub && <span className="ss-tag shrink-0">tracked</span>}
                    {countLabel && row.count > 0 && (
                      <span className="ml-auto shrink-0 pl-2 text-xs text-ink-3">
                        {countLabel(row.count)}
                      </span>
                    )}
                  </li>
                </Fragment>
              ))}
            </ul>
            <div className="mt-1 flex shrink-0 items-center gap-1.5 border-t border-line-soft px-2 pt-2 pb-1 text-xs text-ink-3">
              <kbd className="rounded border border-line px-1 font-mono text-[11px]">↑ ↓</kbd>
              {t('sourceSuggest.keys.choose')}
              <kbd className="ml-2 rounded border border-line px-1 font-mono text-[11px]">
                Enter
              </kbd>
              {t('sourceSuggest.keys.fill')}
              <kbd className="ml-2 rounded border border-line px-1 font-mono text-[11px]">Esc</kbd>
              {t('sourceSuggest.keys.close')}
            </div>
          </div>,
          document.body,
        )}
    </>
  );
}
