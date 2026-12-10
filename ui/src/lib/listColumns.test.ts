import { describe, expect, it } from 'vitest';
import { listColumns } from './listColumns';

describe('listColumns', () => {
  it('keeps the fixed sizes until the list is measured', () => {
    expect(listColumns(0, false)).toEqual({ source: true, targets: 140, icons: 4 });
  });

  it('shows more logos in a wide list', () => {
    expect(listColumns(1080, false).icons).toBeGreaterThan(4);
  });

  it('drops the source column when it would squeeze the name', () => {
    expect(listColumns(560, false).source).toBe(false);
  });

  it('keeps the source column in a wide list', () => {
    expect(listColumns(1080, false).source).toBe(true);
  });

  it('keeps four logos in a 560px list', () => {
    expect(listColumns(560, false).icons).toBe(4);
  });

  it.each([false, true])('leaves the name room in a 400px list (projects: %s)', (projects) => {
    expect(listColumns(400, projects).targets).toBeLessThan(400 - 32 - 214);
  });

  it.each([false, true])('keeps one logo in a 300px list (projects: %s)', (projects) => {
    expect(listColumns(300, projects).icons).toBe(1);
  });

  it('stops growing the targets column at its cap', () => {
    expect(listColumns(4000, false).targets).toBe(360);
  });
});
