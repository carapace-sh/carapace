# Carapace Library: PowerShell Shell Integration Deep Dive

Reference for [carapace](https://github.com/carapace-sh/carapace)'s PowerShell completion integration — how the snippet works, how completion output is formatted, and how carapace handles PowerShell-specific edge cases including the AST-based compline construction, CompletionResult construction, quoting-state-aware value wrapping, SGR color rendering, and nospace handling. For cross-shell comparisons, see the **references/shell.md**.

## Source Files

| File | Purpose |
|------|---------|
| `internal/shell/powershell/snippet.go` | PowerShell completion script generation (`Register-ArgumentCompleter -Native`) |
| `internal/shell/powershell/action.go` | Value formatting, JSON `completionResult` serialization, SGR styling, nospace |
| `internal/shell/shell.go` | Shared dispatch — message integration, nospace propagation, filtering |
| `complete.go` | Entry point — `compline.Patch()` replaces args with words re-lexed from `CARAPACE_COMPLINE` |
| `pkg/ps/ps.go` | Shell detection — maps `powershell`/`pwsh` process names to `"powershell"` |

## PowerShell Completion System Background

### The `Register-ArgumentCompleter` Mechanism

PowerShell registers completion functions via `Register-ArgumentCompleter`. When the user presses Tab (or Ctrl+Space for menu completion), PowerShell:

1. Parses the command line into an **Abstract Syntax Tree (AST)**
2. Determines the command being completed
3. Looks up the registered argument completer for that command
4. Invokes the completer's script block with context parameters
5. Reads the returned `CompletionResult` objects for display and insertion

### Two Modes of `Register-ArgumentCompleter`

**PowerShell command mode** (`-ParameterName`): For PowerShell cmdlets/functions where parameter names are known. The script block receives 5 parameters:

```powershell
param($commandName, $parameterName, $wordToComplete, $commandAst, $fakeBoundParameters)
```

**Native command mode** (`-Native`): For external executables where PowerShell can't infer parameter names. The script block receives 3 parameters:

```powershell
param($wordToComplete, $commandAst, $cursorPosition)
```

Carapace uses the **native command mode** since it provides completions for external CLI tools, not PowerShell cmdlets.

### Script Block Parameters (Native Mode)

| Parameter | Type | Description |
|-----------|------|-------------|
| `$wordToComplete` | `string` | The text the user has typed before pressing Tab |
| `$commandAst` | `CommandAst` | The AST object representing the parsed command line |
| `$cursorPosition` | `int` | The 0-based offset of the cursor in the input string |

### The `CommandAst` Object

`CommandAst` (from `System.Management.Automation.Language`) is the AST node for the current command. Key properties:

| Property | Type | Description |
|----------|------|-------------|
| `CommandElements` | `CommandElementAstCollection` | Ordered collection of command elements (command name + arguments) |
| `Extent` | `IScriptExtent` | The span of text this AST covers in the input |

Each `CommandElementAst` in `CommandElements` has:

| Property | Type | Description |
|----------|------|-------------|
| `Extent.Text` | `string` | The raw text of the element including any quotes |
| `Extent.StartOffset` | `int` | 0-based start position in the input |
| `Extent.EndOffset` | `int` | 0-based end position in the input |

PowerShell's AST tokenizer properly handles quoting — double-quoted strings, single-quoted strings, and subexpressions are all parsed as single command elements. This means `CommandElements` gives carapace properly tokenized arguments, unlike bash where `COMP_WORDBREAKS` causes word-splitting problems.

### The `CompletionResult` Class

`CompletionResult` (from `System.Management.Automation`) represents a single completion candidate:

```csharp
public class CompletionResult {
    public string CompletionText { get; }   // Text inserted into the command line
    public string ListItemText { get; }     // Text displayed in the completion list
    public CompletionResultType ResultType { get; }  // Type of completion
    public string ToolTip { get; }          // Tooltip shown when item is selected
}
```

Constructor:

```powershell
[CompletionResult]::new($completionText, $listItemText, $resultType, $toolTip)
```

| Parameter | Description |
|-----------|-------------|
| `CompletionText` | The text actually inserted into the command line when selected |
| `ListItemText` | The text displayed in the tab-completion list (Ctrl+Space). Can differ from `CompletionText` — enables showing human-readable text while inserting machine-readable values |
| `ResultType` | The `CompletionResultType` enum value. Carapace always uses `[CompletionResultType]::ParameterValue` |
| `ToolTip` | The tooltip text shown when the item is selected in the completion list. Also used for description display when `CARAPACE_TOOLTIP` is enabled |

### PSReadLine and Completion Display

PSReadLine is PowerShell's line-editing module that provides the completion UI:

- **Tab** cycles through completions inline
- **Ctrl+Space** shows a menu list of all completions with descriptions
- The menu list uses `ListItemText` for display
- Tooltips (from `ToolTip` field) appear when a completion is selected in the menu
- PSReadLine handles common-prefix auto-insertion when multiple candidates share a prefix

### The `` `e `` Escape Character

PowerShell 6+ supports `` `e `` (backtick-e) as the **Escape character** (ASCII 27 / `\x1b`). This is used to embed ANSI/VT100 escape sequences (SGR codes) in PowerShell strings:

```powershell
"`e[31mRed text`e[0m"   # SGR code for red foreground, then reset
```

`` `e[ `` is the CSI (Control Sequence Introducer) — equivalent to `\x1b[` or `ESC[` in other contexts. This is critical for carapace's color rendering in `ListItemText` and `ToolTip` fields.

## The PowerShell Snippet

Generated by `powershell.Snippet(cmd)` in `internal/shell/powershell/snippet.go`:

```powershell
using namespace System.Management.Automation
using namespace System.Management.Automation.Language
Function _example_completer {
    [System.Diagnostics.CodeAnalysis.SuppressMessageAttribute("PSAvoidUsingInvokeExpression", "", Scope="Function", Target="*")]
    param($wordToComplete, $commandAst, $cursorPosition)
    $commandElements = $commandAst.CommandElements

    $compline = ''
    foreach ($_ in $commandElements) {
      if ($_.Extent.StartOffset -gt $cursorPosition) {
          break
      }
      $t = $_.Extent.Text
      if ($_.Extent.EndOffset -gt $cursorPosition) {
          $t = $t.Substring(0, $_.Extent.Text.get_Length() - ($_.Extent.EndOffset - $cursorPosition))
      }
      if ($compline -ne '') {
          $compline += ' '
      }
      $compline += $t
    }
    if ($cursorPosition -gt $commandAst.Extent.EndOffset) {
      $compline += ' ' * ($cursorPosition - $commandAst.Extent.EndOffset)
    }

    $carapaceCompline = $env:CARAPACE_COMPLINE
    $env:CARAPACE_COMPLINE = $compline
    $completions = @(
      example _carapace powershell | ConvertFrom-Json | ForEach-Object { [CompletionResult]::new($_.CompletionText, $_.ListItemText.replace("`e[", "`e["), [CompletionResultType]::ParameterValue, $_.ToolTip.replace("`e[", "`e[")) }
    )

    if ($null -eq $carapaceCompline) {
      Remove-Item Env:CARAPACE_COMPLINE -ErrorAction SilentlyContinue
    } else {
      $env:CARAPACE_COMPLINE = $carapaceCompline
    }

    if ($completions.count -eq 0) {
      return "" # prevent default file completion
    }

    $completions
}
Register-ArgumentCompleter -Native -ScriptBlock (Get-Item "Function:_example_completer").ScriptBlock -CommandName 'example' # ,example.exe
```

### Snippet Walkthrough

**1. Namespace imports**

```powershell
using namespace System.Management.Automation
using namespace System.Management.Automation.Language
```

Enables short-form type references like `[CompletionResult]` and `[CompletionResultType]::ParameterValue` without fully-qualified names.

**2. Suppress `PSAvoidUsingInvokeExpression` warning**

```powershell
[System.Diagnostics.CodeAnalysis.SuppressMessageAttribute("PSAvoidUsingInvokeExpression", "", Scope="Function", Target="*")]
```

PowerShell's PSScriptAnalyzer flags functions that might use `Invoke-Expression`. Carapace's function pipes output from an external command through `ConvertFrom-Json`, which some analyzer configurations misidentify. The suppression attribute silences the warning.

**3. Build the compline with cursor-aware truncation**

```powershell
$commandElements = $commandAst.CommandElements
$compline = ''
foreach ($_ in $commandElements) {
  if ($_.Extent.StartOffset -gt $cursorPosition) {
      break
  }
  $t = $_.Extent.Text
  if ($_.Extent.EndOffset -gt $cursorPosition) {
      $t = $t.Substring(0, $_.Extent.Text.get_Length() - ($_.Extent.EndOffset - $cursorPosition))
  }
  ...
  $compline += $t
}
```

The loop builds the raw command line up to the cursor:

- **Skip future elements**: Elements that start after the cursor position are irrelevant — `break` stops iteration
- **Truncate the current element**: If the element extends past the cursor (the user is mid-word), truncate it to just the portion before the cursor
- **Raw text**: The element texts are joined unstripped — the quote handling happens in the lexer
- **Pad to cursor**: Spaces between the command end and the cursor are appended, so an empty current word survives lexing

**4. Pass the raw command line through `CARAPACE_COMPLINE`**

The compline is set for the invocation (saved and restored around it, since PowerShell has no per-command environment), and the completer binary is invoked without command-line arguments:

```powershell
$carapaceCompline = $env:CARAPACE_COMPLINE
$env:CARAPACE_COMPLINE = $compline
$completions = @(
  example _carapace powershell | ConvertFrom-Json | ForEach-Object {
    [CompletionResult]::new($_.CompletionText, $_.ListItemText.replace("`e[", "`e["), [CompletionResultType]::ParameterValue, $_.ToolTip.replace("`e[", "`e[")) }
)
if ($null -eq $carapaceCompline) {
  Remove-Item Env:CARAPACE_COMPLINE -ErrorAction SilentlyContinue
} else {
  $env:CARAPACE_COMPLINE = $carapaceCompline
}
```

`compline.Patch()` re-lexes the compline with the powershell lexer and replaces the arguments entirely — the lexer handles open and partially quoted current words (`"embeddedP2 with `, `"embeddedP2 w"i`) and decodes quoted argument values that previously leaked into the traversal as raw AST text.

This replaced the previous hybrid where the snippet also passed quote-stripped AST elements as arguments (with single-quote stripping, an empty-token `'""'` workaround, and a backtick-comma replace). The AST is still used for its Extent offsets — cursor-aware truncation is what the lexer can't know — but tokenization itself now comes from carapace-shlex, like every other shell. `carapace-shlex` covers PowerShell's lexical rules (backtick escapes, doubled quotes, line continuations, block comments, `--%` stop-parsing, redirect operators, `$(...)` subexpression delimiters); here-strings remain a lexer gap but are degenerate for completion since the compline is truncated at the cursor.

**7. Construct `CompletionResult` from JSON**

```powershell
... | ConvertFrom-Json | ForEach-Object {
  [CompletionResult]::new(
    $_.CompletionText,
    $_.ListItemText.replace("`e[", "`e["),
    [CompletionResultType]::ParameterValue,
    $_.ToolTip.replace("`e[", "`e[")
  )
}
```

The carapace subprocess outputs a JSON array of `completionResult` objects. The pipeline:

1. `ConvertFrom-Json` parses the JSON into PowerShell `PSCustomObject` array
2. `ForEach-Object` iterates over each result
3. `[CompletionResult]::new(...)` constructs the completion result with 4 arguments

**The `` .replace("`e[", "`e[") `` mystery**: This replace looks like a no-op (replacing a string with itself). But it's actually critical — PowerShell's `ConvertFrom-Json` may mangle or unescape the `` `e `` escape character in JSON strings. The `.replace()` call ensures the `` `e[ `` escape sequences survive the JSON deserialization intact. Without this, SGR color codes in `ListItemText` and `ToolTip` would be broken.

**8. Prevent default file completion on empty results**

```powershell
if ($completions.count -eq 0) {
  return "" # prevent default file completion
}
```

When no completions are found, PowerShell would normally fall back to file/path completion. Returning an empty string prevents this — the user sees no completions rather than irrelevant file suggestions.

**9. Register with `Register-ArgumentCompleter -Native`**

```powershell
Register-ArgumentCompleter -Native -ScriptBlock (Get-Item "Function:_example_completer").ScriptBlock -CommandName 'example','example.exe'
```

- **`-Native`**: Registers for a native (external) command, not a PowerShell cmdlet
- **`-ScriptBlock`**: Uses `(Get-Item "Function:_name").ScriptBlock` to retrieve the function's script block object. This is necessary because `Register-ArgumentCompleter` requires a `[scriptblock]` type, not a function name
- **`-CommandName`**: Registers for both `example` and `example.exe`. On Windows, native commands may be invoked with or without the `.exe` extension. Both must be registered

**Windows-specific**: On Windows, the snippet adds a `# ` comment prefix before `,'example.exe'` to effectively skip the `.exe` registration (since the comma-separated list syntax works differently). On non-Windows, `example.exe` is included as a fallback. The `prefix` variable in Go code controls this:

```go
prefix := " # "
if runtime.GOOS == "windows" {
    prefix = ""
}
```

## No PowerShell-Side Patching

The PowerShell snippet handles most argument pre-processing client-side via the AST. `compline.Patch()` only replaces the current word with the one re-lexed from `CARAPACE_COMPLINE` — the AST-derived elements stay untouched:

| Problem | Bash | PowerShell |
|---------|------|------------|
| Redirect tokens in args | `bash.Patch()` strips `>`, `2>`, etc. | Not needed — PowerShell's AST parser handles redirects |
| Word splitting (`COMP_WORDBREAKS`) | `bash.Patch()` re-lexes `COMP_LINE` to reconstruct split words | Not needed — PowerShell's AST preserves quoted strings intact |
| Cursor position | `COMP_POINT` env var | `$cursorPosition` parameter + `Extent` offsets |
| Open quotes | Snippet retry with `''`, `'"`, `"` | Not needed — PowerShell's AST tokenizer handles quotes natively |
| Single-quote boundary | N/A | Snippet strips leading/trailing `'` from `Extent.Text` |

PowerShell's AST-based parsing gives carapace properly tokenized arguments without the word-splitting issues that plague bash. The `CommandElements` collection provides parsed, dequoted tokens with offset information — eliminating the need for `shlex` re-lexing or redirect filtering.

## Edge Cases and How Carapace Handles Them

### Edge Case 1: Empty `CompletionResult` Fields Cause Errors

**Problem**: PowerShell's `[CompletionResult]::new()` constructor throws an error if any parameter is an empty string. This is a .NET API limitation — the constructor validates that `CompletionText`, `ListItemText`, and `ToolTip` are non-empty.

**Carapace's solution**:
- Skip values with empty `Value` fields entirely (`continue` in the loop)
- Replace empty `ListItemText` and `ToolTip` with a single space via `ensureNotEmpty()`

```go
func ensureNotEmpty(s string) string {
    if s == "" {
        return " "
    }
    return s
}
```

This is unique to PowerShell — no other shell has this constraint.

### Edge Case 2: Special Characters in Completion Values

**Problem**: When a completion value contains characters that are special in PowerShell (spaces, `$`, `{}`, `()`, etc.), inserting the raw value would cause PowerShell to interpret it as syntax rather than a literal string.

**Carapace's solution**: Values are quoted via `carapace-shlex`: the compline passed through `CARAPACE_COMPLINE` is re-lexed by the shared `compline.Complete(shlex.Powershell)` helper (`internal/shell/compline/quote.go`) and `compline.Quote(...)` produces a properly quoted literal for the current quoting state (open single quote, open double quote, or bareword). The token is replaced as a whole, so open or partially typed quotes are simply dropped in favor of a complete string literal.

The shlex quote word rules wrap values containing PowerShell metacharacters (including `,` and `@` since shlex v2.2.2); carapace additionally wraps `*?[]` as a safety net for values shlex leaves bare (verified inert in argument position but conservative). Those values are guaranteed to contain no quote characters at that point, so the fallback wrap needs no escaping. Snippets generated by older carapace versions don't pass `CARAPACE_COMPLINE` (#1340) — for those the bareword rules are applied via `shlex.Quote(value, shlex.Powershell)` inside the helper.

Single quotes in PowerShell treat content literally — no variable expansion, no escape interpretation (except `''` for a literal single quote). This is similar to how bash uses double-quoting and xonsh uses Python string quoting.

**Quote escaping** (in carapace-shlex ≥ v2.2.0): PowerShell treats the typographic quotes ‘ ’ ‚ ‛ as single quotes as well — any of them terminates the string, so the single-quote escaper doubles all five characters (doubling is verified to escape each of them). For insertion into double quotes, the escaper backtick-escapes `` ` ``, `"`, `$` and additionally the typographic double quotes “ ” „ which terminate a double-quoted string. Note the classes are disjoint: a typographic single quote is inert inside double quotes and vice versa.

### Edge Case 3: Nospace is Embedded in CompletionText

**Problem**: PowerShell has no native per-candidate "don't add trailing space" mechanism like zsh's `CodeSuffix` or elvish's `suffix` field. `CompletionResult` doesn't have a nospace property.

**Carapace's solution**: Bake the trailing space directly into `CompletionText`:

- Normal completion: `val.Value = val.Value + " "` — trailing space separates from next argument
- Nospace completion: leave `CompletionText` as-is — cursor stays right after the value

This is simple and effective. PSReadLine respects the full `CompletionText` when inserting, so the embedded space works correctly.

### Edge Case 4: SGR Escape Sequences Through JSON Deserialization

**Problem**: Carapace embeds SGR escape sequences in `ListItemText` and `ToolTip` using PowerShell's `` `e[ `` notation (backtick-e-bracket). But when these strings pass through `ConvertFrom-Json`, the JSON deserializer may mangle or unescape the `` `e `` character.

**Carapace's solution**: The snippet applies `.replace("`e[", "`e[")` after `ConvertFrom-Json`:

```powershell
$_.ListItemText.replace("`e[", "`e[")
$_.ToolTip.replace("`e[", "`e[")
```

While this looks like a no-op (replacing a string with itself), it forces PowerShell to re-evaluate the `` `e[ `` escape sequence after JSON deserialization, ensuring the escape character is properly interpreted as the ESC character (ASCII 27).

### Edge Case 5: Default File Completion Prevention

**Problem**: When no completions are found, PowerShell's default behavior is to fall back to file/path completion. This is often undesirable — if carapace returns no completions for a flag value, the user doesn't want to see random file suggestions.

**Carapace's solution**: Return an empty string when `completions.count` is zero:

```powershell
if ($completions.count -eq 0) {
    return "" # prevent default file completion
}
```

This tells PSReadLine "I handled this completion but found nothing" rather than "I didn't handle this, fall back to defaults."

### Edge Case 6: `.exe` Extension on Windows

**Problem**: On Windows, native commands may be invoked as either `example` or `example.exe`. PowerShell treats these as different command names, so a completer registered for `example` won't activate for `example.exe`.

**Carapace's solution**: The `Register-ArgumentCompleter` call includes both names:

```powershell
Register-ArgumentCompleter -Native -ScriptBlock ... -CommandName 'example','example.exe'
```

On non-Windows platforms, the `.exe` extension is commented out (using `# ` prefix) since it's irrelevant:

```go
prefix := " # "
if runtime.GOOS == "windows" {
    prefix = ""
}
```

### Edge Case 7: Cursor-Aware Token Truncation

**Problem**: When the cursor is in the middle of a token (e.g., `example --fla⇥g`), the full `Extent.Text` would include characters after the cursor. Passing the entire token would cause carapace to filter on the wrong prefix.

**Carapace's solution**: Truncate the current token at the cursor position:

```powershell
if ($_.Extent.EndOffset -gt $cursorPosition) {
    $t = $t.Substring(0, $_.Extent.Text.get_Length() - ($_.Extent.EndOffset - $cursorPosition))
}
```

This calculates the portion of the token before the cursor and passes only that prefix to carapace for completion matching. This is similar to how bash uses `COMP_POINT` and fish uses `commandline -cp` — but PowerShell's AST provides this information directly via `Extent` offsets.

## Related Skills

- **references/shell.md** — cross-shell feature comparison and shared dispatch
- **references/traverse.md** — the completion engine that produces Actions before shell formatting
- **references/style.md** — how styles are resolved before SGR rendering
