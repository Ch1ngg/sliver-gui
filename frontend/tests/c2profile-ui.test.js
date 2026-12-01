'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

class FakeClassList {
  constructor() { this.set = new Set(); }
  add(name) { this.set.add(name); }
  remove(name) { this.set.delete(name); }
  toggle(name, force) { if (force === undefined ? !this.set.has(name) : force) this.set.add(name); else this.set.delete(name); }
}

class FakeElement {
  constructor(id = '') {
    this.id = id;
    this.value = '';
    this.textContent = '';
    this.innerHTML = '';
    this.dataset = {};
    this.listeners = {};
    this.classList = new FakeClassList();
  }
  addEventListener(type, listener) { this.listeners[type] = listener; }
}

class FakeDocument {
  constructor() { this.elements = new Map(); this.items = []; }
  getElementById(id) { return this.elements.get(id) || null; }
  querySelectorAll(selector) { return selector === '.c2p-item' ? this.items : []; }
}

function editorHarness(t, app) {
  const document = new FakeDocument();
  const panels = [];
  const toasts = [];
  const context = vm.createContext({
    document,
    esc: value => String(value == null ? '' : value),
    App: () => app,
    toast: (type, message) => toasts.push({ type, message }),
    uiConfirm: async () => true,
    openViewPanel: (id, title, html) => {
      panels.push({ id, title, html });
      document.elements = new Map();
      for (const match of html.matchAll(/id="([^"]+)"/g)) document.elements.set(match[1], new FakeElement(match[1]));
      document.items = [...html.matchAll(/<div class="c2p-item" data-name="([^"]*)"/g)].map(match => {
        const item = new FakeElement();
        item.dataset.name = match[1];
        return item;
      });
    },
  });
  const source = fs.readFileSync(path.resolve(__dirname, '../dist/main.js'), 'utf8');
  const start = source.indexOf('// ── C2 Profile Editor');
  const end = source.indexOf('// Wire up sound', start);
  if (start < 0 || end < 0) throw new Error('C2 editor source block not found');
  vm.runInContext(`${source.slice(start, end)}\nthis.openC2ProfileEditor = openC2ProfileEditor;`, context);
  t.after(() => {});
  return { context, document, panels, toasts };
}

test('C2 profile editor imports, overwrites and exports profile files', async t => {
  const saved = [];
  const exported = [];
  const profileJSON = JSON.stringify({ name: 'web', implantConfig: {}, serverConfig: {} }, null, 2);
  const app = {
    ListHTTPC2Profiles: async () => [{ name: 'default' }, { name: 'web' }],
    GetHTTPC2Profile: async name => JSON.stringify({ name, implantConfig: {}, serverConfig: {} }, null, 2),
    ChooseLocalFile: async () => '/tmp/web-profile.json',
    ReadHTTPC2ProfileFile: async () => ({ name: 'web', profileJson: JSON.stringify({ name: 'web', implantConfig: { userAgent: 'x' }, serverConfig: {} }) }),
    SaveHTTPC2Profile: async (json, overwrite) => { saved.push({ json, overwrite }); },
    ExportHTTPC2Profile: async json => { exported.push(json); return '/tmp/exported-web.json'; },
  };
  const harness = editorHarness(t, app);
  await harness.context.openC2ProfileEditor('web');
  assert.equal(harness.document.getElementById('c2-json-editor').value, profileJSON);
  assert.ok(harness.document.getElementById('c2-import-btn'));
  assert.ok(harness.document.getElementById('c2-export-btn'));

  await harness.document.getElementById('c2-import-btn').listeners.click();
  assert.equal(saved.length, 1);
  assert.equal(saved[0].overwrite, true);
  assert.match(saved[0].json, /userAgent/);
  assert.equal(harness.toasts.at(-1).message, 'C2 profile replaced: web');

  await harness.document.getElementById('c2-export-btn').listeners.click();
  assert.deepEqual(exported, [profileJSON]);
  assert.match(harness.document.getElementById('c2-editor-status').textContent, /exported-web\.json/);
});

test('C2 profile import cancellation makes no server changes', async t => {
  let saves = 0;
  const app = {
    ListHTTPC2Profiles: async () => [{ name: 'web' }],
    GetHTTPC2Profile: async () => '',
    ChooseLocalFile: async () => '/tmp/web-profile.json',
    ReadHTTPC2ProfileFile: async () => ({ name: 'web', profileJson: '{"name":"web"}' }),
    SaveHTTPC2Profile: async () => { saves++; },
    ExportHTTPC2Profile: async () => '',
  };
  const harness = editorHarness(t, app);
  await harness.context.openC2ProfileEditor();
  harness.context.uiConfirm = async () => false;
  await harness.document.getElementById('c2-import-btn').listeners.click();
  assert.equal(saves, 0);
  assert.equal(harness.document.getElementById('c2-editor-status').textContent, 'Import cancelled');
});

test('C2 profile import cancel from the native picker makes no changes', async t => {
  let reads = 0;
  const app = {
    ListHTTPC2Profiles: async () => [],
    GetHTTPC2Profile: async () => '',
    ChooseLocalFile: async () => '',
    ReadHTTPC2ProfileFile: async () => { reads++; return { name: 'x', profileJson: '{}' }; },
    SaveHTTPC2Profile: async () => {},
    ExportHTTPC2Profile: async () => '',
  };
  const harness = editorHarness(t, app);
  await harness.context.openC2ProfileEditor();
  await harness.document.getElementById('c2-import-btn').listeners.click();
  assert.equal(reads, 0);
  assert.equal(harness.document.getElementById('c2-editor-status').textContent, 'Import cancelled');
});
