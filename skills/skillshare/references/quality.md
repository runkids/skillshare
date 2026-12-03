# Quality score

Use `skillshare quality <skill>` to score one source skill without network or
LLM calls. The deterministic score starts at 100 and checks the existing lint
rules, token budgets, and file hygiene. `--json` writes the score and grade as
machine-readable output; `--fail-under 80` exits 1 when the score is below 80.

Use `-p` for a project source or `-g` for the global source. Read the website
reference for the deduction weights and grade bands.
