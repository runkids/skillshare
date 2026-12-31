/** Have any AI write the hook: say what you want, copy the prompt, paste the answer. */
import { useRef, useState } from 'react';
import { Check, Copy } from 'lucide-react';
import { useT } from '../../i18n';
import { copyText } from '../../lib/copyText';
import { useToast } from '../Toast';
import AgentSelect from '../AgentSelect';
import Button from '../Button';
import { kindOf } from './hookDraft';
import type { Answer, AnswerError } from './hookDraft';
import { agentOfKey, keyLabel } from './hooksView';

export interface Ask {
  to: string;
  want: string;
  reply: string;
  /** Opened from the form: its Agents, moments and command are part of the question. */
  from?: boolean;
}

interface Props {
  ask: Ask;
  setAsk: (a: Ask) => void;
  /** Keys a new hook can be written for. */
  keys: string[];
  accounts: Record<string, string>;
  prompt: string;
  got: Answer | AnswerError | null;
  /** The answer's moments in words. */
  when: string;
}

export default function HookAsk({ ask, setAsk, keys, accounts, prompt, got, when }: Props) {
  const t = useT();
  const { toast } = useToast();
  // The prompt that was copied: a changed one has not been.
  const [copiedText, setCopiedText] = useState('');
  const copied = copiedText === prompt;
  const [miss, setMiss] = useState(false);
  const want = useRef<HTMLTextAreaElement>(null);
  const copy = async () => {
    if (!ask.want.trim()) {
      setMiss(true);
      return want.current?.focus();
    }
    try {
      await copyText(prompt);
      setCopiedText(prompt);
    } catch {
      toast(t('hooks.compose.ask.copyFailed'), 'error');
    }
  };
  const row = (title: string, body: string, mono?: boolean) =>
    body && (
      <div className="hc-got">
        <b>{title}</b>
        <span className={mono ? 'font-mono !text-[12.5px]' : ''}>{body}</span>
      </div>
    );
  const answer = got && typeof got !== 'string' ? got : null;
  return (
    <div className="ss-pair hc-body even">
      <div className="l hc-paste">
        <h2 className="text-[15px] font-semibold">{t('hooks.compose.ask.say')}</h2>
        <div className="ss-fld">
          <textarea
            ref={want}
            aria-label={t('hooks.compose.ask.wantLabel')}
            aria-invalid={miss}
            className={`ss-inp area !min-h-[84px] ${miss ? 'err' : ''}`}
            value={ask.want}
            placeholder={t('hooks.compose.ask.wantHint')}
            onChange={(e) => {
              setMiss(false);
              setAsk({ ...ask, want: e.target.value });
            }}
          />
          {miss && (
            <span className="text-[13px] text-bad">{t('hooks.compose.ask.wantMissing')}</span>
          )}
        </div>
        {!ask.from && (
          <AgentSelect
            label={t('hooks.compose.ask.where')}
            value={ask.to}
            onChange={(to) => setAsk({ ...ask, to })}
            agents={keys.map((k) => ({ value: k, label: keyLabel(accounts, k) }))}
          />
        )}
        <div className="mt-2 flex items-center gap-3">
          <h2 className="flex-1 text-[15px] font-semibold">{t('hooks.compose.ask.give')}</h2>
          <Button size="sm" variant={copied || ask.reply ? 'secondary' : 'primary'} onClick={copy}>
            {copied ? <Check size={14} /> : <Copy size={14} />}
            {t(copied ? 'hooks.compose.ask.copied' : 'hooks.compose.ask.copy')}
          </Button>
        </div>
        <pre className="hc-prompt" tabIndex={0} aria-label={t('hooks.compose.ask.promptLabel')}>
          {prompt}
        </pre>
      </div>
      <div className="r hc-paste">
        <h2 className="text-[15px] font-semibold">{t('hooks.compose.ask.back')}</h2>
        <textarea
          aria-label={t('hooks.compose.ask.replyLabel')}
          className={`ss-inp area font-mono !min-h-[120px] ${answer ? '' : 'flex-1'} ${typeof got === 'string' ? 'err' : ''}`}
          spellCheck={false}
          value={ask.reply}
          placeholder={t('hooks.compose.ask.replyHint')}
          onChange={(e) => setAsk({ ...ask, reply: e.target.value })}
        />
        <div aria-live="polite" className="flex flex-col gap-3 empty:-mt-3.5">
          {typeof got === 'string' && (
            <p className="text-[13px] text-bad">{t(`hooks.compose.ask.error.${got}`)}</p>
          )}
          {answer && (
            <div className="ss-list">
              {row(t('hooks.compose.ask.does'), answer.note)}
              {row(t('hooks.compose.ask.when'), when)}
              {row(
                t(
                  kindOf(agentOfKey(accounts, ask.to)) === 'code'
                    ? 'hooks.compose.code'
                    : 'hooks.compose.ask.runs',
                ),
                answer.command,
                true,
              )}
              {answer.files.map((f) => (
                <div key={f.name} className="hc-got">
                  <b>{t('hooks.compose.ask.script')}</b>
                  <span>
                    <code>{f.name}</code>
                    <pre>{f.content}</pre>
                  </span>
                </div>
              ))}
              {row(t('hooks.compose.ask.needs'), answer.needs)}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
