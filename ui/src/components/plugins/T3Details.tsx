import type { T3Frontend } from '../../api/plugins';
import { useT } from '../../i18n';

export default function T3Details({ frontend }: { frontend: T3Frontend }) {
  const t = useT();
  const { desktop, compatibility, evidence, setup, build } = frontend;
  return (
    <span className="flex min-w-0 flex-col items-start gap-1 text-[13px] leading-normal text-ink-2 [overflow-wrap:anywhere]">
      <span className="flex flex-wrap items-center gap-2">
        <strong>
          T3 Code {desktop.version} · {desktop.os} {desktop.arch}
        </strong>
        <span
          className={`ss-tag ${compatibility === 'incompatible' ? 'bad' : compatibility === 'version-matched' ? 'ok' : 'warn'}`}
        >
          {t(`plugins.t3.${compatibility}`)}
        </span>
      </span>
      <span>
        {t('plugins.t3.saved')} · {t(`plugins.t3.saved.${desktop.saved}`)} {desktop.directory}
      </span>
      <span>{evidence}</span>
      <span>{t('plugins.t3.buildGuidance')}</span>
      {build && <code>{build}</code>}
      {setup.startsWith('https://') ? (
        <a className="text-accent underline" href={setup} target="_blank" rel="noopener noreferrer">
          {t('plugins.t3.setup')}
        </a>
      ) : (
        <span>
          {t('plugins.t3.setup')} · <code>{setup}</code>
        </span>
      )}
    </span>
  );
}
