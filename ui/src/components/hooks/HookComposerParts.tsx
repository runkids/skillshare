/** The composer's numbered sections and its "when" section. */
import { Fragment, useState, type ReactNode } from 'react';
import { Check, GitBranch, GitCommitHorizontal, GitMerge, PenLine, Upload, X } from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useT } from '../../i18n';
import AgentIcon from '../AgentIcon';
import IconButton from '../IconButton';
import Tooltip from '../Tooltip';
import { COLS, TOOLS } from './hookMoments';
import type { Tool } from './hookMoments';
import { ICON } from './hooksBoardData';
import { GIT_EVENTS, badMatcher, toolSlot } from './hookDraft';
import type { Draft, NameProblem } from './hookDraft';
import { TOOL_ICON, momentName, rich } from './hookText';

const SLOT_ICON: Record<string, LucideIcon> = {
  ...ICON,
  'pre-commit': GitCommitHorizontal,
  'commit-msg': PenLine,
  'pre-push': Upload,
  'post-merge': GitMerge,
  'post-checkout': GitBranch,
};
export function Block({
  n,
  title,
  children,
  aside,
}: {
  n?: number;
  title: string;
  children: ReactNode;
  aside?: ReactNode;
}) {
  return (
    <section className="hc-block">
      <div className="flex min-h-7 items-center gap-2">
        <h2 className="flex-1 text-[15px] font-semibold">
          {n && <span className="mr-1.5 text-ink-3">{n}.</span>}
          {title}
        </h2>
        {aside}
      </div>
      {children}
    </section>
  );
}

interface WhenProps {
  d: Draft;
  set: (p: Partial<Draft>) => void;
  taken: string[];
  onToggle: (slot: string) => void;
  /** Whether any picked Agent has the moment. */
  offered: (slot: string) => boolean;
  missing: boolean;
  bad: boolean;
  setHint: (slot: string | null) => void;
}

export function When({ d, set, taken, onToggle, offered, missing, bad, setHint }: WhenProps) {
  const t = useT();
  const [typed, setTyped] = useState(Boolean(d.raw));
  const [said, setSaid] = useState<string | null>(null);
  const slots: readonly string[] = d.kind === 'git' ? GIT_EVENTS : COLS;
  const hintOf = (slot: string) => t(`hooks.compose.hint.${slot}`);
  return (
    <Block
      n={1}
      title={t('hooks.compose.when')}
      aside={
        <p role="status" className={`text-[13px] ${missing && !said ? 'text-bad' : 'text-ink-2'}`}>
          {said
            ? hintOf(said)
            : t(missing ? 'hooks.compose.whenMissing' : 'hooks.compose.whenMany')}
        </p>
      }
    >
      <div className={`hc-rail ${d.kind}`} role="group" aria-label={t('hooks.compose.when')}>
        {slots.map((slot) => {
          const on = taken.includes(slot);
          const Icon = SLOT_ICON[slot];
          const none = !on && !offered(slot);
          const show = () => {
            setSaid(slot);
            setHint(slot);
          };
          const hide = () => {
            setSaid(null);
            setHint(null);
          };
          const button = (
            <button
              type="button"
              aria-pressed={on}
              aria-disabled={none || undefined}
              aria-label={`${momentName(t, slot)}${t('hooks.compose.sep')}${none ? t('hooks.compose.noMoment') : hintOf(slot)}`}
              className="hc-mo"
              onClick={() => !none && onToggle(slot)}
              onPointerEnter={(e) => e.pointerType === 'mouse' && show()}
              onPointerLeave={hide}
              onFocus={(e) => e.target.matches(':focus-visible') && show()}
              onBlur={hide}
            >
              <Icon size={18} data-mo={none ? undefined : slot} />
              <span>{momentName(t, slot)}</span>
            </button>
          );
          return none ? (
            <Tooltip key={slot} content={t('hooks.compose.noMoment')}>
              {button}
            </Tooltip>
          ) : (
            <Fragment key={slot}>{button}</Fragment>
          );
        })}
      </div>
      {taken.some(toolSlot) && (
        <div className="hc-tools" role="group" aria-label={t('hooks.compose.tools')}>
          <span>{t('hooks.compose.tools')}</span>
          {typed ? (
            <div className="hc-raw">
              <input
                autoFocus={!d.raw}
                aria-label={t('hooks.compose.toolName')}
                className="ss-inp font-mono"
                value={d.raw ?? ''}
                placeholder="mcp__github__.*"
                onChange={(e) => set({ raw: e.target.value || undefined })}
              />
              <IconButton
                icon={<X size={15} />}
                label={t('hooks.compose.toolsBack')}
                onClick={() => {
                  setTyped(false);
                  set({ raw: undefined });
                }}
              />
              {badMatcher(d.raw) && (
                <span className="basis-full text-[13px] text-bad">
                  {t('hooks.compose.badRegex')}
                </span>
              )}
            </div>
          ) : (
            <>
              {TOOLS.map((tool: Tool) => {
                const on = d.tools.includes(tool);
                const Icon = TOOL_ICON[tool];
                return (
                  <button
                    key={tool}
                    type="button"
                    aria-pressed={on}
                    className={`hc-pick tool ${bad ? 'bad' : ''}`}
                    onClick={() => {
                      const next = on
                        ? d.tools.filter((x) => x !== tool)
                        : TOOLS.filter((x) => x === tool || d.tools.includes(x));
                      if (next.length) set({ tools: next });
                    }}
                  >
                    <Icon size={14} />
                    {t(`hooks.compose.tool.${tool}`)}
                  </button>
                );
              })}
              <button type="button" className="hc-other" onClick={() => setTyped(true)}>
                {t('hooks.compose.byName')}
              </button>
            </>
          )}
        </div>
      )}
    </Block>
  );
}

