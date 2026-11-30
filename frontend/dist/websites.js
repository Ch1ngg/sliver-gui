(function (root, factory) {
  'use strict';
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  if (root) root.WebsitesUI = api;
})(typeof window !== 'undefined' ? window : globalThis, function () {
  'use strict';

  const MAX_PREVIEW_BYTES = 2 * 1024 * 1024;
  const DEFAULT_INDEX = '<!doctype html>\n<html lang="en">\n<head>\n  <meta charset="utf-8">\n  <meta name="viewport" content="width=device-width, initial-scale=1">\n  <title>Website</title>\n</head>\n<body>\n  <h1>Website</h1>\n</body>\n</html>\n';

  function escapeHTML(value) {
    return value == null ? '' : String(value).replace(/&/g, '&amp;').replace(/</g, '&lt;')
      .replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
  }
  function errorText(error) { return error && error.message ? error.message : String(error || 'Unknown error'); }
  function formatSize(value) {
    const bytes = Math.max(0, Number(value) || 0);
    if (bytes < 1024) return `${bytes} B`;
    const units = ['KiB', 'MiB', 'GiB'];
    let size = bytes, unit = -1;
    do { size /= 1024; unit++; } while (size >= 1024 && unit < units.length - 1);
    return `${size >= 10 ? size.toFixed(1) : size.toFixed(2)} ${units[unit]}`;
  }
  function sortedWebsites(value) {
    const unique = new Map();
    (Array.isArray(value) ? value : []).forEach(website => {
      const name = String(website && website.name || '').trim();
      if (name && !unique.has(name)) unique.set(name, { id: String(website.id || ''), name, paths: Math.max(0, Number(website.paths) || 0) });
    });
    return [...unique.values()].sort((left, right) => left.name.localeCompare(right.name));
  }

  function pageMarkup() {
    return `<section id="web-page" class="web-page" aria-labelledby="web-heading" aria-busy="false">
      <div class="web-content">
        <header class="web-heading"><div><div class="web-eyebrow">C2 operations</div><h1 id="web-heading">Hosted websites</h1><p>Create sites and manage the files served by the teamserver.</p></div><div class="web-heading-actions"><button class="btn" type="button" data-web-action="refresh">Refresh</button><button class="btn accent" type="button" data-web-action="new">+ Create Website</button></div></header>
        <div id="web-feedback" class="web-feedback" role="alert" hidden></div>
        <div class="web-workspace">
          <section class="web-card web-sites" aria-labelledby="web-sites-title"><header class="web-card-head"><div><h2 id="web-sites-title">Websites</h2><p><span id="web-site-count" data-no-i18n>0</span> <span>sites on this server</span></p></div></header><div id="web-site-list" class="web-site-list" role="list" aria-label="Hosted websites"></div></section>
          <section class="web-card web-detail" aria-labelledby="web-detail-title"><div id="web-detail"><div class="web-empty"><h2 id="web-detail-title">Website content</h2><p>Select a website to view its content.</p></div></div></section>
        </div>
        <div id="web-status" class="web-status" role="status" aria-live="polite" aria-atomic="true"></div>
      </div>
      <div id="web-create-root"></div><div id="web-content-root"></div>
    </section>`;
  }

  let active = null;
  let activeReader = null;

  function isCurrent(session) {
    const overlay = typeof document !== 'undefined' ? document.getElementById('modal-overlay') : null;
    return active === session && !session.closed && session.page.isConnected &&
      document.getElementById('web-page') === session.page && !(overlay && overlay.classList.contains('hidden'));
  }
  function invalidate(session) {
    if (!session || session.closed) return;
    session.closed = true;
    session.listRequest++;
    session.detailRequest++;
    if (session.create) session.create.closed = true;
    if (session.contentDialog) session.contentDialog.closed = true;
    session.observer?.disconnect();
    if (active === session) active = null;
  }
  function invalidateReader() {
    if (activeReader) activeReader.closed = true;
    activeReader = null;
  }
  function watch(session) {
    const overlay = document.getElementById('modal-overlay');
    if (!overlay || typeof MutationObserver === 'undefined') return;
    session.observer = new MutationObserver(() => { if (!isCurrent(session)) invalidate(session); });
    session.observer.observe(overlay, { attributes: true, attributeFilter: ['class'], childList: true, subtree: true });
  }
  function feedback(session, message = '') {
    if (!isCurrent(session)) return;
    const element = document.getElementById('web-feedback');
    element.textContent = message;
    element.hidden = !message;
  }
  function setBusy(session, message = '') {
    if (!isCurrent(session)) return;
    session.busy = !!message;
    session.page.setAttribute('aria-busy', session.busy ? 'true' : 'false');
    document.getElementById('web-status').textContent = message;
    renderList(session);
    renderDetail(session);
    updateActions(session);
  }
  function updateActions(session) {
    if (!isCurrent(session)) return;
    session.page.querySelectorAll('[data-web-action="new"]').forEach(button => { button.disabled = session.busy; });
    session.page.querySelectorAll('[data-web-action="refresh"]').forEach(button => { button.disabled = session.busy || session.loadingList; });
  }
  function renderList(session) {
    if (!isCurrent(session)) return;
    const list = document.getElementById('web-site-list');
    document.getElementById('web-site-count').textContent = String(session.websites.length);
    if (session.loadingList) {
      list.innerHTML = '<div class="web-empty" role="status"><strong>Loading websites…</strong><p>Reading the teamserver inventory.</p></div>';
    } else if (session.listError) {
      list.innerHTML = `<div class="web-empty web-error"><strong>Unable to load websites</strong><p data-no-i18n>${escapeHTML(session.listError)}</p><button class="btn small" type="button" data-web-action="refresh">Retry</button></div>`;
    } else if (!session.websites.length) {
      list.innerHTML = '<div class="web-empty"><strong>No hosted websites</strong><p>Create a website with an initial /index.html page.</p><button class="btn small accent" type="button" data-web-action="new">+ Create Website</button></div>';
    } else {
      list.innerHTML = `<ul class="web-site-items">${session.websites.map(website => `<li><button class="web-site${session.selectedName === website.name ? ' selected' : ''}" type="button" data-web-action="select" data-web-name="${escapeHTML(website.name)}" aria-pressed="${session.selectedName === website.name ? 'true' : 'false'}"${session.busy ? ' disabled' : ''}><span class="web-site-name" data-no-i18n>${escapeHTML(website.name)}</span><span class="web-site-meta"><span data-no-i18n>${website.paths}</span> <span>files</span></span></button></li>`).join('')}</ul>`;
    }
    updateActions(session);
  }
  function contentRows(session) {
    return session.detail.contents.map(content => {
      const path = String(content.path || '');
      const oversize = Number(content.size) > MAX_PREVIEW_BYTES;
      return `<tr><td data-no-i18n title="${escapeHTML(path)}">${escapeHTML(path)}</td><td data-no-i18n title="${escapeHTML(content.contentType || '—')}">${escapeHTML(content.contentType || '—')}</td><td data-no-i18n>${formatSize(content.size)}</td><td><div class="web-row-actions"><button class="btn small" type="button" data-web-action="read" data-web-path="${escapeHTML(path)}"${session.busy || oversize ? ' disabled' : ''}${oversize ? ' title="Content exceeds the 2 MiB preview limit"' : ''}>Read</button><button class="btn small" type="button" data-web-action="replace" data-web-path="${escapeHTML(path)}"${session.busy ? ' disabled' : ''}>Replace</button><button class="btn small danger" type="button" data-web-action="delete-content" data-web-path="${escapeHTML(path)}"${session.busy ? ' disabled' : ''}>Delete</button></div>${oversize ? '<small class="web-limit">Preview limited to 2 MiB</small>' : ''}</td></tr>`;
    }).join('');
  }
  function renderDetail(session) {
    if (!isCurrent(session)) return;
    const detail = document.getElementById('web-detail');
    if (session.loadingDetail) {
      detail.innerHTML = '<div class="web-empty" role="status"><h2 id="web-detail-title">Website content</h2><p>Loading content metadata…</p></div>';
      return;
    }
    if (session.detailError) {
      detail.innerHTML = `<div class="web-empty web-error"><h2 id="web-detail-title">Unable to load website</h2><p data-no-i18n>${escapeHTML(session.detailError)}</p><button class="btn small" type="button" data-web-action="retry-detail">Retry</button></div>`;
      return;
    }
    if (!session.detail) {
      detail.innerHTML = '<div class="web-empty"><h2 id="web-detail-title">Website content</h2><p>Select a website to view its content.</p></div>';
      return;
    }
    const website = session.detail;
    const contents = Array.isArray(website.contents) ? website.contents : [];
    detail.innerHTML = `<header class="web-detail-head"><div><h2 id="web-detail-title" data-no-i18n>${escapeHTML(website.name)}</h2><p>ID: <span data-no-i18n>${escapeHTML(website.id || '—')}</span></p></div><div class="web-detail-actions"><button class="btn small" type="button" data-web-action="add"${session.busy ? ' disabled' : ''}>+ Add content</button><button class="btn small danger" type="button" data-web-action="delete-site"${session.busy ? ' disabled' : ''}>Delete website</button></div></header>
      ${contents.length ? `<div class="web-table-wrap"><table class="web-table"><caption class="web-sr-only">Content served by ${escapeHTML(website.name)}</caption><thead><tr><th>Path</th><th>Type</th><th>Size</th><th>Actions</th></tr></thead><tbody>${contentRows({ ...session, detail: { ...website, contents } })}</tbody></table></div>` : '<div class="web-empty"><strong>No content</strong><p>Add a local file at a web path to publish it.</p></div>'}`;
  }

  async function selectWebsite(session, name, options = {}) {
    if (!isCurrent(session) || (session.busy && !options.allowBusy)) return;
    const website = session.websites.find(item => item.name === name);
    if (!website) return;
    if (!options.force && session.detail && session.selectedName === name) return;
    const request = ++session.detailRequest;
    session.selectedName = name;
    session.detail = null;
    session.detailError = '';
    session.loadingDetail = true;
    feedback(session);
    renderList(session);
    renderDetail(session);
    try {
      const detail = await App().GetWebsite(name);
      if (!isCurrent(session) || request !== session.detailRequest || session.selectedName !== name) return;
      session.detail = {
        id: String(detail && detail.id || website.id || ''),
        name: String(detail && detail.name || name),
        contents: (Array.isArray(detail && detail.contents) ? detail.contents : []).map(content => ({
          path: String(content && content.path || ''), contentType: String(content && content.contentType || ''), size: Math.max(0, Number(content && content.size) || 0),
        })).filter(content => content.path).sort((left, right) => left.path.localeCompare(right.path)),
      };
    } catch (error) {
      if (!isCurrent(session) || request !== session.detailRequest || session.selectedName !== name) return;
      session.detailError = errorText(error);
    } finally {
      if (isCurrent(session) && request === session.detailRequest) {
        session.loadingDetail = false;
        renderDetail(session);
      }
    }
  }

  async function refreshList(session, preferredName) {
    if (!isCurrent(session)) return;
    const request = ++session.listRequest;
    const desired = preferredName === undefined ? session.selectedName : preferredName;
    session.loadingList = true;
    session.listError = '';
    feedback(session);
    renderList(session);
    try {
      const websites = await App().ListWebsites();
      if (!isCurrent(session) || request !== session.listRequest) return;
      session.websites = sortedWebsites(websites);
      const next = desired && session.websites.some(website => website.name === desired) ? desired : '';
      if (next !== session.selectedName) session.detailRequest++;
      session.selectedName = next;
      session.detail = null;
      session.detailError = '';
      session.loadingDetail = false;
      session.loadingList = false;
      renderList(session);
      renderDetail(session);
      if (next) await selectWebsite(session, next, { force: true, allowBusy: true });
    } catch (error) {
      if (!isCurrent(session) || request !== session.listRequest) return;
      session.websites = [];
      session.selectedName = '';
      session.detail = null;
      session.detailError = '';
      session.loadingDetail = false;
      session.detailRequest++;
      session.listError = errorText(error);
    } finally {
      if (isCurrent(session) && request === session.listRequest) {
        session.loadingList = false;
        renderList(session);
        renderDetail(session);
      }
    }
  }

  function createMarkup() {
    return `<div class="web-dialog-overlay" data-web-action="close-create-backdrop"><form id="web-create-form" class="web-dialog" role="dialog" aria-modal="true" aria-labelledby="web-create-title" novalidate>
      <header class="web-dialog-head"><div><h2 id="web-create-title">Create Website</h2><p>The initial page is published at /index.html.</p></div><button class="web-dialog-close" type="button" data-web-action="close-create" aria-label="Close create website dialog">×</button></header>
      <div class="web-dialog-body"><label class="web-field" for="web-create-name"><span>Website name</span><input id="web-create-name" name="name" type="text" autocomplete="off" aria-describedby="web-create-error" aria-invalid="false"></label>
        <label class="web-field" for="web-create-index"><span>Initial /index.html</span><textarea id="web-create-index" name="html" class="web-editor" spellcheck="false" aria-describedby="web-create-error" aria-invalid="false"></textarea></label>
        <div id="web-create-error" class="web-dialog-error" role="alert"></div></div>
      <footer class="web-dialog-footer"><button class="btn" type="button" data-web-action="close-create">Cancel</button><button id="web-create-submit" class="btn accent" type="submit">Create Website</button></footer>
    </form></div>`;
  }
  function isCreateCurrent(session, create) { return isCurrent(session) && session.create === create && !create.closed; }
  function renderCreateState(session, create) {
    if (!isCreateCurrent(session, create)) return;
    const form = document.getElementById('web-create-form');
    form.setAttribute('aria-busy', create.creating ? 'true' : 'false');
    form.querySelectorAll('input,textarea,button').forEach(control => { control.disabled = create.creating; });
    document.getElementById('web-create-error').textContent = create.error;
    document.getElementById('web-create-submit').textContent = create.creating ? 'Creating…' : 'Create Website';
  }
  function closeCreate(session, force = false) {
    const create = session.create;
    if (!create || (create.creating && !force)) return;
    create.closed = true;
    session.create = null;
    if (isCurrent(session)) document.getElementById('web-create-root').innerHTML = '';
  }
  function openCreate(session) {
    if (!isCurrent(session) || session.busy) return;
    closeCreate(session, true);
    closeContentDialog(session, true);
    const create = { closed: false, creating: false, error: '' };
    session.create = create;
    document.getElementById('web-create-root').innerHTML = createMarkup();
    document.getElementById('web-create-index').value = DEFAULT_INDEX;
    renderCreateState(session, create);
    document.getElementById('web-create-name')?.focus();
  }
  async function createWebsite(session, create) {
    if (!isCreateCurrent(session, create) || create.creating) return;
    const form = document.getElementById('web-create-form');
    const name = String(form.elements.name.value || '').trim();
    const html = String(form.elements.html.value || '');
    create.error = !name ? 'Website name is required.' : !html ? 'Initial website content is required.' : '';
    form.elements.name.setAttribute('aria-invalid', !name ? 'true' : 'false');
    form.elements.html.setAttribute('aria-invalid', !html ? 'true' : 'false');
    renderCreateState(session, create);
    if (create.error) return;
    create.creating = true;
    renderCreateState(session, create);
    try {
      await App().CreateWebsite(name, html);
      if (!isCreateCurrent(session, create)) return;
      closeCreate(session, true);
      toast('ok', 'Website created');
      await refreshList(session, name);
    } catch (error) {
      if (isCreateCurrent(session, create)) create.error = `Unable to create website: ${errorText(error)}`;
    } finally {
      if (isCreateCurrent(session, create)) {
        create.creating = false;
        renderCreateState(session, create);
      }
    }
  }

  function contentDialogMarkup(dialog) {
    return `<div class="web-dialog-overlay" data-web-action="close-content-backdrop"><form id="web-content-form" class="web-dialog web-content-dialog" role="dialog" aria-modal="true" aria-labelledby="web-content-title" novalidate>
      <header class="web-dialog-head"><div><h2 id="web-content-title">Add content</h2><p data-no-i18n>${escapeHTML(dialog.website)}</p></div><button class="web-dialog-close" type="button" data-web-action="close-content" aria-label="Close add content dialog">×</button></header>
      <div class="web-dialog-body"><label class="web-field" for="web-content-path"><span>Web path</span><input id="web-content-path" name="webPath" type="text" placeholder="/assets/file.js" autocomplete="off" aria-describedby="web-content-error" aria-invalid="false"></label>
        <div class="web-field"><span>Local file</span><div class="web-file-choice"><span id="web-local-file" class="web-local-file">No file selected</span><button class="btn small" type="button" data-web-action="choose-content-file">Choose file…</button></div></div>
        <div id="web-content-error" class="web-dialog-error" role="alert"></div></div>
      <footer class="web-dialog-footer"><button class="btn" type="button" data-web-action="close-content">Cancel</button><button id="web-content-submit" class="btn accent" type="submit">Add content</button></footer>
    </form></div>`;
  }
  function isContentCurrent(session, dialog) { return isCurrent(session) && session.contentDialog === dialog && !dialog.closed; }
  function renderContentState(session, dialog) {
    if (!isContentCurrent(session, dialog)) return;
    const form = document.getElementById('web-content-form');
    const busy = dialog.choosing || dialog.submitting;
    form.setAttribute('aria-busy', busy ? 'true' : 'false');
    form.querySelectorAll('input,button').forEach(control => { control.disabled = busy; });
    document.getElementById('web-local-file').textContent = dialog.localFile || 'No file selected';
    document.getElementById('web-content-error').textContent = dialog.error;
    const choose = form.querySelector('[data-web-action="choose-content-file"]');
    choose.textContent = dialog.choosing ? 'Choosing…' : 'Choose file…';
    document.getElementById('web-content-submit').textContent = dialog.submitting ? 'Adding…' : 'Add content';
  }
  function closeContentDialog(session, force = false) {
    const dialog = session && session.contentDialog;
    if (!dialog || (!force && (dialog.choosing || dialog.submitting))) return;
    dialog.closed = true;
    dialog.pickRequest++;
    session.contentDialog = null;
    if (isCurrent(session)) document.getElementById('web-content-root').innerHTML = '';
  }
  function openContentDialog(session) {
    if (!isCurrent(session) || session.busy || !session.detail) return;
    closeCreate(session, true);
    closeContentDialog(session, true);
    const dialog = { closed: false, website: session.selectedName, localFile: '', choosing: false, submitting: false, pickRequest: 0, error: '' };
    session.contentDialog = dialog;
    document.getElementById('web-content-root').innerHTML = contentDialogMarkup(dialog);
    renderContentState(session, dialog);
    document.getElementById('web-content-path')?.focus();
  }
  async function chooseContentFile(session, dialog) {
    if (!isContentCurrent(session, dialog) || dialog.choosing || dialog.submitting) return;
    const request = ++dialog.pickRequest;
    dialog.choosing = true;
    dialog.error = '';
    renderContentState(session, dialog);
    try {
      const localFile = await App().ChooseLocalFile('Select file to add to website');
      if (!isContentCurrent(session, dialog) || request !== dialog.pickRequest) return;
      if (localFile) dialog.localFile = String(localFile);
    } catch (error) {
      if (isContentCurrent(session, dialog) && request === dialog.pickRequest) dialog.error = errorText(error);
    } finally {
      if (isContentCurrent(session, dialog) && request === dialog.pickRequest) {
        dialog.choosing = false;
        renderContentState(session, dialog);
      }
    }
  }
  async function addContent(session, dialog) {
    if (!isContentCurrent(session, dialog) || dialog.choosing || dialog.submitting || session.busy) return;
    const form = document.getElementById('web-content-form');
    const webPath = String(form.elements.webPath.value || '').trim();
    const localFile = dialog.localFile;
    dialog.error = !webPath ? 'Web path is required.' : !webPath.startsWith('/') || /[\u0000-\u001f\u007f]/.test(webPath) ? 'Enter a valid web path beginning with /.' : !localFile ? 'Choose a local file.' : '';
    const invalidPath = !webPath || !webPath.startsWith('/') || /[\u0000-\u001f\u007f]/.test(webPath);
    form.elements.webPath.setAttribute('aria-invalid', invalidPath ? 'true' : 'false');
    renderContentState(session, dialog);
    if (dialog.error) return;
    const website = dialog.website;
    dialog.submitting = true;
    setBusy(session, 'Adding content…');
    renderContentState(session, dialog);
    try {
      await App().AddWebsiteContent(website, webPath, localFile);
      if (!isContentCurrent(session, dialog) || session.selectedName !== website) return;
      closeContentDialog(session, true);
      toast('ok', 'Content added');
      await refreshList(session, website);
    } catch (error) {
      if (isContentCurrent(session, dialog)) dialog.error = `Unable to add content: ${errorText(error)}`;
    } finally {
      if (isCurrent(session)) {
        if (isContentCurrent(session, dialog)) dialog.submitting = false;
        setBusy(session);
        renderContentState(session, dialog);
      }
    }
  }

  async function replaceContent(session, path) {
    if (!isCurrent(session) || session.busy || !session.detail) return;
    const website = session.selectedName;
    setBusy(session, 'Choosing a replacement file…');
    try {
      const localFile = await App().ChooseLocalFile(`Select replacement for ${path}`);
      if (!isCurrent(session) || session.selectedName !== website || !localFile) return;
      setBusy(session, 'Replacing content…');
      await App().UpdateWebsiteContent(website, path, String(localFile));
      if (!isCurrent(session) || session.selectedName !== website) return;
      toast('ok', 'Content replaced');
      await refreshList(session, website);
    } catch (error) {
      if (isCurrent(session)) feedback(session, `Unable to replace content: ${errorText(error)}`);
    } finally {
      if (isCurrent(session)) setBusy(session);
    }
  }
  async function deleteContent(session, path) {
    if (!isCurrent(session) || session.busy || !session.detail) return;
    const website = session.selectedName;
    setBusy(session, 'Reviewing content deletion…');
    try {
      const confirmed = await uiConfirm(`Delete ${escapeHTML(path)} from ${escapeHTML(website)}? This removes the served file from the teamserver.`, {
        title: 'Delete website content?', okLabel: 'Delete content', danger: true,
      });
      if (!isCurrent(session) || session.selectedName !== website || !confirmed) return;
      setBusy(session, 'Deleting content…');
      await App().RemoveWebsiteContent(website, path);
      if (!isCurrent(session) || session.selectedName !== website) return;
      toast('ok', 'Content deleted');
      await refreshList(session, website);
    } catch (error) {
      if (isCurrent(session)) feedback(session, `Unable to delete content: ${errorText(error)}`);
    } finally {
      if (isCurrent(session)) setBusy(session);
    }
  }
  async function deleteWebsite(session) {
    if (!isCurrent(session) || session.busy || !session.detail) return;
    const website = session.selectedName;
    setBusy(session, 'Reviewing website deletion…');
    try {
      const confirmed = await uiConfirm(`Delete website ${escapeHTML(website)} and all of its content? This cannot be undone.`, {
        title: 'Delete hosted website?', okLabel: 'Delete website', danger: true,
      });
      if (!isCurrent(session) || session.selectedName !== website || !confirmed) return;
      setBusy(session, 'Deleting website…');
      await App().RemoveWebsite(website);
      if (!isCurrent(session) || session.selectedName !== website) return;
      toast('ok', 'Website deleted');
      await refreshList(session, '');
    } catch (error) {
      if (isCurrent(session)) feedback(session, `Unable to delete website: ${errorText(error)}`);
    } finally {
      if (isCurrent(session)) setBusy(session);
    }
  }

  function isReaderCurrent(reader) {
    const overlay = document.getElementById('modal-overlay');
    return activeReader === reader && !reader.closed && reader.content.isConnected &&
      document.getElementById('file-reader-content') === reader.content && !(overlay && overlay.classList.contains('hidden'));
  }
  function readContent(session, path) {
    if (!isCurrent(session) || session.busy || !session.detail) return;
    const content = session.detail.contents.find(item => item.path === path);
    if (!content) return;
    if (Number(content.size) > MAX_PREVIEW_BYTES) {
      feedback(session, 'Content exceeds the 2 MiB preview limit.');
      return;
    }
    const website = session.selectedName;
    invalidateReader();
    openViewPanel('_file_reader', `Read — ${path}`, `<div class="file-reader">
      <div class="file-reader-toolbar"><span class="file-reader-path" data-no-i18n>${escapeHTML(website)} · ${escapeHTML(path)}</span><button class="btn small" id="file-reader-copy" disabled>Copy content</button></div>
      <pre class="file-reader-content" id="file-reader-content" data-no-i18n>Reading…</pre>
    </div>`);
    const element = document.getElementById('file-reader-content');
    if (!element) return;
    const reader = { closed: false, content: element };
    activeReader = reader;
    (async () => {
      let text;
      try {
        text = await App().ReadWebsiteContent(website, path);
      } catch (error) {
        if (isReaderCurrent(reader)) element.textContent = `Read failed: ${errorText(error)}`;
        return;
      }
      if (!isReaderCurrent(reader)) return;
      text = String(text == null ? '' : text);
      if (text.includes('\0')) {
        element.textContent = 'Binary file. Download it to view its contents.';
        return;
      }
      element.textContent = text;
      const copy = document.getElementById('file-reader-copy');
      if (copy) copy.disabled = false;
      copy?.addEventListener('click', async () => {
        if (!isReaderCurrent(reader)) return;
        try {
          await navigator.clipboard.writeText(text);
          if (isReaderCurrent(reader)) toast('ok', 'Content copied');
        } catch (error) {
          if (isReaderCurrent(reader)) toast('error', `Copy failed: ${errorText(error)}`);
        }
      });
    })();
  }

  function bind(session) {
    session.page.addEventListener('click', event => {
      const button = event.target.closest('[data-web-action]');
      if (!button || !isCurrent(session)) return;
      const action = button.dataset.webAction;
      if ((action === 'close-create-backdrop' || action === 'close-content-backdrop') && event.target !== button) return;
      if (action === 'select') selectWebsite(session, button.dataset.webName);
      else if (action === 'refresh') { if (!session.busy) refreshList(session); }
      else if (action === 'new') openCreate(session);
      else if (action === 'close-create' || action === 'close-create-backdrop') closeCreate(session);
      else if (action === 'retry-detail') selectWebsite(session, session.selectedName, { force: true });
      else if (action === 'add') openContentDialog(session);
      else if (action === 'close-content' || action === 'close-content-backdrop') closeContentDialog(session);
      else if (action === 'choose-content-file' && session.contentDialog) chooseContentFile(session, session.contentDialog);
      else if (action === 'replace') replaceContent(session, button.dataset.webPath);
      else if (action === 'read') readContent(session, button.dataset.webPath);
      else if (action === 'delete-content') deleteContent(session, button.dataset.webPath);
      else if (action === 'delete-site') deleteWebsite(session);
    });
    session.page.addEventListener('input', event => {
      if (session.create && isCreateCurrent(session, session.create) && !session.create.creating) {
        session.create.error = '';
        event.target.setAttribute('aria-invalid', 'false');
        renderCreateState(session, session.create);
      }
      if (session.contentDialog && isContentCurrent(session, session.contentDialog) && !session.contentDialog.submitting) {
        session.contentDialog.error = '';
        event.target.setAttribute('aria-invalid', 'false');
        renderContentState(session, session.contentDialog);
      }
    });
    session.page.addEventListener('submit', event => {
      if (event.target.id === 'web-create-form') {
        event.preventDefault();
        if (session.create) createWebsite(session, session.create);
      } else if (event.target.id === 'web-content-form') {
        event.preventDefault();
        if (session.contentDialog) addContent(session, session.contentDialog);
      }
    });
  }

  async function open() {
    if (typeof openViewPanel !== 'function') return;
    invalidate(active);
    invalidateReader();
    openViewPanel('_websites', 'Hosted websites', pageMarkup());
    const page = document.getElementById('web-page');
    if (!page) return;
    const session = {
      page, closed: false, observer: null, websites: [], selectedName: '', detail: null,
      listRequest: 0, detailRequest: 0, loadingList: false, loadingDetail: false,
      listError: '', detailError: '', busy: false, create: null, contentDialog: null,
    };
    active = session;
    watch(session);
    page.closest('.modal-body')?.classList.add('web-modal-body');
    bind(session);
    renderList(session);
    renderDetail(session);
    await refreshList(session);
  }

  return { open, formatSize, sortedWebsites, MAX_PREVIEW_BYTES, DEFAULT_INDEX };
});
