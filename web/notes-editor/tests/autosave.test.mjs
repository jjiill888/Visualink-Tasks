import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
const source = await readFile(new URL('../src/autosave.js', import.meta.url), 'utf8');
const { createAutosave } = await import('data:text/javascript;base64,' + Buffer.from(source).toString('base64'));
function setup() {
  let value = 'first', cleared = 0, conflicts = 0;
  const backups = [], states = [];
  const saver = createAutosave({ saveUrl: '/notes/1', baseUpdatedAt: 'base', delay: 60000,
    payload: () => ({ content_md: value }), backup: p => backups.push(p.content_md),
    clearBackup: () => cleared++, onConflict: () => conflicts++, status: s => states.push(s) });
  return { saver, backups, states, edit: v => { value = v; saver.markDirty(); }, get cleared() { return cleared; }, get conflicts() { return conflicts; } };
}
test('in-flight acknowledgement retains newer edits and their backup', async () => {
  const c = setup(); let resolve;
  globalThis.fetch = () => new Promise(r => { resolve = r; });
  c.edit('first'); const saving = c.saver.saveNow(); c.edit('second');
  resolve({ ok: true, json: async () => ({ updated_at: 'next' }) }); await saving;
  assert.equal(c.cleared, 0); assert.equal(c.saver.hasPending(), true);
  assert.equal(c.backups.at(-1), 'second');
  globalThis.fetch = async () => ({ok:true,json:async()=>({updated_at:'last'})});
  await c.saver.saveNow(); assert.equal(c.cleared, 1); assert.equal(c.saver.hasPending(), false); c.saver.stop();
});
test('conflict stops requests but keeps protecting further input', async () => {
  const c = setup(); let requests = 0;
  globalThis.fetch = async () => { requests++; return {status:409}; };
  c.edit('first'); await c.saver.saveNow(); c.edit('after conflict'); await c.saver.saveNow();
  assert.equal(requests, 1); assert.equal(c.conflicts, 1); assert.equal(c.cleared, 0);
  assert.equal(c.backups.at(-1), 'after conflict'); c.saver.stop();
});
test('network failure preserves draft and explicit retry syncs it', async () => {
  const c = setup(); globalThis.fetch = async () => { throw new Error('offline'); };
  c.edit('offline draft'); await c.saver.saveNow();
  assert.equal(c.states.at(-1), 'error'); assert.equal(c.cleared, 0);
  globalThis.fetch = async () => ({ok:true,json:async()=>({updated_at:'next'})});
  await c.saver.saveNow(); assert.equal(c.states.at(-1), 'saved'); c.saver.stop();
});
