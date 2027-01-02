import type { ReactNode } from 'react';
import { Info, ShieldAlert } from 'lucide-react';
import { statusNote, type Finding, type StatusNote } from '../lib/auditMessage';
import { plural, useT } from '../i18n';
import Button from './Button';
import FindingList from './FindingList';

/** Skills of one source the audit kept out, with what it found. */
export type BlockedInstall = {
  source: string;
  names: string[];
  threshold: string;
  findings: Finding[];
};

export type AuditView = { title: string; sub?: ReactNode; body: ReactNode; foot: ReactNode };

/**
 * The steps an install shows after the audit: what it blocked, with Force
 * install, and the findings it let through. Shared by the install dialog and
 * the Update page's New upstream section.
 */
export function useInstallAuditViews() {
  const t = useT();
  const findingsLabel = (n: number) =>
    t(n === 1 ? 'install.finding' : 'install.findings', { count: n });
  const noteText = (n: StatusNote) => {
    switch (n.key) {
      case 'forced':
        return t('install.warnings.forced', { threshold: n.value });
      case 'accepted':
        return t(plural('install.warnings.accepted', Number(n.value)), { count: Number(n.value) });
      case 'belowThreshold':
        return t('install.warnings.belowThreshold', { threshold: n.value });
      case 'skipped':
        return t('install.warnings.skipped');
      default:
        return n.text;
    }
  };

  const blocked = (
    b: BlockedInstall,
    a: { forcing: boolean; locked: boolean; onForce: () => void; onCancel: () => void },
  ): AuditView => ({
    title: t('install.blocked.title'),
    sub: (
      <bdi dir="ltr" className="font-mono">
        {b.source}
      </bdi>
    ),
    body: (
      <>
        <div className="ss-note bad">
          <ShieldAlert size={16} />
          <div className="flex-1">
            <b>
              {b.names.length === 1
                ? t('install.blocked.one', { name: b.names[0] })
                : t('install.blocked.many', { names: b.names.join(', ') })}
            </b>
            {b.threshold && ` ${t('install.blocked.threshold', { threshold: b.threshold })}`}
          </div>
        </div>
        <FindingList
          findings={b.findings}
          showName={b.names.length > 1}
          header={findingsLabel(b.findings.length)}
        />
        <p className="text-[13px] text-ink-2">{t('install.blocked.forceHint')}</p>
      </>
    ),
    foot: (
      <>
        <Button variant="danger" loading={a.forcing} onClick={a.onForce}>
          {t('install.blocked.force')}
        </Button>
        <span className="flex-1" />
        <Button variant="primary" onClick={a.onCancel} disabled={a.locked}>
          {t('common.cancel')}
        </Button>
      </>
    ),
  });

  const warnings = (list: Finding[], onDone: () => void): AuditView => {
    const findings = list.filter((f) => f.severity);
    const notes = new Map<string, string[]>();
    for (const n of list.filter((f) => !f.severity).map((f) => statusNote(f.message))) {
      const name = n.name ?? '';
      notes.set(name, [...(notes.get(name) ?? []), noteText(n)]);
    }
    return {
      title: t('install.warnings.title'),
      body: (
        <>
          {notes.size > 0 && (
            <div className="ss-note inf">
              <Info size={16} />
              <ul className="flex flex-1 flex-col gap-1">
                {[...notes].map(([name, texts]) => (
                  <li key={name} className="flex flex-col">
                    {name && <b className="font-mono">{name}</b>}
                    {texts.map((text, i) => (
                      <span key={i}>{text}</span>
                    ))}
                  </li>
                ))}
              </ul>
            </div>
          )}
          {findings.length > 0 && (
            <>
              <p className="text-[13px] text-ink-2">{t('install.warnings.message')}</p>
              <FindingList findings={findings} showName header={findingsLabel(findings.length)} />
            </>
          )}
        </>
      ),
      foot: (
        <Button variant="primary" onClick={onDone}>
          {t('install.done')}
        </Button>
      ),
    };
  };

  return { blocked, warnings };
}
