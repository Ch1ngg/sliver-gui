'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const mainSource = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');

class FakeElement {
  constructor(document, id = '') {
    this.ownerDocument = document;
    this.id = id;
    this.children = [];
    this.dataset = {};
    this.style = {};
    this.value = '';
    this.disabled = false;
    this.scrollTop = 0;
    this.scrollHeight = 0;
    this.listeners = {};
    this.parentNode = null;
    this.className = '';
    this._innerHTML = '';
    this._textContent = '';
    const classes = new Set();
    this.classList = {
      add: (...names) => names.forEach(name => classes.add(name)),
      remove: (...names) => names.forEach(name => classes.delete(name)),
      contains: name => classes.has(name),
      toggle: (name, force) => {
        if (force === undefined ? !classes.has(name) : force) classes.add(name);
        else classes.delete(name);
      },
    };
  }
  addEventListener(type, listener) { this.listeners[type] = listener; }
  appendChild(child) {
    child.parentNode = this;
    this.children.push(child);
    return child;
  }
  append(...children) { children.forEach(child => this.appendChild(child)); }
  remove() {
    if (!this.parentNode) return;
    this.parentNode.children = this.parentNode.children.filter(child => child !== this);
    this.parentNode = null;
  }
  focus() {}
  click() { if (this.listeners.click) this.listeners.click({ target: this }); }
  querySelector() { return null; }
  querySelectorAll() { return []; }
  set innerHTML(value) {
    this._innerHTML = String(value);
    this.children = [];
    for (const match of this._innerHTML.matchAll(/id="([^"]+)"/g)) {
      this.ownerDocument.register(new FakeElement(this.ownerDocument, match[1]));
    }
  }
  get innerHTML() { return this._innerHTML; }
  set textContent(value) { this._textContent = String(value); }
  get textContent() {
    return this._textContent + this.children.map(child => child.textContent).join('');
  }
}

class FakeDocument {
  constructor() {
    this.elements = new Map();
    this.listeners = {};
    this.body = this.register(new FakeElement(this, 'body'));
  }
  register(element) {
    if (element.id) this.elements.set(element.id, element);
    return element;
  }
  getElementById(id) {
    if (!this.elements.has(id)) this.register(new FakeElement(this, id));
    return this.elements.get(id);
  }
  createElement(tagName) {
    const element = new FakeElement(this);
    element.tagName = tagName.toUpperCase();
    return element;
  }
  createTextNode(text) {
    const node = new FakeElement(this);
    node.textContent = text;
    return node;
  }
  querySelector() { return null; }
  querySelectorAll() { return []; }
  addEventListener(type, listener) { this.listeners[type] = listener; }
}

function createBrowserComponent(encoding = 'utf-8') {
  const document = new FakeDocument();
  document.getElementById('graph-view').classList.add('hidden');
  const listeners = new Map();
  let nextTunnel = 40;
  const sent = [];
  const app = {
    ListSavedConfigs: async () => [],
    AppVersion: async () => null,
    ListSessions: async () => [],
    ListBeacons: async () => [],
    GetPivotGraph: async () => [],
    StartInteractiveShell: async () => String(++nextTunnel),
    InteractiveShellEncoding: async () => encoding,
    SendShellData: async (tunnelID, data) => { sent.push({ tunnelID, data }); },
    StopInteractiveShell: async () => {},
  };
  const runtime = {
    EventsOn(name, listener) { listeners.set(name, listener); },
    EventsOff(name) { listeners.delete(name); },
    emit(name, ...args) {
      const listener = listeners.get(name);
      if (listener) listener(...args);
    },
    has(name) { return listeners.has(name); },
  };
  const window = { go: { main: { App: app } }, runtime };
  const context = vm.createContext({
    window,
    document,
    console,
    Uint8Array,
    TextDecoder,
    TextEncoder,
    atob,
    btoa,
    unescape,
    encodeURIComponent,
    decodeURIComponent,
    Buffer,
    localStorage: { getItem: () => null, setItem: () => {} },
    setTimeout: () => 1,
    clearTimeout: () => {},
    setInterval: () => 1,
    clearInterval: () => {},
    CSS: { escape: value => String(value) },
  });
  vm.runInContext(mainSource, context, { filename: 'frontend/dist/main.js' });
  return {
    context,
    document,
    runtime,
    sent,
    run: expression => vm.runInContext(expression, context),
    openShell: async () => {
      await vm.runInContext('openInteractiveShell("agent-1", { hostname: "target", os: "windows" })', context);
      return String(nextTunnel);
    },
    shellOutput: tunnelID => document.getElementById(`sh-out-${tunnelID}`).textContent,
  };
}

