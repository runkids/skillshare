import CodeEditor from '../CodeEditor';
import { useT } from '../../i18n';
import { ExampleLabel, InfoTip } from './PiSettingsFields';
import { targetLabel } from './mcpView';
import { parseAgentOptions } from './mcpServerDraft';

interface Props {
  agent: string;
  text: string;
  /** Whether a ticked target writes to this Agent; unticked, the fields are kept but not written. */
  ticked: boolean;
  onChange: (text: string) => void;
  disabled: boolean;
}

// Saved unedited, an example must not loosen the Agent: Codex "approve" would run every tool without asking.
const examples: Record<string, string> = {
  codex: '{\n  "default_tools_approval_mode": "prompt"\n}',
  claude: '{\n  "timeout": 600000\n}',
};

/** One Agent's native per-server fields, written as given into its entry. */
export default function AgentOptionsFields({ agent, text, ticked, onChange, disabled }: Props) {
  const t = useT();
  const name = targetLabel(agent);
  const label = t('mcp.agentOptions', { agent: name });
  const error =
    text.trim() && !parseAgentOptions(text) ? t('mcp.agentOptionsInvalid', { agent: name }) : '';
  return (
    <>
      <div className="ss-fld">
        <div className="flex items-center gap-1">
          <span className="text-[13px] font-semibold">{name}</span>
          <InfoTip label={t('mcp.agentSettingsInfo')} content={t('mcp.agentSettingsTip')} />
        </div>
        <span className="hp">
          {ticked
            ? t('mcp.nav.agentHint', { agent: name })
            : t('mcp.nav.agentUnticked', { agent: name, targets: t('mcp.targets') })}
        </span>
      </div>
      <div className="ss-fld">
        {/* Only a real example: a made-up field would be written into the Agent's config. */}
        <ExampleLabel
          label={label}
          disabled={disabled}
          onInsert={examples[agent] && !text.trim() ? () => onChange(examples[agent]) : undefined}
        />
        <CodeEditor
          value={text}
          onChange={onChange}
          lang="json"
          placeholder={examples[agent] ?? '{\n  "field": "value"\n}'}
          ariaLabel={label}
          disabled={disabled}
          minHeight="96px"
        />
        {error ? (
          <span className="hp !text-bad">{error}</span>
        ) : (
          <span className="hp">{t('mcp.agentOptionsHint')}</span>
        )}
      </div>
    </>
  );
}
