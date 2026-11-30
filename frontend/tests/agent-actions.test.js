'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const activateSource = source.slice(source.indexOf('function activateTab(id)'), source.indexOf('function closeTab(id)'));
const cleanupSource = source.slice(source.indexOf('let cleanupDeadRunning = false;'), source.indexOf("document.getElementById('cleanup-dead-btn').addEventListener"));

function element() {
  const classes = new Set();
  return {
    disabled: false,
    classList: {
      add: name => classes.add(name),
      toggle: (name, force) => { if (force) classes.add(name); else classes.delete(name); },
      contains: name => classes.has(name),
    },
  };
}

test('notes button is visible only for an active host interaction', () => {
  const notes = element();
  const document = {
    getElementById: id => id === 'notes-btn' ? notes : id === 'interact-label' ? element() : null,
    querySelectorAll: () => [],
  };
  const context = vm.createContext({ document, openTabs: { host: { obj: { id: 'host' } }, server: { kind: 'dock' } }, activeInteractId: null });
  vm.runInContext(activateSource, context);
  vm.runInContext("activateTab('host')", context);
  assert.equal(notes.classList.contains('hidden'), false);
  vm.runInContext("activateTab('server')", context);
  assert.equal(notes.classList.contains('hidden'), true);
});

test('cleanup removes only dead session and beacon IDs and reports success', async () => {
  const calls = [];
  const messages = [];
  const context = vm.createContext({
    allSessions: [{ id: 'live-s', isDead: false }, { id: 'dead-s', isDead: true }],
    allBeacons: [{ id: 'live-b', isDead: false }, { id: 'dead-b', isDead: true }],
    App: () => ({
      KillSession: async id => { calls.push(['session', id]); },
      KillBeacon: async id => { calls.push(['beacon', id]); },
    }),
    uiConfirm: async () => true,
    toast: (type, message) => messages.push([type, message]),
    refreshAgents: async () => {},
    openTabs: {}, closeTab: () => {},
    document: { getElementById: () => element() },
  });
  vm.runInContext(cleanupSource, context);
  await vm.runInContext('cleanupDeadAgents()', context);
  assert.deepEqual(calls, [['session', 'dead-s'], ['beacon', 'dead-b']]);
  assert.deepEqual(messages, [['ok', 'Removed 2 dead agents']]);
  assert.equal(vm.runInContext('cleanupDeadRunning', context), false);
});

test('cleanup reports partial failures and does not prompt when no agents are dead', async () => {
  const messages = [];
  const context = vm.createContext({
    allSessions: [{ id: 'dead-s', isDead: true }], allBeacons: [],
    App: () => ({ KillSession: async () => { throw new Error('denied'); } }),
    uiConfirm: async () => true,
    toast: (type, message) => messages.push([type, message]),
    refreshAgents: async () => {}, openTabs: {}, closeTab: () => {},
    document: { getElementById: () => element() },
  });
  vm.runInContext(cleanupSource, context);
  await vm.runInContext('cleanupDeadAgents()', context);
  assert.deepEqual(messages, [['error', '0 removed; 1 failed to remove']]);
  context.allSessions = [{ id: 'live-s', isDead: false }];
  await vm.runInContext('cleanupDeadAgents()', context);
  assert.equal(messages.at(-1)[1], 'No dead agents to clean up');
});
