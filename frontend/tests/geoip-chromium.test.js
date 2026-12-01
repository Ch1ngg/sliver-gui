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

test('Chromium mock renders IP location desktop, narrow, Chinese, private and missing DB', { timeout: 30000 }, async t => {
  const executable = chromiumExecutable();
  if (!executable) { t.skip('No Chromium executable; set CHROMIUM_PATH to run browser layout verification'); return; }
  const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'sliver-geoip-chromium-'));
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
  await cdp.send('Page.setDocumentContent', {
    frameId: frame.frameTree.frame.id,
    html: `<!doctype html><html><head><meta charset="utf-8"><style>${css}</style></head><body>
      <div id="toasts"></div>
      <div id="ctx-ip-location"></div>
      <div id="modal-overlay" class="modal-overlay hidden"><div class="modal" role="dialog" aria-modal="true" aria-labelledby="modal-title">
        <div class="modal-head"><span id="modal-title" class="modal-title"></span><button id="modal-close" class="modal-close" aria-label="Close">×</button></div>
        <div id="modal-body" class="modal-body"></div>
      </div></div></body></html>`,
  });
  await cdp.evaluate(`(() => {
    window.fetch = () => { throw new Error('live network is disabled in the layout test'); };
    window.__geo = {
      calls: [],
      status: { configured: true, available: true, source: 'saved', path: '/data/GeoLite2-City.mmdb', databaseType: 'GeoLite2-City', buildTime: '2026-11-01T00:00:00Z' },
      location: { ip: '203.0.113.5', kind: 'public', found: true, country: 'United States', countryCode: 'US', region: 'California', regionCode: 'CA', city: 'Los Angeles', latitude: 34.05, longitude: -118.24, timezone: 'America/Los_Angeles' },
      lookupError: null,
      chooseError: null,
    };
    window.App = () => ({
      GeoIPStatus: async () => { window.__geo.calls.push('status'); return window.__geo.status; },
      LookupIPLocation: async ip => {
        window.__geo.calls.push(['lookup', ip]);
        if (window.__geo.lookupError) throw new Error(window.__geo.lookupError);
        return window.__geo.location;
      },
      ChooseGeoIPDatabase: async () => {
        window.__geo.calls.push('choose');
        if (window.__geo.chooseError) throw new Error(window.__geo.chooseError);
        return window.__geo.status;
      },
    });
    window.toast = (type, message) => window.__geo.calls.push(['toast', type, message]);
    window.esc = s => s == null ? '' : String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
  })()`);
  const mainSource = fs.readFileSync(path.resolve(__dirname, '../dist/main.js'), 'utf8');
  const start = mainSource.indexOf('// ── IP location lookup');
  const end = mainSource.indexOf('// ── End of IP location lookup');
  const panelStart = mainSource.indexOf('function openViewPanel(');
  const panelEnd = mainSource.indexOf('function hideModal()');
  assert.ok(start > 0 && end > start, 'geoip UI block must be present in main.js');
  assert.ok(panelStart > 0 && panelEnd > panelStart, 'openViewPanel must be present in main.js');
  await cdp.evaluate(mainSource.slice(panelStart, panelEnd));   // real modal class path
  await cdp.evaluate(fs.readFileSync(path.resolve(__dirname, '../dist/i18n.js'), 'utf8'));
  await cdp.evaluate(mainSource.slice(start, end));
  await cdp.evaluate('openGeoIPLookup("203.0.113.5:443")');
  await cdp.evaluate('new Promise(resolve => setTimeout(resolve, 60))');

  const desktop = await cdp.evaluate(`(() => {
    const content = document.getElementById('geoip-content');
    const modal = document.querySelector('.modal').getBoundingClientRect();
    return {
      title: document.getElementById('modal-title').textContent,
      ip: content.querySelector('.geoip-ip').textContent,
      text: content.textContent,
      columns: getComputedStyle(content.querySelector('.geoip-grid')).gridTemplateColumns.split(' ').length,
      buttons: [...content.querySelectorAll('button')].map(node => node.textContent),
      modalClass: document.querySelector('.modal').className,
      bodyClass: document.getElementById('modal-body').className,
      fits: modal.left >= 0 && modal.right <= innerWidth && document.documentElement.scrollWidth <= innerWidth,
      calls: window.__geo.calls,
    };
  })()`);
  assert.equal(desktop.title, 'IP Location');
  assert.equal(desktop.ip, '203.0.113.5');
  assert.match(desktop.text, /United States/);
  assert.match(desktop.text, /US/);
  assert.match(desktop.text, /California/);
  assert.match(desktop.text, /Los Angeles/);
  assert.match(desktop.text, /34\.05, -118\.24/);
  assert.match(desktop.text, /America\/Los_Angeles/);
  assert.match(desktop.text, /Database source/);
  assert.match(desktop.text, /Saved configuration/);
  assert.equal(desktop.columns, 2);
  assert.deepEqual(desktop.buttons, ['Retry', 'Change database']);
  assert.equal(desktop.fits, true);
  assert.match(desktop.modalClass, /geoip-modal/);
  assert.match(desktop.bodyClass, /geoip-modal-body/);
  assert.deepEqual(desktop.calls, ['status', ['lookup', '203.0.113.5']]);

  // Missing coordinates must render the unknown label, not 0,0.
  await cdp.evaluate(`(() => { window.__geo.location = { ip: '203.0.113.5', kind: 'public', found: true, country: 'United States', countryCode: 'US', city: 'Los Angeles' }; openGeoIPLookup('203.0.113.5:443'); })()`);
  await cdp.evaluate('new Promise(resolve => setTimeout(resolve, 60))');
  const unknown = await cdp.evaluate(`document.getElementById('geoip-content').textContent`);
  assert.match(unknown, /Coordinates/);
  assert.match(unknown, /Unknown/);

  await cdp.send('Emulation.setDeviceMetricsOverride', { width: 390, height: 844, deviceScaleFactor: 1, mobile: false });
  const narrow = await cdp.evaluate(`(async () => {
    await new Promise(resolve => setTimeout(resolve, 120));
    const content = document.getElementById('geoip-content');
    const modal = document.querySelector('.modal').getBoundingClientRect();
    return {
      columns: getComputedStyle(content.querySelector('.geoip-grid')).gridTemplateColumns.split(' ').length,
      rowColumns: getComputedStyle(content.querySelector('.geoip-row')).gridTemplateColumns.split(' ').length,
      fits: modal.left >= 0 && modal.right <= innerWidth && document.documentElement.scrollWidth <= innerWidth,
      metrics: { scrollWidth: document.documentElement.scrollWidth, innerWidth, left: modal.left, right: modal.right },
    };
  })()`);
  assert.equal(narrow.columns, 1);
  assert.equal(narrow.rowColumns, 1);
  assert.equal(narrow.fits, true, JSON.stringify(narrow.metrics));

  // Chinese locale: labels, unknown coordinates and actions are localized.
  await cdp.evaluate(`SliverI18n.setLanguage('zh-CN', { syncBackend: false })`);
  await cdp.evaluate('new Promise(resolve => setTimeout(resolve, 60))');
  const chinese = await cdp.evaluate(`(() => {
    const content = document.getElementById('geoip-content');
    return {
      title: document.getElementById('modal-title').textContent,
      text: content.textContent,
      buttons: [...content.querySelectorAll('button')].map(node => node.textContent),
    };
  })()`);
  assert.equal(chinese.title, 'IP 归属地');
  assert.match(chinese.text, /国家/);
  assert.match(chinese.text, /城市/);
  assert.match(chinese.text, /坐标/);
  assert.match(chinese.text, /时区/);
  assert.match(chinese.text, /未知/);
  assert.match(chinese.text, /数据库来源/);
  assert.match(chinese.text, /已保存配置/);
  assert.deepEqual(chinese.buttons, ['重试', '更改数据库']);

  // Private address: classified without a database, no lookup controls when unconfigured.
  await cdp.evaluate(`(() => {
    window.__geo.status = { configured: false, available: false, source: 'none' };
    window.__geo.lookupError = null;
    window.__geo.location = { ip: '10.0.0.7', kind: 'private', found: false };
    openGeoIPLookup('10.0.0.7:5150');
  })()`);
  await cdp.evaluate('new Promise(resolve => setTimeout(resolve, 60))');
  const privateResult = await cdp.evaluate(`(() => {
    const content = document.getElementById('geoip-content');
    return { text: content.textContent, buttons: [...content.querySelectorAll('button')].map(node => node.textContent) };
  })()`);
  assert.match(privateResult.text, /私有地址/);
  assert.match(privateResult.text, /无需数据库即可分类/);
  assert.deepEqual(privateResult.buttons, []);

  // Missing database: download/choose guidance with a Chinese Choose database action.
  await cdp.evaluate(`(() => {
    window.__geo.lookupError = 'No GeoIP database is configured. Choose a GeoLite2 City file.';
    window.__geo.location = null;
    openGeoIPLookup('203.0.113.5:443');
  })()`);
  await cdp.evaluate('new Promise(resolve => setTimeout(resolve, 60))');
  const missing = await cdp.evaluate(`(() => {
    const content = document.getElementById('geoip-content');
    return { text: content.textContent, buttons: [...content.querySelectorAll('button')].map(node => node.textContent) };
  })()`);
  assert.match(missing.text, /MaxMind/);
  assert.match(missing.text, /GeoLite2 City/);
  assert.match(missing.text, /\.mmdb/);
  assert.deepEqual(missing.buttons, ['选择数据库']);
  assert.equal(await cdp.evaluate('window.__geo.calls.some(call => Array.isArray(call) && call[0] === \'toast\')'), false);
});
