'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const mainSource = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const taskSource = mainSource.slice(mainSource.indexOf('function resolveBeaconTask'), mainSource.indexOf('function fmtSize'));

function harness(tasks, api = {}) {
  const output = [];
  const calls = [];
  const app = {
    GetBeaconTasks: async beaconID => { calls.push(['list', beaconID]); return tasks; },
    GetBeaconTaskResult: async taskID => {
      calls.push(['fetch', taskID]);
      return { id: taskID, state: 'completed', description: 'whoami', createdAt: '12:00:00', completedAt: '12:00:05', response: 'full output line 1\nfull output line 2' };
    },
    CancelBeaconTask: async taskID => { calls.push(['cancel', taskID]); },
    ...api,
  };
  const context = vm.createContext({
    App: () => app,
    appendOut: (id, text, cls, raw = false) => output.push({ id, text, cls, raw }),
  });
  vm.runInContext(taskSource, context);
  return { context, output, calls, app };
}

test('tasks lists the queue and points to fetch/cancel commands', async () => {
  const h = harness([
    { id: 'abcd1234-0000', state: 'pending', description: 'whoami', createdAt: '12:00:00', completedAt: '' },
    { id: 'efgh5678-0000', state: 'completed', description: 'ls', createdAt: '11:00:00', completedAt: '11:00:02', response: 'partial secret output' },
  ]);
  await vm.runInContext("handleBeaconTasks('beacon-1', [])", h.context);
  assert.equal(h.output.length, 1);
  assert.match(h.output[0].text, /abcd1234/);
  assert.match(h.output[0].text, /pending/);
  assert.match(h.output[0].text, /Use: tasks fetch <id> \| tasks cancel <id>/);
  assert.doesNotMatch(h.output[0].text, /partial secret output/, 'list output must not masquerade as the full task result');
});

test('tasks fetch resolves a unique prefix and prints the full result', async () => {
  const h = harness([{ id: 'abcd1234-0000', state: 'completed', description: 'whoami' }]);
  await vm.runInContext("handleBeaconTasks('beacon-1', ['fetch', 'abcd'])", h.context);
  assert.deepEqual(h.calls, [['list', 'beacon-1'], ['fetch', 'abcd1234-0000']]);
  const text = h.output.map(entry => entry.text).join('\n');
  assert.match(text, /Task: abcd1234-0000/);
  assert.match(text, /State: completed/);
  assert.match(text, /full output line 1\nfull output line 2/);
  assert.equal(h.output.at(-1).raw, true, 'task output must bypass translation');
});

test('tasks fetch rejects ambiguous, missing and malformed references', async () => {
  const h = harness([
    { id: 'abcd1111', state: 'pending' },
    { id: 'abcd2222', state: 'pending' },
  ]);
  await vm.runInContext("handleBeaconTasks('b', ['fetch', 'abcd'])", h.context);
  assert.match(h.output.at(-1).text, /ambiguous/);
  await vm.runInContext("handleBeaconTasks('b', ['fetch', 'ffff'])", h.context);
  assert.match(h.output.at(-1).text, /no beacon task matches ffff/);
  await vm.runInContext("handleBeaconTasks('b', ['fetch'])", h.context);
  assert.match(h.output.at(-1).text, /task id is required/);
  assert.equal(h.calls.filter(call => call[0] === 'fetch').length, 0);
});

test('tasks cancel only cancels pending tasks', async () => {
  const h = harness([
    { id: 'pending-task-0000', state: 'pending' },
    { id: 'sent-task-0000', state: 'sent' },
  ]);
  await vm.runInContext("handleBeaconTasks('b', ['cancel', 'pending'])", h.context);
  assert.deepEqual(h.calls, [['list', 'b'], ['cancel', 'pending-task-0000']]);
  assert.ok(h.output.at(-1).text.includes('[+] task pending- canceled'));

  await vm.runInContext("handleBeaconTasks('b', ['cancel', 'sent'])", h.context);
  assert.match(h.output.at(-1).text, /is sent; only queued tasks can be canceled/);
  assert.equal(h.calls.filter(call => call[0] === 'cancel').length, 1);
});

test('tasks cancel surfaces backend failures and unknown subcommands', async () => {
  const h = harness([{ id: 'pending-task-0000', state: 'pending' }], {
    CancelBeaconTask: async () => { throw new Error('server refused'); },
  });
  await vm.runInContext("handleBeaconTasks('b', ['cancel', 'pending'])", h.context);
  assert.match(h.output.at(-1).text, /server refused/);
  await vm.runInContext("handleBeaconTasks('b', ['unknown'])", h.context);
  assert.match(h.output.at(-1).text, /usage: tasks \| tasks fetch <id> \| tasks cancel <id>/);
});
