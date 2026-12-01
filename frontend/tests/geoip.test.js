'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const mainSource = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const start = mainSource.indexOf('// ── IP location lookup');
const end = mainSource.indexOf('// ── End of IP location lookup');
const geoipSource = mainSource.slice(start, end);
assert.ok(geoipSource.includes('function openGeoIPLookup'), 'geoip UI block must be present in main.js');

function esc(s) {
  return s == null ? '' : String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

class FakeElement {
  constructor(document, id = '') {
    this.ownerDocument = document;
    this.id = id;
    this.dataset = {};
    this.style = {};
    this.listeners = {};
    this.disabled = false;
    this.children = [];
    this._queries = {};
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
  click() { return this.listeners.click ? this.listeners.click({ target: this }) : undefined; }
  appendChild(child) { this.children.push(child); return child; }
  querySelector(selector) {
    if (!selector.startsWith('.')) return null;
    if (this._queries[selector]) return this._queries[selector];
    const wanted = selector.slice(1);
    for (const match of this._innerHTML.matchAll(/<([a-z]+)([^>]*)>/g)) {
      const classAttr = /class="([^"]*)"/.exec(match[2]);
      if (!classAttr || !classAttr[1].split(/\s+/).includes(wanted)) continue;
      const element = new FakeElement(this.ownerDocument);
      const idAttr = /id="([^"]+)"/.exec(match[2]);
      if (idAttr) { element.id = idAttr[1]; this.ownerDocument.register(element); }
      if (match[1] === 'button') {
        const text = new RegExp(`<button[^>]*class="[^"]*${wanted}[^"]*"[^>]*>([\\s\\S]*?)</button>`).exec(this._innerHTML);
        if (text) element.textContent = text[1].replace(/<[^>]*>/g, '');
      }
      this._queries[selector] = element;
      return element;
    }
    return null;
  }
  set innerHTML(value) {
    this._innerHTML = String(value);
    for (const match of this._innerHTML.matchAll(/id="([^"]+)"/g)) {
      this.ownerDocument.register(new FakeElement(this.ownerDocument, match[1]));
    }
    for (const match of this._innerHTML.matchAll(/<button[^>]*id="([^"]+)"[^>]*>([^<]*)<\/button>/g)) {
      const button = this.ownerDocument.getElementById(match[1]);
      if (button) button.textContent = match[2];
    }
    for (const match of this._innerHTML.matchAll(/<[^>]*id="([^"]+)"[^>]*class="([^"]*)"[^>]*>/g)) {
      const element = this.ownerDocument.getElementById(match[1]);
      if (element) match[2].split(/\s+/).filter(Boolean).forEach(name => element.classList.add(name));
    }
  }
  get innerHTML() { return this._innerHTML; }
  set textContent(value) { this._textContent = String(value); }
  get textContent() { return (this._textContent + this._innerHTML.replace(/<[^>]*>/g, ' ')).replace(/\s+/g, ' ').trim(); }
}

class FakeDocument {
  constructor() {
    this.elements = new Map();
    this.register(new FakeElement(this, 'modal-body'));
    this.register(new FakeElement(this, 'ctx-ip-location'));
  }
  register(element) {
    if (element.id) this.elements.set(element.id, element);
    return element;
  }
  getElementById(id) { return this.elements.get(id) || null; }
  createElement(tagName) { return new FakeElement(this, ''); }
}

function createHarness(app) {
  const document = new FakeDocument();
  const toasts = [];
  const context = vm.createContext({
    document,
    App: () => app,
    toast: (type, message) => toasts.push([type, message]),
    esc,
    openViewPanel: (id, title, markup) => { document.getElementById('modal-body').innerHTML = markup; },
  });
  vm.runInContext(geoipSource, context, { filename: 'frontend/dist/main.js#geoip' });
  return {
    document,
    toasts,
    content: () => document.getElementById('geoip-content'),
    run: expression => vm.runInContext(expression, context),
  };
}

const tick = () => new Promise(resolve => setImmediate(resolve));
const statusReady = { configured: true, available: true, source: 'saved', path: '/db/GeoLite2-City.mmdb', databaseType: 'GeoLite2-City', buildTime: '2026-11-01T00:00:00Z' };
const statusMissing = { configured: false, available: false, source: 'none' };

