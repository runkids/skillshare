import { Fragment } from 'react';
import { Import, Minus, Plus, RefreshCw, TriangleAlert } from 'lucide-react';
import { useT } from '../../i18n';
import type { RowIcon } from './syncView';

/** A row's status mark; kept and conflicting rows leave the target's copy alone. */
const GLYPH: Record<RowIcon, typeof Plus> = {
  add: Plus,
  adopt: Import,
  update: RefreshCw,
  remove: Minus,
  kept: Minus,
  conflict: TriangleAlert,
};
export function Glyph({ icon }: { icon: RowIcon }) {
  const Icon = GLYPH[icon];
  return (
    <span className={`ss-glyph ${icon}`}>
      <Icon size={icon === 'update' || icon === 'conflict' ? 12 : 13} strokeWidth={2.25} />
    </span>
  );
}
const TONE: Partial<Record<RowIcon, string>> = {
  add: 'text-ok',
  update: 'text-link',
  remove: 'text-bad',
  kept: 'text-ink-3',
};
/** "2 new · 3 updated": the marks of a set of rows, each in its mark's color. */
export function Tally({ marks }: { marks: Partial<Record<RowIcon, number>> }) {
  const t = useT();
  return (['add', 'update', 'remove', 'kept'] as const)
    .filter((icon) => marks[icon])
    .map((icon, n) => (
      <Fragment key={icon}>
        {n > 0 && <span className="text-ink-3"> · </span>}
        <span className={TONE[icon]}>{t(`sync.sum.${icon}`, { count: marks[icon]! })}</span>
      </Fragment>
    ));
}
