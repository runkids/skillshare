# Motion That Explains

Use when a dashboard screen needs a small animation to show what a feature does, not only to confirm a click. Everyday motion (page entry, dialogs, toasts, disclosures, hover) stays in section 7 of the `skillshare-ui-website-style` guide.

## When to Use It

The maintainer likes this style and wants more of it where it carries meaning. Use it when all three hold:

- The user sees the control rarely: adding a project, a first import, an empty state, onboarding.
- A sentence alone leaves the result unclear: what turns into what, where files go, what is skipped.
- The object on screen can act out the result: a folder opens and gives out its contents, two files become one, a link reaches a target.

Do not use it on row actions, filters, tabs, keyboard shortcuts, or anything a user does many times a day. Never move data the user is reading or editing. If the motion could be removed and nobody would understand less, leave it out.

## Rules

- **Say one thing.** Name it in a sentence first ("each Git repo in this folder becomes a project"), then draw only that. That sentence goes to screen readers only: on screen there is the picture, a title and a button, and no line under it (the maintainer had those removed).
- **Show cause, then result.** The source reacts first, the result leaves it, the result stops where it stays. Someone who sees only the last frame must still understand it.
- **Tell the truth.** Check the rule in the code first. Show what is skipped and why, and label made-up names as an example. When a nearby setting changes the result, the picture follows it.
- **Play once.** Start when the user turns the feature on, then rest. Offer a small Replay button; never loop. Keep one reaction near 500 ms and a whole scene under 4 s, and never block input while it plays. On a page people come back to, such as Settings, it rests on its end and plays only when the choice changes (`still` in `useSteps`).
- **Nothing around it moves.** Reserve the final size, so labels and controls stay in place. On replay, change only the parts whose state changes.
- **Same drawing language.** Lucide-like strokes in `currentColor` or `--ink-2`, fills from `--surface`, `--sunken` and `--line-2`. Hue only for meaning (`--accent`, `--ok`); pastels (`--pa`, `--pc`) only in Playful. No emoji, glow or gradient.
- **CSS first.** Transition `transform` and `opacity`, driven by a class or state, so a second click turns it around midway. No keyframes for a toggle and no animation library.
- **Reduced motion shows the last frame**, at most with a short fade.

## From One Side to the Other

- **Only a small token crosses the gap**, while a line grows with it on the same curve (`--move`, 600 ms). A whole card flying over reads as a jump.
- **Content settles in place.** A card or row on the far side appears with a move of a few pixels, once the token arrives.
- **No overshoot on a long trip**, and no pause halfway. A bounce fits a flap or a sheet, not a crossing.
- **Replay resets unseen.** Going back to the start has no transition for positions, so nothing streaks back.
- **A solid line means a link** that stays; a dashed one means it is fetched again; no line means a copy.
- **A form with many fields becomes the picture itself**: the source on the left, the field where the tool reads on the right, joined once it is filled in. Its help line changes with the focused field.

## Building One

| Part | Where |
|---|---|
| Steps, start on screen, replay, reduced motion | `useSteps` in `ui/src/components/explain/` |
| Framed scene with two sides and Replay | `Scene`, `Card`, `Row`, `Gap`, `Rail`, `Token`, `Bit` in `Explain.tsx` there |
| Picture on an empty page | `PagePicture` there, passed as `picture` to `EmptyState`, with the same in words as `pictureText` |
| One source with lines to several tools or projects | `Wires` and `PlaceCard` in `Fan.tsx` there |
| Form that is its own picture | `JoinPanel` and `JoinRow` in `ui/src/components/targets/JoinRow.tsx` |
| Styles | `ui/src/styles/explain.css` (`.ss-ex*`, `.ss-join*`) |

`useSteps(waits, scene)` counts from 0 (before) to `waits.length` (the end). Elements only say from which step they are on, so the last step is the still picture that reduced motion shows. Keep `waits` a constant outside the component. Pass what the user picked as `scene`, and the picture plays again when it changes.

The drawing is left to right in every language and hidden from screen readers, so `caption` or `pictureText` has to say what it shows. A fact the picture cannot show belongs beside the control, not under the picture. Text in it is translated; short words, because a tag has room for about 18 characters.

## Reference: the Opening Folder

`FolderMark` in `Explain.tsx`: a back with the tab and a front flap over it, 16 px, for rows and card headers. The front tips open with `skewX(-18deg) scaleY(.72)` about its bottom edge, in 360 ms on `--spring-bounce`, and closes in 200 ms without a bounce. SVG parts need `transform-box: fill-box`, or they turn around the picture's corner. Use this component instead of copying the SVG.

For a list, put source and result on the same row: a highlight goes down the rows, each match opens its folder, and the result appears on its side. A row without a result says why in a few words.

The films of the feature guide have their own player and rules: load `feature-guide`.

## Verification

- Play it at a fifth of the speed and capture the frames; each one should make sense as a still.
- Toggle it five times quickly: it must end in the right state, with closed content out of the tab order.
- Check Clean and Playful, light and dark, a phone width, and reduced motion.
- Show it to the user before building it: this motion is judged by whether people understand it.
