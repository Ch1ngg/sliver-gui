(function (root, factory) {
  'use strict';
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  if (root) root.ExtensionsUI = api;
})(typeof window !== 'undefined' ? window : globalThis, function () {
  'use strict';

  const state = {
    installed: [],
    installedStatus: 'idle',
    installedError: '',
    armory: [],
    armoryStatus: 'idle',
    armoryError: '',
    filter: '',
    busy: false,
  };

  function currentPanel() {
    const overlay = typeof document !== 'undefined' ? document.getElementById('modal-overlay') : null;
    return !!(overlay && !overlay.classList.contains('hidden') && document.getElementById('ext-page'));
  }

  function groupInstalled(commands) {
    const groups = new Map();
    const list = Array.isArray(commands) ? commands.slice() : [];
    list.sort((left, right) => String(left.extension || '').localeCompare(String(right.extension || '')) || String(left.command || '').localeCompare(String(right.command || '')));
    for (const command of list) {
      const name = String(command.extension || '').trim();
      if (!name) continue;
      if (!groups.has(name)) groups.set(name, { name, version: command.version || '', author: command.author || '', commands: [] });
      groups.get(name).commands.push(command);
    }
    return [...groups.values()];
  }

  function filterArmory(packages, query) {
    const q = String(query || '').trim().toLowerCase();
    const list = Array.isArray(packages) ? packages.slice() : [];
    if (!q) return list;
    return list.filter(pkg => [pkg.name, pkg.description, pkg.type].some(value => String(value || '').toLowerCase().includes(q)));
  }

  function button(label, className, handler) {
    const el = document.createElement('button');
    el.type = 'button';
    el.className = className || 'btn small';
    el.textContent = label;
    el.addEventListener('click', handler);
    return el;
  }

  function message(text, error = false) {
    const el = document.createElement('div');
    el.className = error ? 'ext-message error' : 'ext-message';
    el.textContent = text;
    return el;
  }

  function pageMarkup() {
    return `<div id="ext-page" class="ext-page">
      <header class="gen-heading">
        <div><div class="gen-eyebrow">Tooling</div><h1>Extensions &amp; Armory</h1><p>Install local extensions, review installed commands, and manage armory extension packages.</p></div>
        <button id="ext-refresh-all" class="btn" type="button">Refresh</button>
      </header>
      <div class="ext-grid">
        <section class="gen-card" aria-labelledby="ext-installed-title">
          <div class="gen-card-head"><span class="gen-section-icon">⌘</span><div><h2 id="ext-installed-title">Installed extensions</h2><p>Commands available through the extension runner.</p></div></div>
          <div class="ext-actions">
            <button id="ext-install-archive" class="btn small accent" type="button">Install .tar.gz</button>
            <button id="ext-install-folder" class="btn small" type="button">Install folder</button>
          </div>
          <div id="ext-installed" class="ext-list"><div class="ext-message">Loading installed extensions…</div></div>
        </section>
        <section class="gen-card" aria-labelledby="ext-armory-title">
          <div class="gen-card-head"><span class="gen-section-icon">▣</span><div><h2 id="ext-armory-title">Armory</h2><p>Extension packages published by the sliverarmory project.</p></div></div>
          <div class="ext-actions ext-armory-toolbar">
            <input id="ext-armory-search" class="ext-search" type="search" placeholder="Search packages…" autocomplete="off"/>
            <button id="ext-armory-refresh" class="btn small" type="button">Refresh</button>
          </div>
          <div id="ext-armory" class="ext-list"><div class="ext-message">Loading armory packages…</div></div>
        </section>
      </div>
    </div>`;
  }

  function renderInstalled() {
    const container = document.getElementById('ext-installed');
    if (!container) return;
    container.innerHTML = '';
    if (state.installedStatus === 'loading') return void container.appendChild(message('Loading installed extensions…'));
    if (state.installedStatus === 'error') return void container.appendChild(message(state.installedError || 'Unable to list installed extensions', true));
    const groups = groupInstalled(state.installed);
    if (!groups.length) return void container.appendChild(message('No extensions installed. Install a local extension or choose one from the Armory.'));
    groups.forEach(group => {
      const card = document.createElement('div');
      card.className = 'ext-installed-item';
      const head = document.createElement('div');
      head.className = 'ext-item-head';
      const title = document.createElement('div');
      title.className = 'ext-item-title';
      const name = document.createElement('strong');
      name.textContent = group.name;
      const meta = document.createElement('small');
      meta.textContent = [group.version ? `v${group.version}` : '', group.author || '', `${group.commands.length} command${group.commands.length === 1 ? '' : 's'}`].filter(Boolean).join(' · ');
      title.append(name, meta);
      const remove = button('Remove', 'btn small danger', () => removeExtension(group.name));
      head.append(title, remove);
      const commands = document.createElement('div');
      commands.className = 'ext-command-list';
      group.commands.forEach(command => {
        const row = document.createElement('div');
        row.className = 'ext-command';
        const cmd = document.createElement('code');
        cmd.textContent = command.command || '';
        const detail = document.createElement('span');
        detail.textContent = [command.isBof ? 'BOF' : '', command.args || '', command.help || ''].filter(Boolean).join(' · ');
        row.append(cmd, detail);
        commands.appendChild(row);
      });
      card.append(head, commands);
      container.appendChild(card);
    });
  }

  function renderArmory() {
    const container = document.getElementById('ext-armory');
    if (!container) return;
    container.innerHTML = '';
    if (state.armoryStatus === 'loading') return void container.appendChild(message('Loading armory packages…'));
    if (state.armoryStatus === 'error') return void container.appendChild(message(state.armoryError || 'Unable to load armory', true));
    const packages = filterArmory(state.armory, state.filter);
    if (!packages.length) return void container.appendChild(message(state.filter ? 'No packages match this search' : 'No armory packages available'));
    packages.forEach(pkg => {
      const row = document.createElement('div');
      row.className = 'ext-armory-item';
      const info = document.createElement('div');
      info.className = 'ext-item-title';
      const name = document.createElement('strong');
      name.textContent = pkg.name || '';
      const meta = document.createElement('small');
      meta.textContent = [pkg.type || '', pkg.stars != null ? `★ ${pkg.stars}` : ''].filter(Boolean).join(' · ');
      const description = document.createElement('p');
      description.textContent = pkg.description || '';
      info.append(name, meta, description);
      let action;
      if (pkg.type === 'alias') {
        action = button('Alias (CLI only)', 'btn small', () => {});
        action.dataset.alwaysDisabled = '1';
        action.disabled = true;
      } else if (pkg.installed) {
        action = button('Remove', 'btn small danger', () => removeArmoryPackage(pkg.name));
      } else {
        action = button('Install', 'btn small accent', () => installArmoryPackage(pkg.name));
      }
      action.disabled = action.disabled || state.busy;
      row.append(info, action);
      container.appendChild(row);
    });
  }

  function setBusy(busy) {
    state.busy = busy;
    document.querySelectorAll('#ext-page button').forEach(el => {
      el.disabled = busy || el.dataset.alwaysDisabled === '1';
    });
    renderArmory();
  }

  async function loadInstalled() {
    state.installedStatus = 'loading';
    state.installedError = '';
    renderInstalled();
    try {
      state.installed = await App().ListInstalledExtensions();
      state.installedStatus = 'ready';
    } catch (e) {
      state.installed = [];
      state.installedStatus = 'error';
      state.installedError = String(e);
    }
    if (currentPanel()) renderInstalled();
  }

  async function loadArmory() {
    state.armoryStatus = 'loading';
    state.armoryError = '';
    renderArmory();
    try {
      state.armory = await App().ArmoryList();
      state.armoryStatus = 'ready';
    } catch (e) {
      state.armory = [];
      state.armoryStatus = 'error';
      state.armoryError = String(e);
    }
    if (currentPanel()) renderArmory();
  }

  async function installPath(path) {
    if (!path || state.busy) return;
    setBusy(true);
    try {
      let error = await App().InstallExtension(path, false).then(() => '').catch(e => String(e));
      if (/already installed/i.test(error)) {
        const overwrite = await uiConfirm('Overwrite the installed extension?', { title: 'Install Extension', okLabel: 'Overwrite', danger: true });
        if (!overwrite) return;
        error = await App().InstallExtension(path, true).then(() => '').catch(e => String(e));
      }
      if (error) { toast('err', error); return; }
      toast('ok', 'Extension installed');
      await loadInstalled();
    } finally {
      setBusy(false);
    }
  }

  async function removeExtension(name) {
    if (state.busy) return;
    const ok = await uiConfirm(`Remove extension ${name}?`, { title: 'Remove Extension', okLabel: 'Remove', danger: true });
    if (!ok) return;
    setBusy(true);
    try {
      const error = await App().RemoveExtension(name).then(() => '').catch(e => String(e));
      if (error) { toast('err', error); return; }
      toast('ok', 'Extension removed');
      await loadInstalled();
    } finally {
      setBusy(false);
    }
  }

  async function installArmoryPackage(name) {
    if (state.busy) return;
    setBusy(true);
    try {
      const error = await App().ArmoryInstall(name).then(() => '').catch(e => String(e));
      if (error) { toast('err', error); return; }
      toast('ok', `Installed armory package: ${name}`);
      await Promise.all([loadArmory(), loadInstalled()]);
    } finally {
      setBusy(false);
    }
  }

  async function removeArmoryPackage(name) {
    if (state.busy) return;
    const ok = await uiConfirm(`Remove armory package ${name}?`, { title: 'Remove Armory Package', okLabel: 'Remove', danger: true });
    if (!ok) return;
    setBusy(true);
    try {
      const error = await App().ArmoryRemove(name).then(() => '').catch(e => String(e));
      if (error) { toast('err', error); return; }
      toast('ok', `Removed armory package: ${name}`);
      await Promise.all([loadArmory(), loadInstalled()]);
    } finally {
      setBusy(false);
    }
  }

  function wire() {
    document.getElementById('ext-refresh-all')?.addEventListener('click', () => {
      if (state.busy) return;
      loadInstalled();
      loadArmory();
    });
    document.getElementById('ext-armory-refresh')?.addEventListener('click', () => {
      if (!state.busy) loadArmory();
    });
    document.getElementById('ext-armory-search')?.addEventListener('input', event => {
      state.filter = event.target.value;
      renderArmory();
    });
    document.getElementById('ext-install-archive')?.addEventListener('click', async () => {
      if (state.busy) return;
      const path = await App().ChooseLocalFile('Select extension archive (.tar.gz)').catch(e => { toast('err', String(e)); return ''; });
      if (path) installPath(path);
    });
    document.getElementById('ext-install-folder')?.addEventListener('click', async () => {
      if (state.busy) return;
      const path = await App().ChooseLocalDirectory('Select extension folder').catch(e => { toast('err', String(e)); return ''; });
      if (path) installPath(path);
    });
  }

  async function open() {
    if (typeof openViewPanel !== 'function') return;
    state.installedStatus = 'idle';
    state.armoryStatus = 'idle';
    state.filter = '';
    state.busy = false;
    openViewPanel('extensions', 'Extensions & Armory', pageMarkup());
    wire();
    await Promise.all([loadInstalled(), loadArmory()]);
  }

  return { open, _test: { groupInstalled, filterArmory } };
});
