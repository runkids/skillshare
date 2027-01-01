---
sidebar_position: 10
description: Keep one WhatsApp commerce reply skill in a single source, audit it by hand, and sync it to every AI tool so prices, stock and delivery fees never drift between copies.
---

# Recipe: WhatsApp Commerce Skill

> One reply skill for a small WhatsApp seller, synced to every AI tool.

## Scenario

A small seller answers customers on WhatsApp and drafts replies with more
than one AI tool. The reply rules are the same everywhere:

- Greet the customer and keep a stable form of address (for example,
  always *vous* in French, never a mix of *tu* and *vous*)
- Answer catalogue questions with exact prices and stock
- Quote the delivery fee and delay exactly as written
- Never invent a price, a discount, or a deadline

Copying those rules into each tool creates separate versions. The price
list changes in one tool and stays stale in the others, and a customer
gets two different prices for the same product.

Keep the rules in one skill in the skillshare source instead. Edit once,
audit, then sync to every configured target.

## Solution

### Step 1: Initialize and create the skill

```bash
skillshare init
skillshare new whatsapp-commerce
```

`init` creates the config, the source directory, and the detected
targets. `new` creates `~/.config/skillshare/skills/whatsapp-commerce/`
with a `SKILL.md` template (on Windows, under `%AppData%\skillshare\`).

### Step 2: Write the skill with synthetic data

Replace the template with your reply rules. The example below is fully
synthetic — invented shop, products, and prices. Put your real catalogue
in your own copy, never in a shared example:

```markdown
---
name: whatsapp-commerce
description: Draft WhatsApp customer replies for a small shop, with exact catalogue prices, stock and delivery fees.
---

# WhatsApp Commerce Replies

Draft replies to customers. Keep a stable *vous* form of address.

## Catalogue (synthetic example)

| Product | Price | Stock |
|---------|-------|-------|
| Blue bag | 8,500 FCFA | 4 |
| Black bag | 8,500 FCFA | 2 |
| Red scarf | 3,000 FCFA | 10 |

Delivery: 1,000 FCFA, same day if ordered before 17:00.

## Rules

1. Quote prices, stock, delivery fees and delays exactly as above.
2. If a product or detail is not listed, say you will check — never
   invent a price, a discount, or a deadline.
3. Confirm the order summary before asking for payment details.
4. Close politely, for example: « Merci pour votre confiance. »
```

### Step 3: Audit by hand, then sync

Run the audit yourself first:

```bash
skillshare audit whatsapp-commerce
```

Read the audit result before going further. If it reports findings,
review them and fix the skill before syncing. Only then distribute the
source to your targets:

```bash
skillshare sync
```

`sync` does not replace reading the audit result, which is why the two
commands are separate steps here rather than one block to paste.

### Step 4: Update the price list once

When a price changes, edit the catalogue table in the source `SKILL.md`
only. For example, change the blue bag from 8,500 FCFA to 9,000 FCFA.
Then audit again, on its own:

```bash
skillshare audit whatsapp-commerce
```

Review any findings, then sync:

```bash
skillshare sync
```

If a tool still quotes the old price, check the catalogue in that
target's `SKILL.md`. If the file still shows the old price, check
`skillshare status` and review the sync output. If the file is up to
date, reload the skill or restart the tool and ask again.

How fast each tool sees the change depends on its sync mode:

- **Merge mode** targets link to the source, so an edit is visible
  immediately, even before the next sync.
- **Copy mode** targets hold their own copies, so they keep the old
  price until you run `skillshare sync` again.

That is why the audit-then-sync step matters after every price change:
it is the only way copy-mode tools catch up.

## Verification

- `skillshare list` shows `whatsapp-commerce`
- `skillshare audit whatsapp-commerce` passes, or its findings are
  reviewed before syncing
- `skillshare status` shows the configured targets are synced
- Ask two tools for the blue bag's price and delivery fee. Both should
  match the current catalogue. After the example change in Step 4, that
  means 9,000 FCFA for the bag and 1,000 FCFA for delivery.

## Variations

- **Project mode**: Keep the skill with a shop repository using
  `skillshare init -p`, so a teammate who clones the repo syncs the same
  reply rules. See [Project Mode Workflow](/docs/how-to/recipes/skill-per-project-workflow).
- **Team shop**: Track the skills source in Git and share it with
  `skillshare push` / `skillshare pull`, so every seller on the team
  drafts from the same catalogue.
- **Copy mode everywhere**: If symlinks do not work on a machine, set
  `skillshare target <name> --mode copy` and sync after every edit.

## Related

- [Creating Skills](/docs/how-to/daily-tasks/creating-skills)
- [audit](/docs/reference/commands/audit)
- [sync](/docs/reference/commands/sync)
- [target](/docs/reference/commands/target)
