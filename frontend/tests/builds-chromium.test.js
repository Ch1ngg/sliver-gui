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
      const executable = path.join(cache, entry, 'chrome-headless-shell-mac-arm64', 'chrome-headless-shell');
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

test('Chromium mock renders desktop, narrow and Chinese staging workbench without live RPCs', { timeout: 30000 }, async t => {
  const executable = chromiumExecutable();
  if (!executable) { t.skip('No Chromium executable; set CHROMIUM_PATH to run browser layout verification'); return; }
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'sliver-builds-chromium-'));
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
    window.__copied = [];
    const builds = [
      { name: 'alpha', goos: 'windows', goarch: 'amd64', format: 'executable', mode: 'session', c2Urls: ['https://c2.example/alpha'], staged: true, resourceId: 42 },
      { name: 'raw', goos: 'linux', goarch: 'amd64', format: 'shellcode', mode: 'beacon', c2Urls: ['https://c2.example/raw'], staged: true, resourceId: 77 },
      { name: 'waiting', goos: 'windows', goarch: 'amd64', format: 'service', mode: 'session', c2Urls: ['https://c2.example/waiting'], staged: true, resourceId: 99 },
      { name: 'broken', goos: 'windows', goarch: 'amd64', format: 'executable', mode: 'session', c2Urls: ['https://c2.example/broken'], staged: true, resourceId: 0 },
    ];
    window.go = { main: { App: {
      GetBuildHistory: async () => { window.__calls.push(['GetBuildHistory']); return builds; },
      ListHTTPStaging: async () => { window.__calls.push(['ListHTTPStaging']); return [
        { name: 'alpha', resourceId: 42, urls: ['https://one.example:8443/stage?id=42', 'http://two.example:8080/stage?id=42'] },
        { name: 'raw', resourceId: 77, urls: ['https://one.example:8443/stage?id=77'] },
        { name: 'waiting', resourceId: 99, urls: [] },
        { name: 'broken', resourceId: 0, urls: [], error: 'staged build "broken" has no ResourceID' },
      ]; },
      SetStagedBuilds: async () => { throw new Error('live mutation must not run in layout test'); },
      RegenerateBuild: async () => { throw new Error('download must not run in layout test'); },
      DeleteBuild: async () => { throw new Error('delete must not run in layout test'); },
    } } };
    window.App = () => window.go.main.App;
    window.openViewPanel = (id, title, markup) => {
      document.getElementById('modal-title').textContent = title;
      const body = document.getElementById('modal-body');
      body.className = 'modal-body' + (id === '_builds' ? ' builds-modal-body' : '');
      document.querySelector('.modal').className = 'modal' + (id === '_builds' ? ' builds-modal' : '');
      body.innerHTML = markup;
      document.getElementById('modal-overlay').classList.remove('hidden');
      return body;
    };
    window.toast = () => {};
    window.uiConfirm = async () => false;
    window.openListenersPanel = () => {};
    Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText: async text => { window.__copied.push(text); } } });
  })()`);
  const i18n = fs.readFileSync(path.resolve(__dirname, '../dist/i18n.js'), 'utf8');
  const builds = fs.readFileSync(path.resolve(__dirname, '../dist/builds.js'), 'utf8');
  await cdp.evaluate(i18n);
  await cdp.evaluate(builds);
  await cdp.evaluate('BuildsUI.open()');
  const desktop = await cdp.evaluate(`(() => ({
    heading: document.getElementById('bld-heading').textContent,
    columns: getComputedStyle(document.querySelector('.bld-stage-grid')).gridTemplateColumns,
    checkboxes: document.querySelectorAll('[data-bld-stage-name]').length,
    urls: [...document.querySelectorAll('.bld-url-row>code')].map(node => node.textContent),
    resources: [...document.querySelectorAll('.bld-stage-card header code')].map(node => node.textContent),
    stageStates: [...document.querySelectorAll('.bld-stage-state')].map(node => node.textContent),
    guidance: document.querySelector('.bld-stage-grid').textContent,
    purpose: document.getElementById('bld-purpose').textContent,
    fits: document.documentElement.scrollWidth <= innerWidth,
    calls: window.__calls,
  }))()`);
  assert.equal(desktop.heading, 'Builds & HTTP staging');
  assert.equal(desktop.columns.split(' ').length, 2);
  assert.equal(desktop.checkboxes, 4);
  assert.deepEqual(desktop.urls, ['http://two.example:8080/stage?id=42', 'https://one.example:8443/stage?id=42', 'https://one.example:8443/stage?id=77']);
  assert.deepEqual(desktop.resources, ['42', 'Unavailable', '77', '99']);
  assert.deepEqual(desktop.stageStates, ['URL ready', 'ResourceID error', 'URL ready', 'Listener required']);
  assert.match(desktop.guidance, /No active HTTP\(S\) listener/);
  assert.match(desktop.guidance, /PowerShell: download and run/);
  assert.match(desktop.guidance, /sh: download only; provide a compatible loader/);
  assert.match(desktop.purpose, /Never paste a staging URL into Generate as an implant C2 endpoint/);
  assert.equal(desktop.fits, true);
  assert.deepEqual(desktop.calls, [['GetBuildHistory'], ['ListHTTPStaging']]);

  await cdp.evaluate(`(async () => {
    document.querySelector('[data-bld-action="copy-url"]').click();
    document.querySelector('[data-bld-action="copy-resource-id"]').click();
    await new Promise(resolve => setTimeout(resolve, 0));
  })()`);
  assert.deepEqual(await cdp.evaluate('window.__copied'), ['http://two.example:8080/stage?id=42', '42']);

  await cdp.send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: false });
  const narrow = await cdp.evaluate(`(async () => {
    await new Promise(resolve => setTimeout(resolve, 150));
    const modal = document.querySelector('.modal').getBoundingClientRect();
    return {
      columns: getComputedStyle(document.querySelector('.bld-stage-grid')).gridTemplateColumns,
      headingDirection: getComputedStyle(document.querySelector('.bld-heading')).flexDirection,
      fits: document.documentElement.scrollWidth <= innerWidth && modal.left >= 0 && modal.right <= innerWidth,
      metrics: { scrollWidth: document.documentElement.scrollWidth, innerWidth, left: modal.left, right: modal.right },
    };
  })()`);
  assert.equal(narrow.columns.split(' ').length, 1);
  assert.equal(narrow.headingDirection, 'column');
  assert.equal(narrow.fits, true, JSON.stringify(narrow.metrics));

  await cdp.evaluate(`(async () => { await SliverI18n.setLanguage('zh-CN', { syncBackend: false }); await new Promise(resolve => setTimeout(resolve, 50)); })()`);
  const chinese = await cdp.evaluate(`(() => ({
    heading: document.getElementById('bld-heading').textContent,
    apply: document.getElementById('bld-apply').textContent,
    discard: document.getElementById('bld-discard').textContent,
    copy: document.querySelector('[data-bld-action="copy-url"]').textContent,
    copyResource: document.querySelector('[data-bld-action="copy-resource-id"]').textContent,
    copyCommand: document.querySelector('[data-bld-action="copy-command"]').textContent,
    commandLabel: document.querySelector('.bld-command>span').textContent,
    guidance: [...document.querySelectorAll('.bld-format-guidance')].map(node => node.textContent).join(' '),
    resourceError: document.querySelector('.bld-card-error').textContent,
    fallback: SliverI18n.translate('First stage'),
    copyFailure: SliverI18n.translate('Copy failed: denied'),
    listener: document.querySelector('.bld-listener-warning').textContent,
    purpose: document.querySelector('.bld-purpose').textContent,
    selection: document.getElementById('bld-selection').textContent,
    fits: document.documentElement.scrollWidth <= innerWidth,
  }))()`);
  assert.equal(chinese.heading, '构建与 HTTP Staging');
  assert.equal(chinese.apply, '应用 Staging 集合');
  assert.equal(chinese.discard, '放弃修改');
  assert.equal(chinese.copy, '复制 URL');
  assert.equal(chinese.copyResource, '复制 ResourceID');
  assert.equal(chinese.copyCommand, '复制命令');
  assert.equal(chinese.commandLabel, 'PowerShell：下载并运行');
  assert.match(chinese.guidance, /生成的命令会下载此构建并在目标主机上运行/);
  assert.match(chinese.guidance, /使用生成的加载器命令或兼容的 loader/);
  assert.equal(chinese.resourceError, 'Staging 构建 "broken" 没有 ResourceID');
  assert.equal(chinese.fallback, '第一阶段载荷');
  assert.equal(chinese.copyFailure, '复制失败：denied');
  assert.match(chinese.listener, /没有活动的 HTTP\(S\) 监听器/);
  assert.match(chinese.purpose, /切勿.*C2 端点/);
  assert.equal(chinese.selection, '已选择 4/4 项');
  assert.equal(chinese.fits, true);
  assert.deepEqual(await cdp.evaluate('window.__calls'), [['GetBuildHistory'], ['ListHTTPStaging']]);

  await cdp.evaluate(`(async () => {
    await SliverI18n.setLanguage('en', { syncBackend: false });
    App().GetBuildHistory = async () => [{ name: 'alpha', goos: 'windows', goarch: 'amd64', format: 'executable', mode: 'session', c2Urls: [], staged: true, resourceId: 42 }];
    App().ListHTTPStaging = async () => { throw new Error('jobs unavailable'); };
    await BuildsUI.open();
  })()`);
  const retry = await cdp.evaluate(`(() => ({
    labels: [...document.querySelectorAll('[data-bld-action="refresh"]')].map(node => node.textContent),
    stage: document.querySelector('.bld-stage-state').textContent,
    error: document.getElementById('bld-staging-list').textContent,
  }))()`);
  assert.deepEqual(retry.labels, ['Refresh', 'Retry']);
  assert.equal(retry.stage, 'Staging unavailable');
  assert.match(retry.error, /jobs unavailable/);
  assert.doesNotMatch(retry.error, /No active HTTP\(S\) listener/);
});
