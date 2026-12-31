import { Fragment } from 'react';
import { Link } from 'react-router-dom';
import { ArrowLeft, ChevronRight } from 'lucide-react';
import { useT } from '../i18n';

interface PageHeaderProps {
  title: string;
  subtitle?: React.ReactNode;
  /** @deprecated Page headers no longer show an icon. Kept so existing call sites compile. */
  icon?: React.ReactNode;
  actions?: React.ReactNode;
  className?: string;
  /** Show a back link to this path above the title */
  backTo?: string;
  /** Breadcrumb trail above the title; the last crumb is the current page */
  crumbs?: { label: string; to?: string; onClick?: () => void }[];
  /** Shown at the right of the breadcrumb row; on a phone, which has no room there, above the actions */
  crumbAction?: React.ReactNode;
  /** Set the title in monospace, for resource names */
  mono?: boolean;
  /** Start the actions on the title row and stack them at the right, instead of beside the subtitle's last line */
  actionsOnTitleRow?: boolean;
  /** With `actionsOnTitleRow`, line the actions up with the subtitle's last line instead of the title */
  actionsAlign?: 'start' | 'end';
  /** The title and subtitle are short, so the actions can stay beside them on narrower screens */
  narrowTitle?: boolean;
}

export default function PageHeader({
  title,
  subtitle,
  actions,
  className = '',
  backTo,
  crumbs,
  crumbAction,
  mono,
  actionsOnTitleRow,
  actionsAlign = 'start',
  narrowTitle,
}: PageHeaderProps) {
  const t = useT();
  return (
    <div className={`ss-pgh flex flex-col gap-3 ${className}`}>
      {backTo && (
        <Link to={backTo} className="ss-crumb !mb-0 w-fit hover:text-ink">
          <ArrowLeft size={14} />
          {t('common.back')}
        </Link>
      )}
      {crumbs && (
        <div className="flex items-center justify-between gap-6">
          <nav className="ss-crumb !mb-0" aria-label="Breadcrumb">
            {crumbs.map((c, i) => (
              <Fragment key={i}>
                {i > 0 && <ChevronRight size={13} />}
                {c.to ? (
                  <Link to={c.to} className="hover:text-ink">
                    {c.label}
                  </Link>
                ) : c.onClick ? (
                  <button
                    type="button"
                    className="cursor-pointer hover:text-ink"
                    onClick={c.onClick}
                  >
                    {c.label}
                  </button>
                ) : (
                  <span aria-current="page">{c.label}</span>
                )}
              </Fragment>
            ))}
          </nav>
          {/* Taller than the breadcrumb: the margin keeps the title in the same place on every page.
              It gives up its width before the breadcrumb wraps. */}
          {crumbAction && (
            <div className="-my-1.5 max-w-80 min-w-40 shrink-[99] max-md:hidden">{crumbAction}</div>
          )}
        </div>
      )}
      <div
        className={
          actionsOnTitleRow
            ? `ss-ph ${actionsAlign === 'end' ? '!items-end' : '!items-start'}`
            : 'ss-ph'
        }
      >
        <div className={`tt min-w-0 ${narrowTitle ? 'basis-52' : ''}`}>
          <h1 className="ss-h1">
            <span className={mono ? 'm' : undefined}>{title}</span>
          </h1>
          {subtitle && <p>{subtitle}</p>}
        </div>
        {crumbAction && <div className="max-w-full md:hidden">{crumbAction}</div>}
        {actions && (
          // Stacked at the right, starting on the title row. The column takes the room the title leaves, down
          // to its narrowest item, so it stays beside the title on narrow screens too.
          <div
            className={
              actionsOnTitleRow
                ? 'ml-auto flex min-w-min max-w-max grow-[9999] basis-0 flex-col items-end gap-2'
                : 'flex max-w-full shrink-0 flex-wrap items-center gap-2'
            }
          >
            {actions}
          </div>
        )}
      </div>
    </div>
  );
}
