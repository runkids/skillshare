import type { ReactNode } from 'react';
import type { LucideIcon } from 'lucide-react';
import { useT } from '../../i18n';
import { Bit, Rail } from '../explain/Explain';

/** What skillshare has on the left, where a tool reads it on the right. `children` are JoinRows. */
export function JoinPanel({
  name,
  help,
  children,
}: {
  name: string;
  help?: ReactNode;
  children: ReactNode;
}) {
  const t = useT();
  return (
    <div className="ss-join">
      <div className="ss-join-h" dir="ltr">
        <span>{t('targets.add.source')}</span>
        <span>{t('targets.add.readsAt', { name })}</span>
      </div>
      <div className="ss-join-b" dir="ltr">
        {children}
      </div>
      {help}
    </div>
  );
}

/** One thing skillshare syncs, joined to its place by a line once `on`. */
export function JoinRow({
  icon: Icon,
  label,
  on,
  delay,
  control,
  help,
  children,
}: {
  icon: LucideIcon;
  label: ReactNode;
  on: boolean;
  delay?: number;
  /** Sits in the left box, after the label */
  control?: ReactNode;
  /** The FieldHelp line shown while something in the row has the focus */
  help?: string;
  children: ReactNode;
}) {
  return (
    <div className={`ss-join-r ${on ? 'on' : ''}`} data-help={help}>
      <span className="what">
        <Icon size={15} />
        <span className="t">{label}</span>
        {control}
      </span>
      <span className="way" aria-hidden="true">
        <Rail on={on} y={19} delay={delay} />
        <Bit on={on} from="small" delay={(delay ?? 0) + 0.38} className="end" />
      </span>
      <div className="where">{children}</div>
    </div>
  );
}

/** A path or command in a JoinRow. The FieldHelp line with the id `help` describes it. */
export function JoinField({
  id,
  help,
  label,
  icon: Icon,
  value,
  onChange,
  placeholder,
  bad = false,
  disabled,
}: {
  id: string;
  help: string;
  label: string;
  icon: LucideIcon;
  value: string;
  onChange: (v: string) => void;
  placeholder: string;
  bad?: boolean;
  disabled: boolean;
}) {
  return (
    <span className={`ss-inp ${bad ? 'err' : ''}`}>
      <Icon size={15} className="shrink-0 text-ink-3" />
      <input
        id={id}
        className="font-mono"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        aria-label={label}
        aria-describedby={help}
        aria-invalid={bad || undefined}
        spellCheck={false}
        autoComplete="off"
        disabled={disabled}
      />
    </span>
  );
}

export interface HelpLine {
  /** The `data-help` it belongs to; empty for the line shown when nothing has the focus */
  at: string;
  /** Lets a field name this line in `aria-describedby` */
  id?: string;
  name?: string;
  text: string;
}

/** One line under a form, about the field in focus. Problems stay up whatever has the focus. */
export function FieldHelp({
  at,
  lines,
  problems = [],
}: {
  at: string;
  lines: HelpLine[];
  /** Each takes over the `id` of the line about its field */
  problems?: { id: string; text: string }[];
}) {
  const shown = problems.length > 0 ? null : (lines.find((l) => l.at === at) ?? lines[0]).at;
  return (
    <div className="ss-join-help">
      {lines.map((l) => (
        <span
          key={l.at}
          id={problems.some((p) => p.id === l.id) ? undefined : l.id}
          className={`ss-ex-bit below ${shown === l.at ? 'on' : ''}`}
          aria-hidden={shown !== l.at}
        >
          {l.name && <b>{l.name}</b>}
          {l.text}
        </span>
      ))}
      {problems.length > 0 && (
        <span className="flex flex-col gap-1 text-bad">
          {problems.map((p) => (
            <span key={p.id} id={p.id}>
              {p.text}
            </span>
          ))}
        </span>
      )}
    </div>
  );
}
