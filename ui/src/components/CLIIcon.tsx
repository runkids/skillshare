import { SquareTerminal } from 'lucide-react';
// Vendor app icons, used to identify the product a skill comes with.
import herdr from '../assets/agents/herdr-color.png?url';
import orca from '../assets/agents/orca-color.png?url';
import rex from '../assets/agents/rex-color.png?url';

const LOGOS: Record<string, string> = { herdr, 'herdr-core': herdr, orca, rex };

/** The logo of a CLI that ships skills, or a terminal for one without a prepared logo. */
export default function CLIIcon({ id, size = 24 }: { id?: string; size?: number }) {
  const src = id && LOGOS[id];
  if (!src)
    return (
      <span
        className="grid shrink-0 place-items-center text-ink-2"
        style={{ width: size, height: size }}
      >
        <SquareTerminal size={Math.round(size * 0.7)} />
      </span>
    );
  return (
    <img src={src} alt="" aria-hidden="true" width={size} height={size} className="shrink-0" />
  );
}
