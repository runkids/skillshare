/** Pasting is a way in of its own: the text on the left, the hooks the server reads in it on the right. */
import { ClipboardPaste, WandSparkles } from 'lucide-react';
import type { HookCandidate } from '../../api/hooks';
import { plural, useT } from '../../i18n';
import AgentIcon from '../AgentIcon';
import AgentSelect from '../AgentSelect';
import Button from '../Button';
import IconButton from '../IconButton';
import CodeEditor from '../CodeEditor';
import EmptyState from '../EmptyState';
import FormatCodeButton from './FormatCodeButton';
import { pretty } from './HookCode';
import type { Paste, usePasted } from './hookPaste';
import { agentOfKey, eventsToRows, hookMessage, isCodeAgent, keyLabel } from './hooksView';

const tidy = (text: string) => {
  try {
    return pretty(JSON.parse(text));
  } catch {
    return text;
  }
};

const isJSON = (text: string) => {
  try {
    JSON.parse(text);
    return true;
  } catch {
    return false;
  }
};

/** What one found hook runs, for its row. */
const summary = (c: HookCandidate) =>
  Object.values(c.entry.bindings)
    .slice(0, 1)
    .flatMap((b) => {
      const rows = eventsToRows(b.events) ?? [];
      return [...rows.map((r) => `${r.event}: ${r.command}`), b.code?.trim().split('\n')[0] ?? ''];
    })
    .filter(Boolean)
    .join(' · ');

interface Props {
  paste: Paste;
  setPaste: (p: Paste) => void;
  keys: string[];
  accounts: Record<string, string>;
  found: ReturnType<typeof usePasted>;
  /** The name it is saved under, which differs when its own is taken. */
  nameOf: (c: HookCandidate) => string;
  onUse: (c: HookCandidate) => void;
  busy: boolean;
}

export default function HookComposerPaste({
  paste,
  setPaste,
  keys,
  accounts,
  found,
  nameOf,
  onUse,
  busy,
}: Props) {
  const t = useT();
  const agentOf = (key: string) => agentOfKey(accounts, key);
  /** These Agents run a file of code, not settings. */
  const code = isCodeAgent(agentOf(paste.agent));
  const got = paste.text.trim() ? found.data : undefined;
  return (
    <div className="ss-pair hc-body">
      <div className="l hc-paste">
        <AgentSelect
          label={t('hooks.compose.paste.whose')}
          value={paste.agent}
          onChange={(agent) => setPaste({ ...paste, agent })}
          agents={keys.map((a) => ({
            value: a,
            label: keyLabel(accounts, a),
            icon: <AgentIcon target={agentOf(a)} size={16} />,
          }))}
        />
        <div className="ss-fld min-h-0 !shrink flex-1">
          <span className="flex min-h-7 items-center text-[13px] font-semibold">
            <span className="flex-1">{t('hooks.compose.paste.text')}</span>
            {code && paste.text.trim() && (
              <FormatCodeButton
                value={paste.text}
                onChange={(text) => setPaste({ ...paste, text })}
              />
            )}
            {!code && tidy(paste.text) !== paste.text && (
              <IconButton
                size="sm"
                icon={<WandSparkles size={14} />}
                label={t('hooks.format')}
                onClick={() => setPaste({ ...paste, text: tidy(paste.text) })}
              />
            )}
          </span>
          <CodeEditor
            lang={code ? 'typescript' : 'json'}
            fill
            wrap
            ariaLabel={t('hooks.compose.paste.text')}
            className={`min-h-[180px] flex-1 ${found.error && paste.text.trim() ? '!border-bad' : ''}`}
            value={paste.text}
            placeholder={code ? undefined : '{ "hooks": { "Stop": [ … ] } }'}
            onChange={(text) => setPaste({ ...paste, text })}
          />
        </div>
      </div>
      <div className="r hc-paste found" aria-live="polite">
        {!paste.text.trim() && (
          <EmptyState compact icon={ClipboardPaste} description={t('hooks.compose.paste.empty')} />
        )}
        {paste.text.trim() && found.error && (
          <p className="text-[13px] text-bad [overflow-wrap:anywhere]">
            {code || isJSON(paste.text) ? found.error.message : t('hooks.compose.paste.badJson')}
          </p>
        )}
        {got && got.length === 0 && (
          <p className="text-[13px] text-bad">
            {t('hooks.compose.paste.none', { agent: keyLabel(accounts, paste.agent) })}
          </p>
        )}
        {got && got.length > 0 && (
          <>
            <h2 className="text-[15px] font-semibold">
              {t(plural('hooks.compose.paste.found', got.length), { count: got.length })}
            </h2>
            <div className="ss-list">
              {got.map((c, i) => (
                <div key={i} className="ss-r !min-h-[56px]">
                  <span className="flex min-w-0 flex-1 flex-col">
                    <b className="truncate text-[13px] font-semibold">{nameOf(c)}</b>
                    <code className="truncate font-mono text-xs text-ink-3">{summary(c)}</code>
                    {[...(c.problems ?? []), ...(c.warnings ?? [])].map((p) => (
                      <span
                        key={p}
                        className={`text-[12.5px] [overflow-wrap:anywhere] ${c.problems?.includes(p) ? 'text-bad' : 'text-warn'}`}
                      >
                        {hookMessage(t, p)}
                      </span>
                    ))}
                  </span>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={busy || Boolean(c.problems?.length)}
                    onClick={() => onUse(c)}
                  >
                    {t(got.length > 1 ? 'hooks.compose.paste.useOnly' : 'hooks.compose.paste.use')}
                  </Button>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  );
}