function location(overrides = {}) {
  return {
    ip: '203.0.113.9', kind: 'public', found: true,
    country: 'United States', countryCode: 'US', region: 'California', regionCode: 'CA',
    city: 'Los Angeles', latitude: 34.0522, longitude: -118.2437,
    timezone: 'America/Los_Angeles', ...overrides,
  };
}

test('remote addresses keep the exact IP for IPv4, IPv6, host:port and proxied HTTP beacons', async () => {
  const h = createHarness({});
  assert.equal(h.run("ipFromRemoteAddress('203.0.113.9:443')"), '203.0.113.9');
  assert.equal(h.run("ipFromRemoteAddress('[2001:db8::1]:8443')"), '2001:db8::1');
  assert.equal(h.run("ipFromRemoteAddress('2001:db8::1')"), '2001:db8::1');
  assert.equal(h.run("ipFromRemoteAddress('198.51.100.7')"), '198.51.100.7');
  assert.equal(h.run("ipFromRemoteAddress('tcp(10.0.0.4:5678)->203.0.113.7')"), '203.0.113.7');
  assert.equal(h.run("ipFromRemoteAddress('tcp([2001:db8::1]:443)->[2001:db8::2]:8443')"), '2001:db8::2');
  assert.equal(h.run("ipFromRemoteAddress('tcp(10.0.0.4:5678)->2001:db8::2')"), '2001:db8::2');
  assert.equal(h.run("ipFromRemoteAddress('[fe80::1%eth0]:443')"), 'fe80::1%eth0', 'zoned IPv6 keeps its zone for the backend');
  assert.equal(h.run("ipFromRemoteAddress('fe80::1%eth0')"), 'fe80::1%eth0');
  assert.equal(h.run("ipFromRemoteAddress('tcp(10.0.0.4:5678)->[fe80::1%eth0]:443')"), 'fe80::1%eth0');
  assert.equal(h.run("ipFromRemoteAddress('')"), '');
  assert.equal(h.run("ipFromRemoteAddress('   ')"), '');
  assert.equal(h.run("ipFromRemoteAddress('n/a')"), 'n/a');
  assert.equal(h.run("isGeoIPAddress('n/a')"), false);
  assert.equal(h.run("isGeoIPAddress('host.example:443')"), false);
  assert.equal(h.run("isGeoIPAddress('203.0.113.7')"), true);
  assert.equal(h.run("isGeoIPAddress('2001:db8::1')"), true);
  assert.equal(h.run("isGeoIPAddress('::ffff:192.0.2.1')"), true);
  assert.equal(h.run("isGeoIPAddress('fe80::1%eth0')"), true, 'scoped link-local IPv6 is a valid lookup target');
  assert.equal(h.run("isGeoIPAddress('::1%lo0')"), true);
  assert.equal(h.run("isGeoIPAddress('fe80::1%')"), false, 'empty zone is rejected');
  assert.equal(h.run("isGeoIPAddress('fe80::1%eth 0')"), false, 'zone must not contain spaces');
  assert.equal(h.run("isGeoIPAddress('fe80::1%eth0%1')"), false, 'only one zone suffix is allowed');
  assert.equal(h.run("isGeoIPAddress('192.0.2.1%eth0')"), false, 'IPv4 has no zone');
  assert.equal(h.run("isGeoIPAddress('fe80::1%eth0:443')"), false, 'unbracketed zone-with-port is invalid');
});

