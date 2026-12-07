using namespace System.Management.Automation
using namespace System.Management.Automation.Language

$_example__multi_completer = {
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

    $env:CARAPACE_COMPLINE = $compline
    $completions = @(
      example-multi ($commandAst.GetCommandName() -replace ('\.exe$', '')) _carapace powershell | ConvertFrom-Json | ForEach-Object { [CompletionResult]::new($_.CompletionText, $_.ListItemText.replace('`e[', "`e["), [CompletionResultType]::ParameterValue, $_.ToolTip.replace('`e[', "`e[")) }
    )

    Remove-Item Env:CARAPACE_COMPLINE -ErrorAction SilentlyContinue

    if ($completions.count -eq 0) {
      return "" # prevent default file completion
    }

    $completions
}

Register-ArgumentCompleter -Native -ScriptBlock $_example__multi_completer -CommandName example-multi # example-multi.exe
Register-ArgumentCompleter -Native -ScriptBlock $_example__multi_completer -CommandName identify # identify.exe
Register-ArgumentCompleter -Native -ScriptBlock $_example__multi_completer -CommandName convert # convert.exe

