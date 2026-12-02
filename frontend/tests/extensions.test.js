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

test('armory filtering matches name, description and type', () => {
  const packages = [
    { name: 'sa-whoami', description: 'Situational awareness', type: 'extension' },
    { name: 'chrome-alias', description: 'Alias package', type: 'alias' },
  ];
  assert.equal(ExtensionsUI._test.filterArmory(packages, '').length, 2);
  assert.deepEqual(ExtensionsUI._test.filterArmory(packages, 'whoami').map(pkg => pkg.name), ['sa-whoami']);
  assert.deepEqual(ExtensionsUI._test.filterArmory(packages, 'alias').map(pkg => pkg.name), ['chrome-alias']);
  assert.equal(ExtensionsUI._test.filterArmory(packages, 'missing').length, 0);
});

test('extensions script loads before main and is wired into the toolbar', () => {
  const root = path.resolve(__dirname, '..');
  const html = fs.readFileSync(path.join(root, 'dist/index.html'), 'utf8');
  assert.ok(html.indexOf('./extensions.js') > html.indexOf('./i18n.js'));
  assert.ok(html.indexOf('./extensions.js') < html.indexOf('./main.js'));
  assert.match(html, /data-view="extensions"/);
  const main = fs.readFileSync(path.join(root, 'dist/main.js'), 'utf8');
  assert.match(main, /function openExtensionsPanel\(\) \{\s*return window\.ExtensionsUI\.open\(\);\s*\}/);
  assert.match(main, /if \(view === 'extensions'\) openExtensionsPanel\(\);/);
});
