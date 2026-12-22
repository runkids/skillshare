import type { ReactNode } from 'react';
import { Loader2 } from 'lucide-react';

/** A row status under way: a turning arc and bold text, never mistaken for the hollow dot of a row still waiting. */
export default function BusyStatus({ children }: { children: ReactNode }) {
  return (
    <span className="ss-st on">
      <Loader2 size={14} strokeWidth={2.25} className="animate-spin" />
      {children}
    </span>
  );
}
