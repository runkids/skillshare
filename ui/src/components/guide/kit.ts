import { Anchor, FileText, FolderGit2, ListChecks, Plug, Puzzle, RefreshCw } from 'lucide-react';
import { button, holder, row, type Holder, type Row, type Says } from './story';

/* What the clips have in common: the cards of each kind, a project, the Sync button. */
type Rest = Parameters<typeof row>[1];
const card =
  (icon: Says['icon']) =>
  (name: string, rest: Rest = {}): Row =>
    row(name, { icon, ...rest });
export const skill = card(Puzzle);
export const file = card(FileText);
export const plug = card(Plug);
export const hook = card(Anchor);

export const project = (id: string, name: string, rows: Row[], rest: Partial<Holder> = {}) =>
  holder(id, name, rows, { icon: FolderGit2, ...rest });

export const syncButton = (press: number) =>
  button('sync', 'layout.nav.sync', press, { icon: RefreshCw });
/** Another button turns into Sync. */
export const thenSync = (from: number, press: number) => ({
  next: [{ from, name: 'layout.nav.sync', icon: RefreshCw, press }],
});

/** Another button turns into Save, and that into Sync; `press` is when Save is pressed. */
export const saveThenSync = (from: number, press = from + 1) => ({
  next: [{ from, name: 'common.save', press }, ...thenSync(press + 1, press + 2).next],
});

/** Save shows what changed, and Save there writes it; `press` is when the first one is pressed. */
export const saveTwice = (from: number, press: number) => [
  { from, name: 'common.save', press },
  { from: press + 1, name: 'common.save', press: press + 2 },
];
/** The line between the two: what changed is on show. */
export const review = (press: number) =>
  row('skillEditor.review.title', {
    icon: ListChecks,
    words: true,
    from: press + 1,
    until: press + 3,
  });

/** Left out with a button on it at `press`, or with a press on the row itself, and gone at `gone`. */
export const leave = (
  name: string,
  icon: Says['icon'],
  press: number,
  gone: number,
  kind: 'go' | 'row' = 'go',
): Row => ({
  says: [
    { text: name, icon, until: press + 1 },
    { text: name, icon, from: press + 1, until: gone, tone: 'struck' },
  ],
  control: { kind, label: 'targetDetail.action.exclude', from: press - 1, press },
});
/** What it says changes at `at`; the rest stays. */
export const turn = (at: number, before: Says, after: Partial<Says>): Row => ({
  says: [
    { ...before, until: at },
    { ...before, from: at, until: undefined, ...after },
  ],
});
