import { useState, type MouseEvent, type ReactNode } from 'react';
import { useNavigate } from 'react-router-dom';
import { CircleArrowUp, List, RefreshCw, Trash2 } from 'lucide-react';
import { useT } from '../../i18n';
import { SkillContextMenu, type ContextMenuItem } from '../TargetMenu';
import { useToast } from '../Toast';
import BundleRemoveDialog from './BundleRemoveDialog';
import BundleUpdatePrompt from './BundleUpdatePrompt';
import { updateAvailable } from './bundleView';
import { updateLabel, useBundleActions, useBundles } from './useBundles';

/**
 * The menu of an unpacked plugin: check, update, choose what it brings, remove. `children` draws
 * the trigger (the `…` of its row on Plugins) and gets the handler to open it.
 */
export default function BundleMenu({
  name,
  children,
}: {
  name: string;
  children: (open: (e: MouseEvent<HTMLElement>) => void) => ReactNode;
}) {
  const t = useT();
  const navigate = useNavigate();
  const { toast } = useToast();
  const { checks, recheck } = useBundles();
  const actions = useBundleActions();
  const [point, setPoint] = useState<{ x: number; y: number } | null>(null);
  const [removing, setRemoving] = useState(false);
  const check = checks.get(name);

  const runCheck = async () => {
    const { data, error } = await recheck();
    const found = data?.results.find((r) => r.name === name);
    if (error || found?.status === 'error') {
      toast(
        t('bundle.manage.toast.checkFailed', { name, error: error?.message ?? found?.error ?? '' }),
        'error',
      );
    } else if (found && !updateAvailable(found)) {
      toast(t('bundle.manage.toast.upToDate', { name }), 'info');
    }
  };

  const items: ContextMenuItem[] = [
    {
      key: 'check',
      label: t('bundle.manage.check'),
      icon: <RefreshCw size={14} />,
      onSelect: () => void runCheck(),
    },
    ...(updateAvailable(check)
      ? [
          {
            key: 'update',
            label: updateLabel(t, name, check),
            icon: <CircleArrowUp size={14} />,
            onSelect: () => void actions.update(name),
          },
        ]
      : []),
    {
      key: 'choose',
      label: t('bundle.manage.choose'),
      icon: <List size={14} />,
      onSelect: () => void navigate(`/plugins?bundle=${encodeURIComponent(name)}`),
    },
    {
      key: 'remove',
      label: t('bundle.manage.removeItem', { name }),
      icon: <Trash2 size={14} />,
      danger: true,
      onSelect: () => setRemoving(true),
    },
  ];

  return (
    <>
      {children((e) => {
        e.stopPropagation();
        const r = e.currentTarget.getBoundingClientRect();
        setPoint({ x: r.right, y: r.bottom + 4 });
      })}
      <SkillContextMenu
        open={point !== null}
        anchorPoint={point ?? undefined}
        align="end"
        onClose={() => setPoint(null)}
        items={items}
      />
      {removing && <BundleRemoveDialog name={name} onClose={() => setRemoving(false)} />}
      <BundleUpdatePrompt actions={actions} />
    </>
  );
}
