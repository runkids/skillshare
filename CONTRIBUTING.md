# Contributing to skillshare

Thanks for your interest in contributing! This guide helps you get started.

## Start with an Issue

The best way to contribute is to [open an issue](https://github.com/runkids/skillshare/issues/new). Issues are where ideas, feature requests, and design discussions happen. This helps us:

- Align on whether the change fits the project direction
- Agree on scope and approach before any code is written
- Avoid investing time in work that may not be merged

**Confirm every issue yourself before you open it.** You, not only your agent, have run into the problem or reproduced it by hand on a current version, and can describe what you did and what happened. Please don't file findings from an automated scan that you haven't checked.

**Please keep at most 10 open issues per person**, so that everyone's reports get seen. Start with the problems everyday users are most likely to hit, with data loss first.

**Please open an issue before writing code**, even if you're confident in the approach. Skipping this step is the most common reason contributions can't be accepted.

## Pull Requests

### What PRs are good for

PRs work best for **small, focused changes**:

- Bug fixes with a clear reproduction
- Typo and documentation corrections
- Small improvements (a few files, under ~200 lines of meaningful change)
- Small features (see below)

These can go straight to a PR. Link an issue if one exists; a small feature needs one (below).

### Open PR Limit

Please keep at most **10 open PRs per person**, so that each one can be reviewed properly. [Issues have the same limit](#start-with-an-issue). If you have more fixes ready, start with the ones that matter most to everyday users, with data loss first, and open the next as slots free up.

### Small Features

A small, self-contained feature can go straight to a PR, linked to an issue that describes it. For example:

- Adding a built-in target
- A new flag, output field, or `--json` output for an existing command
- Another addition in a few files that leaves existing behavior unchanged

### Larger Features and Design Changes

These need the `approved` label on their issue before a PR is opened:

- New commands, config keys, or file formats
- Changes to how an existing flow behaves, such as sync, install, or pull
- Work that touches several areas, or that would be split into a series of PRs

For these:

1. **Open an issue** to describe the idea and the problem it solves
2. **Submit a proposal** — copy [`proposals/TEMPLATE.md`](proposals/TEMPLATE.md), fill it in, and open a PR to `proposals/`

Approval is the `approved` label on the issue, added by the maintainer once the direction is settled, and approved proposals are added to the roadmap. After that, you can open a PR that implements it, linked to the issue, or leave the implementation to the maintainer. A PR for a larger feature or design change without the label may be closed without review. If you are not sure which kind yours is, ask in the issue first.

> **Note:** A feature PR is not guaranteed to be merged, even with approval. To keep the project's architecture and code conventions consistent, the maintainer may build the feature differently and use your PR as a reference. Every contribution is valuable either way: it shapes the final implementation.

### AI-Assisted Contributions

Every contribution is truly appreciated, and AI coding tools are welcome; skillshare is built for them. Fully autonomous contributions are not, and **please don't use AI to open issues or PRs in bulk**. One person reviews them all, and a few that you have checked yourself help far more than a long list.

- **You are the author.** You have read, run, and can explain every line of the diff.
- **Issues count too.** An agent may help you write an issue, but you confirm the problem yourself first (see [Start with an Issue](#start-with-an-issue)).
- **Answer reviews yourself.** Don't paste review comments into a model and post its reply unchecked.
- **Don't split to fit.** Splitting one change into several PRs to stay under the size guideline doesn't make it small.
- **Keep claims checkable.** Statements such as "approved" or "tests pass" in a PR must match what the issue and CI show.
- **Check before you open.** If your agent loads this repository's project skills, ask it to run `skillshare-contribution-check` before opening a PR. It checks the change against this guide.

### PR Checklist

- [ ] Linked to an issue (required for features, recommended for bug fixes)
- [ ] Larger features and design changes: the linked issue has the `approved` label
- [ ] I've reviewed every line of the diff and can explain it
- [ ] Tests included and passing (`make check`)
- [ ] No unrelated changes in the diff
- [ ] Commit messages explain "why", not just "what"
- [ ] Scope is focused — one concern per PR
- [ ] I have at most 10 open PRs, including this one

## Translated READMEs

The language links at the top of each README are sorted by language code (`de`, `es`, `fr`, `ja`, `ko`, `pt-BR`, `zh-CN`, `zh-TW`), with English first as the source. Add a new language at its place in that order, name the file `README-<code>.md`, and use the language's own name without a region or flag.

## Development Setup

All development and testing should be done inside the **devcontainer**. This ensures a consistent environment (Go toolchain, Node.js, pnpm, and demo content are pre-configured).

Repository-specific task context is indexed in the [developer wiki](wiki/README.md). Agents should load the closest topic with `python3 scripts/ai-context.py <topic>` before making changes.

```bash
git clone https://github.com/runkids/skillshare.git
cd skillshare
make devc            # start devcontainer + enter shell (one step)
```

Once inside the devcontainer:

```bash
make build           # build binary → bin/skillshare
make test            # unit + integration tests
make check           # fmt + lint + test (must pass before PR)
make ui-dev          # Go API server + Vite HMR for Web UI
```

Other devcontainer commands:

```bash
make devc-down       # stop devcontainer
make devc-restart    # restart devcontainer
make devc-reset      # full reset (remove volumes)
make devc-status     # show devcontainer status
make devc-disk       # report disk usage
```

## Questions?

Not sure where to start? Browse [open issues](https://github.com/runkids/skillshare/issues) or open a new one to discuss your idea.
