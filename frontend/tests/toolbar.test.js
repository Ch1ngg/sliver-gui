'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const toolbarSource = source.slice(source.indexOf('const TOOLBAR_MORE_VIEWS'), source.indexOf('// ── View panels'));

class ClassList {
  constructor() { this.values = new Set(); }
  contains(name) { return this.values.has(name); }
  add(...names) { names.forEach(name => this.values.add(name)); }
  remove(...names) { names.forEach(name => this.values.delete(name)); }
  toggle(name, force) { if (force === undefined ? !this.values.has(name) : force) this.values.add(name); else this.values.delete(name); }
}
class Node {
  constructor(view) {
    this.dataset = view ? { view } : {};
    this.classList = new ClassList();
    this.style = {};
    this.listeners = {};
    this.attributes = {};
  }
  addEventListener(type, listener) { this.listeners[type] = listener; }
  setAttribute(name, value) { this.attributes[name] = value; }
  getBoundingClientRect() { return { left: 520, bottom: 44 }; }
}
function createToolbar() {
  const views = ['sessions', 'beacons', 'listeners', 'websites', 'generate', 'builds', 'profiles', 'events', 'loot', 'creds', 'hosts', 'operators', 'scripts', 'extensions', 'iocs', 'report', 'c2profiles'].map(view => new Node(view));
  const moreBtn = new Node();
  moreBtn.classList.add('hidden');
  const menu = new Node();
  menu.classList.add('hidden');
  const documentListeners = {};
  const document = {
    getElementById: id => id === 'toolbar-more-btn' ? moreBtn : id === 'toolbar-more-menu' ? menu : null,
    querySelectorAll: selector => selector === '.tb-btn[data-view]' ? views : [],
    addEventListener: (type, listener) => { documentListeners[type] = listener; },
  };
  const calls = [];
  const context = vm.createContext({
    document, window: { innerWidth: 1280 },
    hideModal: () => calls.push(['hideModal']),
    setAgentFilter: filter => calls.push(['filter', filter]),
    openProfilesPanel: () => calls.push(['profiles']),
    openListenersPanel: () => {}, openWebsitesPanel: () => {}, openGeneratePanel: () => {}, openBuildsPanel: () => {},
    openEventsPanel: () => {}, openLootPanel: () => {}, openCredsPanel: () => {}, openHostsPanel: () => {}, openOperatorsPanel: () => {},
    openScriptsPanel: () => {}, openExtensionsPanel: () => {}, openIOCPanel: () => {}, exportReport: () => {}, openC2ProfileEditor: () => {},
  });
  vm.runInContext(toolbarSource, context);
  return { context, calls, views, moreBtn, menu, documentListeners };
}
function click(node) {
  node.listeners.click({ stopPropagation() {}, target: node });
}

test('toolbar keeps common views visible and expands the rest from More', () => {
  const toolbar = createToolbar();
  assert.equal(toolbar.menu.classList.contains('hidden'), true);
  click(toolbar.moreBtn);
  assert.equal(toolbar.menu.classList.contains('hidden'), false);
  assert.equal(toolbar.moreBtn.attributes['aria-expanded'], 'true');
  assert.equal(toolbar.menu.style.left, '520px');
  assert.equal(toolbar.menu.style.top, '48px');

  click(toolbar.views.find(view => view.dataset.view === 'profiles'));
  assert.deepEqual(toolbar.calls.at(-1), ['profiles']);
  assert.equal(toolbar.menu.classList.contains('hidden'), true);
  assert.equal(toolbar.moreBtn.classList.contains('active'), true, 'More stays active for a hidden view');
  assert.equal(toolbar.views.find(view => view.dataset.view === 'profiles').classList.contains('active'), true);

  click(toolbar.views.find(view => view.dataset.view === 'sessions'));
  assert.deepEqual(toolbar.calls.slice(-2), [['hideModal'], ['filter', 'session']]);
  assert.equal(toolbar.moreBtn.classList.contains('active'), false);

  click(toolbar.views.find(view => view.dataset.view === 'extensions'));
  assert.equal(toolbar.moreBtn.classList.contains('active'), false, 'Extensions lives in the primary toolbar');
});

test('clicking outside or pressing Escape closes the More menu', () => {
  const toolbar = createToolbar();
  click(toolbar.moreBtn);
  toolbar.documentListeners.click({ target: { closest: () => null } });
  assert.equal(toolbar.menu.classList.contains('hidden'), true);
  click(toolbar.moreBtn);
  toolbar.documentListeners.keydown({ key: 'Escape' });
  assert.equal(toolbar.menu.classList.contains('hidden'), true);
});
