'use strict';

const $ = (sel, root) => (root || document).querySelector(sel);
const view = $('#view');
const app = $('#app');
const login = $('#login');
const modal = $('#modal');
const toastEl = $('#toast');
const rail = $('#rail');
const mobileNav = window.matchMedia('(max-width: 1000px)');
const searchForm = $('#search-form');
const searchInput = $('#search');
const searchResults = $('#search-results');
const profileBtn = $('#profile');
const profileMenu = $('#profile-menu');
const state = { route: 'overview', load: 0, session: null, overview: null, update: null, updateLoading: false, searchShares: null, searchSharesError: false };
const RESOURCE_POLL_MS = 4000;
const MONITOR_POLL_MS = 4000;
let resourceTimer = null;
const SEARCH_PAGES = [
  { label: 'Overview', hint: 'Host load, service, shares and activity', icon: 'overview', kind: 'Page', route: 'overview' },
  { label: 'Shares', hint: 'Folders shared on the network', icon: 'folder', kind: 'Page', route: 'shares' },
  { label: 'Users', hint: 'Samba accounts and access', icon: 'users', kind: 'Page', route: 'users' },
  { label: 'Activity', hint: 'Connections, open files and locks', icon: 'activity', kind: 'Page', route: 'activity' },
  { label: 'Monitor', hint: 'Live CPU, memory, temperatures and processes', icon: 'cpu', kind: 'Page', route: 'monitor' },
  { label: 'Settings', hint: 'Service, config, updates and backups', icon: 'settings', kind: 'Page', route: 'settings' }
];
const SEARCH_ACTIONS = [
  { label: 'New share', hint: 'Add a shared folder', icon: 'plus', kind: 'Action', run: () => openShareForm(null) },
  { label: 'Test config', hint: 'Run testparm on the current file', icon: 'shield', kind: 'Action', run: () => testConfig() },
  { label: 'Reload config', hint: 'Apply smb.conf without dropping sessions', icon: 'refresh', kind: 'Action', run: () => reloadService() },
  { label: 'Refresh', hint: 'Reload the current page', icon: 'refresh', kind: 'Action', run: () => renderRoute() }
];
let searchItems = [];
let searchActive = -1;
let searchSharesLoading = false;
const SVGNS = 'http://www.w3.org/2000/svg';
const REPO_URL = 'https://github.com/d3uceY/Sambista';
const RELEASES_URL = REPO_URL + '/releases';

function el(tag, attrs) {
  const node = document.createElement(tag);
  const a = attrs || {};
  Object.keys(a).forEach((k) => {
    const v = a[k];
    if (v == null || v === false) return;
    if (k === 'class') node.className = v;
    else if (k === 'text') node.textContent = v;
    else if (k === 'onClick') node.addEventListener('click', v);
    else if (k === 'dataset') Object.assign(node.dataset, v);
    else if (v === true) node.setAttribute(k, '');
    else node.setAttribute(k, v);
  });
  for (let i = 2; i < arguments.length; i++) appendChild(node, arguments[i]);
  return node;
}

function appendChild(node, kid) {
  if (kid == null) return;
  if (Array.isArray(kid)) { kid.forEach((k) => appendChild(node, k)); return; }
  node.append(kid instanceof Node ? kid : document.createTextNode(String(kid)));
}

function icon(name, cls) {
  const svg = document.createElementNS(SVGNS, 'svg');
  svg.setAttribute('class', 'icon' + (cls ? ' ' + cls : ''));
  svg.setAttribute('aria-hidden', 'true');
  const use = document.createElementNS(SVGNS, 'use');
  use.setAttribute('href', '#i-' + name);
  use.setAttributeNS('http://www.w3.org/1999/xlink', 'xlink:href', '#i-' + name);
  svg.append(use);
  return svg;
}

function distroMark(host) {
  const slug = String(host && host.distro_logo ? host.distro_logo : 'linux').replace(/[^a-z0-9-]/g, '') || 'linux';
  const img = el('img', {
    class: 'distro-mark', src: '/distros/' + slug + '.svg', alt: '', width: '24', height: '24'
  });
  img.addEventListener('error', () => {
    if (img.dataset.fallback === '1') return;
    img.dataset.fallback = '1';
    img.src = '/distros/linux.svg';
  });
  return img;
}

function btn(label, opts) {
  const o = opts || {};
  let cls = 'btn';
  if (o.primary) cls += ' btn-primary';
  if (o.quiet) cls += ' btn-quiet';
  if (o.danger) cls += ' btn-danger';
  if (o.small) cls += ' btn-sm';
  if (o.className) cls += ' ' + o.className;
  const node = el('button', {
    class: cls, type: o.type || 'button',
    'aria-label': o.ariaLabel || null, title: o.title || null,
    disabled: o.disabled || false,
    onClick: o.onClick || null
  });
  if (o.icon) node.append(icon(o.icon));
  if (label) node.append(el('span', { text: label }));
  return node;
}

function iconBtn(name, label, onClick) {
  return el('button', { class: 'icon-btn', type: 'button', 'aria-label': label, title: label, onClick }, icon(name));
}

function tag(text, cls) {
  return el('span', { class: 'tag' + (cls ? ' ' + cls : ''), text });
}

function plural(n, one, many) {
  return n + ' ' + (n === 1 ? one : (many || one + 's'));
}

function page(title, meta) {
  const actions = Array.prototype.slice.call(arguments, 2);
  return el('div', { class: 'view-head' },
    el('div', {},
      el('h1', { text: title }),
      meta ? el('p', { class: 'view-meta' }, meta) : null
    ),
    el('div', { class: 'view-actions' }, actions)
  );
}

function panel(title, body, opts) {
  const o = opts || {};
  const wrap = el('section', { class: 'panel-wrap' + (o.className ? ' ' + o.className : '') });
  if (title) {
    wrap.append(el('div', { class: 'section-head' },
      el('h2', { text: title }),
      o.action || (o.sub ? el('span', { class: 'sub', text: o.sub }) : null)
    ));
  }
  const card = el('div', { class: 'panel' });
  if (body && body.tagName === 'TABLE') {
    card.append(el('div', {
      class: 'table-scroll', tabindex: '0', role: 'region',
      'aria-label': o.scrollLabel || ((title ? title : 'Table') + ', scroll sideways for more columns')
    }, body));
  }
  else if (o.flush) card.append(body);
  else card.append(el('div', { class: 'panel-body' }, body));
  wrap.append(card);
  return wrap;
}

function fact(label, value, opts) {
  const o = opts || {};
  return el('div', { class: o.wide ? 'wide' : '' },
    el('dt', { text: label }),
    el('dd', { class: o.mono ? 'mono' : '' }, value)
  );
}

function td(content, cls) {
  return el('td', { class: cls || '' }, content);
}

function th(label, cls) {
  return el('th', { class: cls || '', scope: 'col', text: label });
}

function loading(title) {
  view.setAttribute('aria-busy', 'true');
  view.replaceChildren(page(title, ''), panel('', el('div', {},
    el('div', { class: 'skeleton sk-title' }),
    el('div', { class: 'skeleton sk-90' }),
    el('div', { class: 'skeleton sk-70' }),
    el('div', { class: 'skeleton sk-50' })
  )));
}

function done() { view.removeAttribute('aria-busy'); }

function errorView(title, err, load) {
  if (load != null && load !== state.load) return;
  done();
  view.replaceChildren(page(title, ''),
    panel('', el('div', {},
      el('div', { class: 'notice bad' }, icon('alert'),
        el('div', {}, el('strong', { text: 'Could not load' }), el('p', { class: 'panel-note', text: err.message }))),
      btn('Retry', { onClick: () => renderRoute() })
    ))
  );
}

function notice(text, bad) {
  return el('div', { class: 'notice' + (bad ? ' bad' : '') }, icon('alert'), el('div', { text }));
}

function emptyState(iconName, title, text, actionLabel, action) {
  const kids = [el('span', { class: 'empty-icon' }, icon(iconName)), el('h3', { text: title }), el('p', { text })];
  if (actionLabel && action) kids.push(btn(actionLabel, { onClick: action }));
  return el('div', { class: 'empty' }, kids);
}

