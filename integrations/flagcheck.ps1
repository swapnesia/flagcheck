Set-PSReadLineKeyHandler -Chord 'Ctrl+x,Ctrl+f' -ScriptBlock {
    $line = $null
    $cursor = 0
    [Microsoft.PowerShell.PSConsoleReadLine]::GetBufferState([ref]$line, [ref]$cursor)
    [Console]::WriteLine()
    $line | flagcheck -
    [Microsoft.PowerShell.PSConsoleReadLine]::InvokePrompt()
}
