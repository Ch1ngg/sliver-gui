'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const selectSource = source.slice(source.indexOf('const LAST_CFG_KEY'), source.indexOf('// renderSavedConfigs'));
const disconnectSource = source.slice(source.indexOf("document.getElementById('disconnect-btn').addEventListener"), source.indexOf('// ── Event Stream'));

function element() {
  const classes = new Set();
  return {
    value: '', textContent: '', innerHTML: '', disabled: false, listeners: {},
    addEventListener(type, listener) { this.listeners[type] = listener; },
    classList: { add: name => classes.add(name), remove: name => classes.delete(name), contains: name => classes.has(name) },
  };
}

function harness(lastConfigPath, manualPath) {
  const elements = new Map();
  const document = { getElementById: id => { if (!elements.has(id)) elements.set(id, element()); return elements.get(id); } };
  document.getElementById('manual-cfg-path').value = manualPath;
  const context = vm.createContext({
    document, window: {}, shellDecoders: new Map(), openTabs: {}, notesMap: {}, integrityMap: {}, jumpParentMap: {}, graphDrag: {},
    allSessions: [], allBeacons: [], pivotTree: [], activeInteractId: null,
    selectedConfigPath: lastConfigPath, lastConfigPath, pollTimer: null,
    App: () => ({ Disconnect: async () => {} }),
    flushShellDecoder: () => {}, cancelReconnect: () => {}, clearInterval: () => {},
  });
  vm.runInContext(selectSource, context);
  vm.runInContext(disconnectSource, context);
  return { context, elements };
}

test('manual disconnect restores the last configuration and enables reconnect', async () => {
  const { context, elements } = harness('/tmp/gui.cfg', '/tmp/gui.cfg');
  await elements.get('disconnect-btn').listeners.click();
  assert.equal(vm.runInContext('selectedConfigPath', context), '/tmp/gui.cfg');
  assert.equal(elements.get('connect-btn').disabled, false);
  assert.equal(elements.get('connect-btn').textContent, 'Connect');
  assert.equal(elements.get('config-path').textContent, '/tmp/gui.cfg');
  assert.equal(elements.get('saved-config-select').value, '/tmp/gui.cfg');
});

test('manual disconnect falls back to the path still present in the manual input', async () => {
  const { context, elements } = harness('', '/tmp/manual.cfg');
  await elements.get('disconnect-btn').listeners.click();
  assert.equal(vm.runInContext('selectedConfigPath', context), '/tmp/manual.cfg');
  assert.equal(elements.get('connect-btn').disabled, false);
});