function b64(bytes) { return Buffer.from(bytes).toString('base64'); }

test('interactive shell decodes a GB18030 character split across Base64 chunks', async () => {
  const browser = createBrowserComponent('gb18030');
  const tunnelID = await browser.openShell();
  const event = `sliver:shell:${tunnelID}`;

  browser.runtime.emit(event, b64([0xd6]));
  assert.equal(browser.shellOutput(tunnelID), '');
  browser.runtime.emit(event, b64([0xd0, 0xce, 0xc4]));
  assert.equal(browser.shellOutput(tunnelID), '中文');
  assert.equal(browser.run('shellDecoders.size'), 1);
});

test('interactive shell decodes split UTF-8 and keeps operator input UTF-8', async () => {
  const browser = createBrowserComponent('utf-8');
  const tunnelID = await browser.openShell();
  const event = `sliver:shell:${tunnelID}`;

  browser.runtime.emit(event, b64([0xe7]));
  assert.equal(browser.shellOutput(tunnelID), '');
  browser.runtime.emit(event, b64([0x95, 0x8c]));
  assert.equal(browser.shellOutput(tunnelID), '界');

  const input = browser.document.getElementById(`sh-in-${tunnelID}`);
  input.value = '目录';
  await input.listeners.keydown({ key: 'Enter' });
  assert.deepEqual(browser.sent, [{ tunnelID, data: Buffer.from('目录\n', 'utf8').toString('base64') }]);
});

test('shell close flushes pending bytes and removes decoder and event state', async () => {
  const browser = createBrowserComponent('utf-8');
  const tunnelID = await browser.openShell();
  const outputEvent = `sliver:shell:${tunnelID}`;
  const closeEvent = `sliver:shell-closed:${tunnelID}`;

  browser.runtime.emit(outputEvent, b64([0xe7]));
  assert.equal(browser.shellOutput(tunnelID), '');
  browser.runtime.emit(closeEvent);
  assert.equal(browser.shellOutput(tunnelID), '\ufffd\n[*] shell closed\n');
  assert.equal(browser.run('shellDecoders.size'), 0);
  assert.equal(browser.runtime.has(outputEvent), false);
  assert.equal(browser.runtime.has(closeEvent), false);

  browser.runtime.emit(outputEvent, b64([0x95, 0x8c]));
  assert.equal(browser.shellOutput(tunnelID), '\ufffd\n[*] shell closed\n');
});

test('Beacon toast and Event Log never display raw binary event data', () => {
  const browser = createBrowserComponent();
  browser.run('wireEventStream()');
  const binary = '\x08\x01\x12\x05host\ufffd';

  browser.runtime.emit('sliver:event', { type: 'beacon-registered', data: binary });
  assert.equal(browser.run('eventLog[0].detail'), '[binary event data]');
  assert.equal(browser.document.getElementById('toasts').children.at(-1).textContent, 'Beacon registered');

  browser.runtime.emit('sliver:event', {
    type: 'beacon-registered',
    data: binary,
    session: { hostname: '主机', os: 'windows', username: '用户' },
  });
  assert.equal(browser.run('eventLog[0].detail'), '主机 (windows) 用户');
  assert.equal(browser.document.getElementById('toasts').children.at(-1).textContent, 'Beacon registered: 主机');

  browser.runtime.emit('sliver:event', { type: 'job', data: '完成 ✓\nnext line' });
  assert.equal(browser.run('eventLog[0].detail'), '完成 ✓\nnext line');
});