function fmtDate(value) {
  if (!value || String(value).indexOf('0001-') === 0) return '—';
  const d = new Date(value);
  if (isNaN(d.getTime())) return String(value);
  return d.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

function baseName(value) {
  if (!value) return '';
  const parts = String(value).split('/');
  return parts[parts.length - 1];
}

function timeAgo(value) {
  if (!value) return '—';
  const d = new Date(value);
  if (isNaN(d.getTime())) return String(value);
  const s = Math.max(0, Math.round((Date.now() - d.getTime()) / 1000));
  if (s < 60) return 'just now';
  if (s < 3600) return Math.round(s / 60) + 'm ago';
  if (s < 86400) return Math.round(s / 3600) + 'h ago';
  return Math.round(s / 86400) + 'd ago';
}

function closeSearch() {
  if (!searchResults) return;
  searchResults.hidden = true;
  searchInput.setAttribute('aria-expanded', 'false');
  searchInput.removeAttribute('aria-activedescendant');
  searchItems = [];
  searchActive = -1;
}

function closeProfile(restoreFocus) {
  if (!profileMenu) return;
  const wasOpen = !profileMenu.hidden;
  const hadFocus = profileMenu.contains(document.activeElement);
  profileMenu.hidden = true;
  profileBtn.setAttribute('aria-expanded', 'false');
  if (wasOpen && (restoreFocus || hadFocus)) profileBtn.focus();
}

function setSearchActive(index) {
  const options = searchResults.querySelectorAll('.search-option');
  if (!searchItems.length) {
    searchActive = -1;
    options.forEach((node) => node.setAttribute('aria-selected', 'false'));
    searchInput.removeAttribute('aria-activedescendant');
    return;
  }
  searchActive = (index + searchItems.length) % searchItems.length;
  options.forEach((node, i) => node.setAttribute('aria-selected', i === searchActive ? 'true' : 'false'));
  const active = options[searchActive];
  if (active) {
    searchInput.setAttribute('aria-activedescendant', active.id);
    if (active.scrollIntoView) active.scrollIntoView({ block: 'nearest' });
  }
}

function searchGroups(query) {
  const q = String(query || '').trim().toLowerCase();
  if (!q) return [];
  const matches = (item) => (item.label + ' ' + item.hint + ' ' + item.kind).toLowerCase().indexOf(q) >= 0;
  const groups = [];
  const pages = SEARCH_PAGES.filter(matches);
  if (pages.length) groups.push({ label: 'Pages', items: pages });
  const actions = SEARCH_ACTIONS.filter(matches);
  if (actions.length) groups.push({ label: 'Actions', items: actions });
  const shares = (state.searchShares || []).filter((s) => matches({ label: s.name, hint: s.path || '', kind: 'Share' }))
    .slice(0, 6)
    .map((s) => ({ label: s.name, hint: s.path || 'Shared folder', icon: 'folder', kind: 'Share', route: 'shares' }));
  if (shares.length) groups.push({ label: 'Shares', items: shares });
  return groups;
}

function loadSearchShares() {
  if (state.searchShares !== null || searchSharesLoading) return;
  searchSharesLoading = true;
  api('/api/shares').then((res) => {
    state.searchShares = res.shares || [];
    state.searchSharesError = false;
  }).catch(() => {
    state.searchShares = null;
    state.searchSharesError = true;
  }).finally(() => {
    searchSharesLoading = false;
    if (!app.hidden && searchInput.value.trim()) renderSearch();
  });
}

function renderSearch() {
  const query = searchInput.value.trim();
  if (!query) {
    closeSearch();
    return;
  }
  const groups = searchGroups(query);
  searchItems = [];
  const children = [];
  groups.forEach((group) => {
    const groupNode = el('div', { class: 'search-group', role: 'group', 'aria-label': group.label });
    groupNode.append(el('div', { class: 'search-group-label', 'aria-hidden': 'true', text: group.label }));
    group.items.forEach((item) => {
      const index = searchItems.length;
      searchItems.push(item);
      groupNode.append(el('div', {
        class: 'search-option', id: 'search-opt-' + index, role: 'option',
        'aria-selected': 'false', dataset: { index: String(index) }
      },
        icon(item.icon),
        el('span', { class: 'search-option-copy' },
          el('strong', { text: item.label }),
          el('small', { text: item.hint })
        ),
        el('span', { class: 'search-kind', text: item.kind })
      ));
    });
    children.push(groupNode);
  });
  if (!searchItems.length) children.push(el('div', { class: 'search-empty', text: state.searchSharesError ? 'Share search unavailable' : 'No matches' }));
  else if (state.searchSharesError) children.push(el('div', { class: 'search-empty', text: 'Share search unavailable' }));
  searchResults.replaceChildren(...children);
  searchResults.hidden = false;
  searchInput.setAttribute('aria-expanded', 'true');
  if (searchItems.length) setSearchActive(0);
  else searchInput.removeAttribute('aria-activedescendant');
}

function runSearchItem(item) {
  if (!item) return;
  searchInput.value = '';
  closeSearch();
  searchInput.blur();
  if (item.run) { item.run(); return; }
  if (item.route) {
    const hash = '#/' + item.route;
    if (location.hash === hash) renderRoute();
    else location.hash = hash;
  }
}

function syncProfile() {
  const ov = state.overview;
  const host = $('#profile-host');
  const addr = $('#profile-addr');
  const demo = $('#profile-demo');
  if (host) host.textContent = (ov && ov.host && ov.host.name) || 'Sambista';
  const role = $('#profile-role');
  const demoMode = !!(state.session && state.session.demo);
  if (role) role.textContent = demoMode ? 'Demo mode' : 'Sambista';
  const fine = $('#login-fine');
  if (fine) fine.textContent = demoMode ? 'Demo mode. Nothing is written.' : 'One admin, any LAN browser.';
  const loginNote = $('#login-note');
  if (loginNote) loginNote.textContent = demoMode ? 'Demo mode · password is demo' : 'Admin password for this server';
  if (addr) {
    const bits = [];
    if (ov && ov.host && ov.host.addresses && ov.host.addresses.length) bits.push(ov.host.addresses[0]);
    if (ov && ov.service && ov.service.smbd) {
      const sm = daemonState(ov.service.smbd);
      bits.push('smbd ' + (sm.state || 'unknown'));
    }
    addr.textContent = bits.length ? bits.join(' · ') : 'Signed in as Admin';
  }
  if (demo) demo.hidden = !(state.session && state.session.demo);
}

function alertsFor(ov) {
  const items = [];
  const seen = new Set();
  if (!ov) return items;
  const add = (title, detail) => {
    const key = detail + '|' + title;
    if (seen.has(key)) return;
    seen.add(key);
    items.push({ title: title, detail: detail });
  };
  const smbd = daemonState(ov.service && ov.service.smbd);
  if (!smbd.active) {
    if (smbd.state === 'unknown') add('smbd state could not be checked', 'Service');
    else add('smbd is ' + (smbd.state === 'inactive' ? 'stopped' : smbd.state), 'Service');
  }
  const config = ov.config || {};
  if (!config.valid) add('Samba config is invalid', 'Config');
  (config.warnings || []).forEach((warning) => add(warning, 'Config warning'));
  (ov.notices || []).forEach((text) => add(text, 'Notice'));
  if (state.update && state.update.available) {
    add('Sambista ' + state.update.latest + ' is available', 'Update');
  }
  return items;
}

function syncAlerts() {
  const bell = $('#bell');
  const dot = $('#alert-dot');
  if (!bell || !dot) return;
  const count = alertsFor(state.overview).length;
  dot.hidden = count === 0;
  bell.setAttribute('aria-label', count ? 'Alerts, ' + count + ' to review' : 'Alerts');
  bell.title = count ? plural(count, 'alert') : 'Alerts';
}

async function showAlerts() {
  if (!state.overview) {
    try {
      state.overview = await api('/api/overview');
      setStatus(state.overview);
    } catch (e) {
      toast(e.message, true);
      return;
    }
  }
  const items = alertsFor(state.overview);
  const demoMode = !!(state.session && state.session.demo);
  const updateUnknown = !demoMode && (!state.update || state.updateLoading);
  const updateError = !demoMode && !!(state.update && state.update.error);
  const body = el('div', {});
  if (items.length) {
    body.append(el('ul', { class: 'alert-list' }, items.map((item) => el('li', {},
      icon('alert'),
      el('div', {}, el('span', { text: item.title }), item.detail ? el('small', { text: item.detail }) : null)
    ))));
  } else if (updateUnknown) {
    body.append(el('p', { class: 'panel-note', text: 'Service and config look healthy. Update status is still being checked.' }));
  } else if (updateError) {
    body.append(el('p', { class: 'panel-note', text: 'Service and config look healthy. Update status could not be checked.' }));
  } else {
    body.append(el('p', { class: 'panel-note', text: 'Service and config look healthy.' }));
  }
  if (items.length && updateUnknown) body.append(el('p', { class: 'update-status', text: 'Update status is still being checked.' }));
  if (items.length && updateError) body.append(el('p', { class: 'update-status', text: 'Update status could not be checked.' }));
  const subtitle = !items.length ? 'Nothing needs attention' : (items.length === 1 ? '1 item needs attention' : items.length + ' items need attention');
  openInfo('Alerts', subtitle, body);
}

function syncRail() {
  const open = app.classList.contains('nav-open');
  rail.inert = mobileNav.matches && !open;
  const main = $('.main');
  if (main) main.inert = mobileNav.matches && open;
}

function closeNav() {
  const hadFocus = rail.contains(document.activeElement);
  app.classList.remove('nav-open');
  $('#scrim').hidden = true;
  $('#menu').setAttribute('aria-expanded', 'false');
  document.body.classList.remove('nav-locked');
  syncRail();
  if (hadFocus) $('#menu').focus();
}

function toast(message, bad) {
  toastEl.textContent = message;
  toastEl.className = 'toast' + (bad ? ' bad' : '');
  toastEl.hidden = false;
  clearTimeout(toast._timer);
  toast._timer = setTimeout(() => { toastEl.hidden = true; }, 4500);
}


function setVersion(version) {
  if (!version) return;
  version = String(version).replace(/^v/, '');
  const versionEl = $('#version');
  const loginEl = $('#login-version');
  versionEl.hidden = false;
  versionEl.textContent = 'v' + version;
  versionEl.title = 'Sambista v' + version + ' on GitHub';
  loginEl.textContent = 'Sambista ' + version;
  loginEl.title = 'Sambista v' + version + ' on GitHub';
}

function syncUpdateChrome() {
  const link = $('#rail-update');
  if (!link) return;
  const u = state.update;
  const available = !!(u && u.available);
  link.hidden = !available;
  if (available) link.title = 'Sambista ' + u.latest + ' is available';
}

async function loadUpdate(force) {
  if (!state.session || state.session.demo || state.updateLoading) return;
  state.updateLoading = true;
  try {
    state.update = await api('/api/update' + (force ? '?refresh=1' : ''));
  } catch (e) {
    if (e.message === 'Sign in required') return;
    state.update = {
      current: state.session.version || '',
      available: false,
      can_install: false,
      error: e.message,
      repo_url: REPO_URL,
      releases_url: RELEASES_URL
    };
  } finally {
    state.updateLoading = false;
  }
  syncUpdateChrome();
  syncAlerts();
  if (modal.open) return;
  if (state.route === 'settings') {
    renderRoute();
  } else if (state.route === 'overview') {
    insertUpdateNotice();
  }
}

function insertUpdateNotice() {
  const current = view.querySelector('.notice.update');
  if (current) current.remove();
  const u = state.update;
  if (!u || !u.available) return;
  const grid = view.querySelector('.overview-grid');
  if (!grid) return;
  grid.before(updateNotice(u));
}

function updateNotice(u) {
  const actions = [
    el('a', {
      class: 'btn btn-quiet btn-sm', href: u.release_url || RELEASES_URL,
      target: '_blank', rel: 'noopener noreferrer'
    }, icon('external-link'), el('span', { text: 'Release notes' }))
  ];
  if (u.can_install) {
    actions.push(btn('Install update', { small: true, onClick: () => openUpdateDialog(u) }));
  } else {
    actions.push(el('a', { class: 'btn btn-quiet btn-sm', href: '#/settings' }, 'Details'));
  }
  return el('div', { class: 'notice update' },
    icon('download'),
    el('div', { class: 'notice-body' },
      el('strong', {}, 'Sambista ',
        el('a', { class: 'version-link', href: u.release_url || RELEASES_URL, target: '_blank', rel: 'noopener noreferrer' }, u.latest),
        ' is available'),
      el('p', { class: 'panel-note' }, 'You’re on ',
        el('a', { class: 'version-link', href: REPO_URL, target: '_blank', rel: 'noopener noreferrer' }, u.current), '.')
    ),
    el('div', { class: 'notice-actions' }, actions)
  );
}

function updateFact(label, value) {
  return el('div', {},
    el('dt', { text: label }),
    el('dd', {}, value)
  );
}

function updatesPanel() {
  const u = state.update;
  if (state.session && state.session.demo) {
    return panel('Updates', el('p', { class: 'panel-note', text: 'Updates are disabled in demo mode.' }), {
      className: 'span-2 updates-panel'
    });
  }
  if (!u) {
    return panel('Updates', el('p', { class: 'panel-note', text: state.updateLoading ? 'Checking for updates…' : 'Update status is not available yet.' }), {
      className: 'span-2 updates-panel'
    });
  }
  if (u.error) {
    return panel('Updates', el('div', {},
      el('p', { class: 'panel-note', text: 'Could not check for updates.' }),
      el('p', { class: 'panel-note update-note', text: u.error }),
      el('div', { class: 'update-actions' },
        btn('Check again', { quiet: true, icon: 'refresh', onClick: () => loadUpdate(true) }),
        el('a', { class: 'btn btn-quiet', href: RELEASES_URL, target: '_blank', rel: 'noopener noreferrer' }, icon('external-link'), el('span', { text: 'Releases on GitHub' }))
      )
    ), { className: 'span-2 updates-panel' });
  }

  const current = u.current || (state.session && state.session.version) || 'unknown';
  if (u.no_releases) {
    return panel('Updates', el('div', {},
      el('p', { class: 'panel-note', text: 'No releases published yet.' }),
      el('p', { class: 'panel-note update-note' }, 'Installed: ',
        el('a', { class: 'version-link', href: REPO_URL, target: '_blank', rel: 'noopener noreferrer' }, 'v' + current)),
      el('div', { class: 'update-actions' },
        el('a', { class: 'btn btn-quiet', href: RELEASES_URL, target: '_blank', rel: 'noopener noreferrer' }, icon('external-link'), el('span', { text: 'Releases on GitHub' })),
        btn('Check again', { quiet: true, icon: 'refresh', onClick: () => loadUpdate(true) })
      )
    ), { className: 'span-2 updates-panel' });
  }

  const facts = [];
  facts.push(updateFact('Installed', el('a', { class: 'version-link', href: REPO_URL, target: '_blank', rel: 'noopener noreferrer' }, 'v' + current)));
  if (u.latest) facts.push(updateFact('Latest', el('a', { class: 'version-link', href: u.release_url || RELEASES_URL, target: '_blank', rel: 'noopener noreferrer' }, 'v' + u.latest)));
  if (u.published_at) facts.push(updateFact('Released', fmtDate(u.published_at)));
  if (u.asset_size) facts.push(updateFact('Download', fmtBytes(u.asset_size)));

  const actions = [
    el('a', { class: 'btn btn-quiet', href: u.release_url || RELEASES_URL, target: '_blank', rel: 'noopener noreferrer' }, icon('external-link'), el('span', { text: 'Release notes' })),
    btn('Check again', { quiet: true, icon: 'refresh', onClick: () => loadUpdate(true) })
  ];
  if (u.can_install) actions.unshift(btn('Install update', { primary: true, icon: 'download', onClick: () => openUpdateDialog(u) }));

  const note = u.available
    ? (u.can_install ? 'Downloads from GitHub, checks the SHA-256 and restarts Sambista.' : (u.reason || 'Automatic install is not available.'))
    : (u.reason || 'Up to date.');

  return panel('Updates', el('div', { class: 'updates-body' },
    el('div', {},
      el('dl', { class: 'update-facts' }, facts),
      el('p', { class: 'panel-note update-note', text: note })
    ),
    el('div', { class: 'update-actions' }, actions)
  ), { className: 'span-2 updates-panel' });
}

function openUpdateDialog(u) {
  if (!u || !u.can_install) {
    toast(u && u.reason ? u.reason : 'This update cannot be installed from here', true);
    return;
  }
  const current = u.current || (state.session && state.session.version) || 'unknown';
  const status = el('p', { class: 'update-status', role: 'status', hidden: true });
  const body = el('div', {},
    el('div', { class: 'update-route' },
      el('a', { class: 'version-link', href: REPO_URL, target: '_blank', rel: 'noopener noreferrer' }, 'v' + current),
      icon('arrow-right'),
      el('a', { class: 'version-link', href: u.release_url || RELEASES_URL, target: '_blank', rel: 'noopener noreferrer' }, 'v' + u.latest)
    ),
    el('p', { class: 'panel-note update-note', text: 'Downloads from GitHub and checks the SHA-256 before replacing the binary.' }),
    el('p', { class: 'panel-note update-note', text: 'Samba keeps running. Sambista restarts and the page reconnects.' }),
    status,
    el('p', { class: 'form-error', role: 'alert', hidden: true })
  );
  openDialog({
    title: 'Install update',
    busyLabel: 'Installing',
    body,
    actions: [
      btn('Cancel', { onClick: closeModal }),
      el('button', { class: 'btn btn-primary', type: 'submit', text: 'Install update' })
    ],
    onSubmit: async () => {
      status.hidden = false;
      status.textContent = 'Downloading and verifying…';
      try {
        const res = await api('/api/update/install', { method: 'POST', json: {} });
        if (!res.restarting) {
          closeModal();
          toast('Installed. Restart Sambista to finish.');
          loadUpdate(true);
          return;
        }
        status.textContent = 'Restarting Sambista…';
        const ok = await waitForVersion(res.version);
        if (!ok) throw new Error('Sambista was updated but did not come back. Check the service.');
        status.textContent = 'Updated to v' + res.version + '. Reloading…';
        setTimeout(() => location.reload(), 700);
      } catch (e) {
        const raced = /Cannot reach|Failed to fetch|NetworkError|Load failed/i.test(e.message);
        if (raced && u.latest && await waitForVersion(u.latest)) {
          status.textContent = 'Updated. Reloading…';
          setTimeout(() => location.reload(), 700);
          return;
        }
        status.hidden = true;
        throw e;
      }
    }
  });
}

async function waitForVersion(version) {
  const until = Date.now() + 30000;
  while (Date.now() < until) {
    await new Promise((resolve) => setTimeout(resolve, 500));
    try {
      const res = await fetch('/api/session', { credentials: 'same-origin', cache: 'no-store' });
      if (!res.ok) continue;
      const session = await res.json();
      if (session.version === version) return true;
    } catch (e) { /* service is restarting */ }
  }
  return false;
}

function showLogin() {
  if (modal.open) closeModal();
  closeNav();
  closeSearch();
  closeProfile();
  stopResourcePolling();
  state.update = null;
  state.updateLoading = false;
  state.searchShares = null;
  state.searchSharesError = false;
  syncUpdateChrome();
  document.title = 'Sambista';
  app.hidden = true;
  login.hidden = false;
  syncProfile();
  $('#login-error').hidden = true;
  setTimeout(() => $('#password').focus(), 0);
}

function showApp() {
  login.hidden = true;
  app.hidden = false;
  syncRail();
}

async function api(path, opts) {
  const o = opts || {};
  const headers = Object.assign({}, o.headers);
  const options = { method: o.method || 'GET', credentials: 'same-origin', headers };
  if (o.json !== undefined) {
    options.method = o.method || 'POST';
    headers['Content-Type'] = 'application/json';
    options.body = JSON.stringify(o.json);
  }
  let res;
  try { res = await fetch(path, options); }
  catch (e) { throw new Error('Cannot reach the server'); }
  let data = {};
  try { data = await res.json(); } catch (e) { data = {}; }
  if (res.status === 401) {
    showLogin();
    throw new Error(data.error || 'Sign in required');
  }
  if (!res.ok) throw new Error(data.error || 'Request failed');
  return data;
}

function setStatus(ov) {
  if (!ov || !ov.service) return;
  syncProfile();
  syncAlerts();
}

function daemonState(d) {
  const value = d || {};
  const raw = String(value.state || '').toLowerCase();
  const known = ['active', 'inactive', 'failed', 'activating', 'deactivating', 'reloading', 'unknown'];
  return {
    state: known.indexOf(raw) >= 0 ? raw : 'unknown',
    active: !!value.active,
    enabled: !!value.enabled
  };
}

function bootLabel(smbd, nmbd) {
  if (smbd.enabled && nmbd.enabled) return 'enabled';
  if (smbd.enabled || nmbd.enabled) return 'partial';
  return 'disabled';
}

function currentRoute() {
  const raw = (location.hash || '#/overview').replace(/^#\/?/, '');
  return ['overview', 'shares', 'users', 'activity', 'monitor', 'settings'].indexOf(raw) >= 0 ? raw : 'overview';
}

function renderRoute() {
  state.route = currentRoute();
  const titles = { overview: 'Overview', shares: 'Shares', users: 'Users', activity: 'Activity', monitor: 'Monitor', settings: 'Settings' };
  document.title = titles[state.route] + ' · Sambista';
  document.querySelectorAll('.nav a[data-route]').forEach((a) => {
    if (a.dataset.route === state.route) a.setAttribute('aria-current', 'page');
    else a.removeAttribute('aria-current');
  });
  closeNav();
  closeSearch();
  closeProfile();
  stopResourcePolling();
  searchInput.value = '';
  state.searchShares = null;
  state.searchSharesError = false;
  const load = ++state.load;
  const render = {
    overview: viewOverview, shares: viewShares, users: viewUsers,
    activity: viewActivity, monitor: viewMonitor, settings: viewSettings
  }[state.route];
  render(load);
  view.focus({ preventScroll: true });
}

async function boot() {
  if (!location.hash) history.replaceState(null, '', '#/overview');
  try {
    const ov = await api('/api/overview');
    state.overview = ov;
    setStatus(ov);
  } catch (e) {
    if (e.message === 'Sign in required') return;
  }
  renderRoute();
}

/* Overview */
function fmtCount(value) {
  const n = Number(value) || 0;
  if (n >= 1000) {
    const k = Math.round(n / 100) / 10;
    return (Number.isInteger(k) ? String(k) : k.toFixed(1)) + 'k';
  }
  return String(n);
}

function axisScale(value) {
  const v = Math.max(0, Number(value) || 0);
  const raw = Math.max(1, Math.ceil(v / 4));
  const pow = Math.pow(10, Math.floor(Math.log10(raw)));
  const step = Math.ceil(raw / pow) * pow;
  return { max: step * 4, step: step };
}

function upperFirst(value) {
  const text = value == null ? '' : String(value);
  return text ? text.charAt(0).toUpperCase() + text.slice(1) : 'Unknown';
}

function overviewFacts(ov) {
  const addresses = (ov.host && ov.host.addresses) || [];
  const config = ov.config || {};
  return el('div', { class: 'overview-factcard' },
    el('dl', { class: 'overview-facts' },
      fact('Host', (ov.host && ov.host.name) || 'Server'),
      fact('Address', addresses.length ? addresses.join(', ') : 'No LAN address'),
      fact('Samba', (ov.host && ov.host.samba) || 'Not found'),
      fact('Config', el('span', {},
        el('span', { text: config.path || '—' }), ' ',
        config.valid ? tag('valid', 'ok') : tag('invalid', 'bad')
      ))
    ),
    el('p', { class: 'overview-checked', title: fmtDate(ov.checked_at), text: 'Checked ' + fmtDate(ov.checked_at) })
  );
}

function overviewTitle(ov) {
  return el('details', { class: 'page-details' },
    el('summary', { class: 'page-title' }, el('h1', {}, 'Overview for today', icon('chevron-down'))),
    overviewFacts(ov)
  );
}

function statCard(card) {
  return el('a', {
    class: 'stat-card', href: card.href,
    'aria-label': card.label + ': ' + card.value + '. ' + card.pill + ', ' + card.note
  },
    el('div', { class: 'stat-top' },
      el('span', { class: 'stat-label', text: card.label }),
      icon(card.icon)
    ),
    el('div', { class: 'stat-value', text: String(card.value) }),
    el('div', { class: 'stat-foot' },
      el('span', { class: 'stat-pill' + (card.tone ? ' ' + card.tone : ''), text: card.pill }),
      el('span', { class: 'stat-note', text: card.note })
    )
  );
}

function sourceAvailable(ov, key) {
  if (!ov || !ov.sources) return true;
  return ov.sources[key] !== false;
}

function overviewStats(ov, users) {
  const root = !!(ov.host && ov.host.root);
  const sharesAvailable = sourceAvailable(ov, 'shares');
  const usersAvailable = sourceAvailable(ov, 'users');
  const activityAvailable = sourceAvailable(ov, 'activity');
  const shares = sharesAvailable ? (ov.shares || []) : [];
  const writable = shares.filter((s) => !s.read_only).length;
  const readOnly = shares.length - writable;
  const smbd = daemonState(ov.service && ov.service.smbd);
  const nmbd = daemonState(ov.service && ov.service.nmbd);
  const boot = bootLabel(smbd, nmbd);
  const valid = !!(ov.config && ov.config.valid);
  const warnings = (ov.config && ov.config.warnings) || [];
  const configNote = warnings.length ? plural(warnings.length, 'warning') : (valid ? 'config valid' : 'config invalid');
  const totalUsers = Number(ov.counts.users) || 0;
  const disabledUsers = usersAvailable && Array.isArray(users) ? users.filter((u) => u.disabled).length : null;
  const activeUsers = disabledUsers == null ? null : totalUsers - disabledUsers;

  let usersCard;
  if (!usersAvailable) {
    usersCard = { label: 'Active users', value: '—', icon: 'users', href: '#/users', pill: 'Unavailable', tone: 'neutral', note: root ? 'Check users' : 'Needs root' };
  } else if (activeUsers != null && users && users.length === totalUsers) {
    if (totalUsers === 0) {
      usersCard = { label: 'Active users', value: 0, icon: 'users', href: '#/users', pill: 'no accounts', tone: 'neutral', note: 'Add a user' };
    } else if (activeUsers === 0) {
      usersCard = { label: 'Active users', value: 0, icon: 'users', href: '#/users', pill: 'none active', tone: 'bad', note: totalUsers + ' disabled' };
    } else {
      usersCard = { label: 'Active users', value: activeUsers, icon: 'users', href: '#/users', pill: 'active', note: disabledUsers ? disabledUsers + ' disabled' : 'all enabled' };
    }
  } else {
    usersCard = { label: 'Samba users', value: totalUsers, icon: 'users', href: '#/users', pill: totalUsers + ' total', tone: 'neutral', note: 'Samba accounts' };
  }

  let shareCard;
  if (!sharesAvailable) {
    shareCard = { label: 'Total shares', value: '—', icon: 'folder', href: '#/shares', pill: 'Unavailable', tone: 'neutral', note: 'Check config' };
  } else {
    shareCard = {
      label: 'Total shares', value: shares.length, icon: 'folder', href: '#/shares',
      pill: writable + ' writable', tone: shares.length ? '' : 'neutral',
      note: readOnly ? readOnly + ' read only' : (shares.length ? 'all writable' : 'Add a share')
    };
  }

  const sessions = Number(ov.counts.sessions) || 0;
  const openFiles = Number(ov.counts.open_files) || 0;
  const locks = Number(ov.counts.locks) || 0;
  let connectionCard;
  if (!activityAvailable) {
    connectionCard = { label: 'Connections', value: '—', icon: 'activity', href: '#/activity', pill: 'Unavailable', tone: 'neutral', note: root ? 'Check activity' : 'Needs root' };
  } else {
    connectionCard = {
      label: 'Connections', value: sessions, icon: 'activity', href: '#/activity',
      pill: plural(openFiles, 'open file'), tone: sessions ? '' : 'neutral',
      note: locks ? plural(locks, 'lock') : 'no locks'
    };
  }

  let servicePill;
  let serviceTone = '';
  const serviceNote = configNote;
  if (smbd.active) {
    if (!valid) {
      servicePill = 'config invalid';
      serviceTone = 'warn';
    } else {
      servicePill = 'boot ' + boot;
      serviceTone = boot === 'enabled' ? '' : 'warn';
    }
  } else if (smbd.state === 'unknown') {
    servicePill = 'could not check';
    serviceTone = 'warn';
  } else {
    servicePill = 'smbd ' + (smbd.state === 'inactive' ? 'stopped' : smbd.state);
    serviceTone = 'bad';
  }

  let serviceValue = 'Unknown';
  if (smbd.active) serviceValue = 'Running';
  else if (smbd.state === 'inactive') serviceValue = 'Stopped';
  else if (smbd.state === 'failed') serviceValue = 'Failed';
  else if (smbd.state === 'activating' || smbd.state === 'reloading') serviceValue = 'Starting';
  else if (smbd.state === 'deactivating') serviceValue = 'Stopping';

  const serviceCard = {
    label: 'Service', value: serviceValue,
    icon: 'shield', href: '#/settings', pill: servicePill, tone: serviceTone, note: serviceNote
  };

  return el('div', { class: 'stats-grid' },
    statCard(shareCard), statCard(usersCard), statCard(connectionCard), statCard(serviceCard)
  );
}

function loadCell(label) {
  const value = el('span', { class: 'load-value', text: '—' });
  const note = el('span', { class: 'load-note', text: '' });
  return {
    root: el('div', { class: 'load-cell' },
      el('span', { class: 'load-label', text: label }), value, note
    ),
    value, note
  };
}

function overviewLoadPanel() {
  const cpu = loadCell('CPU');
  const memory = loadCell('Memory');
  const load = loadCell('Load average');
  const temperature = loadCell('Temperature');
  const root = panel('Host load',
    el('div', { class: 'load-grid' }, cpu.root, memory.root, load.root, temperature.root),
    { className: 'host-load', sub: '—' }
  );
  return { root, cpu, memory, load, temperature, sub: root.querySelector('.section-head .sub') };
}

function updateOverviewLoad(refs, data) {
  const demo = !!(state.session && state.session.demo);
  if (!data || !data.ready) {
    [refs.cpu, refs.memory, refs.load, refs.temperature].forEach((cell) => {
      cell.value.textContent = '—';
      cell.note.textContent = '';
    });
    refs.sub.textContent = data && data.notice ? 'Unavailable' : (demo ? 'Demo data' : 'Collecting…');
    return;
  }
  const total = Number(data.memory_total_bytes) || 0;
  const used = Number(data.memory_used_bytes) || 0;
  const memPct = total ? Math.round((used / total) * 100) : 0;
  const hottest = hottestTemperature(data);
  refs.cpu.value.textContent = fmtPercent(data.cpu_percent);
  refs.cpu.note.textContent = cpuTopologyText(data);
  refs.memory.value.textContent = fmtBytes(used);
  refs.memory.note.textContent = memPct + '% of ' + fmtBytes(total);
  refs.load.value.textContent = (Number(data.load1) || 0).toFixed(2);
  refs.load.note.textContent = '5m ' + (Number(data.load5) || 0).toFixed(2) + ' · 15m ' + (Number(data.load15) || 0).toFixed(2);
  refs.temperature.value.textContent = hottest ? fmtTemp(hottest.celsius) : '—';
  refs.temperature.note.textContent = hottest ? [hottest.device, hottest.name].filter(Boolean).join(' ') : 'No sensors';
  refs.sub.textContent = (demo ? 'Demo data · ' : '') + 'Updated ' + fmtTime(data.sampled_at);
}

function startOverviewResourcePolling(refs, load) {
  stopResourcePolling();
  let busy = false;
  async function refresh() {
    if (busy || document.hidden || state.route !== 'overview' || state.load !== load) return;
    busy = true;
    try {
      const data = await api('/api/resources?summary=1');
      if (state.route !== 'overview' || state.load !== load) return;
      updateOverviewLoad(refs, data);
    } catch (e) {
      if (e.message === 'Sign in required') return;
      if (state.route === 'overview' && state.load === load) refs.sub.textContent = 'Unavailable';
    } finally {
      busy = false;
    }
  }
  refresh();
  resourceTimer = setInterval(refresh, RESOURCE_POLL_MS);
}

function activityChart(ov) {
  const rows = [];
  if (sourceAvailable(ov, 'activity')) {
    rows.push(
      { key: 'open-files', label: 'Open files', value: Number(ov.counts.open_files) || 0, solid: false },
      { key: 'locks', label: 'Locks', value: Number(ov.counts.locks) || 0, solid: true },
      { key: 'connections', label: 'Connections', value: Number(ov.counts.sessions) || 0, solid: false }
    );
  }
  if (sourceAvailable(ov, 'shares')) {
    rows.push({ key: 'shares', label: 'Shares', value: Number(ov.counts.shares) || 0, solid: false });
  }
  if (!rows.length) return null;
  rows.sort((a, b) => b.value - a.value);

  const scale = axisScale(rows.reduce((m, row) => Math.max(m, row.value), 0));
  const label = 'Server totals. ' + rows.map((row) => row.value + ' ' + row.label.toLowerCase()).join(', ') + '.';
  const chart = el('div', { class: 'chart', role: 'img', 'aria-label': label });

  rows.forEach((row) => {
    const pct = scale.max ? Math.min(100, (row.value / scale.max) * 100) : 0;
    const valueText = fmtCount(row.value);
    const track = el('span', { class: 'chart-track' });
    for (let i = 1; i <= 4; i++) track.append(el('span', { class: 'chart-guide g' + i, 'aria-hidden': 'true' }));
    if (row.value > 0) {
      const bar = el('span', { class: 'chart-bar ' + (row.solid ? 'solid' : 'soft') });
      bar.style.width = pct + '%';
      const needed = ((valueText.length * 6.4 + 18) / 180) * 100;
      if (pct >= needed) {
        bar.append(el('span', { class: 'chart-value', text: valueText }));
      } else {
        const outside = el('span', { class: 'chart-value out', text: valueText });
        outside.style.left = 'calc(' + pct + '% + 8px)';
        track.append(outside);
      }
      track.prepend(bar);
    } else {
      const outside = el('span', { class: 'chart-value out', text: valueText });
      outside.style.left = '8px';
      track.append(outside);
    }
    chart.append(el('span', { class: 'chart-label', text: row.label }), track);
  });

  const ticks = el('div', { class: 'chart-ticks' });
  for (let i = 0; i < 5; i++) ticks.append(el('span', { text: fmtCount(scale.step * i) }));
  chart.append(el('span', { 'aria-hidden': 'true' }), ticks);
  return chart;
}

function visibleSessionShares(session) {
  return (session.shares || []).filter((name) => name && !/^(ipc\$|print\$|printers)$/i.test(name));
}

function shareLookup(ov) {
  const lookup = new Map();
  (ov.shares || []).forEach((share) => lookup.set(String(share.name).toLowerCase(), share.name));
  return lookup;
}

function configuredSessionShares(session, lookup) {
  const seen = new Set();
  const names = [];
  visibleSessionShares(session).forEach((name) => {
    const key = String(name).toLowerCase();
    if (!lookup.has(key) || seen.has(key)) return;
    seen.add(key);
    names.push(lookup.get(key));
  });
  return names;
}

function connectionCounts(ov, lookup) {
  const counts = new Map();
  ((ov.activity && ov.activity.sessions) || []).forEach((session) => {
    configuredSessionShares(session, lookup).forEach((name) => {
      const key = name.toLowerCase();
      counts.set(key, (counts.get(key) || 0) + 1);
    });
  });
  return counts;
}

function accessPill(share) {
  if (share.read_only) return el('span', { class: 'pill accent', text: 'Read only' });
  if (share.guest_ok) return el('span', { class: 'pill dark', text: 'Guest' });
  if (share.write_list) return el('span', { class: 'pill positive', text: 'Write list' });
  return el('span', { class: 'pill positive', text: 'Writable' });
}

function topSharesPanel(ov) {
  const title = 'Top shares';
  if (!sourceAvailable(ov, 'shares')) {
    return panel(title, emptyState('folder', 'Shares unavailable', 'The Samba config could not be read.', null, null), {
      flush: true, className: 'insight-panel ranked-panel'
    });
  }
  if (!sourceAvailable(ov, 'activity')) {
    const root = !!(ov.host && ov.host.root);
    return panel(title, emptyState('activity', 'Connection counts unavailable', root ? 'Check the Samba service, then reload.' : 'Start Sambista as root to read connections.', null, null), {
      flush: true, className: 'insight-panel ranked-panel'
    });
  }
  const shares = ov.shares || [];
  if (!shares.length) {
    return panel(title, emptyState('folder', 'No shares yet', 'Add a folder to the network.', 'New share', () => openShareForm(null)), {
      flush: true, className: 'insight-panel ranked-panel'
    });
  }
  const lookup = shareLookup(ov);
  const counts = connectionCounts(ov, lookup);
  const ranked = shares.map((share, index) => ({
    share: share, index: index, connections: counts.get(String(share.name).toLowerCase()) || 0
  })).sort((a, b) => (b.connections - a.connections) || (a.index - b.index)).slice(0, 2);

  const rows = el('div', { class: 'ranked-list' }, ranked.map((entry, index) => {
    const sub = entry.share.comment || entry.share.path || entry.share.valid_users || 'All users';
    return el('div', { class: 'rank-row' },
      el('span', { class: 'rank-badge', text: String(index + 1) }),
      el('div', { class: 'rank-main' },
        el('span', { class: 'rank-name', text: entry.share.name }),
        el('span', { class: 'rank-sub', title: sub, text: sub })
      ),
      el('div', { class: 'rank-side' },
        el('span', { class: 'rank-value' }, String(entry.connections), el('span', { class: 'rank-unit', text: 'open' })),
        accessPill(entry.share)
      )
    );
  }));

  return panel(title, el('div', { class: 'ranked-content' },
    rows,
    el('div', { class: 'panel-foot' }, el('a', { class: 'panel-foot-link', href: '#/shares' }, 'See all', icon('arrow-right')))
  ), { flush: true, className: 'insight-panel ranked-panel' });
}

function sessionSharePills(session, lookup) {
  const names = configuredSessionShares(session, lookup);
  if (!names.length) return '—';
  const pills = names.slice(0, 2).map((name, index) => el('span', {
    class: 'tag ' + (index === 0 ? 'solid' : 'dark'), title: name, text: name
  }));
  if (names.length > 2) {
    pills.push(el('span', { class: 'tag soft', title: names.slice(2).join(', '), text: '+' + (names.length - 2) }));
  }
  return el('div', { class: 'tag-list' }, pills);
}

function connectedTime(value) {
  const parsed = Date.parse(value || '');
  return isNaN(parsed) ? 0 : parsed;
}

function recentPanel(ov) {
  const all = (ov.activity && ov.activity.sessions) || [];
  const title = 'Recent Activity';
  if (!sourceAvailable(ov, 'activity')) {
    const root = !!(ov.host && ov.host.root);
    return panel(title, emptyState('activity', 'Connections unavailable', root ? 'Check the Samba service, then reload.' : 'Start Sambista as root to read connections.', null, null), {
      flush: true, className: 'recent-panel'
    });
  }
  if (!all.length) {
    return panel(title, emptyState('activity', 'No open connections', 'Samba reports none.', null, null), {
      flush: true, className: 'recent-panel'
    });
  }
  const lookup = shareLookup(ov);
  const sessions = all.slice().sort((a, b) => connectedTime(b.connected) - connectedTime(a.connected)).slice(0, 3);
  const rows = sessions.map((session) => el('tr', {},
    td(el('span', { class: 'cell-name', text: session.user || '—' })),
    td(el('span', { text: session.machine || session.host || '—' }), 'hide-sm'),
    td(sessionSharePills(session, lookup)),
    td(el('time', {
      class: 'session-when', datetime: session.connected || null,
      title: fmtDate(session.connected), text: timeAgo(session.connected)
    }))
  ));
  const table = el('table', { class: 'ledger' },
    el('thead', {}, el('tr', {}, th('User'), th('Machine', 'hide-sm'), th('Shares'), th('Connected'))),
    el('tbody', {}, rows)
  );
  return panel(title, table, { flush: true, className: 'recent-panel' });
}

async function viewOverview(load) {
  stopResourcePolling();
  loading('Overview');
  try {
    const results = await Promise.allSettled([api('/api/overview'), api('/api/users')]);
    if (results[0].status === 'rejected') throw results[0].reason;
    if (load !== state.load) return;
    const ov = results[0].value;
    const users = results[1].status === 'fulfilled' ? (results[1].value.users || []) : null;
    state.overview = ov;
    setStatus(ov);
    done();
    const hostLoad = overviewLoadPanel();
    const storage = overviewStoragePanel();
    const kids = [overviewTitle(ov), ...((ov.notices || []).map((n) => notice(n, false)))];
    if (state.update && state.update.available) kids.push(updateNotice(state.update));
    const chart = activityChart(ov) || emptyState('activity', 'Totals unavailable', 'Counts could not be read. Start Sambista as root or check the service, then reload.', null, null);
    kids.push(el('div', { class: 'overview-grid' },
      overviewStats(ov, users),
      hostLoad.root,
      storage.root,
      el('div', { class: 'insight-grid' },
        panel('Server totals', chart, { flush: true, className: 'insight-panel chart-panel' }),
        topSharesPanel(ov)
      ),
      recentPanel(ov)
    ));
    view.replaceChildren(...kids);
    startOverviewResourcePolling(hostLoad, load);
    refreshOverviewStorage(storage, load);
  } catch (e) {
    if (e.message !== 'Sign in required') errorView('Overview', e, load);
  }
}

/* Shares */
function folderText(f) {
  if (!f || !f.exists) return 'missing';
  const mode = f.mode || '';
  if (f.owner && f.group) return f.owner + ':' + f.group + (mode ? ' ' + mode : '');
  if (f.owner) return f.owner + (mode ? ' ' + mode : '');
  if (f.group) return ':' + f.group + (mode ? ' ' + mode : '');
  return mode || '—';
}

function shareOptions(s) {
  const tags = [];
  if (s.read_only) tags.push(tag('Read only'));
  if (s.guest_ok) tags.push(tag('Guest', 'dark'));
  if (s.write_list) tags.push(tag('Write: ' + s.write_list, 'accent'));
  if (!tags.length) tags.push(tag('Writable', 'ok'));
  return el('div', { class: 'tag-list' }, tags);
}

function shareRow(s) {
  return el('tr', {},
    td(el('div', {},
      el('div', { class: 'cell-name' }, icon('folder'), el('span', { text: s.name })),
      s.comment ? el('span', { class: 'cell-sub', title: s.comment, text: s.comment }) : null
    )),
    td(el('span', { class: 'path', text: s.path, title: s.path }), 'hide-sm'),
    td(s.valid_users || 'All users', 'hide-sm'),
    td(el('span', { class: 'mono small', text: folderText(s.folder) }), 'hide-sm'),
    td(shareOptions(s), 'hide-sm'),
    td(el('div', { class: 'row-actions' },
      iconBtn('pencil', 'Edit ' + s.name, () => openShareForm(s)),
      iconBtn('trash', 'Delete ' + s.name, () => confirmDeleteShare(s))
    ), 'right')
  );
}

async function viewShares(load) {
  loading('Shares');
  try {
    const res = await api('/api/shares');
    if (load !== state.load) return;
    done();
    const shares = res.shares || [];
    const head = page('Shares', plural(shares.length, 'share'),
      btn('New share', { primary: true, onClick: () => openShareForm(null) }));
    let body;
    if (!shares.length) {
      body = panel('', emptyState('folder', 'No shares yet', 'Add a folder to the network.', 'New share', () => openShareForm(null)), { flush: true });
    } else {
      body = panel('', el('table', { class: 'ledger' },
        el('thead', {}, el('tr', {}, th('Name'), th('Path', 'hide-sm'), th('Access', 'hide-sm'), th('Folder', 'hide-sm'), th('Options', 'hide-sm'), th('', 'right'))),
        el('tbody', {}, shares.map(shareRow))
      ), { flush: true });
    }
    const kids = [head];
    if (state.overview && state.overview.host && !state.overview.host.root) {
      kids.push(notice('Read-only session. Start Sambista as root to change shares.', false));
    }
    kids.push(body);
    view.replaceChildren(...kids);
  } catch (e) {
    if (e.message !== 'Sign in required') errorView('Shares', e, load);
  }
}

/* Users */
function userRow(u) {
  return el('tr', {},
    td(el('div', { class: 'cell-name' }, icon('users'), el('span', { text: u.name }))),
    td(u.full_name || '—', 'hide-sm'),
    td(u.disabled ? tag('Disabled', 'warn') : tag('Active', 'ok')),
    td(el('div', { class: 'row-actions' },
      iconBtn('key', 'Change password for ' + u.name, () => openPasswordForm(u)),
      iconBtn('power', (u.disabled ? 'Enable ' : 'Disable ') + u.name, () => toggleUser(u)),
      iconBtn('trash', 'Remove ' + u.name, () => confirmDeleteUser(u))
    ), 'right')
  );
}

async function viewUsers(load) {
  loading('Users');
  try {
    const res = await api('/api/users');
    if (load !== state.load) return;
    done();
    const users = res.users || [];
    const head = page('Users', plural(users.length, 'user'),
      btn('Add user', { primary: true, onClick: openUserForm, icon: 'user-plus' }));
    const kids = [head];
    if (res.notice) kids.push(notice(res.notice, false));
    if (!users.length) {
      kids.push(panel('', emptyState('users', 'No Samba users', 'Add a Linux account and give it Samba access.', 'Add user', openUserForm), { flush: true }));
    } else {
      kids.push(panel('', el('table', { class: 'ledger' },
        el('thead', {}, el('tr', {}, th('Name'), th('Full name', 'hide-sm'), th('Status'), th('', 'right'))),
        el('tbody', {}, users.map(userRow))
      ), { flush: true }));
    }
    view.replaceChildren(...kids);
  } catch (e) {
    if (e.message !== 'Sign in required') errorView('Users', e, load);
  }
}

/* Activity */
async function viewActivity(load) {
  loading('Activity');
  try {
    const act = await api('/api/activity');
    if (load !== state.load) return;
    done();
    const sessions = act.sessions || [];
    const meta = plural(sessions.length, 'connection') + ' · ' + plural(act.open_files, 'open file') + ' · ' + plural(act.locks, 'lock');
    const head = page('Activity', meta, btn('Refresh', { onClick: () => renderRoute(), icon: 'refresh' }));
    const kids = [head];
    if (act.notice) kids.push(notice(act.notice, false));
    if (!sessions.length) {
      kids.push(panel('', emptyState('activity', 'No open connections', 'Samba reports none.', null, null), { flush: true }));
    } else {
      const rows = sessions.map((s) => el('tr', {},
        td(el('div', { class: 'cell-name', text: s.user })),
        td(el('div', {},
          el('div', { text: s.machine || '—' }),
          s.host && s.host !== s.machine ? el('span', { class: 'cell-sub', text: s.host }) : null
        )),
        td((visibleSessionShares(s).length ? visibleSessionShares(s).join(', ') : '—'), 'hide-sm'),
        td(s.protocol || '—', 'num hide-sm'),
        td(s.encryption || '—', 'num hide-sm'),
        td(el('span', { title: fmtDate(s.connected), text: timeAgo(s.connected) }))
      ));
      kids.push(panel('', el('table', { class: 'ledger' },
        el('thead', {}, el('tr', {}, th('User'), th('Machine'), th('Shares', 'hide-sm'), th('Protocol', 'hide-sm'), th('Encryption', 'hide-sm'), th('Connected'))),
        el('tbody', {}, rows)
      ), { flush: true }));
    }
    view.replaceChildren(...kids);
  } catch (e) {
    if (e.message !== 'Sign in required') errorView('Activity', e, load);
  }
}

/* Monitor */
const MONITOR_LIMITS = {
  cpu: [70, 90],
  memory: [75, 90],
  load: [0.7, 1],
  temperature: [70, 85],
  processCpu: [20, 50],
  processMemory: [10, 25]
};

function usageTone(value, limits) {
  if (!Number.isFinite(value)) return '';
  if (value >= limits[1]) return 'bad';
  if (value >= limits[0]) return 'warn';
  return '';
}

function setTone(node, tone) {
  node.classList.remove('warn', 'bad');
  if (tone) node.classList.add(tone);
}

const STORAGE_SERIES = 8;

function storageShare(part, total) {
  if (!total) return '—';
  const pct = ((Number(part) || 0) / total) * 100;
  if (pct > 0 && pct < 1) return '<1%';
  return Math.round(pct) + '%';
}

function storageSeries(index) {
  return 'series-' + (index % STORAGE_SERIES);
}

function storageLegendRow(name, value, cls, denom, opts) {
  const o = opts || {};
  const bad = !!o.error;
  return el('li', {
    class: 'storage-row' + (bad ? ' unavailable' : ''),
    title: o.title || null
  },
    el('span', { class: 'storage-swatch ' + (bad ? 'none' : cls), 'aria-hidden': 'true' }),
    el('span', { class: 'storage-name', text: name }),
    el('span', { class: 'storage-size', text: bad ? 'Unreadable' : fmtBytes(Number(value) || 0) }),
    el('span', { class: 'storage-share', text: bad ? '—' : storageShare(value, denom) })
  );
}

function storageDonut(segments, usedPercent) {
  const box = 168, mid = box / 2, radius = 60, width = 20;
  const circumference = 2 * Math.PI * radius;
  const svg = document.createElementNS(SVGNS, 'svg');
  svg.setAttribute('class', 'donut');
  svg.setAttribute('viewBox', '0 0 ' + box + ' ' + box);
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('focusable', 'false');
  const ring = document.createElementNS(SVGNS, 'g');
  ring.setAttribute('transform', 'rotate(-90 ' + mid + ' ' + mid + ')');
  const track = document.createElementNS(SVGNS, 'circle');
  track.setAttribute('class', 'donut-track');
  track.setAttribute('cx', String(mid));
  track.setAttribute('cy', String(mid));
  track.setAttribute('r', String(radius));
  track.setAttribute('stroke-width', String(width));
  ring.append(track);
  const total = segments.reduce((sum, seg) => sum + seg.value, 0);
  let offset = 0;
  segments.forEach((seg) => {
    const arc = total > 0 ? circumference * (seg.value / total) : 0;
    const dash = Math.max(arc - 2, Math.min(arc, 1));
    const slice = document.createElementNS(SVGNS, 'circle');
    slice.setAttribute('class', 'donut-seg ' + seg.cls);
    slice.setAttribute('cx', String(mid));
    slice.setAttribute('cy', String(mid));
    slice.setAttribute('r', String(radius));
    slice.setAttribute('stroke-width', String(width));
    slice.setAttribute('stroke-dasharray', dash + ' ' + (circumference - dash));
    slice.setAttribute('stroke-dashoffset', String(-offset));
    const tip = document.createElementNS(SVGNS, 'title');
    tip.textContent = seg.label + ': ' + fmtBytes(seg.value) + ' (' + storageShare(seg.value, total) + ')';
    slice.append(tip);
    ring.append(slice);
    offset += arc;
  });
  svg.append(ring);
  const center = el('div', { class: 'donut-center', 'aria-hidden': 'true' },
    el('span', { class: 'donut-value', text: Math.round(Number(usedPercent) || 0) + '%' }),
    el('span', { class: 'donut-label', text: 'used' })
  );
  return el('div', { class: 'storage-chart' }, svg, center);
}

function storageFilesystem(fs) {
  const total = Number(fs.total_bytes) || 0;
  const used = Number(fs.used_bytes) || 0;
  const free = Number(fs.free_bytes) || 0;
  const other = Number(fs.other_bytes) || 0;
  const folders = fs.folders || [];
  const segments = [];
  folders.forEach((folder, index) => {
    const size = Number(folder.used_bytes) || 0;
    if (!folder.error && size > 0) segments.push({ label: folder.name, value: size, cls: storageSeries(index) });
  });
  if (other > 0) segments.push({ label: 'Other used', value: other, cls: 'seg-other' });
  if (free > 0) segments.push({ label: 'Free', value: free, cls: 'seg-free' });
  const chartTotal = segments.reduce((sum, seg) => sum + seg.value, 0);
  const denom = Math.max(total, chartTotal);
  const rows = folders.map((folder, index) => storageLegendRow(
    folder.name, Number(folder.used_bytes) || 0, storageSeries(index), denom,
    { error: folder.error, title: folder.error || folder.path }
  ));
  if (other > 0) rows.push(storageLegendRow('Other used', other, 'seg-other', denom, { title: 'Used on this filesystem, outside the listed shares' }));
  if (free > 0) rows.push(storageLegendRow('Free', free, 'seg-free', denom, { title: 'Space non-root users can still write' }));
  return el('div', { class: 'storage-fs' },
    storageDonut(segments, fs.used_percent),
    el('div', { class: 'storage-detail' },
      el('dl', { class: 'storage-totals' },
        el('div', {}, el('dt', { text: 'Used' }), el('dd', { text: fmtBytes(used) })),
        el('div', {}, el('dt', { text: 'Free' }), el('dd', { text: fmtBytes(free) })),
        el('div', {}, el('dt', { text: 'Total' }), el('dd', { text: fmtBytes(total) }))
      ),
      el('ul', { class: 'storage-legend' }, rows)
    )
  );
}

function renderStorage(refs, data) {
  refs.sub.textContent = 'Sampled ' + fmtTime(data.sampled_at);
  const systems = data.filesystems || [];
  const kids = systems.map(storageFilesystem);
  if (!systems.length) kids.push(el('p', { class: 'panel-note', text: data.notice || 'No share folders to measure.' }));
  else if (data.notice) kids.push(el('p', { class: 'storage-note', text: data.notice }));
  refs.body.replaceChildren(...kids);
}

function showStorageError(refs, message, retry) {
  refs.sub.textContent = 'Unavailable';
  refs.body.replaceChildren(
    notice(message || 'Disk usage could not be read.', true),
    btn('Retry', { onClick: retry })
  );
}


function overviewStoragePanel() {
  const body = el('div', { class: 'storage-summary' },
    el('p', { class: 'panel-note', text: 'Measuring storage…' })
  );
  const root = panel('Storage', body, { className: 'overview-storage', sub: '—' });
  return { root, body, sub: root.querySelector('.section-head .sub') };
}

function overviewStorageTotals(total, used, free) {
  return el('dl', { class: 'storage-totals' },
    el('div', {}, el('dt', { text: 'Used' }), el('dd', { text: fmtBytes(used) })),
    el('div', {}, el('dt', { text: 'Free' }), el('dd', { text: fmtBytes(free) })),
    el('div', {}, el('dt', { text: 'Total' }), el('dd', { text: fmtBytes(total) }))
  );
}

function renderOverviewStorage(refs, data) {
  const systems = data.filesystems || [];
  if (!systems.length) {
    refs.sub.textContent = '—';
    refs.body.replaceChildren(el('p', { class: 'panel-note', text: data.notice || 'No share folders to measure.' }));
    return;
  }
  let total = 0, used = 0, free = 0;
  systems.forEach((fs) => {
    total += Number(fs.total_bytes) || 0;
    used += Number(fs.used_bytes) || 0;
    free += Number(fs.free_bytes) || 0;
  });
  const segments = [];
  if (used > 0) segments.push({ label: 'Used', value: used, cls: 'series-0' });
  if (free > 0) segments.push({ label: 'Free', value: free, cls: 'seg-free' });
  refs.sub.textContent = 'Sampled ' + fmtTime(data.sampled_at);
  refs.body.replaceChildren(
    storageDonut(segments, total > 0 ? (used / total) * 100 : 0),
    overviewStorageTotals(total, used, free),
    el('a', { class: 'storage-more', href: '#/monitor' }, 'See folders', icon('arrow-right'))
  );
}

async function refreshOverviewStorage(refs, load) {
  try {
    const data = await api('/api/disk');
    if (state.route !== 'overview' || state.load !== load) return;
    renderOverviewStorage(refs, data);
  } catch (e) {
    if (e.message === 'Sign in required') return;
    if (state.route !== 'overview' || state.load !== load) return;
    refs.sub.textContent = 'Unavailable';
    refs.body.replaceChildren(el('p', { class: 'panel-note', text: 'Storage could not be read.' }));
  }
}

function monitorCard(label) {
  const value = el('span', { class: 'stat-value', text: '—' });
  const note = el('span', { class: 'stat-note', text: '' });
  return {
    root: el('div', { class: 'stat-card monitor-stat' },
      el('span', { class: 'stat-label', text: label }), value, note
    ),
    value, note
  };
}

function processRow(proc, memoryTotal) {
  const name = proc && proc.name ? proc.name : 'Process';
  const cpuTone = usageTone(Number(proc.cpu_percent) || 0, MONITOR_LIMITS.processCpu);
  const memPct = memoryTotal > 0 ? ((Number(proc.memory_bytes) || 0) / memoryTotal) * 100 : NaN;
  const memTone = usageTone(memPct, MONITOR_LIMITS.processMemory);
  const tone = cpuTone === 'bad' || memTone === 'bad' ? 'bad' : (cpuTone || memTone);
  return el('tr', { class: tone ? 'row-' + tone : '' },
    td(el('span', { class: 'process-name', text: name, title: name })),
    td(fmtPercent(proc.cpu_percent), 'num right'),
    td(fmtBytes(proc.memory_bytes), 'num right'),
    td(String(proc.pid), 'num right')
  );
}

function tempItem(temp) {
  const name = temp && temp.name ? String(temp.name) : 'Sensor';
  const device = temp && temp.device ? String(temp.device) : '';
  const source = temp && temp.source ? String(temp.source) : '';
  const tone = usageTone(Number(temp && temp.celsius) || 0, MONITOR_LIMITS.temperature);
  return el('div', { class: 'temp-item', title: [source, device].filter(Boolean).join(' · ') },
    el('div', { class: 'temp-label' },
      el('span', { class: 'temp-name', text: name }),
      el('span', { class: 'temp-device', text: device || source })
    ),
    el('span', { class: 'temp-value' + (tone ? ' ' + tone : ''), text: fmtTemp(temp && temp.celsius) })
  );
}

function buildMonitorPage(data, refresh) {
  const host = data.host || {};
  const uptime = el('span', { class: 'monitor-muted', text: '· up ' + fmtUptime(data.uptime_seconds) });
  const meta = el('span', { class: 'monitor-meta' },
    distroMark(host),
    el('span', { class: 'monitor-os', text: host.os || 'Linux' }),
    uptime,
    el('span', { class: 'monitor-muted', text: '· every ' + (MONITOR_POLL_MS / 1000) + 's' })
  );
  if (state.session && state.session.demo) {
    meta.append(el('span', { class: 'monitor-muted', text: '· demo data' }));
  }
  const head = page('Resource monitor', meta, btn('Refresh', { icon: 'refresh', onClick: refresh }));
  const cpu = monitorCard('CPU');
  const memory = monitorCard('Memory');
  const load = monitorCard('Load average');
  const temperature = monitorCard('Temperature');
  const stats = el('div', { class: 'stats-grid monitor-stats' }, cpu.root, memory.root, load.root, temperature.root);
  const tempGrid = el('div', { class: 'temp-grid' });
  const tempPanel = panel('Temperatures', tempGrid, { className: 'monitor-temps', sub: '—' });
  const tempSub = tempPanel.querySelector('.section-head .sub');
  const tbody = el('tbody');
  const table = el('table', { class: 'ledger monitor-ledger' },
    el('thead', {}, el('tr', {}, th('Process'), th('CPU', 'right'), th('Memory', 'right'), th('PID', 'right'))),
    tbody
  );
  const processPanel = panel('Processes', table, {
    flush: true, className: 'monitor-processes', sub: '—',
    scrollLabel: 'Processes, scroll for more rows'
  });
  const sub = processPanel.querySelector('.section-head .sub');
  const scroller = processPanel.querySelector('.table-scroll');
  const storageBody = el('div', { class: 'storage-body' },
    el('p', { class: 'panel-note', text: 'Measuring share folders…' })
  );
  const storagePanel = panel('Storage', storageBody, { className: 'monitor-storage', sub: '—' });
  const storageSub = storagePanel.querySelector('.section-head .sub');
  return {
    head,
    body: el('div', { class: 'overview-grid monitor-grid' }, stats, storagePanel, tempPanel, processPanel),
    cards: { cpu, memory, load, temperature },
    tempGrid, tempSub, tbody, sub, scroller, uptime,
    storage: { body: storageBody, sub: storageSub }
  };
}

function updateMonitorPage(refs, data) {
  const total = Number(data.memory_total_bytes) || 0;
  const used = Number(data.memory_used_bytes) || 0;
  const memPct = total ? Math.round((used / total) * 100) : 0;
  const procs = data.processes || [];
  const logical = Number(data.cpu_threads) || Number(data.cpu_cores) || 0;
  const load1 = Number(data.load1) || 0;
  refs.cards.cpu.value.textContent = fmtPercent(data.cpu_percent);
  refs.cards.cpu.note.textContent = cpuTopologyText(data);
  setTone(refs.cards.cpu.value, usageTone(Number(data.cpu_percent) || 0, MONITOR_LIMITS.cpu));
  refs.cards.memory.value.textContent = fmtBytes(used);
  refs.cards.memory.note.textContent = memPct + '% of ' + fmtBytes(total);
  setTone(refs.cards.memory.value, usageTone(total > 0 ? (used / total) * 100 : NaN, MONITOR_LIMITS.memory));
  refs.cards.load.value.textContent = load1.toFixed(2);
  refs.cards.load.note.textContent = '5m ' + (Number(data.load5) || 0).toFixed(2) + ' · 15m ' + (Number(data.load15) || 0).toFixed(2);
  setTone(refs.cards.load.value, usageTone(logical > 0 ? load1 / logical : NaN, MONITOR_LIMITS.load));
  const temps = (data.temperatures || []).slice().sort((a, b) => (Number(b.celsius) || 0) - (Number(a.celsius) || 0));
  const hottest = temps[0];
  refs.cards.temperature.value.textContent = hottest ? fmtTemp(hottest.celsius) : '—';
  refs.cards.temperature.note.textContent = hottest ? [hottest.device, hottest.name].filter(Boolean).join(' ') : 'No sensors';
  setTone(refs.cards.temperature.value, hottest ? usageTone(Number(hottest.celsius) || 0, MONITOR_LIMITS.temperature) : '');
  refs.tempSub.textContent = plural(temps.length, 'sensor');
  if (temps.length) refs.tempGrid.replaceChildren(...temps.map(tempItem));
  else refs.tempGrid.replaceChildren(el('p', { class: 'panel-note', text: 'No thermal sensors exposed.' }));
  refs.uptime.textContent = '· up ' + fmtUptime(data.uptime_seconds);
  refs.sub.textContent = plural(Number(data.process_count) || procs.length, 'process', 'processes') + ' · updated ' + fmtTime(data.sampled_at);
  const scroll = refs.scroller ? refs.scroller.scrollTop : 0;
  if (procs.length) refs.tbody.replaceChildren(...procs.map((proc) => processRow(proc, total)));
  else refs.tbody.replaceChildren(el('tr', {}, td('No readable processes', 'muted'), td(''), td(''), td('')));
  if (refs.scroller) refs.scroller.scrollTop = scroll;
}

function showMonitorUnavailable(message) {
  view.replaceChildren(
    page('Resource monitor', 'CPU, memory, temperatures and processes'),
    panel('', el('div', {},
      notice(message || 'Resource usage is unavailable.', true),
      btn('Retry', { onClick: () => renderRoute() })
    ))
  );
}

function stopResourcePolling() {
  if (resourceTimer) {
    clearInterval(resourceTimer);
    resourceTimer = null;
  }
}

function viewMonitor(load) {
  stopResourcePolling();
  loading('Resource monitor');
  let refs = null;
  let busy = false;
  let storageBusy = false;
  let storageData = null;
  let storageFailure = null;

  async function refreshStorage() {
    if (storageBusy || state.route !== 'monitor' || state.load !== load) return;
    storageBusy = true;
    if (refs) {
      refs.storage.sub.textContent = 'Scanning…';
      refs.storage.body.setAttribute('aria-busy', 'true');
    }
    try {
      const data = await api('/api/disk');
      if (state.route !== 'monitor' || state.load !== load) return;
      storageData = data;
      storageFailure = null;
      if (refs) renderStorage(refs.storage, data);
    } catch (e) {
      if (e.message === 'Sign in required') return;
      if (state.route !== 'monitor' || state.load !== load) return;
      storageData = null;
      storageFailure = e;
      if (refs) showStorageError(refs.storage, e.message, refreshStorage);
    } finally {
      storageBusy = false;
      if (refs) refs.storage.body.removeAttribute('aria-busy');
    }
  }

  async function refresh() {
    if (busy || document.hidden || state.route !== 'monitor' || state.load !== load) return;
    busy = true;
    try {
      const data = await api('/api/resources');
      if (state.route !== 'monitor' || state.load !== load) return;
      if (!data.ready) {
        if (data.notice) {
          done();
          stopResourcePolling();
          showMonitorUnavailable(data.notice);
        }
        return;
      }
      done();
      if (!refs) {
        refs = buildMonitorPage(data, refreshAll);
        view.replaceChildren(refs.head, refs.body);
        if (storageData) renderStorage(refs.storage, storageData);
        else if (storageFailure) showStorageError(refs.storage, storageFailure.message, refreshStorage);
        else if (!storageBusy) refreshStorage();
      }
      updateMonitorPage(refs, data);
    } catch (e) {
      if (e.message === 'Sign in required') return;
      if (state.route !== 'monitor' || state.load !== load) return;
      if (refs) return;
      done();
      stopResourcePolling();
      showMonitorUnavailable(e.message);
    } finally {
      busy = false;
    }
  }

  function refreshAll() {
    refresh();
    refreshStorage();
  }

  refresh();
  refreshStorage();
  resourceTimer = setInterval(refresh, MONITOR_POLL_MS);
}

/* Settings */
function warningList(warnings) {
  return el('ul', { class: 'warning-list' }, (warnings || []).map((w) => el('li', {}, icon('alert'), el('span', { text: w }))));
}

async function viewSettings(load) {
  loading('Settings');
  try {
    const ov = await api('/api/overview');
    if (load !== state.load) return;
    state.overview = ov;
    setStatus(ov);
    done();
    const head = page('Settings', 'Configuration and service');
    const kids = [head];
    if (state.session && state.session.demo) kids.push(notice('Demo mode. Changes stay in memory.', false));
    if (!ov.host.root) kids.push(notice('Not running as root. Saves, user changes, and service actions will fail.', true));

    const smbd = daemonState(ov.service.smbd);
    const nmbd = daemonState(ov.service.nmbd);
    const boot = bootLabel(smbd, nmbd);
    const serviceBody = el('div', {},
      el('dl', { class: 'fact-list' },
        el('div', {}, el('dt', { text: 'smbd' }), el('dd', {}, el('span', { class: 'daemon-state' }, el('span', { class: 'status-dot ' + (smbd.active ? 'ok' : 'bad') }), el('span', { text: smbd.state })))),
        el('div', {}, el('dt', { text: 'nmbd' }), el('dd', {}, el('span', { class: 'daemon-state' }, el('span', { class: 'status-dot ' + (nmbd.active ? 'ok' : 'bad') }), el('span', { text: nmbd.state })))),
        el('div', {}, el('dt', { text: 'Boot' }), el('dd', { text: boot })),
        el('div', {}, el('dt', { text: 'Samba' }), el('dd', { text: ov.host.samba || 'not found' })),
        el('div', {}, el('dt', { text: 'Config' }), el('dd', {}, ov.config.valid ? tag('valid', 'ok') : tag('invalid', 'bad')))
      ),
      el('div', { class: 'service-actions' },
        btn('Reload config', { onClick: reloadService, icon: 'refresh' }),
        btn('Restart Samba', { onClick: confirmRestart, icon: 'power' }),
        btn('Test config', { onClick: testConfig, icon: 'shield' }),
        btn(boot === 'enabled' ? 'Disable at boot' : 'Enable at boot', { onClick: () => setBoot(boot !== 'enabled'), icon: 'power' })
      )
    );

    const configBody = el('div', {},
      el('dl', { class: 'fact-list' },
        el('div', {}, el('dt', { text: 'Path' }), el('dd', { text: ov.config.path })),
        el('div', {}, el('dt', { text: 'Modified' }), el('dd', { text: fmtDate(ov.config.modified) })),
        el('div', {}, el('dt', { text: 'Last backup' }), ov.config.backup ? el('dd', { text: baseName(ov.config.backup), title: ov.config.backup }) : el('dd', { text: 'none' })),
        el('div', {}, el('dt', { text: 'Includes' }), el('dd', { text: ov.config.includes && ov.config.includes.length ? ov.config.includes.join(', ') : 'none' }))
      ),
      ov.config.warnings && ov.config.warnings.length ? warningList(ov.config.warnings) : null
    );

    const serverBody = el('div', {},
      el('dl', { class: 'fact-list' },
        el('div', {}, el('dt', { text: 'Host' }), el('dd', { text: ov.host.name })),
        el('div', {}, el('dt', { text: 'OS' }), el('dd', {}, el('span', { class: 'os-name' }, distroMark(ov.host), el('span', { text: ov.host.os || 'Linux' })))),
        el('div', {}, el('dt', { text: 'Address' }), el('dd', { text: ov.host.addresses && ov.host.addresses.length ? ov.host.addresses.join(', ') : 'none' })),
        el('div', {}, el('dt', { text: 'Root' }), el('dd', { text: ov.host.root ? 'yes' : 'no' }))
      ),
      el('p', { class: 'panel-note server-note' }, 'Reset the admin password with ', el('span', { class: 'inline-code', text: 'sambista passwd' }), '.'),
      el('div', { class: 'actions-row' }, btn('Sign out', { onClick: logout, icon: 'logout' }))
    );

    const backups = ov.config.backups || [];
    const backupsBody = backups.length
      ? el('div', { class: 'backup-list' }, backups.slice(0, 8).map((b) => el('div', { class: 'backup-row' },
          el('div', { class: 'backup-name' },
            el('span', { class: 'mono small', text: b.name }),
            el('span', { class: 'muted small', text: fmtBytes(b.size) + ' · ' + fmtDate(b.modified) })
          ),
          btn('Restore', { small: true, onClick: () => restoreBackup(b) })
        )))
      : el('p', { class: 'panel-note', text: 'No backups yet. The first save creates one.' });

    kids.push(el('div', { class: 'settings-grid' },
      panel('Service', serviceBody),
      panel('Configuration', configBody),
      updatesPanel(),
      panel('Server', serverBody, { className: 'span-2' }),
      panel('Backups', backupsBody, { className: 'span-2' })
    ));
    view.replaceChildren(...kids);
  } catch (e) {
    if (e.message !== 'Sign in required') errorView('Settings', e, load);
  }
}

/* Dialogs */
function openDialog(opts) {
  closeModal();
  modal.className = opts.dialogClass || '';
  const busyLabel = opts.busyLabel || 'Saving';
  const form = el('form', { class: 'dialog-form' });
  const head = el('div', { class: 'dialog-head' },
    el('div', {},
      el('h2', { id: 'modal-title', text: opts.title }),
      opts.subtitle ? el('p', { text: opts.subtitle }) : null
    ),
    el('button', { class: 'icon-btn', type: 'button', 'aria-label': 'Close', onClick: closeModal }, icon('x'))
  );
  const body = el('div', { class: 'dialog-body' }, opts.body);
  const actions = el('div', { class: 'dialog-actions' }, opts.actions || []);
  form.append(head, body, actions);
  form.addEventListener('input', () => {
    const err = form.querySelector('.form-error');
    if (err) err.hidden = true;
  });
  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    const submit = form.querySelector('button[type="submit"]');
    const err = form.querySelector('.form-error');
    if (err) err.hidden = true;
    if (submit) { submit.disabled = true; submit.dataset.label = submit.textContent; submit.textContent = busyLabel; }
    try {
      await opts.onSubmit(form);
    } catch (ex) {
      if (err) { err.textContent = ex.message; err.hidden = false; }
      else toast(ex.message, true);
      if (submit) { submit.disabled = false; submit.textContent = submit.dataset.label || 'Save'; }
    }
  });
  modal.append(form);
  modal.showModal();
  const first = modal.querySelector('input:not([disabled]), select, textarea');
  if (first) first.focus();
  return form;
}

