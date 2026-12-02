'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const GenerateUI = require('../dist/generate.js');

const targets = [
  { goos: 'windows', goarch: 'amd64', format: 'executable' },
  { goos: 'windows', goarch: 'amd64', format: 'shellcode' },
  { goos: 'windows', goarch: '386', format: 'executable' },
  { goos: 'linux', goarch: 'amd64', format: 'executable' },
  { goos: 'darwin', goarch: 'arm64', format: 'executable' },
];

test('defaults match the reference and each clone owns shellcode state', () => {
  const first = GenerateUI.defaults();
  const second = GenerateUI.defaults();
  assert.equal(first.goos, 'windows');
  assert.equal(first.goarch, 'amd64');
  assert.equal(first.format, 'executable');
  assert.equal(first.templateName, 'sliver');
  assert.equal(first.reconnectSeconds, 60);
  assert.equal(first.pollTimeoutSeconds, 360);
  assert.equal(first.maxConnectionErrors, 1000);
  assert.equal(first.obfuscateSymbols, true);
  assert.equal(first.netGo, true);
  assert.deepEqual(first.shellcode, { compress: true, entropy: 3, exitOption: 1, bypass: 3, headers: 1, runInThread: false, unicode: false, originalEntryPoint: 0 });
  first.shellcode.compress = false;
  assert.equal(second.shellcode.compress, true);
});

test('request construction uses every real JSON key and always sets timingSet', () => {
  const state = GenerateUI.defaults();
  state.name = ' Production.Build ';
  state.beacon = true;
  state.interval = 10;
  state.jitter = 0;
  state.c2Url = 'mtls://one.example:8888\nhttps://two.example';
  state.connectionStrategy = 'rd';
  state.evasion = true;
  state.debug = true;
  state.exports = 'Start,Run';
  state.canaryDomains = 'one.example\ntwo.example';
  state.limitDatetime = '2026-11-30T12:00';
  const request = GenerateUI.buildRequest(state);
  assert.equal(request.name, 'production.build');
  assert.equal(request.format, 'executable');
  assert.equal(request.timingSet, true);
  assert.equal(request.interval, 10);
  assert.equal(request.jitter, 0);
  assert.equal(request.reconnectSeconds, 60);
  assert.equal(request.pollTimeoutSeconds, 360);
  assert.equal(request.maxConnectionErrors, 1000);
  assert.equal(request.wgKeyExchangePort, 1337);
  assert.equal(request.wgTcpCommsPort, 8888);
  assert.equal(request.connectionStrategy, 'rd');
  assert.equal(request.evasion, true);
  assert.equal(request.exports, 'Start,Run');
  assert.equal(request.limitDatetime, '2026-11-30T12:00');
  assert.equal('shellcode' in request, false);
  assert.deepEqual(Object.keys(request).sort(), [
    'beacon', 'c2Url', 'canaryDomains', 'connectionStrategy', 'debug', 'evasion',
    'exports', 'format', 'goarch', 'goos', 'httpC2Profile', 'interval', 'jitter',
    'limitDatetime', 'limitDomainJoined', 'limitFileExists', 'limitHostname',
    'limitLocale', 'limitUsername', 'maxConnectionErrors', 'name', 'netGo',
    'obfuscateSymbols', 'pollTimeoutSeconds', 'reconnectSeconds', 'runAtLoad',
    'templateName', 'timingSet', 'wgKeyExchangePort', 'wgPeerTunIp', 'wgTcpCommsPort',
  ].sort());
});

test('shellcode request preserves explicit false and numeric options', () => {
  const state = GenerateUI.defaults();
  state.format = 'shellcode';
  state.shellcode = { compress: false, entropy: 1, exitOption: 2, bypass: 2, headers: 2, runInThread: true, unicode: true, originalEntryPoint: 4096 };
  const request = GenerateUI.buildRequest(state);
  assert.deepEqual(request.shellcode, state.shellcode);
  assert.equal(request.timingSet, true);
});

test('dependent target normalization retains valid triples and repairs invalid ones', () => {
  const valid = GenerateUI.defaults();
  valid.goos = 'linux';
  assert.equal(GenerateUI.normalizeTarget(valid, targets).goarch, 'amd64');
  const invalid = { ...valid, goos: 'plan9', goarch: 'mips', format: 'archive' };
  const normalized = GenerateUI.normalizeTarget(invalid, targets);
  assert.deepEqual([normalized.goos, normalized.goarch, normalized.format], ['windows', 'amd64', 'executable']);
  const darwin = GenerateUI.normalizeTarget({ ...valid, goos: 'darwin', goarch: 'amd64' }, targets);
  assert.equal(darwin.goarch, 'arm64');
});

