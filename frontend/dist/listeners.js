(function (root, factory) {
  'use strict';
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  if (root) root.ListenersUI = api;
})(typeof window !== 'undefined' ? window : globalThis, function () {
  'use strict';

  const PROTOCOLS = Object.freeze([
    Object.freeze({ kind: 'mtls', label: 'Mutual TLS', shortLabel: 'mTLS', description: 'Authenticated Sliver transport over mutual TLS.' }),
    Object.freeze({ kind: 'wireguard', label: 'WireGuard', shortLabel: 'WG', description: 'WireGuard transport with dedicated key exchange and TCP channels.' }),
    Object.freeze({ kind: 'dns', label: 'DNS', shortLabel: 'DNS', description: 'DNS tunneling for one or more authoritative domains.' }),
    Object.freeze({ kind: 'http', label: 'HTTP', shortLabel: 'HTTP', description: 'HTTP C2 listener with website and long-poll controls.' }),
    Object.freeze({ kind: 'https', label: 'HTTPS', shortLabel: 'HTTPS', description: 'TLS HTTP C2 with ACME, certificate, and JARM controls.' }),
    Object.freeze({ kind: 'stage', label: 'TCP stage', shortLabel: 'TCP', description: 'Generate a profile payload and serve it as a size-prefixed TCP stage.' }),
  ]);
  const COMPRESSION = Object.freeze([
    Object.freeze(['none', 'None']), Object.freeze(['zlib', 'Zlib']),
    Object.freeze(['gzip', 'Gzip']), Object.freeze(['deflate', 'Deflate level 9']),
  ]);
  const DEFAULT_PORTS = Object.freeze({ mtls: 8888, wireguard: 53, dns: 53, http: 80, https: 443, stage: 8443 });
  const MAX_SECONDS = 9223372036;

  function isProtocol(kind) { return PROTOCOLS.some(protocol => protocol.kind === kind); }
  function protocol(kind) { return PROTOCOLS.find(item => item.kind === kind) || PROTOCOLS[0]; }
  function defaults(kind = 'mtls', profileName = '') {
    if (!isProtocol(kind)) kind = 'mtls';
    return {
      kind, host: '0.0.0.0', port: DEFAULT_PORTS[kind],
      tunnelIp: '100.64.0.1', tcpCommsPort: 8888, keyExchangePort: 1337,
      domains: '', canaries: true, enforceOtp: true,
      domain: '', website: '', longPollTimeoutSeconds: 1, longPollJitterSeconds: 2,
      acme: false, randomizeJarm: kind === 'https', certificateToken: '',
      profileName, compression: 'none', aesKey: '', aesIv: '', rc4Key: '',
    };
  }
  function escapeHTML(value) {
    return value == null ? '' : String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;')
      .replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }
  function errorText(error) { return error && error.message ? error.message : String(error || 'Unknown error'); }
  function splitDomains(value) { return String(value || '').split(/[\s,]+/).map(value => value.trim()).filter(Boolean); }
  function trimTrailingDot(value) { return value.endsWith('.') ? value.slice(0, -1) : value; }
  function containsControl(value) { return /[\u0000-\u001f\u007f]/.test(value); }
  function isDNSName(value) {
    const normalized = trimTrailingDot(String(value || '').trim());
    if (!normalized || normalized.length > 253 || containsControl(normalized)) return false;
    return normalized.split('.').every(label => label.length > 0 && label.length <= 63 && /^[a-z0-9](?:[a-z0-9-]*[a-z0-9])?$/i.test(label));
  }
  function isIPv4(value) {
    const octets = String(value || '').split('.');
    return octets.length === 4 && octets.every(octet =>
      (octet === '0' || /^[1-9]\d{0,2}$/.test(octet)) && Number(octet) <= 255);
  }
  function validPort(value) { return Number.isSafeInteger(Number(value)) && Number(value) >= 1 && Number(value) <= 65535; }
  function validSeconds(value) { return Number.isSafeInteger(Number(value)) && Number(value) >= 0 && Number(value) <= MAX_SECONDS; }
  function utf8Length(value) { return new TextEncoder().encode(String(value || '')).length; }
  function validJobID(value) { return Number.isSafeInteger(Number(value)) && Number(value) >= 1 && Number(value) <= 4294967295; }

  function validate(draft, options = {}) {
    const errors = {};
    if (!String(draft.host || '').trim() || containsControl(String(draft.host || ''))) errors.host = 'Enter a valid bind host or address.';
    if (!validPort(draft.port)) errors.port = 'Use a whole number from 1 to 65535.';
    if (draft.kind === 'wireguard') {
      if (!isIPv4(String(draft.tunnelIp || '').trim())) errors.tunnelIp = 'Enter an IPv4 tunnel address, such as 100.64.0.1.';
      if (!validPort(draft.tcpCommsPort)) errors.tcpCommsPort = 'Use a whole number from 1 to 65535.';
      if (!validPort(draft.keyExchangePort)) errors.keyExchangePort = 'Use a whole number from 1 to 65535.';
      if (validPort(draft.tcpCommsPort) && validPort(draft.keyExchangePort) && Number(draft.tcpCommsPort) === Number(draft.keyExchangePort)) {
        errors.keyExchangePort = 'Key exchange and TCP comms need different ports.';
      }
    }
    if (draft.kind === 'dns') {
      const domains = splitDomains(draft.domains);
      if (!domains.length) errors.domains = 'Add at least one authoritative domain.';
      else if (domains.some(domain => !isDNSName(domain))) errors.domains = 'Use comma-separated DNS names, for example corp.example.com.';
    }
    if (draft.kind === 'http' || draft.kind === 'https') {
      if (String(draft.domain || '').trim() && !isDNSName(draft.domain)) errors.domain = 'Enter a valid domain name or leave this empty.';
      if (!validSeconds(draft.longPollTimeoutSeconds)) errors.longPollTimeoutSeconds = 'Use whole seconds from 0 to 9223372036.';
      if (!validSeconds(draft.longPollJitterSeconds)) errors.longPollJitterSeconds = 'Use whole seconds from 0 to 9223372036.';
      if (draft.website && (options.websiteStatus !== 'ready' || !(options.websiteNames || []).includes(draft.website))) {
        errors.website = 'Choose a website currently stored on this server.';
      }
      if (draft.kind === 'https' && draft.acme && !String(draft.domain || '').trim()) errors.domain = 'ACME requires a domain name.';
      if (draft.kind === 'https' && draft.acme && draft.certificateToken) errors.certificateToken = 'Choose ACME or a certificate pair, not both.';
    }
    if (draft.kind === 'stage') {
      if (options.profileStatus !== 'ready') {
        errors.profileName = options.profileStatus === 'error'
          ? 'Reload implant profiles before starting a TCP stage.'
          : 'Wait for the implant profile list to load.';
      } else if (!String(draft.profileName || '').trim()) errors.profileName = 'Choose an implant profile for the stage payload.';
      else if (!(options.profileNames || []).includes(draft.profileName)) errors.profileName = 'Choose a profile currently stored on this server.';
      if (!COMPRESSION.some(option => option[0] === draft.compression)) errors.compression = 'Choose a supported compression method.';
      const aesBytes = utf8Length(draft.aesKey), ivBytes = utf8Length(draft.aesIv), rc4Bytes = utf8Length(draft.rc4Key);
      if (draft.aesKey && draft.rc4Key) errors.form = 'AES and RC4 encryption cannot be enabled together.';
      if (draft.aesKey && aesBytes !== 16 && aesBytes !== 32) errors.aesKey = 'AES key must be exactly 16 or 32 UTF-8 bytes.';
      if (draft.aesIv && !draft.aesKey) errors.aesIv = 'An AES IV requires an AES key.';
      else if (draft.aesIv && ivBytes !== 16) errors.aesIv = 'AES IV must be exactly 16 UTF-8 bytes.';
      if (draft.rc4Key && (rc4Bytes < 1 || rc4Bytes > 256)) errors.rc4Key = 'RC4 key must be between 1 and 256 UTF-8 bytes.';
    }
    return errors;
  }

  function buildRequest(draft) {
    const host = String(draft.host || '').trim(), port = Number(draft.port);
    if (draft.kind === 'mtls') return { kind: 'mtls', host, port };
    if (draft.kind === 'wireguard') return {
      kind: 'wireguard', host, port, tunnelIp: String(draft.tunnelIp || '').trim(),
      tcpCommsPort: Number(draft.tcpCommsPort), keyExchangePort: Number(draft.keyExchangePort),
    };
    if (draft.kind === 'dns') return {
      kind: 'dns', host, port, domains: splitDomains(draft.domains).join(', '),
      canaries: !!draft.canaries, enforceOtp: !!draft.enforceOtp,
    };
    if (draft.kind === 'http' || draft.kind === 'https') return {
      kind: draft.kind, host, port, domain: trimTrailingDot(String(draft.domain || '').trim()),
      website: draft.website || '', enforceOtp: !!draft.enforceOtp,
      longPollTimeoutSeconds: Number(draft.longPollTimeoutSeconds), longPollJitterSeconds: Number(draft.longPollJitterSeconds),
      acme: draft.kind === 'https' && !!draft.acme, randomizeJarm: draft.kind === 'https' && !!draft.randomizeJarm,
      certificateToken: draft.kind === 'https' ? String(draft.certificateToken || '') : '',
    };
    if (draft.kind === 'stage') return {
      kind: 'stage', host, port, profileName: String(draft.profileName || '').trim(), compression: draft.compression,
      aesKey: String(draft.aesKey || ''), aesIv: String(draft.aesIv || ''), rc4Key: String(draft.rc4Key || ''),
    };
    throw new Error('Unsupported listener protocol.');
  }

  function reviewedJobs(jobs, jobID) {
    const current = Array.isArray(jobs) ? jobs.filter(job => job && validJobID(job.id)) : [];
    const unique = [...new Map(current.map(job => [Number(job.id), job])).values()];
    if (jobID == null) return unique.sort((left, right) => Number(left.id) - Number(right.id));
    return unique.filter(job => Number(job.id) === Number(jobID));
  }
  function jobDomains(job) {
    return (Array.isArray(job && job.domains) ? job.domains : [])
      .map(domain => String(domain || '').trim()).filter(Boolean);
  }
  function jobHost(job) {
    const domains = jobDomains(job);
    return domains.length ? domains.join(', ') : 'All interfaces';
  }
  function protocolLabel(name, protocol = '', profileName = '') {
    const normalizedName = String(name || '').trim().toLowerCase();
    const normalizedProtocol = String(protocol || '').trim().toLowerCase();
    const named = { mtls: 'mTLS', http: 'HTTP', https: 'HTTPS', dns: 'DNS', wg: 'WG', wireguard: 'WG' };
    if (named[normalizedName]) return named[normalizedName];
    if (['tcp', 'stage', 'stage-listener'].includes(normalizedName) ||
        (normalizedProtocol === 'tcp' && String(profileName || '').trim())) return 'TCP stage';
    if (normalizedProtocol) return normalizedProtocol.toUpperCase();
    return String(name || '—').toUpperCase();
  }

  function errorMarkup(name) {
    return `<p id="lis-${name}-error" class="lis-error" data-lis-error="${name}" role="status" aria-live="polite" aria-atomic="true"></p>`;
  }
  function field(label, name, options = {}) {
    const type = options.type || 'text';
    const description = options.description ? `<small id="lis-${name}-description">${options.description}</small>` : '';
    const describedBy = `${options.description ? `lis-${name}-description ` : ''}lis-${name}-error`;
    const placeholder = options.placeholder ? ` placeholder="${escapeHTML(options.placeholder)}"` : '';
    const limits = `${options.min != null ? ` min="${options.min}"` : ''}${options.max != null ? ` max="${options.max}"` : ''}`;
    const autocomplete = type === 'password' ? ' autocomplete="off"' : '';
    return `<div class="lis-field"><label for="lis-${name}">${label}</label><input id="lis-${name}" name="${name}" data-lis-field="${name}" type="${type}"${placeholder}${limits}${autocomplete} aria-describedby="${describedBy}" aria-invalid="false"/>${description}${errorMarkup(name)}</div>`;
  }
  function selectField(label, name, options, description = '') {
    const describedBy = `${description ? `lis-${name}-description ` : ''}lis-${name}-error`;
    return `<div class="lis-field"><label for="lis-${name}">${label}</label><select id="lis-${name}" name="${name}" data-lis-field="${name}" aria-describedby="${describedBy}" aria-invalid="false">${options.map(option => `<option value="${escapeHTML(option[0])}"${option[2] ? ' data-no-i18n' : ''}>${escapeHTML(option[1])}</option>`).join('')}</select>${description ? `<small id="lis-${name}-description">${description}</small>` : ''}${errorMarkup(name)}</div>`;
  }
  function toggle(label, name, description) {
    return `<label class="lis-toggle" for="lis-${name}"><span><strong>${label}</strong><small id="lis-${name}-description">${description}</small></span><input id="lis-${name}" name="${name}" data-lis-field="${name}" type="checkbox" role="switch" aria-describedby="lis-${name}-description"/></label>`;
  }
  function sectionLabel(title) { return `<h3 class="lis-section-label">${title}</h3>`; }

  function protocolFields(create) {
    const draft = create.draft;
    if (draft.kind === 'mtls') return '';
    if (draft.kind === 'wireguard') return `<section class="lis-protocol-section">${sectionLabel('WireGuard channels')}<div class="lis-grid lis-grid-three">
      ${field('Tunnel IP', 'tunnelIp', { placeholder: '100.64.0.1' })}
      ${field('TCP comms port', 'tcpCommsPort', { type: 'number', min: 1, max: 65535 })}
      ${field('Key exchange port', 'keyExchangePort', { type: 'number', min: 1, max: 65535 })}
    </div></section>`;
    if (draft.kind === 'dns') return `<section class="lis-protocol-section">${sectionLabel('DNS transport')}
      ${field('Authoritative domains', 'domains', { placeholder: 'c2.example.com, fallback.example.net', description: 'Separate multiple authoritative domains with commas or spaces. Trailing dots are added by the backend.' })}
      <div class="lis-toggle-grid">${toggle('DNS canaries', 'canaries', 'Enable DNS canary behavior for this listener.')}${toggle('Enforce OTP', 'enforceOtp', 'Require one-time-password authentication for new implants.')}</div>
    </section>`;
    if (draft.kind === 'http' || draft.kind === 'https') {
      const websiteOptions = [['', 'No website'], ...create.websiteNames.map(name => [name, name, true])];
      const websiteDescription = create.websiteStatus === 'loading' ? 'Loading websites from the server…' :
        create.websiteStatus === 'error' ? 'Unable to load websites. Retry or use no website.' :
        create.websiteNames.length ? 'Choose a server website or use no website.' : 'No websites are stored on this server.';
      const websiteError = create.websiteStatus === 'error' ? `<div class="lis-inline-alert" role="alert"><span>${escapeHTML(create.websiteError || 'Unable to list websites from the server.')}</span><button class="btn small" type="button" data-lis-action="retry-websites">Retry website list</button></div>` : '';
      return `<section class="lis-protocol-section">${sectionLabel('HTTP transport')}<div class="lis-grid">
        ${field('Domain', 'domain', { placeholder: 'c2.example.com', description: draft.kind === 'https' && draft.acme ? 'Required for ACME issuance.' : '' })}
        <div>${selectField('Website profile', 'website', websiteOptions, websiteDescription)}${websiteError}</div>
      </div><div class="lis-grid">
        ${field('Long-poll timeout (s)', 'longPollTimeoutSeconds', { type: 'number', min: 0, max: MAX_SECONDS, description: 'Maximum server wait before returning a poll response.' })}
        ${field('Long-poll jitter (s)', 'longPollJitterSeconds', { type: 'number', min: 0, max: MAX_SECONDS, description: 'Randomized delay added to long-poll responses.' })}
      </div><div class="lis-toggle-grid">${toggle('Enforce OTP', 'enforceOtp', 'Require one-time-password authentication for new implants.')}
      ${draft.kind === 'https' ? toggle('ACME certificate', 'acme', 'Request and manage a public TLS certificate with ACME.') + toggle('Randomize JARM', 'randomizeJarm', "Randomize the listener's TLS JARM fingerprint.") : ''}</div>
      ${draft.kind === 'https' ? `<div class="lis-certificate"><div><strong>Custom certificate pair</strong>${create.certificatePair ? `<small id="lis-certificate-description" data-no-i18n>${escapeHTML(create.certificatePair.certificateName)} · ${escapeHTML(create.certificatePair.keyName)}</small>` : `<small id="lis-certificate-description">${draft.acme ? 'Disabled while ACME is enabled' : 'Optional PEM certificate and private key'}</small>`}</div><button class="btn small" type="button" data-lis-action="choose-certificate" aria-describedby="lis-certificate-description lis-certificateToken-error">${create.certificatePair ? 'Replace pair' : 'Choose pair'}</button>${errorMarkup('certificateToken')}</div>` : ''}
      </section>`;
    }
    const profileOptions = create.profileNames.length ? create.profileNames.map(name => [name, name, true]) : [['', create.profileStatus === 'loading' ? 'Loading profiles…' : 'No profiles available']];
    const profileError = create.profileStatus === 'error' ? `<div class="lis-inline-alert" role="alert"><span>${escapeHTML(create.profileError || 'Unable to list implant profiles.')}</span><button class="btn small" type="button" data-lis-action="retry-profiles">Retry profile list</button></div>` : '';
    const profileRetry = create.profileStatus === 'ready' ? '<div class="lis-profile-retry"><button class="btn small" type="button" data-lis-action="retry-profiles">Retry profile list</button></div>' : '';
    return `<section class="lis-protocol-section">${sectionLabel('Stage payload')}<div class="lis-grid">
      <div>${selectField('Implant profile', 'profileName', profileOptions, 'The server generates this profile as the stage payload.')}${profileError}${profileRetry}</div>
      ${selectField('Compression', 'compression', COMPRESSION, 'Applied before encryption and size prefixing.')}
    </div><div class="lis-encryption"><div><strong>Optional stage encryption</strong><small>Use AES or RC4, never both.</small></div><div class="lis-grid">
      ${field('AES key', 'aesKey', { type: 'password', placeholder: '16 or 32 UTF-8 bytes' })}
      ${field('AES IV', 'aesIv', { type: 'password', placeholder: 'Optional 16-byte IV', description: 'Empty uses sixteen zero bytes.' })}
    </div>${field('RC4 key', 'rc4Key', { type: 'password', placeholder: '1 to 256 UTF-8 bytes' })}</div></section>`;
  }

  function createMarkup(create) {
    const selected = protocol(create.draft.kind);
    return `<div class="lis-create-overlay" data-lis-action="backdrop-close"><form id="lis-create-form" class="lis-create-dialog" role="dialog" aria-modal="true" aria-labelledby="lis-create-title" aria-describedby="lis-protocol-description" novalidate>
      <header class="lis-create-head"><div><h2 id="lis-create-title">Start a listener</h2><p id="lis-protocol-description">${selected.description}</p></div><button class="lis-dialog-close" type="button" data-lis-action="close-create" aria-label="Close listener dialog">×</button></header>
      <div class="lis-create-body"><div id="lis-form-error" class="lis-form-error" data-lis-error="form" role="alert"></div>
        ${selectField('Protocol', 'kind', PROTOCOLS.map(item => [item.kind, item.label]))}
        <div class="lis-grid lis-endpoint">${field('Bind host', 'host', { placeholder: '0.0.0.0' })}${field('Listener port', 'port', { type: 'number', min: 1, max: 65535 })}</div>
        <div id="lis-protocol-fields">${protocolFields(create)}</div>
      </div><footer class="lis-create-footer">${create.draft.kind === 'stage' ? '<p>The server generates the selected profile before binding the TCP listener.</p>' : '<span></span>'}<div><button class="btn" type="button" data-lis-action="close-create">Cancel</button><button id="lis-start" class="btn accent" type="submit">Start listener</button></div></footer>
    </form></div>`;
  }

  function pageMarkup() {
    return `<section id="lis-page" class="lis-page" aria-labelledby="lis-heading">
      <div class="lis-content"><header class="lis-heading"><div><div class="lis-eyebrow">Operations</div><h1 id="lis-heading">Jobs &amp; listeners</h1><p>Start transport listeners, monitor server jobs, and respond to live gRPC events.</p></div><button class="btn accent" type="button" data-lis-action="new">+ New listener</button></header>
      <div id="lis-feedback" class="lis-feedback" role="alert" hidden></div>
      <div class="lis-workspace"><section class="lis-card lis-jobs" aria-labelledby="lis-jobs-title"><header class="lis-card-head"><div><h2 id="lis-jobs-title">Active server jobs</h2><p><span id="lis-job-count" data-no-i18n>0</span> <span id="lis-job-count-label">listeners on this backend</span></p></div><button id="lis-stop-all" class="btn small danger" type="button" data-lis-action="stop-all">Stop all</button></header>
        <div class="lis-table-wrap"><table class="lis-table" aria-label="Active Sliver jobs"><thead><tr><th>Protocol</th><th>Host</th><th>Domains</th><th>Port</th><th>Profile</th><th><span class="lis-sr-only">Actions</span></th></tr></thead><tbody id="lis-jobs-body"></tbody></table></div>
      </section><aside class="lis-card lis-events" aria-labelledby="lis-events-title"><header class="lis-card-head"><div><h2 id="lis-events-title">Recent events</h2><p>Live updates from the gRPC event stream</p></div></header><ol id="lis-events-list" class="lis-events-list" aria-label="Recent events" aria-live="polite" aria-relevant="additions"></ol></aside></div>
      </div><div id="lis-create-root"></div>
    </section>`;
  }

  let active = null;
  function isCurrent(session) {
    const overlay = typeof document !== 'undefined' ? document.getElementById('modal-overlay') : null;
    return active === session && !session.closed && session.page.isConnected && !(overlay && overlay.classList.contains('hidden'));
  }
  function isCreateCurrent(session, create) { return isCurrent(session) && session.create === create && !create.closed; }
  function invalidate(session) {
    if (!session || session.closed) return;
    session.closed = true;
    if (session.create) session.create.closed = true;
    session.observer?.disconnect();
    if (active === session) active = null;
  }
  function watch(session) {
    const overlay = document.getElementById('modal-overlay');
    if (!overlay || typeof MutationObserver === 'undefined') return;
    session.observer = new MutationObserver(() => { if (!isCurrent(session)) invalidate(session); });
    session.observer.observe(overlay, { attributes: true, attributeFilter: ['class'], childList: true, subtree: true });
  }
  function feedback(session, message = '') {
    if (!isCurrent(session)) return;
    const element = document.getElementById('lis-feedback');
    element.textContent = message;
    element.hidden = !message;
  }
  function emptyRow(message, description, action = false) {
    return `<tr><td colspan="6"><div class="lis-empty"><strong>${message}</strong><p>${description}</p>${action ? '<button class="btn small" type="button" data-lis-action="new">+ Start listener</button>' : ''}</div></td></tr>`;
  }
  function renderJobs(session) {
    if (!isCurrent(session)) return;
    const body = document.getElementById('lis-jobs-body');
    document.getElementById('lis-job-count').textContent = String(session.jobs.length);
    document.getElementById('lis-job-count-label').textContent = session.jobs.length === 1 ? 'listener on this backend' : 'listeners on this backend';
    document.getElementById('lis-stop-all').disabled = session.busy || session.loadingJobs || !session.jobs.length;
    session.page.querySelectorAll('[data-lis-action="new"]').forEach(button => { button.disabled = session.busy; });
    if (session.loadingJobs) {
      body.innerHTML = emptyRow('Loading active jobs…', 'Reading the current server inventory.');
      return;
    }
    if (!session.jobs.length) {
      body.innerHTML = emptyRow('No active jobs', 'Start a listener to accept new Sliver connections on this backend.', true);
      return;
    }
    body.innerHTML = session.jobs.map(job => {
      const domains = jobDomains(job);
      const name = job.description || job.name || 'Sliver listener';
      const host = jobHost(job);
      return `<tr><td><span class="lis-protocol" data-no-i18n>${escapeHTML(protocolLabel(job.name, job.protocol, job.profileName))}</span><small data-no-i18n>#${Number(job.id)} · ${escapeHTML(job.name || name)}</small></td><td${domains.length ? ' data-no-i18n' : ''} title="${escapeHTML(host)}">${escapeHTML(host)}</td><td data-no-i18n title="${escapeHTML(domains.join(', '))}">${domains.length ? escapeHTML(domains.join(', ')) : '—'}</td><td data-no-i18n>${Number(job.port) || 0}</td><td data-no-i18n title="${escapeHTML(job.profileName || '')}">${escapeHTML(job.profileName || '—')}</td><td><button class="btn small danger lis-stop" type="button" data-lis-action="stop" data-job-id="${Number(job.id)}" aria-label="Stop job #${Number(job.id)}" title="Stop job #${Number(job.id)}"${session.busy ? ' disabled' : ''}>Stop</button></td></tr>`;
    }).join('');
  }
  function renderEvents(events) {
    if (!active || !isCurrent(active)) return;
    const list = document.getElementById('lis-events-list');
    if (!list) return;
    const current = Array.isArray(events) ? events : [];
    if (!current.length) {
      list.innerHTML = '<li class="lis-empty"><strong>Waiting for activity</strong><p>Job, session, beacon, and listener events will appear here in real time.</p></li>';
      return;
    }
    list.innerHTML = current.map(event => `<li class="lis-event"><div><time data-no-i18n>${escapeHTML(event.time || '')}</time><span data-no-i18n>${escapeHTML(event.type || 'unknown')}</span></div><p data-no-i18n>${escapeHTML(event.detail || '')}</p></li>`).join('');
  }

  function createOptions(create) {
    return { websiteStatus: create.websiteStatus, websiteNames: create.websiteNames, profileStatus: create.profileStatus, profileNames: create.profileNames };
  }
  function renderCreateState(session, create) {
    if (!isCreateCurrent(session, create)) return;
    const form = document.getElementById('lis-create-form');
    const busy = create.starting || create.choosing;
    create.errors = validate(create.draft, createOptions(create));
    form.setAttribute('aria-busy', busy ? 'true' : 'false');
    form.querySelectorAll('[data-lis-error]').forEach(element => {
      const key = element.dataset.lisError;
      const message = key === 'form' ? (create.formError || create.errors.form || '') :
        key === 'certificateToken' ? (create.certificateError || create.errors.certificateToken || '') : (create.errors[key] || '');
      element.textContent = message;
      if (element.id === 'lis-form-error') element.hidden = !message;
    });
    form.querySelectorAll('[data-lis-field]').forEach(control => {
      const message = control.name === 'certificateToken' ? (create.certificateError || create.errors.certificateToken) : create.errors[control.name];
      control.setAttribute('aria-invalid', message ? 'true' : 'false');
      control.disabled = busy || (control.name === 'website' && create.websiteStatus === 'loading') ||
        (control.name === 'profileName' && (create.profileStatus !== 'ready' || !create.profileNames.length));
    });
    form.querySelectorAll('button').forEach(button => { button.disabled = busy; });
    const choose = form.querySelector('[data-lis-action="choose-certificate"]');
    if (choose) {
      choose.disabled = busy || create.draft.acme;
      choose.textContent = create.choosing ? 'Choosing…' : create.certificatePair ? 'Replace pair' : 'Choose pair';
    }
    const start = document.getElementById('lis-start');
    start.disabled = busy || Object.keys(create.errors).length > 0;
    start.textContent = create.starting ? 'Starting…' : 'Start listener';
  }
  function renderCreate(session, create) {
    if (!isCreateCurrent(session, create)) return;
    document.getElementById('lis-create-root').innerHTML = createMarkup(create);
    const form = document.getElementById('lis-create-form');
    Object.keys(create.draft).forEach(name => {
      const control = form.elements[name];
      if (!control) return;
      if (control.type === 'checkbox') control.checked = !!create.draft[name];
      else control.value = create.draft[name] == null ? '' : String(create.draft[name]);
    });
    renderCreateState(session, create);
  }
  function closeCreate(session, force = false) {
    const create = session.create;
    if (!create || (!force && (create.starting || create.choosing))) return;
    create.closed = true;
    create.profileRequest++;
    create.websiteRequest++;
    create.certificateRequest++;
    session.create = null;
    if (isCurrent(session)) document.getElementById('lis-create-root').innerHTML = '';
  }
  function openCreate(session) {
    if (!isCurrent(session) || session.busy) return;
    closeCreate(session, true);
    const create = {
      closed: false, starting: false, choosing: false, draft: defaults('mtls', session.profileNames[0] || ''),
      certificatePair: null, certificateRequest: 0, profileRequest: 0, websiteRequest: 0,
      profileStatus: 'idle', profileNames: [], profileError: '', websiteStatus: 'idle', websiteNames: [], websiteError: '', errors: {}, formError: '', certificateError: '',
    };
    session.create = create;
    renderCreate(session, create);
    loadProfiles(session, create);
    document.getElementById('lis-kind')?.focus();
  }
  async function loadProfiles(session, create) {
    if (!isCreateCurrent(session, create)) return;
    const request = ++create.profileRequest;
    create.profileStatus = 'loading'; create.profileError = '';
    renderCreate(session, create);
    try {
      const profiles = await App().ListImplantProfiles();
      if (!isCreateCurrent(session, create) || request !== create.profileRequest) return;
      create.profileNames = [...new Set((profiles || []).map(profile => profile.name).filter(Boolean))].sort((left, right) => left.localeCompare(right));
      create.profileStatus = 'ready';
      session.profileNames = create.profileNames.slice();
      if (create.draft.kind === 'stage' && !create.profileNames.includes(create.draft.profileName)) create.draft.profileName = create.profileNames[0] || '';
    } catch (error) {
      if (!isCreateCurrent(session, create) || request !== create.profileRequest) return;
      create.profileNames = []; create.profileStatus = 'error'; create.profileError = errorText(error);
      if (create.draft.kind === 'stage') create.draft.profileName = '';
    }
    renderCreate(session, create);
  }
  async function loadWebsites(session, create) {
    if (!isCreateCurrent(session, create) || !['http', 'https'].includes(create.draft.kind)) return;
    const request = ++create.websiteRequest;
    create.websiteStatus = 'loading'; create.websiteError = ''; create.websiteNames = [];
    renderCreate(session, create);
    try {
      const websites = await App().ListWebsites();
      if (!isCreateCurrent(session, create) || request !== create.websiteRequest) return;
      create.websiteNames = [...new Set((websites || []).map(website => website.name).filter(Boolean))].sort((left, right) => left.localeCompare(right));
      create.websiteStatus = 'ready';
      if (create.draft.website && !create.websiteNames.includes(create.draft.website)) create.draft.website = '';
    } catch (error) {
      if (!isCreateCurrent(session, create) || request !== create.websiteRequest) return;
      create.websiteNames = []; create.websiteStatus = 'error'; create.websiteError = errorText(error);
    }
    renderCreate(session, create);
  }
  function changeProtocol(session, create, kind) {
    if (!isProtocol(kind) || create.starting || create.choosing) return;
    const host = create.draft.host;
    create.draft = defaults(kind, create.profileNames[0] || '');
    create.draft.host = host;
    create.certificatePair = null;
    create.certificateError = '';
    create.formError = '';
    create.certificateRequest++;
    create.websiteRequest++;
    create.websiteStatus = 'idle'; create.websiteNames = []; create.websiteError = '';
    renderCreate(session, create);
    if (kind === 'http' || kind === 'https') loadWebsites(session, create);
  }
  async function chooseCertificate(session, create) {
    if (!isCreateCurrent(session, create) || create.starting || create.choosing || create.draft.kind !== 'https' || create.draft.acme) return;
    const request = ++create.certificateRequest;
    create.choosing = true;
    create.certificateError = '';
    renderCreateState(session, create);
    try {
      const selection = await App().ChooseCertificatePair();
      if (!isCreateCurrent(session, create) || request !== create.certificateRequest) return;
      if (!selection || !selection.token) throw new Error('Unable to load that certificate pair.');
      create.certificatePair = { token: selection.token, certificateName: selection.certificateName || '', keyName: selection.keyName || '' };
      create.certificateError = '';
      create.draft.certificateToken = selection.token;
      create.choosing = false;
      renderCreate(session, create);
    } catch (error) {
      if (!isCreateCurrent(session, create) || request !== create.certificateRequest) return;
      create.choosing = false;
      create.certificateError = errorText(error);
      renderCreateState(session, create);
    } finally {
      if (isCreateCurrent(session, create) && request === create.certificateRequest) {
        create.choosing = false;
        renderCreateState(session, create);
      }
    }
  }
  async function start(session, create) {
    if (!isCreateCurrent(session, create) || create.starting || create.choosing) return;
    create.formError = '';
    const errors = validate(create.draft, createOptions(create));
    create.errors = errors;
    renderCreateState(session, create);
    if (Object.keys(errors).length) return;
    create.starting = true;
    renderCreateState(session, create);
    const request = buildRequest(create.draft);
    try {
      const result = await App().StartListener(request);
      if (!isCreateCurrent(session, create)) return;
      create.starting = false;
      const id = result && result.job && validJobID(result.job.id) ? Number(result.job.id) : null;
      const label = protocol(request.kind).shortLabel;
      closeCreate(session);
      feedback(session);
      toast('ok', `${label} listener started${id ? ` as job #${id}` : ''}.`);
      await refreshJobs(session);
    } catch (error) {
      if (!isCreateCurrent(session, create)) return;
      const hadCertificate = request.kind === 'https' && !!request.certificateToken;
      create.formError = `Unable to start listener: ${errorText(error)}`;
      if (hadCertificate) {
        create.draft.certificateToken = '';
        create.certificatePair = null;
        create.certificateRequest++;
        create.certificateError = 'The previous certificate selection was cleared. Choose the pair again before retrying.';
        renderCreate(session, create);
      }
    } finally {
      if (isCreateCurrent(session, create)) {
        create.starting = false;
        renderCreateState(session, create);
      }
    }
  }

  async function refreshJobs(session) {
    if (!isCurrent(session)) return;
    const request = ++session.jobsRequest;
    session.loadingJobs = true;
    renderJobs(session);
    try {
      const jobs = await App().ListJobs();
      if (!isCurrent(session) || request !== session.jobsRequest) return;
      session.jobs = reviewedJobs(jobs);
      session.jobsError = '';
    } catch (error) {
      if (!isCurrent(session) || request !== session.jobsRequest) return;
      session.jobs = [];
      session.jobsError = errorText(error);
      feedback(session, `Unable to load active jobs: ${session.jobsError}`);
    } finally {
      if (isCurrent(session) && request === session.jobsRequest) {
        session.loadingJobs = false;
        renderJobs(session);
      }
    }
  }
  async function stop(session, jobID = null) {
    if (!isCurrent(session) || session.busy) return;
    session.busy = true;
    feedback(session);
    renderJobs(session);
    let reviewed = [];
    try {
      const latest = await App().ListJobs();
      if (!isCurrent(session)) return;
      reviewed = reviewedJobs(latest, jobID);
      if (!reviewed.length) {
        feedback(session, jobID == null ? 'No active jobs to stop.' : `Job #${Number(jobID)} is no longer active.`);
        await refreshJobs(session);
        return;
      }
      const ids = reviewed.map(job => Number(job.id));
      const idText = ids.map(id => `#${id}`).join(', ');
      const confirmed = await uiConfirm(`Stop jobs ${idText}? Existing implant sessions are not terminated, but they may lose their callback path. Only these reviewed job IDs will be stopped.`, {
        title: jobID == null ? 'Stop all reviewed server jobs?' : 'Stop this reviewed server job?',
        okLabel: jobID == null ? `Stop ${ids.length} ${ids.length === 1 ? 'job' : 'jobs'}` : `Stop job #${ids[0]}`, danger: true,
      });
      if (!isCurrent(session) || !confirmed) return;
      await App().StopJobs(ids);
      if (!isCurrent(session)) return;
      toast('ok', `Stopped jobs: ${idText}`);
      await refreshJobs(session);
    } catch (error) {
      if (isCurrent(session)) feedback(session, `Unable to stop jobs: ${errorText(error)}`);
    } finally {
      if (isCurrent(session)) {
        session.busy = false;
        renderJobs(session);
      }
    }
  }

  function bind(session) {
    session.page.addEventListener('click', event => {
      const button = event.target.closest('[data-lis-action]');
      if (!button || !isCurrent(session)) return;
      const action = button.dataset.lisAction;
      if (action === 'backdrop-close' && event.target !== button) return;
      if (action === 'new') openCreate(session);
      else if (action === 'close-create' || action === 'backdrop-close') closeCreate(session);
      else if (action === 'stop') stop(session, Number(button.dataset.jobId));
      else if (action === 'stop-all') stop(session);
      else if (action === 'retry-profiles' && session.create) loadProfiles(session, session.create);
      else if (action === 'retry-websites' && session.create) loadWebsites(session, session.create);
      else if (action === 'choose-certificate' && session.create) chooseCertificate(session, session.create);
    });
    const update = event => {
      const create = session.create, control = event.target;
      if (!create || !isCreateCurrent(session, create) || !control.name || create.starting || create.choosing) return;
      if (control.name === 'kind') {
        if (event.type === 'change') changeProtocol(session, create, control.value);
        return;
      }
      if (!(control.name in create.draft)) return;
      create.draft[control.name] = control.type === 'checkbox' ? control.checked : control.value;
      create.formError = '';
      if (control.name === 'acme') {
        if (control.checked) {
          create.draft.certificateToken = '';
          create.certificatePair = null;
          create.certificateError = '';
          create.certificateRequest++;
        }
        renderCreate(session, create);
        return;
      }
      renderCreateState(session, create);
    };
    session.page.addEventListener('input', update);
    session.page.addEventListener('change', update);
    session.page.addEventListener('submit', event => {
      if (event.target.id !== 'lis-create-form') return;
      event.preventDefault();
      if (session.create) start(session, session.create);
    });
  }

  async function open() {
    if (typeof openViewPanel !== 'function') return;
    invalidate(active);
    openViewPanel('_listeners', 'Jobs & listeners', pageMarkup());
    const page = document.getElementById('lis-page');
    if (!page) return;
    const session = {
      page, closed: false, observer: null, create: null, jobs: [], jobsRequest: 0,
      loadingJobs: false, jobsError: '', busy: false, profileNames: [],
    };
    active = session;
    watch(session);
    page.closest('.modal-body')?.classList.add('lis-modal-body');
    bind(session);
    renderJobs(session);
    renderEvents(typeof eventLog !== 'undefined' ? eventLog : []);
    await refreshJobs(session);
  }

  return { open, defaults, validate, buildRequest, reviewedJobs, renderEvents, splitDomains, protocolLabel, protocols: PROTOCOLS };
});
