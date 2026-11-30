'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawn } = require('node:child_process');

function chromiumExecutable() {
  if (process.env.CHROMIUM_PATH && fs.existsSync(process.env.CHROMIUM_PATH)) return process.env.CHROMIUM_PATH;
  const cache = path.join(os.homedir(), 'Library/Caches/ms-playwright');
  if (fs.existsSync(cache)) {
    for (const entry of fs.readdirSync(cache).filter(name => name.startsWith('chromium_headless_shell-')).sort().reverse()) {
      const prefix = path.join(cache, entry, 'chrome-headless-shell-mac-arm64');
      const executable = path.join(prefix, 'chrome-headless-shell');
      if (fs.existsSync(executable)) return executable;
    }
  }
  const candidates = process.platform === 'darwin'
    ? ['/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', '/Applications/Chromium.app/Contents/MacOS/Chromium']
    : process.platform === 'win32' ? [] : ['/usr/bin/chromium', '/usr/bin/chromium-browser', '/usr/bin/google-chrome'];
  return candidates.find(candidate => fs.existsSync(candidate)) || null;
}

class CDP {
  constructor(url) { this.url = url; this.nextID = 0; this.pending = new Map(); }
  async connect() {
    this.socket = new WebSocket(this.url);
    await new Promise((resolve, reject) => {
      this.socket.addEventListener('open', resolve, { once: true });
      this.socket.addEventListener('error', reject, { once: true });
    });
    this.socket.addEventListener('message', event => {
      const message = JSON.parse(String(event.data));
      if (!message.id || !this.pending.has(message.id)) return;
      const { resolve, reject, method } = this.pending.get(message.id);
      this.pending.delete(message.id);
      if (message.error) reject(new Error(`${method}: ${message.error.message}`)); else resolve(message.result || {});
    });
  }
  send(method, params = {}) {
    const id = ++this.nextID;
    return new Promise((resolve, reject) => {
      this.pending.set(id, { resolve, reject, method });
      this.socket.send(JSON.stringify({ id, method, params }));
    });
  }
  async evaluate(expression) {
    const result = await this.send('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
    if (result.exceptionDetails) throw new Error(result.exceptionDetails.exception?.description || result.exceptionDetails.text || 'Chromium evaluation failed');
    return result.result && result.result.value;
  }
  close() { if (this.socket) this.socket.close(); }
}

async function launchChromium(executable, profile) {
  const child = spawn(executable, ['--headless=new', '--no-sandbox', '--disable-gpu', '--hide-scrollbars', '--remote-debugging-port=0', `--user-data-dir=${profile}`, 'about:blank'], { stdio: ['ignore', 'ignore', 'pipe'] });
  const url = await new Promise((resolve, reject) => {
    let output = '';
    const timer = setTimeout(() => reject(new Error(`Chromium startup timed out: ${output}`)), 10000);
    child.once('error', reject);
    child.once('exit', code => { clearTimeout(timer); reject(new Error(`Chromium exited ${code}: ${output}`)); });
    child.stderr.on('data', chunk => {
      output += String(chunk);
      const match = /DevTools listening on (ws:\/\/[^\s]+)/.exec(output);
      if (match) { clearTimeout(timer); resolve(match[1]); }
    });
  });
  const port = new URL(url).port;
  let page;
  for (let attempt = 0; attempt < 50; attempt++) {
    const targets = await (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
    page = targets.find(target => target.type === 'page');
    if (page) break;
    await new Promise(resolve => setTimeout(resolve, 50));
  }
  if (!page) throw new Error('Chromium page target was not created');
  return { child, page };
}

test('Chromium mock renders desktop, narrow and Chinese workbench without live RPCs', { timeout: 30000 }, async t => {
  const executable = chromiumExecutable();
  if (!executable) { t.skip('No Chromium executable; set CHROMIUM_PATH to run browser layout verification'); return; }
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'sliver-websites-chromium-'));
  const { child, page } = await launchChromium(executable, profile);
  const cdp = new CDP(page.webSocketDebuggerUrl);
  await cdp.connect();
  t.after(async () => {
    cdp.close();
    if (child.exitCode === null && child.signalCode === null) {
      const exited = new Promise(resolve => child.once('exit', resolve));
      child.kill('SIGTERM');
      await exited;
    }
    fs.rmSync(profile, { recursive: true, force: true, maxRetries: 5, retryDelay: 50 });
  });
  await cdp.send('Page.enable');
  await cdp.send('Runtime.enable');
  await cdp.send('Emulation.setDeviceMetricsOverride', { width: 1280, height: 900, deviceScaleFactor: 1, mobile: false });
  const css = fs.readFileSync(path.resolve(__dirname, '../dist/style.css'), 'utf8');
  const frame = await cdp.send('Page.getFrameTree');
  await cdp.send('Page.setDocumentContent', { frameId: frame.frameTree.frame.id, html: `<!doctype html><html><head><meta charset="utf-8"><style>${css}</style></head><body><div id="toasts"></div><div id="modal-overlay" class="modal-overlay hidden"><div class="modal" role="dialog" aria-modal="true"><div class="modal-head"><span id="modal-title"></span></div><div id="modal-body" class="modal-body"></div></div></div></body></html>` });
  await cdp.evaluate(`(() => {
    window.__calls = [];
    window.go = { main: { App: {
      ListWebsites: async () => { window.__calls.push(['ListWebsites']); return [{ id: 'site-1', name: 'landing', paths: 1 }]; },
      GetWebsite: async name => { window.__calls.push(['GetWebsite', name]); return { id: 'site-1', name, contents: [{ path: '/index.html', contentType: 'text/html; charset=utf-8', size: 128 }] }; },
      CreateWebsite: async () => { throw new Error('mutation must not run in layout test'); },
      AddWebsiteContent: async () => { throw new Error('mutation must not run in layout test'); },
      UpdateWebsiteContent: async () => { throw new Error('mutation must not run in layout test'); },
      RemoveWebsiteContent: async () => { throw new Error('mutation must not run in layout test'); },
      RemoveWebsite: async () => { throw new Error('mutation must not run in layout test'); },
    } } };
    window.App = () => window.go.main.App;
    window.openViewPanel = (id, title, markup) => {
      document.getElementById('modal-title').textContent = title;
      const body = document.getElementById('modal-body');
      body.className = 'modal-body';
      document.querySelector('.modal').className = 'modal' + (id === '_websites' ? ' web-modal' : id === '_file_reader' ? ' file-reader-modal' : '');
      body.innerHTML = markup;
      document.getElementById('modal-overlay').classList.remove('hidden');
      return body;
    };
    window.toast = () => {};
    window.uiConfirm = async () => false;
  })()`);
  const i18n = fs.readFileSync(path.resolve(__dirname, '../dist/i18n.js'), 'utf8');
  const websites = fs.readFileSync(path.resolve(__dirname, '../dist/websites.js'), 'utf8');
  await cdp.evaluate(i18n);
  await cdp.evaluate(websites);
  await cdp.evaluate('WebsitesUI.open()');
  await cdp.evaluate(`(async () => { const button = document.querySelector('[data-web-name="landing"]'); if (!button) throw new Error(document.body.innerHTML); button.click(); await new Promise(resolve => setTimeout(resolve, 0)); })()`);
  const desktop = await cdp.evaluate(`(() => ({
    heading: document.getElementById('web-heading').textContent,
    columns: getComputedStyle(document.querySelector('.web-workspace')).gridTemplateColumns,
    detail: document.getElementById('web-detail').textContent,
    fits: document.documentElement.scrollWidth <= innerWidth,
    calls: window.__calls,
  }))()`);
  assert.equal(desktop.heading, 'Hosted websites');
  assert.equal(desktop.columns.split(' ').length, 2);
  assert.match(desktop.detail, /\/index\.html/); assert.match(desktop.detail, /128 B/);
  assert.equal(desktop.fits, true);
  assert.deepEqual(desktop.calls, [['ListWebsites'], ['GetWebsite', 'landing']]);

  await cdp.evaluate(`document.querySelector('[data-web-action="new"]').click()`);
  const create = await cdp.evaluate(`(() => ({
    visible: !!document.getElementById('web-create-form'),
    editable: !document.getElementById('web-create-index').readOnly && document.getElementById('web-create-index').value.includes('<!doctype html>'),
    path: document.querySelector('#web-create-form .web-dialog-head p').textContent,
  }))()`);
  assert.deepEqual(create, { visible: true, editable: true, path: 'The initial page is published at /index.html.' });
  await cdp.evaluate(`document.querySelector('[data-web-action="close-create"]').click()`);

  await cdp.send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: false });
  const narrow = await cdp.evaluate(`(async () => {
    await new Promise(resolve => setTimeout(resolve, 150));
    const modal = document.querySelector('.modal').getBoundingClientRect();
    return {
      columns: getComputedStyle(document.querySelector('.web-workspace')).gridTemplateColumns,
      headingDirection: getComputedStyle(document.querySelector('.web-heading')).flexDirection,
      fits: document.documentElement.scrollWidth <= innerWidth && modal.left >= 0 && modal.right <= innerWidth,
      metrics: { scrollWidth: document.documentElement.scrollWidth, innerWidth, left: modal.left, right: modal.right },
    };
  })()`);
  assert.equal(narrow.columns.split(' ').length, 1);
  assert.equal(narrow.headingDirection, 'column');
  assert.equal(narrow.fits, true, JSON.stringify(narrow.metrics));

  await cdp.evaluate(`SliverI18n.setLanguage('zh-CN', { syncBackend: false })`);
  const chinese = await cdp.evaluate(`(() => ({
    heading: document.getElementById('web-heading').textContent,
    create: document.querySelector('[data-web-action="new"]').textContent,
    deleteSite: document.querySelector('[data-web-action="delete-site"]').textContent,
    rowActions: [...document.querySelectorAll('.web-row-actions button')].map(node => node.textContent),
    headers: [...document.querySelectorAll('.web-table th')].map(node => node.textContent),
  }))()`);
  assert.equal(chinese.heading, '托管网站'); assert.equal(chinese.create, '+ 创建网站'); assert.equal(chinese.deleteSite, '删除网站');
  assert.deepEqual(chinese.headers, ['路径', '类型', '大小', '操作']);
  assert.deepEqual(chinese.rowActions, ['读取', '替换', '删除']);
  await cdp.evaluate(`document.querySelector('[data-web-action="add"]').click()`);
  const chineseDialog = await cdp.evaluate(`(() => ({
    title: document.getElementById('web-content-title').textContent,
    empty: document.getElementById('web-local-file').textContent,
    close: document.querySelector('[aria-label="关闭添加内容对话框"]') !== null,
    fits: document.getElementById('web-content-form').getBoundingClientRect().right <= innerWidth,
  }))()`);
  assert.deepEqual(chineseDialog, { title: '添加内容', empty: '未选择文件', close: true, fits: true });

  const mainSource = fs.readFileSync(path.resolve(__dirname, '../dist/main.js'), 'utf8');
  const dialogStart = mainSource.indexOf('function uiDialog(');
  const dialogSource = mainSource.slice(dialogStart, mainSource.indexOf('function uiConfirm', dialogStart));
  const globalEscape = mainSource.split('\n').find(line => line.includes("document.addEventListener('keydown', e => { if (e.key === 'Escape' &&"));
  assert.ok(dialogSource.includes("ov.className = 'ui-dialog-overlay'"));
  assert.ok(globalEscape && globalEscape.includes("!document.querySelector('.ui-dialog-overlay')"));
  await cdp.evaluate(dialogSource);
  await cdp.evaluate(globalEscape);
  const escapeResult = await cdp.evaluate(`(async () => {
    window.__dialogResult = 'pending';
    uiDialog({ title: 'Delete website content?', message: 'Delete test content?', danger: true }).then(value => { window.__dialogResult = value; });
    const opened = !!document.querySelector('.ui-dialog-overlay');
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await new Promise(resolve => setTimeout(resolve, 0));
    return {
      opened,
      result: window.__dialogResult,
      dialogClosed: !document.querySelector('.ui-dialog-overlay'),
      parentVisible: !document.getElementById('modal-overlay').classList.contains('hidden'),
      workbenchDialogVisible: !!document.getElementById('web-content-form'),
    };
  })()`);
  assert.deepEqual(escapeResult, { opened: true, result: false, dialogClosed: true, parentVisible: true, workbenchDialogVisible: true });
  assert.deepEqual(await cdp.evaluate('window.__calls'), [['ListWebsites'], ['GetWebsite', 'landing']]);
});
