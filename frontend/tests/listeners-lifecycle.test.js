'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const ListenersUI = require('../dist/listeners.js');

function deferred() {
  let resolve, reject;
  const promise = new Promise((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}
async function settle() {
  for (let index = 0; index < 8; index++) await Promise.resolve();
  await new Promise(resolve => setImmediate(resolve));
}

class FakeClassList {
  constructor(owner) { this.owner = owner; this.values = new Set(); }
  contains(name) { return this.values.has(name); }
  add(name) { this.values.add(name); this.owner.document.notify(); }
  remove(name) { this.values.delete(name); this.owner.document.notify(); }
  toggle(name, force) { if (force) this.add(name); else this.remove(name); }
}

class FakeElement {
  constructor(tag, document) {
    this.tagName = tag.toUpperCase();
    this.document = document;
    this.id = ''; this.name = ''; this.type = tag === 'button' ? 'button' : tag === 'select' ? 'select' : 'text';
    this.value = ''; this.checked = false; this.disabled = false; this.hidden = false;
    this.textContent = ''; this.dataset = {}; this.attributes = {}; this.listeners = {};
    this.childNodes = []; this.parentNode = null; this.isConnected = true;
    this.classList = new FakeClassList(this);
    if (tag === 'form') this.elements = Object.create(null);
  }
  addEventListener(type, listener) { this.listeners[type] = listener; }
  setAttribute(name, value) { this.attributes[name] = String(value); }
  getAttribute(name) { return this.attributes[name]; }
  focus() {}
  appendChild(child) { child.parentNode = this; this.childNodes.push(child); }
  set innerHTML(value) { this._innerHTML = String(value); this.document.parseInto(this, this._innerHTML); }
  get innerHTML() { return this._innerHTML || ''; }
  matches(selector) {
    if (selector === 'button' || selector === 'form') return this.tagName === selector.toUpperCase();
    if (selector === '.modal-body') return this.classList.contains('modal-body');
    let match = /^\[data-lis-action="([^"]+)"\]$/.exec(selector);
    if (match) return this.dataset.lisAction === match[1];
    match = /^\[data-job-id="([^"]+)"\]$/.exec(selector);
    if (match) return this.dataset.jobId === match[1];
    if (selector === '[data-lis-action]') return this.dataset.lisAction !== undefined;
    if (selector === '[data-lis-error]') return this.dataset.lisError !== undefined;
    if (selector === '[data-lis-field]') return this.dataset.lisField !== undefined;
    return false;
  }
  closest(selector) {
    let current = this;
    while (current) { if (current.matches(selector)) return current; current = current.parentNode; }
    return selector === '.modal-body' ? { classList: { add() {} } } : null;
  }
  querySelectorAll(selector) {
    const matches = [];
    const visit = node => {
      for (const child of node.childNodes) { if (child.matches(selector)) matches.push(child); visit(child); }
    };
    visit(this);
    return matches;
  }
  querySelector(selector) { return this.querySelectorAll(selector)[0] || null; }
}

