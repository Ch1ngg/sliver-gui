'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const mainSource = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const featureSource = mainSource.slice(
  mainSource.indexOf('async function handleServiceCommand'),
  mainSource.indexOf('function fmtSize', mainSource.indexOf('async function handleServiceCommand'))
);

function harness(app, confirm = async () => true) {
  const output = [];
  const context = vm.createContext({
    App: () => app,
    appendOut: (id, text, cls, raw = false) => output.push({ id, text, cls, raw }),
    uiConfirm: confirm,
  });
  vm.runInContext(featureSource, context);
  return { context, output };
}

test('services lists services with management usage', async () => {
  const h = harness({
    ListServices: async id => [{ status: 'RUNNING', name: 'Spooler', displayName: 'Print Spooler' }],
  });
  await vm.runInContext("handleServiceCommand('s1', [])", h.context);
  assert.match(h.output.at(-1).text, /Spooler/);
  assert.match(h.output.at(-1).text, /Use: services detail\|start\|stop\|remove <name>/);
});

test('services detail/start/stop use the existing service APIs', async () => {
  const calls = [];
  const h = harness({
    ServiceDetail: async (...args) => {
      calls.push(['detail', ...args]);
      return { name: 'Svc', displayName: 'Service', status: 'RUNNING', startupType: 'AUTO_START', account: 'LocalSystem', binPath: 'C:\\svc.exe', description: 'test' };
    },
    StartServiceByName: async (...args) => calls.push(['start', ...args]),
    StopService: async (...args) => calls.push(['stop', ...args]),
  });
  await vm.runInContext("handleServiceCommand('s1', ['detail', 'Svc'])", h.context);
  assert.match(h.output.at(-1).text, /Name:        Svc/);
  await vm.runInContext("handleServiceCommand('s1', ['start', 'Svc'])", h.context);
  await vm.runInContext("handleServiceCommand('s1', ['stop', 'Svc'])", h.context);
  assert.deepEqual(calls, [
    ['detail', 's1', '', 'Svc'],
    ['start', 's1', '', 'Svc'],
    ['stop', 's1', '', 'Svc'],
  ]);
  assert.match(h.output.at(-1).text, /stop requested/);
});

test('services remove requires confirmation and honors cancellation', async () => {
  const calls = [];
  let confirmed = false;
  const h = harness({
    RemoveService: async (...args) => calls.push(args),
  }, async () => confirmed);
  await vm.runInContext("handleServiceCommand('s1', ['remove', 'Svc'])", h.context);
  assert.equal(calls.length, 0);
  confirmed = true;
  await vm.runInContext("handleServiceCommand('s1', ['remove', 'Svc'])", h.context);
  assert.deepEqual(calls, [['s1', '', 'Svc']]);
  assert.match(h.output.at(-1).text, /removed/);
});

test('services missing names return usage without API calls', async () => {
  const h = harness({});
  for (const sub of ['detail', 'start', 'stop', 'remove']) {
    await vm.runInContext(`handleServiceCommand('s1', ['${sub}'])`, h.context);
    assert.match(h.output.at(-1).text, new RegExp(`usage: services ${sub} <name>`));
  }
});

test('execute children formats tracked commands and their output', async () => {
  const calls = [];
  const h = harness({
    ExecuteChildren: async (...args) => {
      calls.push(args);
      return [
        { pid: 11, path: '/bin/echo', args: ['hello'], state: 'exited', exitCode: 0, started: '2026-12-02 10:00:00', stdout: 'hello\nworld\n', stderr: '', error: '' },
        { pid: 12, path: 'cmd.exe', args: ['/c', 'ping 127.0.0.1'], state: 'running', exitCode: 0, started: '2026-12-02 10:01:00', stdout: '', stderr: 'pending\n', error: '' },
      ];
    },
  });
  await vm.runInContext("showExecuteChildren('s1', 'session')", h.context);
  assert.deepEqual(calls, [['s1', false]]);
  assert.match(h.output[0].text, /querying tracked/);
  const result = h.output.at(-1);
  assert.equal(result.raw, true);
  assert.match(result.text, /11\s+exited\s+0\s+2026-12-02 10:00:00\s+\/bin\/echo hello/);
  assert.match(result.text, /12\s+running\s+-\s+2026-12-02 10:01:00\s+cmd\.exe \/c ping 127\.0\.0\.1/);
  assert.match(result.text, /stdout:\n    hello\n    world/);
  assert.match(result.text, /stderr:\n    pending/);
});

test('execute children supports beacons and reports empty or backend errors', async () => {
  const calls = [];
  let response = [];
  const h = harness({
    ExecuteChildren: async (...args) => {
      calls.push(args);
      if (response instanceof Error) throw response;
      return response;
    },
  });
  await vm.runInContext("showExecuteChildren('b1', 'beacon')", h.context);
  assert.deepEqual(calls, [['b1', true]]);
  assert.match(h.output.at(-1).text, /no tracked background execute children/);

  response = new Error('beacon timed out');
  await vm.runInContext("showExecuteChildren('b1', 'beacon')", h.context);
  assert.match(h.output.at(-1).text, /beacon timed out/);
});