test('public lookup renders country, codes, coordinates and timezone with escaped values', async () => {
  const calls = [];
  const app = {
    GeoIPStatus: async () => statusReady,
    LookupIPLocation: async ip => {
      calls.push(ip);
      return location({ city: '<img src=x onerror=alert(1)>' });
    },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const html = h.content().innerHTML;
  assert.deepEqual(calls, ['203.0.113.9']);
  assert.match(html, /203\.0\.113\.9/);
  assert.match(html, /United States/);
  assert.match(html, /US/);
  assert.match(html, /California/);
  assert.match(html, /Los Angeles|&lt;img/);
  assert.match(html, /34\.0522, -118\.2437/);
  assert.match(html, /America\/Los_Angeles/);
  assert.match(html, /Time zone<\/span><span class="geoip-value geoip-mono">America\/Los_Angeles/, 'timezone uses the real DTO field');
  assert.ok(html.includes('&lt;img src=x onerror=alert(1)&gt;'), 'city name must be HTML-escaped');
  assert.ok(!html.includes('<img src=x'), 'city name must not inject markup');
  assert.ok(h.document.getElementById('geoip-choose-btn'), 'configured database offers Change database');
  assert.equal(h.document.getElementById('geoip-choose-btn').textContent, 'Change database');
  assert.ok(h.document.getElementById('geoip-retry-btn'), 'configured database offers Retry');
  assert.match(html, /GeoLite2-City/);
  assert.match(html, /2026-11-01T00:00:00Z/);
  assert.match(html, /Database source/);
  assert.match(html, /Saved configuration/);
});

test('environment-pinned database source is labeled in the modal', async () => {
  const app = {
    GeoIPStatus: async () => ({ ...statusReady, source: 'environment', path: '/env/GeoLite2-City.mmdb' }),
    LookupIPLocation: async ip => location({ ip }),
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const html = h.content().innerHTML;
  assert.match(html, /Database source/);
  assert.match(html, /Environment override/);
  assert.match(html, /\/env\/GeoLite2-City\.mmdb/);
  assert.ok(!html.includes('Saved configuration'), 'environment source must not be rendered as saved config');
});

test('private addresses are classified without requiring a database', async () => {
  let lookups = 0;
  const app = {
    GeoIPStatus: async () => statusMissing,
    LookupIPLocation: async ip => { lookups++; return { ip, kind: 'private', found: false }; },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('10.4.5.6:5151')");
  await tick();
  const html = h.content().innerHTML;
  assert.equal(lookups, 1);
  assert.match(html, /10\.4\.5\.6/);
  assert.match(html, /Private address/);
  assert.match(html, /classified without a database lookup/);
  assert.ok(!html.includes('Database not configured'));
  assert.ok(!h.document.getElementById('geoip-choose-btn'), 'no database button is required for private addresses');
});

test('missing database shows download and choose guidance', async () => {
  const app = {
    GeoIPStatus: async () => statusMissing,
    LookupIPLocation: async () => { throw new Error('No GeoIP database is configured. Choose a GeoLite2 City file.'); },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const html = h.content().innerHTML;
  assert.match(html, /GeoLite2 City/);
  assert.match(html, /DB-IP City Lite/);
  assert.match(html, /\.mmdb/);
  assert.ok(h.document.getElementById('geoip-choose-btn'));
  assert.equal(h.document.getElementById('geoip-choose-btn').textContent, 'Choose database');
});

test('corrupt configuration still shows the actionable diagnosis alongside setup guidance', async () => {
  const diagnosis = 'GeoIP configuration could not be read: parse /home/operator/.sliver-gui/geoip.json: unexpected end of JSON input. Remove or fix /home/operator/.sliver-gui/geoip.json, then choose the database again.';
  const app = {
    GeoIPStatus: async () => ({ configured: false, available: false, source: 'none', error: diagnosis }),
    LookupIPLocation: async () => { throw new Error(diagnosis); },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const html = h.content().innerHTML;
  assert.match(html, /GeoIP configuration could not be read/);
  assert.match(html, /Remove or fix/);
  assert.match(html, /role="alert"/);
  assert.match(html, /GeoLite2 City/);
  assert.equal(h.document.getElementById('geoip-choose-btn').textContent, 'Choose database');
});

test('DNS n/a remote addresses have no lookup entry and toast invalid on direct open', async () => {
  const h = createHarness({});
  assert.equal(h.run("ipFromRemoteAddress('n/a')"), 'n/a');
  h.run("openGeoIPLookup('n/a')");
  assert.deepEqual(h.toasts, [['err', 'Invalid IP address.']]);
  assert.equal(h.document.getElementById('geoip-content'), null, 'no modal is opened for a non-IP address');
});

test('broken database surfaces the backend diagnosis with both actions', async () => {
  const app = {
    GeoIPStatus: async () => ({ configured: true, available: false, source: 'saved', path: '/db/asn.mmdb', error: 'GeoIP database /db/asn.mmdb has type "GeoLite2-ASN", which is not a City, Country, or Enterprise database.' }),
    LookupIPLocation: async () => { throw new Error('unused'); },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const html = h.content().innerHTML;
  assert.match(html, /not a City, Country, or Enterprise database/);
  assert.match(html, /GeoLite2 City or DB-IP City Lite/);
  assert.equal(h.document.getElementById('geoip-choose-btn').textContent, 'Choose database');
  assert.equal(h.document.getElementById('geoip-retry-btn').textContent, 'Retry');
});

test('canceling the database picker is not reported as an error', async () => {
  const app = {
    GeoIPStatus: async () => statusMissing,
    LookupIPLocation: async () => { throw new Error('No GeoIP database is configured.'); },
    ChooseGeoIPDatabase: async () => { throw new Error('GeoIP database selection canceled'); },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const choose = h.document.getElementById('geoip-choose-btn');
  await choose.click();
  await tick();
  assert.equal(choose.disabled, false, 'button is re-enabled after cancel');
  assert.equal(h.document.getElementById('geoip-error').classList.contains('hidden'), true);
  assert.deepEqual(h.toasts, []);
});

test('environment override errors are displayed instead of mistaken for cancellation', async () => {
  const overrideError = 'SLIVER_GUI_GEOIP_DB 会覆盖已保存的 GeoIP 数据库，新选择不会生效。请移除该环境变量或将其指向所选文件。';
  const app = {
    GeoIPStatus: async () => ({ ...statusReady, source: 'environment' }),
    LookupIPLocation: async () => ({ found: false }),
    ChooseGeoIPDatabase: async () => { throw new Error(overrideError); },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const choose = h.document.getElementById('geoip-choose-btn');
  await choose.click();
  await tick();
  const error = h.document.getElementById('geoip-error');
  assert.equal(error.classList.contains('hidden'), false);
  assert.equal(error.textContent, overrideError);
  assert.equal(choose.disabled, false);
});

test('choosing a database retries the lookup and swaps to change/retry actions', async () => {
  let configured = false;
  let chooseCalls = 0;
  const lookups = [];
  const app = {
    GeoIPStatus: async () => configured ? statusReady : statusMissing,
    LookupIPLocation: async ip => {
      lookups.push(ip);
      if (!configured) throw new Error('No GeoIP database is configured.');
      return location({ ip });
    },
    ChooseGeoIPDatabase: async () => { chooseCalls++; configured = true; return statusReady; },
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9:443')");
  await tick();
  const choose = h.document.getElementById('geoip-choose-btn');
  await choose.click();
  await tick();
  assert.equal(chooseCalls, 1);
  assert.deepEqual(lookups, ['203.0.113.9', '203.0.113.9']);
  const html = h.content().innerHTML;
  assert.match(html, /United States/);
  assert.equal(h.document.getElementById('geoip-choose-btn').textContent, 'Change database');
  assert.equal(h.document.getElementById('geoip-retry-btn').textContent, 'Retry');
});

test('absent coordinates render unknown while real 0,0 coordinates render as numbers', async () => {
  let result = location({ latitude: undefined, longitude: undefined });
  const app = { GeoIPStatus: async () => statusReady, LookupIPLocation: async () => result };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9')");
  await tick();
  const unknown = h.content().innerHTML;
  assert.match(unknown, /Coordinates/);
  assert.match(unknown, /geoip-unknown">Unknown/);

  result = location({ ip: '198.51.100.8', latitude: 0, longitude: 0 });
  h.run("openGeoIPLookup('198.51.100.8:443')");
  await tick();
  const zero = h.content().innerHTML;
  assert.match(zero, /0, 0/);
  assert.ok(!/geoip-unknown">Unknown<\/span><\/div>\s*<div class="geoip-row">[^]*Time zone/.test(zero));
});

test('stale results cannot overwrite a closed or re-opened lookup', async () => {
  const pending = [];
  const app = {
    GeoIPStatus: () => new Promise(resolve => pending.push({ kind: 'status', resolve })),
    LookupIPLocation: ip => new Promise(resolve => pending.push({ kind: 'lookup', ip, resolve })),
  };
  const h = createHarness(app);
  h.run("openGeoIPLookup('203.0.113.9')");
  h.run('geoIPDismiss()');
  assert.equal(h.run('geoIPState'), null);
  h.run("openGeoIPLookup('198.51.100.20')");
  const secondSeq = h.content().dataset.geoipSeq;

  const firstStatus = pending.find(item => item.kind === 'status');
  firstStatus.resolve(statusMissing);
  const secondStatus = pending.filter(item => item.kind === 'status').at(-1);
  secondStatus.resolve(statusReady);
  await tick();
  const secondLookup = pending.find(item => item.kind === 'lookup' && item.ip === '198.51.100.20');
  assert.ok(secondLookup, 'second lookup must start after its status resolves');
  secondLookup.resolve(location({ ip: '198.51.100.20', country: 'Germany', countryCode: 'DE', city: 'Berlin' }));
  await tick();
  assert.match(h.content().innerHTML, /Germany/);
  assert.equal(h.content().dataset.geoipSeq, secondSeq);

  // The first, now-stale request resolves after the re-open. It must not render.
  const firstLookup = pending.find(item => item.kind === 'lookup' && item.ip === '203.0.113.9');
  assert.ok(firstLookup, 'stale lookup still settles');
  firstLookup.resolve(location({ country: 'STALE', city: 'STALE' }));
  await tick();
  const html = h.content().innerHTML;
  assert.match(html, /Germany/);
  assert.ok(!html.includes('STALE'), 'stale response must be ignored');
});

test('table lookup button keeps the exact IP and preserves row double-click', async () => {
  const document = new FakeDocument();
  const body = new FakeElement(document, 'agents-body');
  document.register(body);
  const panels = [];
  const geoLookups = [];
  let interactions = 0;
  const rowObj = { id: 'a1', remoteAddress: '[2001:db8::1]:443', hostname: 'host', username: 'user', os: 'linux', arch: 'amd64', pid: 7, transport: 'mtls', lastCheckin: 'now' };
  const context = vm.createContext({
    document, esc,
    visibleAgentNodes: () => [
      { kind: 'session', obj: rowObj },
      { kind: 'session', obj: { ...rowObj, id: 'a2', remoteAddress: '' } },
      { kind: 'beacon', obj: { ...rowObj, id: 'a3', remoteAddress: 'tcp(10.0.0.4:5678)->203.0.113.7' } },
      { kind: 'session', obj: { ...rowObj, id: 'a4', remoteAddress: 'n/a', transport: 'dns' } },
      { kind: 'session', obj: { ...rowObj, id: 'a5', remoteAddress: '[fe80::1%eth0]:443' } },
    ],
    userCell: () => '<td></td>',
    isPrivileged: () => false,
    openInteract: () => { interactions++; },
    showCtx: () => {},
    openViewPanel: (id, title, markup) => panels.push({ id, title, markup }),
    App: () => ({
      GeoIPStatus: async () => statusMissing,
      LookupIPLocation: async ip => {
        geoLookups.push(ip);
        if (ip.startsWith('fe80:')) return { ip: ip.split('%')[0], kind: 'link-local', found: false };
        if (ip === '2001:db8::1') return { ip, found: true, country: 'Germany', city: 'Berlin' };
        if (ip === '203.0.113.7') return { ip, found: true, country: 'United States', city: 'Ashburn' };
        throw new Error('not configured');
      },
    }),
    toast: () => {},
  });
  const renderSource = mainSource.slice(mainSource.indexOf('function renderTable()'), mainSource.indexOf('// ── View toggle'));
  vm.runInContext(geoipSource, context, { filename: 'frontend/dist/main.js#geoip' });
  vm.runInContext(renderSource, context, { filename: 'frontend/dist/main.js#renderTable' });
  vm.runInContext('renderTable()', context);

  assert.ok(body.children[0].innerHTML.includes('geoip-lookup-btn'));
  assert.ok(body.children[0].innerHTML.includes('2001:db8::1'));
  assert.equal(body.children[1].querySelector('.geoip-lookup-btn'), null, 'agents without a remote address have no lookup button');
  assert.ok(body.children[2].innerHTML.includes('203.0.113.7'), 'proxied HTTP beacons display the forwarded IP');
  assert.equal(body.children[3].querySelector('.geoip-lookup-btn'), null, 'DNS n/a has no lookup entry');
  assert.ok(body.children[3].innerHTML.includes('n/a'));
  assert.ok(body.children[4].innerHTML.includes('geoip-lookup-btn'), 'zoned link-local IPv6 has a lookup entry');
  assert.ok(body.children[4].innerHTML.includes('fe80::1%eth0'), 'the table keeps the scoped address intact');

  let stopped = false;
  body.children[0].querySelector('.geoip-lookup-btn').listeners.click({ stopPropagation: () => { stopped = true; } });
  assert.equal(stopped, false, 'plain click must bubble so document menus close');
  await tick();
  assert.deepEqual(panels.map(panel => panel.id), ['_geoip']);
  assert.equal(panels[0].title, 'IP Location');
  assert.match(panels[0].markup, /2001:db8::1/);

  body.children[2].querySelector('.geoip-lookup-btn').listeners.click({ stopPropagation: () => { stopped = true; } });
  await tick();
  assert.match(panels[1].markup, /203\.0\.113\.7/);

  body.children[4].querySelector('.geoip-lookup-btn').listeners.click({ stopPropagation: () => { stopped = true; } });
  await tick();
  assert.match(panels[2].markup, /fe80::1%eth0/, 'the zoned address reaches the backend unchanged');

  let dblStopped = false;
  body.children[0].querySelector('.geoip-lookup-btn').listeners.dblclick({ stopPropagation: () => { dblStopped = true; } });
  assert.equal(dblStopped, true, 'button double-click stays off the row');
  body.children[0].listeners.dblclick();
  assert.equal(interactions, 1, 'row double-click still opens the interaction console');

  await new Promise(resolve => setTimeout(resolve, 80));
  const rows = body.children.slice(-5);
  assert.equal(rows[0].querySelector('.geoip-loc-btn').textContent, 'Germany · Berlin');
  assert.equal(rows[2].querySelector('.geoip-loc-btn').textContent, 'United States · Ashburn', 'proxy row uses forwarded IP location');
  assert.equal(rows[4].querySelector('.geoip-loc-btn').textContent, 'Link-local address');
  assert.equal(rows[1].querySelector('.geoip-loc-btn'), null, 'missing remote IP has no location action');
  assert.equal(rows[3].querySelector('.geoip-loc-btn'), null, 'DNS n/a has no location action');
  const lookupsBeforeRefresh = geoLookups.length;
  vm.runInContext('renderTable()', context);
  await tick();
  assert.equal(geoLookups.length, lookupsBeforeRefresh, 'cached IPs are not queried again on refresh');
  rows[0].querySelector('.geoip-loc-btn').listeners.click();
  await tick();
  assert.equal(panels.at(-1).title, 'IP Location');
  assert.match(panels.at(-1).markup, /2001:db8::1/);
});

test('context menu item and Chinese strings are wired for IP location', () => {
  const html = fs.readFileSync(path.join(__dirname, '../dist/index.html'), 'utf8');
  const i18n = fs.readFileSync(path.join(__dirname, '../dist/i18n.js'), 'utf8');
  assert.match(html, /id="ctx-ip-location"[^>]*>IP Location</);
  assert.match(mainSource, /getElementById\('ctx-ip-location'\)\.addEventListener\('click'/);
  assert.match(i18n, /'IP Location': 'IP 归属地'/);
  assert.match(i18n, /'Private address': '私有地址'/);
  assert.match(i18n, /'Choose database': '选择数据库'/);
  assert.match(i18n, /'Coordinates': '坐标'/);
  assert.match(i18n, /'Database source': '数据库来源'/);
  assert.match(i18n, /'Environment override': '环境变量覆盖'/);
  assert.match(i18n, /'Saved configuration': '已保存配置'/);
});
