const { test } = require('node:test')
const assert = require('node:assert/strict')
const { resolve } = require('node:path')
const { check, span } = require('./client')

test('only offer edits for unambiguous flags', () => {
  assert.deepEqual(span('git commit --amned', '--amned'), [11, 18])
  assert.equal(span('git --x --x', '--x'), null)
  assert.equal(span('git commit -m "--x"', '--x'), null)
})

test('receive diagnostics through stdin without passing input to a shell', async () => {
  const exe = resolve(__dirname, '..', process.platform === 'win32' ? 'flagcheck.exe' : 'flagcheck')
  assert.equal((await check('git commit --amned', exe)).issues[0].suggestion, '--amend')
  assert.equal((await check('git status && exit 1', exe)).status, 'unverified')
  assert.equal((await check('git status --short', exe)).status, 'ok')
})
