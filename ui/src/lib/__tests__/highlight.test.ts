import { expect, it } from 'vitest';
import { shebangLang } from '../highlight';

it.each([
  ['#!/bin/sh\nfi', 'sh'],
  ['#!/usr/bin/env bash\nfi', 'sh'],
  ['#!/usr/bin/env python3\nimport sys', 'py'],
  ['#!/usr/bin/env -S deno run\n', 'ts'],
  ['#!/home/node/share/bin/python3.12\n', 'py'],
  ['#!/usr/bin/awk -f\n', ''],
  ['# not a shebang: bash', ''],
])('reads the language of %j', (code, lang) => {
  expect(shebangLang(code)).toBe(lang);
});
