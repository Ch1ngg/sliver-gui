'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const GenerateUI = require('../dist/generate.js');

function deferred() {
  let resolve, reject;
  const promise = new Promise((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}

class FakeElement {
  constructor(id = '', name = '') {
    this.id = id;
    this.name = name;
    this.value = '';
    this.checked = false;
    this.disabled = false;
    this.hidden = false;
    this.textContent = '';
    this.dataset = {};
    this.attributes = {};
    this.listeners = {};
    this.options = [];
    this.isConnected = true;
    this.type = name && ['debug', 'evasion', 'obfuscateSymbols', 'netGo', 'runAtLoad', 'limitDomainJoined'].includes(name) || name.startsWith('shellcode.') && ['shellcode.compress', 'shellcode.runInThread', 'shellcode.unicode'].includes(name) ? 'checkbox' : 'text';
  }
  addEventListener(type, listener) { this.listeners[type] = listener; }
  setAttribute(name, value) { this.attributes[name] = String(value); }
  getAttribute(name) { return this.attributes[name]; }
  closest() { return { classList: { add() {} } }; }
  set innerHTML(value) {
    this._innerHTML = value;
    this.options = [...String(value).matchAll(/<option value="([^"]*)"[^>]*>([^<]*)<\/option>/g)]
      .map(match => ({ value: match[1], textContent: match[2] }));
  }
  get innerHTML() { return this._innerHTML || ''; }
  querySelector(selector) {
    if (selector === 'button') return (this.button ||= new FakeElement());
    if (selector === '[data-gen-open-builds]' && String(this._innerHTML || '').includes('data-gen-open-builds')) return (this.stagingButton ||= new FakeElement());
    return null;
  }
}

class FakeForm extends FakeElement {
  constructor(ids, elements, errors) {
    super('gen-form');
    this.ids = ids;
    this.elements = elements;
    this.errors = errors;
  }
  querySelectorAll(selector) {
    if (selector === '[data-gen-error]') return this.errors;
    if (selector === 'input,select,textarea,button') {
      return [...new Set([...Object.values(this.elements), ...['gen-reset', 'gen-save', 'gen-submit', 'gen-listener'].map(id => this.ids[id]).filter(Boolean)])];
    }
    return [];
  }
  querySelector(selector) { return selector.startsWith('#') ? this.ids[selector.slice(1)] : null; }
}

function createHarness() {
  const observers = new Set();
  const hidden = new Set();
  const overlay = {
    classList: {
      contains: name => hidden.has(name),
      add(name) { hidden.add(name); notify(); },
      remove(name) { hidden.delete(name); },
    },
  };
  let current = null;
  function notify() { for (const observer of [...observers]) observer.callback(); }
  class FakeMutationObserver {
    constructor(callback) { this.callback = callback; }
    observe() { observers.add(this); }
    disconnect() { observers.delete(this); }
  }
  function install(content) {
    if (current) current.form.isConnected = false;
    const ids = {};
    for (const match of content.matchAll(/id="([^"]+)"/g)) ids[match[1]] = new FakeElement(match[1]);
    const elements = {};
    for (const match of content.matchAll(/name="([^"]+)"/g)) {
      const name = match[1];
      const element = ids[`gen-${name}`] || new FakeElement(`gen-${name}`, name);
      element.name = name;
      element.type = name && ['debug', 'evasion', 'obfuscateSymbols', 'netGo', 'runAtLoad', 'limitDomainJoined'].includes(name) || name.startsWith('shellcode.') && ['shellcode.compress', 'shellcode.runInThread', 'shellcode.unicode'].includes(name) ? 'checkbox' : 'text';
      elements[name] = element;
      ids[element.id] = element;
    }
    const errors = [...content.matchAll(/data-gen-error="([^"]+)"/g)].map(match => {
      const element = ids[`gen-${match[1]}-error`] || new FakeElement();
      element.dataset.genError = match[1];
      return element;
    });
    const form = new FakeForm(ids, elements, errors);
    ids['gen-form'] = form;
    current = { form, ids, elements };
    hidden.delete('hidden');
    notify();
    return current;
  }
  const document = {
    getElementById(id) {
      if (id === 'modal-overlay') return overlay;
      if (!current) return null;
      if (id === 'gen-form') return current.form;
      return current.ids[id] || null;
    },
  };
  return {
    document,
    MutationObserver: FakeMutationObserver,
    openViewPanel(_id, _title, content) { return install(content); },
    hide() { hidden.add('hidden'); notify(); },
    switchPanel() { if (current) current.form.isConnected = false; notify(); current = null; },
    current: () => current,
  };
}

