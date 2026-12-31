# State Directory Reference

Reference for carapace's shell state directory mechanism — the `CARAPACE_STATE_DIR` environment variable, the per-shell snippet fragments that set it up, the Go-side `Value` reader and `Prune` cleanup, and the security model that protects them. The mechanism is supported on unix and windows (the dialects the shells running there provide: nushell, elvish, xonsh); other platforms degrade to no state. Shell-specific snippet embedding is covered by the per-shell deep dives; this document is the cross-cutting view.

## Source Files

| File | Purpose |
|------|---------|
| `pkg/state/state.go` | `Value` reader, `Prune`/`AwaitPrune` cleanup, guards |
| `pkg/state/item.go` | Standard state item name constants |
| `pkg/state/selected.go` | `Selected` / `SetupSelected` — `CARAPACE_STATE` selection |
| `pkg/actions/shell/` | `ActionAliases`, `ActionBuiltins`, `ActionFunctions`, `ActionJobSpecs`, `ActionVariables` (mirrors carapace-bin's layout), carrying `<shell>://<item>/<value>` uids (`bash://builtin/echo`, …) |
| `pkg/state/base.go` | `Base` / `Uid` — runtime base and uid validation at generation time (platform-neutral) |
| `pkg/state/base_unix.go` | `baseCandidates`, `baseValid` (POSIX permission bits), `uidNumber` (real uid) — unix |
| `pkg/state/base_windows.go` | `baseCandidates`, `baseValid` (DACL check), `uidNumber` (user SID hash) — windows |
| `pkg/state/base_other.go` | platform hooks returning no base/uid — unsupported platforms |
| `pkg/state/snippet.go` | Per-dialect setup fragments (`state.Setup(shell, items...)`, `state.Snippet(shell, content)`, per-dialect escaping) |
| `pkg/state/owned_unix.go` | `ownedByCurrentUser` (unix, real uid check) |
| `pkg/state/owned_windows.go` | `ownedByCurrentUser` (windows, file owner SID vs process token) |
| `pkg/state/owned_other.go` | `ownedByCurrentUser` (always false — unsupported platforms) |
| `internal/shell/zsh/snippet.go` | Inline zsh state setup + `hashdirs` writer |

## Why State Files Exist

Some state cannot be passed through the environment: the zsh `hash -d` table (named directories) can exceed `MAX_ARG_STRLEN` (128 KiB), making `execve` fail with E2BIG and breaking every completion (#1361). Instead the shell writes the table to a state file and passes only the directory path. Companion projects (carapace-bin) use the same layout for builtin state.

## Selection

`CARAPACE_STATE` gates the state mechanism at snippet-generation time: unset or empty selects nothing (no state block is generated at all), `all` selects every item the shell provides, otherwise a comma-separated list of item names; unknown or empty names are logged and drop the state block entirely (generation itself does not fail), and duplicate names are selected once. `state.Selected(shell)` expands the variable and `state.SetupSelected(shell)` returns the fragment, or an empty one when nothing is selected or no base exists. Every shell snippet writes exactly the selected items and passes `CARAPACE_STATE_DIR` to its carapace invocation only when the block is present; the state directory is shared per shell process, so the items are available to every integration running in that session. This replaces the removed always-on `CARAPACE_ZSH_HASH_DIRS` mechanism: the zsh `hashdirs` item (named-directory completion) is now opt-in and requires snippet regeneration.

`all` excludes items whose producers are expensive on a shell (fish aliases, where the `alias` builtin re-renders every function definition; ~50ms per completion with a large session, see BenchmarkFragment); those remain selectable through an explicit list.

## State Items

Standard state items are defined as file name constants in `pkg/state/item.go` (`state.NamedDirectories`, `state.Aliases`, `state.Builtins`, `state.Functions`, `state.Jobs`, `state.Variables`). The per-shell producer statements writing them are held in `pkg/state/snippet.go` (`shellProducers`); `state.Setup(shell, items...)` fails for unsupported (shell, item) combinations, so the catalog is enforceable. Clients select the items they want; custom items go through `state.Snippet(shell, content)`. Producers reference the fragment's path variable and write names-only data.

## Layout

```
<runtime>/carapace/state/<uid>/<pid>
```

- `<runtime>`: validated once at snippet-generation time in Go (`state.Base()`): the first platform candidate (`$XDG_RUNTIME_DIR`, `$TMPDIR` on unix; `$LOCALAPPDATA`, `$TEMP`, `$TMP` on windows) that is an absolute, real (non-symlinked) directory owned by the current user and not writable by other users. The validated base is baked into the generated snippet; when nothing qualifies, no state block is generated at all. Under XDG this is a root-owned, mode-700 directory per user; under Windows the per-user profile directories are only writable by the user, SYSTEM, and administrators.
- `carapace/state`: the shared scope, defined by `state.Scope` (`"carapace/state"`).
- `<uid>`: per-user scope, resolved once at generation time by `state.Uid()` like the base (`CARAPACE_STATE_UID` overrides it for tests): the real uid on unix, a stable numeric hash of the user SID on windows (the layout and pruning checks match digits only, and `os.Getuid()` returns -1 on windows).
- `<pid>`: per-shell directory, created (`mkdir -p`) by every shell instance. The shell rewrites its state files on every completion, so directory/file mtime is a liveness signal.

## Security Model

The runtime base is validated once at snippet-generation time by the same Go primitives the reader and pruner use, so the shell never evaluates the base itself; the state directory still travels through the environment (`CARAPACE_STATE_DIR`) at completion time, so the read side keeps treating it as untrusted. The defense is layered:

### Go side — generation (`Base`, `Uid`)

`state.Base()` and `state.Uid()` run once when a snippet is generated, not on every completion:

- **Candidate list** (`baseCandidates`) — `$XDG_RUNTIME_DIR` first, `$TMPDIR` as fallback on unix; `$LOCALAPPDATA` first, `$TEMP`/`$TMP` as fallback on windows; unsupported platforms provide none, so the feature degrades to no state.
- **Reality** — the base must be an absolute path to a real (Lstat, so non-symlinked) directory.
- **Ownership** — the base must be owned by the current user (`ownedByCurrentUser`, the same primitive the reader and pruner use): a real uid check on unix, a file-owner-SID-vs-process-token check on windows. The windows check also accepts an owner of the administrators group when the process token contains that group, as members of the administrators group create objects owned by the group (the Windows default-owner policy).
- **No write access for other users** — `perm&0o022 == 0` on unix, which the shell could not check portably; on windows the DACL is checked for access-allowed entries granting write rights to a SID other than the current user, SYSTEM, or the administrators (deny entries and CREATOR_OWNER entries are ignored). This is what makes planting below the base impossible for other local users.
- **Shape** — values containing newlines are refused, as they would break every embedded string literal.
- **`CARAPACE_STATE_BASE` / `CARAPACE_STATE_UID`** — test-only overrides so golden fixtures stay byte-stable across machines; the base override must still be absolute and newline-free (anything else disables state entirely), the uid override must be numeric (anything else is ignored), so a crafted override cannot end up in the generated snippets.
- **Escaping** — the dialects escape the base (forward slashes, see `Base()`) via `shlex.Escape` and bake it into the fragments' string literals. The uid is a numeric string (the real uid on unix, a hash of the user SID on windows); baking it keeps it out of the fragments' hot path and avoids uid lookups inside the shell.

### Go side — reads (`Value`)

- Path must be absolute; empty value means "no state".
- **Layout match and scope reality** (`matchesLayout`, `scopeReal`) — the same checks pruning uses, so a planted or symlinked scope cannot redirect reads into attacker-chosen content. This includes the leaf: the per-pid directory itself is Lstat-checked to be a real directory, as `os.OpenRoot` would otherwise resolve a symlinked leaf.
- `os.OpenRoot` confines every read to the given directory.
- Only regular files (symlinks rejected via `f.Stat`); content read is capped at 1 MiB, and when the truncation cuts mid-line the partial final line is dropped, as a partial token is not a valid state value. The consumer additionally caps the value list at 100000 lines (`maxStateLines`); with long lines the byte cap binds first, so the line cap is a backstop rather than the usual limit.

The shell state actions (`pkg/actions/shell`) additionally need to know which shell wrote the files, for their per-shell builtin filters and the `<shell>://` uid scheme. `complete()` sets `CARAPACE_SHELL` from the shell the snippet invoked the command as when no explicit value is present (`env.AssumeShell`), so the snippets pass only `CARAPACE_STATE_DIR` and the calling shell is implied; an explicit `CARAPACE_SHELL` still overrides it. `export` invocations assume nothing themselves: children of a shell invocation (bridges, ActionExecute re-entries) inherit the resolved `CARAPACE_SHELL` through the environment — the calling shell does not change across process boundaries — while standalone sandbox tests start without it. When the calling shell is unknown, the actions degrade to no uid and no per-shell filtering instead of a malformed `://`-uid. One caveat: a completer subcommand literally named after a supported shell (e.g. a `bash` subcommand completed through the zsh snippet) is assumed as that shell for uid tagging and lexer choice, as the entry argument resolution cannot tell them apart.

### Go side — pruning (`Prune`)

`Prune` removes stale sibling directories of dead shells, which is the dangerous operation. It refuses to act unless every check passes:

1. **Absolute path** — relative paths are ignored.
2. **Layout match** (`matchesLayout`) — the path must lexically match `<anything>/carapace/state/<numeric>/<numeric>`.
3. **Scope reality** (`scopeReal`) — the per-pid leaf, `…/carapace`, `…/carapace/state`, and `…/<uid>` are Lstat-checked to be real directories (Lstat rejects symlinks), and the `<uid>` directory must be owned by the current user. This closes the lexical-check hole: a symlinked ancestor (e.g. `/tmp/planted → /victim/data`, dressed up as `planted/carapace/state/<uid>`) cannot redirect pruning into foreign data.
4. **Threshold** — pruning only runs when the uid directory holds more than 16 entries, so healthy systems never pay for it.
5. **Numeric names** — only directories whose name consists of digits are candidates; the directory itself (`<pid>` from the environment) is skipped.
6. **Ownership** — candidate directories must be owned by the current user (`ownedByCurrentUser`).
7. **Staleness** — the newest file (or the directory itself when empty) must be older than 15 minutes.
8. **Content pattern** (`matchesStateFiles`) — every entry must be a regular file (symlinks and subdirectories disqualify the directory). File sizes are ignored, so an oversized capture is still pruned rather than orphaned. Directories written by the snippets never contain anything else, so anything else marks the directory as not ours.
9. **No final-symlink traversal** — `os.RemoveAll` unlinks rather than follows a symlink, and symlinked entries are rejected in step 8.

### Shell side — writes (snippet fragments)

`state.Setup(shell, items...)` splices the dialect-specific setup around the producer statements of the requested state items (which run *only* when the checks pass); `state.Snippet(shell, content)` is the underlying free-form variant. All dialects start from the baked base and uid, resolve only `<pid>` at runtime, `mkdir` the per-pid directory, and verify the leaf before use:

| Dialect | state path construction | content gating | failure behavior |
|---------|------------------------|----------------|-------|
| bash, bash-ble, oil, zsh | `"<base>/carapace/state/<uid>/$$"` | `mkdir -m 700 -p` success | content skipped, read side rejects the path |
| fish | `"<base>/carapace/state/<uid>/"$fish_pid` | `mkdir -m 700 -p` success | content skipped, read side rejects the path |
| nushell | `path join` from the baked base and uid, `$nu.pid` | `mkdir` success (unix: `^chmod 700` success; windows: the chmod line is omitted, see below) | content skipped, read side rejects the path |
| elvish | `path:join` from the baked base and uid, `$pid` | `mkdir -p -m 700` success | content skipped, read side rejects the path |
| xonsh | `os.path.join` from the baked base and uid, `os.getpid()` | `os.makedirs` success | content skipped, read side rejects the path |

Notes:

- **The fragments guard nothing beyond directory creation.** A validated base confines planting below it to same-user processes, which are outside the threat model; whether the passed path is trustworthy is decided once, by the read side.
- **The fish fragment uses `set --local` for its path variable.** The fragment is meant to be inlined into a function; sourcing it (`source`) would break `--local` semantics.
- **The bash-ble wrapper embeds the fragment in both branches.** The generated script keeps the plain completer (used when ble.sh is not attached) and the `BLE_ATTACHED` branch, each with its own guarded fragment and invocation assignment, as only one of them runs per completion.
- **The xonsh fragment imports `os` itself**; it cannot rely on the consumer's context.
- **Failure passes the path unchanged and skips the content.** Content only runs when the directory was created; on failure the consumer still passes the path variable to the child and the read side (`Value`, `Prune`) rejects it, so completion degrades to no state.
- The zsh snippets (`internal/shell/zsh/snippet.go`) embed the fragment from `state.SetupSelected("zsh")` — every selected item, with the `hash -d` producer among them — instead of maintaining their own copy, so guard changes cannot drift between them.
- **The fragments never touch the environment.** Consumers pass `CARAPACE_STATE_DIR` explicitly, reading the dialect's path variable (command-line assignment in the POSIX shells, `with-env` in nushell/elvish, the completer's environment map in xonsh). Pipe-based invocations pass it with `env CARAPACE_STATE_DIR="$_carapace_state" xargs carapace …`; relying on a session-wide export pollutes the interactive shell and is not supported.
- Nushell's `mkdir` has no mode flag, so the fragment `chmod 700`s the state directory after creating it — on unix only: nushell has no `chmod` builtin (only `umask`/`ulimit` are unix-gated), so on windows `^chmod` would resolve to an external PATH lookup that fails (MSYS/Git-Bash aside) and abort the `try` before the producers run; the fragment therefore omits the line on windows (the Go side knows the target OS at generation time) and the leaf relies on the ACLs inherited from the per-user base there. Elvish's `mkdir -p -m 700` is silently mode-less on windows (Go's `os.MkdirAll` ignores the mode), same reliance; elvish's fragment also carries no `2>/dev/null` — windows elvish cannot open `/dev/null` at all, and the redirection failure would abort the `try` before the producers run (the surrounding `try` already swallows mkdir errors on unix, so nothing was silenced).
- The nushell fragment resolves `$nu.pid`, which exists since nushell 0.60 (March 2022); older versions error inside the completer on every completion instead of degrading, so the state block effectively requires nushell 0.60 or newer.
- The elvish fragment requires the consumer to emit `use path`, `use runtime` and `use str` before it at the top level (elvish only allows `use` there, so the fragment cannot emit them) and to embed the fragment itself inside its completion function, like every other dialect, so the capture runs on every completion and the directory keeps its liveness mtime.
- **Elvish captures state through the tab-dance/elvish fork's `runtime:context`** (`pkg/mods/runtime/runtime.go` there): the fragment snapshots it once per completion into `$carapace-ctx` inside its single `try`, and each producer writes its item from the snapshot. Upstream elvish has no `runtime:context`, so the capture throws and the whole block degrades to no state — the mechanism requires the fork.

### Residual risks (accepted)

Note that the scope checks verify only the leaf per-pid directory, the two scope components, and the uid directory themselves (`scopeReal`); a symlink above the `carapace` component (e.g. `/tmp/link → /home/x`, read as `/tmp/link/carapace/state/<uid>/<pid>`) is not detected, which falls under the same-user residual risk below when the symlink target is user-controlled.

- **Same-user tampering is not guarded.** A same-user process could pre-plant a leaf symlink inside the scope before a completion writes; the fragments do not check for it, since a validated base confines this to the user's own privilege and same-user compromise is outside the threat model. The read side does reject a symlinked leaf (`scopeReal`), so such a plant can capture writes but not reads.
- **PID reuse.** A recycled PID within the TTL window may collide with a dead shell's directory; the new shell rewrites the files anyway, so the impact is limited to briefly inheriting old content. There is also a small race where a pruning process decides staleness just before a recycling shell recreates the directory; the shell simply recreates it on the next completion.
- **Intermediate directory modes.** `mkdir -m 700 -p` applies the mode only to the leaf; the `carapace`, `carapace/state`, and `<uid>` intermediates inherit the umask (typically 0755), so other local users can list open shells' PIDs when the base itself is world-listable. State file content stays protected by the 700 leaf. On windows there is no leaf mode: the leaf inherits the ACLs of the base, which for the per-user profile candidates means content is readable but not writable by other users; the DACL check on the base itself (no write for others) is what keeps planting impossible.
- **Windows DACL check is conservative, not exact.** Access-denied entries and ACE evaluation order are ignored, so a directory whose effective write access is denied by a deny ACE placed after an allow ACE is rejected (failing safe); CREATOR_OWNER entries are ignored as they only apply to child creation, which itself requires a write grant on the directory. An unreadable DACL counts as writable-by-others and rejects the base.
- **Prune is spawned in a goroutine and joined with a bounded wait, only on the initial call from a shell.** The `_carapace` command spawns the scan with `go state.Prune()` before the completion and calls `AwaitPrune` with a bounded timeout (`pruneWaitTimeout`, 10ms) *after* the completion output was written, so stale directories are removed deterministically without delaying the user-visible output. Only shell-format invocations (`args[0]` is a shell name) prune; nested re-invocations in export format (used by bridges and for subcommand resolution, several per keystroke) neither spawn a scan nor join one. The signal channel is created eagerly (not per scan), so the wait can never miss a scan whose goroutine has not been scheduled yet; within one process only the first completion gets a deterministic join, later ones stay best-effort. A scan that hits the timeout is abandoned and retried by the next completion. A plain fire-and-forget goroutine was measured to never get scheduled in a ~3ms completion process, which is why the join exists.
- **Fixated base or uid can go stale.** The baked base and uid are regenerated only when the snippet is regenerated; if the runtime location or the uid changes afterwards (e.g. dotfiles synced to a machine with a different uid), `mkdir` fails or the read side refuses and state silently degrades until the snippet is regenerated. Passing only a PID (recomputing the path on the Go side) was considered and rejected: the shell still needs the path to write files, and a `_carapace state` subcommand to centralize writes would double the per-completion process spawns.

## Benchmarks

`go test -bench . ./pkg/state/` measures the state mechanism: `BenchmarkValue` (guarded reads by file size), `BenchmarkGuards` (layout/scope checks), `BenchmarkPruneScan`/`BenchmarkPruneRemove` (sibling scans and removal) and `BenchmarkFragment` (per-completion cost of the shell fragments in a real shell, as the delta between a baseline loop and the state block, against a shell holding a large captured state). The fragment numbers are what decides whether captures may run on every completion; they assume tmpfs-backed runtime directories.

## Prune Behavior

- Spawned on the initial call from a shell (`command.go`): the `_carapace` Run starts the scan in a goroutine before the completion and joins it with a bounded wait (`AwaitPrune`, 10ms) after the completion output was written, so removal is deterministic without delaying the user-visible output. Nested re-invocations in export format (bridges, subcommand resolution — several per keystroke) neither spawn a scan nor join one.
- Within one process only the first completion gets a deterministic join; later ones (bridges, embedded usage) are best-effort, as the signal channel closes once per process.
- Only acts above the 16-sibling threshold within the same uid scope; each candidate's full layout (including the `carapace` and `state` scope names), the match with the invoking user's scope and its ownership are re-verified immediately before the removal.
- A dead shell's directory is removed once its newest state file is older than 15 minutes (`stateTTL`).
- A scan that hits the wait timeout is abandoned and retried by the next completion.
- A shell that loses its directory recreates it on the next completion; tmpfs is reclaimed at logout regardless.

## References

- `skills/carapace-dev/references/shell-zsh.md` — zsh snippet walkthrough and `hashdirs` consumption (`namedDirectory.go`).
- `internal/env/env.go` — `CARAPACE_STATE_DIR` constant.

## Related Skills

- **carapace-dev** (`skills/carapace-dev/SKILL.md`) — Action API, traverse engine, storage.
- **zsh** (`skills/zsh/SKILL.md`) — zsh named directories and `hash -d` semantics.
