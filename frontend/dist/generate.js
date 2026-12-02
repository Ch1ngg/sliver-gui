(function (root, factory) {
  'use strict';
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  if (root) root.GenerateUI = api;
})(typeof window !== 'undefined' ? window : globalThis, function () {
  'use strict';

  const DEFAULTS = Object.freeze({
    name: '', goos: 'windows', goarch: 'amd64', format: 'executable',
    c2Url: 'mtls://127.0.0.1:8888', debug: false, beacon: false,
    interval: 60, jitter: 30, templateName: 'sliver', connectionStrategy: '',
    reconnectSeconds: 60, pollTimeoutSeconds: 360, maxConnectionErrors: 1000,
    evasion: false, obfuscateSymbols: true, netGo: true, runAtLoad: false,
    exports: '', canaryDomains: '', httpC2Profile: '', wgPeerTunIp: '',
    wgKeyExchangePort: 1337, wgTcpCommsPort: 8888, limitDomainJoined: false,
    limitDatetime: '', limitHostname: '', limitUsername: '', limitFileExists: '',
    limitLocale: '',
    shellcode: Object.freeze({ compress: true, entropy: 3, exitOption: 1,
      bypass: 3, headers: 1, runInThread: false, unicode: false, originalEntryPoint: 0 }),
  });
  const FALLBACK_TARGETS = Object.freeze([
    { goos: 'windows', goarch: 'amd64', format: 'executable' },
    { goos: 'windows', goarch: 'amd64', format: 'shared' },
    { goos: 'windows', goarch: 'amd64', format: 'service' },
    { goos: 'windows', goarch: 'amd64', format: 'shellcode' },
    { goos: 'linux', goarch: 'amd64', format: 'executable' },
    { goos: 'darwin', goarch: 'arm64', format: 'executable' },
  ]);
  const OS_PRIORITY = ['windows', 'linux', 'darwin'];
  const FORMAT_PRIORITY = ['executable', 'exe', 'service', 'shared', 'shellcode', 'archive'];
  const OS_LABELS = { windows: 'Windows', linux: 'Linux', darwin: 'macOS' };
  const FORMAT_LABELS = { executable: 'Executable', exe: 'Executable', shared: 'Shared library', service: 'Service', shellcode: 'Shellcode', archive: 'Go archive' };

  function cloneDefaults() { return { ...DEFAULTS, shellcode: { ...DEFAULTS.shellcode } }; }
  function prefillState(prefill) {
    const state = cloneDefaults();
    if (!prefill || typeof prefill !== 'object') return state;
    for (const key of Object.keys(DEFAULTS)) {
      if (key === 'name' || key === 'shellcode' || prefill[key] === undefined || prefill[key] === null) continue;
      state[key] = prefill[key];
    }
    if (prefill.shellcode && typeof prefill.shellcode === 'object') {
      for (const key of Object.keys(DEFAULTS.shellcode)) {
        if (prefill.shellcode[key] !== undefined && prefill.shellcode[key] !== null) state.shellcode[key] = prefill.shellcode[key];
      }
    }
    state.format = normalizeFormat(state.format);
    return state;
  }
  function escapeHTML(value) {
    return value == null ? '' : String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;')
      .replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }
  function splitList(raw) { return String(raw || '').split(/[\n,]+/).map(v => v.trim()).filter(Boolean); }
  function prioritizedUnique(values, priority = []) {
    return [...new Set(values)].sort((a, b) => {
      const ai = priority.indexOf(a), bi = priority.indexOf(b);
      if (ai >= 0 || bi >= 0) return ai < 0 ? 1 : bi < 0 ? -1 : ai - bi;
      return String(a).localeCompare(String(b));
    });
  }
  function normalizeFormat(format) { return format === 'exe' ? 'executable' : (format || 'executable'); }
  function preferredArchitecture(goos, targets) {
    const priority = goos === 'darwin' ? ['arm64', 'amd64'] : ['amd64', 'arm64', '386'];
    return prioritizedUnique(targets.filter(t => t.goos === goos).map(t => t.goarch), priority)[0];
  }
  function preferredFormat(goos, goarch, targets) {
    return prioritizedUnique(targets.filter(t => t.goos === goos && t.goarch === goarch)
      .map(t => normalizeFormat(t.format)), FORMAT_PRIORITY)[0];
  }
  function normalizeTarget(input, targets) {
    const next = { ...input, shellcode: { ...input.shellcode } };
    if (!targets.length) return next;
    const exact = targets.some(t => t.goos === input.goos && t.goarch === input.goarch && normalizeFormat(t.format) === normalizeFormat(input.format));
    if (exact) { next.format = normalizeFormat(input.format); return next; }
    next.goos = targets.some(t => t.goos === input.goos) ? input.goos :
      targets.some(t => t.goos === DEFAULTS.goos) ? DEFAULTS.goos : prioritizedUnique(targets.map(t => t.goos), OS_PRIORITY)[0];
    next.goarch = targets.some(t => t.goos === next.goos && t.goarch === input.goarch) ? input.goarch : preferredArchitecture(next.goos, targets);
    next.format = preferredFormat(next.goos, next.goarch, targets) || normalizeFormat(input.format);
    return next;
  }
  function canonicalEndpoint(value) {
    let endpoint = String(value || '').trim();
    if (!endpoint) return '';
    if (/^namedpipe:\/\//i.test(endpoint)) endpoint = endpoint.replace(/\\/g, '/');
    if (/^named-pipe:\/\//i.test(endpoint)) endpoint = endpoint.replace(/^named-pipe:/i, 'namedpipe:');
    if (/^tcp-pivot:\/\//i.test(endpoint)) endpoint = endpoint.replace(/^tcp-pivot:/i, 'tcppivot:');
    if (/^tcp:\/\//i.test(endpoint)) endpoint = endpoint.replace(/^tcp:/i, 'tcppivot:');
    if (/^wireguard:\/\//i.test(endpoint)) endpoint = endpoint.replace(/^wireguard:/i, 'wg:');
    if (!/^[a-z][a-z0-9+.-]*:\/\//i.test(endpoint)) endpoint = 'mtls://' + endpoint;
    try {
      const url = new URL(endpoint);
      url.protocol = url.protocol.toLowerCase();
      url.hostname = url.hostname.toLowerCase();
      if ((url.protocol === 'http:' && url.port === '80') || (url.protocol === 'https:' && url.port === '443')) url.port = '';
      const defaultPorts = { 'mtls:': '8888', 'wg:': '53', 'tcppivot:': '9898' };
      if (defaultPorts[url.protocol] && !url.port) url.port = defaultPorts[url.protocol];
      return url.toString().replace(/\/$/, url.protocol === 'http:' || url.protocol === 'https:' ? '/' : '');
    } catch (_) { return endpoint.toLowerCase(); }
  }
  function appendListenerEndpoint(raw, endpoint) {
    const addition = String(endpoint || '').trim();
    if (!addition) return { value: String(raw || ''), added: false };
    const existing = splitList(raw);
    const canonical = canonicalEndpoint(addition);
    if (existing.some(value => canonicalEndpoint(value) === canonical)) return { value: existing.join('\n'), added: false };
    return { value: [...existing, addition].join('\n'), added: true };
  }
  function validGenerateName(name) {
    return !name || (/^[\p{L}\p{N}._-]+$/u.test(name) && name !== '.' && !name.startsWith('..'));
  }
  function validate(input, targets) {
    const errors = {};
    const name = input.name.trim().toLowerCase();
    if (!validGenerateName(name)) errors.name = 'Build name must be alphanumeric or use dots, dashes, and underscores only';
    if (!splitList(input.c2Url).length) errors.c2Url = 'At least one C2 endpoint is required';
    else {
      for (const raw of splitList(input.c2Url)) {
        let value = raw;
        if (!/^[a-z][a-z0-9+.-]*:\/\//i.test(value)) value = 'mtls://' + value;
        value = value.replace(/^named-pipe:/i, 'namedpipe:').replace(/^wireguard:/i, 'wg:').replace(/^tcp(?:-pivot)?:/i, 'tcppivot:');
        try {
          const url = new URL(value);
          if (!['mtls:', 'http:', 'https:', 'dns:', 'wg:', 'namedpipe:', 'tcppivot:'].includes(url.protocol)) throw new Error('protocol');
          if (!url.hostname) throw new Error('host');
          if (url.port && (!/^\d+$/.test(url.port) || Number(url.port) < 1 || Number(url.port) > 65535)) throw new Error('port');
          if (url.protocol === 'namedpipe:' && (input.goos !== 'windows' || !url.pathname.toLowerCase().startsWith('/pipe/'))) throw new Error('pipe');
        } catch (_) { errors.c2Url = `Invalid C2 endpoint: ${raw}`; break; }
      }
    }
    const whole = key => Number.isSafeInteger(Number(input[key])) && Number(input[key]) >= 0;
    const validSeconds = key => whole(key) && Number(input[key]) <= 9223372036;
    ['reconnectSeconds', 'pollTimeoutSeconds'].forEach(key => {
      if (!validSeconds(key)) errors[key] = 'Seconds must be a whole number between 0 and 9223372036';
    });
    if (!whole('maxConnectionErrors') || Number(input.maxConnectionErrors) > 4294967295) errors.maxConnectionErrors = 'Maximum connection errors must be between 0 and 4294967295';
    ['wgKeyExchangePort', 'wgTcpCommsPort'].forEach(key => { if (!Number.isInteger(Number(input[key])) || Number(input[key]) < 1 || Number(input[key]) > 65535) errors[key] = 'Port must be between 1 and 65535'; });
    if (input.beacon) {
      if (!validSeconds('interval')) errors.interval = 'Seconds must be a whole number between 0 and 9223372036';
      else if (Number(input.interval) < 5) errors.interval = 'Beacon interval must be at least 5 seconds';
      if (!validSeconds('jitter')) errors.jitter = 'Seconds must be a whole number between 0 and 9223372036';
      else if (Number(input.jitter) > Number(input.interval)) errors.jitter = 'Beacon jitter cannot exceed the beacon interval';
    }
    if (input.format === 'service' && input.goos !== 'windows') errors.format = 'Service output is supported only for Windows targets';
    if ((input.format === 'shared' || input.format === 'archive') && !splitList(input.exports).length) errors.exports = 'Shared libraries and Go archives require at least one export';
    if (input.format === 'shellcode') {
      const supported = (input.goos === 'windows' && ['amd64', '386'].includes(input.goarch)) ||
        (input.goos === 'darwin' && input.goarch === 'arm64') || (input.goos === 'linux' && ['amd64', 'arm64'].includes(input.goarch));
      if (!supported) errors.format = 'Shellcode output is not supported for this target';
      if (!Number.isSafeInteger(Number(input.shellcode.originalEntryPoint)) || Number(input.shellcode.originalEntryPoint) < 0 || Number(input.shellcode.originalEntryPoint) > 4294967295) errors.shellcode = 'Original entry point must be a non-negative whole number';
    }
    if (targets.length && !targets.some(t => t.goos === input.goos && t.goarch === input.goarch && normalizeFormat(t.format) === input.format)) errors.format = 'Select a target and output format advertised by the connected server';
    return errors;
  }
  function buildRequest(state) {
    const request = {
      name: state.name.trim().toLowerCase(), goos: state.goos, goarch: state.goarch,
      format: normalizeFormat(state.format), c2Url: state.c2Url.trim(), debug: !!state.debug,
      beacon: !!state.beacon, interval: Number(state.interval), jitter: Number(state.jitter), timingSet: true,
      templateName: state.templateName.trim(), connectionStrategy: state.connectionStrategy,
      reconnectSeconds: Number(state.reconnectSeconds), pollTimeoutSeconds: Number(state.pollTimeoutSeconds),
      maxConnectionErrors: Number(state.maxConnectionErrors), evasion: !!state.evasion,
      obfuscateSymbols: !!state.obfuscateSymbols, netGo: !!state.netGo, runAtLoad: !!state.runAtLoad,
      exports: state.exports.trim(), canaryDomains: state.canaryDomains.trim(), httpC2Profile: state.httpC2Profile.trim(),
      wgPeerTunIp: state.wgPeerTunIp.trim(), wgKeyExchangePort: Number(state.wgKeyExchangePort),
      wgTcpCommsPort: Number(state.wgTcpCommsPort), limitDomainJoined: !!state.limitDomainJoined,
      limitDatetime: state.limitDatetime, limitHostname: state.limitHostname.trim(), limitUsername: state.limitUsername.trim(),
      limitFileExists: state.limitFileExists.trim(), limitLocale: state.limitLocale.trim(),
    };
    if (state.format === 'shellcode') request.shellcode = {
      compress: !!state.shellcode.compress, entropy: Number(state.shellcode.entropy), exitOption: Number(state.shellcode.exitOption),
      bypass: Number(state.shellcode.bypass), headers: Number(state.shellcode.headers), runInThread: !!state.shellcode.runInThread,
      unicode: !!state.shellcode.unicode, originalEntryPoint: Number(state.shellcode.originalEntryPoint),
    };
    return request;
  }

  let active = null;
  function describedBy(name, hasDescription, additional = '') {
    return `${hasDescription ? `gen-${name}-description ` : ''}gen-${name}-error${additional ? ` ${additional}` : ''}`;
  }
  function errorMarkup(name) {
    return `<p id="gen-${name}-error" class="gen-error" data-gen-error="${name}" role="status" aria-live="polite" aria-atomic="true"></p>`;
  }
  function field(label, name, options = {}) {
    const type = options.type || 'text';
    const description = options.description ? `<small id="gen-${name}-description">${options.description}</small>` : '';
    const placeholder = options.placeholder ? ` placeholder="${escapeHTML(options.placeholder)}"` : '';
    const extra = `${options.min != null ? ` min="${options.min}"` : ''}${options.max != null ? ` max="${options.max}"` : ''}`;
    const describedBy = `${options.description ? `gen-${name}-description ` : ''}gen-${name}-error${options.additionalDescribedBy ? ` ${options.additionalDescribedBy}` : ''}`;
    return `<div class="gen-field" data-gen-field="${name}"><label for="gen-${name}">${label}</label><input id="gen-${name}" name="${name}" type="${type}"${placeholder}${extra} aria-describedby="${describedBy}"/>${description}${errorMarkup(name)}</div>`;
  }
  function selectField(label, name, options, description = '') {
    return `<div class="gen-field" data-gen-field="${name}"><label for="gen-${name}">${label}</label><select id="gen-${name}" name="${name}" aria-describedby="${describedBy(name, !!description)}">${options.map(o => `<option value="${escapeHTML(o[0])}">${escapeHTML(o[1])}</option>`).join('')}</select>${description ? `<small id="gen-${name}-description">${description}</small>` : ''}${errorMarkup(name)}</div>`;
  }
  function toggle(label, name, description) {
    return `<label class="gen-toggle" for="gen-${name}"><span><strong>${label}</strong><small id="gen-${name}-description">${description}</small></span><input id="gen-${name}" name="${name}" type="checkbox" role="switch" aria-describedby="gen-${name}-description"/></label>`;
  }
  function markup() {
    return `<form id="gen-form" class="gen-page" novalidate>
      <div class="gen-content"><div class="gen-stack">
        <header class="gen-heading"><div><div class="gen-eyebrow">⚡ <span>Build pipeline</span></div><h1>Generate implant</h1><p>Configure a reproducible artifact, compile it on the connected server, and save it locally.</p></div><span id="gen-target-count" class="gen-chip">0 compiler targets</span></header>
        <div id="gen-compiler-status" class="gen-notice" role="status">Loading compiler targets…</div>
        <section class="gen-card" aria-labelledby="gen-artifact-title"><div class="gen-card-head"><span class="gen-section-icon">⌘</span><div><h2 id="gen-artifact-title">Artifact</h2><p>Choose the build identity, target, and output container.</p></div></div>
          <div class="gen-grid">${field('Build name', 'name', { placeholder: 'Random if left blank', description: 'Letters, numbers, dots, dashes, and underscores.' })}${selectField('Implant type', 'beacon', [['session', 'Interactive session'], ['beacon', 'Asynchronous beacon']])}${selectField('Operating system', 'goos', [])}${selectField('Architecture', 'goarch', [])}${selectField('Output format', 'format', [])}${field('Template', 'templateName', { placeholder: 'sliver' })}</div>
        </section>
        <section class="gen-card" aria-labelledby="gen-c2-title"><div class="gen-card-head"><span class="gen-section-icon">◎</span><div><h2 id="gen-c2-title">Command and control</h2><p>Endpoints are attempted in the listed order unless a strategy is selected.</p></div></div>
          <div class="gen-field"><div class="gen-label-action"><label for="gen-c2Url">C2 endpoints</label><select id="gen-listener" aria-label="Add listener"><option value="">Add listener…</option></select></div><textarea id="gen-c2Url" name="c2Url" rows="3" data-no-i18n placeholder="mtls://team.example:8888&#10;https://fallback.example" aria-describedby="gen-c2Url-description gen-c2Url-error"></textarea><small id="gen-c2Url-description">One URL per line or comma-separated. Endpoints without a scheme default to mTLS.</small><p id="gen-c2Url-error" class="gen-error" data-gen-error="c2Url" role="status" aria-live="polite" aria-atomic="true"></p></div>
          <div class="gen-grid gen-grid-three">${selectField('Connection strategy', 'connectionStrategy', [['', 'Sequential'], ['s', 'Random start'], ['r', 'Random'], ['rd', 'Random domain']], 'Sequential is the deterministic default.')}${field('Reconnect delay (seconds)', 'reconnectSeconds', { type: 'number', min: 0, max: 9223372036 })}${field('Poll timeout (seconds)', 'pollTimeoutSeconds', { type: 'number', min: 0, max: 9223372036 })}</div>
          <div id="gen-beacon-options" class="gen-grid" hidden>${field('Beacon interval (seconds)', 'interval', { type: 'number', min: 5, max: 9223372036 })}${field('Beacon jitter (seconds)', 'jitter', { type: 'number', min: 0, max: 9223372036 })}</div>
          ${selectField('HTTP C2 profile', 'httpC2Profile', [['', 'Loading HTTP C2 profiles…']], 'Used by HTTP/HTTPS endpoints. Leave unset to let the server use its default profile.')}
          <p id="gen-httpC2Profile-status" class="gen-notice" role="status" aria-live="polite" hidden></p>
        </section>
        <details class="gen-advanced"><summary><span>🛡 <span>Build hardening</span></span><span class="gen-chevron">›</span></summary><div class="gen-advanced-content"><div class="gen-toggle-grid">${toggle('Obfuscate symbols', 'obfuscateSymbols', 'Randomize identifiers in the generated source.')}${toggle('Pure Go networking', 'netGo', 'Prefer the portable Go resolver and networking stack.')}${toggle('Evasion', 'evasion', 'Enable target-specific defensive evasion at compile time.')}${toggle('Debug build', 'debug', 'Retain diagnostic information and verbose runtime logging.')}${toggle('Run at load', 'runAtLoad', 'Invoke shared-library entry behavior when the module loads.')}</div><div class="gen-grid">${field('Maximum connection errors', 'maxConnectionErrors', { type: 'number', min: 0, max: 4294967295 })}${field('Exported symbols', 'exports', { placeholder: 'SymbolOne, SymbolTwo', description: 'Comma-separated; shared libraries and archives only.' })}<div class="gen-field"><label for="gen-canaryDomains">Canary domains (tripwires)</label><textarea id="gen-canaryDomains" name="canaryDomains" rows="3" data-no-i18n placeholder="example.net" aria-describedby="gen-canaryDomains-description"></textarea><small id="gen-canaryDomains-description">Domains embedded as detection tripwires; they do not receive C2 traffic.</small></div>${field('WireGuard peer IP', 'wgPeerTunIp', { placeholder: 'Assigned automatically' })}${field('WG key exchange port', 'wgKeyExchangePort', { type: 'number', min: 1, max: 65535 })}${field('WG TCP comms port', 'wgTcpCommsPort', { type: 'number', min: 1, max: 65535 })}</div></div></details>
        <details class="gen-advanced"><summary><span>🛡 <span>Execution limits</span></span><span class="gen-chevron">›</span></summary><div class="gen-advanced-content">${toggle('Require domain membership', 'limitDomainJoined', 'Run only when the endpoint is joined to a domain.')}<div class="gen-grid">${field('Not after', 'limitDatetime', { type: 'datetime-local' })}${field('Hostname', 'limitHostname')}${field('Limit username', 'limitUsername')}${field('Required file', 'limitFileExists', { placeholder: 'C:\\ProgramData\\marker' })}${field('Locale', 'limitLocale', { placeholder: 'en-US' })}</div></div></details>
        <details id="gen-shellcode-section" class="gen-advanced" open hidden><summary><span>⌘ <span>Shellcode</span></span><span class="gen-chevron">›</span></summary><div class="gen-advanced-content"><div class="gen-toggle-grid">${toggle('Compress shellcode', 'shellcode.compress', 'Reduce the local payload size.')}${toggle('Run in a new thread', 'shellcode.runInThread', 'Transfer control through a newly created thread.')}${toggle('Unicode', 'shellcode.unicode', 'Use the Unicode-compatible execution path.')}</div><div class="gen-grid gen-grid-three">${selectField('Entropy', 'shellcode.entropy', [[1, 'None'], [2, 'Low'], [3, 'High']])}${selectField('Exit behavior', 'shellcode.exitOption', [[1, 'Thread'], [2, 'Process'], [3, 'SEH']])}${selectField('Bypass', 'shellcode.bypass', [[1, 'None'], [2, 'Abort on failure'], [3, 'Continue on failure']])}${selectField('Headers', 'shellcode.headers', [[1, 'Overwrite'], [2, 'Copy']])}${field('Original entry point', 'shellcode.originalEntryPoint', { type: 'number', min: 0, max: 4294967295, additionalDescribedBy: 'gen-shellcode-error' })}</div><p id="gen-shellcode-error" class="gen-error" data-gen-error="shellcode" role="status" aria-live="polite" aria-atomic="true"></p></div></details>
        <div id="gen-action-error" class="gen-action-error" role="alert"></div><div id="gen-result" class="gen-result" aria-live="polite"></div>
      </div></div>
      <footer class="gen-footer" aria-label="Generate actions"><div class="gen-footer-inner">${field('Reusable profile name', 'profileName', { placeholder: 'production-windows', description: 'Saving an existing name requires explicit replacement confirmation.' })}<div class="gen-footer-actions"><button id="gen-reset" class="btn" type="button">↶ Reset</button><button id="gen-save" class="btn" type="button">Save profile</button><button id="gen-submit" class="btn accent" type="submit">Generate and save</button></div></div></footer>
    </form>`;
  }

  function setPath(object, path, value) { const keys = path.split('.'); const last = keys.pop(); keys.reduce((v, k) => v[k], object)[last] = value; }
  function invalidate(session) {
    if (!session || session.closed) return;
    session.closed = true;
    session.observer?.disconnect();
    if (active === session) active = null;
  }
  function isCurrent(session) {
    const overlay = typeof document !== 'undefined' ? document.getElementById('modal-overlay') : null;
    return active === session && !session.closed && session.form.isConnected &&
      !(overlay && overlay.classList.contains('hidden'));
  }
  function watchSession(session) {
    const overlay = document.getElementById('modal-overlay');
    if (!overlay || typeof MutationObserver === 'undefined') return;
    session.observer = new MutationObserver(() => { if (!isCurrent(session)) invalidate(session); });
    session.observer.observe(overlay, { attributes: true, attributeFilter: ['class'], childList: true, subtree: true });
  }
  async function open(prefill) {
    if (typeof openViewPanel !== 'function') return;
    invalidate(active);
    openViewPanel('_generate', 'Generate', markup());
    const form = document.getElementById('gen-form');
    if (!form) return;
    const session = { form, closed: false, busy: false, state: prefillState(prefill), targets: [], compilerReady: false, c2Modified: !!prefill, listeners: [], httpC2Profiles: [], httpC2Status: 'loading', httpC2Warning: '' };
    active = session;
    watchSession(session);
    form.closest('.modal-body')?.classList.add('gen-modal-body');
    if (prefill && typeof prefill === 'object' && prefill.name) form.elements.profileName.value = prefill.name;
    bind(session);
    render(session);
    refreshState(session);
    const app = App();
    const compilerPromise = app.GetCompilerInfo().then(info => {
      if (!isCurrent(session)) return;
      session.targets = (info.targets || []).map(t => ({ goos: t.goos, goarch: t.goarch, format: normalizeFormat(t.format) }));
      session.compilerReady = session.targets.length > 0;
      if (!session.compilerReady) throw new Error('No supported compiler targets');
    }).catch(error => {
      if (!isCurrent(session)) return;
      session.targets = FALLBACK_TARGETS.map(t => ({ ...t }));
      session.compilerReady = true;
      session.compilerWarning = 'Compiler inventory unavailable; using safe standard defaults.';
      session.compilerError = String(error && error.message ? error.message : error || '');
    }).then(() => { if (isCurrent(session)) { session.state = normalizeTarget(session.state, session.targets); render(session); refreshState(session); } });
    app.ListenerC2Options().then(urls => {
      if (!isCurrent(session)) return;
      session.listeners = [...new Set((urls || []).filter(Boolean))];
      renderListeners(session);
    }).catch(() => { if (isCurrent(session)) renderListeners(session, 'No active listeners available'); });
    loadHTTPC2Profiles(session, app);
    await compilerPromise;
  }

  function bind(session) {
    const { form } = session;
    form.addEventListener('input', event => {
      const target = event.target;
      if (!target.name || target.name === 'profileName') { refreshState(session); return; }
      const value = target.type === 'checkbox' ? target.checked : target.value;
      setPath(session.state, target.name, value);
      if (target.name === 'c2Url') session.c2Modified = true;
      if (target.name === 'goos') {
        session.state.goarch = preferredArchitecture(target.value, session.targets);
        session.state.format = preferredFormat(session.state.goos, session.state.goarch, session.targets);
        renderTargetOptions(session);
      } else if (target.name === 'goarch') {
        session.state.format = preferredFormat(session.state.goos, target.value, session.targets);
        renderTargetOptions(session);
      } else if (target.name === 'beacon') session.state.beacon = target.value === 'beacon';
      else if (target.name === 'format') render(session);
      syncConditional(session);
      refreshState(session);
    });
    form.addEventListener('change', event => {
      if (event.target.id !== 'gen-listener') return;
      if (session.busy || !isCurrent(session)) { event.target.value = ''; return; }
      if (event.target.value) {
        const base = session.c2Modified ? session.state.c2Url : '';
        const result = appendListenerEndpoint(base, event.target.value);
        session.state.c2Url = result.value;
        session.c2Modified = true;
        form.elements.c2Url.value = result.value;
        event.target.value = '';
        refreshState(session);
      }
    });
    form.elements.profileName.addEventListener('input', () => refreshState(session));
    document.getElementById('gen-reset').addEventListener('click', () => {
      if (session.busy) return;
      session.state = normalizeTarget(cloneDefaults(), session.targets);
      session.state.httpC2Profile = defaultHTTPC2Profile(session.httpC2Profiles);
      session.c2Modified = false;
      render(session); refreshState(session);
      document.getElementById('gen-action-error').textContent = '';
      document.getElementById('gen-result').textContent = '';
    });
    document.getElementById('gen-save').addEventListener('click', () => saveProfile(session));
    form.addEventListener('submit', event => { event.preventDefault(); generate(session); });
  }
  function render(session) {
    const { form, state } = session;
    Object.keys(state).forEach(key => {
      if (key === 'shellcode') Object.keys(state.shellcode).forEach(sub => setControl(form, `shellcode.${sub}`, state.shellcode[sub]));
      else setControl(form, key, state[key]);
    });
    form.elements.beacon.value = state.beacon ? 'beacon' : 'session';
    renderTargetOptions(session);
    renderHTTPC2Profiles(session);
    syncConditional(session);
    const status = document.getElementById('gen-compiler-status');
    if (session.compilerWarning) { status.hidden = false; status.textContent = session.compilerWarning; status.title = session.compilerError || ''; status.classList.add('gen-warning'); }
    else if (session.compilerReady) status.hidden = true;
    else { status.hidden = false; status.textContent = 'Loading compiler targets…'; }
    document.getElementById('gen-target-count').textContent = `${session.targets.length} compiler targets`;
  }
  function setControl(form, name, value) {
    const control = form.elements[name];
    if (!control) return;
    if (name === 'beacon') { control.value = value ? 'beacon' : 'session'; return; }
    if (control.type === 'checkbox') control.checked = !!value;
    else control.value = value == null ? '' : String(value);
  }
  function renderTargetOptions(session) {
    const { form, state, targets } = session;
    const operatingSystems = prioritizedUnique(targets.map(t => t.goos), OS_PRIORITY);
    const architectures = prioritizedUnique(targets.filter(t => t.goos === state.goos).map(t => t.goarch), state.goos === 'darwin' ? ['arm64', 'amd64'] : ['amd64', 'arm64', '386']);
    const formats = prioritizedUnique(targets.filter(t => t.goos === state.goos && t.goarch === state.goarch).map(t => normalizeFormat(t.format)), FORMAT_PRIORITY);
    setOptions(form.elements.goos, operatingSystems.map(os => [os, OS_LABELS[os] || os]), state.goos);
    setOptions(form.elements.goarch, architectures.map(arch => [arch, arch === '386' ? 'x86 (386)' : arch.toUpperCase()]), state.goarch);
    setOptions(form.elements.format, formats.map(format => [format, FORMAT_LABELS[format] || format]), state.format);
  }
  function setOptions(select, options, selected) {
    select.innerHTML = options.map(o => `<option value="${escapeHTML(o[0])}">${escapeHTML(o[1])}</option>`).join('');
    select.value = selected;
  }
  function syncConditional(session) {
    const { form, state } = session;
    document.getElementById('gen-beacon-options').hidden = !state.beacon;
    document.getElementById('gen-shellcode-section').hidden = state.format !== 'shellcode';
    form.elements.runAtLoad.disabled = session.busy || state.format !== 'shared';
  }
  function defaultHTTPC2Profile(names) {
    return names.find(name => name.toLowerCase() === 'default') || names[0] || '';
  }
  async function loadHTTPC2Profiles(session, app) {
    if (!isCurrent(session)) return;
    if (typeof app.ListHTTPC2Profiles !== 'function') {
      session.httpC2Status = 'ready';
      session.httpC2Profiles = [];
      render(session);
      return;
    }
    try {
      const profiles = await app.ListHTTPC2Profiles();
      if (!isCurrent(session)) return;
      const names = [...new Set((profiles || []).map(profile => String(profile && profile.name || '').trim()).filter(Boolean))]
        .sort((left, right) => left.localeCompare(right));
      session.httpC2Profiles = names;
      session.httpC2Status = 'ready';
      const requested = String(session.state.httpC2Profile || '').trim();
      if (requested && names.includes(requested)) {
        session.state.httpC2Profile = requested;
      } else {
        const fallback = defaultHTTPC2Profile(names);
        session.state.httpC2Profile = fallback;
        session.httpC2Warning = requested
          ? `HTTP C2 profile ${requested} is no longer available; using ${fallback || 'the server default'}.`
          : '';
      }
      render(session);
      refreshState(session);
    } catch (error) {
      if (!isCurrent(session)) return;
      session.httpC2Status = 'error';
      session.httpC2Profiles = [];
      session.httpC2Warning = 'HTTP C2 profile list unavailable; the server will use its default profile.';
      render(session);
      refreshState(session);
    }
  }
  function renderHTTPC2Profiles(session) {
    const select = session.form.elements.httpC2Profile;
    if (!select || (select.tagName && select.tagName !== 'SELECT')) return;
    let options;
    if (session.httpC2Status === 'loading') options = [['', 'Loading HTTP C2 profiles…']];
    else if (session.httpC2Status === 'error') {
      const requested = String(session.state.httpC2Profile || '').trim();
      options = [[requested, requested || 'Server default (profile list unavailable)']];
    }
    else if (!session.httpC2Profiles.length) options = [['', 'No profiles (server default)']];
    else options = session.httpC2Profiles.map(name => [name, name]);
    setOptions(select, options, session.state.httpC2Profile);
    const status = document.getElementById('gen-httpC2Profile-status');
    if (status) {
      status.hidden = !session.httpC2Warning;
      status.textContent = session.httpC2Warning;
    }
  }
  function renderListeners(session, emptyLabel = 'No active listeners') {
    const select = document.getElementById('gen-listener');
    if (!select) return;
    select.innerHTML = `<option value="">Add listener…</option>` + (session.listeners.length ? session.listeners.map(url => `<option value="${escapeHTML(url)}" data-no-i18n>${escapeHTML(url)}</option>`).join('') : `<option value="" disabled>${emptyLabel}</option>`);
  }
  function refreshState(session) {
    const errors = validate(session.state, session.targets);
    session.errors = errors;
    const profileName = session.form.elements.profileName.value.trim().toLowerCase();
    session.profileNameError = profileName && !validGenerateName(profileName) ? 'Profile name must be alphanumeric or use dots, dashes, and underscores only' : '';
    session.form.querySelectorAll('[data-gen-error]').forEach(el => {
      const key = el.dataset.genError;
      const message = key === 'shellcode' ? errors.shellcode : key === 'profileName' ? session.profileNameError : errors[key];
      el.textContent = message || '';
      const control = session.form.elements[key];
      if (control && typeof control.setAttribute === 'function') control.setAttribute('aria-invalid', message ? 'true' : 'false');
    });
    const busy = session.busy;
    session.form.querySelectorAll('input,select,textarea,button').forEach(control => {
      if (control.id === 'gen-reset') control.disabled = busy;
      else if (control.id === 'gen-save') control.disabled = busy || !session.compilerReady || Object.keys(errors).length > 0 || !!session.profileNameError || !profileName;
      else if (control.id === 'gen-submit') control.disabled = busy || !session.compilerReady || Object.keys(errors).length > 0;
      else control.disabled = busy || (control.name === 'runAtLoad' && session.state.format !== 'shared') || (control.name === 'httpC2Profile' && session.httpC2Status === 'loading');
    });
    document.getElementById('gen-save').textContent = session.saving ? 'Saving…' : 'Save profile';
    document.getElementById('gen-submit').textContent = session.generating ? 'Building…' : 'Generate and save';
    session.form.setAttribute('aria-busy', busy ? 'true' : 'false');
  }
  function profileRequest(session, name) { const request = buildRequest(session.state); request.name = name.trim().toLowerCase(); return request; }
  async function saveProfile(session) {
    if (!isCurrent(session) || session.busy || session.profileNameError || Object.keys(session.errors || {}).length) return;
    const name = session.form.elements.profileName.value.trim().toLowerCase();
    if (!name) return;
    const actionError = session.form.querySelector('#gen-action-error');
    actionError.textContent = '';
    session.busy = true; session.saving = true; refreshState(session);
    try {
      const profiles = await App().ListImplantProfiles();
      if (!isCurrent(session)) return;
      if ((profiles || []).some(profile => profile.name === name)) {
        const confirmed = await uiConfirm(`Replace ${escapeHTML(name)}? This replaces the saved server-side profile configuration. Existing builds are not modified.`, { title: 'Replace profile', okLabel: 'Replace profile', danger: true });
        if (!isCurrent(session) || !confirmed) return;
      }
      await App().SaveImplantProfile(profileRequest(session, name));
      if (!isCurrent(session)) return;
      actionError.textContent = '';
      toast('ok', `Profile saved: ${name}`);
      if (typeof refreshProfilesList === 'function') refreshProfilesList();
    } catch (error) {
      if (isCurrent(session)) actionError.textContent = `Could not save profile: ${error}`;
    } finally {
      session.busy = false; session.saving = false;
      if (isCurrent(session)) refreshState(session);
    }
  }
  async function generate(session) {
    if (!isCurrent(session) || session.busy || Object.keys(session.errors || {}).length) return;
    session.busy = true; session.generating = true;
    const actionError = session.form.querySelector('#gen-action-error');
    const resultEl = session.form.querySelector('#gen-result');
    actionError.textContent = '';
    resultEl.textContent = '';
    refreshState(session);
    try {
      const result = await App().GenerateImplant(buildRequest(session.state));
      if (!isCurrent(session)) return;
      if (result.error) throw new Error(result.error);
      const name = result.name || result.file;
      const httpC2 = splitList(session.state.c2Url).some(endpoint => /^https?:\/\//i.test(endpoint.trim()));
      resultEl.innerHTML = `<span>[OK] Build created: ${escapeHTML(name)}</span> <button class="btn small" type="button">⬇ Save to disk</button>${httpC2 ? '<div class="gen-staging-hint"><span>HTTP C2 build created. Open Builds to include it in the HTTP staging allowlist. Staging URLs are first-stage downloads only, not C2 endpoints.</span><button class="btn small" type="button" data-gen-open-builds>Configure HTTP staging</button></div>' : ''}`;
      resultEl.querySelector('button').addEventListener('click', () => { if (isCurrent(session)) buildRegen(name); });
      resultEl.querySelector('[data-gen-open-builds]')?.addEventListener('click', () => { if (isCurrent(session) && typeof openBuildsPanel === 'function') openBuildsPanel(); });
      buildRegen(name);
    } catch (error) {
      if (isCurrent(session)) actionError.textContent = `Generation failed: ${error.message || error}`;
    } finally {
      session.busy = false; session.generating = false;
      if (isCurrent(session)) refreshState(session);
    }
  }

  return { open, defaults: cloneDefaults, prefillState, normalizeTarget, appendListenerEndpoint, canonicalEndpoint, buildRequest, validate, splitList };
});
