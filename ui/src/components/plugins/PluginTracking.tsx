import { Fragment } from 'react';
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
  // No wrapper: the checkbox takes its own line, so the field below stays level with its neighbour in a grid.
  return (
    <>
      {supported && (
        <Checkbox
          size="sm"
          className="col-span-full justify-self-start"
          label={t('plugins.trackRelease')}
          checked={draft.release}
          disabled={busy}
          onChange={draft.setRelease}
        />
      )}
      {draft.release ? (
        <div className="flex flex-col gap-1.5">
          <Input
            label={
              <span className="flex items-center text-xs text-ink-2">{t('plugins.tagPrefix')}</span>
            }
            size="sm"
            className="font-mono"
            value={draft.prefix}
            disabled={busy}
            spellCheck={false}
            onChange={(e) => draft.setPrefix(e.target.value)}
          />
          <span className="text-xs text-ink-3">{t('plugins.prefixHelp')}</span>
        </div>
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
    </>
  );
}

type Revision = PluginTracking & { releaseTag?: string; commit?: string; sourceRef?: string };
// Each part is its own box: a line breaks between parts, not at a hyphen or inside `tag · commit`.
const boxes = (text: string, separator: string) =>
  text.split(separator).map((part, i) => (
    <Fragment key={i}>
      {i > 0 && separator}
      <span className="inline-block">{part}</span>
    </Fragment>
  ));
// A tag the prefix selects, read as release_resolver.go does: the prefix, then three numbers.
const selects = (prefix: string, tag = '') =>
  tag.startsWith(prefix) && /^\d+\.\d+\.\d+/.test(tag.slice(prefix.length));
/**
 * `row` names only the release followed and `installed` only the tag and commit; without `show` it
 * is the policy and what it moves.
 */
export function ReleaseDetails({
  binding,
  previous,
  label,
  show,
}: {
  binding?: Revision;
  previous?: Revision;
  label?: string;
  show?: 'row' | 'installed';
}) {
  const t = useT();
  if (
    !binding ||
    (!binding.track && !previous?.track && !binding.releaseTag && !(previous && binding.sourceRef))
  )
    return null;
  const prefix = binding.tagPrefix ?? 'v';
  // A saved policy can be ahead of what is applied (a disabled binding): only a tag it selects is its release.
  const applied = (b: Revision) => !b.track || selects(b.tagPrefix ?? 'v', b.releaseTag);
  const revision = (b: Revision, length?: number) =>
    applied(b) ? [b.releaseTag, b.commit?.slice(0, length)].filter(Boolean).join(' · ') : '';
  const movement = (length?: number) =>
    [
      previous?.commit &&
        binding.commit &&
        previous.commit !== binding.commit &&
        revision(previous, length),
      revision(binding, length),
    ]
      .filter(Boolean)
      .join(' → ');
  const policy = `${t('plugins.trackRelease')} · ${t('plugins.tagPrefix')} ${JSON.stringify(prefix)}`;
  if (show === 'row') {
    if (!binding.track) return null;
    return (
      <span
        className="truncate text-xs text-ink-2"
        title={[policy, movement()].filter(Boolean).join(' · ')}
      >
        {label && <>{label} · </>}
        <span className="font-mono">{applied(binding) ? binding.releaseTag : `${prefix}*`}</span>
      </span>
    );
  }
  const moved = movement(7);
  if (show === 'installed' && !moved) return null;
  return (
    <span className="break-words text-xs text-ink-2" title={movement() || undefined}>
      {label && <>{label} · </>}
      {show !== 'installed' && (
        <>
          {binding.track ? (
            <>
              {boxes(`${t('plugins.trackRelease')} · ${t('plugins.tagPrefix')}`, ' ')}{' '}
              <code className="inline-block">{JSON.stringify(prefix)}</code>
            </>
          ) : (
            boxes(binding.sourceRef ?? '', ' ')
          )}
          {moved && ' · '}
        </>
      )}
      <span className="font-mono">{boxes(moved, ' → ')}</span>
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
        <ReleaseDetails binding={binding} show="installed" />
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
