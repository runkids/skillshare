/** Lays out JavaScript or TypeScript. The formatter is large, so it loads on first use. */
export async function formatCode(code: string) {
  const [{ format }, babel, estree] = await Promise.all([
    import('prettier/standalone'),
    import('prettier/plugins/babel'),
    import('prettier/plugins/estree'),
  ]);
  return format(code, { parser: 'babel-ts', plugins: [babel, estree], printWidth: 100 });
}

/** The line the formatter could not read, for a syntax error. */
export const errorLine = (error: unknown) => {
  const line = (error as { loc?: { start?: { line?: unknown } } } | null)?.loc?.start?.line;
  return typeof line === 'number' ? line : undefined;
};
