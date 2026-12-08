import { AlertTriangle } from 'lucide-react';
import type { SharedFileStatus } from '../api/client';
import { useT } from '../i18n';
import { shortenHome } from '../lib/paths';

const REASONS = new Set([
  'missing',
  'unreadable',
  'parse',
  'version',
  'newer-section',
  'machine-key',
  'unknown-key',
  'privacy',
  'entry',
]);

/** Shown while config.yaml points at a shared settings file this machine cannot apply. */
export default function SharedFileNotice({ status }: { status?: SharedFileStatus | null }) {
  const t = useT();
  const unavailable = status?.unavailable;
  if (!unavailable) return null;

  // Name where the problem is, never the value: the API sends locations only.
  const finding = unavailable.findings?.[0];
  const details = [
    finding?.entry && t('sharedFile.detail.entry', { name: finding.entry }),
    finding?.key && t('sharedFile.detail.key', { key: finding.key }),
    finding?.rule && t('sharedFile.detail.rule', { rule: finding.rule }),
    finding?.line ? t('sharedFile.detail.line', { line: finding.line }) : '',
  ].filter(Boolean);
  // A `shared.*` key is a setting in config.yaml, not in the shared file.
  const configKey = finding?.key?.startsWith('shared.') ? finding.key : '';
  const reason = configKey
    ? t('sharedFile.reason.config')
    : REASONS.has(unavailable.reason)
      ? t(`sharedFile.reason.${unavailable.reason}`)
      : unavailable.reason;

  return (
    <div className="ss-note warn">
      <AlertTriangle size={16} />
      <span className="flex-1 break-words">
        {t('sharedFile.notApplied', {
          path: shortenHome(unavailable.path || (status?.path ?? '')),
          reason: details.length ? `${reason} (${details.join(', ')})` : reason,
          repair: configKey
            ? t('sharedFile.repairConfig', { key: configKey })
            : t('sharedFile.repair'),
        })}
      </span>
    </div>
  );
}
