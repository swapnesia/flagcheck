# FlagCheck

[Interactive demo](https://swapnesia.github.io/flagcheck/) · [Downloads](https://github.com/swapnesia/flagcheck/releases) · [Terminal](#terminal-shortcuts) · [VS Code](#vs-code) · [Codex and Claude Code](#codex-and-claude-code)

Check a command from a chat, README or tutorial against the CLI installed on your machine. FlagCheck reads local help and suggests spelling fixes before you press Enter.

```console
$ flagcheck 'docker compose up --biuld -d'
warning: docker compose up (2 checked)
  --biuld: not listed in help; did you mean --build?

$ flagcheck 'docker compose up --build -d'
ok: docker compose up (2 checked)

$ flagcheck 'docker compose up --restart-always'
warning: docker compose up (1 checked)
  --restart-always: not listed in help
```

No containers are started by these checks. FlagCheck runs a fixed help invocation such as `docker compose up --help`. Your flags, positional arguments and values are never forwarded to that invocation.

## Install

On Windows, run `Get-FileHash .\flagcheck_*_windows_amd64.zip -Algorithm SHA256` in the download folder and compare the hash with the matching entry in `SHA256SUMS`.

Download the [latest release](https://github.com/swapnesia/flagcheck/releases/latest), compare its digest with `SHA256SUMS`, extract the archive and put `flagcheck` or `flagcheck.exe` on PATH. The archives and VSIX are unsigned.

With Go 1.25+ and your Go bin directory on PATH:

```sh
go install github.com/swapnesia/flagcheck@latest
flagcheck --version
flagcheck 'git commit --amned'
```

To build a checkout, run `go install .` in the repository root.

## Check a command

```sh
flagcheck 'git push --force-with-leaes'
flagcheck -- curl -fsSL --retry 3 https://example.org
flagcheck --json 'docker compose up --biuld'
printf '%s' 'git status --short' | flagcheck -
flagcheck --list
```

Use single quotes around pasted text. Unquoted input, command substitutions inside double quotes and shell operators outside quotes can run in your shell before FlagCheck starts. For arbitrary pasted text use the editor command or terminal shortcut instead.

| Exit | JSON status | Meaning |
| --- | --- | --- |
| 0 | `ok` | Checked names matched the help text |
| 1 | `warning` | A flag was absent or a required value appeared to be missing |
| 2 | `unverified` | Unsupported syntax, unavailable help or no options to check |

JSON issues include the zero-based argument index, counting the executable as 0. A short cluster such as `-it` counts as one checked argument.

### Other tools and private CLIs

Point FlagCheck at a plain-text snapshot of the exact subcommand's help. This mode launches no subprocess. It also works when inspecting another version of a tool.

```sh
flagcheck --help-file examples/deploy.txt 'internal deploy --regoin eu'
```

The catalog includes Git, Docker Compose, kubectl, gh, curl, npm, Go, Cargo and others. Use `flagcheck --list` to see the exact supported command paths. Platform-specific help, missing plugins and localized output may prevent a match. Windows npm support expects npm alongside node.exe.

## Terminal shortcuts

Load one binding into your current interactive shell. The files ship in the archives and the repository. Press **Ctrl+X, then Ctrl+F** with a command on the prompt. The binding checks the buffer and leaves it for you to edit. It replaces any existing binding for that chord in this session.

| Shell | Load from the project root |
| --- | --- |
| Bash | `source integrations/flagcheck.bash` |
| Zsh | `source integrations/flagcheck.zsh` |
| PowerShell with PSReadLine | `. ./integrations/flagcheck.ps1` |

## VS Code

Install the CLI first, then use **Extensions → Install from VSIX** with the [release extension](https://github.com/swapnesia/flagcheck/releases/latest). In a trusted workspace select a command or put the cursor on its line and press **Ctrl+Alt+F** (**Cmd+Alt+F** on macOS). Open Quick Fix to review a replacement. The extension does not run checks on every edit.

## Codex and Claude Code

Register the local stdio MCP server with your preferred client.

```sh
codex mcp add flagcheck -- flagcheck mcp
claude mcp add --transport stdio flagcheck -- flagcheck mcp
```

After reconnecting, ask the agent to use `check_flags` on `docker compose up --biuld`. The tool gives advice. It does not intercept other tools or enforce a policy. Never include secrets in agent prompts.

## Boundaries

- Only use live probes with trusted executables, PATH, environment and plugins. Installed programs may load configuration or contact external services while printing help. FlagCheck has no telemetry. Use saved help for untrusted tools.
- The parser accepts a single literal command with shell-style quoting. It rejects pipelines, redirects, variable expansion and command substitution. It does not emulate PowerShell or expand aliases. Use `--` for already separated arguments.
- FlagCheck stops at `--` and skips forwarded arguments in common commands such as `docker run`. It infers value-taking flags from help formatting. Inherited, hidden and undocumented options can produce warnings. For example, some versions of `git log -h` omit `--oneline`.
- A matching name says nothing about value validity, incompatible combinations, permissions or the safety of running a command. Review suggestions before applying them.

## Development

```sh
go test ./...
go vet ./...
go build -o flagcheck .
node --test vscode/test.js
```

See [commands.go](commands.go) for the probe catalog and [help.go](help.go) for parsing. When reporting a mismatch, include a sanitized command, the installed tool version and the relevant help lines. [Report a mismatch](https://github.com/swapnesia/flagcheck/issues/new?template=mismatch.md).

[MIT](LICENSE)
