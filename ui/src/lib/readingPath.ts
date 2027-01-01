import type { MemoryGuidanceTarget } from '../api/memory';
import { fileName } from './paths';
import { lightLags, wire } from './wires';

type PathTone = 'ok' | 'warn' | 'none';

/** One target's instruction file and the shared files it reads. */
export interface PathSource {
  target: string;
  /** Not a target: a tool that reads the skills of one. */
  rider?: boolean;
  file: string;
  /** Where that file is. Targets with the same path read one file. */
  path?: string;
  /** Its own file is not there. */
  missing?: boolean;
  /** The shared files it reads, by key, and how. */
  reads: { hub: string; how: string; stale: boolean }[];
}

/** A shared file, or the project's AGENTS.md. */
export interface PathHub {
  key: string;
  name: string;
  path: string;
}

interface PathRow {
  key: string;
  targets: string[];
  y: number;
}

/** An instruction file: a shared one, or the ones the targets of one row have to themselves. */
export interface PathFile {
  key: string;
  hub?: PathHub;
  targets: string[];
  /** The names of the own files, each once. */
  names: string[];
  /** Where the own files are, each once. */
  paths: string[];
  missing: boolean;
  /** Whether the guidance in it leads on to the notes. */
  says: 'ok' | 'broken' | 'none' | 'stale';
  y: number;
}

export interface PathLine {
  key: string;
  from: string;
  /** Empty for a line that stops: nothing in the file leads on to the notes. */
  to: string;
  d: string;
  x0: number;
  x1: number;
  tone: PathTone;
  /** How far into its cycle the light starts. */
  lag: number;
  /** What the line says: a mode, a stale copy, or what the file says about the notes. Left out when
   *  the line beside it says it for both. */
  label?: { how: string } | 'stale' | 'guide' | 'broken' | 'none';
  /** Where the label starts, and the room it has. */
  x: number;
  y: number;
  room: number;
}

export interface PathPicture {
  height: number;
  columns: {
    rowWidth: number;
    file: number;
    fileWidth: number;
    memory: number;
    memoryWidth: number;
  };
  rows: PathRow[];
  files: PathFile[];
  fileHeight: number;
  memoryY: number;
  lines: PathLine[];
}

// Past this many targets the ones on the same path share a row.
const MAX_ROWS = 6;
// Past this many files each one gets less height.
const MAX_FILES = 4;
// Up to this many files every order is tried for the one with the fewest crossings.
const MAX_ORDERS = 6;
export const ROW = 48;
export const FILE = 58;
export const MEMORY = 76;
export const MEMORY_KEY = 'memory';

const round = (n: number) => Math.round(n * 10) / 10;
const mean = (list: number[]) => list.reduce((a, b) => a + b, 0) / list.length;

interface Row {
  key: string;
  sources: PathSource[];
  to: { file: PathFile; how?: string; stale?: boolean }[];
}

const orders = <T>(list: T[]): T[][] =>
  list.length < 2
    ? [list]
    : list.flatMap((item, i) =>
        orders([...list.slice(0, i), ...list.slice(i + 1)]).map((rest) => [item, ...rest]),
      );

/** The rows sorted to follow these files, and how many of their lines then cross. */
function follow(rows: Row[], files: PathFile[]) {
  const at = (row: Row) => mean(row.to.map(({ file }) => files.indexOf(file)));
  const sorted = [...rows].sort((a, b) => at(a) - at(b));
  const ends = sorted.map((row) => row.to.map(({ file }) => files.indexOf(file)));
  let crossings = 0;
  ends.forEach((a, i) => {
    for (const b of ends.slice(i + 1))
      for (const p of a) for (const q of b) if (p > q) crossings += 1;
  });
  return { files, rows: sorted, crossings };
}