function closeModal() {
  if (modal.open) modal.close();
  modal.replaceChildren();
}

function openInfo(title, subtitle, body) {
  openDialog({
    title, subtitle,
    body,
    actions: [btn('Close', { onClick: closeModal })],
    onSubmit: async () => closeModal()
  });
}

function openConfirm(title, message, label, action, busyLabel) {
  openDialog({
    title,
    busyLabel,
    body: el('div', {},
      el('p', { class: 'panel-note', text: message }),
      el('p', { class: 'form-error', role: 'alert', hidden: true })
    ),
    actions: [
      btn('Cancel', { onClick: closeModal }),
      el('button', { class: 'btn btn-danger', type: 'submit', text: label })
    ],
    onSubmit: async () => { await action(); }
  });
}

function field(label, input, hint, info) {
  if (info) {
    return el('div', { class: 'field' },
      fieldHeading(label, info, input.id || null),
      input,
      hint ? el('span', { class: 'field-hint', text: hint }) : null
    );
  }
  return el('label', { class: 'field' },
    el('span', { class: 'field-label', text: label }),
    input,
    hint ? el('span', { class: 'field-hint', text: hint }) : null
  );
}

function checkbox(name, label, checked) {
  const input = el('input', { type: 'checkbox', name });
  input.checked = !!checked;
  return el('label', { class: 'check-row' }, input, el('span', { text: label }));
}

