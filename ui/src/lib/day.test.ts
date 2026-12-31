import { expect, it } from 'vitest';
import { firstWeekday } from '../i18n/format';
import { dateOf, dayOf } from './day';

it('keeps the day on the clock here', () => {
  for (const day of ['2026-01-01', '2026-03-29', '2027-12-31', '2028-02-29'])
    expect(dayOf(dateOf(day))).toBe(day);
  expect(dayOf(new Date(2026, 11, 31, 23, 59))).toBe('2026-12-31');
});

it('starts the week as the language does', () => {
  expect(['en', 'de', 'fa'].map((locale) => firstWeekday(locale as 'en'))).toEqual([0, 1, 6]);
});
