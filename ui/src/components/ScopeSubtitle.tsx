import { useAppContext } from '../context/AppContext';
import { useT } from '../i18n';
import { shortenHome } from '../lib/paths';

/** The subtitle of a settings page: global or project, and the folder it is kept in. */
export default function ScopeSubtitle({ path }: { path?: string }) {
  const t = useT();
  const { isProjectMode } = useAppContext();
  return (
    <>
      {t(isProjectMode ? 'app.project' : 'app.global')}
      {path && (
        <>
          {' · '}
          <bdi dir="ltr">{shortenHome(path)}</bdi>
        </>
      )}
    </>
  );
}
