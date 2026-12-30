import { useState } from 'react';
import ConfirmDialog from '../components/ConfirmDialog';
import { useT } from '../i18n';

/** Compare the editable fields with their opening values, including any prefill. */
export function useDraftClose(onClose: () => void, fields: Record<string, unknown>) {
  const t = useT();
  const snapshot = JSON.stringify(fields);
  const [initial] = useState(snapshot);
  const [confirming, setConfirming] = useState(false);
  const requestClose = () => {
    if (snapshot !== initial) setConfirming(true);
    else onClose();
  };
  const confirmation = confirming && (
    <ConfirmDialog
      open
      title={t('config.discard.title')}
      message={t('config.discard.message')}
      confirmText={t('config.discard.confirmText')}
      cancelText={t('hooks.keepEditing')}
      variant="danger"
      onCancel={() => setConfirming(false)}
      onConfirm={() => {
        setConfirming(false);
        onClose();
      }}
    />
  );
  return { requestClose, confirmation };
}
