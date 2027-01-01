/** The dialog open over the Memory tab. The page header and the tab both open them. */
export type MemoryDialog =
  | { kind: 'checks'; initial?: string }
  | { kind: 'create' | 'brief' | 'trial' | 'organize' | 'recap' | 'graph' }
  | {
      kind: 'connect';
      /** Targets whose files start picked. */
      preselect?: string[];
    };
