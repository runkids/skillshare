import type { useT } from '../i18n';

/** Where a tracked repo stands when update and check skip it for being off its recorded branch (#1172). */
export type OffBranch = {
  /** The branch it has checked out; undefined for a detached HEAD. */
  branch?: string;
  tracked: string;
};

// The reason internal/install.OffBranchReason writes; the dashboard update adds the hint. Branch names have no spaces.
const REASON =
  /^(?:checked out (\S+)|detached HEAD), tracking (\S+?)(?:; switch back to update it)?$/;

export function offBranch(message?: string): OffBranch | undefined {
  const m = message?.match(REASON);
  return m ? { branch: m[1], tracked: m[2] } : undefined;
}

/** Why update and check skip a repo off its recorded branch, in the dashboard's language. */
export function describeOffBranch(off: OffBranch, t: ReturnType<typeof useT>) {
  return off.branch
    ? t('update.offBranch.checkedOut', { branch: off.branch, tracked: off.tracked })
    : t('update.offBranch.detached', { tracked: off.tracked });
}