/** One Agent to tick, or to pick where only one can be; `why` says what keeps it from being ticked. */
export function AgentToggle({
  agent,
  label,
  on,
  one,
  why,
  onToggle,
}: {
  agent: string;
  label: string;
  on: boolean;
  one?: boolean;
  why?: string;
  onToggle: () => void;
}) {
  const t = useT();
  const button = (
    <button
      type="button"
      role={one ? 'radio' : 'checkbox'}
      aria-checked={on}
      aria-disabled={why ? true : undefined}
      aria-label={why ? `${label}${t('hooks.compose.sep')}${why}` : label}
      className={`ss-tgl hc-ag ${on ? 'on' : ''}`}
      onClick={() => !why && onToggle()}
    >
      <span className="ic">
        <AgentIcon target={agent} size={20} />
        <i>
          <Check size={9} strokeWidth={3.5} />
        </i>
      </span>
      <span className="flex min-w-0 flex-col">
        {label}
        {why && <small>{why}</small>}
      </span>
    </button>
  );
  return why ? <Tooltip content={why}>{button}</Tooltip> : button;
}

/** What the hook is called: the line people read, and its name in the config file. */
export function Naming({
  n,
  note,
  onNote,
  placeholder,
  name,
  problem,
  typing,
  autoFocus,
  onName,
  onRename,
  children,
}: {
  n?: number;
  note: string;
  onNote: (note: string) => void;
  placeholder: string;
  name: string;
  problem?: NameProblem;
  /** The name is being typed; otherwise it is only said. */
  typing: boolean;
  autoFocus?: boolean;
  onName: (name: string) => void;
  /** Absent for a saved hook, whose name stays. */
  onRename?: () => void;
  children?: ReactNode;
}) {
  const t = useT();
  return (
    <Block n={n} title={t('hooks.compose.naming')}>
      <input
        aria-label={t('hooks.compose.note')}
        className="ss-inp"
        value={note}
        placeholder={placeholder}
        onChange={(e) => onNote(e.target.value)}
      />
      {typing ? (
        <div className="ss-fld">
          <span>{t('hooks.compose.nameInFile')}</span>
          <input
            autoFocus={autoFocus}
            data-f="name"
            aria-label={t('hooks.compose.nameLabel')}
            aria-invalid={Boolean(problem)}
            className={`ss-inp font-mono ${problem ? 'err' : ''}`}
            value={name}
            placeholder="run-tests"
            onChange={(e) => onName(e.target.value)}
          />
          {problem && (
            <span className="text-[13px] text-bad">{t(`hooks.compose.name.${problem}`)}</span>
          )}
        </div>
      ) : (
        name && (
          <p className="-my-1 flex flex-wrap items-baseline gap-x-2 text-[13px] text-ink-2">
            <span className="min-w-0 [overflow-wrap:anywhere]">
              {rich(t('hooks.compose.calledInFile'), {
                name: <code className="font-mono text-[12.5px] text-ink">{name}</code>,
              })}
            </span>
            {onRename && (
              <button
                type="button"
                className="hc-other underline underline-offset-2"
                onClick={onRename}
              >
                {t('hooks.compose.rename')}
              </button>
            )}
          </p>
        )
      )}
      {children}
    </Block>
  );
}
