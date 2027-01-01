import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api, type BuiltinRulesState } from '../../api/client';
import { useAppContext } from '../../context/AppContext';
import { plural, useT } from '../../i18n';
import { invalidate } from '../../lib/queryEvents';
import ConfirmDialog from '../ConfirmDialog';
import Switch from '../Switch';
import { useToast } from '../Toast';

interface Props {
  builtin: BuiltinRulesState;
  'aria-labelledby': string;
}

/** What the switch's current state means, and where it comes from when a project inherits it. */
export function BuiltinRulesHint({ builtin }: { builtin: BuiltinRulesState }) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  return (
    <>
      {t(
        builtin.enabled
          ? plural('auditRules.builtin.hintOn', builtin.count)
          : 'auditRules.builtin.hintOff',
        { count: builtin.count },
      )}
      {isProjectMode && builtin.source === 'global' && <> · {t('auditRules.builtin.fromGlobal')}</>}
    </>
  );
}

/** Turns the rules skillshare ships on or off. Turning them off asks first, wherever it is shown. */
export default function BuiltinRulesSwitch({ builtin, 'aria-labelledby': labelledBy }: Props) {
  const t = useT();
  const { toast } = useToast();
  const queryClient = useQueryClient();
  const [confirmOff, setConfirmOff] = useState(false);
  const setBuiltin = useMutation({
    mutationFn: (enabled: boolean) => api.setBuiltinRules(enabled),
    onSuccess: (res) => {
      void invalidate(queryClient, 'auditRulesChanged');
      toast(
        t(res.builtin.enabled ? 'auditRules.toast.builtinOn' : 'auditRules.toast.builtinOff'),
        'success',
      );
    },
    onError: (e: Error) => toast(e.message, 'error'),
  });

  return (
    <>
      <Switch
        checked={builtin.enabled}
        aria-labelledby={labelledBy}
        disabled={setBuiltin.isPending}
        onChange={(on) => (on ? setBuiltin.mutate(true) : setConfirmOff(true))}
      />
      <ConfirmDialog
        open={confirmOff}
        variant="danger"
        title={t('auditRules.builtin.confirm.title')}
        message={t(plural('auditRules.builtin.confirm.message', builtin.count), {
          count: builtin.count,
        })}
        confirmText={t('auditRules.builtin.confirm.confirmText')}
        cancelText={t('auditRules.confirm.cancel')}
        onCancel={() => setConfirmOff(false)}
        onConfirm={() => {
          setConfirmOff(false);
          setBuiltin.mutate(false);
        }}
      />
    </>
  );
}
