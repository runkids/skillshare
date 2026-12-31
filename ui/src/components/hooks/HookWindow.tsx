/** The window a hook is made or edited in: one shell for every step, with the page of each inside it. */
import {
  createContext,
  use,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
  type RefObject,
} from 'react';
import { ArrowLeft, X } from 'lucide-react';
import { useT } from '../../i18n';
import DialogShell from '../DialogShell';
import IconButton from '../IconButton';

/** What the page in front tells the window around it. */
interface Front {
  onClose: (close: () => void) => void;
  setTitle: (title: string) => void;
  setBusy: (busy: boolean) => void;
}
const Window = createContext<Front | null>(null);

/** Stays mounted while its pages change, so a step changes the content and not the window. */
export function HookWindow({ children }: { children: ReactNode }) {
  const close = useRef(() => {});
  const [title, setTitle] = useState('');
  const [busy, setBusy] = useState(false);
  const front = useMemo<Front>(
    () => ({
      onClose: (fn) => {
        close.current = fn;
      },
      setTitle,
      setBusy,
    }),
    [],
  );
  return (
    <DialogShell
      open
      onClose={() => close.current()}
      maxWidth="full"
      className="hc-win"
      padding="none"
      ariaLabel={title}
      preventClose={busy}
    >
      <Window value={front}>{children}</Window>
    </DialogShell>
  );
}

interface PageProps {
  /** Reaches the page's own fields, and says which page ⌘S saves. */
  ref: RefObject<HTMLDivElement | null>;
  title: string;
  /** The project it is saved into. */
  tag?: string;
  /** How deep the step is, and the slide that brings it in (`useStepMove`). */
  depth: number;
  move: string;
  busy: boolean;
  onClose: () => void;
  /** The way out in the header: the step before, or the hooks page when this is the first one. */
  onBack?: () => void;
  footer?: ReactNode;
  /** Dialogs over the window. */
  over?: ReactNode;
  children: ReactNode;
}

export function HookPage({
  ref,
  title,
  tag,
  depth,
  move,
  busy,
  onClose,
  onBack,
  footer,
  over,
  children,
}: PageProps) {
  const t = useT();
  const front = use(Window);
  useLayoutEffect(() => {
    if (!front) return;
    front.onClose(onClose);
    front.setTitle(title);
    front.setBusy(busy);
  });
  // The pressed row or back arrow is gone with its step: carry the focus to the new one's title.
  useEffect(() => {
    if (move) ref.current?.querySelector('h2')?.focus();
  }, [depth, move, ref]);
  // Nothing can be typed while it saves, as it would not be in what is saved. That drops the focus,
  // which comes back when the page is still here afterwards.
  const held = useRef<Element | null>(null);
  useLayoutEffect(() => {
    const at = document.activeElement;
    if (busy) held.current = ref.current?.contains(at) ? at : null;
  }, [busy, ref]);
  // After the page's own effects: a code editor takes the focus only once it can be typed in again.
  useEffect(() => {
    if (!busy && document.activeElement === document.body && held.current instanceof HTMLElement)
      held.current.focus();
  }, [busy]);
  return (
    <>
      <div ref={ref} className="hc hc-dlg">
        <div className="dh">
          {onBack && (
            <IconButton
              icon={<ArrowLeft size={16} className="rtl:-scale-x-100" />}
              label={t('common.back')}
              onClick={onBack}
              disabled={busy}
            />
          )}
          <div key={`t${depth}`} className={`hc-title ${move}`}>
            <h2 tabIndex={-1} className="ss-h2 outline-none">
              {title}
            </h2>
          </div>
          {tag && <span className="ss-tag">{tag}</span>}
          <IconButton
            icon={<X size={16} />}
            label={t('common.close')}
            onClick={onClose}
            disabled={busy}
          />
        </div>
        <div key={depth} className={`hc-page ${move}`} inert={busy}>
          {children}
        </div>
        {footer && <div className="df">{footer}</div>}
      </div>
      {over}
    </>
  );
}
