import type { MemoryHandoff } from '../../api/memory';

/** A handoff's status, as the CLI words it, and who took it. */
export default function HandoffStatus({ handoff }: { handoff: MemoryHandoff }) {
  return (
    <span className={`ss-st max-w-full ${handoff.status === 'pending' ? 'warn' : 'ok'}`}>
      <span className="truncate" title={handoff.owner}>
        {handoff.status}
        {handoff.owner && ` · ${handoff.owner}`}
      </span>
    </span>
  );
}
