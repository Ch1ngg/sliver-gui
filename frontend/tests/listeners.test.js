'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const ListenersUI = require('../dist/listeners.js');

test('reference defaults and protocol order cover all six listener kinds', () => {
  assert.deepEqual(ListenersUI.protocols.map(item => item.kind), ['mtls', 'wireguard', 'dns', 'http', 'https', 'stage']);
  const expectedPorts = { mtls: 8888, wireguard: 53, dns: 53, http: 80, https: 443, stage: 8443 };
  for (const [kind, port] of Object.entries(expectedPorts)) {
    const draft = ListenersUI.defaults(kind, 'profile-a');
    assert.equal(draft.host, '0.0.0.0');
    assert.equal(draft.port, port);
    assert.equal(draft.tunnelIp, '100.64.0.1');
    assert.equal(draft.tcpCommsPort, 8888);
    assert.equal(draft.keyExchangePort, 1337);
    assert.equal(draft.canaries, true);
    assert.equal(draft.enforceOtp, true);
    assert.equal(draft.longPollTimeoutSeconds, 1);
    assert.equal(draft.longPollJitterSeconds, 2);
    assert.equal(draft.randomizeJarm, kind === 'https');
    assert.equal(draft.profileName, 'profile-a');
    assert.equal(draft.compression, 'none');
  }
  assert.notEqual(ListenersUI.defaults(), ListenersUI.defaults());
});

test('mTLS, WireGuard and DNS requests use only real unified DTO fields', () => {
  assert.deepEqual(ListenersUI.buildRequest({ ...ListenersUI.defaults('mtls'), host: ' 127.0.0.1 ' }), {
    kind: 'mtls', host: '127.0.0.1', port: 8888,
  });
  const wireguard = ListenersUI.defaults('wireguard');
  Object.assign(wireguard, { host: ' 0.0.0.0 ', port: 5353, tunnelIp: ' 100.64.0.8 ', tcpCommsPort: 8889, keyExchangePort: 1338 });
  assert.deepEqual(ListenersUI.buildRequest(wireguard), {
    kind: 'wireguard', host: '0.0.0.0', port: 5353, tunnelIp: '100.64.0.8', tcpCommsPort: 8889, keyExchangePort: 1338,
  });
  const dns = ListenersUI.defaults('dns');
  Object.assign(dns, { domains: ' one.example, two.example.\nthree.example ', canaries: false, enforceOtp: false });
  assert.deepEqual(ListenersUI.buildRequest(dns), {
    kind: 'dns', host: '0.0.0.0', port: 53, domains: 'one.example, two.example., three.example', canaries: false, enforceOtp: false,
  });
});

test('HTTP and HTTPS requests include website, OTP, long-poll, ACME, JARM and opaque token', () => {
  const http = ListenersUI.defaults('http');
  Object.assign(http, { domain: ' c2.example. ', website: 'landing', enforceOtp: false, longPollTimeoutSeconds: 0, longPollJitterSeconds: 9, acme: true, randomizeJarm: true, certificateToken: 'must-not-leak' });
  assert.deepEqual(ListenersUI.buildRequest(http), {
    kind: 'http', host: '0.0.0.0', port: 80, domain: 'c2.example', website: 'landing', enforceOtp: false,
    longPollTimeoutSeconds: 0, longPollJitterSeconds: 9, acme: false, randomizeJarm: false, certificateToken: '',
  });
  const https = ListenersUI.defaults('https');
  Object.assign(https, { domain: 'tls.example.', website: 'safe', acme: true, randomizeJarm: false, certificateToken: 'opaque-capability' });
  assert.deepEqual(ListenersUI.buildRequest(https), {
    kind: 'https', host: '0.0.0.0', port: 443, domain: 'tls.example', website: 'safe', enforceOtp: true,
    longPollTimeoutSeconds: 1, longPollJitterSeconds: 2, acme: true, randomizeJarm: false, certificateToken: 'opaque-capability',
  });
});