test('listener insertion appends unique endpoints without reordering', () => {
  const first = GenerateUI.appendListenerEndpoint('', 'mtls://One.Example:8888');
  assert.equal(first.added, true);
  const second = GenerateUI.appendListenerEndpoint(first.value, 'https://Two.Example');
  assert.deepEqual(second.value.split('\n'), ['mtls://One.Example:8888', 'https://Two.Example']);
  const duplicate = GenerateUI.appendListenerEndpoint(second.value, 'https://two.example/');
  assert.equal(duplicate.added, false);
  assert.equal(duplicate.value.split('\n').length, 2);
  const noScheme = GenerateUI.appendListenerEndpoint('mtls://host.example:8888', 'HOST.EXAMPLE:8888');
  assert.equal(noScheme.added, false);
});

test('validation accepts default/session and zero-jitter beacon requests', () => {
  const state = GenerateUI.defaults();
  assert.deepEqual(GenerateUI.validate(state, targets), {});
  state.beacon = true;
  state.interval = 10;
  state.jitter = 0;
  assert.deepEqual(GenerateUI.validate(state, targets), {});
});

test('validation rejects invalid timing, target, exports, and C2 values', () => {
  const state = GenerateUI.defaults();
  state.beacon = true;
  state.interval = 4;
  state.jitter = 5;
  state.c2Url = '';
  let errors = GenerateUI.validate(state, targets);
  assert.ok(errors.interval && errors.jitter && errors.c2Url);
  state.interval = 60;
  state.jitter = 0;
  state.c2Url = 'file:///tmp/payload';
  errors = GenerateUI.validate(state, targets);
  assert.match(errors.c2Url, /Invalid C2 endpoint/);
  state.c2Url = 'mtls://localhost:0';
  errors = GenerateUI.validate(state, targets);
  assert.match(errors.c2Url, /Invalid C2 endpoint/);
  state.c2Url = 'mtls://localhost:65535';
  assert.equal(GenerateUI.validate(state, targets).c2Url, undefined);
  state.c2Url = 'mtls://localhost:8888';
  state.format = 'shared';
  state.exports = '';
  assert.ok(GenerateUI.validate(state, targets).exports);
  state.exports = 'Main';
  state.format = 'shellcode';
  state.shellcode.originalEntryPoint = -1;
  errors = GenerateUI.validate(state, targets);
  assert.ok(errors.shellcode);
  state.format = 'executable';
  state.goos = 'linux';
  state.exports = '';
  errors = GenerateUI.validate(state, []);
  assert.equal(errors.format, undefined);
});

test('listener canonicalization applies backend default ports and HTTP rules', () => {
  const equivalents = [
    ['mtls://host.example', 'mtls://HOST.example:8888'],
    ['wg://host.example', 'wireguard://HOST.example:53'],
    ['tcppivot://host.example', 'tcp-pivot://HOST.example:9898'],
    ['http://host.example/', 'http://HOST.example:80'],
    ['https://host.example/', 'https://HOST.example:443'],
    ['dns://host.example', 'dns://HOST.example'],
  ];
  for (const [left, right] of equivalents) {
    assert.equal(GenerateUI.canonicalEndpoint(left), GenerateUI.canonicalEndpoint(right));
    assert.equal(GenerateUI.appendListenerEndpoint(left, right).added, false);
  }
});

test('validation enforces uint32 and signed int64 nanosecond boundaries', () => {
  const state = GenerateUI.defaults();
  state.maxConnectionErrors = 4294967295;
  state.reconnectSeconds = 9223372036;
  state.pollTimeoutSeconds = 9223372036;
  state.beacon = true;
  state.interval = 9223372036;
  state.jitter = 9223372036;
  assert.deepEqual(GenerateUI.validate(state, targets), {});
  state.maxConnectionErrors = 4294967296;
  assert.ok(GenerateUI.validate(state, targets).maxConnectionErrors);
  state.maxConnectionErrors = 1000;
  for (const key of ['reconnectSeconds', 'pollTimeoutSeconds', 'interval', 'jitter']) {
    const previous = state[key];
    state[key] = 9223372037;
    assert.ok(GenerateUI.validate(state, targets)[key], key);
    state[key] = previous;
  }
  state.format = 'shellcode';
  state.shellcode.originalEntryPoint = 4294967295;
  assert.deepEqual(GenerateUI.validate(state, targets), {});
  state.shellcode.originalEntryPoint = 4294967296;
  assert.ok(GenerateUI.validate(state, targets).shellcode);
});

test('busy and build result text have complete Chinese localization', () => {
  const source = fs.readFileSync(path.resolve(__dirname, '../dist/i18n.js'), 'utf8');
  assert.match(source, /'Building…': '正在构建…'/);
  assert.match(source, /\[OK\] Build created:.*\[OK\] 构建已创建/);
  const generate = fs.readFileSync(path.resolve(__dirname, '../dist/generate.js'), 'utf8');
  assert.match(generate, /\[OK\] Build created: \$\{escapeHTML\(name\)\}/);
});

