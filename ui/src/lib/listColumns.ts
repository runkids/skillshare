// Sizes of the resource list (ResourcesPage) measured in the dashboard: rows pad 16px a side and
// space cells 12px apart; checkbox, status and actions cells are fixed.
const PAD = 32;
const FIXED = 16 + 120 + 30 + 4 * 12;
const SOURCE = 150 + 12;
const NAME_MIN = 200;
const NAME_FLOOR = 160;
const TILE = 24;
const STEP = 18;
const REST = 30;
const PROJECTS = 56;
const SHARE = 0.22;
const MAX = 360;

export interface ListColumns {
  /** Whether the source column fits beside a readable name. */
  source: boolean;
  /** Width of the targets column in px. */
  targets: number;
  /** Target logos that fit before a `+N`. */
  icons: number;
}

/**
 * Widths for a list `width` px wide. The targets column takes a share of the row, so wide windows
 * show more logos and narrow ones keep room for the name; 0 (not measured yet) gives the old fixed sizes.
 */
export function listColumns(width: number, hasProjects: boolean): ListColumns {
  if (width <= 0)
    return { source: true, targets: hasProjects ? 240 : 140, icons: hasProjects ? 8 : 4 };
  const reserve = REST + (hasProjects ? PROJECTS : 0);
  const four = TILE + 3 * STEP + reserve;
  const inner = width - PAD;
  const source = inner - FIXED - four - SOURCE >= NAME_MIN;
  const left = inner - FIXED - (source ? SOURCE : 0);
  // Four logos until the name would drop under NAME_FLOOR; then fewer, down to one and the "+N".
  const min = Math.max(TILE + reserve, Math.min(four, left - NAME_FLOOR));
  const targets = Math.max(min, Math.min(Math.round(inner * SHARE), MAX, left - NAME_MIN));
  return { source, targets, icons: 1 + Math.floor((targets - TILE - reserve) / STEP) };
}