function optionCheckbox(name, label, description, checked) {
  const input = el('input', { type: 'checkbox', name });
  input.checked = !!checked;
  return el('label', { class: 'check-option' },
    input,
    el('span', { class: 'check-option-copy' },
      el('span', { class: 'check-option-label', text: label }),
      el('span', { class: 'check-option-desc', text: description })
    )
  );
}

function textInput(name, value, attrs) {
  const a = Object.assign({ type: 'text', name, value: value || '' }, attrs || {});
  return el('input', a);
}

let infoSeq = 0;

function fieldHeading(label, info, inputId) {
  const title = inputId
    ? el('label', { class: 'field-label', for: inputId, text: label })
    : el('span', { class: 'field-label', text: label });
  return el('div', { class: 'field-head' }, title, info ? infoButton(label, info) : null);
}

function infoButton(label, text) {
  const menuId = 'field-info-' + (++infoSeq);
  const button = el('button', {
    class: 'info-btn', type: 'button', popovertarget: menuId,
    'aria-label': 'About ' + label, title: 'About ' + label,
    'aria-expanded': 'false', 'aria-controls': menuId
  }, icon('info'));
  const menu = el('div', {
    class: 'info-menu', id: menuId, popover: 'auto', role: 'note', tabindex: '-1', text
  });
  closePickerOnFocusOut(button, menu);
  let scrollBound = false;
  menu.addEventListener('toggle', () => {
    const open = menu.matches(':popover-open');
    button.setAttribute('aria-expanded', open ? 'true' : 'false');
    if (open) {
      placePopover(button, menu, 280);
      menu.focus({ preventScroll: true });
      if (!scrollBound) scrollBound = closePickerOnScroll(button, menu);
    }
  });
  return el('span', { class: 'info-wrap' }, button, menu);
}

