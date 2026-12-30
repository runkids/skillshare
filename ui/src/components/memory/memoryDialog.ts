/** The dialog open over the Memory tab. The page header and the tab both open them. */
export type MemoryDialog =
  | { kind: 'create' | 'checks' | 'brief' | 'trial' | 'organize' }
  | {
      kind: 'connect';
      /** Targets whose files start picked. */
      preselect?: string[];
    };