class FakeDocument {
  constructor() {
    this.ids = Object.create(null);
    this.observers = new Set();
    this.hidden = true;
    this.overlay = new FakeElement('div', this);
    this.overlay.id = 'modal-overlay';
    this.overlay.classList.add('hidden');
    this.ids['modal-overlay'] = this.overlay;
  }
  notify() { for (const observer of [...this.observers]) observer.callback(); }
  getElementById(id) { return this.ids[id] || null; }
  disconnect(node) {
    node.isConnected = false;
    if (node.id && this.ids[node.id] === node) delete this.ids[node.id];
    for (const child of node.childNodes) this.disconnect(child);
  }
  install(markup) {
    if (this.root) this.disconnect(this.root);
    this.ids = Object.create(null);
    this.ids['modal-overlay'] = this.overlay;
    this.root = new FakeElement('body', this);
    this.parseInto(this.root, markup);
    this.overlay.classList.remove('hidden');
    return this.getElementById('lis-page');
  }
  parseInto(root, markup) {
    for (const child of root.childNodes) this.disconnect(child);
    root.childNodes = [];
    const stack = [root];
    const created = [];
    const tokens = String(markup).match(/<\/?[a-zA-Z][^>]*>/g) || [];
    const voidTags = new Set(['input', 'br', 'hr', 'img', 'meta', 'link']);
    for (const token of tokens) {
      const match = /^<(\/)?([a-zA-Z0-9]+)([^>]*)>$/.exec(token);
      if (!match) continue;
      if (match[1]) { if (stack.length > 1) stack.pop(); continue; }
      const tag = match[2].toLowerCase();
      const element = new FakeElement(tag, this);
      const attributes = match[3];
      for (const attribute of attributes.matchAll(/([:\w-]+)(?:="([^"]*)")?/g)) {
        const name = attribute[1], value = attribute[2] || '';
        if (name === 'id') { element.id = value; this.ids[value] = element; }
        else if (name === 'name') element.name = value;
        else if (name === 'type') element.type = value;
        else if (name === 'value') element.value = value;
        else if (name === 'hidden') element.hidden = true;
        else if (name === 'disabled') element.disabled = true;
        else if (name === 'class') value.split(/\s+/).filter(Boolean).forEach(item => element.classList.values.add(item));
        else if (name === 'data-lis-action') element.dataset.lisAction = value;
        else if (name === 'data-lis-error') element.dataset.lisError = value;
        else if (name === 'data-lis-field') element.dataset.lisField = value;
        else if (name === 'data-job-id') element.dataset.jobId = value;
        else if (name.startsWith('aria-') || name === 'title') element.attributes[name] = value;
      }
      stack[stack.length - 1].appendChild(element);
      created.push(element);
      if (!voidTags.has(tag)) stack.push(element);
    }
    for (const element of created) {
      if (!element.name) continue;
      const form = element.closest('form');
      if (form) form.elements[element.name] = element;
    }
  }
}

function createHarness(t, app, confirmImplementation = async () => true) {
  const document = new FakeDocument();
  class FakeMutationObserver {
    constructor(callback) { this.callback = callback; }
    observe() { document.observers.add(this); }
    disconnect() { document.observers.delete(this); }
  }
  const toasts = [];
  const confirmations = [];
  const keys = ['document', 'MutationObserver', 'openViewPanel', 'App', 'toast', 'uiConfirm'];
  const previous = Object.fromEntries(keys.map(key => [key, global[key]]));
  Object.assign(global, {
    document, MutationObserver: FakeMutationObserver, App: () => app,
    openViewPanel(_id, _title, markup) { return document.install(markup); },
    toast(type, message) { toasts.push({ type, message }); },
    uiConfirm(message, options) { confirmations.push({ message, options }); return confirmImplementation(message, options); },
  });
  t.after(() => { for (const key of keys) { if (previous[key] === undefined) delete global[key]; else global[key] = previous[key]; } });
  return {
    document, toasts, confirmations,
    page: () => document.getElementById('lis-page'),
    click(element) { const page = document.getElementById('lis-page'); page.listeners.click({ target: element }); },
    change(element) { const page = document.getElementById('lis-page'); page.listeners.change({ type: 'change', target: element }); },
    submit(form) { const page = document.getElementById('lis-page'); page.listeners.submit({ target: form, preventDefault() {} }); },
    hide() { document.overlay.classList.add('hidden'); },
  };
}

test('late job inventory cannot cross close or reopen boundaries', async t => {
  const first = deferred(), second = deferred();
  let calls = 0;
  const harness = createHarness(t, { ListJobs: () => (++calls === 1 ? first.promise : second.promise) });
  const openFirst = ListenersUI.open();
  const openSecond = ListenersUI.open();
  first.resolve([{ id: 1, name: 'old-listener', protocol: 'mtls', port: 8888 }]);
  await openFirst;
  await settle();
  assert.doesNotMatch(harness.document.getElementById('lis-jobs-body').innerHTML, /old-listener/);
  second.resolve([{ id: 2, name: 'new-listener', protocol: 'https', port: 443 }]);
  await openSecond;
  await settle();
  assert.match(harness.document.getElementById('lis-jobs-body').innerHTML, /new-listener/);
  assert.doesNotMatch(harness.document.getElementById('lis-jobs-body').innerHTML, /old-listener/);
});