function installHarness(t, app) {
  const harness = createHarness();
  const keys = ['document', 'MutationObserver', 'openViewPanel', 'App', 'toast', 'refreshProfilesList', 'uiConfirm', 'buildRegen', 'openBuildsPanel'];
  const previous = Object.fromEntries(keys.map(key => [key, global[key]]));
  Object.assign(global, {
    document: harness.document,
    MutationObserver: harness.MutationObserver,
    openViewPanel: harness.openViewPanel,
    App: () => app,
    toast: () => {},
    refreshProfilesList: () => {},
    uiConfirm: async () => true,
    buildRegen: () => {},
    openBuildsPanel: () => {},
  });
  t.after(() => { for (const key of keys) { if (previous[key] === undefined) delete global[key]; else global[key] = previous[key]; } });
  return harness;
}

const info = { targets: [{ goos: 'windows', goarch: 'amd64', format: 'executable' }] };

test('late compiler and listener results cannot cross close or reopen boundaries', async t => {
  const compilerA = deferred(), listenersA = deferred(), compilerB = deferred(), listenersB = deferred();
  const calls = [];
  const app = {
    GetCompilerInfo: () => calls.length === 0 ? (calls.push('a'), compilerA.promise) : (calls.push('b'), compilerB.promise),
    ListenerC2Options: () => calls.filter(call => call.startsWith('listener')).length === 0 ? (calls.push('listener-a'), listenersA.promise) : (calls.push('listener-b'), listenersB.promise),
  };
  const harness = installHarness(t, app);
  const openA = GenerateUI.open();
  const openB = GenerateUI.open();
  compilerA.resolve({ targets: [{ goos: 'plan9', goarch: 'mips', format: 'executable' }] });
  listenersA.resolve(['mtls://old.example:8888']);
  await openA;
  await Promise.resolve();
  assert.equal(harness.current().ids['gen-target-count'].textContent, '0 compiler targets');
  assert.doesNotMatch(harness.current().ids['gen-listener'].innerHTML, /old\.example/);
  compilerB.resolve(info);
  listenersB.resolve(['mtls://new.example:8888']);
  await openB;
  await Promise.resolve();
  assert.equal(harness.current().ids['gen-target-count'].textContent, '1 compiler targets');
  assert.match(harness.current().ids['gen-listener'].innerHTML, /new\.example/);
  assert.doesNotMatch(harness.current().ids['gen-listener'].innerHTML, /old\.example/);

  const closedCompiler = deferred(), closedListeners = deferred();
  app.GetCompilerInfo = () => closedCompiler.promise;
  app.ListenerC2Options = () => closedListeners.promise;
  const closedOpen = GenerateUI.open();
  harness.hide();
  closedCompiler.reject(new Error('closed'));
  closedListeners.reject(new Error('closed'));
  await closedOpen;
  await Promise.resolve();
});

test('late save completion has no DOM or toast side effects after panel switch', async t => {
  const save = deferred();
  const events = [];
  const app = {
    GetCompilerInfo: async () => info,
    ListenerC2Options: async () => [],
    ListImplantProfiles: async () => [],
    SaveImplantProfile: () => save.promise,
  };
  const harness = installHarness(t, app);
  global.toast = (...args) => events.push(['toast', ...args]);
  global.buildRegen = (...args) => events.push(['download', ...args]);
  await GenerateUI.open();
  const current = harness.current();
  current.elements.profileName.value = 'async-profile';
  const saving = current.ids['gen-save'].listeners.click();
  await Promise.resolve();
  await Promise.resolve();
  assert.equal(current.ids['gen-listener'].disabled, true);
  const c2Before = current.elements.c2Url.value;
  current.ids['gen-listener'].value = 'mtls://busy-change.example:8888';
  current.form.listeners.change({ target: current.ids['gen-listener'] });
  assert.equal(current.elements.c2Url.value, c2Before);
  assert.equal(current.ids['gen-listener'].value, '');
  harness.switchPanel();
  save.reject(new Error('late save failure'));
  await saving;
  assert.deepEqual(events, []);

  const other = deferred();
  app.GetCompilerInfo = async () => info;
  app.ListenerC2Options = async () => [];
  app.ListImplantProfiles = async () => [];
  app.SaveImplantProfile = () => other.promise;
  await GenerateUI.open();
  const reopened = harness.current();
  reopened.elements.profileName.value = 'new-profile';
  const pending = reopened.ids['gen-save'].listeners.click();
  await Promise.resolve();
  await Promise.resolve();
  harness.switchPanel();
  other.resolve(null);
  await pending;
  assert.deepEqual(events, []);
});

test('late generate completion has no DOM or download side effects after close', async t => {
  const generate = deferred();
  const events = [];
  const app = {
    GetCompilerInfo: async () => info,
    ListenerC2Options: async () => [],
    GenerateImplant: () => generate.promise,
  };
  const harness = installHarness(t, app);
  global.buildRegen = (...args) => events.push(args);
  await GenerateUI.open();
  const current = harness.current();
  const pending = current.form.listeners.submit({ preventDefault() {} });
  await Promise.resolve();
  harness.hide();
  generate.resolve({ name: 'stale-build' });
  await pending;
  assert.deepEqual(events, []);
  assert.equal(current.ids['gen-result'].textContent, '');
});

