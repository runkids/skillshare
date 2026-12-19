import { useTracking } from './usePluginTracking';
import type { PluginBinding, PluginRequest, PluginTracking } from '../../api/plugins';
import { useT } from '../../i18n';
import Button from '../Button';
import DialogHeader from '../DialogHeader';
import DialogShell from '../DialogShell';
import { Checkbox, Input } from '../Input';

export function TrackingFields({
  draft,
  busy,
  optional,
  supported = true,
}: {
  draft: ReturnType<typeof useTracking>;
  busy: boolean;
  optional?: boolean;
  supported?: boolean;
}) {
  const t = useT();
  return (
    <div className="flex flex-col gap-2">
      {supported && (
        <Checkbox
          size="sm"
          label={t('plugins.trackRelease')}
          checked={draft.release}
          disabled={busy}
          onChange={draft.setRelease}
        />
      )}
      {draft.release ? (
        <>
          <Input
            label={t('plugins.tagPrefix')}
            size="sm"
            className="font-mono"
            value={draft.prefix}
            disabled={busy}
            spellCheck={false}
            onChange={(e) => draft.setPrefix(e.target.value)}
          />
          <span className="text-xs text-ink-3">{t('plugins.prefixHelp')}</span>
        </>
      ) : (
        <Input
          label={
            <span className="flex flex-wrap items-center gap-1.5 text-xs text-ink-2">
              {t('plugins.sourceRef')}
              {optional && <span className="font-normal text-ink-3">{t('plugins.optional')}</span>}
            </span>
          }
          placeholder="main"
          size="sm"
          className="font-mono"
          value={draft.ref}
          disabled={busy}
          spellCheck={false}
          onChange={(e) => draft.setRef(e.target.value)}
        />
      )}
    </div>
  );
}

type Revision = PluginTracking & { releaseTag?: string; commit?: string; sourceRef?: string };
export function ReleaseDetails({
  binding,
  previous,
  label,
}: {
  binding?: Revision;
  previous?: Revision;
  label?: string;
}) {
  const t = useT();
  if (
    !binding ||
    (!binding.track && !previous?.track && !binding.releaseTag && !(previous && binding.sourceRef))
  )
    return null;
  const revision = (b: Revision) => [b.releaseTag, b.commit].filter(Boolean).join(' · ');
  const movement = [
    previous?.commit && binding.commit && previous.commit !== binding.commit && revision(previous),
    revision(binding),
  ]
    .filter(Boolean)
    .join(' → ');
  return (
    <span className="break-all text-xs text-ink-2">
      {label && <>{label} · </>}
      {binding.track ? (
        <>
          {t('plugins.trackRelease')} · {t('plugins.tagPrefix')}{' '}
          <code>{JSON.stringify(binding.tagPrefix ?? 'v')}</code>
        </>
      ) : (
        binding.sourceRef
      )}
      {movement && <span className="font-mono"> · {movement}</span>}
    </span>
  );
}

export function TrackingDialog({
  name,
  target,
  label,
  binding,
  busy,
  failure,
  onClose,
  onPreview,
}: {
  name: string;
  target: string;
  label: string;
  binding: PluginBinding;
  busy: boolean;
  failure: string;
  onClose: () => void;
  onPreview: (r: PluginRequest) => void;
}) {
  const t = useT();
  const draft = useTracking(binding);
  const sourceRef = draft.ref.trim();
  return (
    <DialogShell
      open
      onClose={onClose}
      preventClose={busy}
      ariaLabel={t('plugins.tracking')}
      padding="none"
    >
      <DialogHeader
        title={t('plugins.tracking')}
        subtitle={name + ' · ' + label}
        onClose={onClose}
        closeDisabled={busy}
      />
      <div className="db flex flex-col gap-3 overflow-y-auto">
        <ReleaseDetails binding={binding} />
        <TrackingFields draft={draft} busy={busy} />
        {failure && (
          <span role="alert" className="text-sm text-bad">
            {failure}
          </span>
        )}
      </div>
      <div className="df">
        <Button variant="ghost" disabled={busy} onClick={onClose}>
          {t('common.cancel')}
        </Button>
        <Button
          loading={busy}
          disabled={!draft.release && !sourceRef}
          onClick={() =>
            onPreview({
              action: 'update',
              name,
              targets: [target],
              ...(draft.policy ?? { sourceRef }),
            })
          }
        >
          {t('plugins.preview')}
        </Button>
      </div>
    </DialogShell>
  );
}