test('late profile results cannot cross create-dialog close and reopen', async t => {
  const first = deferred(), second = deferred();
  let profiles = 0;
  const harness = createHarness(t, {
    ListJobs: async () => [], ListImplantProfiles: () => (++profiles === 1 ? first.promise : second.promise),
  });
  await ListenersUI.open();
  harness.click(harness.page().querySelector('[data-lis-action="new"]'));
  harness.click(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="close-create"]'));
  harness.click(harness.page().querySelector('[data-lis-action="new"]'));
  const kind = harness.document.getElementById('lis-kind');
  kind.value = 'stage'; harness.change(kind);
  first.resolve([{ name: 'old-profile' }]);
  await settle();
  assert.doesNotMatch(harness.document.getElementById('lis-create-root').innerHTML, /old-profile/);
  second.resolve([{ name: 'new-profile' }]);
  await settle();
  assert.match(harness.document.getElementById('lis-create-root').innerHTML, /new-profile/);
  assert.doesNotMatch(harness.document.getElementById('lis-create-root').innerHTML, /old-profile/);
});

test('late start completion has no toast or refresh after the page closes', async t => {
  const starting = deferred();
  let jobCalls = 0;
  const requests = [];
  const harness = createHarness(t, {
    ListJobs: async () => { jobCalls++; return []; }, ListImplantProfiles: async () => [],
    StartListener: request => { requests.push(request); return starting.promise; },
  });
  await ListenersUI.open();
  harness.click(harness.page().querySelector('[data-lis-action="new"]'));
  await settle();
  harness.submit(harness.document.getElementById('lis-create-form'));
  assert.deepEqual(requests, [{ kind: 'mtls', host: '0.0.0.0', port: 8888 }]);
  harness.hide();
  starting.resolve({ job: { id: 42 } });
  await settle();
  assert.equal(harness.toasts.length, 0);
  assert.equal(jobCalls, 1);
});

