import { expect, it } from 'vitest';
import { codeTemplate } from '../components/hooks/hookCatalog';
import { hookCodeAgents } from '../api/hooks';
import { errorLine, formatCode } from './formatCode';

it('lays out TypeScript written on one line', async () => {
  expect(await formatCode('const a:string="x";if(a){b()}')).toBe(
    'const a: string = "x";\nif (a) {\n  b();\n}\n',
  );
});

it('names the line it cannot read', async () => {
  const error = await formatCode('const a = 1;\nconst b = {;\n').catch((e: unknown) => e);
  expect(errorLine(error)).toBe(2);
});

it.each(hookCodeAgents)('starts %s on code that is already laid out', async (agent) => {
  const template = codeTemplate(agent);
  if (template) expect(await formatCode(template)).toBe(template);
});
