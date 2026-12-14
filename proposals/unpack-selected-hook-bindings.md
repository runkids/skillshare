# Feature Proposal: Unpack selected target-specific hook bindings

## Problem

An Agent Plugin can contain skills and a native hook that makes them work together. For example, a task-record skill can ship a session-start hook that resumes unfinished work. Installing the native plugin keeps this behavior on a compatible target. Unpacking its skill leaves a usable `SKILL.md` but loses automatic resume.

This is the documented boundary of [plugin unpack](../skills/skillshare/references/plugins.md). Discovery already reports root `hooks/` directories and vendor extensions as skipped in [`internal/bundle/spec.go`](../internal/bundle/spec.go). The AWS fixture in [`bundle_test.go`](../internal/bundle/bundle_test.go) includes a Claude extension that points at a hook manifest. This proposal extends the selection available to unpack. It does not assume that native hook formats are interchangeable.

## Proposed Solution

Start with one explicitly supported source format and target: a Claude command hook that the existing Skillshare hook manager can represent without changing its event, matcher, argument handling or execution context. For a first release, accept only bindings whose reviewed executable is already installed independently of the plugin. Skip commands that require copied scripts, vendor runtime state or plugin-root expansion. Report a precise reason for each skipped binding.

- CLI and dashboard previews show the source revision, target, event, matcher and command. Keep default selection empty. Discovery, preview and unpack never run the hook.
- Apply only the reviewed revision and selection. Reuse managed hook entries and native client trust. Do not change trust or enable execution as a side effect of unpack. A target that cannot preserve those conditions remains unsupported.
- Record bundle ownership independently of a user's hook of the same name. Preflight all selections before modifying resources. On update show changed execution details for renewed review. On removal preserve foreign entries and local edits, and identify any manual cleanup in the result. Retrying an interrupted apply must not register the same binding twice.
- Use the existing bundle lifecycle and hook services. No additional runtime dependency or custom translator is proposed.

Acceptance checks: a skill-only unpack remains byte-for-byte equivalent for its managed resources. A reviewed binding appears once on its selected target after ordinary hook sync and consent. The client can fire a harmless test event. Other targets stay unchanged. Unsupported bindings remain visible in preview. An existing name conflict, stale review or unsupported selection writes nothing. Updating, retrying and removing the bundle preserve user-owned state. Global and project scopes retain their own trust and ownership.

## Alternatives Considered

Native plugin installation already serves users who want the whole package on a supported client. A separate managed hook works today for users who maintain both pieces, but its updates and ownership no longer follow the bundle. Inferring equivalent events across clients or copying arbitrary executable assets would broaden the trust and compatibility problem. Neither is required for the proposed first release.

## Scope

- [x] Large (discovery, bundle selection and receipts, hook management, CLI/dashboard preview, documentation and tests).

Out of scope: reverse packing, translating events across clients, auto-enabling hooks and importing scripts relative to a plugin cache. A plugin that depends on one of these features should remain native or retain its separate managed hook.

## Open Questions

1. Is a reviewed, target-specific hook binding an acceptable resource for the bundle manager to own?
2. Which Claude command forms and events can the current hook manager preserve exactly, including project trust? An unsupported field should skip that binding rather than disappear during conversion.
3. Should an edited binding be detached on removal or remain a reported conflict? This choice should follow the hook manager's existing ownership contract.
