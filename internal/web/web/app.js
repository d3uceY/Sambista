'use strict';

const $ = (sel, root) => (root || document).querySelector(sel);
const view = $('#view');
const app = $('#app');
const login = $('#login');
const modal = $('#modal');
const toastEl = $('#toast');
const rail = $('#rail');
const mobileNav = window.matchMedia('(max-width: 900px)');
const state = { route: 'overview', load: 0, session: null, overview: null, update: null, updateLoading: false };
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

function svgEl(tag, attrs, text) {
  const node = document.createElementNS(SVGNS, tag);
  Object.keys(attrs || {}).forEach((k) => node.setAttribute(k, attrs[k]));
  if (text != null) node.textContent = text;
  return node;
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
      meta ? el('p', { class: 'view-meta', text: meta }) : null
    ),
    el('div', { class: 'view-actions' }, actions)
  );
}

function panel(title, body, opts) {
  const o = opts || {};
  const kids = [];
  if (title) {
    kids.push(el('div', { class: 'panel-head' },
      el('h2', { text: title }),
      o.action || (o.sub ? el('span', { class: 'sub', text: o.sub }) : null)
    ));
  }
  if (o.flush) kids.push(body);
  else kids.push(el('div', { class: 'panel-body' }, body));
  return el('section', { class: 'panel' + (o.className ? ' ' + o.className : '') }, kids);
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
  const kids = [icon(iconName), el('h3', { text: title }), el('p', { text })];
  if (actionLabel && action) kids.push(btn(actionLabel, { onClick: action }));
  return el('div', { class: 'empty' }, kids);
}

