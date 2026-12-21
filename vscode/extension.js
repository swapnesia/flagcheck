const vscode = require('vscode')
const { check, span } = require('./client')

exports.activate = context => {
  const issues = vscode.languages.createDiagnosticCollection('flagcheck')
  const fixes = new WeakMap()
  const action = vscode.commands.registerCommand('flagcheck.check', async () => {
    const editor = vscode.window.activeTextEditor
    if (!editor || !vscode.workspace.isTrusted) return
    const { document, selection } = editor
    const { uri, version } = document
    const range = selection.isEmpty ? document.lineAt(selection.active.line).range : selection
    const text = document.getText(range)
    if (!text.trim()) return
    issues.delete(uri)
    let report
    try {
      report = await check(text)
    } catch (err) {
      return vscode.window.showErrorMessage('Check the flagcheck executable on PATH. ' + err.message)
    }
    if (document.version !== version || document.isClosed) return
    if (report.error) return vscode.window.showWarningMessage(report.error)
    if (!report.issues) return vscode.window.setStatusBarMessage('FlagCheck: ' + report.checked + ' options matched', 4500)
    const offset = document.offsetAt(range.start)
    issues.set(uri, report.issues.map(item => {
      const pos = span(text, item.flag)
      const target = pos ? new vscode.Range(...pos.map(n => document.positionAt(offset + n))) : range
      const hint = item.suggestion ? '. Did you mean ' + item.suggestion + '?' : ''
      const diagnostic = new vscode.Diagnostic(target, item.flag + ': ' + item.reason + hint, vscode.DiagnosticSeverity.Warning)
      diagnostic.source = 'FlagCheck'
      if (pos && item.suggestion) fixes.set(diagnostic, item.suggestion)
      return diagnostic
    }))
  })
  const provider = vscode.languages.registerCodeActionsProvider('*', {
    provideCodeActions(document, range, context) {
      return context.diagnostics.filter(d => fixes.has(d)).map(d => {
        const replacement = fixes.get(d)
        const fix = new vscode.CodeAction('Replace with ' + replacement, vscode.CodeActionKind.QuickFix)
        fix.edit = new vscode.WorkspaceEdit()
        fix.edit.replace(document.uri, d.range, replacement)
        return fix
      })
    }
  })
  context.subscriptions.push(action, issues, provider,
    vscode.workspace.onDidChangeTextDocument(e => issues.delete(e.document.uri)),
    vscode.workspace.onDidCloseTextDocument(doc => issues.delete(doc.uri)))
}
