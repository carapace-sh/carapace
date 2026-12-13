# State Directory Reference

Reference for carapace's shell state directory mechanism — the `CARAPACE_SHELL_STATE` environment variable, the per-shell snippet fragments that set it up, the Go-side `Value` reader and `Prune` cleanup, and the security model that protects them. Shell-specific snippet embedding is covered by the per-shell deep dives; this document is the cross-cutting view.

## Source Files

| File | Purpose |
|------|---------|
| `pkg/state/state.go` | `Value` reader, `Prune` cleanup, guards |
| `pkg/state/item.go` | `Item` type and the standard state item catalog |
| `pkg/state/base.go` | `Base` runtime-base validation at generation time, per-dialect escaping |
| `pkg/state/snippet.go` | Per-dialect setup fragments (`state.Setup(shell, items...)`, `state.Snippet(shell, content)`) |
| `pkg/state/owned_unix.go` | `ownedByCurrentUser` (unix, real uid check) |
| `pkg/state/owned_other.go` | `ownedByCurrentUser` (always false — state is unix-only) |
| `internal/shell/zsh/snippet.go` | Inline zsh state setup + `hashdirs` writer |

## Why State Files Exist

Some state cannot be passed through the environment: the zsh `hash -d` table (named directories) can exceed `MAX_ARG_STRLEN` (128 KiB), making `execve` fail with E2BIG and breaking every completion (#1361). Instead the shell writes the table to a state file and passes only the directory path. Companion projects (carapace-bin) use the same layout for builtin state.

## State Items

Standard state items are defined as file name constants in `pkg/state/item.go` (`state.NamedDirectories`, `state.Aliases`, `state.Builtins`, `state.Functions`, `state.Jobs`, `state.Variables`). The per-shell producer statements writing them are held in `pkg/state/snippet.go` (`shellProducers`); `state.Setup(shell, items...)` fails for unsupported (shell, item) combinations, so the catalog is enforceable. Clients select the items they want; custom items go through `state.Snippet(shell, content)`. Producers reference the fragment's path variable and write names-only data.

## Layout

```
<runtime>/carapace/state/<uid>/<pid>
```

- `<runtime>`: validated once at snippet-generation time in Go (`state.Base()`): the first of `$XDG_RUNTIME_DIR` and `$TMPDIR` that is an absolute, real (non-symlinked) directory owned by the current user and not writable by group or others. The validated base is baked into the generated snippet; when nothing qualifies, no state block is generated at all. Under XDG this is a root-owned, mode-700 directory per user.
- `carapace/state`: the shared scope, defined by `state.Scope` (`"carapace/state"`).
- `<uid>`: per-user scope (`id -u`).
- `<pid>`: per-shell directory, recreated by every shell instance. The shell rewrites its state files on every completion, so directory/file mtime is a liveness signal.

## Security Model

The runtime base is validated once at snippet-generation time by the same Go primitives the reader and pruner use, so the shell never evaluates the base itself; the state directory still travels through the environment (`CARAPACE_SHELL_STATE`) at completion time, so the read side keeps treating it as untrusted. The defense is layered:

### Go side — generation (`Base`)

`state.Base()` runs once when a snippet is generated, not on every completion:

- **Candidate list** (`basePolicy`) — `$XDG_RUNTIME_DIR` first, `$TMPDIR` as fallback; making XDG mandatory later is a one-entry change.
- **Reality** — the base must be an absolute path to a real (Lstat, so non-symlinked) directory.
- **Ownership** — the base must be owned by the current user (`ownedByCurrentUser`, the same primitive the reader and pruner use).
- **No group/other write access** — `perm&0o022 == 0`, which the shell could not check portably; this is what makes planting below the base impossible for other local users.
- **Shape** — values containing newlines are refused, as they would break every embedded string literal.
- **`CARAPACE_STATE_BASE`** — test-only override, used verbatim without validation so golden fixtures stay byte-stable across machines.
- **Escaping** — the validated base is escaped per dialect (POSIX/fish/nushell/elvish/xonsh double- and single-quoted string rules) before being baked in; escaping is unit-tested.

### Go side — reads (`Value`)

- Path must be absolute; empty value means "no state".
- **Layout match and scope reality** (`matchesLayout`, `scopeReal`) — the same checks pruning uses, so a planted or symlinked scope cannot redirect reads into attacker-chosen content.
- `os.OpenRoot` confines every read to the given directory.
- Only regular files (symlinks rejected via `f.Stat`), capped at 1 MiB.

### Go side — pruning (`Prune`)

`Prune` removes stale sibling directories of dead shells, which is the dangerous operation. It refuses to act unless every check passes:

1. **Absolute path** — relative paths are ignored.
2. **Layout match** (`matchesLayout`) — the path must lexically match `<anything>/carapace/state/<numeric>/<numeric>`.
3. **Scope reality** (`scopeReal`) — `…/carapace`, `…/carapace/state`, and `…/<uid>` are Lstat-checked to be real directories (Lstat rejects symlinks), and the `<uid>` directory must be owned by the current user. This closes the lexical-check hole: a symlinked ancestor (e.g. `/tmp/planted → /victim/data`, dressed up as `planted/carapace/state/<uid>`) cannot redirect pruning into foreign data.
4. **Threshold** — pruning only runs when the uid directory holds more than 16 sibling entries, so healthy systems never pay for it.
5. **Numeric names** — only directories whose name consists of digits are candidates; the directory itself (`<pid>` from the environment) is skipped.
6. **Ownership** — candidate directories must be owned by the current user (`ownedByCurrentUser`).
7. **Staleness** — the newest file (or the directory itself when empty) must be older than 15 minutes.
8. **Content pattern** (`matchesStateFiles`) — every entry must be a regular file within the 1 MiB cap (symlinks and subdirectories disqualify the directory). Directories written by the snippets never contain anything else, so anything else marks the directory as not ours.
9. **No final-symlink traversal** — `os.RemoveAll` unlinks rather than follows a symlink, and symlinked entries are rejected in step 8.

### Shell side — writes (snippet fragments)

`state.Setup(shell, items...)` splices the dialect-specific setup around the producer statements of the requested state items (which run *only* when the checks pass); `state.Snippet(shell, content)` is the underlying free-form variant. All dialects start from the baked base, resolve only `<uid>` and `<pid>` at runtime, `mkdir` the per-pid directory, and verify the leaf before use:

| Dialect | state path construction | leaf checks | failure behavior |
|---------|------------------------|-------------|------------------|
| bash, bash-ble, oil, zsh | `"<base>/carapace/state/$(id -u)/$$"` | `[ ! -L ]`, `[ -O ]` | `CARAPACE_SHELL_STATE` unset, path variable cleared, content skipped |
| fish | `"<base>/carapace/state/"(id -u)"/"$fish_pid` | `not test -L`, `test -O` | unset, path variable cleared, content skipped |
| nushell | `path join` from the baked base, `$nu.pid` | `path type == "dir"` (reports `symlink` for links) | `$carapace_state` = `""`, content skipped |
| elvish | `path:join` from the baked base, `$pid` | `path:is-dir` + `os:stat … [sys][uid]` | `$carapace-state` = `""`, content skipped |
| xonsh | `os.path.join` from the baked base, `os.getpid()` | `os.path.islink` + `st_uid` | `carapace_state` = `''`, env var empty, content skipped |

Notes:

- **Only the leaf is checked at runtime.** The validated base cannot be planted below by other local users (no group/other write access), so scope and ancestor checks are gone; a leaf check guards against a pre-planted leaf within the user's own scope.
- **The fish fragment must use `set --export`, not `set --local --export`.** Inside an `if` block (where the fragment runs), `--local` confines the variable to the block scope and the export never reaches child processes. Plain `--export` is visible to children and does not leak after the enclosing function returns. Sourcing the fragment (`source`) also breaks `--local` semantics — the fragment is meant to be inlined into a function.
- **The xonsh fragment imports `os` itself**; it cannot rely on the consumer's context.
- **Failure clears the path variable, not just the environment variable.** A command-line assignment like `CARAPACE_SHELL_STATE="${state_dir}"` applies to the child regardless of an enclosing `unset`, so consumers that pass the path explicitly (as the zsh snippets do) must read a *variable* that the fragment cleared on failure — unsetting only `CARAPACE_SHELL_STATE` is dead code in that pattern.
- The zsh snippets (`internal/shell/zsh/snippet.go`) embed the shared POSIX fragment from `state.Setup("zsh", state.NamedDirectories)` (with the `hash -d` producer) instead of maintaining their own copy, so guard changes cannot drift between them.
- **The export exists for pipe-based consumers.** Consumers that invoke carapace directly pass `CARAPACE_SHELL_STATE` as a command-line assignment; consumers that invoke it through a pipe (`… | xargs carapace …`) can only rely on environment inheritance, which is why the POSIX and fish fragments export the variable. The core zsh snippets pass explicitly and `unset CARAPACE_SHELL_STATE` after the invocation, so the session environment stays clean between completions.
- Nushell's `mkdir` has no mode flag, so the fragment `chmod 700`s the state directory after creating it.
- The elvish fragment requires the consumer to `use path` and `use os` (elvish only allows `use` at the top level of a module, so the fragment cannot emit them).

### Residual risks (accepted)

- **Same-user races on the leaf.** Other local users cannot plant anything below a validated base; the leaf check and the subsequent write race only with the user's own processes (concurrent completions of the same user), which is not a security boundary.
- **PID reuse.** A recycled PID within the TTL window may collide with a dead shell's directory; the new shell rewrites the files anyway, so the impact is limited to briefly inheriting old content. There is also a small race where a pruning process decides staleness just before a recycling shell recreates the directory; the shell simply recreates it on the next completion.
- **Intermediate directory modes.** `mkdir -m 700 -p` applies the mode only to the leaf; the `carapace`, `carapace/state`, and `<uid>` intermediates inherit the umask (typically 0755), so other local users can list open shells' PIDs when the base itself is world-listable. State file content stays protected by the 700 leaf.
- **Async pruning is best-effort.** `Prune` runs in a fire-and-forget goroutine (`complete.go`) and a very fast completion process may exit before it finishes; the next completion retries. This keeps the completion latency unaffected.
- **Fixated base can go stale.** The baked base is regenerated only when the snippet is regenerated; if the runtime location changes afterwards (e.g. dotfiles synced to a machine with a different uid), `mkdir` fails or the read side refuses and state silently degrades until the snippet is regenerated. Passing only a PID (recomputing the path on the Go side) was considered and rejected: the shell still needs the path to write files, and a `_carapace state` subcommand to centralize writes would double the per-completion process spawns.

## Prune Behavior

- Triggered at the start of every completion (`complete.go`), asynchronous relative to the completion itself.
- Only acts above the 16-sibling threshold within the same uid scope.
- A dead shell's directory is removed once its newest state file is older than 15 minutes (`stateTTL`).
- A shell that loses its directory recreates it on the next completion; tmpfs is reclaimed at logout regardless.

## References

- `skills/carapace-dev/references/shell-zsh.md` — zsh snippet walkthrough and `hashdirs` consumption (`namedDirectory.go`).
- `internal/env/env.go` — `CARAPACE_SHELL_STATE` constant.

## Related Skills

- **carapace-dev** (`skills/carapace-dev/SKILL.md`) — Action API, traverse engine, storage.
- **zsh** (`skills/zsh/SKILL.md`) — zsh named directories and `hash -d` semantics.