function shortHost(name) {
  if (!name) return 'server';
  return name.length > 20 ? name.slice(0, 19) + '…' : name;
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

function syncRail() {
  rail.inert = mobileNav.matches && !app.classList.contains('nav-open');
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
  state.update = null;
  state.updateLoading = false;
  syncUpdateChrome();
  document.title = 'Sambista';
  app.hidden = true;
  login.hidden = false;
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
  const smbd = ov.service.smbd || {};
  const active = !!smbd.active;
  const cls = 'status-dot ' + (active ? 'ok' : 'bad');
  $('#status-dot').className = cls;
  const addr = ov.host && ov.host.addresses && ov.host.addresses[0] ? ' · ' + ov.host.addresses[0] : '';
  $('#status-text').textContent = 'smbd ' + (smbd.state || 'unknown') + addr;
}

function daemonState(d) {
  const value = d || {};
  return {
    state: value.state || 'unknown',
    active: !!value.active,
    enabled: !!value.enabled
  };
}

function bootLabel(smbd, nmbd) {
  if (smbd.enabled && nmbd.enabled) return 'enabled';
  if (smbd.enabled || nmbd.enabled) return 'partial';
  return 'disabled';
}

function daemonRow(name, d) {
  return el('div', { class: 'daemon-row' },
    el('span', { class: 'daemon-name', text: name }),
    el('span', { class: 'daemon-state' },
      el('span', { class: 'status-dot ' + (d.active ? 'ok' : 'bad') }),
      el('span', { text: d.state }),
      el('span', { class: 'muted small', text: d.enabled ? '· boot' : '· no boot' })
    )
  );
}

function currentRoute() {
  const raw = (location.hash || '#/overview').replace(/^#\/?/, '');
  return ['overview', 'shares', 'users', 'activity', 'settings'].indexOf(raw) >= 0 ? raw : 'overview';
}

function renderRoute() {
  state.route = currentRoute();
  const titles = { overview: 'Overview', shares: 'Shares', users: 'Users', activity: 'Activity', settings: 'Settings' };
  document.title = titles[state.route] + ' · Sambista';
  document.querySelectorAll('.nav a').forEach((a) => {
    if (a.dataset.route === state.route) a.setAttribute('aria-current', 'page');
    else a.removeAttribute('aria-current');
  });
  closeNav();
  const load = ++state.load;
  const render = {
    overview: viewOverview, shares: viewShares, users: viewUsers,
    activity: viewActivity, settings: viewSettings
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
function seal(ov) {
  const active = !!daemonState(ov.service.smbd).active;
  const valid = !!ov.config.valid;
  const cls = !active ? 'seal idle' : (!valid ? 'seal warn' : 'seal');
  const word = !active ? 'IDLE' : (!valid ? 'CHECK' : 'SERVING');
  const svg = svgEl('svg', {
    viewBox: '0 0 220 220', class: cls, role: 'img',
    'aria-label': 'Service ' + word.toLowerCase()
  });
  const defs = svgEl('defs');
  defs.append(svgEl('path', {
    id: 'seal-arc', fill: 'none',
    d: 'M110,110 m-82,0 a82,82 0 1,1 164,0 a82,82 0 1,1 -164,0'
  }));
  svg.append(defs);
  [100, 91].forEach((r) => {
    svg.append(svgEl('circle', { cx: 110, cy: 110, r, class: 'line', 'stroke-width': r === 100 ? 1.6 : 1 }));
  });
  const ring = svgEl('text', { class: 'ring' });
  const tp = svgEl('textPath', {
    href: '#seal-arc', startOffset: '0', textLength: '514', lengthAdjust: 'spacing'
  }, 'SAMBISTA · FILE STATION · EST. 2026 · SAMBISTA · FILE STATION · EST. 2026 ·');
  ring.append(tp);
  svg.append(ring);
  svg.append(svgEl('text', { x: 110, y: 106, class: 'word', 'text-anchor': 'middle' }, word));
  svg.append(svgEl('text', { x: 110, y: 126, class: 'meta', 'text-anchor': 'middle' }, shortHost(ov.host.name)));
  svg.append(svgEl('text', { x: 110, y: 139, class: 'meta', 'text-anchor': 'middle' }, 'SMBD · ' + (ov.host.samba || '—')));
  return svg;
}

function serverPanel(ov) {
  const cfg = el('span', {}, el('span', { text: ov.config.path }), ' ',
    ov.config.valid ? tag('valid', 'ok') : tag('invalid', 'bad'));
  return el('section', { class: 'panel server-panel' },
    el('div', { class: 'server-seal' }, seal(ov)),
    el('div', { class: 'server-info' },
      el('div', { class: 'server-title' },
        el('h2', { text: ov.host.name || 'Server' }),
        tag(daemonState(ov.service.smbd).active ? 'smbd active' : 'smbd ' + daemonState(ov.service.smbd).state, daemonState(ov.service.smbd).active ? 'ok' : 'bad')
      ),
      el('dl', { class: 'facts' },
        fact('Address', ov.host.addresses && ov.host.addresses.length ? ov.host.addresses.join(', ') : 'No LAN address', { mono: true }),
        fact('Samba', ov.host.samba || 'Not found', { mono: true }),
        fact('Config', cfg, { wide: true }),
        fact('OS', ov.host.os || 'Linux', { wide: true })
      )
    )
  );
}

function servicePanel(ov) {
  const smbd = daemonState(ov.service.smbd);
  const nmbd = daemonState(ov.service.nmbd);
  const boot = bootLabel(smbd, nmbd);
  const body = el('div', {},
    el('div', { class: 'daemon-list' }, daemonRow('smbd', smbd), daemonRow('nmbd', nmbd)),
    el('p', { class: 'service-sub', text: 'Samba ' + (ov.host.samba || 'not found') + ' · boot ' + boot }),
    ov.config.warnings && ov.config.warnings.length
      ? el('p', { class: 'panel-note' }, icon('alert'), ' ' + plural(ov.config.warnings.length, 'config warning') + ' · ',
          el('a', { href: '#/settings', text: 'Review' }))
      : null,
    el('div', { class: 'service-actions' },
      btn('Reload config', { onClick: reloadService, icon: 'refresh' }),
      btn('Restart Samba', { onClick: confirmRestart, icon: 'power' }),
      btn(boot === 'enabled' ? 'Disable at boot' : 'Enable at boot', { onClick: () => setBoot(boot !== 'enabled'), icon: 'power' }),
      el('a', { class: 'btn btn-quiet', href: '#/settings' }, icon('settings'), el('span', { text: 'Settings' }))
    )
  );
  return panel('Service', body, { className: 'service-panel' });
}

function sharesPanel(ov) {
  const shares = ov.shares || [];
  if (!shares.length) {
    return panel('Shares', emptyState('folder', 'No shares yet', 'Add a folder to the network.', 'New share', () => openShareForm(null)), { flush: true, className: 'shares-panel' });
  }
  const rows = shares.slice(0, 5).map((s) => el('tr', {},
    td(el('div', { class: 'cell-name' }, icon('folder'), el('span', { text: s.name }))),
    td(el('span', { class: 'path', text: s.path, title: s.path }), 'hide-sm'),
    td(s.valid_users || 'All users')
  ));
  const table = el('table', { class: 'ledger' },
    el('thead', {}, el('tr', {}, th('Name'), th('Path', 'hide-sm'), th('Access'))),
    el('tbody', {}, rows)
  );
  return panel('Shares', table, {
    flush: true, className: 'shares-panel',
    action: el('a', { class: 'panel-link', href: '#/shares' }, 'All shares', icon('arrow-right'))
  });
}

function connectionsPanel(ov) {
  const sessions = (ov.activity && ov.activity.sessions) || [];
  let body;
  if (!sessions.length) {
    body = emptyState('activity', 'No open connections', 'Samba reports none.', null, null);
  } else {
    body = el('ul', { class: 'conn' }, sessions.slice(0, 3).map((s) => el('li', {},
      el('div', {},
        el('div', { class: 'who', text: s.user }),
        el('div', { class: 'machine', text: s.machine || s.host || '—' })
      ),
      el('div', { class: 'what', text: (s.shares && s.shares.length ? s.shares.join(', ') : '—') }),
      el('div', { class: 'when', text: timeAgo(s.connected) })
    )));
  }
  return panel('Connections', body, {
    flush: true, className: 'connections-panel',
    action: el('a', { class: 'panel-link', href: '#/activity' }, 'Activity', icon('arrow-right'))
  });
}

async function viewOverview(load) {
  loading('Overview');
  try {
    const ov = await api('/api/overview');
    if (load !== state.load) return;
    state.overview = ov;
    setStatus(ov);
    done();
    const counts = plural(ov.counts.shares, 'share') + ' · ' + plural(ov.counts.users, 'user') + ' · ' + plural(ov.counts.sessions, 'connection');
    const head = page('Overview', counts,
      btn('New share', { primary: true, onClick: () => openShareForm(null) }),
      btn('Test config', { onClick: testConfig })
    );
    const notices = (ov.notices || []).map((n) => notice(n, false));
    const kids = [head, ...notices];
    if (state.update && state.update.available) kids.push(updateNotice(state.update));
    kids.push(el('div', { class: 'overview-grid' },
      serverPanel(ov), servicePanel(ov), sharesPanel(ov), connectionsPanel(ov)
    ));
    view.replaceChildren(...kids);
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
  if (s.read_only) tags.push(tag('read only'));
  if (s.guest_ok) tags.push(tag('guest'));
  if (s.write_list) tags.push(tag('write: ' + s.write_list));
  if (!tags.length) tags.push(el('span', { class: 'muted small', text: 'writable' }));
  return el('div', { class: 'tag-list' }, tags);
}

function shareRow(s) {
  return el('tr', {},
    td(el('div', {},
      el('div', { class: 'cell-name' }, icon('folder'), el('span', { text: s.name })),
      s.comment ? el('span', { class: 'cell-sub', text: s.comment }) : null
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
    view.replaceChildren(head, body);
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
        td((s.shares && s.shares.length ? s.shares.join(', ') : '—'), 'hide-sm'),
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
        el('div', {}, el('dt', { text: 'OS' }), el('dd', { text: ov.host.os || 'Linux' })),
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

function field(label, input, hint) {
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

function textInput(name, value, attrs) {
  const a = Object.assign({ type: 'text', name, value: value || '' }, attrs || {});
  return el('input', a);
}

function openShareForm(share) {
  const editing = !!share;
  const name = textInput('name', share ? share.name : '', {
    required: true, maxlength: '32',
    disabled: editing || false, autocomplete: 'off'
  });
  const path = textInput('path', share ? share.path : '', { required: true, placeholder: '/srv/share' });
  const comment = textInput('comment', share ? share.comment : '');
  const valid = textInput('valid_users', share ? share.valid_users : '', { placeholder: 'deuce, @staff' });
  const write = textInput('write_list', share ? share.write_list : '', { placeholder: 'deuce, @staff' });
  const cmask = textInput('create_mask', share ? share.create_mask : '', { placeholder: '0664' });
  const dmask = textInput('directory_mask', share ? share.directory_mask : '', { placeholder: '0775' });
  const fgroup = textInput('force_group', share ? share.force_group : '', { placeholder: 'staff' });
  const owner = textInput('owner', share && share.folder ? share.folder.owner : '', { placeholder: 'deuce' });
  const group = textInput('group', share && share.folder ? share.folder.group : '', { placeholder: 'deuce' });
  const dirMode = textInput('dir_mode', share && share.folder ? share.folder.mode : '0755', { placeholder: '0755' });

  const body = el('div', {},
    el('div', { class: 'form-grid' },
      field('Name', name, 'Used in the network path'),
      field('Path', path, 'Absolute path on this server'),
      el('div', { class: 'span-2' }, field('Comment', comment)),
      field('Allowed users', valid, 'Empty means everyone'),
      field('Write list', write, 'Empty means standard permissions'),
      field('Create mask', cmask, 'e.g. 0664'),
      field('Directory mask', dmask, 'e.g. 0775'),
      field('Force group', fgroup, 'Optional'),
      field('Folder owner', owner, 'Defaults to the only allowed user'),
      field('Folder group', group, 'Optional'),
      field('Folder mode', dirMode, 'e.g. 0755'),
      el('div', { class: 'span-2' },
        el('div', { class: 'tag-list' },
          checkbox('browseable', 'Browseable', share ? share.browseable : true),
          checkbox('read_only', 'Read only', share ? share.read_only : false),
          checkbox('guest_ok', 'Guest access', share ? share.guest_ok : false),
          editing ? null : checkbox('create_dir', 'Create folder if missing', false),
          checkbox('apply_permissions', 'Apply owner and mode', false)
        )
      ),
      editing ? el('p', { class: 'panel-note span-2', text: 'Folder: ' + folderText(share.folder) }) : null
    ),
    el('p', { class: 'form-error', role: 'alert', hidden: true })
  );

  openDialog({
    title: editing ? 'Edit share' : 'New share',
    subtitle: editing ? share.path : 'A folder on this server',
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
  return (n / (1024 * 1024)).toFixed(1) + ' MiB';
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
$('#refresh').addEventListener('click', () => renderRoute());
$('#menu').addEventListener('click', () => {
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
document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closeNav(); });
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
  if (s.demo) $('#demo-badge').hidden = false;
  if (s.authenticated) {
    showApp();
    await boot();
    loadUpdate();
  } else {
    showLogin();
  }
})();
