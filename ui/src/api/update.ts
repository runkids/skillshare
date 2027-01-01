import { http, BASE, createSSEStream } from './http';
import type { UpdateResultItem, UpdateStreamSummary } from './types/update';

export const updateApi = {
  update: (opts: {
    name?: string;
    kind?: 'skill' | 'agent';
    force?: boolean;
    merge?: boolean;
    all?: boolean;
    skipAudit?: boolean;
    branch?: string;
  }) => http.post<{ results: UpdateResultItem[] }>('/update', opts),
  updateAllStream: (
    onStart: (total: number) => void,
    onResult: (item: UpdateResultItem) => void,
    onDone: (data: { results: UpdateResultItem[]; summary: UpdateStreamSummary }) => void,
    onError: (err: Error) => void,
    opts?: {
      names?: string[];
      kind?: 'skill' | 'agent';
      force?: boolean;
      merge?: boolean;
      skipAudit?: boolean;
      /** The names are everything that needs an update, not items picked one by one: a folder of
       * skills is then skipped when updating it would delete one of them or bring one back. */
      all?: boolean;
    },
  ): EventSource => {
    const params = new URLSearchParams();
    if (opts?.names?.length) params.set('names', opts.names.join(','));
    if (opts?.kind) params.set('kind', opts.kind);
    if (opts?.force) params.set('force', 'true');
    if (opts?.merge) params.set('merge', 'true');
    if (opts?.skipAudit) params.set('skipAudit', 'true');
    if (opts?.all) params.set('all', 'true');
    return createSSEStream(
      `${BASE}/update/stream?${params.toString()}`,
      {
        start: (d) => onStart(d.total),
        result: onResult,
        done: onDone,
      },
      onError,
      'Update stream failed',
    );
  },
};
