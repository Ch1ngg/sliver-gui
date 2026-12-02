'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, '../dist/main.js'), 'utf8');
const helperSource = source.slice(source.indexOf('function credentialFormError'), source.indexOf('function openCredsPanel'));
const context = vm.createContext({});
vm.runInContext(`${helperSource}\nthis.credentialFormError = credentialFormError;`, context);

test('credential form requires a username and at least one secret', () => {
  assert.equal(context.credentialFormError(' user ', 'pass', '', false), '');
  assert.equal(context.credentialFormError('user', '', 'deadbeef', false), '');
  assert.match(context.credentialFormError('', 'pass', '', false), /Username is required/);
  assert.match(context.credentialFormError('user', '', '', false), /Plaintext or hash is required/);
});

test('cracked credentials require plaintext', () => {
  assert.match(context.credentialFormError('user', '', 'deadbeef', true), /Cracked credentials require plaintext/);
  assert.equal(context.credentialFormError('user', 'cracked-pass', 'deadbeef', true), '');
});
