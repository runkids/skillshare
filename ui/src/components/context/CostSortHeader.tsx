import { ArrowDown, ArrowDownUp } from 'lucide-react';
import type { SortDirection } from './contextCost';

export default function CostSortHeader({
  label,
  direction,
  className,
  onSort,
}: {
  label: string;
  direction?: SortDirection;
  className?: string;
  onSort: () => void;
}) {
  const Icon = direction ? ArrowDown : ArrowDownUp;
  return (
    <th scope="col" aria-sort={direction} className={className}>
      <button type="button" onClick={onSort}>
        {label}
        <Icon size={13} aria-hidden="true" className="shrink-0" />
      </button>
    </th>
  );
}
