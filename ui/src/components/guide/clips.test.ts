import { describe, expect, it } from 'vitest';
import en from '../../i18n/locales/en.json';
import { CHAPTERS, HIGHLIGHTS } from './clips';
import { paced } from './story';

const text = en as Record<string, string>;
const clips = [...HIGHLIGHTS, ...CHAPTERS.flatMap((chapter) => chapter.clips)];

describe('the feature guide', () => {
  it('has a name for every chapter and every film', () => {
    const names = [
      ...CHAPTERS.map((c) => c.name),
      ...clips.map((c) => `guide.clip.${c.id}`),
      ...HIGHLIGHTS.map((c) => `guide.why.${c.id}`),
    ];
    expect(names.filter((key) => !text[key])).toEqual([]);
  });

  it('has every film in one place only', () => {
    const ids = clips.map((c) => c.id);
    expect(ids.filter((id, i) => ids.indexOf(id) !== i)).toEqual([]);
  });

  it('has as many subtitles as each film shows, and none left over', () => {
    const shown = clips.flatMap(({ id, film }) =>
      film.says.map((_, i) => `guide.say.${id}.${i + 1}`),
    );
    expect(
      Object.keys(text)
        .filter((key) => key.startsWith('guide.say.'))
        .sort(),
    ).toEqual(shown.sort());
  });

  it('starts every film with a subtitle and changes it only at a step', () => {
    const wrong = clips.filter(
      ({ film: { cues, says } }) =>
        says[0] !== 0 ||
        says.some((step, i) => i > 0 && (step <= says[i - 1] || step >= cues.length)) ||
        cues.some((cue, i) => i > 0 && cue <= cues[i - 1]),
    );
    expect(wrong.map(({ id }) => id)).toEqual([]);
  });

  it('holds a subtitle until there was time to read it', () => {
    const long = 'x'.repeat(100);
    // The first line gets 6.5 s instead of 1 s, and the steps after it move along.
    expect(paced([500, 1000, 9000], [0, 2], [long, 'x'])).toEqual([500, 6500, 14500]);
  });
});