test('invalid profile names disable save without disabling Generate', async t => {
  const app = { GetCompilerInfo: async () => info, ListenerC2Options: async () => [] };
  const harness = installHarness(t, app);
  await GenerateUI.open();
  const current = harness.current();
  current.elements.profileName.value = '../invalid name';
  current.elements.profileName.listeners.input();
  assert.equal(current.ids['gen-save'].disabled, true);
  assert.equal(current.ids['gen-submit'].disabled, false);
  assert.match(current.ids['gen-profileName-error'].textContent, /Profile name must be alphanumeric/);
  current.elements.profileName.value = 'valid-profile';
  current.elements.profileName.listeners.input();
  assert.equal(current.ids['gen-save'].disabled, false);
  assert.equal(current.ids['gen-profileName-error'].textContent, '');
});

test('save retry clears stale errors at start and after success', async t => {
  let attempts = 0;
  const events = [];
  const app = {
    GetCompilerInfo: async () => info,
    ListenerC2Options: async () => [],
    ListImplantProfiles: async () => [],
    SaveImplantProfile: async () => { attempts++; if (attempts === 1) throw new Error('first failure'); return null; },
  };
  const harness = installHarness(t, app);
  global.toast = (...args) => events.push(args);
  await GenerateUI.open();
  const current = harness.current();
  current.elements.profileName.value = 'retry-profile';
  await current.ids['gen-save'].listeners.click();
  assert.match(current.ids['gen-action-error'].textContent, /first failure/);
  await current.ids['gen-save'].listeners.click();
  assert.equal(current.ids['gen-action-error'].textContent, '');
  assert.equal(attempts, 2);
  assert.equal(events.length, 1);
  assert.match(events[0][1], /Profile saved: retry-profile/);
});

test('successful HTTP C2 generation offers Builds staging handoff while mTLS does not', async t => {
  const opened = [];
  const app = {
    GetCompilerInfo: async () => info,
    ListenerC2Options: async () => [],
    GenerateImplant: async () => ({ name: 'http-build' }),
  };
  const harness = installHarness(t, app);
  global.openBuildsPanel = () => opened.push(true);
  await GenerateUI.open();
  let current = harness.current();
  current.elements.c2Url.value = 'https://c2.example:8443';
  current.form.listeners.input({ target: current.elements.c2Url });
  await current.form.listeners.submit({ preventDefault() {} });
  assert.match(current.ids['gen-result'].innerHTML, /HTTP C2 build created\. Open Builds/);
  assert.match(current.ids['gen-result'].innerHTML, /not C2 endpoints/);
  current.ids['gen-result'].stagingButton.listeners.click();
  assert.equal(opened.length, 1);

  await GenerateUI.open();
  current = harness.current();
  await current.form.listeners.submit({ preventDefault() {} });
  assert.doesNotMatch(current.ids['gen-result'].innerHTML, /HTTP C2 build created/);
  assert.equal(current.ids['gen-result'].stagingButton, undefined);
});

test('HTTP C2 profile selector loads profiles, defaults and submits the chosen profile', async t => {
  const saved = [];
  const app = {
    GetCompilerInfo: async () => info,
    ListenerC2Options: async () => [],
    ListHTTPC2Profiles: async () => [{ name: 'web' }, { name: 'default' }],
    ListImplantProfiles: async () => [],
    SaveImplantProfile: async request => { saved.push(request); },
  };
  const harness = installHarness(t, app);
  await GenerateUI.open();
  let current = harness.current();
  assert.equal(current.elements.httpC2Profile.value, 'default');
  assert.deepEqual(current.elements.httpC2Profile.options.map(option => option.value), ['default', 'web']);
  current.elements.profileName.value = 'profile-with-c2';
  current.elements.httpC2Profile.value = 'web';
  current.form.listeners.input({ target: current.elements.httpC2Profile });
  await current.ids['gen-save'].listeners.click();
  assert.equal(saved.length, 1);
  assert.equal(saved[0].httpC2Profile, 'web');

  app.ListHTTPC2Profiles = async () => [{ name: 'web' }];
  await GenerateUI.open();
  current = harness.current();
  assert.equal(current.elements.httpC2Profile.value, 'web');
});

test('late HTTP C2 profile results cannot modify a closed Generate panel', async t => {
  const profiles = deferred();
  const app = {
    GetCompilerInfo: async () => info,
    ListenerC2Options: async () => [],
    ListHTTPC2Profiles: () => profiles.promise,
  };
  const harness = installHarness(t, app);
  const opened = GenerateUI.open();
  const closedPanel = harness.current();
  harness.switchPanel();
  profiles.resolve([{ name: 'late-profile' }]);
  await opened;
  await Promise.resolve();
  assert.equal(closedPanel.elements.httpC2Profile.value, '');
});