test('stage request preserves compression and exact AES/RC4 byte strings', () => {
  const stage = ListenersUI.defaults('stage', ' full-profile ');
  Object.assign(stage, { compression: 'deflate', aesKey: '十六字节密钥十六字节密钥', aesIv: '', rc4Key: '' });
  assert.deepEqual(ListenersUI.buildRequest(stage), {
    kind: 'stage', host: '0.0.0.0', port: 8443, profileName: 'full-profile', compression: 'deflate',
    aesKey: '十六字节密钥十六字节密钥', aesIv: '', rc4Key: '',
  });
  stage.aesKey = ''; stage.rc4Key = 'rc4-secret'; stage.compression = 'gzip';
  assert.equal(ListenersUI.buildRequest(stage).rc4Key, 'rc4-secret');
  assert.equal(ListenersUI.buildRequest(stage).compression, 'gzip');
});

test('validation covers ports, WG addressing, DNS names and HTTP duration/ACME rules', () => {
  assert.deepEqual(ListenersUI.validate(ListenersUI.defaults('mtls')), {});
  const mtls = ListenersUI.defaults('mtls');
  mtls.host = 'bad\u0000host'; mtls.port = 65536;
  assert.ok(ListenersUI.validate(mtls).host);
  assert.ok(ListenersUI.validate(mtls).port);
  const wg = ListenersUI.defaults('wireguard');
  wg.tunnelIp = '100.64.0.999'; wg.keyExchangePort = wg.tcpCommsPort;
  assert.ok(ListenersUI.validate(wg).tunnelIp);
  assert.ok(ListenersUI.validate(wg).keyExchangePort);
  for (const address of ['100.064.0.1', '01.2.3.4', '1.02.3.4', '1.2.3.04', '00.0.0.0']) {
    wg.tunnelIp = address;
    assert.ok(ListenersUI.validate(wg).tunnelIp, address);
  }
  for (const address of ['0.0.0.0', '100.64.0.1', '255.255.255.255']) {
    wg.tunnelIp = address;
    assert.equal(ListenersUI.validate(wg).tunnelIp, undefined, address);
  }
  const dns = ListenersUI.defaults('dns');
  assert.ok(ListenersUI.validate(dns).domains);
  dns.domains = 'good.example, bad_domain.example';
  assert.ok(ListenersUI.validate(dns).domains);
  dns.domains = 'good.example, other.example.';
  assert.deepEqual(ListenersUI.validate(dns), {});
  const http = ListenersUI.defaults('http');
  http.longPollTimeoutSeconds = -1; http.longPollJitterSeconds = 9223372037;
  assert.ok(ListenersUI.validate(http).longPollTimeoutSeconds);
  assert.ok(ListenersUI.validate(http).longPollJitterSeconds);
  http.longPollTimeoutSeconds = 0; http.longPollJitterSeconds = 0;
  http.website = 'removed';
  assert.ok(ListenersUI.validate(http, { websiteStatus: 'ready', websiteNames: ['current'] }).website);
  const https = ListenersUI.defaults('https');
  https.acme = true;
  assert.equal(ListenersUI.validate(https).domain, 'ACME requires a domain name.');
  https.domain = 'tls.example'; https.certificateToken = 'token';
  assert.ok(ListenersUI.validate(https).certificateToken);
});

