import { CalendarClock, FileText, ListChecks, Plus } from 'lucide-react';
import { useT } from '../../i18n';
import Button from '../Button';
import EmptyState from '../EmptyState';
import Tooltip from '../Tooltip';
import type { MemoryDialog } from './memoryDialog';
import MemoryPicture from './MemoryPicture';

const TOOLS = [
  { kind: 'brief', icon: FileText, label: 'memory.brief.title', hint: 'memory.tool.brief' },
  { kind: 'organize', icon: ListChecks, label: 'memory.tidy', hint: 'memory.tool.tidy' },
  { kind: 'recap', icon: CalendarClock, label: 'memory.recap', hint: 'memory.tool.recap' },
] as const;

/** What the notes can be used for, beside their heading. */
export default function MemoryTools({ onOpen }: { onOpen: (dialog: MemoryDialog) => void }) {
  const t = useT();
  return (
    <div role="group" className="flex flex-wrap items-center gap-1" aria-label={t('memory.tools')}>
      {TOOLS.map(({ kind, icon: Icon, label, hint }) => (
        <Tooltip key={kind} content={t(hint)}>
          <Button variant="ghost" size="sm" onClick={() => onOpen({ kind })}>
            <Icon size={14} />
            {t(label)}
          </Button>
        </Tooltip>
      ))}
    </div>
  );
}

/** The Memory tab before there is any memory. */
export function FirstMemory({ onInit }: { onInit: () => void }) {
  const t = useT();
  return (
    <EmptyState
      picture={<MemoryPicture />}
      title={t('memory.empty')}
      pictureText={t('memory.picture')}
      action={
        <Button variant="primary" onClick={onInit}>
          <Plus size={15} />
          {t('memory.init')}
        </Button>
      }
    />
  );
}