/** The order of rows and files that lets the fewest lines cross; the given order wins a tie. */
function untangle(rows: Row[], files: PathFile[]) {
  let tries = [files];
  if (files.length <= MAX_ORDERS) tries = orders(files);
  else
    // Too many to try every order: rows and files pull each other into place a few times.
    for (let i = 0; i < 8; i++) {
      const { rows: sorted } = follow(rows, tries[i]);
      const near = (file: PathFile) =>
        mean(sorted.flatMap((row, j) => (row.to.some((end) => end.file === file) ? [j] : [])));
      tries.push([...tries[i]].sort((a, b) => near(a) - near(b)));
    }
  return tries
    .map((list) => follow(rows, list))
    .reduce((best, next) => (next.crossings < best.crossings ? next : best));
}

// What a file can say about the notes; where its readers differ, the first of these counts.
const SAYS = ['ok', 'broken', 'none', 'stale'] as const;
const leads = (file: PathFile) => file.says === 'ok' || file.says === 'broken';

/**
 * Every path in full: a target reads its instruction file, a shared one or its own, and only guidance
 * in that file leads on to the notes.
 */
export function readingPath(
  sources: PathSource[],
  hubs: PathHub[],
  guidance: MemoryGuidanceTarget[],
  width: number,
): PathPicture {
  // A stale copy leaves open whether its source has guidance.
  const says = (g?: MemoryGuidanceTarget): PathFile['says'] =>
    !g || g.state === 'unconfigured'
      ? 'none'
      : g.detail === 'not_synced'
        ? 'stale'
        : g.state === 'broken'
          ? 'broken'
          : 'ok';
  const told = (path: string) => {
    const said = guidance.filter((g) => g.file === path).map(says);
    return SAYS.find((word) => said.includes(word)) ?? 'none';
  };
  const found: PathFile[] = [];
  const fileFor = (key: string, make: Pick<PathFile, 'says'> & Partial<PathFile>) => {
    let file = found.find((item) => item.key === key);
    if (!file) {
      file = { key, targets: [], names: [], paths: [], missing: false, y: 0, ...make };
      found.push(file);
    }
    return file;
  };
  const grouped = sources.length > MAX_ROWS;
  const paths: Row[] = [];
  for (const source of sources) {
    const g = guidance.find((item) => item.name === source.target);
    const mine = hubs.some((hub) => hub.path === g?.file) ? 'none' : says(g);
    const key = grouped
      ? JSON.stringify([source.reads, mine, source.missing ?? false])
      : `target:${source.target}`;
    const to: Row['to'] = source.reads.flatMap(({ hub: name, how, stale }) => {
      const hub = hubs.find((item) => item.key === name);
      return hub
        ? [{ file: fileFor(`shared:${name}`, { hub, says: told(hub.path) }), how, stale }]
        : [];
    });
    // Its own file is a stop too when it reads no shared one, or when it carries the guidance itself.
    // Only a shared file, or one that targets have in common, takes lines from several rows.
    if (to.length === 0 || mine !== 'none') {
      // A project's link and its memory guidance can live in different files.
      const guidancePath = !source.path && mine !== 'none' ? g?.file : undefined;
      const where = source.path ?? guidancePath ?? source.target;
      const name = guidancePath ? fileName(guidancePath) : source.file;
      const file = fileFor(`own:${grouped ? key : JSON.stringify([where, mine])}`, {
        says: mine,
        missing: source.missing ?? false,
      });
      if (!file.names.includes(name)) file.names.push(name);
      if (!file.paths.includes(where)) file.paths.push(where);
      to.push({ file });
    }
    for (const { file } of to) file.targets.push(source.target);
    const row = paths.find((item) => item.key === key);
    if (row) row.sources.push(source);
    else paths.push({ key, sources: [source], to });
  }
  // Files with guidance come first, unless another order lets fewer lines cross.
  const rank = (file: PathFile) => SAYS.indexOf(file.says) * 2 + (file.hub ? 0 : 1);
  const { rows, files } = untangle(
    paths,
    [...found].sort((a, b) => rank(a) - rank(b)),
  );
  for (const row of rows) row.to.sort((a, b) => files.indexOf(a.file) - files.indexOf(b.file));

  const tight = files.length > MAX_FILES;
  const fileHeight = tight ? ROW : FILE;
  // The sheets of a pile show below it.
  const pile = files.some((file) => file.paths.length > 1) ? 8 : 0;
  const fileStep = (tight ? 60 : 72) + pile;
  const rowStep = rows.length <= files.length ? fileStep : 60;
  const height = Math.max(
    (rows.length - 1) * rowStep + ROW,
    (files.length - 1) * fileStep + fileHeight + pile,
    MEMORY + 2,
  );
  const rowY = rows.map((_, i) => height / 2 + (i - (rows.length - 1) / 2) * rowStep);
  // Each file stands level with the targets that read it, as far as the ones above and below leave room.
  files.forEach((file, i) => {
    const readers = rowY.filter((_, j) => rows[j].to.some((end) => end.file === file));
    file.y = Math.max(mean(readers), i ? files[i - 1].y + fileStep : fileHeight / 2);
  });
  for (let i = files.length - 1; i >= 0; i--)
    files[i].y = round(
      Math.min(
        files[i].y,
        i === files.length - 1 ? height - fileHeight / 2 - pile : files[i + 1].y - fileStep,
      ),
    );
  const leading = files.filter(leads).map((file) => file.y);
  const memoryY = round(
    leading.length
      ? Math.max(MEMORY / 2 + 1, Math.min(height - MEMORY / 2 - 1, mean(leading)))
      : height / 2,
  );

  // The columns' shares of a drawing 1038 wide. A file box fits a name of about 15 letters and its tag.
  const share = (n: number) => Math.round((n / 1038) * width);
  const columns = {
    rowWidth: share(224),
    file: share(384),
    fileWidth: share(248),
    memory: share(822),
    memoryWidth: share(216),
  };
  const fileEnd = columns.file + columns.fileWidth;
  const leftGap = columns.file - columns.rowWidth;
  const rightGap = columns.memory - fileEnd;

  type Unlit = Omit<PathLine, 'lag'>;
  const left = rows.flatMap((row, i): Unlit[] => {
    const labels = row.to.map(({ how, stale }): PathLine['label'] =>
      stale ? 'stale' : how === undefined ? undefined : { how },
    );
    const same = labels.every((label) => JSON.stringify(label) === JSON.stringify(labels[0]));
    return row.to.map(({ file, stale }, j) => {
      // Lines that say different things leave the row one below the other, so both have room to.
      const y = round(rowY[i] + (same ? 0 : (j - (row.to.length - 1) / 2) * 20));
      return {
        key: `${row.key}\0${file.key}`,
        from: row.key,
        to: file.key,
        d: wire(
          columns.rowWidth,
          y,
          columns.file,
          file.y,
          columns.rowWidth + Math.round(leftGap * 0.525),
        ),
        x0: columns.rowWidth,
        x1: columns.file,
        tone: stale ? 'warn' : 'ok',
        label: same && j > 0 ? undefined : labels[j],
        x: columns.rowWidth + 14,
        y,
        room: leftGap - 28,
      };
    });
  });
  const STUB = 26;
  const right = files.map((file): Unlit => {
    const short = !leads(file);
    const x1 = short ? fileEnd + STUB : columns.memory;
    return {
      key: file.key,
      from: file.key,
      to: short ? '' : MEMORY_KEY,
      d: short
        ? wire(fileEnd, file.y, x1, file.y)
        : wire(fileEnd, file.y, x1, memoryY, fileEnd + Math.round(rightGap * 0.445)),
      x0: fileEnd,
      x1,
      tone: file.says === 'ok' || file.says === 'none' ? file.says : 'warn',
      label: file.says === 'ok' ? 'guide' : file.says,
      x: fileEnd + (short ? STUB : 22),
      y: file.y,
      room: rightGap - STUB - 14,
    };
  });
  const withLight = (lines: Unlit[]): PathLine[] => {
    const lit = lines.filter((line) => line.tone === 'ok');
    const lags = lightLags(lit);
    return lines.map((line) => ({ ...line, lag: lags[lit.indexOf(line)] ?? 0 }));
  };

  return {
    height,
    columns,
    rows: rows.map((row, i) => ({
      key: row.key,
      targets: row.sources.map((source) => source.target),
      y: round(rowY[i]),
    })),
    files,
    fileHeight,
    memoryY,
    lines: [...withLight(left), ...withLight(right)],
  };
}