test('stage validation requires current profile and enforces UTF-8 key sizes and exclusivity', () => {
  const stage = ListenersUI.defaults('stage');
  assert.ok(ListenersUI.validate(stage, { profileStatus: 'ready', profileNames: ['one'] }).profileName);
  stage.profileName = 'removed';
  assert.ok(ListenersUI.validate(stage, { profileStatus: 'ready', profileNames: ['one'] }).profileName);
  stage.profileName = 'one';
  assert.deepEqual(ListenersUI.validate(stage, { profileStatus: 'ready', profileNames: ['one'] }), {});
  assert.equal(ListenersUI.validate(stage, { profileStatus: 'loading', profileNames: ['one'] }).profileName, 'Wait for the implant profile list to load.');
  assert.equal(ListenersUI.validate(stage, { profileStatus: 'error', profileNames: [] }).profileName, 'Reload implant profiles before starting a TCP stage.');
  stage.aesKey = 'short'; stage.aesIv = 'also-short';
  let errors = ListenersUI.validate(stage, { profileStatus: 'ready', profileNames: ['one'] });
  assert.ok(errors.aesKey && errors.aesIv);
  stage.aesKey = '1234567890abcdef'; stage.aesIv = '1234567890abcdef'; stage.rc4Key = 'rc4';
  errors = ListenersUI.validate(stage, { profileStatus: 'ready', profileNames: ['one'] });
  assert.ok(errors.form);
  stage.aesKey = ''; stage.aesIv = ''; stage.rc4Key = 'x'.repeat(257);
  assert.ok(ListenersUI.validate(stage, { profileStatus: 'ready', profileNames: ['one'] }).rc4Key);
});

test('reviewed stop sets are sorted, deduplicated and never broaden a single-job request', () => {
  const jobs = [{ id: 9 }, { id: 2 }, { id: 9 }, { id: 0 }, { id: 4294967296 }, null];
  assert.deepEqual(ListenersUI.reviewedJobs(jobs).map(job => job.id), [2, 9]);
  assert.deepEqual(ListenersUI.reviewedJobs(jobs, 9).map(job => job.id), [9]);
  assert.deepEqual(ListenersUI.reviewedJobs(jobs, 3), []);
});

test('listeners UI uses unified APIs, script order, scoped styles and complete Chinese strings', () => {
  const source = fs.readFileSync(path.resolve(__dirname, '../dist/listeners.js'), 'utf8');
  assert.match(source, /App\(\)\.StartListener\(request\)/);
  assert.match(source, /App\(\)\.StopJobs\(ids\)/);
  assert.match(source, /App\(\)\.ChooseCertificatePair\(\)/);
  assert.doesNotMatch(source, /StartMTLSListener|StartHTTPListener|StartDNSListener|StartWGListener|KillJob|cloud firewall/i);
  const index = fs.readFileSync(path.resolve(__dirname, '../dist/index.html'), 'utf8');
  assert.ok(index.indexOf('./listeners.js') < index.indexOf('./main.js'));
  assert.ok(index.indexOf('./i18n.js') < index.indexOf('./listeners.js'));
  const main = fs.readFileSync(path.resolve(__dirname, '../dist/main.js'), 'utf8');
  assert.match(main, /function openListenersPanel\(\) \{\s*return window\.ListenersUI\.open\(\);\s*\}/);
  const css = fs.readFileSync(path.resolve(__dirname, '../dist/style.css'), 'utf8');
  assert.match(css, /\.lis-workspace/);
  assert.match(css, /@media\(max-width:640px\)/);
  const i18n = fs.readFileSync(path.resolve(__dirname, '../dist/i18n.js'), 'utf8');
  for (const phrase of ['作业与监听器', '密钥交换和 TCP 通信必须使用不同端口', '请选择 ACME 或证书对，不能同时使用。', '不能同时启用 AES 和 RC4 加密。', '只会停止这些已复核的作业 ID。', '所有接口']) {
    assert.ok(i18n.includes(phrase), phrase);
  }
});

test('Recent events update even when no ordinary Event Log target exists', () => {
  const main = fs.readFileSync(path.resolve(__dirname, '../dist/main.js'), 'utf8');
  const start = main.indexOf('function renderEventsList()');
  const end = main.indexOf('\n}', start) + 2;
  assert.ok(start >= 0 && end > start);
  const source = main.slice(start, end);
  const events = [{ time: '12:00', type: 'job', detail: 'started' }];
  let received = null;
  const render = new Function('window', 'document', 'eventLog', 'esc', 'eventColor',
    `${source}; return renderEventsList;`)(
    { ListenersUI: { renderEvents(value) { received = value; } } },
    { querySelectorAll() { return []; } }, events, value => String(value), () => '');
  render();
  assert.equal(received, events);
});
