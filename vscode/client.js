const { execFile } = require('node:child_process')
const { homedir } = require('node:os')

function check(text, executable = 'flagcheck') {
  return new Promise((resolve, reject) => {
    const child = execFile(executable, ['--json', '-'], {
      cwd: homedir(), windowsHide: true, timeout: 18000
    }, (err, stdout) => {
      if (err && ![1, 2].includes(err.code)) return reject(err)
      try { resolve(JSON.parse(stdout)) } catch (error) { reject(error) }
    })
    child.stdin.on('error', reject)
    child.stdin.end(text)
  })
}

function span(text, flag) {
  const start = text.indexOf(flag)
  if (start < 0 || text.indexOf(flag, start + 1) >= 0) return null
  if (start && !/\s/.test(text[start - 1])) return null
  if (!/^(?:\s|=|$)/.test(text.slice(start + flag.length))) return null
  return [start, start + flag.length]
}

module.exports = { check, span }
