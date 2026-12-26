import { downloadText } from './downloadText';

/** Saves `data` as a pretty-printed JSON file. */
export const downloadJson = (filename: string, data: unknown) =>
  downloadText(filename, JSON.stringify(data, null, 2) + '\n', 'application/json');
