import { useId } from 'react';
import type { ReactNode } from 'react';
import { Bot, Check, Database, Folder, Layers, Package, SquareTerminal } from 'lucide-react';
import type { AvailableTarget } from '../../api/client';
import { shortenHome } from '../../lib/paths';
import { useT } from '../../i18n';
import AgentIcon from '../AgentIcon';
import { FieldHelp, JoinField, JoinPanel, JoinRow } from './JoinRow';
import { useHelpAt } from './useHelpAt';

export interface Account {
  agent: string;
  dir: string;
  cli: string;
  dataDir: string;
}

// Muse reads only a folder named muse, under $XDG_CONFIG_HOME. OMP keeps plugins per named
// profile, so only a profile's agent folder gets them.
const exampleFolder = (agent?: AvailableTarget) =>
  agent?.name === 'muse'
    ? '~/.muse-work/muse'
    : agent?.name === 'omp'
      ? '~/.omp/profiles/work/agent'
      : agent
        ? `${shortenHome(agent.configDir!)}-work`
        : '';
// Its names are lower case, as in `internal/plugin/omp_profile.go`; /root is a home in a container.
const OMP_PROFILE =
  /^(~|\/root)[\\/]\.omp[\\/]profiles[\\/](?!(con|prn|aux|nul|com\d|lpt\d)[\\/.])[a-z0-9][a-z0-9._-]{0,63}(?<!\.)[\\/]agent[\\/]?$/;

/** A second config folder of a tool: its rows are joined as soon as the folder is filled in. */
export default function AccountTargetForm({
  agents,
  account,
  dir,
  onAgent,
  onDir,
  onCli,
  onDataDir,
  skillsPath,
  agentsPath,
  cliInvalid,
  dataDirInvalid,
  name,
  nameField,
  disabled,
}: {
  agents: AvailableTarget[];
  account: Account;
  /** The config folder without the spaces and slashes around it */
  dir: string;
  onAgent: (name: string) => void;
  onDir: (v: string) => void;
  onCli: (v: string) => void;
  onDataDir: (v: string) => void;
  /** Where the account's skills and agents go; empty until the folder is filled in */
  skillsPath: string;
  agentsPath: string;
  cliInvalid: boolean;
  dataDirInvalid: boolean;
  name: string;
  nameField: ReactNode;
  disabled: boolean;
}) {
  const t = useT();
  const id = useId();
  const { at, watch } = useHelpAt();
  const agent = agents.find((a) => a.name === account.agent);
  const isMuse = account.agent === 'muse';
  const plugins =
    dir !== '' &&
    !cliInvalid &&
    (isMuse
      ? account.dataDir.trim() !== '' && !dataDirInvalid
      : account.agent !== 'omp' || OMP_PROFILE.test(shortenHome(dir)));
  // Until there is a folder, a row says only what it will be called inside it.
  const inside = (path: string, folder: string) => (
    <span className={`path ${path ? '' : 'text-ink-3'}`} title={path}>
      {path || `…/${folder}`}
    </span>
  );
  return (
    <div className="flex flex-col gap-4" {...watch}>
      <div
        className="flex flex-wrap gap-x-5 gap-y-3"
        role="radiogroup"
        aria-label={t('targets.add.accountAgent')}
      >
        {agents.map((a) => (
          <button
            key={a.name}
            type="button"
            role="radio"
            aria-checked={a.name === account.agent}
            aria-label={a.name}
            className={`ss-tgl ${a.name === account.agent ? 'on' : ''}`}
            onClick={() => onAgent(a.name)}
            disabled={disabled}
          >
            <span className="ic">
              <AgentIcon target={a.name} size={20} />
              <i>
                <Check size={9} strokeWidth={3.5} />
              </i>
            </span>
            {a.name}
          </button>
        ))}
      </div>
      <div className="ss-fld" data-help="dir">
        <label htmlFor="target-config-dir">{t('targets.add.accountFolder')}</label>
        <span className="ss-inp">
          <Folder size={15} className="shrink-0 text-ink-3" />
          <input
            id="target-config-dir"
            dir="ltr"
            className="font-mono"
            autoFocus
            value={account.dir}
            onChange={(e) => onDir(e.target.value)}
            placeholder={exampleFolder(agent)}
            aria-describedby={`${id}dir`}
            spellCheck={false}
            autoComplete="off"
            disabled={disabled}
          />
        </span>
      </div>
      <JoinPanel
        name={name.trim() || `${account.agent}-work`}
        help={
          <FieldHelp
            at={at}
            problems={[
              ...(cliInvalid ? [{ id: `${id}cli`, text: t('targets.add.accountCliInvalid') }] : []),
              ...(dataDirInvalid
                ? [{ id: `${id}data`, text: t('targets.add.accountDataDirInvalid') }]
                : []),
            ]}
            lines={[
              { at: '', text: t('targets.add.createdHint') },
              {
                at: 'dir',
                id: `${id}dir`,
                name: t('targets.add.accountFolder'),
                text: t('targets.add.accountFolderHint', { name: account.agent }),
              },
              {
                at: 'cli',
                id: `${id}cli`,
                name: t('targets.add.accountCli'),
                text: t('targets.add.accountCliHint', { name: account.agent }),
              },
              ...(isMuse
                ? [
                    {
                      at: 'data',
                      id: `${id}data`,
                      name: t('targets.add.accountDataDir'),
                      text: t('targets.add.accountDataDirHint'),
                    },
                  ]
                : []),
              { at: 'name', name: t('targets.add.name'), text: t('targets.add.nameHint') },
            ]}
          />
        }
      >
        <JoinRow icon={Layers} label="Skills" on={skillsPath !== ''}>
          {inside(skillsPath, 'skills')}
        </JoinRow>
        {agent?.agentPath && (
          <JoinRow icon={Bot} label="Agents" on={agentsPath !== ''} delay={0.07}>
            {inside(agentsPath, 'agents')}
          </JoinRow>
        )}
        <JoinRow icon={Package} label="Plugins" on={plugins} delay={0.14} help="cli">
          <JoinField
            id="target-cli"
            help={`${id}cli`}
            label={t('targets.add.accountCli')}
            icon={SquareTerminal}
            value={account.cli}
            onChange={onCli}
            placeholder={account.agent}
            bad={cliInvalid}
            disabled={disabled}
          />
        </JoinRow>
        {isMuse && (
          <JoinRow
            icon={Database}
            label={t('targets.add.accountDataDir')}
            on={plugins}
            delay={0.21}
            help="data"
          >
            <JoinField
              id="target-data-dir"
              help={`${id}data`}
              label={t('targets.add.accountDataDir')}
              icon={Folder}
              value={account.dataDir}
              onChange={onDataDir}
              placeholder={`~/.local/share/${name || 'muse-work'}/muse`}
              bad={dataDirInvalid}
              disabled={disabled}
            />
          </JoinRow>
        )}
      </JoinPanel>
      <div data-help="name">{nameField}</div>
    </div>
  );
}