test('single stop submits only the freshly reviewed requested ID', async t => {
  const review = deferred(), confirmation = deferred();
  let listCalls = 0;
  const stopped = [];
  const harness = createHarness(t, {
    ListJobs: () => {
      listCalls++;
      if (listCalls === 1) return Promise.resolve([{ id: 1, protocol: 'mtls' }, { id: 2, protocol: 'dns' }]);
      if (listCalls === 2) return review.promise;
      return Promise.resolve([]);
    },
    StopJobs: async ids => { stopped.push(ids); },
  }, () => confirmation.promise);
  await ListenersUI.open();
  harness.click(harness.page().querySelector('[data-job-id="2"]'));
  review.resolve([{ id: 2, protocol: 'dns' }, { id: 3, protocol: 'http' }]);
  await settle();
  assert.equal(harness.confirmations.length, 1);
  assert.match(harness.confirmations[0].message, /Stop jobs #2\?/);
  assert.doesNotMatch(harness.confirmations[0].message, /#3/);
  confirmation.resolve(true);
  await settle();
  assert.deepEqual(stopped, [[2]]);
});

test('stop all freezes and submits exactly the reviewed current set', async t => {
  let listCalls = 0;
  const stopped = [];
  const harness = createHarness(t, {
    ListJobs: async () => {
      listCalls++;
      if (listCalls === 1) return [{ id: 1 }, { id: 2 }];
      if (listCalls === 2) return [{ id: 4 }, { id: 2 }, { id: 3 }];
      return [];
    },
    StopJobs: async ids => { stopped.push(ids); },
  });
  await ListenersUI.open();
  harness.click(harness.document.getElementById('lis-stop-all'));
  await settle();
  assert.match(harness.confirmations[0].message, /#2, #3, #4/);
  assert.deepEqual(stopped, [[2, 3, 4]]);
});

test('late stop completion has no success toast after close', async t => {
  const stopping = deferred();
  let listCalls = 0;
  const harness = createHarness(t, {
    ListJobs: async () => { listCalls++; return [{ id: 7 }]; },
    StopJobs: () => stopping.promise,
  });
  await ListenersUI.open();
  harness.click(harness.document.getElementById('lis-stop-all'));
  await settle();
  harness.hide();
  stopping.resolve();
  await settle();
  assert.equal(harness.toasts.length, 0);
  assert.equal(listCalls, 2);
});

test('stage cannot start after a successful profile load then retry failure, and recovers on retry', async t => {
  let profileCalls = 0, startCalls = 0;
  const harness = createHarness(t, {
    ListJobs: async () => [],
    ListImplantProfiles: async () => {
      profileCalls++;
      if (profileCalls === 1) return [{ name: 'initial-profile' }];
      if (profileCalls === 2) throw new Error('inventory unavailable');
      return [{ name: 'recovered-profile' }];
    },
    StartListener: async () => { startCalls++; return { job: { id: 1 } }; },
  });
  await ListenersUI.open();
  harness.click(harness.page().querySelector('[data-lis-action="new"]'));
  const kind = harness.document.getElementById('lis-kind');
  kind.value = 'stage'; harness.change(kind);
  await settle();
  assert.equal(harness.document.getElementById('lis-profileName').value, 'initial-profile');
  assert.equal(harness.document.getElementById('lis-start').disabled, false);

  harness.click(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="retry-profiles"]'));
  await settle();
  assert.equal(profileCalls, 2);
  assert.equal(harness.document.getElementById('lis-profileName').value, '');
  assert.equal(harness.document.getElementById('lis-profileName-error').textContent, 'Reload implant profiles before starting a TCP stage.');
  assert.equal(harness.document.getElementById('lis-start').disabled, true);
  harness.submit(harness.document.getElementById('lis-create-form'));
  await settle();
  assert.equal(startCalls, 0);

  harness.click(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="retry-profiles"]'));
  await settle();
  assert.equal(profileCalls, 3);
  assert.equal(harness.document.getElementById('lis-profileName').value, 'recovered-profile');
  assert.equal(harness.document.getElementById('lis-start').disabled, false);
});

test('failed HTTPS start clears the consumed certificate selection and retry uses a fresh token', async t => {
  const requests = [];
  let certificateCalls = 0;
  const harness = createHarness(t, {
    ListJobs: async () => [], ListImplantProfiles: async () => [], ListWebsites: async () => [],
    ChooseCertificatePair: async () => {
      certificateCalls++;
      return { token: `token-${certificateCalls}`, certificateName: `cert-${certificateCalls}.pem`, keyName: `key-${certificateCalls}.pem` };
    },
    StartListener: async request => {
      requests.push(request);
      if (requests.length === 1) throw new Error('port already in use');
      return { job: { id: 55 } };
    },
  });
  await ListenersUI.open();
  harness.click(harness.page().querySelector('[data-lis-action="new"]'));
  const kind = harness.document.getElementById('lis-kind');
  kind.value = 'https'; harness.change(kind);
  await settle();
  harness.click(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="choose-certificate"]'));
  await settle();
  assert.match(harness.document.getElementById('lis-create-root').innerHTML, /cert-1\.pem/);
  harness.submit(harness.document.getElementById('lis-create-form'));
  await settle();
  assert.equal(requests.length, 1);
  assert.equal(requests[0].certificateToken, 'token-1');
  assert.match(harness.document.getElementById('lis-form-error').textContent, /port already in use/);
  assert.equal(harness.document.getElementById('lis-certificateToken-error').textContent, 'The previous certificate selection was cleared. Choose the pair again before retrying.');
  assert.match(harness.document.getElementById('lis-create-root').innerHTML, /Optional PEM certificate and private key/);
  assert.doesNotMatch(harness.document.getElementById('lis-create-root').innerHTML, /cert-1\.pem/);

  harness.click(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="choose-certificate"]'));
  await settle();
  harness.submit(harness.document.getElementById('lis-create-form'));
  await settle();
  assert.deepEqual(requests.map(request => request.certificateToken), ['token-1', 'token-2']);
});

test('ACME enable and disable refresh domain and certificate descriptions with ARIA references', async t => {
  const harness = createHarness(t, {
    ListJobs: async () => [], ListImplantProfiles: async () => [], ListWebsites: async () => [],
  });
  await ListenersUI.open();
  harness.click(harness.page().querySelector('[data-lis-action="new"]'));
  const kind = harness.document.getElementById('lis-kind');
  kind.value = 'https'; harness.change(kind);
  await settle();
  let acme = harness.document.getElementById('lis-acme');
  acme.checked = true; harness.change(acme);
  assert.match(harness.document.getElementById('lis-create-root').innerHTML, /Required for ACME issuance\./);
  assert.match(harness.document.getElementById('lis-create-root').innerHTML, /Disabled while ACME is enabled/);
  assert.match(harness.document.getElementById('lis-domain').getAttribute('aria-describedby'), /lis-domain-description/);
  assert.equal(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="choose-certificate"]').disabled, true);

  acme = harness.document.getElementById('lis-acme');
  acme.checked = false; harness.change(acme);
  assert.doesNotMatch(harness.document.getElementById('lis-create-root').innerHTML, /Required for ACME issuance\./);
  assert.doesNotMatch(harness.document.getElementById('lis-create-root').innerHTML, /Disabled while ACME is enabled/);
  assert.match(harness.document.getElementById('lis-create-root').innerHTML, /Optional PEM certificate and private key/);
  assert.equal(harness.document.getElementById('lis-domain').getAttribute('aria-describedby'), 'lis-domain-error');
  assert.equal(harness.document.getElementById('lis-create-form').querySelector('[data-lis-action="choose-certificate"]').disabled, false);
});

test('real Job names drive protocol labels and host uses domains or All interfaces', async t => {
  const jobs = [
    { id: 1, name: 'mtls', protocol: 'tcp', domains: [], host: '192.0.2.1', address: '192.0.2.2:8888' },
    { id: 2, name: 'http', protocol: 'tcp', domains: [' c2.example.com ', '', 'fallback.example.net'] },
    { id: 3, name: 'https', protocol: 'tcp', domains: [] },
    { id: 4, name: 'dns', protocol: 'udp', domains: ['dns.example.com'] },
    { id: 5, name: 'wg', protocol: 'udp', domains: [] },
    { id: 6, name: 'wireguard', protocol: 'udp', domains: [] },
    { id: 7, name: 'tcp', protocol: 'tcp', domains: [] },
    { id: 8, name: 'stage-listener', protocol: 'tcp', domains: [] },
    { id: 9, name: 'custom-stage', protocol: 'tcp', profileName: 'full-profile', domains: [] },
    { id: 10, name: 'custom-c2', protocol: 'tcp', domains: [] },
    { id: 11, name: 'custom-c2', protocol: 'udp', domains: [] },
  ];
  const harness = createHarness(t, { ListJobs: async () => jobs });
  await ListenersUI.open();
  const body = harness.document.getElementById('lis-jobs-body').innerHTML;
  const rows = body.split('</tr>').filter(row => row.includes('data-job-id'));
  assert.deepEqual(rows.map(row => /lis-protocol" data-no-i18n>([^<]*)</.exec(row)[1]), [
    'mTLS', 'HTTP', 'HTTPS', 'DNS', 'WG', 'WG', 'TCP stage', 'TCP stage', 'TCP stage', 'TCP', 'UDP',
  ]);
  assert.match(rows[0], /<td title="All interfaces">All interfaces<\/td>/);
  assert.match(rows[1], /c2\.example\.com, fallback\.example\.net/);
  assert.doesNotMatch(body, /192\.0\.2\.[12]/);
});