function splitAccess(value) {
  return String(value || '').split(/[,\s]+/).map((v) => v.trim()).filter((v, i, list) => v && list.indexOf(v) === i);
}

function placePopover(trigger, menu, minWidth) {
  const pad = 8;
  const gap = 6;
  const rect = trigger.getBoundingClientRect();
  const width = Math.min(Math.max(rect.width, minWidth || 0), window.innerWidth - pad * 2);
  menu.style.width = width + 'px';
  menu.style.left = Math.max(pad, Math.min(rect.left, window.innerWidth - width - pad)) + 'px';
  menu.style.top = (rect.bottom + gap) + 'px';
  const placed = menu.getBoundingClientRect();
  if (placed.bottom > window.innerHeight - pad) {
    menu.style.top = Math.max(pad, rect.top - gap - placed.height) + 'px';
  }
}

function closePickerOnFocusOut(trigger, menu) {
  const leave = (e) => {
    const next = e.relatedTarget;
    if (next && (next === trigger || menu.contains(next))) return;
    if (menu.matches(':popover-open')) menu.hidePopover();
  };
  trigger.addEventListener('focusout', leave);
  menu.addEventListener('focusout', leave);
}

function closePickerOnScroll(trigger, menu) {
  const scroller = trigger.closest('.dialog-body');
  if (!scroller) return false;
  scroller.addEventListener('scroll', () => {
    if (menu.matches(':popover-open')) menu.hidePopover();
  }, { passive: true });
  return true;
}

