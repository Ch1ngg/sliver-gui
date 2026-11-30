'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const mainSource = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const browserStart = mainSource.indexOf('async function openFileBrowser(sessionID)');
const browserEnd = mainSource.indexOf('// ── Process Browser Panel', browserStart);
const browserSource = mainSource.slice(browserStart, browserEnd);
const closeTabStart = mainSource.indexOf('function closeTab(id)');
const closeTabEnd = mainSource.indexOf('// ── Command execution', closeTabStart);
const closeTabSource = mainSource.slice(closeTabStart, closeTabEnd);
const dialogStart = mainSource.indexOf('function uiDialog(');
const dialogEnd = mainSource.indexOf('function isPrivileged', dialogStart);
const dialogSource = mainSource.slice(dialogStart, dialogEnd);

function decodeEntities(value) {
  return String(value).replace(/&(?:amp|lt|gt|quot|apos|#\d+|#x[\da-f]+);/gi, entity => {
    const named = { '&amp;': '&', '&lt;': '<', '&gt;': '>', '&quot;': '"', '&apos;': "'" };
    if (named[entity.toLowerCase()]) return named[entity.toLowerCase()];
    const hex = entity.startsWith('&#x') || entity.startsWith('&#X');
    return String.fromCodePoint(parseInt(entity.slice(hex ? 3 : 2, -1), hex ? 16 : 10));
  });
}

class MockText {
  constructor(document, value) {
    this.ownerDocument = document;
    this.nodeType = 3;
    this.nodeValue = String(value);
    this.parentNode = null;
  }
  get textContent() { return this.nodeValue; }
  remove() { this.parentNode?.removeChild(this); }
}

class MockElement {
  constructor(document, tagName = 'div') {
    this.ownerDocument = document;
    this.nodeType = 1;
    this.tagName = tagName.toUpperCase();
    this.id = '';
    this.children = [];
    this.parentNode = null;
    this.dataset = {};
    this.style = {};
    this.attributes = new Map();
    this.listeners = new Map();
    this.disabled = false;
    this.value = '';
    this._className = '';
    this._innerHTML = '';
    this.classList = {
      add: (...names) => {
        const classes = new Set(this._className.split(/\s+/).filter(Boolean));
        names.forEach(name => classes.add(name));
        this._className = [...classes].join(' ');
      },
      remove: (...names) => {
        const remove = new Set(names);
        this._className = this._className.split(/\s+/).filter(name => name && !remove.has(name)).join(' ');
      },
      contains: name => this._className.split(/\s+/).includes(name),
    };
  }
  get className() { return this._className; }
  set className(value) { this._className = String(value); }
  setAttribute(name, value = '') {
    const text = String(value);
    this.attributes.set(name, text);
    if (name === 'id') { this.id = text; this.ownerDocument.register(this); }
    if (name === 'class') this.className = text;
    if (name === 'value') this.value = text;
    if (name === 'disabled') this.disabled = true;
    if (name.startsWith('data-')) {
      const key = name.slice(5).replace(/-([a-z])/g, (_, letter) => letter.toUpperCase());
      this.dataset[key] = text;
    }
  }
  getAttribute(name) {
    if (this.attributes.has(name)) return this.attributes.get(name);
    if (name.startsWith('data-')) {
      const key = name.slice(5).replace(/-([a-z])/g, (_, letter) => letter.toUpperCase());
      return Object.prototype.hasOwnProperty.call(this.dataset, key) ? String(this.dataset[key]) : null;
    }
    return null;
  }
  hasAttribute(name) { return this.getAttribute(name) !== null; }
  addEventListener(type, listener) {
    if (!this.listeners.has(type)) this.listeners.set(type, []);
    this.listeners.get(type).push(listener);
  }
  appendChild(child) {
    child.parentNode?.removeChild(child);
    child.parentNode = this;
    this.children.push(child);
    if (child.id) this.ownerDocument.register(child);
    return child;
  }
  removeChild(child) {
    this.children = this.children.filter(item => item !== child);
    child.parentNode = null;
    if (child.nodeType === 1) this.ownerDocument.unregisterTree(child);
    return child;
  }
  remove() { this.parentNode?.removeChild(this); }
  focus() { this.ownerDocument.activeElement = this; }
  select() {}
  contains(node) {
    if (node === this) return true;
    return this.children.some(child => child.nodeType === 1 && child.contains(node));
  }
  closest(selector) {
    let node = this;
    while (node) {
      if (node.nodeType === 1 && node.matches(selector)) return node;
      node = node.parentNode;
    }
    return null;
  }
  matches(selector) {
    if (selector.startsWith('#')) return this.id === selector.slice(1);
    const attribute = /\[([\w-]+)(?:=["']?([^\]"']+)["']?)?\]/.exec(selector);
    if (attribute) {
      const actual = this.getAttribute(attribute[1]);
      if (actual === null || (attribute[2] !== undefined && actual !== attribute[2])) return false;
    }
    const classes = [...selector.matchAll(/\.([\w-]+)/g)].map(match => match[1]);
    if (classes.some(name => !this.classList.contains(name))) return false;
    const tag = /^[a-z][\w-]*/i.exec(selector);
    return !tag || this.tagName === tag[0].toUpperCase();
  }
  querySelectorAll(selector) {
    const found = [];
    const visit = node => {
      for (const child of node.children) {
        if (child.nodeType !== 1) continue;
        if (child.matches(selector)) found.push(child);
        visit(child);
      }
    };
    visit(this);
    return found;
  }
  querySelector(selector) { return this.querySelectorAll(selector)[0] || null; }
  get textContent() { return this.children.map(child => child.textContent).join(''); }
  set textContent(value) {
    this.clearChildren();
    this._innerHTML = '';
    if (value !== '') this.appendChild(new MockText(this.ownerDocument, value));
  }
  clearChildren() {
    [...this.children].forEach(child => this.removeChild(child));
  }
  set innerHTML(value) {
    this.clearChildren();
    this._innerHTML = String(value);
    const stack = [this];
    const tokens = this._innerHTML.match(/<[^>]+>|[^<]+/g) || [];
    for (const token of tokens) {
      if (token.startsWith('</')) { if (stack.length > 1) stack.pop(); continue; }
      if (token.startsWith('<')) {
        const match = /^<([a-z][\w-]*)([\s\S]*?)\/?\s*>$/i.exec(token);
        if (!match) continue;
        const element = new MockElement(this.ownerDocument, match[1]);
        for (const attr of match[2].matchAll(/([:\w-]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+)))?/g)) {
          element.setAttribute(attr[1], decodeEntities(attr[2] ?? attr[3] ?? attr[4] ?? ''));
        }
        stack[stack.length - 1].appendChild(element);
        if (!token.endsWith('/>') && !['input', 'img', 'br', 'hr'].includes(match[1].toLowerCase())) stack.push(element);
      } else if (token) {
        stack[stack.length - 1].appendChild(new MockText(this.ownerDocument, decodeEntities(token)));
      }
    }
  }
  get innerHTML() { return this._innerHTML; }
  async fire(type, properties = {}) {
    if (this.disabled) return;
    const event = {
      target: this,
      key: '',
      clientX: 0,
      clientY: 0,
      defaultPrevented: false,
      preventDefault() { this.defaultPrevented = true; },
      ...properties,
    };
    const pending = (this.listeners.get(type) || []).map(listener => listener(event));
    await Promise.all(pending);
    this.ownerDocument.bubble(type, event);
    return event;
  }
  click() { return this.fire('click'); }
}

