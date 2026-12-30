import { useState } from 'react';
import { Check } from 'lucide-react';
import { api, type CLISkill } from '../api/client';
import { useT } from '../i18n';
import { requestFailure, type CLIFailure } from '../lib/cliCommand';
import Button from './Button';
import CLIPicture from './CLIPicture';
import CommandBlock from './CommandBlock';
import DialogHeader from './DialogHeader';
import DialogShell from './DialogShell';
import { useToast } from './Toast';

/** Asks before a CLI's command, or its GitHub folder, starts to update a skill; also where a failed one is repaired. */
export default function CLIUpdateDialog({
  skill,
  failure,
  canEnterCommand,
  onClose,
  onDone,
}: {
  skill: CLISkill;
  failure?: CLIFailure;
  canEnterCommand: boolean;
  onClose: () => void;
  onDone: () => void;
}) {
  const t = useT();
  const { toast } = useToast();
  const [busy, setBusy] = useState(false);
  const [failed, setFailed] = useState(failure);
  const [command, setCommand] = useState(skill.listedCommand ?? '');
  const name = skill.path.split('/').pop()!;
  const cli = { cli: skill.label, name };
  // Without the box, the command Skillshare knows is still one it can run.
  const canRepair = !!failed && !failed.missing && !failed.other && !!skill.command;
  const canType = canRepair && canEnterCommand;
  const next = failed ? command.trim() : (skill.command ?? '');

  const run = async () => {
    setBusy(true);
    try {
      const { results, notes } = await api.updateCliSkills([skill.path], next || undefined);
      const problem = results.find((r) => r.action !== 'updated');
      if (problem) {
        setFailed({ message: problem.message ?? '', other: true });
        return;
      }
      for (const note of notes ?? []) toast(note, 'warning');
      onDone();
    } catch (e) {
      setFailed(requestFailure(e, skill.label, t));
    } finally {
      setBusy(false);
    }
  };

  const title = t(failed ? 'cliSkills.failed.title' : 'cliSkills.accept.title', cli);
  return (
    <DialogShell
      open
      onClose={onClose}
      padding="none"
      preventClose={busy}
      ariaLabel={title}
      className="!max-w-[700px]"
    >
      <DialogHeader title={title} onClose={onClose} closeDisabled={busy} />
      {/* The question and what went wrong share the dialog, so one fades in over the other. */}
      <div
        key={failed ? 'failed' : 'ask'}
        className={`db min-h-0 overflow-y-auto ${failed ? 'animate-fade-in' : ''}`}
      >
        {failed ? (
          <>
            <p className="m-0 text-[13.5px]">
              {t(
                failed.other
                  ? 'cliSkills.failed.kept'
                  : failed.missing
                    ? 'cliSkills.failed.keptMissing'
                    : 'cliSkills.failed.changed',
                cli,
              )}
            </p>
            {!failed.missing && (
              <div className="flex flex-col gap-2">
                <span className="text-[13px] font-semibold">
                  {t(failed.other ? 'cliSkills.failed.reason' : 'cliSkills.failed.message', cli)}
                </span>
                <pre className="m-0 max-h-[200px] overflow-auto rounded-[var(--r-ctl)] bg-bad-bg px-3 py-2.5 font-mono text-[13px] whitespace-pre-wrap text-bad [overflow-wrap:anywhere]">
                  {failed.message}
                </pre>
              </div>
            )}
            {canType ? (
              <label className="ss-fld">
                <span className="text-[13px] font-semibold">
                  {t('cliSkills.failed.paste', cli)}
                </span>
                <span className="ss-inp">
                  <input
                    autoFocus
                    className="font-mono"
                    value={command}
                    onChange={(e) => setCommand(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter' && next && !busy) void run();
                    }}
                    placeholder={`${skill.command!.split(/\s+/)[0]} …`}
                    disabled={busy}
                    spellCheck={false}
                  />
                </span>
                <span className="hp">{t('cliSkills.runsHere')}</span>
              </label>
            ) : (
              canRepair && (
                <>
                  <p className="m-0 text-[13px] text-ink-2">{t('cliSkills.thisComputer')}</p>
                  {next && <CommandBlock label={t('cliSkills.accept.runs')} commands={[next]} />}
                </>
              )
            )}
          </>
        ) : (
          <>
            <CLIPicture id={skill.provider} label={skill.label} skills={[name]} update />
            <p className="m-0 text-[13.5px] text-ink-2">{t('cliSkills.accept.body', cli)}</p>
            {skill.command ? (
              <CommandBlock label={t('cliSkills.accept.runs')} commands={[skill.command]} />
            ) : (
              <CommandBlock
                label={t('cliSkills.accept.downloads')}
                commands={[`github.com/${skill.repo}/${name}`]}
              />
            )}
          </>
        )}
      </div>
      <div className="df">
        <Button variant="ghost" onClick={onClose} disabled={busy}>
          {t(failed ? 'cliSkills.failed.later' : 'common.cancel')}
        </Button>
        {(!failed || canType || (canRepair && !!next)) && (
          <Button
            variant="primary"
            onClick={() => void run()}
            loading={busy}
            disabled={!!failed && !next}
          >
            {!busy && <Check size={15} />}
            {t('cliSkills.accept.run')}
          </Button>
        )}
      </div>
    </DialogShell>
  );
}
