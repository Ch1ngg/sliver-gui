(function (root, factory) {
  'use strict';
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  if (root) root.ExtensionsUI = api;
})(typeof window !== 'undefined' ? window : globalThis, function () {
  'use strict';

  const KINDS = [
    { id: 'all', label: 'All' },
    { id: 'alias', label: 'Aliases' },
    { id: 'extension', label: 'Extensions' },
    { id: 'bof', label: 'BOFs' },
  ];

  const i18n = typeof window !== 'undefined' ? window.SliverI18n : null;
  if (i18n) {
    i18n.addTranslations({
      'Manage installed packages and install signed extensions, aliases and BOFs from trusted Armory sources.': '管理已安装的软件包，并从受信任的 Armory 软件源安装已签名的扩展、别名和 BOF。',
      'Manage': '管理',
      'Armories': '软件源',
      'Aliases': '别名',
      'BOFs': 'BOF',
      'Bundle': '包集合',
      'Bundles': '包集合',
      'Alias': '别名',
      'Extension': '扩展',
      'Installed': '已安装',
      'Update': '更新',
      'Details': '详情',
      'Hide details': '收起详情',
      'Install bundle': '安装包集合',
      'Install missing': '安装缺失项',
      'All platforms': '全部平台',
      'Installed package warnings': '已安装软件包警告',
      'Armory source warnings': 'Armory 软件源警告',
      'Sources provide a signed package index. The official Default source is pinned.': '软件源提供经过签名的软件包索引。官方 Default 源已固定，无法编辑或移除。',
      'Add armory': '添加软件源',
      'Add source': '添加软件源',
      'Add': '添加',
      'Save source': '保存软件源',
      'Edit armory source': '编辑软件源',
      'Add armory source': '添加软件源',
      'Name': '名称',
      'Index URL': '索引 URL',
      'Minisign public key': 'Minisign 公钥',
      'Authorization header': 'Authorization 头',
      'Optional (self-hosted sources)': '可选（自建源）',
      'Leave blank to keep the current credential': '留空以保留当前凭据',
      'Enable this source': '启用此软件源',
      'Leave the authorization field blank to keep the existing credential. The Default source is pinned and cannot be edited.': '留空 Authorization 字段可保留现有凭据。Default 源已固定，无法编辑。',
      'Public key': '公钥',
      'Enabled': '已启用',
      'Disabled': '已禁用',
      'Official · pinned': '官方 · 固定',
      'Credential': '凭据',
      'Loading signed Armory catalog…': '正在加载已签名的 Armory 软件包目录…',
      'Verifying Armory index and signed package manifests…': '正在校验 Armory 索引和已签名的软件包清单…',
      'Armory could not be loaded.': 'Armory 无法加载。',
      'Armory request failed': 'Armory 请求失败',
      'Unable to load the Armory catalog': '无法加载 Armory 软件包目录',
      'No installed packages match these filters.': '没有已安装软件包匹配当前筛选条件。',
      'No packages installed yet. Use the Install tab or add a local extension archive.': '尚未安装任何软件包。请使用“安装”标签页，或添加本地扩展压缩包。',
      'No bundles match this search.': '没有包集合匹配当前搜索。',
      'No bundles available.': '没有可用的包集合。',
      'No packages match these filters.': '没有软件包匹配当前筛选条件。',
      'No packages available from the enabled Armory sources.': '已启用的 Armory 软件源中没有可用软件包。',
      'Search packages, commands, authors…': '搜索软件包、命令、作者…',
      'OS/Arch unknown': '操作系统/架构未知',
      'Working…': '正在处理…',
      'Saving armory source…': '正在保存 Armory 软件源…',
      'Removing armory source…': '正在移除 Armory 软件源…',
      'Installing package…': '正在安装软件包…',
      'Updating package…': '正在更新软件包…',
      'Installing bundle…': '正在安装包集合…',
      'Removing package…': '正在移除软件包…',
      'Installing local extension…': '正在安装本地扩展…',
      'Armory source saved': 'Armory 软件源已保存',
      'Armory source removed': 'Armory 软件源已移除',
      'Armory package installed': 'Armory 软件包已安装',
      'Armory package updated': 'Armory 软件包已更新',
      'Armory bundle installed': 'Armory 包集合已安装',
      'Package removed': '软件包已移除',
      'Extension installed': '扩展已安装',
      'Remove Package': '移除软件包',
      'Remove Armory Source': '移除 Armory 软件源',
      'Name, index URL and public key are required': '名称、索引 URL 和公钥均为必填项',
      'Unavailable': '不可用',
      'Packages': '软件包',
      'Local extensions': '本地扩展',
      'Update available': '有更新',
    });
    i18n.addPatterns([
      {
        pattern: /^(?<packages>\d+) package(?:s)? · (?<installed>\d+) installed · (?<bundles>\d+) bundle(?:s)?(?<unavailable> · (?<bad>\d+) unavailable)?(?<updated> · updated (?<date>.+))?$/,
        translation: (match) => {
          const g = match.groups;
          return `${g.packages} 个软件包 · 已安装 ${g.installed} · ${g.bundles} 个包集合${g.bad ? ` · ${g.bad} 个不可用` : ''}${g.date ? ` · 更新于 ${g.date}` : ''}`;
        },
      },
      { pattern: /^Remove (?<name>[\s\S]*)\?$/, translation: '移除 {name}？' },
      { pattern: /^(?<count>\d+) package(?:s)?$/, translation: '{count} 个软件包' },
      { pattern: /^(?<count>\d+) installed$/, translation: '已安装 {count}' },
      { pattern: /^installed (?<version>.+)$/, translation: '已安装 {version}' },
      { pattern: /^(?<count>\d+) update(?:s)?$/, translation: '{count} 个更新' },
      { pattern: /^(?<name>[\s\S]*)\?$/, translation: '{name}？' },
    ]);
  }

  const state = {
    tab: 'manage',
    status: 'idle',
    error: '',
    snapshot: { sources: [], installed: [], packages: [], bundles: [], warnings: [], rootPath: '', refreshedAt: '' },
    manageSearch: '',
    manageKind: 'all',
    installSearch: '',
    installKind: 'all',
    installOS: 'all',
    busy: false,
    busyLabel: '',
    editingSource: null,
    expanded: new Set(),
  };

  function currentPanel() {
    const overlay = typeof document !== 'undefined' ? document.getElementById('modal-overlay') : null;
    return !!(overlay && !overlay.classList.contains('hidden') && document.getElementById('ext-page'));
  }

  function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text != null) node.textContent = text;
    return node;
  }

  function button(label, className, handler, disabled) {
    const node = el('button', className || 'btn small', label);
    node.type = 'button';
    if (disabled) node.disabled = true;
    if (handler) node.addEventListener('click', handler);
    return node;
  }

  function message(text, error = false) {
    return el('div', error ? 'ext-message error' : 'ext-message', text);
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

  function filterArmory(packages, query, kind = 'all', os = 'all') {
    const q = String(query || '').trim().toLowerCase();
    const list = Array.isArray(packages) ? packages.slice() : [];
    return list.filter((pkg) => {
      if (kind !== 'all' && String(pkg.kind || '') !== kind) return false;
      if (os !== 'all' && !(Array.isArray(pkg.targets) && pkg.targets.some((target) => String(target.os || '').toLowerCase() === os))) return false;
      if (!q) return true;
      const haystack = [
        pkg.name, pkg.description, pkg.kind, pkg.commandName, pkg.sourceName,
        pkg.originalAuthor, pkg.extensionAuthor, pkg.repoUrl,
        ...(Array.isArray(pkg.commandNames) ? pkg.commandNames : []),
      ];
      return haystack.some((value) => String(value || '').toLowerCase().includes(q));
    }).sort((left, right) => String(left.name || '').localeCompare(String(right.name || '')));
  }

  function kindLabel(kind) {
    if (kind === 'alias') return 'Alias';
    if (kind === 'bof') return 'BOF';
    return 'Extension';
  }

  function kindClass(kind) {
    if (kind === 'alias') return 'armory-kind armory-kind-alias';
    if (kind === 'bof') return 'armory-kind armory-kind-bof';
    return 'armory-kind armory-kind-extension';
  }

  function targetGroups(targets) {
    const groups = new Map();
    for (const target of Array.isArray(targets) ? targets : []) {
      const os = String(target.os || '').toLowerCase();
      const arch = String(target.arch || '').toLowerCase();
      if (!os || !arch) continue;
      if (!groups.has(os)) groups.set(os, new Set());
      groups.get(os).add(arch);
    }
    return [...groups.entries()].map(([os, archs]) => ({ os, archs: [...archs].sort() })).sort((a, b) => a.os.localeCompare(b.os));
  }

  function targetSummary(targets) {
    const groups = targetGroups(targets);
    if (!groups.length) return 'OS/Arch unknown';
    return groups.map((group) => `${group.os} · ${group.archs.join(', ')}`).join('  |  ');
  }

  function appendTargets(container, targets) {
    const groups = targetGroups(targets);
    if (!groups.length) {
      container.appendChild(el('span', 'armory-target armory-target-unknown', 'OS/Arch unknown'));
      return;
    }
    for (const group of groups) {
      const badge = el('span', 'armory-target');
      badge.appendChild(el('strong', null, group.os));
      badge.appendChild(el('span', null, group.archs.join(', ')));
      container.appendChild(badge);
    }
  }

  function formatRefreshed(value) {
    if (!value) return '';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '';
    return date.toLocaleString();
  }

  function summaryText() {
    const snap = state.snapshot;
    if (state.busy) return state.busyLabel || 'Working…';
    if (state.status === 'loading') return 'Loading signed Armory catalog…';
    if (state.status === 'error') return 'Armory could not be loaded.';
    const errors = (snap.packages || []).filter((pkg) => pkg.error).length;
    const parts = [
      `${(snap.packages || []).length} package${(snap.packages || []).length === 1 ? '' : 's'}`,
      `${(snap.installed || []).length} installed`,
      `${(snap.bundles || []).length} bundle${(snap.bundles || []).length === 1 ? '' : 's'}`,
    ];
    if (errors) parts.push(`${errors} unavailable`);
    if (snap.refreshedAt) parts.push(`updated ${formatRefreshed(snap.refreshedAt)}`);
    return parts.join(' · ');
  }

  function pageMarkup() {
    return `<div id="ext-page" class="ext-page armory-page">
      <header class="gen-heading armory-heading">
        <div><div class="gen-eyebrow">Tooling</div><h1>Extensions &amp; Armory</h1><p>Manage installed packages and install signed extensions, aliases and BOFs from trusted Armory sources.</p></div>
        <div class="armory-head-actions">
          <button id="ext-refresh-all" class="btn" type="button">Refresh</button>
        </div>
      </header>
      <div id="armory-status-line" class="armory-summary">Loading signed Armory catalog…</div>
      <nav class="armory-tabs" role="tablist" aria-label="Armory sections">
        <button class="armory-tab active" type="button" role="tab" data-tab="manage">Manage <span id="armory-manage-count" class="armory-tab-count"></span></button>
        <button class="armory-tab" type="button" role="tab" data-tab="install">Install <span id="armory-install-count" class="armory-tab-count"></span></button>
        <button class="armory-tab" type="button" role="tab" data-tab="armories">Armories <span id="armory-source-count" class="armory-tab-count"></span></button>
      </nav>
      <main id="armory-tab-content" class="armory-content"></main>
    </div>`;
  }

  function wireShell() {
    document.getElementById('ext-refresh-all')?.addEventListener('click', () => {
      if (state.busy) return;
      loadSnapshot(true);
    });
    document.querySelectorAll('.armory-tab').forEach((tab) => {
      tab.addEventListener('click', () => {
        const next = tab.dataset.tab;
        if (!next || next === state.tab) return;
        state.tab = next;
        state.editingSource = null;
        updateTabs();
        renderTab();
      });
    });
  }

  function updateTabs() {
    document.querySelectorAll('.armory-tab').forEach((tab) => {
      const active = tab.dataset.tab === state.tab;
      tab.classList.toggle('active', active);
      tab.setAttribute('aria-selected', active ? 'true' : 'false');
    });
    const snap = state.snapshot;
    const manageCount = document.getElementById('armory-manage-count');
    const installCount = document.getElementById('armory-install-count');
    const sourceCount = document.getElementById('armory-source-count');
    if (manageCount) manageCount.textContent = String((snap.installed || []).length || '');
    if (installCount) installCount.textContent = String((snap.packages || []).length || '');
    if (sourceCount) sourceCount.textContent = String((snap.sources || []).length || '');
    const status = document.getElementById('armory-status-line');
    if (status) {
      status.textContent = summaryText();
      status.classList.toggle('error', state.status === 'error');
    }
  }

  function render() {
    updateTabs();
    renderTab();
  }

  function renderTab() {
    const host = document.getElementById('armory-tab-content');
    if (!host) return;
    host.innerHTML = '';
    if (state.status === 'loading') {
      host.appendChild(loadingBlock('Verifying Armory index and signed package manifests…'));
      return;
    }
    if (state.status === 'error') {
      host.appendChild(errorBlock(state.error || 'Unable to load the Armory catalog'));
      return;
    }
    if (state.tab === 'install') renderInstall(host);
    else if (state.tab === 'armories') renderArmories(host);
    else renderManage(host);
  }

  function loadingBlock(text) {
    const box = el('div', 'armory-loading');
    const spinner = el('span', 'armory-spinner');
    box.append(spinner, el('div', null, text));
    return box;
  }

  function errorBlock(text) {
    const box = el('div', 'armory-error-block');
    box.appendChild(el('strong', null, 'Armory request failed'));
    box.appendChild(el('p', null, text));
    box.appendChild(button('Retry', 'btn small accent', () => loadSnapshot(true)));
    return box;
  }

  function filterBar({ searchValue, kind, onSearch, onKind, os = null, onOS = null, extra = [] }) {
    const bar = el('div', 'armory-toolbar');
    const searchWrap = el('div', 'armory-search-wrap');
    const input = document.createElement('input');
    input.type = 'search';
    input.className = 'ext-search armory-search';
    input.placeholder = 'Search packages, commands, authors…';
    input.value = searchValue || '';
    input.autocomplete = 'off';
    input.addEventListener('input', (event) => onSearch(event.target.value));
    searchWrap.appendChild(input);
    bar.appendChild(searchWrap);

    const chips = el('div', 'armory-filter-chips');
    for (const item of KINDS) {
      const chip = button(item.label, `armory-filter-chip${kind === item.id ? ' active' : ''}`, () => onKind(item.id));
      chips.appendChild(chip);
    }
    if (state.tab === 'install') {
      const bundleChip = button('Bundles', `armory-filter-chip${kind === 'bundle' ? ' active' : ''}`, () => onKind('bundle'));
      chips.appendChild(bundleChip);
    }
    bar.appendChild(chips);

    if (os && onOS) {
      const select = document.createElement('select');
      select.className = 'armory-os-select';
      const options = [['all', 'All platforms'], ['windows', 'Windows'], ['linux', 'Linux'], ['darwin', 'macOS']];
      for (const [value, label] of options) {
        const option = document.createElement('option');
        option.value = value;
        option.textContent = label;
        option.selected = value === os;
        select.appendChild(option);
      }
      select.addEventListener('change', (event) => onOS(event.target.value));
      bar.appendChild(select);
    }
    for (const node of extra) bar.appendChild(node);
    return bar;
  }

  function appendSourceErrors(host) {
    const errors = (state.snapshot.sources || []).filter((source) => source.enabled !== false && source.error);
    if (!errors.length) return;
    const box = el('div', 'armory-warnings');
    box.appendChild(el('strong', null, 'Armory source warnings'));
    for (const source of errors) box.appendChild(el('div', null, `${source.name}: ${source.error}`));
    host.appendChild(box);
  }

  // --- Manage -----------------------------------------------------------------

  function renderManage(host) {
    host.innerHTML = '';
    host.appendChild(filterBar({
      searchValue: state.manageSearch,
      kind: state.manageKind,
      onSearch: (value) => { state.manageSearch = value; renderManageList(); },
      onKind: (kind) => { state.manageKind = kind; renderManage(host); },
    }));
    const localActions = el('div', 'armory-local-actions');
    localActions.appendChild(el('span', 'armory-local-label', 'Local extensions'));
    localActions.appendChild(button('Install .tar.gz', 'btn small', () => chooseLocalArchive(), state.busy));
    localActions.appendChild(button('Install folder', 'btn small', () => chooseLocalFolder(), state.busy));
    host.appendChild(localActions);

    const warningBox = el('div', 'armory-warnings');
    if ((state.snapshot.warnings || []).length) {
      warningBox.appendChild(el('strong', null, 'Installed package warnings'));
      for (const warning of state.snapshot.warnings) warningBox.appendChild(el('div', null, warning));
    }
    if (warningBox.childNodes.length) host.appendChild(warningBox);

    appendSourceErrors(host);
    const list = el('div', 'armory-list');
    list.id = 'armory-manage-list';
    host.appendChild(list);
    renderManageList();
  }

  function renderManageList() {
    const list = document.getElementById('armory-manage-list');
    if (!list) return;
    list.innerHTML = '';
    const installed = (state.snapshot.installed || []).filter((item) => {
      if (state.manageKind !== 'all' && item.kind !== state.manageKind) return false;
      const q = state.manageSearch.trim().toLowerCase();
      if (!q) return true;
      return [item.name, item.description, item.version, item.repoUrl, item.directory, item.sourceName, ...(item.commandNames || [])]
        .some((value) => String(value || '').toLowerCase().includes(q));
    });
    if (!installed.length) {
      list.appendChild(message(state.manageSearch || state.manageKind !== 'all'
        ? 'No installed packages match these filters.'
        : 'No packages installed yet. Use the Install tab or add a local extension archive.'));
      return;
    }
    for (const item of installed) {
      list.appendChild(renderInstalledPackage(item));
    }
  }

  function renderInstalledPackage(item) {
    const key = `installed:${item.id}`;
    const card = el('article', 'armory-package');
    const head = el('div', 'armory-package-head');
    const title = el('div', 'armory-package-title');
    title.appendChild(el('strong', null, item.name || item.directory));
    if (item.version) title.appendChild(el('span', 'armory-version', item.version.startsWith('v') ? item.version : `v${item.version}`));
    title.appendChild(el('span', kindClass(item.kind), kindLabel(item.kind)));
    if (item.updateAvailable) title.appendChild(el('span', 'armory-badge update', 'Update'));
    if (item.sourceName) title.appendChild(el('span', 'armory-badge', item.sourceName));
    head.appendChild(title);

    const actions = el('div', 'armory-package-actions');
    if (item.updateAvailable && item.packageId) {
      actions.appendChild(button('Update', 'btn small accent', () => installPackage(item.packageId, true)));
    }
    actions.appendChild(button('Remove', 'btn small danger', () => removePackage(item)));
    head.appendChild(actions);

    const meta = el('div', 'armory-meta');
    if ((item.commandNames || []).length) {
      const commands = el('span', 'armory-commands');
      for (const name of item.commandNames) commands.appendChild(el('code', null, name));
      meta.appendChild(commands);
    }
    const authors = [item.originalAuthor, item.extensionAuthor].filter(Boolean);
    if (authors.length) meta.appendChild(el('span', null, authors.join(' / ')));
    card.append(head, meta);
    if (item.description) card.appendChild(el('p', 'armory-description', item.description));
    const targets = el('div', 'armory-targets');
    appendTargets(targets, item.targets);
    card.appendChild(targets);

    const details = el('div', 'armory-details');
    details.hidden = !state.expanded.has(key);
    const detailRows = [
      ['Install path', item.installPath],
      ['Repository', item.repoUrl],
      ['Source', item.sourceName],
      ['Manifest', item.directory],
    ].filter(([, value]) => value);
    for (const [label, value] of detailRows) {
      const row = el('div', 'armory-detail-row');
      row.appendChild(el('span', 'armory-detail-label', label));
      row.appendChild(el('span', 'armory-detail-value', value));
      details.appendChild(row);
    }
    const detailsButton = button(details.hidden ? 'Details' : 'Hide details', 'armory-detail-toggle', () => {
      if (details.hidden) state.expanded.add(key); else state.expanded.delete(key);
      details.hidden = !details.hidden;
      detailsButton.textContent = details.hidden ? 'Details' : 'Hide details';
    });
    card.appendChild(detailsButton);
    card.appendChild(details);
    return card;
  }

  // --- Install ----------------------------------------------------------------

  function renderInstall(host) {
    host.innerHTML = '';
    host.appendChild(filterBar({
      searchValue: state.installSearch,
      kind: state.installKind,
      os: state.installOS,
      onSearch: (value) => { state.installSearch = value; renderInstallList(); },
      onKind: (kind) => { state.installKind = kind; renderInstall(host); },
      onOS: (os) => { state.installOS = os; renderInstallList(); },
    }));
    appendSourceErrors(host);
    const list = el('div', 'armory-list');
    list.id = 'armory-install-list';
    host.appendChild(list);
    renderInstallList();
  }

  function renderInstallList() {
    const list = document.getElementById('armory-install-list');
    if (!list) return;
    list.innerHTML = '';
    const q = state.installSearch.trim().toLowerCase();
    const showBundles = state.installKind === 'bundle' || state.installKind === 'all';

    if (state.installKind !== 'bundle') {
      const packages = filterArmory(state.snapshot.packages, state.installSearch, state.installKind, state.installOS);
      if (packages.length) {
        list.appendChild(el('h3', 'armory-section-title', 'Packages'));
        for (const pkg of packages) list.appendChild(renderCatalogPackage(pkg));
      } else {
        list.appendChild(message(q || state.installKind !== 'all' || state.installOS !== 'all'
          ? 'No packages match these filters.'
          : 'No packages available from the enabled Armory sources.'));
      }
    }

    if (!showBundles) return;
    const bundles = (state.snapshot.bundles || []).filter((bundle) => !q ||
      [bundle.name, bundle.sourceName, ...(bundle.packages || [])].some((value) => String(value || '').toLowerCase().includes(q)));
    if (!bundles.length) {
      if (state.installKind === 'bundle') list.appendChild(message(q ? 'No bundles match this search.' : 'No bundles available.'));
      return;
    }
    list.appendChild(el('h3', 'armory-section-title', 'Bundles'));
    for (const bundle of bundles) list.appendChild(renderBundle(bundle));
  }

  function renderBundle(bundle) {
    const card = el('article', 'armory-package armory-bundle');
    const head = el('div', 'armory-package-head');
    const title = el('div', 'armory-package-title');
    title.appendChild(el('strong', null, bundle.name));
    title.appendChild(el('span', 'armory-kind armory-kind-bundle', 'Bundle'));
    if (bundle.sourceName) title.appendChild(el('span', 'armory-badge', bundle.sourceName));
    head.appendChild(title);
    const actions = el('div', 'armory-package-actions');
    const allInstalled = bundle.installed >= (bundle.packages || []).length;
    const label = allInstalled ? 'Installed' : (bundle.installed ? 'Install missing' : 'Install bundle');
    actions.appendChild(button(label, allInstalled ? 'btn small' : 'btn small accent', () => installBundle(bundle.id), state.busy || allInstalled));
    head.appendChild(actions);
    card.appendChild(head);
    const meta = el('div', 'armory-meta');
    meta.appendChild(el('span', null, `${(bundle.packages || []).length} package${(bundle.packages || []).length === 1 ? '' : 's'}`));
    if (bundle.installed) meta.appendChild(el('span', null, `${bundle.installed} installed`));
    if (bundle.updateCount) meta.appendChild(el('span', 'armory-badge update', `${bundle.updateCount} update${bundle.updateCount === 1 ? '' : 's'}`));
    card.appendChild(meta);
    const packages = el('div', 'armory-commands');
    for (const name of bundle.packages || []) packages.appendChild(el('code', null, name));
    card.appendChild(packages);
    return card;
  }

  function renderCatalogPackage(pkg) {
    const key = `package:${pkg.id}`;
    const card = el('article', 'armory-package');
    const head = el('div', 'armory-package-head');
    const title = el('div', 'armory-package-title');
    title.appendChild(el('strong', null, pkg.name || pkg.commandName));
    if (pkg.version) title.appendChild(el('span', 'armory-version', pkg.version.startsWith('v') ? pkg.version : `v${pkg.version}`));
    title.appendChild(el('span', kindClass(pkg.kind), kindLabel(pkg.kind)));
    if (pkg.updateAvailable) title.appendChild(el('span', 'armory-badge update', 'Update'));
    if (pkg.sourceName) title.appendChild(el('span', 'armory-badge', pkg.sourceName));
    head.appendChild(title);

    const actions = el('div', 'armory-package-actions');
    if (pkg.error) {
      actions.appendChild(button('Unavailable', 'btn small', null, true));
    } else if (pkg.installed && pkg.updateAvailable) {
      actions.appendChild(button('Update', 'btn small accent', () => installPackage(pkg.id, true)));
    } else if (pkg.installed) {
      actions.appendChild(button('Installed', 'btn small', null, true));
    } else {
      actions.appendChild(button('Install', 'btn small accent', () => installPackage(pkg.id, false), state.busy));
    }
    head.appendChild(actions);
    card.appendChild(head);

    const meta = el('div', 'armory-meta');
    if (pkg.commandName) meta.appendChild(el('code', null, pkg.commandName));
    const authors = [pkg.originalAuthor, pkg.extensionAuthor].filter(Boolean);
    if (authors.length) meta.appendChild(el('span', null, authors.join(' / ')));
    if (pkg.installedVersion) meta.appendChild(el('span', null, `installed ${pkg.installedVersion}`));
    card.appendChild(meta);
    if (pkg.description) card.appendChild(el('p', 'armory-description', pkg.description));
    const targets = el('div', 'armory-targets');
    appendTargets(targets, pkg.targets);
    card.appendChild(targets);
    if (pkg.error) card.appendChild(el('div', 'armory-package-error', pkg.error));

    const details = el('div', 'armory-details');
    details.hidden = !state.expanded.has(key);
    const rows = [
      ['Commands', (pkg.commandNames || []).join(', ')],
      ['Repository', pkg.repoUrl],
      ['Source', pkg.sourceName],
      ['Platforms', targetSummary(pkg.targets)],
    ].filter(([, value]) => value);
    for (const [label, value] of rows) {
      const row = el('div', 'armory-detail-row');
      row.appendChild(el('span', 'armory-detail-label', label));
      row.appendChild(el('span', 'armory-detail-value', value));
      details.appendChild(row);
    }
    const detailsButton = button(details.hidden ? 'Details' : 'Hide details', 'armory-detail-toggle', () => {
      if (details.hidden) state.expanded.add(key); else state.expanded.delete(key);
      details.hidden = !details.hidden;
      detailsButton.textContent = details.hidden ? 'Details' : 'Hide details';
    });
    card.appendChild(detailsButton);
    card.appendChild(details);
    return card;
  }

  // --- Armories ---------------------------------------------------------------

  function renderArmories(host) {
    host.innerHTML = '';
    const bar = el('div', 'armory-toolbar armory-source-toolbar');
    bar.appendChild(el('div', 'armory-source-info', 'Sources provide a signed package index. The official Default source is pinned.'));
    bar.appendChild(button('Add armory', 'btn small accent', () => {
      state.editingSource = { id: '', name: '', repoUrl: '', publicKey: '', enabled: true, authorization: '' };
      renderArmories(host);
    }, state.busy));
    host.appendChild(bar);

    if (state.editingSource) host.appendChild(renderSourceForm(host));
    const list = el('div', 'armory-list');
    for (const source of state.snapshot.sources || []) list.appendChild(renderSource(source));
    host.appendChild(list);
  }

  function renderSource(source) {
    const card = el('article', 'armory-package armory-source');
    const head = el('div', 'armory-package-head');
    const title = el('div', 'armory-package-title');
    title.appendChild(el('strong', null, source.name));
    title.appendChild(el('span', source.enabled ? 'armory-badge source-enabled' : 'armory-badge', source.enabled ? 'Enabled' : 'Disabled'));
    if (source.name === 'Default') title.appendChild(el('span', 'armory-badge', 'Official · pinned'));
    if (source.hasAuthorization) title.appendChild(el('span', 'armory-badge', 'Credential'));
    head.appendChild(title);
    const actions = el('div', 'armory-package-actions');
    if (source.name !== 'Default') {
      actions.appendChild(button('Edit', 'btn small', () => {
        state.editingSource = { id: source.id, name: source.name, repoUrl: source.repoUrl, publicKey: source.publicKey, enabled: source.enabled, authorization: '' };
        renderTab();
      }, state.busy));
      actions.appendChild(button('Remove', 'btn small danger', () => removeSource(source), state.busy));
    }
    head.appendChild(actions);
    card.appendChild(head);
    const meta = el('div', 'armory-meta');
    meta.appendChild(el('code', null, source.repoUrl));
    card.appendChild(meta);
    if (source.error) card.appendChild(el('div', 'armory-package-error', source.error));
    const details = el('div', 'armory-details');
    const key = `source:${source.id}`;
    details.hidden = !state.expanded.has(key);
    const row = el('div', 'armory-detail-row');
    row.appendChild(el('span', 'armory-detail-label', 'Public key'));
    row.appendChild(el('span', 'armory-detail-value', source.publicKey));
    details.appendChild(row);
    const toggle = button(details.hidden ? 'Details' : 'Hide details', 'armory-detail-toggle', () => {
      if (details.hidden) state.expanded.add(key); else state.expanded.delete(key);
      details.hidden = !details.hidden;
      toggle.textContent = details.hidden ? 'Details' : 'Hide details';
    });
    card.appendChild(toggle);
    card.appendChild(details);
    return card;
  }

  function renderSourceForm(host) {
    const source = state.editingSource;
    const form = el('form', 'armory-source-form');
    form.addEventListener('submit', (event) => {
      event.preventDefault();
      saveSource(host);
    });
    form.appendChild(el('h3', 'armory-section-title', source.id ? 'Edit armory source' : 'Add armory source'));

    const grid = el('div', 'armory-form-grid');
    const fields = [
      { name: 'name', label: 'Name', value: source.name, placeholder: 'Team Armory', required: true },
      { name: 'repoUrl', label: 'Index URL', value: source.repoUrl, placeholder: 'https://api.github.com/repos/owner/repo/releases', required: true },
      { name: 'publicKey', label: 'Minisign public key', value: source.publicKey, placeholder: 'RW…', required: true },
      { name: 'authorization', label: 'Authorization header', value: source.authorization, placeholder: source.id ? 'Leave blank to keep the current credential' : 'Optional (self-hosted sources)', required: false },
    ];
    for (const field of fields) {
      const label = el('label', 'armory-form-field');
      label.appendChild(el('span', null, field.label));
      const input = document.createElement('input');
      input.type = field.name === 'authorization' ? 'password' : 'text';
      input.name = field.name;
      input.value = field.value || '';
      input.placeholder = field.placeholder || '';
      input.required = !!field.required;
      input.autocomplete = 'off';
      input.spellcheck = false;
      label.appendChild(input);
      grid.appendChild(label);
    }
    form.appendChild(grid);

    const enabled = el('label', 'armory-check');
    const enabledInput = document.createElement('input');
    enabledInput.type = 'checkbox';
    enabledInput.name = 'enabled';
    enabledInput.checked = source.enabled !== false;
    enabled.appendChild(enabledInput);
    enabled.appendChild(el('span', null, 'Enable this source'));
    form.appendChild(enabled);

    if (source.id) form.appendChild(el('p', 'armory-form-hint', 'Leave the authorization field blank to keep the existing credential. The Default source is pinned and cannot be edited.'));
    const actions = el('div', 'armory-form-actions');
    actions.appendChild(button('Cancel', 'btn small', () => {
      state.editingSource = null;
      renderTab();
    }));
    const submit = document.createElement('button');
    submit.type = 'submit';
    submit.className = 'btn small accent';
    submit.textContent = source.id ? 'Save source' : 'Add';
    submit.disabled = state.busy;
    actions.appendChild(submit);
    form.appendChild(actions);
    return form;
  }

  async function saveSource(host) {
    const form = host.querySelector('.armory-source-form');
    if (!form || state.busy) return;
    const data = new FormData(form);
    const input = {
      id: state.editingSource?.id || '',
      name: String(data.get('name') || '').trim(),
      repoUrl: String(data.get('repoUrl') || '').trim(),
      publicKey: String(data.get('publicKey') || '').trim(),
      enabled: data.get('enabled') === 'on',
      authorization: String(data.get('authorization') || ''),
    };
    if (!input.name || !input.repoUrl || !input.publicKey) {
      toast('err', 'Name, index URL and public key are required');
      return;
    }
    setBusy(true, 'Saving armory source…');
    try {
      await App().SaveArmorySource(input);
      state.editingSource = null;
      toast('ok', 'Armory source saved');
      await loadSnapshot(true);
    } catch (error) {
      toast('err', String(error));
      setBusy(false);
    }
  }

  async function removeSource(source) {
    if (state.busy) return;
    const ok = await uiConfirm(`Remove armory source "${source.name}"?`, { title: 'Remove Armory Source', okLabel: 'Remove', danger: true });
    if (!ok) return;
    setBusy(true, 'Removing armory source…');
    try {
      await App().RemoveArmorySource(source.id);
      toast('ok', 'Armory source removed');
      await loadSnapshot(true);
    } catch (error) {
      toast('err', String(error));
      setBusy(false);
    }
  }

  // --- Actions ----------------------------------------------------------------

  function setBusy(busy, label = '') {
    state.busy = busy;
    state.busyLabel = label;
    document.querySelectorAll('#ext-page button, #ext-page input, #ext-page select').forEach((node) => {
      if (node.id === 'ext-refresh-all') node.disabled = busy;
    });
    render();
  }

  let snapshotRequest = 0;

  async function loadSnapshot(force) {
    const request = ++snapshotRequest;
    state.status = 'loading';
    state.error = '';
    render();
    try {
      const snapshot = force ? await App().RefreshArmory() : await App().ArmorySnapshot(false);
      if (request !== snapshotRequest || !currentPanel()) return;
      state.snapshot = normalizeSnapshot(snapshot);
      state.status = 'ready';
    } catch (error) {
      if (request !== snapshotRequest || !currentPanel()) return;
      state.status = 'error';
      state.error = String(error);
    } finally {
      if (request === snapshotRequest) {
        state.busy = false;
        state.busyLabel = '';
        if (currentPanel()) render();
      }
    }
  }

  function normalizeSnapshot(snapshot) {
    return {
      rootPath: snapshot?.rootPath || '',
      sources: Array.isArray(snapshot?.sources) ? snapshot.sources : [],
      installed: Array.isArray(snapshot?.installed) ? snapshot.installed : [],
      packages: Array.isArray(snapshot?.packages) ? snapshot.packages : [],
      bundles: Array.isArray(snapshot?.bundles) ? snapshot.bundles : [],
      warnings: Array.isArray(snapshot?.warnings) ? snapshot.warnings : [],
      refreshedAt: snapshot?.refreshedAt || '',
    };
  }

  async function installPackage(packageId, replace) {
    if (state.busy) return;
    setBusy(true, replace ? 'Updating package…' : 'Installing package…');
    try {
      await App().ArmoryInstallPackage(packageId, !!replace);
      toast('ok', replace ? 'Armory package updated' : 'Armory package installed');
      await loadSnapshot(false);
    } catch (error) {
      toast('err', String(error));
      setBusy(false);
    }
  }

  async function installBundle(bundleId) {
    if (state.busy) return;
    setBusy(true, 'Installing bundle…');
    try {
      await App().ArmoryInstallBundle(bundleId);
      toast('ok', 'Armory bundle installed');
      await loadSnapshot(false);
    } catch (error) {
      toast('err', String(error));
      setBusy(false);
    }
  }

  async function removePackage(item) {
    if (state.busy) return;
    const ok = await uiConfirm(`Remove ${item.name || item.directory}?`, { title: 'Remove Package', okLabel: 'Remove', danger: true });
    if (!ok) return;
    setBusy(true, 'Removing package…');
    try {
      await App().ArmoryRemove(item.id);
      toast('ok', 'Package removed');
      state.expanded.delete(`installed:${item.id}`);
      await loadSnapshot(false);
    } catch (error) {
      toast('err', String(error));
      setBusy(false);
    }
  }

  async function chooseLocalArchive() {
    if (state.busy) return;
    const path = await App().ChooseLocalFile('Select extension archive (.tar.gz)').catch((error) => { toast('err', String(error)); return ''; });
    if (path) installLocalPath(path);
  }

  async function chooseLocalFolder() {
    if (state.busy) return;
    const path = await App().ChooseLocalDirectory('Select extension folder').catch((error) => { toast('err', String(error)); return ''; });
    if (path) installLocalPath(path);
  }

  async function installLocalPath(path) {
    if (!path || state.busy) return;
    setBusy(true, 'Installing local extension…');
    try {
      let error = await App().InstallExtension(path, false).then(() => '').catch((e) => String(e));
      if (/already installed/i.test(error)) {
        const overwrite = await uiConfirm('Overwrite the installed extension?', { title: 'Install Extension', okLabel: 'Overwrite', danger: true });
        if (!overwrite) { setBusy(false); return; }
        error = await App().InstallExtension(path, true).then(() => '').catch((e) => String(e));
      }
      if (error) { toast('err', error); setBusy(false); return; }
      toast('ok', 'Extension installed');
      await loadSnapshot(false);
    } catch (error) {
      toast('err', String(error));
      setBusy(false);
    }
  }

  async function open() {
    if (typeof openViewPanel !== 'function') return;
    state.tab = 'manage';
    state.status = 'idle';
    state.error = '';
    state.busy = false;
    state.editingSource = null;
    state.expanded = new Set();
    state.manageSearch = '';
    state.manageKind = 'all';
    state.installSearch = '';
    state.installKind = 'all';
    state.installOS = 'all';
    openViewPanel('extensions', 'Extensions & Armory', pageMarkup());
    wireShell();
    await loadSnapshot(false);
  }

  return { open, _test: { groupInstalled, filterArmory, targetSummary, normalizeSnapshot } };
});
