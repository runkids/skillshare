/** What is pasted into the composer, and the hooks the server reads in it. */
import { useEffect, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { hooksApi } from '../../api/hooks';
import { queryKeys } from '../../lib/queryKeys';

export interface Paste {
  agent: string;
  text: string;
}

/** The hooks the server reads in the pasted text, once typing pauses. Until it has read the
 * current text there are none, so what an earlier text held cannot be added. */
export function usePasted(paste: Paste | null, project?: string) {
  const text = paste?.text.trim() ?? '';
  const agent = paste?.agent ?? '';
  const [settled, setSettled] = useState(text);
  useEffect(() => {
    const id = setTimeout(() => setSettled(text), 300);
    return () => clearTimeout(id);
  }, [text]);
  const read = useQuery({
    queryKey: [...queryKeys.hooksImport(project ?? '', agent), settled],
    queryFn: () =>
      hooksApi.import({ from: agent, content: settled, ...(project && { root: project }) }),
    enabled: Boolean(paste && settled),
    retry: false,
  });
  return text === settled ? read : { data: undefined, error: null };
}
