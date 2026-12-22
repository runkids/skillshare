import { useT } from '../../i18n';
import Button from '../Button';
import BundleUpdatePrompt from './BundleUpdatePrompt';
import { bundleChange } from './bundleView';
import { useBundleActions, useBundles } from './useBundles';

/** The version a plugin would move to, with the link that updates it; nothing when it is current. */
export default function BundleVersion({ name }: { name: string }) {
  const t = useT();
  const { checks } = useBundles();
  const actions = useBundleActions();
  const change = bundleChange(checks.get(name));
  if (!change) return null;
  return (
    <>
      <span className="ss-tag inf shrink-0 font-mono">
        {change.from ? `${change.from} → ${change.to}` : change.to}
      </span>
      <Button
        variant="link"
        loading={actions.busy === name}
        onClick={(e) => {
          e.stopPropagation();
          void actions.update(name);
        }}
      >
        {t('resourceDetail.actions.update')}
      </Button>
      <BundleUpdatePrompt actions={actions} />
    </>
  );
}