class MockDocument {
  constructor() {
    this.elements = new Map();
    this.listeners = new Map();
    this.body = new MockElement(this, 'body');
    this.activeElement = null;
  }
  register(element) { if (element.id) this.elements.set(element.id, element); }
  unregisterTree(element) {
    if (element.id && this.elements.get(element.id) === element) this.elements.delete(element.id);
    element.children.filter(child => child.nodeType === 1).forEach(child => this.unregisterTree(child));
  }
  getElementById(id) { return this.elements.get(id) || null; }
  createElement(tagName) { return new MockElement(this, tagName); }
  createTextNode(value) { return new MockText(this, value); }
  querySelectorAll(selector) { return this.body.querySelectorAll(selector); }
  querySelector(selector) { return this.body.querySelector(selector); }
  addEventListener(type, listener) {
    if (!this.listeners.has(type)) this.listeners.set(type, []);
    this.listeners.get(type).push(listener);
  }
  removeEventListener(type, listener) {
    const listeners = this.listeners.get(type) || [];
    this.listeners.set(type, listeners.filter(item => item !== listener));
  }
  listenerCount(type) { return (this.listeners.get(type) || []).length; }
  bubble(type, event) {
    for (const listener of this.listeners.get(type) || []) listener(event);
  }
}

function deferred() {
  let resolve, reject;
  const promise = new Promise((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}

async function flush() {
  for (let i = 0; i < 6; i++) await new Promise(resolve => setImmediate(resolve));
}

function createBrowser(options = {}) {
  const document = new MockDocument();
  for (const id of ['interact-tabs', 'interact-panels', 'modal-body']) {
    const element = document.createElement('div');
    element.setAttribute('id', id);
    document.body.appendChild(element);
  }
  const calls = { roots: [], list: [], read: [], download: [], move: [], delete: [], clipboard: [], prompts: [], confirms: [], choose: [], upload: [], mkdir: [], writeText: [], textDialogs: [] };
  const toasts = [];
  const openTabs = {};
  const app = {
    FileBrowserRoots: async sessionID => {
      calls.roots.push([sessionID]);
      if (options.rootsImpl) return options.rootsImpl(sessionID);
      return { os: options.os || 'linux', roots: options.roots || [{ name: '/', path: '/' }] };
    },
    FileBrowserList: async (sessionID, remotePath) => {
      calls.list.push([sessionID, remotePath]);
      if (options.listImpl) return options.listImpl(sessionID, remotePath);
      return (options.listings && options.listings[remotePath]) || { path: remotePath, files: [] };
    },
    ReadRemoteFile: async (sessionID, remotePath) => {
      calls.read.push([sessionID, remotePath]);
      return options.readImpl ? options.readImpl(sessionID, remotePath) : 'file contents';
    },
    DownloadFile: async (sessionID, remotePath) => {
      calls.download.push([sessionID, remotePath]);
      return options.downloadResult || { path: '/local/download', bytes: 12 };
    },
    MoveFile: async (sessionID, source, destination) => { calls.move.push([sessionID, source, destination]); },
    FileBrowserDelete: async (sessionID, remotePath) => { calls.delete.push([sessionID, remotePath]); },
    ChooseLocalFile: async title => {
      calls.choose.push([title]);
      return options.chooseImpl ? options.chooseImpl(title) : options.localPath || '';
    },
    UploadFileFrom: async (sessionID, localPath, remotePath) => {
      calls.upload.push([sessionID, localPath, remotePath]);
      if (options.uploadImpl) return options.uploadImpl(sessionID, localPath, remotePath);
      return {};
    },
    MakeDirectory: async (sessionID, remotePath) => {
      calls.mkdir.push([sessionID, remotePath]);
      if (options.mkdirImpl) return options.mkdirImpl(sessionID, remotePath);
    },
    WriteRemoteTextFile: async (sessionID, remotePath, content) => {
      calls.writeText.push([sessionID, remotePath, content]);
      if (options.writeTextImpl) return options.writeTextImpl(sessionID, remotePath, content);
    },
  };
  const context = vm.createContext({
    window: { go: { main: { App: app } }, innerWidth: 480, innerHeight: 700 },
    App: () => app,
    openViewPanel: (_id, _title, html) => { document.getElementById('modal-body').innerHTML = html; },
    document,
    navigator: { clipboard: { writeText: async value => { calls.clipboard.push(value); } } },
    openTabs,
    allSessions: [{ id: 'target', os: options.os || 'linux' }],
    activateTab: () => {},
    flushShellDecoder: () => {},
    activeInteractId: null,
    esc: value => value == null ? '' : String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;'),
    fmtSize: value => `${value} B`,
    toast: (type, message) => { toasts.push({ type, message }); },
    uiDialog: async dialogOptions => {
      calls.textDialogs.push(dialogOptions);
      if (Array.isArray(options.textDialogValues)) return options.textDialogValues.shift();
      return options.textDialogValue === undefined ? { name: 'notes.txt', content: 'text content' } : options.textDialogValue;
    },
    uiPrompt: async (message, defaultValue, promptOptions) => {
      calls.prompts.push({ message, defaultValue, options: promptOptions });
      if (Array.isArray(options.promptValues)) return options.promptValues.shift();
      return options.promptValue === undefined ? 'renamed.txt' : options.promptValue;
    },
    uiConfirm: async (message, confirmOptions) => {
      calls.confirms.push({ message, options: confirmOptions });
      return options.confirmValue === undefined ? true : options.confirmValue;
    },
    console,
    setTimeout,
    clearTimeout,
  });
  vm.runInContext(browserSource, context, { filename: 'frontend/dist/main.js#openFileBrowser' });
  vm.runInContext(closeTabSource, context, { filename: 'frontend/dist/main.js#closeTab' });
  if (options.realUiPrompt) vm.runInContext(dialogSource, context, { filename: 'frontend/dist/main.js#uiDialog' });
  return {
    calls,
    toasts,
    document,
    openTabs,
    async open() {
      await vm.runInContext('openFileBrowser("target")', context);
      await flush();
    },
    async close() {
      await vm.runInContext('closeTab("files-target")', context);
      await flush();
    },
    listenerCount: type => document.listenerCount(type),
    run: expression => vm.runInContext(expression, context),
    dock: () => document.getElementById('fb-dock-files-target'),
    preview: () => document.getElementById('fb-preview-files-target'),
    readArea: () => document.getElementById('file-reader-content'),
    rows: () => document.getElementById('fb-dock-files-target').querySelectorAll('.fb-item'),
    list: () => document.getElementById('fb-list-files-target'),
    row(name) {
      const row = document.getElementById('fb-dock-files-target').querySelectorAll('.fb-item')
        .find(item => item.querySelector('.fb-name')?.textContent === name);
      assert.ok(row, `missing row ${name}; got ${document.getElementById('fb-dock-files-target').textContent}`);
      return row;
    },
    button(id) {
      const button = document.getElementById(`fb-${id}-files-target`);
      assert.ok(button, `missing button ${id}`);
      return button;
    },
    menu: () => document.body.querySelector('.fb-context-menu'),
    menuButton(action) {
      const menu = document.body.querySelector('.fb-context-menu');
      assert.ok(menu, 'context menu is open');
      const button = menu.querySelectorAll('.fb-context-item').find(item => item.dataset.action === action);
      assert.ok(button, `missing context action ${action}`);
      return button;
    },
    flush,
  };
}

const file = (name, size = 12) => ({ name, isDir: false, size, mode: '-rw-r--r--' });
const dir = name => ({ name, isDir: true, size: 0, mode: 'drwxr-xr-x' });

test('Windows drive view, drive-root Up, breadcrumbs and Back/Forward share one history', async () => {
  const listings = {
    '.': { path: '.', files: [file('startup.txt')]},
    'C:\\': { path: 'C:\\', files: [dir('work'), file('root.txt')] },
    'C:\\work': { path: 'C:\\work', files: [file('note.txt')] },
  };
  const browser = createBrowser({
    os: 'windows',
    roots: [{ name: 'C:', path: 'C:\\', label: 'System', fileSystem: 'NTFS', freeSpace: 1024 }, { name: 'D:', path: 'D:\\' }],
    listings,
  });
  await browser.open();
  assert.deepEqual(browser.calls.roots, []);
  assert.deepEqual(browser.calls.list, [['target', '.']]);
  assert.equal(browser.rows().length, 1);
  await browser.button('root').click();
  await flush();
  assert.deepEqual(browser.calls.roots, [['target']]);
  assert.equal(browser.rows().length, 2);
  assert.equal(browser.row('C:\\ — System').querySelector('.fb-mode').textContent, 'NTFS');

  await browser.row('C:\\ — System').fire('dblclick');
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', 'C:\\']);
  await browser.row('work').fire('keydown', { key: 'Enter' });
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', 'C:\\work']);
  assert.deepEqual(browser.dock().querySelectorAll('.fb-crumb[data-crumb]').map(node => node.textContent), ['C:\\', 'work']);

  await browser.button('up').click();
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', 'C:\\']);
  await browser.button('up').click();
  await flush();
  assert.equal(browser.rows().length, 2, 'drive-root Up returns to drives without an Ls RPC');
  assert.equal(browser.calls.list.length, 4);
  await browser.button('back').click();
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', 'C:\\']);
  await browser.button('fwd').click();
  await flush();
  assert.equal(browser.rows().length, 2);
  await browser.button('back').click();
  await flush();
  await browser.dock().querySelector('.fb-crumb[data-crumb]').click();
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', 'C:\\']);
  assert.equal(browser.button('fwd').disabled, true, 'new navigation truncates forward history');
  await browser.button('root').click();
  await flush();
  assert.equal(browser.rows().length, 2);
});

test('Windows opens current directory without Mount and recovers when drive enumeration is unavailable', async () => {
  const browser = createBrowser({
    os: 'windows',
    rootsImpl: async () => ({ os: 'windows', error: 'rpc error: code = FailedPrecondition desc = The device is not ready.' }),
    listings: { '.': { path: '.', files: [file('startup.txt')] } },
  });
  await browser.open();
  assert.deepEqual(browser.calls.roots, [], 'startup does not depend on Mount');
  assert.equal(browser.row('startup.txt').querySelector('.fb-name').textContent, 'startup.txt');
  await browser.button('root').click();
  await flush();
  assert.deepEqual(browser.calls.roots, [['target']]);
  assert.match(browser.dock().textContent, /The device is not ready/);
  await browser.button('current').click();
  await flush();
  assert.equal(browser.row('startup.txt').querySelector('.fb-name').textContent, 'startup.txt');
});

test('Unix opens /, disables Up at root and keeps absolute breadcrumb paths', async () => {
  const browser = createBrowser({ listings: {
    '/': { path: '/', files: [dir('etc'), file('根.txt')] },
    '/etc': { path: '/etc', files: [file('hosts')] },
  } });
  await browser.open();
  assert.deepEqual(browser.calls.list, [['target', '/']]);
  assert.equal(browser.button('up').disabled, true);
  await browser.row('etc').fire('dblclick');
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', '/etc']);
  const crumbs = browser.dock().querySelectorAll('.fb-crumb[data-crumb]');
  assert.deepEqual(crumbs.map(node => node.textContent), ['/', 'etc']);
  await crumbs[0].click();
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', '/']);
  await browser.row('etc').fire('dblclick');
  await flush();
  await browser.button('root').click();
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', '/']);
});

test('quoted, backslashed and Unicode paths reach every file and directory action exactly', async () => {
  const specialFile = '报告 " \' & <雪>.txt';
  const specialDir = '目录 " \' & <雪>';
  const filePath = `C:\\${specialFile}`;
  const dirPath = `C:\\${specialDir}`;
  const browser = createBrowser({
    os: 'windows',
    roots: [{ name: 'C:', path: 'C:\\' }],
    listings: {
      'C:\\': { path: 'C:\\', files: [file(specialFile), dir(specialDir)] },
      [dirPath]: { path: dirPath, files: [] },
    },
    promptValue: '新 "名字".txt',
  });
  await browser.open();
  await browser.button('root').click();
  await flush();
  await browser.rows()[0].fire('dblclick');
  await flush();

  const fileRow = browser.row(specialFile);
  assert.equal(fileRow.querySelector('.fb-name').textContent, specialFile);
  assert.equal(fileRow.getAttribute('data-path'), null, 'raw paths stay in closures, not HTML attributes');
  await fileRow.fire('contextmenu', { clientX: 40, clientY: 50 });
  assert.deepEqual(browser.menu().querySelectorAll('.fb-context-item').map(node => node.textContent),
    ['Open / Read', 'Copy path', 'Download', 'Rename', 'Delete']);
  await browser.menuButton('read').click();
  await flush();
  assert.deepEqual(browser.calls.read.at(-1), ['target', filePath]);
  assert.equal(browser.readArea().textContent, 'file contents');

  for (const action of ['copy', 'download', 'rename', 'delete']) {
    await browser.row(specialFile).fire('contextmenu');
    await browser.menuButton(action).click();
    await flush();
  }
  assert.deepEqual(browser.calls.clipboard, [filePath]);
  assert.deepEqual(browser.calls.download, [['target', filePath]]);
  assert.deepEqual(browser.calls.move, [['target', filePath, 'C:\\新 "名字".txt']]);
  assert.deepEqual(browser.calls.delete, [['target', filePath]]);
  assert.equal(browser.calls.prompts[0].defaultValue, specialFile);
  assert.equal(browser.calls.confirms.length, 1);

  await browser.row(specialDir).fire('contextmenu');
  assert.deepEqual(browser.menu().querySelectorAll('.fb-context-item').map(node => node.textContent),
    ['Open', 'Copy path', 'Upload here', 'New folder', 'New text file']);
  await browser.menuButton('copy').click();
  await flush();
  assert.deepEqual(browser.calls.clipboard.at(-1), dirPath);
  await browser.row(specialDir).fire('contextmenu');
  await browser.menuButton('open').click();
  await flush();
  assert.deepEqual(browser.calls.list.at(-1), ['target', dirPath]);
});

test('directory rows and blank list create/upload into the active directory and refresh it', async () => {
  const browser = createBrowser({
    os: 'windows',
    localPath: 'C:\\Users\\operator\\报告.txt',
    promptValue: '新建目录',
    textDialogValue: { name: '笔记.txt', content: '第一行\n第二行 雪\n' },
    listings: {
      '.': { path: 'C:\\work', files: [dir('child')] },
      'C:\\work': { path: 'C:\\work', files: [dir('child')] },
    },
  });
  await browser.open();
  assert.deepEqual(browser.calls.list, [['target', '.']]);
  await browser.list().fire('contextmenu', { clientX: 15, clientY: 20 });
  assert.deepEqual(browser.menu().querySelectorAll('.fb-context-item').map(node => node.textContent),
    ['Upload here', 'New folder', 'New text file']);
  await browser.menuButton('upload').click();
  await flush();
  assert.deepEqual(browser.calls.choose, [['Select file to upload']]);
  assert.deepEqual(browser.calls.upload, [['target', 'C:\\Users\\operator\\报告.txt', 'C:\\work\\报告.txt']]);
  assert.deepEqual(browser.calls.list.at(-1), ['target', 'C:\\work']);

  await browser.row('child').fire('contextmenu');
  await browser.menuButton('mkdir').click();
  await flush();
  assert.deepEqual(browser.calls.mkdir, [['target', 'C:\\work\\新建目录']]);
  assert.equal(browser.calls.list.filter(call => call[1] === 'C:\\work').length, 2);

  await browser.list().fire('contextmenu');
  await browser.menuButton('new-text').click();
  await flush();
  assert.deepEqual(browser.calls.writeText, [['target', 'C:\\work\\笔记.txt', '第一行\n第二行 雪\n']]);
  assert.equal(browser.calls.textDialogs[0].textarea, true);
  assert.equal(browser.calls.list.filter(call => call[1] === 'C:\\work').length, 3);
  assert.equal(browser.menu(), null, 'choosing an action closes its context menu');
});

test('structured upload errors close the blank menu without success toast or refresh', async () => {
  const browser = createBrowser({
    localPath: '/tmp/broken.txt',
    uploadImpl: async () => ({ error: 'read local file: permission denied' }),
    listings: { '/': { path: '/', files: [] } },
  });
  await browser.open();
  await browser.list().fire('contextmenu');
  await browser.menuButton('upload').click();
  await flush();
  assert.equal(browser.menu(), null);
  assert.deepEqual(browser.calls.upload, [['target', '/tmp/broken.txt', '/broken.txt']]);
  assert.equal(browser.calls.list.length, 1);
  assert.deepEqual(browser.toasts, [{ type: 'error', message: 'Upload failed: read local file: permission denied' }]);
});

test('blank menu closes on picker and text-dialog cancellation', async () => {
  const browser = createBrowser({
    localPath: '', textDialogValue: null,
    listings: { '/': { path: '/', files: [] } },
  });
  await browser.open();
  await browser.list().fire('contextmenu');
  await browser.menuButton('upload').click();
  await flush();
  assert.equal(browser.menu(), null);
  await browser.list().fire('contextmenu');
  await browser.menuButton('new-text').click();
  await flush();
  assert.equal(browser.menu(), null);
  assert.equal(browser.calls.upload.length, 0);
  assert.equal(browser.calls.writeText.length, 0);
  assert.equal(browser.calls.list.length, 1);
});

test('new text dialog exposes filename and multiline content and writes exact empty or Unicode text', async () => {
  const created = [];
  const browser = createBrowser({
    realUiPrompt: true,
    listImpl: () => ({ path: '/', files: created.map(name => file(name, 0)) }),
    writeTextImpl: (_session, remotePath, content) => { created.push(remotePath.slice(1)); return content; },
    readImpl: async () => '',
  });
  await browser.open();
  await browser.list().fire('contextmenu');
  const pending = browser.menuButton('new-text').click();
  await flush();
  const filename = browser.document.getElementById('ui-dlg-input');
  const textarea = browser.document.getElementById('ui-dlg-textarea');
  assert.ok(filename);
  assert.ok(textarea);
  filename.value = '空 & 雪.txt';
  textarea.value = '';
  await browser.document.getElementById('ui-dlg-ok').click();
  await pending;
  await flush();
  assert.deepEqual(browser.calls.writeText, [['target', '/空 & 雪.txt', '']]);
  await browser.row('空 & 雪.txt').fire('dblclick');
  await flush();
  assert.deepEqual(browser.calls.read.at(-1), ['target', '/空 & 雪.txt']);

  await browser.list().fire('contextmenu');
  const second = browser.menuButton('new-text').click();
  await flush();
  browser.document.getElementById('ui-dlg-input').value = 'unicode.txt';
  const content = browser.document.getElementById('ui-dlg-textarea');
  content.value = '你好\n🌍\n';
  await content.fire('keydown', { key: 'Enter', target: content });
  assert.ok(browser.document.getElementById('ui-dlg-textarea'), 'Enter in textarea does not submit');
  await browser.document.getElementById('ui-dlg-ok').click();
  await second;
  await flush();
  assert.deepEqual(browser.calls.writeText.at(-1), ['target', '/unicode.txt', '你好\n🌍\n']);
});

test('new folder and new text reject every invalid basename without RPC or refresh', async () => {
  const invalid = ['../outside', '..\\outside', 'nested/name', 'nested\\name', '.', '..', '', '/absolute', 'C:', 'C:outside'];
  const localPaths = ['/tmp/folder/', 'C:', '..'];
  const browser = createBrowser({
    promptValues: [...invalid],
    textDialogValues: invalid.map(name => ({ name, content: 'must not upload' })),
    chooseImpl: async () => localPaths.shift(),
    listings: { '/': { path: '/', files: [] } },
  });
  await browser.open();
  for (const action of ['mkdir', 'new-text']) {
    for (let i = 0; i < invalid.length; i++) {
      await browser.list().fire('contextmenu');
      await browser.menuButton(action).click();
      await flush();
      assert.equal(browser.menu(), null, `${action} closes the blank menu after invalid input`);
    }
  }
  assert.equal(browser.calls.mkdir.length, 0);
  assert.equal(browser.calls.writeText.length, 0);
  for (let i = 0; i < 3; i++) {
    await browser.list().fire('contextmenu');
    await browser.menuButton('upload').click();
    await flush();
  }
  assert.equal(browser.calls.upload.length, 0);
  assert.equal(browser.calls.list.length, 1);
  assert.equal(browser.toasts.filter(item => /Invalid file name/.test(item.message)).length, invalid.length * 2 + 3);
});

test('root and blank Computer menus disable current-directory mutations', async () => {
  const browser = createBrowser({
    os: 'windows', localPath: '/tmp/never.txt', promptValue: 'never',
    listings: { '.': { path: '.', files: [] } },
  });
  await browser.open();
  await browser.button('root').click();
  await flush();
  await browser.list().fire('contextmenu');
  for (const action of ['upload', 'mkdir', 'new-text']) {
    assert.equal(browser.menuButton(action).disabled, true);
    await browser.menuButton(action).click();
  }
  await browser.rows()[0].fire('contextmenu');
  for (const action of ['upload', 'mkdir', 'new-text']) assert.equal(browser.menuButton(action).disabled, true);
  await flush();
  assert.equal(browser.calls.choose.length, 0);
  assert.equal(browser.calls.mkdir.length, 0);
  assert.equal(browser.calls.writeText.length, 0);
});

test('deferred picker and mutation from a closed instance cannot upload, toast or refresh a reopened tab', async () => {
  const picker = deferred();
  const browser = createBrowser({
    chooseImpl: () => picker.promise,
    listings: { '/': { path: '/', files: [file('current.txt')] } },
  });
  await browser.open();
  await browser.list().fire('contextmenu');
  const pending = browser.menuButton('upload').click();
  await browser.close();
  await browser.open();
  const listsAfterReopen = browser.calls.list.length;
  picker.resolve('/tmp/stale.txt');
  await pending;
  await flush();
  assert.equal(browser.calls.upload.length, 0);
  assert.equal(browser.calls.list.length, listsAfterReopen);
  assert.equal(browser.toasts.length, 0);
  assert.ok(browser.row('current.txt'));
});

test('a completed mutation refreshes only if its original directory is still active', async () => {
  const mkdir = deferred();
  const browser = createBrowser({
    promptValue: 'created', mkdirImpl: () => mkdir.promise,
    listings: {
      '/': { path: '/', files: [dir('other')] },
      '/other': { path: '/other', files: [] },
    },
  });
  await browser.open();
  await browser.list().fire('contextmenu');
  const pending = browser.menuButton('mkdir').click();
  await flush();
  await browser.row('other').fire('dblclick');
  await flush();
  const listCount = browser.calls.list.length;
  mkdir.resolve();
  await pending;
  await flush();
  assert.deepEqual(browser.calls.mkdir, [['target', '/created']]);
  assert.equal(browser.calls.list.length, listCount);
  assert.equal(browser.dock().querySelector('#fb-address-files-target').textContent, '/›other');
});

test('stale file reads cannot replace the newer selection', async () => {
  const pending = new Map();
  const browser = createBrowser({
    listings: { '/': { path: '/', files: [file('a.txt'), file('b.txt')] } },
    readImpl: (_session, remotePath) => {
      const request = deferred();
      pending.set(remotePath, request);
      return request.promise;
    },
  });
  await browser.open();
  await browser.row('a.txt').fire('dblclick');
  await browser.row('b.txt').fire('dblclick');
  pending.get('/b.txt').resolve('new selection');
  await flush();
  assert.equal(browser.readArea().textContent, 'new selection');
  pending.get('/a.txt').resolve('stale selection');
  await flush();
  assert.equal(browser.readArea().textContent, 'new selection');
  assert.doesNotMatch(browser.preview().textContent, /stale selection/);
  assert.deepEqual(browser.calls.read, [['target', '/a.txt'], ['target', '/b.txt']]);
});

test('stale directory responses cannot overwrite a later Root navigation', async () => {
  const slow = deferred();
  const browser = createBrowser({
    listings: { '/': { path: '/', files: [dir('slow')] } },
    listImpl: (_session, remotePath) => remotePath === '/slow' ? slow.promise : { path: '/', files: [dir('slow')] },
  });
  await browser.open();
  const slowNavigation = browser.row('slow').fire('dblclick');
  await browser.button('root').click();
  await flush();
  slow.resolve({ path: '/slow', files: [file('must-not-appear.txt')] });
  await slowNavigation;
  await flush();
  assert.equal(browser.dock().querySelector('#fb-address-files-target').textContent, '/');
  assert.doesNotMatch(browser.dock().textContent, /must-not-appear/);
});

test('deferred list from a closed instance cannot overwrite a reopened tab with the same ID', async () => {
  const slow = deferred();
  const browser = createBrowser({
    listImpl: (_session, remotePath) => {
      if (remotePath === '/slow') return slow.promise;
      return { path: '/', files: [dir('slow'), file('current.txt')] };
    },
  });
  await browser.open();
  const firstToken = browser.openTabs['files-target'].instanceToken;
  await browser.row('slow').fire('dblclick');
  await browser.close();
  await browser.open();
  assert.notEqual(browser.openTabs['files-target'].instanceToken, firstToken);
  assert.ok(browser.row('current.txt'));
  slow.resolve({ path: '/slow', files: [file('stale-list.txt')] });
  await flush();
  assert.equal(browser.dock().querySelector('#fb-address-files-target').textContent, '/');
  assert.ok(browser.row('current.txt'));
  assert.doesNotMatch(browser.dock().textContent, /stale-list/);
});

test('deferred roots initialization from a closed instance cannot replace the new instance', async () => {
  const slowRoots = deferred();
  let rootCalls = 0;
  const browser = createBrowser({
    rootsImpl: () => ++rootCalls === 1 ? slowRoots.promise : { os: 'linux', roots: [{ name: '/', path: '/' }] },
    listings: { '/': { path: '/', files: [file('new-root.txt')] } },
  });
  await browser.open();
  await browser.close();
  await browser.open();
  assert.ok(browser.row('new-root.txt'));
  slowRoots.resolve({ os: 'windows', roots: [{ name: 'C:', path: 'C:\\' }] });
  await flush();
  assert.ok(browser.row('new-root.txt'));
  assert.equal(browser.dock().querySelector('#fb-address-files-target').textContent, '/');
});

test('deferred read from a closed instance cannot write into a reopened preview', async () => {
  const slowRead = deferred();
  let rootLoads = 0;
  const browser = createBrowser({
    listImpl: () => ({ path: '/', files: [file(++rootLoads === 1 ? 'old.txt' : 'new.txt')] }),
    readImpl: () => slowRead.promise,
  });
  await browser.open();
  await browser.row('old.txt').fire('dblclick');
  await browser.close();
  await browser.open();
  await browser.row('new.txt').click();
  slowRead.resolve('stale-read-from-old-instance');
  await flush();
  assert.doesNotMatch(browser.preview().textContent, /stale-read-from-old-instance/);
  assert.doesNotMatch(browser.readArea().textContent, /stale-read-from-old-instance/);
});

test('closing a file tab removes its menu and document listeners without accumulation', async () => {
  const browser = createBrowser({ listings: { '/': { path: '/', files: [file('menu.txt')] } } });
  await browser.open();
  assert.equal(browser.listenerCount('click'), 1);
  assert.equal(browser.listenerCount('keydown'), 1);
  await browser.row('menu.txt').fire('contextmenu');
  assert.ok(browser.menu());
  await browser.close();
  assert.equal(browser.menu(), null);
  assert.equal(browser.listenerCount('click'), 0);
  assert.equal(browser.listenerCount('keydown'), 0);
  assert.equal(browser.dock(), null);
  await browser.open();
  assert.equal(browser.listenerCount('click'), 1);
  assert.equal(browser.listenerCount('keydown'), 1);
  await browser.close();
  assert.equal(browser.listenerCount('click'), 0);
  assert.equal(browser.listenerCount('keydown'), 0);
});

test('uiPrompt preserves entity-like defaults and confirming Rename does not accidentally rename', async () => {
  const original = 'a&amp;b " <雪>.txt';
  const browser = createBrowser({
    realUiPrompt: true,
    listings: { '/': { path: '/', files: [file(original)] } },
  });
  browser.run(`globalThis.testDefault = ${JSON.stringify(original)}`);
  const promptResult = browser.run("uiPrompt('New name:', globalThis.testDefault)");
  await flush();
  assert.equal(browser.document.getElementById('ui-dlg-input').value, original);
  await browser.document.getElementById('ui-dlg-ok').click();
  assert.equal(await promptResult, original);

  await browser.open();
  await browser.row(original).fire('contextmenu');
  const renameResult = browser.menuButton('rename').click();
  await flush();
  assert.equal(browser.document.getElementById('ui-dlg-input').value, original);
  await browser.document.getElementById('ui-dlg-ok').click();
  await renameResult;
  await flush();
  assert.equal(browser.calls.move.length, 0, 'confirming the unchanged default must not call MoveFile');
});

test('Rename rejects path traversal, separators, absolute/drive paths and special basenames', async () => {
  const promptValues = ['../outside.txt', '..\\outside.txt', 'nested/name.txt', 'nested\\name.txt', '.', '..', '', '/absolute.txt', 'C:', 'C:outside.txt', ' 新 名字 .txt '];
  const browser = createBrowser({
    listings: { '/': { path: '/', files: [file('source.txt')] } },
    promptValues,
  });
  await browser.open();
  const invalidCount = promptValues.length - 1;
  for (let i = 0; i <= invalidCount; i++) {
    await browser.row('source.txt').fire('contextmenu');
    await browser.menuButton('rename').click();
    await flush();
  }
  assert.equal(browser.calls.move.length, 1);
  assert.deepEqual(browser.calls.move[0], ['target', '/source.txt', '/ 新 名字 .txt ']);
  assert.equal(browser.toasts.filter(item => /Invalid file name/.test(item.message)).length, invalidCount);
});

test('Space activates file and directory rows and prevents default scrolling', async () => {
  const browser = createBrowser({ listings: {
    '/': { path: '/', files: [dir('folder'), file('space.txt')] },
    '/folder': { path: '/folder', files: [] },
  } });
  await browser.open();
  const fileEvent = await browser.row('space.txt').fire('keydown', { key: ' ' });
  await flush();
  assert.equal(fileEvent.defaultPrevented, true);
  assert.deepEqual(browser.calls.read, [['target', '/space.txt']]);
  const dirEvent = await browser.row('folder').fire('keydown', { key: ' ' });
  await flush();
  assert.equal(dirEvent.defaultPrevented, true);
  assert.deepEqual(browser.calls.list.at(-1), ['target', '/folder']);
});

test('files over 2 MiB skip ReadRemoteFile and offer real Download; exact 2 MiB is readable', async () => {
  const oversized = file('large.bin', 2 * 1024 * 1024 + 1);
  const boundary = file('boundary.txt', 2 * 1024 * 1024);
  const browser = createBrowser({ listings: { '/': { path: '/', files: [oversized, boundary] } } });
  await browser.open();
  await browser.row('large.bin').fire('dblclick');
  await flush();
  assert.equal(browser.calls.read.length, 0);
  assert.match(browser.preview().textContent, /larger than 2 MiB/);
  assert.ok(browser.preview().querySelector('#fb-open-files-target'));
  await browser.button('open').click();
  await flush();
  assert.deepEqual(browser.calls.download, [['target', '/large.bin']]);
  await browser.row('boundary.txt').fire('dblclick');
  await flush();
  assert.deepEqual(browser.calls.read, [['target', '/boundary.txt']]);
});

test('preview actions, binary notice and keyboard Enter use the selected raw path', async () => {
  const browser = createBrowser({
    listings: { '/': { path: '/', files: [file('unicode-雪.txt')] } },
    readImpl: async () => 'first\0second',
  });
  await browser.open();
  await browser.row('unicode-雪.txt').click();
  assert.ok(browser.preview().querySelector('#fb-open-files-target'));
  await browser.row('unicode-雪.txt').fire('contextmenu', { clientX: 20, clientY: 20 });
  assert.deepEqual(browser.menu().querySelectorAll('.fb-context-item').map(node => node.textContent),
    ['Open / Read', 'Copy path', 'Download', 'Rename', 'Delete']);
  await browser.menuButton('copy').click();
  await flush();
  assert.deepEqual(browser.calls.clipboard, ['/unicode-雪.txt']);
  await browser.row('unicode-雪.txt').fire('keydown', { key: 'Enter' });
  await flush();
  assert.deepEqual(browser.calls.read, [['target', '/unicode-雪.txt']]);
  assert.match(browser.readArea().textContent, /Binary file/);
});

test('browser mock exposes aligned Size/Mode columns and responsive gap styles', async () => {
  const browser = createBrowser({ listings: { '/': { path: '/', files: [file('layout.txt')] } } });
  await browser.open();
  const headers = browser.dock().querySelector('.fb-col-header').children.filter(node => node.nodeType === 1);
  assert.equal(headers[2].className, 'fb-col-size');
  assert.equal(headers[3].className, 'fb-col-mode');
  assert.ok(browser.row('layout.txt').querySelector('.fb-size'));
  assert.ok(browser.row('layout.txt').querySelector('.fb-mode'));
  const list = browser.dock().querySelector('#fb-list-files-target');
  const headerScroll = browser.dock().querySelector('#fb-head-scroll-files-target');
  list.scrollLeft = 73;
  await list.fire('scroll');
  assert.equal(headerScroll.scrollLeft, 73, 'Size/Mode header follows horizontal list scrolling');
  const css = fs.readFileSync(path.join(__dirname, '../dist/style.css'), 'utf8');
  const headerRule = /\.fb-col-header \{([^}]+)\}/.exec(css)[1];
  const rowRule = /\.fb-item \{([^}]+)\}/.exec(css)[1];
  assert.match(headerRule, /column-gap: 12px/);
  assert.match(rowRule, /column-gap: 12px/);
  assert.match(headerRule, /grid-template-columns: 28px minmax\(100px,1fr\) 88px 112px/);
  assert.match(rowRule, /grid-template-columns: 28px minmax\(100px,1fr\) 88px 112px/);
  assert.match(css, /@media \(max-width: 700px\)/);
  assert.match(css, /\.fb-addressbar \{ flex-basis: 100%; min-width: 0; order: 2; \}/);
});

test('Chinese file-browser copy is natural and obsolete console-only download text is gone', () => {
  const i18n = fs.readFileSync(path.join(__dirname, '../dist/i18n.js'), 'utf8');
  for (const phrase of ['文件超过 2 MiB，无法在此预览。请下载后查看。', '路径已复制', '二进制文件无法在此预览，请下载后查看。', '确定删除', '上传到当前目录', '新建文件夹', '新建文本文件', '文件名无效。请输入不含路径分隔符的文件名。']) {
    assert.ok(i18n.includes(phrase), phrase);
  }
  assert.doesNotMatch(browserSource, /use 'download|session console/);
  assert.match(browserSource, /App\(\)\.DownloadFile\(sessionID, fullPath\)/);
  assert.match(browserSource, /App\(\)\.MoveFile\(sessionID, fullPath, destination\)/);
  assert.match(browserSource, /App\(\)\.FileBrowserDelete\(sessionID, fullPath\)/);
});
