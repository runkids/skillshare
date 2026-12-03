---
sidebar_position: 5
---

# quality

Score one source skill with deterministic checks. The score is stable across
machines and does not use the network or an LLM.

```bash
skillshare quality pdf-tools
skillshare quality pdf-tools --fail-under 80
skillshare quality pdf-tools --json
skillshare quality pdf-tools --project
```

The report starts at 100 points and deducts 15 points for each lint error and
5 for each lint warning. It also checks the description and body token budgets
(300 and 2,000 estimated tokens), and deducts 5 points for hidden files or
symlinks beside `SKILL.md`. Scores map to grades **A** (90–100), **B** (80–89),
**C** (70–79), **D** (60–69), and **F** (0–59).

## Options

| Option | Description |
| --- | --- |
| `--fail-under <score>` | Exit with status 1 when the score is below 0–100 `<score>`. |
| `--json` | Write the score, grade, checks, and lint issues as JSON. |
| `-p, --project` | Read the project's skills source. |
| `-g, --global` | Read the global skills source. |

`--fail-under` is useful in CI. JSON reports include `passed` and `fail_under`
so callers do not need to parse human output.
