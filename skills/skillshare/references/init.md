# Init Command

Initialize skillshare configuration (global or project).

## Global Init

**Source:** `~/.config/skillshare/skills` by default. Respects `$XDG_CONFIG_HOME` — if set, uses `$XDG_CONFIG_HOME/skillshare/skills`. Use `--source` only if user explicitly requests a custom path.

### Flags

| Flag | Description |
|------|-------------|
| `-c, --copy-from <name\|path>` | Import skills from target/path |
| `--no-copy` | Skip copying skills from tools. Existing skills stay in the source. |
| `-t, --targets "claude,cursor"` | Specific targets |
| `--all-targets` | All detected targets |
| `--no-targets` | Skip target setup |
| `--git` | Initialize git repo |
| `--no-git` | Skip git init |
| `-d, --discover` | Discover new AI tools (no terminal: adds every new tool) |
| `--discover --select "a,b"` | Non-interactive discovery |
| `-s, --source <path>` | Custom source path |
| `--remote <url>` | Set git remote (implies --git); pulls a repo that has skills, repo version wins for same-name skills (local copy goes to the trash) |
| `--git-root <scope>` | Git scope: `skills`, `agents`, `extras`, or `root` |
| `--skill` | Install built-in skillshare skill (default) |
| `--no-skill` | Skip built-in skill installation |
| `-n, --dry-run` | Preview changes |

A fresh `root` setup pulls the default branch even if it contains only agents, extras or a README. It keeps both sets of `.gitignore` rules, with local rules last, and keeps `config.yaml` local. If the remote tracks `config.yaml`, remove it from tracking there before pulling. An existing local root repository keeps its history. Run `skillshare pull` before pushing.

New `skills` and `root` repositories get `* -text` in `.gitattributes` so Git preserves file bytes across different `core.autocrlf` settings. This keeps installation and audit hashes valid. Existing repositories, remote checkouts and existing attributes keep their own rules. For an older repository, review local changes on the machine with the original files, add the rule if compatible, then commit and push the attributes and original files together. The rule alone cannot restore bytes Git already converted. When connecting a remote, only a fresh setup that confirmed the remote has no attributes and needs no initial pull adds this default.

### AI Usage (Non-Interactive)

Without a terminal, `init` asks nothing and uses the defaults: every detected tool, every existing skill imported, git on, built-in skill installed, then a first sync. Each decision is printed with the flag that changes it. A pulled repo never includes `config.yaml`, so the other machine's targets, paths and `include` / `exclude` filters are not restored; pass `--no-targets` to set them up before the first sync.

```bash
# Defaults: a working setup in one command
skillshare init

# New machine with an existing skillshare repo (pulls its skills)
skillshare init --remote git@github.com:you/skills.git

# Start empty instead of importing
skillshare init --no-copy

# Verify
skillshare status
```

### Adding New Targets Later

```bash
skillshare init --discover --select "windsurf,kilocode"
```

Codex reads `~/.agents/skills`, so `--select codex` adds `universal` when Codex is found on the machine.

---

## Project Init (`-p`)

Creates `.skillshare/` in the current directory. `--visible` uses `skillshare/` instead.
Examples below use the default hidden directory.

### Flags

| Flag | Description |
|------|-------------|
| `-p, --project` | Enable project mode |
| `--visible` | Use `skillshare/` instead of `.skillshare/` |
| `-t, --targets "claude,cursor"` | Specific targets (default: every detected tool) |
| `-d, --discover` | Discover new AI tools |
| `--discover --select "a,b"` | Non-interactive discovery |
| `-n, --dry-run` | Preview changes |

**Note:** `--copy-from`, `--git`, `--source` are not available in project mode.

### AI Usage (Non-Interactive)

```bash
# Every detected tool
skillshare init -p

# Or specific targets
skillshare init -p --targets "claude,cursor"

# Verify
skillshare status
```

### What It Creates

```
.skillshare/
├── config.yaml       # targets list
├── .gitignore        # ignores cloned repos
└── skills/           # project skill source
```

### Adding Targets to Existing Project

```bash
skillshare init -p --discover --select "windsurf"
```
