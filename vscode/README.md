# FlagCheck for VS Code

Install the [FlagCheck CLI](https://github.com/outofswap/flagcheck/releases) on the extension host's PATH and restart VS Code. In a trusted workspace select a single literal command, or place the cursor on its line. Press Ctrl+Alt+F (Cmd+Alt+F on macOS) or run **FlagCheck: Check Command**.

Try `git commit --amned`. Use the Quick Fix menu to apply the suggested spelling. Diagnostics clear on edit. The extension checks text only when invoked and sends it to the CLI over stdin.

Only run in environments with a trusted PATH and trusted CLI plugins. Help can omit valid options. The extension does not evaluate shell scripts or guarantee that commands are safe.
