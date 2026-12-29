# Feature Guide

The compass in the dashboard sidebar opens a list of short films, one per thing a user can do. Each film shows the feature at work, with subtitles, for someone who has never used skillshare.

## When a Film Is Due

Part of the same change, not a follow-up:

- **A new feature** a user can reach in the dashboard, or a CLI feature the dashboard shows the result of: add a film to the chapter of that page. A new page gets a new chapter.
- **A screen that got harder**: a new choice between modes, a setting whose effect shows somewhere else, a dialog with several steps. Add a film, or a scene to the one that covers it.
- **Changed behavior or button names**: play the film that shows it. A film that is no longer true is a bug.

No film for a bug fix, a renamed label nobody sees in a film, or a control whose label already says it all. When it is unclear, ask what a newcomer would get wrong; if there is an answer, that is the film.

## Written for a Newcomer

- **The first film that shows a thing says what it is**, in everyday words, before it shows what to do: what a skill, an MCP, a hook or a project is, and why someone would want it.
- **One film, one question.** Problem, action, result; about 8 to 16 seconds, up to 25 when it compares several things.
- **Subtitles are short spoken sentences**, one idea each, on screen long enough to read twice. No term that this film or an earlier one of the chapter did not explain. Commands, file and product names stay as they are; name the real product ("ChatGPT in the browser"), not a vague kind ("web chat").
- **The words name what moves.** A subtitle and the picture change together, and use the label that is on the real button.
- **Show the difference.** Put a tool, project or computer beside it where the thing does not happen.
- **Tell the truth.** Read the code first and try the steps. Do not promise what the feature does not do. Walk through the real dialog and show every button the user has to press, with its real label: a Find, a Save, a review or a confirmation included. Only opening the dialog is left out. Say when a sync is still needed, what else gets replaced, and which version it takes.
- **Leave no old label standing.** At the last step every label is still true: "Only here" goes once a copy exists.
- A solid line is a link that stays, a dashed one is read or downloaded again each time, a card that flies over is a copy, and nothing is drawn twice for effect.

Try it on someone, or on an agent, that knows only the pictures and subtitles: ask what the feature does and when they would use it. A wrong answer means the film changes, not the reader.

## Adding One

All in `ui/src/components/guide/`:

| Part | Where |
|---|---|
| The films, as data: columns of folders, sheets and buttons, what flies where, and when | `films-*.ts`, one `Story` each |
| Cards of each kind, the presses that come up often (`thenSync`, `saveThenSync`, `saveTwice` with `review`), a row that gets left out | `kit.ts` |
| The words drawn on the stage; use it there instead of `useT`, or Persian text swaps places with English names | `useWords.ts` |
| What a `Story` can hold, and where its things stand | `story.ts` |
| A `Story` drawn | `StoryClip.tsx` |
| Films drawn by hand, for motion a `Story` cannot tell; new films rarely need this | `*Clip.tsx`, `places.ts`, `parts.tsx` |
| The stage: camera, lines, pointer, big folder | `Stage.tsx` |
| Chapters and their order | `clips.ts` |
| Player, list, subtitles | `Guide.tsx`, `usePlayer.ts` |
| Styles, all under `ss-film*` and the names in that file | `ui/src/styles/guide.css` |

1. Write the subtitles first, then the `Story`: `beats` are the lengths of the steps in ms, `says` the steps at which each subtitle starts. The player holds a subtitle longer by itself when it needs more time to read (`paced` in `story.ts`). When everything at once is too small on a phone, give `lookTall` a closer view for each step.
2. Add `guide.clip.<id>` (its name in the list) and `guide.say.<id>.<n>` (its subtitles, from 1) to every locale. A word drawn in the picture is a key as well, unless it is a command, file or product name. Screen readers get the same subtitles.
3. Register it in `clips.ts`. `clips.test.ts` fails when a film lacks its name or a subtitle in English, and `i18n.test.ts` when another locale lacks a key English has.

A new style name must not exist in another stylesheet; they are all global, and a shared name changes both screens. General rules for this kind of motion are in the `motion` topic.

## Verification

Stop the film at every subtitle and look at the frame, at 1440 px and at a phone width, in English and one other language: nothing cut off, nothing outside the picture, no button over a card (labels are longer in German and French), text large enough to read. Check reduced motion, which shows the same steps without movement.
