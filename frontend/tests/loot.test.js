'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const lootSource = source.slice(source.indexOf('function formatLootPreview'), source.indexOf('// ── Creds panel'));

function harness(api = {}) {
  const events = [];
  const preview = { hidden: false, textContent: '' };
  let refreshes = 0;
  const context = vm.createContext({
    App: () => api,
    document: { getElementById: id => id === 'loot-preview' ? preview : null },
    fmtSize: size => `${size}B`,
    uiPrompt: async () => null,
    uiConfirm: async () => true,
    toast: (type, message) => events.push([type, message]),
    refreshLootList: async () => { refreshes++; },
    languageSynced: async () => {},
  });
  vm.runInContext(lootSource, context);
  context.refreshLootList = async () => { refreshes++; };
  return { context, preview, events, refreshes: () => refreshes, api };
}

test('loot preview formats text, truncation and binary notices', () => {
  const h = harness();
  const text = h.context.formatLootPreview({ fileName: 'notes.txt', name: 'notes', type: 'TEXT', size: 11, text: 'hello\nworld' });
  assert.match(text, /notes\.txt — TEXT — 11B/);
  assert.match(text, /hello\nworld$/);
  const truncated = h.context.formatLootPreview({ name: 'big', type: 'TEXT', size: 2097160, text: 'abc', truncated: true });
  assert.match(truncated, /preview truncated to 2 MiB/);
  const binary = h.context.formatLootPreview({ name: 'blob', type: 'BINARY', size: 3, binary: true });
  assert.match(binary, /3 bytes of binary data/);
});

test('loot fetch writes the preview and rename validates names', async () => {
  const calls = [];
  const h = harness({
    FetchLoot: async id => { calls.push(['fetch', id]); return { fileName: 'x.txt', name: 'x', type: 'TEXT', size: 2, text: 'ok' }; },
    RenameLoot: async (id, name) => { calls.push(['rename', id, name]); },
  });
  await h.context.lootFetch('loot-1');
  assert.equal(h.preview.hidden, false);
  assert.match(h.preview.textContent, /x\.txt — TEXT — 2B/);

  h.context.uiPrompt = async () => '';
  await h.context.lootRename('loot-1', 'old');
  assert.equal(calls.length, 1);
  assert.equal(h.events.at(-1)[0], 'err');
  assert.match(h.events.at(-1)[1], /cannot be empty/);

  h.context.uiPrompt = async () => ' renamed ';
  await h.context.lootRename('loot-1', 'old');
  assert.deepEqual(calls.at(-1), ['rename', 'loot-1', 'renamed']);
  assert.equal(h.preview.hidden, true);
  assert.equal(h.refreshes(), 1);
});

test('loot delete requires confirmation and refreshes after success', async () => {
  const calls = [];
  const h = harness({ DeleteLoot: async id => calls.push(['delete', id]) });
  h.context.uiConfirm = async () => false;
  await h.context.lootDelete('loot-1', 'notes');
  assert.equal(calls.length, 0);
  h.context.uiConfirm = async () => true;
  await h.context.lootDelete('loot-1', 'notes');
  assert.deepEqual(calls, [['delete', 'loot-1']]);
  assert.equal(h.preview.hidden, true);
  assert.equal(h.refreshes(), 1);
});
