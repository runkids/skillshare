import { useBeforeUnload, useBlocker, type BlockerFunction } from 'react-router-dom';
import { useT } from '../i18n';
import ConfirmDialog from './ConfirmDialog';

interface Props {
  shouldBlock?: BlockerFunction;
  onDiscard?: () => void;
}

const locationChanged: BlockerFunction = ({ currentLocation, nextLocation }) =>
  currentLocation.pathname !== nextLocation.pathname ||
  currentLocation.search !== nextLocation.search;

// Mount only while dirty. React Router supports a single blocker at a time.
export default function UnsavedChangesGuard({ shouldBlock = locationChanged, onDiscard }: Props) {
  const t = useT();
  const blocker = useBlocker(shouldBlock);
  useBeforeUnload((event) => {
    event.preventDefault();
    event.returnValue = '';
  });

  if (blocker.state !== 'blocked') return null;
  return (
    <ConfirmDialog
      open
      title={t('config.discard.title')}
      message={t('config.discard.message')}
      confirmText={t('config.discard.confirmText')}
      variant="danger"
      onCancel={blocker.reset}
      onConfirm={() => {
        onDiscard?.();
        blocker.proceed();
      }}
    />
  );
}