function accessPicker(o) {
  const menuId = o.id + '-menu';
  const selected = splitAccess(o.value);
  const directory = { users: [], groups: [], loaded: false, incomplete: false };
  const hidden = el('input', { type: 'hidden', name: o.name });
  const search = el('input', {
    type: 'text', class: 'picker-search', placeholder: 'Search or type a name',
    'aria-label': o.label + ': search or type a name', autocomplete: 'off', spellcheck: 'false'
  });
  const options = el('div', { class: 'access-options' });
  const menu = el('div', { class: 'access-menu', id: menuId, popover: 'auto' },
    el('div', { class: 'picker-search-wrap' }, icon('search'), search),
    options
  );
  const values = el('div', { class: 'access-values' });
  const toggle = el('button', {
    class: 'access-toggle', type: 'button', popovertarget: menuId,
    'aria-expanded': 'false', 'aria-controls': menuId
  }, icon('chevron-down'));
  const control = el('div', { class: 'access-control', id: o.id }, values, toggle);
  let pressedOpen = false;
  control.addEventListener('pointerdown', () => { pressedOpen = menu.matches(':popover-open'); });
  control.addEventListener('click', (e) => {
    const wasOpen = pressedOpen;
    pressedOpen = false;
    if (e.target.closest('.access-chip-remove') || e.target.closest('.access-toggle')) return;
    if (wasOpen) {
      if (menu.matches(':popover-open')) menu.hidePopover();
      return;
    }
    toggle.click();
  });

  function sync() {
    hidden.value = selected.join(', ');
    const empty = !selected.length;
    values.replaceChildren(...selected.map((value) => el('span', { class: 'access-chip' },
      el('span', { class: 'access-chip-text', text: value }),
      el('button', {
        class: 'access-chip-remove', type: 'button', 'aria-label': 'Remove ' + value,
        onClick: (e) => {
          e.stopPropagation();
          pressedOpen = false;
          toggleValue(value, false);
          toggle.focus({ preventScroll: true });
        }
      }, icon('x'))
    )));
    if (empty) values.append(el('span', { class: 'access-placeholder', text: o.placeholder }));
    options.querySelectorAll('input[type="checkbox"]').forEach((box) => {
      box.checked = selected.indexOf(box.dataset.value) >= 0;
    });
    toggle.setAttribute('aria-label', o.label + ': ' + (empty ? 'none selected' : selected.join(', ')));
    control.classList.toggle('is-empty', empty);
  }

  function toggleValue(value, on) {
    const at = selected.indexOf(value);
    if (on && at < 0) selected.push(value);
    if (!on && at >= 0) selected.splice(at, 1);
    sync();
  }

  function addFromSearch() {
    const query = search.value.trim();
    if (!query) return;
    splitAccess(query).forEach((part) => {
      const known = optionValues().filter((v) => v.toLowerCase() === part.toLowerCase());
      const value = known.length ? known[0] : part;
      if (selected.indexOf(value) < 0) toggleValue(value, true);
    });
    search.value = '';
    search.focus({ preventScroll: true });
    render();
  }

  function optionValues() {
    return directory.users.map((u) => u.name).concat(directory.groups.map((g) => '@' + g));
  }

  function optionRow(value, note) {
    const box = el('input', { type: 'checkbox' });
    box.dataset.value = value;
    box.checked = selected.indexOf(value) >= 0;
    box.addEventListener('change', () => toggleValue(value, box.checked));
    return el('label', { class: 'access-option' },
      box,
      el('span', { class: 'access-option-text', text: value }),
      note ? el('span', { class: 'access-option-note', text: note }) : null
    );
  }

  function section(title, rows) {
    if (!rows.length) return [];
    return [el('div', { class: 'access-group-label', text: title })].concat(rows);
  }

  function render() {
    const query = search.value.trim();
    const q = query.toLowerCase();
    const users = directory.users.filter((u) => u.name.toLowerCase().indexOf(q) >= 0).map((u) => ({ value: u.name, note: u.disabled ? 'Disabled' : '' }));
    const groups = directory.groups.filter((g) => ('@' + g).toLowerCase().indexOf(q) >= 0).map((g) => ({ value: '@' + g, note: '' }));
    const known = optionValues().map((v) => v.toLowerCase());
    const extra = selected.filter((v) => known.indexOf(v.toLowerCase()) < 0 && v.toLowerCase().indexOf(q) >= 0).map((v) => ({ value: v, note: '' }));
    const found = users.concat(groups);
    const exact = found.some((v) => v.value.toLowerCase() === q);
    const kids = [];
    kids.push(...section('Users', users.map((u) => optionRow(u.value, u.note))));
    kids.push(...section('Groups', groups.map((g) => optionRow(g.value, g.note))));
    kids.push(...section('Other selected', extra.map((v) => optionRow(v.value, v.note))));
    if (!directory.loaded) kids.push(el('p', { class: 'access-note', text: 'Loading users and groups…' }));
    else if (directory.incomplete) kids.push(el('p', { class: 'access-note', text: 'Some names could not be loaded. Type one and press Enter.' }));
    else if (!found.length && !extra.length && !query) kids.push(el('p', { class: 'access-note', text: 'No users or groups found. Type a name and press Enter.' }));
    if (query && !exact) {
      kids.push(el('button', {
        class: 'access-add', type: 'button',
        onClick: addFromSearch
      }, icon('plus'), el('span', { text: 'Add “' + query + '”' })));
    }
    options.replaceChildren(...kids);
  }

  search.addEventListener('input', render);
  search.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') {
      e.preventDefault();
      addFromSearch();
    }
  });
  closePickerOnFocusOut(toggle, menu);
  let scrollBound = false;
  menu.addEventListener('toggle', () => {
    const open = menu.matches(':popover-open');
    toggle.setAttribute('aria-expanded', open ? 'true' : 'false');
    control.classList.toggle('is-open', open);
    if (open) {
      render();
      placePopover(control, menu, 300);
      search.focus({ preventScroll: true });
      if (!scrollBound) scrollBound = closePickerOnScroll(toggle, menu);
    } else if (search.value) {
      search.value = '';
      render();
    }
  });

  sync();
  render();
  const node = el('div', { class: 'field' },
    fieldHeading(o.label, o.info, null),
    hidden,
    control,
    o.hint ? el('span', { class: 'field-hint', text: o.hint }) : null,
    menu
  );
  return {
    node,
    setDirectory(result) {
      directory.users = result.users;
      directory.groups = result.groups;
      directory.incomplete = result.incomplete;
      directory.loaded = true;
      render();
      sync();
    }
  };
}

