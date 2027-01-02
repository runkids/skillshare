import { useState } from 'react';
import { Link } from 'react-router-dom';
import { ChevronRight, Ellipsis, Package, Plug, Puzzle } from 'lucide-react';
import type { BundleListItem } from '../../api/bundles';
import { useMcpQuery } from '../../hooks/useSharedQueries';
import { plural, useT } from '../../i18n';
import BundleMenu from '../bundles/BundleMenu';
import BundleVersion from '../bundles/BundleVersion';
import { bundleChange } from '../bundles/bundleView';
import { useBundles } from '../bundles/useBundles';
import { targetLabel } from '../mcp/mcpView';
import Reveal from '../Reveal';
import { resourceHref } from '../../lib/resourceNames';

/**
 * One unpacked plugin among the Agent plugins: what it added, its update, and its menu. It opens
 * to the skills and MCP servers it added. The Skills and MCP pages only list those as items.
 */
export default function UnpackedPluginRow({ item }: { item: BundleListItem }) {
  const t = useT();
  const { checks } = useBundles();
  const mcp = useMcpQuery();
  const [open, setOpen] = useState(false);
  const { bundle, state, installedSkills, installedMcps } = item;
  const name = bundle.name;
  const check = checks.get(name);
  // Every skill the plugin had at the last unpack or update, added or not.
  const known = state.knownSkills ?? [];
  const notAdded = Math.max(0, known.length - installedSkills.length);
  const expandable = installedSkills.length + installedMcps.length + notAdded > 0;

  const summary = [
    installedSkills.length > 0 &&
      (known.length >= installedSkills.length
        ? t(plural('bundle.plugins.skillsOf', known.length), {
            count: installedSkills.length,
            total: known.length,
          })
        : t(plural('bundle.plugins.skills', installedSkills.length), {
            count: installedSkills.length,
          })),
    installedMcps.length > 0 &&
      t(plural('bundle.plugins.servers', installedMcps.length), { count: installedMcps.length }),
  ]
    .filter(Boolean)
    .join(' · ');
  const serverTargets = (bundle.mcp?.targets ?? mcp.data?.source.targets)
    ?.map(targetLabel)
    .join(', ');
  const indent = { paddingLeft: 76 };

  return (
    <>
      <div className="ss-r">
        {/* Where the other rows have their tick: a bundle has no Agents to pick, so the same width holds the chevron. */}
        <button
          type="button"
          className="-m-1 flex size-6 flex-none items-center justify-center rounded text-ink-3 hover:text-ink disabled:opacity-40"
          aria-expanded={open}
          aria-label={t('bundle.plugins.expand', { name })}
          disabled={!expandable}
          onClick={() => setOpen(!open)}
        >
          <ChevronRight
            size={14}
            className={`transition-transform duration-200 ease-[cubic-bezier(.3,.7,.3,1)] motion-reduce:transition-none ${open ? 'rotate-90' : ''}`}
          />
        </button>
        <span className="ss-cat plugin sm">
          <Package size={15} />
        </span>
        <span className="flex min-w-0 flex-1 flex-col gap-0.5">
          <span className="flex items-center gap-2">
            <span title={name} className="max-w-[55%] shrink-0 truncate font-mono font-semibold">
              {name}
            </span>
            {state.version && <span className="ss-tag shrink-0 font-mono">{state.version}</span>}
            <span className="ss-tag inf">{t('bundle.plugins.unpacked')}</span>
            {summary && (
              <span className="min-w-0 truncate text-xs text-ink-3" title={summary}>
                {summary}
              </span>
            )}
          </span>
          <span className="truncate text-xs text-ink-3" title={bundle.source}>
            <span dir="ltr" className="font-mono">
              {bundle.source}
            </span>
          </span>
        </span>
        <BundleVersion name={name} />
        {check?.status === 'up_to_date' && !bundleChange(check) && (
          <span className="ss-st ok">{t('update.check.upToDate')}</span>
        )}
        {check?.status === 'error' && (
          <span className="ss-st bad" title={check.error}>
            {t('dashboard.version.checkFailed')}
          </span>
        )}
        {check?.status === 'conflict' && (
          <span className="ss-st warn">{t('bundle.add.inUse')}</span>
        )}
        {check?.status === 'modified' && (
          <span className="ss-st warn" title={t('bundle.manage.editedHint')}>
            {t('bundle.manage.edited')}
          </span>
        )}
        <BundleMenu name={name}>
          {(openMenu) => (
            <button
              type="button"
              className="ss-ib"
              aria-label={t('bundle.manage.more', { name })}
              aria-haspopup="menu"
              onClick={openMenu}
            >
              <Ellipsis size={16} />
            </button>
          )}
        </BundleMenu>
      </div>
      <Reveal open={open} className="ss-rv">
        {installedSkills.map((skill) => (
          <div key={`skill:${skill}`} className="ss-r !min-h-11" style={indent}>
            <Puzzle size={14} className="flex-none text-ink-3" />
            <Link
              // The path (vendor/foo with --into) as the flat name the detail page looks up.
              to={resourceHref({ flatName: skill.replaceAll('/', '__'), kind: 'skill' })}
              className="font-mono text-[13px] font-semibold hover:underline"
            >
              {skill}
            </Link>
            <span className="text-xs text-ink-3">{t('bundle.plugins.skill')}</span>
          </div>
        ))}
        {installedMcps.map((server) => (
          <div key={`mcp:${server}`} className="ss-r !min-h-11" style={indent}>
            <Plug size={14} className="flex-none text-ink-3" />
            <span className="font-mono text-[13px] font-semibold">{server}</span>
            <span className="text-xs text-ink-3">
              {t('bundle.plugins.server', { targets: serverTargets || t('mcp.usesDefaults') })}
            </span>
          </div>
        ))}
        {notAdded > 0 && (
          <div className="ss-r !min-h-10" style={indent}>
            <span className="text-xs text-ink-3">
              {t(plural('bundle.plugins.notAdded', notAdded), { count: notAdded })}{' '}
              <Link to={`/plugins?bundle=${encodeURIComponent(name)}`} className="ss-more">
                {t('bundle.plugins.choose')}
              </Link>
            </span>
          </div>
        )}
      </Reveal>
    </>
  );
}
