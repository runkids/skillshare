import type { Way } from './readerDraft';

/** Lines of text in a small picture of a file. */
export const Lines = ({ widths }: { widths: number[] }) =>
  widths.map((width) => <i key={width} style={{ width: `${width}%` }} />);

/** A small file that shows what a row's file will hold. It is drawn from the start, so a tick moves
 *  its parts from where they are now. */
export default function ReaderFilePicture({
  show,
  name,
  way,
  own,
  other,
  gone,
  label,
  onOpen,
}: {
  show: boolean;
  name: string;
  /** Where the shared file is in it, or null when it is not. */
  way: Way | null;
  /** The file holds something besides it. */
  own: boolean;
  /** The shared file that had the whole file. It makes way for this one. */
  other?: string;
  /** There is no file any more. */
  gone: boolean;
  label: string;
  onOpen: () => void;
}) {
  const ownAt = way && way !== 'end' ? (own ? 'low' : 'down') : gone ? 'down' : '';
  return (
    <button
      type="button"
      dir="ltr"
      className={`ss-mini-file ${show ? 'show' : ''} ${gone ? 'gone' : ''}`}
      aria-label={label}
      title={label}
      onClick={onOpen}
    >
      <span className="page" aria-hidden="true">
        <span className={`blk own ${way === 'end' ? '' : 'over'} ${ownAt}`}>
          <Lines widths={[80, 62, 74, 50]} />
        </span>
        <span className={`blk ${way === 'end' ? 'low' : way ? '' : 'out'}`}>
          {name}
          <Lines widths={[78, 56]} />
        </span>
        {other && (
          <span className={`blk over ${way ? 'out right' : ''}`}>
            {other}
            <Lines widths={[78, 56]} />
          </span>
        )}
      </span>
      <span className="none" aria-hidden="true" />
    </button>
  );
}
