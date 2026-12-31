/** Two sheets behind a `.ss-node.pile`, for a box that stands for several files. */
export default function Pile() {
  return (
    <>
      <span aria-hidden="true" className="ss-sheet far" />
      <span aria-hidden="true" className="ss-sheet" />
      <span aria-hidden="true" className="ss-sheet face" />
    </>
  );
}