test('field descriptions and live errors are programmatically associated', () => {
  const source = fs.readFileSync(path.resolve(__dirname, '../dist/generate.js'), 'utf8');
  assert.match(source, /aria-describedby=\\?"\$\{describedBy\}/);
  assert.match(source, /role="status" aria-live="polite" aria-atomic="true"/);
  assert.match(source, /id="gen-c2Url-description"[^>]*>One URL/);
  assert.match(source, /aria-describedby="gen-c2Url-description gen-c2Url-error"/);
});

test('complete profile prefill preserves all request options and legacy defaults', () => {
  const original = GenerateUI.defaults();
  original.c2Url = 'mtls://one.example:8888\nhttps://two.example:8443';
  original.format = 'shellcode';
  original.beacon = true;
  original.interval = 45;
  original.jitter = 0;
  original.connectionStrategy = 'rd';
  original.reconnectSeconds = 0;
  original.pollTimeoutSeconds = 9;
  original.maxConnectionErrors = 0;
  original.evasion = true;
  original.obfuscateSymbols = false;
  original.netGo = false;
  original.exports = 'Main,Helper';
  original.canaryDomains = 'one.test.\ntwo.test.';
  original.httpC2Profile = 'web';
  original.wgPeerTunIp = '100.64.0.8';
  original.wgKeyExchangePort = 1338;
  original.wgTcpCommsPort = 8889;
  original.limitDomainJoined = true;
  original.limitDatetime = '2027-01-01T00:00';
  original.limitHostname = 'host';
  original.limitUsername = 'user';
  original.limitFileExists = 'C:\\marker';
  original.limitLocale = 'en-US';
  original.shellcode = { compress: false, entropy: 2, exitOption: 2, bypass: 1, headers: 2, runInThread: true, unicode: true, originalEntryPoint: 4096 };
  const profile = { ...GenerateUI.buildRequest(original), name: 'complete-profile' };
  const loaded = GenerateUI.prefillState(profile);
  const roundTrip = GenerateUI.buildRequest(loaded);
  assert.equal(roundTrip.name, '');
  assert.deepEqual({ ...roundTrip, name: profile.name }, profile);
  const legacy = GenerateUI.prefillState({ goos: 'linux', c2Url: 'mtls://legacy', beacon: true, interval: 10, jitter: 0 });
  assert.equal(legacy.goarch, 'amd64');
  assert.equal(legacy.reconnectSeconds, 60);
  assert.equal(legacy.obfuscateSymbols, true);
  assert.equal(legacy.jitter, 0);
});

test('Generate renders one HTTP C2 profile selector', () => {
  const source = fs.readFileSync(path.resolve(__dirname, '../dist/generate.js'), 'utf8');
  const definitions = source.match(/(?:field|selectField)\('HTTP C2 profile', 'httpC2Profile'/g) || [];
  assert.equal(definitions.length, 1);
  assert.match(source, /selectField\('HTTP C2 profile', 'httpC2Profile'/);
});

test('Generate owns profile creation and keeps reusable options', () => {
  const generate = fs.readFileSync(path.resolve(__dirname, '../dist/generate.js'), 'utf8');
  assert.match(generate, /'Reusable profile name'/);
  assert.match(generate, /'Save profile'/);
});

test('Profiles actions bind closures without inline JSON event attributes', () => {
  const main = fs.readFileSync(path.resolve(__dirname, '../dist/main.js'), 'utf8');
  assert.doesNotMatch(main, /onclick='genFromProfile\(|onclick="App\(\)\.DeleteImplantProfile/);
  assert.doesNotMatch(main, /JSON\.stringify\(p\)/);
  assert.match(main, /generate\.addEventListener\('click', \(\) => genFromProfile\(profile\)\)/);
  assert.match(main, /remove\.addEventListener\('click', async \(\) =>/);
});

test('error wrappers recursively translate backend application errors', () => {
  const source = fs.readFileSync(path.resolve(__dirname, '../dist/i18n.js'), 'utf8');
  assert.match(source, /无法保存配置：\$\{translateApplicationError\(match\.groups\.error\)\}/);
  assert.match(source, /生成失败：\$\{translateApplicationError\(match\.groups\.error\)\}/);
});

test('classic scripts load GenerateUI before main delegation', () => {
  const root = path.resolve(__dirname, '../dist');
  const html = fs.readFileSync(path.join(root, 'index.html'), 'utf8');
  assert.ok(html.indexOf('./generate.js') < html.indexOf('./main.js'));
  assert.ok(html.indexOf('./i18n.js') < html.indexOf('./generate.js'));
  const main = fs.readFileSync(path.join(root, 'main.js'), 'utf8');
  assert.match(main, /function openGeneratePanel\(prefill\) \{\s*return window\.GenerateUI\.open\(prefill\);\s*\}/);
  assert.match(main, /function genFromProfile\(p\) \{[\s\S]*?openGeneratePanel\(p\);/);
});