function modeValue(raw) {
  const text = String(raw || '').trim();
  if (!text) return { empty: true, valid: true, special: 0, perms: 0 };
  const match = /^0?([0-7]{3,4})$/.exec(text);
  if (!match) return { empty: false, valid: false, special: 0, perms: 0 };
  const digits = match[1];
  return {
    empty: false, valid: true,
    special: digits.length === 4 ? parseInt(digits[0], 8) : 0,
    perms: parseInt(digits.slice(-3), 8)
  };
}

function modeText(bits) {
  const text = (bits & 4 ? 'r' : '') + (bits & 2 ? 'w' : '') + (bits & 1 ? 'x' : '');
  return text || '—';
}

function modeSummary(mode) {
  if (mode.empty) return 'No permissions set';
  if (!mode.valid) return 'Use octal digits, e.g. 0664';
  return 'Owner ' + modeText((mode.perms >> 6) & 7) +
    ' · Group ' + modeText((mode.perms >> 3) & 7) +
    ' · Other ' + modeText(mode.perms & 7);
}

function modeField(o) {
  const menuId = o.id + '-menu';
  const input = textInput(o.name, o.value, {
    id: o.id, placeholder: o.placeholder, maxlength: '5', inputmode: 'numeric',
    pattern: '0?[0-7]{3,4}', autocomplete: 'off', spellcheck: 'false'
  });
  const readout = el('span', { class: 'mode-readout' });
  const trigger = el('button', {
    class: 'mode-trigger', type: 'button', id: o.id + '-permissions', popovertarget: menuId,
    'aria-expanded': 'false', 'aria-controls': menuId, title: 'Pick read, write and execute permissions'
  }, el('span', { text: 'Permissions' }), icon('chevron-down'));
  trigger.setAttribute('aria-label', o.label + ' permissions');
  const boxes = new Map();
  const roles = ['Owner', 'Group', 'Other'];
  const rows = [
    { label: 'Read', bits: [0o400, 0o040, 0o004] },
    { label: 'Write', bits: [0o200, 0o020, 0o002] },
    { label: 'Execute', bits: [0o100, 0o010, 0o001] }
  ];
  const grid = el('div', { class: 'mode-grid', role: 'group', 'aria-label': o.label + ' permissions' },
    el('span', {}), ...roles.map((role) => el('span', { class: 'mode-grid-col', text: role }))
  );
  rows.forEach((row) => {
    grid.append(el('span', { class: 'mode-row-label', text: row.label }));
    row.bits.forEach((bit, index) => {
      const box = el('input', { type: 'checkbox', 'aria-label': roles[index] + ' ' + row.label.toLowerCase() });
      box.addEventListener('change', () => {
        const mode = modeValue(input.value);
        const special = mode.valid ? mode.special : 0;
        let perms = mode.valid ? mode.perms : 0;
        if (box.checked) perms |= bit;
        else perms &= ~bit;
        input.value = (special ? String(special) : '0') + (perms & 0o777).toString(8).padStart(3, '0');
        sync();
      });
      boxes.set(bit, box);
      grid.append(el('label', { class: 'mode-check' }, box));
    });
  });
  const menu = el('div', { class: 'mode-menu', id: menuId, popover: 'auto' }, grid);

  function sync() {
    const mode = modeValue(input.value);
    readout.textContent = modeSummary(mode);
    readout.classList.toggle('invalid', !mode.valid);
    boxes.forEach((box, bit) => { box.checked = mode.valid && !mode.empty && (mode.perms & bit) !== 0; });
  }

  input.addEventListener('input', sync);
  closePickerOnFocusOut(trigger, menu);
  let scrollBound = false;
  menu.addEventListener('toggle', () => {
    const open = menu.matches(':popover-open');
    trigger.setAttribute('aria-expanded', open ? 'true' : 'false');
    if (open) {
      placePopover(trigger, menu, 288);
      const first = grid.querySelector('input');
      if (first) first.focus({ preventScroll: true });
      if (!scrollBound) scrollBound = closePickerOnScroll(trigger, menu);
    }
  });
  sync();
  return el('div', { class: 'field' },
    fieldHeading(o.label, o.info, o.id),
    el('div', { class: 'mode-control' }, input, trigger),
    readout,
    o.hint ? el('span', { class: 'field-hint', text: o.hint }) : null,
    menu
  );
}

async function shareDirectory() {
  const [users, groups] = await Promise.allSettled([api('/api/users'), api('/api/groups')]);
  return {
    users: users.status === 'fulfilled' ? (users.value.users || []) : [],
    groups: groups.status === 'fulfilled' ? (groups.value.groups || []) : [],
    incomplete: users.status !== 'fulfilled' || groups.status !== 'fulfilled'
  };
}

function openShareForm(share) {
  const editing = !!share;
  const name = textInput('name', share ? share.name : '', {
    required: true, maxlength: '32',
    disabled: editing || false, autocomplete: 'off'
  });
  const path = textInput('path', share ? share.path : '', { required: true, placeholder: '/srv/share' });
  const comment = textInput('comment', share ? share.comment : '');
  const usersList = el('datalist', { id: 'share-user-options' });
  const groupsList = el('datalist', { id: 'share-group-options' });
  const valid = accessPicker({
    id: 'share-allowed', name: 'valid_users', label: 'Allowed users and groups',
    value: share ? share.valid_users : '', placeholder: 'Choose users or groups',
    hint: 'Empty means everyone'
  });
  const write = accessPicker({
    id: 'share-write', name: 'write_list', label: 'Write list',
    value: share ? share.write_list : '', placeholder: 'Choose users or groups',
    hint: 'Empty means standard permissions',
    info: 'Users and groups who can write even when Read only is on.'
  });
  const fgroup = textInput('force_group', share ? share.force_group : '', {
    id: 'share-force-group', placeholder: 'staff', list: 'share-group-options', autocomplete: 'off'
  });
  const owner = textInput('owner', share && share.folder ? share.folder.owner : '', {
    id: 'share-owner', placeholder: 'deuce', list: 'share-user-options', autocomplete: 'off'
  });
  const group = textInput('group', share && share.folder ? share.folder.group : '', {
    id: 'share-folder-group', placeholder: 'deuce', list: 'share-group-options', autocomplete: 'off'
  });
  const cmask = modeField({
    id: 'share-create-mask', name: 'create_mask', label: 'Create mask',
    value: share ? share.create_mask : '', placeholder: '0664',
    hint: 'Maximum permissions for new files',
    info: 'Applies to files created through this share. Files added on the server keep their own permissions.'
  });
  const dmask = modeField({
    id: 'share-directory-mask', name: 'directory_mask', label: 'Directory mask',
    value: share ? share.directory_mask : '', placeholder: '0775',
    hint: 'Maximum permissions for new folders',
    info: 'Applies to folders created through this share. Folders added on the server keep their own permissions.'
  });
  const dirMode = modeField({
    id: 'share-folder-mode', name: 'dir_mode', label: 'Folder mode',
    value: share && share.folder ? share.folder.mode : '0755', placeholder: '0755',
    hint: 'Used when the folder is created or applied'
  });

  const body = el('div', {},
    el('div', { class: 'form-grid' },
      field('Name', name, 'Used in the network path'),
      field('Path', path, 'Absolute path on this server'),
      el('div', { class: 'span-2' }, field('Comment', comment)),
      valid.node,
      write.node,
      field('Folder owner', owner, 'Defaults to the only allowed user', 'Unix owner. Applied when a missing folder is created or Apply owner and mode is on.'),
      field('Folder group', group, 'Optional; pick or type', 'Unix group. Applied with Folder owner.'),
      dirMode,
      field('Force group', fgroup, 'Optional; pick or type', 'Every session uses this group for permission checks and new files.'),
      cmask,
      dmask,
      el('div', { class: 'span-2 option-group' },
        el('div', { class: 'field-head' }, el('span', { class: 'field-label', text: 'Options' })),
        el('div', { class: 'option-grid' },
          optionCheckbox('browseable', 'Browseable', 'Show in the network browser', share ? share.browseable : true),
          optionCheckbox('read_only', 'Read only', 'Blocks writes except for the Write list', share ? share.read_only : false),
          optionCheckbox('guest_ok', 'Guest access', 'Allow connections without signing in', share ? share.guest_ok : false),
          editing ? null : optionCheckbox('create_dir', 'Create folder if missing', 'Make the path when saving', false),
          optionCheckbox('apply_permissions', 'Apply owner and mode', 'Also change the existing folder', false)
        )
      ),
      editing ? el('p', { class: 'panel-note span-2', text: 'Folder: ' + folderText(share.folder) }) : null
    ),
    usersList,
    groupsList,
    el('p', { class: 'form-error', role: 'alert', hidden: true })
  );

  openDialog({
    title: editing ? 'Edit share' : 'New share',
    subtitle: editing ? share.path : 'A folder on this server',
    dialogClass: 'share-dialog',
    body,
    actions: [
      btn('Cancel', { onClick: closeModal }),
      el('button', { class: 'btn btn-primary', type: 'submit', text: editing ? 'Save share' : 'Create share' })
    ],
    onSubmit: async (form) => {
      const fd = new FormData(form);
      const payload = {
        name: editing ? share.name : String(fd.get('name') || '').trim(),
        path: String(fd.get('path') || '').trim(),
        comment: String(fd.get('comment') || '').trim(),
        browseable: fd.get('browseable') === 'on',
        read_only: fd.get('read_only') === 'on',
        guest_ok: fd.get('guest_ok') === 'on',
        valid_users: String(fd.get('valid_users') || '').trim(),
        write_list: String(fd.get('write_list') || '').trim(),
        create_mask: String(fd.get('create_mask') || '').trim(),
        directory_mask: String(fd.get('directory_mask') || '').trim(),
        force_group: String(fd.get('force_group') || '').trim(),
        owner: String(fd.get('owner') || '').trim(),
        group: String(fd.get('group') || '').trim(),
        dir_mode: String(fd.get('dir_mode') || '').trim(),
        create_dir: fd.get('create_dir') === 'on',
        apply_permissions: fd.get('apply_permissions') === 'on'
      };
      const res = await api(editing ? '/api/shares/' + encodeURIComponent(share.name) : '/api/shares', {
        method: editing ? 'PUT' : 'POST', json: payload
      });
      closeModal();
      if (res.warnings && res.warnings.length) toast('Saved. ' + res.warnings[0], true);
      else toast(editing ? 'Share saved' : 'Share created');
      renderRoute();
    }
  });

  shareDirectory().then((result) => {
    valid.setDirectory(result);
    write.setDirectory(result);
    usersList.replaceChildren(...result.users.map((u) => el('option', { value: u.name })));
    groupsList.replaceChildren(...result.groups.map((g) => el('option', { value: g })));
  });
}

