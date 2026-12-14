# Feature Proposal: Unpack selected target-specific hook bindings

Related issue: [#1341](https://github.com/runkids/skillshare/issues/1341).

## Problem

An Agent Plugin can contain skills and a native hook that makes them work together. For example, a task-record skill can ship a session-start hook that resumes unfinished work. Installing the native plugin keeps this behavior on a compatible target. Unpacking its skill leaves a usable `SKILL.md` but loses automatic resume.

This is the documented boundary of [plugin unpack](../skills/skillshare/references/plugins.md). Discovery already reports root `hooks/` directories and vendor extensions as skipped in [`internal/bundle/spec.go`](../internal/bundle/spec.go). The AWS fixture in [`bundle_test.go`](../internal/bundle/bundle_test.go) includes a Claude extension that points at a hook manifest. This proposal extends the selection available to unpack. It does not assume that native hook formats are interchangeable.

## Proposed Solution

Start with one explicitly supported source format and target: a Claude command hook that the existing Skillshare hook manager can represent without changing its event, matcher, argument handling or execution context. For a first release, accept only bindings whose reviewed executable is already installed independently of the plugin. Skip commands that require copied scripts, vendor runtime state or plugin-root expansion. Report a precise reason for each skipped binding.

- CLI and dashboard previews show the source revision, target, event, matcher and command. Keep default selection empty. Discovery, preview and unpack never run the hook.
- Apply only the reviewed revision and selection. Reuse managed hook entries and native client trust. Do not change trust or enable execution as a side effect of unpack. A target that cannot preserve those conditions remains unsupported.
- Record bundle ownership independently of a user's hook of the same name. Preflight all selections before modifying resources. On update show changed execution details for renewed review. On removal preserve foreign entries and local edits, and identify any manual cleanup in the result. Retrying an interrupted apply must not register the same binding twice.
- Use the existing bundle lifecycle and hook services. No additional runtime dependency or custom translator is proposed.

Finding an interpreter on `PATH` is not enough: its arguments may still depend on a file that unpack will not install. For this first version, support only a command form whose complete dependencies and semantics the importer can establish. An unrecognized field or unresolved dependency skips the whole binding, with its reason. Report a possible duplicate if the same native plugin is installed for that target.

### Acceptance cases for implementation

Use a local plugin with one skill and one Claude `SessionStart` binding. The fixture executable is installed separately and only records an invocation in the isolated test directory. Assertions check the managed receipts and effective target configuration as well as that record.

| Case | Expected observation |
|---|---|
| Default selection, preview, or cancelled review | Skill-only selection produces the existing managed resources. Preview and cancellation change no resources. None fires the hook. |
| Explicit binding, supported target | After apply, normal sync and native consent, a fresh session fires the fixture exactly once. A second apply or sync does not add a second binding. Other targets are unchanged. |
| Unsupported target, field or plugin-relative dependency | Discovery explains the omission. Requesting the unsupported binding explicitly fails before any selected resource is written. |
| Source changes since preview, or a foreign entry owns the name | Apply refuses the stale or conflicting selection. Existing skills, hooks and receipts stay intact. |
| Update changes event, matcher or command | Check shows the change. The previously accepted behavior remains active until the new selection is reviewed. |
| Local edit, removal or interruption during apply | Removing an unchanged owned binding removes only that binding. Preserve local edits and unrelated hooks. A retry reconciles the receipt and binding without duplication. |
| Global and project configurations exist | The selected scope's trust still applies. No entry, approval or invocation leaks to the other scope. |

The [bundle tests](../internal/bundle/bundle_test.go) cover analogous selection, stale-review and local-edit scenarios for existing resources. They establish the baseline, not that any hook acceptance case already passes.

## Alternatives Considered

Native plugin installation already serves users who want the whole package on a supported client. A separate managed hook works today for users who maintain both pieces, but its updates and ownership no longer follow the bundle. Inferring equivalent events across clients or copying arbitrary executable assets would broaden the trust and compatibility problem. Neither is required for the proposed first release.

## Scope

- [x] Large (discovery, bundle selection and receipts, hook management, CLI/dashboard preview, documentation and tests).

Out of scope: reverse packing, translating events across clients, auto-enabling hooks and importing scripts relative to a plugin cache. A plugin that depends on one of these features should remain native or retain its separate managed hook.

## Open Questions

1. Is a reviewed, target-specific hook binding an acceptable resource for the bundle manager to own?
2. Which Claude command forms and events can the current hook manager preserve exactly, including project trust? An unsupported field should skip that binding rather than disappear during conversion.
3. Should an edited binding be detached on removal or remain a reported conflict? This choice should follow the hook manager's existing ownership contract.
