# GitHub plugin release tracking

## Scope

Exercise the plugin service from source discovery through native installation,
then check the CLI's handling of release options and reviewed revisions.

## Environment

Use the Linux devcontainer with the Go module cache populated. The fixture creates
temporary homes and a local Git repository, simulates GitHub API responses and
records calls to a fake native client. No live account or approval is needed.

## Steps

### 1. Sync to another machine and run repeated bulk updates

```bash
set -eu
cd /workspace
go test ./internal/plugin -count=1 -v -run '^TestPluginReleaseFlow(AcrossMachines|FailureIsolated)$' > "$HOME/release-sync.log"
grep '^--- PASS: TestPluginReleaseFlowAcrossMachines ' "$HOME/release-sync.log"
grep '^--- PASS: TestPluginReleaseFlowFailureIsolated ' "$HOME/release-sync.log"
```

**Expected:**
- exit_code: 0

### 2. Review a branch ahead of the release

```bash
set -eu
cd /workspace
go test ./internal/plugin -count=1 -v -run '^TestPluginReleaseFlowReviewBranchAhead$' > "$HOME/release-review.log"
grep '^--- PASS: TestPluginReleaseFlowReviewBranchAhead ' "$HOME/release-review.log"
```

**Expected:**
- exit_code: 0

### 3. Verify named CLI options and revision enforcement

```bash
set -eu
cd /workspace
go test ./cmd/skillshare -count=1 -v -run '^TestPluginRelease(Options|Review)$' > "$HOME/release-cli.log"
grep '^--- PASS: TestPluginReleaseOptions ' "$HOME/release-cli.log"
grep '^--- PASS: TestPluginReleaseReview ' "$HOME/release-cli.log"
```

**Expected:**
- exit_code: 0

## Pass Criteria

All three steps pass. A newer branch and unrelated releases leave the snapshot
alone. A matching release updates once. Lookup failure, moved tags, downgrades
and stale reviews preserve the installed files. Only a reviewed named update
replaces the branch that was ahead of the release.