function confirmDeleteShare(share) {
  openConfirm('Delete share', 'Delete ' + share.name + '? The folder and its files stay on disk.', 'Delete share', async () => {
    const res = await api('/api/shares/' + encodeURIComponent(share.name), { method: 'DELETE', json: {} });
    closeModal();
    if (res.warnings && res.warnings.length) toast('Deleted. ' + res.warnings[0], true);
    else toast('Share deleted');
    renderRoute();
  }, 'Deleting');
}

function openUserForm() {
  const name = textInput('name', '', { required: true, maxlength: '32', autocomplete: 'off' });
  const password = el('input', { type: 'password', name: 'password', required: true, minlength: '8', autocomplete: 'new-password' });
  const confirm = el('input', { type: 'password', name: 'confirm', required: true, minlength: '8', autocomplete: 'new-password' });
  const body = el('div', {},
    el('div', { class: 'form-grid' },
      el('div', { class: 'span-2' }, field('Username', name, 'Lowercase letters, digits, dash or underscore')),
      field('Password', password, 'At least 8 characters'),
      field('Again', confirm),
      el('div', { class: 'span-2' }, checkbox('create_unix', 'Create the Linux account if missing', true))
    ),
    el('p', { class: 'form-error', role: 'alert', hidden: true })
  );
  openDialog({
    title: 'Add user',
    subtitle: 'A Linux account with Samba access',
    body,
    actions: [
      btn('Cancel', { onClick: closeModal }),
      el('button', { class: 'btn btn-primary', type: 'submit', text: 'Add user' })
    ],
    onSubmit: async (form) => {
      const fd = new FormData(form);
      if (fd.get('password') !== fd.get('confirm')) throw new Error('Passwords do not match');
      await api('/api/users', {
        method: 'POST',
        json: {
          name: String(fd.get('name') || '').trim(),
          password: String(fd.get('password') || ''),
          create_unix: fd.get('create_unix') === 'on'
        }
      });
      closeModal();
      toast('User added');
      renderRoute();
    }
  });
}

function openPasswordForm(user) {
  const password = el('input', { type: 'password', name: 'password', required: true, minlength: '8', autocomplete: 'new-password' });
  const confirm = el('input', { type: 'password', name: 'confirm', required: true, minlength: '8', autocomplete: 'new-password' });
  const body = el('div', {},
    el('div', { class: 'form-grid' },
      field('New password', password, 'At least 8 characters'),
      field('Again', confirm)
    ),
    el('p', { class: 'form-error', role: 'alert', hidden: true })
  );
  openDialog({
    title: 'Change password',
    subtitle: user.name,
    body,
    actions: [
      btn('Cancel', { onClick: closeModal }),
      el('button', { class: 'btn btn-primary', type: 'submit', text: 'Change password' })
    ],
    onSubmit: async (form) => {
      const fd = new FormData(form);
      if (fd.get('password') !== fd.get('confirm')) throw new Error('Passwords do not match');
      await api('/api/users/' + encodeURIComponent(user.name) + '/password', {
        method: 'POST', json: { password: String(fd.get('password') || '') }
      });
      closeModal();
      toast('Password changed');
    }
  });
}

async function toggleUser(user) {
  const action = user.disabled ? 'enable' : 'disable';
  try {
    await api('/api/users/' + encodeURIComponent(user.name) + '/' + action, { method: 'POST', json: {} });
    toast('User ' + (user.disabled ? 'enabled' : 'disabled'));
    renderRoute();
  } catch (e) {
    toast(e.message, true);
  }
}

function confirmDeleteUser(user) {
  openConfirm('Remove user', 'Remove Samba access for ' + user.name + '? The Linux account stays.', 'Remove access', async () => {
    await api('/api/users/' + encodeURIComponent(user.name), { method: 'DELETE', json: {} });
    closeModal();
    toast('Samba access removed');
    renderRoute();
  }, 'Removing');
}

/* Service and config */
async function reloadService() {
  try {
    await api('/api/service/reload', { method: 'POST', json: {} });
    toast('Config reloaded');
    renderRoute();
  } catch (e) { toast(e.message, true); }
}

async function setBoot(enabled) {
  try {
    await api('/api/service/' + (enabled ? 'enable' : 'disable'), { method: 'POST', json: {} });
    toast(enabled ? 'Samba enabled at boot' : 'Samba disabled at boot');
    renderRoute();
  } catch (e) { toast(e.message, true); }
}

function confirmRestart() {
  openConfirm('Restart Samba', 'Restart smbd and nmbd? Open connections will drop.', 'Restart Samba', async () => {
    await api('/api/service/restart', { method: 'POST', json: {} });
    closeModal();
    toast('Samba restarted');
    renderRoute();
  }, 'Restarting');
}

function restoreBackup(b) {
  openConfirm('Restore config', 'Restore ' + b.name + '? The current file is backed up first.', 'Restore', async () => {
    const res = await api('/api/backups/' + encodeURIComponent(b.name) + '/restore', { method: 'POST', json: {} });
    closeModal();
    if (res.warnings && res.warnings.length) toast('Restored. ' + res.warnings[0], true);
    else toast('Config restored');
    renderRoute();
  }, 'Restoring');
}

function fmtBytes(n) {
  if (!n && n !== 0) return '—';
  if (n < 1024) return n + ' B';
  if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KiB';
  if (n < 1024 * 1024 * 1024) return (n / (1024 * 1024)).toFixed(1) + ' MiB';
  if (n < 1024 * 1024 * 1024 * 1024) return (n / (1024 * 1024 * 1024)).toFixed(1) + ' GiB';
  return (n / (1024 * 1024 * 1024 * 1024)).toFixed(1) + ' TiB';
}

function fmtPercent(n) {
  return (Number(n) || 0).toFixed(1) + '%';
}

function fmtTemp(n) {
  return (Number(n) || 0).toFixed(1) + '°C';
}

function cpuTopologyText(data) {
  const cores = Number(data && data.cpu_cores) || 0;
  const threads = Number(data && data.cpu_threads) || 0;
  const parts = [];
  if (cores > 0) parts.push(plural(cores, 'core'));
  if (threads > 0) parts.push(plural(threads, 'thread'));
  return parts.length ? parts.join(' · ') : '—';
}

function hottestTemperature(data) {
  const temps = (data && data.temperatures) || [];
  return temps.slice().sort((a, b) => (Number(b.celsius) || 0) - (Number(a.celsius) || 0))[0] || null;
}

function fmtTime(value) {
  const d = new Date(value);
  if (isNaN(d.getTime())) return '—';
  return d.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit', second: '2-digit' });
}

function fmtUptime(seconds) {
  let s = Math.max(0, Math.floor(Number(seconds) || 0));
  const days = Math.floor(s / 86400);
  s -= days * 86400;
  const hours = Math.floor(s / 3600);
  s -= hours * 3600;
  const minutes = Math.floor(s / 60);
  if (days) return days + 'd ' + hours + 'h';
  if (hours) return hours + 'h ' + minutes + 'm';
  return minutes + 'm';
}

async function testConfig() {
  try {
    const r = await api('/api/config/test', { method: 'POST', json: {} });
    const body = el('div', {},
      el('p', { class: 'panel-note', text: r.valid ? 'testparm accepted the current file.' : 'Fix the warnings before saving.' }),
      r.warnings && r.warnings.length ? warningList(r.warnings) : null
    );
    openInfo(r.valid ? 'Config valid' : 'Config invalid', r.valid ? 'No blocking errors' : 'testparm found problems', body);
  } catch (e) { toast(e.message, true); }
}

/* Top bar, search and menus */
searchForm.addEventListener('submit', (e) => {
  e.preventDefault();
  if (!searchInput.value.trim()) return;
  if (searchResults.hidden) renderSearch();
  if (searchItems.length) runSearchItem(searchItems[Math.max(0, searchActive)]);
});
searchInput.addEventListener('input', () => {
  loadSearchShares();
  renderSearch();
});
searchInput.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    if (!searchResults.hidden) {
      e.preventDefault();
      e.stopPropagation();
      searchInput.value = '';
      closeSearch();
    }
    return;
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    if (searchInput.value.trim() && searchResults.hidden) renderSearch();
    if (!searchItems.length) return;
    e.preventDefault();
    setSearchActive(searchActive + (e.key === 'ArrowDown' ? 1 : -1));
  }
});
searchResults.addEventListener('click', (e) => {
  const option = e.target && e.target.closest ? e.target.closest('.search-option') : null;
  if (!option) return;
  runSearchItem(searchItems[Number(option.dataset.index)]);
});
profileBtn.addEventListener('click', () => {
  if (!profileMenu.hidden) {
    closeProfile();
    return;
  }
  closeSearch();
  syncProfile();
  profileMenu.hidden = false;
  profileBtn.setAttribute('aria-expanded', 'true');
  const first = profileMenu.querySelector('.menu-item');
  if (first) first.focus();
});
profileMenu.addEventListener('focusout', () => {
  setTimeout(() => {
    if (profileMenu.hidden) return;
    const wrap = profileBtn.closest('.profile-wrap');
    if (wrap && !wrap.contains(document.activeElement)) closeProfile();
  }, 0);
});
$('#profile-refresh').addEventListener('click', () => {
  closeProfile();
  renderRoute();
});
$('#profile-logout').addEventListener('click', logout);
profileMenu.addEventListener('click', (e) => {
  if (e.target && e.target.closest && e.target.closest('a')) closeProfile();
});
$('#bell').addEventListener('click', showAlerts);
document.addEventListener('pointerdown', (e) => {
  const target = e.target;
  if (target && target.closest && !target.closest('.search-wrap')) closeSearch();
  if (target && target.closest && !target.closest('.profile-wrap')) closeProfile(false);
});

/* Boot */
$('#login-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const err = $('#login-error');
  const button = e.target.querySelector('button[type="submit"]');
  err.hidden = true;
  button.disabled = true;
  button.textContent = 'Signing in';
  try {
    await api('/api/login', { method: 'POST', json: { password: $('#password').value } });
    $('#password').value = '';
    showApp();
    await boot();
    loadUpdate();
  } catch (ex) {
    err.textContent = ex.message;
    err.hidden = false;
  } finally {
    button.disabled = false;
    button.textContent = 'Sign in';
  }
});

async function logout() {
  try { await api('/api/logout', { method: 'POST', json: {} }); } catch (e) { /* session already gone */ }
  state.overview = null;
  showLogin();
}

$('#logout').addEventListener('click', logout);
$('#menu').addEventListener('click', () => {
  closeSearch();
  closeProfile();
  const open = app.classList.toggle('nav-open');
  $('#scrim').hidden = !open;
  $('#menu').setAttribute('aria-expanded', open ? 'true' : 'false');
  document.body.classList.toggle('nav-locked', open && mobileNav.matches);
  syncRail();
  if (open) $('#close-nav').focus();
});
mobileNav.addEventListener('change', () => {
  if (!mobileNav.matches) {
    app.classList.remove('nav-open');
    $('#scrim').hidden = true;
    $('#menu').setAttribute('aria-expanded', 'false');
    document.body.classList.remove('nav-locked');
  }
  syncRail();
});
$('#scrim').addEventListener('click', closeNav);
$('#close-nav').addEventListener('click', closeNav);
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    const menuWasOpen = profileMenu && !profileMenu.hidden;
    closeNav();
    closeSearch();
    closeProfile(menuWasOpen);
  }
});
window.addEventListener('hashchange', () => { if (!app.hidden) renderRoute(); });
modal.addEventListener('click', (e) => { if (e.target === modal) closeModal(); });

(async function init() {
  let s = {};
  try {
    const res = await fetch('/api/session', { credentials: 'same-origin' });
    s = await res.json();
  } catch (e) { s = {}; }
  state.session = s;
  setVersion(s.version);
  if (s.authenticated) {
    showApp();
    await boot();
    loadUpdate();
  } else {
    showLogin();
  }
})();
