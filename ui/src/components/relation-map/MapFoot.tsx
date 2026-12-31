import type { ReactNode, RefObject } from 'react';
import { Link } from 'react-router-dom';
import { LocateFixed, Maximize, Minimize, Minus, Pencil, Plus } from 'lucide-react';
import { useT } from '../../i18n';
import IconButton from '../IconButton';

/** A map's two groups of buttons: zoom on one side, the config and full screen on the other. A map in
 *  a dialog, which has neither, leaves `toggleFull` out. */
export default function MapFoot({
  percent,
  zoomIn,
  zoomOut,
  fit,
  full = false,
  toggleFull,
  start,
  section,
  children,
}: {
  percent: RefObject<HTMLSpanElement | null>;
  zoomIn: () => void;
  zoomOut: () => void;
  fit: () => void;
  full?: boolean;
  toggleFull?: () => void;
  /** Stands beside the zoom buttons. */
  start?: ReactNode;
  /** The config section the page is about, which the editor then opens at. */
  section?: string;
  /** What stands between the two groups. */
  children?: ReactNode;
}) {
  const t = useT();
  return (
    <div className="ss-map-foot">
      <div className="flex gap-2">
        <div className="ss-map-tools" data-still>
          <IconButton
            icon={<Minus size={15} />}
            label={t('relationMap.zoomOut')}
            onClick={zoomOut}
          />
          <span ref={percent} />
          <IconButton icon={<Plus size={15} />} label={t('relationMap.zoomIn')} onClick={zoomIn} />
          <IconButton icon={<LocateFixed size={15} />} label={t('relationMap.fit')} onClick={fit} />
        </div>
        {start}
      </div>
      {children}
      {toggleFull && (
        <div className="ss-map-tools" data-still>
          <Link to={section ? `/config?section=${section}` : '/config'} className="ss-btn ghost sm">
            <Pencil size={14} />
            {t('relationMap.editConfig')}
          </Link>
          <button
            type="button"
            className="ss-btn ghost sm"
            aria-pressed={full}
            onClick={toggleFull}
          >
            {full ? <Minimize size={14} /> : <Maximize size={14} />}
            {t(full ? 'relationMap.exitFull' : 'relationMap.full')}
          </button>
        </div>
      )}
    </div>
  );
}
