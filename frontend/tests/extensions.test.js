'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const ExtensionsUI = require('../dist/extensions.js');

test('extension commands are grouped by manifest and sorted', () => {
  const groups = ExtensionsUI._test.groupInstalled([
    { extension: 'zeta', command: 'z', version: '2.0.0', author: 'Z', help: 'z help' },
    { extension: 'alpha', command: 'b', version: '1.0.0', author: 'A' },
    { extension: 'alpha', command: 'a', version: '1.0.0', author: 'A' },
  ]);
  assert.deepEqual(groups.map(group => group.name), ['alpha', 'zeta']);
  assert.deepEqual(groups[0].commands.map(command => command.command), ['a', 'b']);
  assert.equal(groups[0].version, '1.0.0');
  assert.equal(groups.length, 2);
});

test('armory filtering matches name, commands, kind and platform', () => {
  const packages = [
    { name: 'sa-whoami', commandName: 'sa-whoami', description: 'Situational awareness', kind: 'extension', targets: [{ os: 'windows', arch: 'amd64' }] },
    { name: 'chrome-alias', commandName: 'chrome', description: 'Alias package', kind: 'alias', targets: [{ os: 'linux', arch: 'amd64' }] },
  ];
  assert.equal(ExtensionsUI._test.filterArmory(packages, '').length, 2);
  assert.deepEqual(ExtensionsUI._test.filterArmory(packages, 'whoami').map(pkg => pkg.name), ['sa-whoami']);
  assert.deepEqual(ExtensionsUI._test.filterArmory(packages, 'chrome').map(pkg => pkg.name), ['chrome-alias']);
  assert.deepEqual(ExtensionsUI._test.filterArmory(packages, '', 'alias').map(pkg => pkg.name), ['chrome-alias']);
  assert.deepEqual(ExtensionsUI._test.filterArmory(packages, '', 'all', 'linux').map(pkg => pkg.name), ['chrome-alias']);
  assert.equal(ExtensionsUI._test.filterArmory(packages, 'missing').length, 0);
  assert.equal(ExtensionsUI._test.targetSummary(packages[0].targets), 'windows · amd64');
});

test('extensions script loads before main and is wired into the toolbar', () => {
  const root = path.resolve(__dirname, '..');
  const html = fs.readFileSync(path.join(root, 'dist/index.html'), 'utf8');
  assert.ok(html.indexOf('./extensions.js') > html.indexOf('./i18n.js'));
  assert.ok(html.indexOf('./extensions.js') < html.indexOf('./main.js'));
  assert.equal((html.match(/data-view="extensions"/g) || []).length, 1);
  assert.ok(html.indexOf('data-view="extensions"') < html.indexOf('id="toolbar-more-btn"'), 'Extensions is a primary toolbar button');
  const main = fs.readFileSync(path.join(root, 'dist/main.js'), 'utf8');
  assert.match(main, /function openExtensionsPanel\(\) \{\s*return window\.ExtensionsUI\.open\(\);\s*\}/);
  assert.match(main, /if \(view === 'extensions'\) openExtensionsPanel\(\);/);
});
