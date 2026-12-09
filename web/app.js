'use strict';
/* Lumen interface - plain JavaScript, no frameworks, no dependencies. */

const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const fileURL = p => (p ? '/api/file?path=' + encodeURIComponent(p).replace(/[!'()*]/g, c => '%' + c.charCodeAt(0).toString(16)) : '');
const baseName = p => String(p).split(/[\\/]/).pop();

const I = {
  stats: '<svg viewBox="0 0 24 24"><path d="M5 20V11M10 20V5M15 20v-7M20 20V9"/></svg>',
  store: '<svg viewBox="0 0 24 24"><path d="M4 9h16l-1.2 10.2a1 1 0 0 1-1 .8H6.2a1 1 0 0 1-1-.8z"/><path d="M8.5 9V7a3.5 3.5 0 0 1 7 0v2"/></svg>',
  update: '<svg viewBox="0 0 24 24"><path d="M12 4v11M7.5 10.5 12 15l4.5-4.5"/><path d="M5 19h14"/></svg>',
  search: '<svg viewBox="0 0 24 24"><circle cx="10.5" cy="10.5" r="6.5"/><path d="M15.5 15.5 20 20"/></svg>',
  gamepad: '<svg viewBox="0 0 24 24"><path d="M7.5 8h9a4.5 4.5 0 0 1 4.4 3.6l.9 4.6a2.4 2.4 0 0 1-4.1 2.1L15.5 16h-7l-2.2 2.3a2.4 2.4 0 0 1-4.1-2.1l.9-4.6A4.5 4.5 0 0 1 7.5 8z"/><path d="M8 10.5v3M6.5 12h3"/><circle cx="16" cy="11" r=".6" fill="currentColor"/><circle cx="17.5" cy="13" r=".6" fill="currentColor"/></svg>',
  laptop: '<svg viewBox="0 0 24 24"><rect x="5" y="5" width="14" height="10" rx="1.5"/><path d="M3 19h18"/></svg>',
  dice: '<svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="3.5"/><circle cx="9" cy="9" r="1.2" fill="currentColor"/><circle cx="15" cy="15" r="1.2" fill="currentColor"/><circle cx="15" cy="9" r="1.2" fill="currentColor"/><circle cx="9" cy="15" r="1.2" fill="currentColor"/></svg>',
  film: '<svg viewBox="0 0 24 24"><rect x="4" y="5" width="16" height="14" rx="2"/><path d="M8 5v14M16 5v14M4 9.5h4M4 14.5h4M16 9.5h4M16 14.5h4"/></svg>',
  cam: '<svg viewBox="0 0 24 24"><path d="M4 8h3l2-3h6l2 3h3v11H4z"/><circle cx="12" cy="13" r="3.5"/></svg>',
  rec: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5"/><circle cx="12" cy="12" r="3.6" fill="currentColor"/></svg>',
  set: '<svg viewBox="0 0 24 24"><path d="M4 7h8M18 7h2M4 12h2M12 12h8M4 17h10"/><circle cx="15" cy="7" r="2.4"/><circle cx="9" cy="12" r="2.4"/><circle cx="17" cy="17" r="2.4"/></svg>',
  power: '<svg viewBox="0 0 24 24"><path d="M12 3v9M6.3 6.8a8 8 0 1 0 11.4 0"/></svg>',
  play: '<svg viewBox="0 0 24 24"><path d="M8 5.5v13l10.5-6.5z" fill="currentColor"/></svg>',
  pause: '<svg viewBox="0 0 24 24"><path d="M8 5v14M16 5v14" stroke-width="3"/></svg>',
  prev: '<svg viewBox="0 0 24 24"><path d="M18 6v12l-9-6z" fill="currentColor"/><path d="M6 6v12"/></svg>',
  next: '<svg viewBox="0 0 24 24"><path d="M6 6v12l9-6z" fill="currentColor"/><path d="M18 6v12"/></svg>',
  shuffle: '<svg viewBox="0 0 24 24"><path d="M3 7h4l10 10h4M3 17h4l3-3M14 10l3-3h4M18 4l3 3-3 3M18 14l3 3-3 3"/></svg>',
  repeat: '<svg viewBox="0 0 24 24"><path d="M4 11V9a2 2 0 0 1 2-2h13M16 4l3 3-3 3M20 13v2a2 2 0 0 1-2 2H5M8 20l-3-3 3-3"/></svg>',
  folder: '<svg viewBox="0 0 24 24"><path d="M3 6h6l2 2.5h10V19H3z"/></svg>',
  file: '<svg viewBox="0 0 24 24"><path d="M6 3h8l4 4v14H6zM14 3v4h4"/></svg>',
  up: '<svg viewBox="0 0 24 24"><path d="M12 19V5M6 11l6-6 6 6"/></svg>',
  info: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5v.01"/></svg>',
  moon: '<svg viewBox="0 0 24 24"><path d="M20 14.5A8 8 0 1 1 9.5 4a6.5 6.5 0 0 0 10.5 10.5z"/></svg>',
  restart: '<svg viewBox="0 0 24 24"><path d="M4.5 12a7.5 7.5 0 1 0 2.2-5.3M4.5 4v3.5H8"/></svg>',
  exit: '<svg viewBox="0 0 24 24"><path d="M14 4h5v16h-5M10 8l-4 4 4 4M6 12h10"/></svg>',
  clock: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5"/><path d="M12 7.5V12l3 2"/></svg>',
  heart: '<svg viewBox="0 0 24 24"><path d="M12 20s-7.5-4.6-7.5-10A4.3 4.3 0 0 1 12 7.2 4.3 4.3 0 0 1 19.5 10c0 5.4-7.5 10-7.5 10z"/></svg>',
  heartFill: '<svg viewBox="0 0 24 24" class="filled"><path d="M12 20s-7.5-4.6-7.5-10A4.3 4.3 0 0 1 12 7.2 4.3 4.3 0 0 1 19.5 10c0 5.4-7.5 10-7.5 10z"/></svg>',
  sliders: '<svg viewBox="0 0 24 24"><path d="M5 7h9M18 7h1M5 17h3M12 17h7M5 12h5M14 12h5"/><circle cx="16" cy="7" r="2"/><circle cx="10" cy="17" r="2"/><circle cx="12" cy="12" r="2"/></svg>',
  gallery: '<svg viewBox="0 0 24 24"><rect x="3.5" y="5" width="13" height="11" rx="2"/><path d="M7.5 19.5h11a2 2 0 0 0 2-2v-8"/><path d="M6 13l3-3 3 3 2-2 2.5 2.5"/></svg>',
  sort: '<svg viewBox="0 0 24 24"><path d="M7 5v14M4 16l3 3 3-3M14 7h6M14 12h4M14 17h2"/></svg>',
  adown: '<svg viewBox="0 0 24 24"><path d="M12 5v14M6 13l6 6 6-6"/></svg>',
  check: '<svg viewBox="0 0 24 24"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>',
  grid: '<svg viewBox="0 0 24 24"><rect x="4" y="4" width="6.5" height="6.5" rx="1.2"/><rect x="13.5" y="4" width="6.5" height="6.5" rx="1.2"/><rect x="4" y="13.5" width="6.5" height="6.5" rx="1.2"/><rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1.2"/></svg>',
  chat: '<svg viewBox="0 0 24 24"><path d="M5 19.5l1.2-3.6A7.5 7.5 0 1 1 9 18.6z"/><path d="M9.5 10.5h5M9.5 13.5h3"/></svg>',
  gauge: '<svg viewBox="0 0 24 24"><path d="M4.5 17a8 8 0 1 1 15 0"/><path d="M12 13l3.5-3.5"/><circle cx="12" cy="13" r="1.2" fill="currentColor"/></svg>',
  down: '<svg viewBox="0 0 24 24"><path d="M6 9.5l6 6 6-6"/></svg>',
  globe: '<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17M12 3.5c2.5 2.6 3.6 5.4 3.6 8.5s-1.1 5.9-3.6 8.5c-2.5-2.6-3.6-5.4-3.6-8.5s1.1-5.9 3.6-8.5z"/></svg>',
  dl: '<svg viewBox="0 0 24 24"><path d="M12 4v11M7 10.5l5 5 5-5M5 20h14"/></svg>',
  skip: '<svg viewBox="0 0 24 24"><path d="M6 6l8.5 6L6 18zM17.5 6v12"/></svg>',
  x: '<svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg>',
  plus: '<svg viewBox="0 0 24 24"><path d="M12 5v14M5 12h14"/></svg>',
  dots: '<svg viewBox="0 0 24 24"><circle cx="5" cy="12" r="1.4" fill="currentColor"/><circle cx="12" cy="12" r="1.4" fill="currentColor"/><circle cx="19" cy="12" r="1.4" fill="currentColor"/></svg>',
  image: '<svg viewBox="0 0 24 24"><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 16l5-5 4 4 3-3 6 6"/><circle cx="15.5" cy="9.5" r="1.3"/></svg>',
  pen: '<svg viewBox="0 0 24 24"><path d="M4 20l1-4L16 5l3 3L8 19z"/></svg>',
  trash: '<svg viewBox="0 0 24 24"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/></svg>',
  term: '<svg viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 9l3 3-3 3M13 15h4"/></svg>',
  note: '<svg viewBox="0 0 24 24"><path d="M9 18V5l11-2v13"/><circle cx="6.5" cy="18" r="2.5"/><circle cx="17.5" cy="16" r="2.5"/></svg>',
  full: '<svg viewBox="0 0 24 24"><path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5"/></svg>',
  x: '<svg viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18"/></svg>',
};

let cfg = { games: [], settings: {} };
let info = {};
let screen = 'games';
let sel = 0, selId = null;
let introActive = true;
const introStart = performance.now();
let gameActive = false;   // a launched game is (probably) still in front
let playerOpen = false;
const overlays = [];

// ------------------------------------------------------------------ server
async function api(path, body) {
  const opt = body === undefined ? undefined : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const r = await fetch(path, opt);
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || 'Something went wrong');
  return j;
}
function applyState(st) { if (st.config) { cfg = st.config; info = st.info; } }
async function refresh() { applyState(await api('/api/state')); renderRow(); }
let saveTimer;
function saveSettings() {
  clearTimeout(saveTimer);
  saveTimer = setTimeout(() => api('/api/settings', { settings: cfg.settings }).catch(e => toast(e.message, true)), 250);
}

// ------------------------------------------------------------------- toast
function toast(msg, err, ms = 3200) {
  const t = document.createElement('div');
  t.className = 'toast' + (err ? ' err' : '');
  t.textContent = msg;
  $('#toasts').append(t);
  setTimeout(() => { t.classList.add('out'); setTimeout(() => t.remove(), 320); }, err ? 6500 : ms);
}

// --------------------------------------------------------------- UI sounds
let actx;
function sfx(kind) {
  if (!cfg.settings.uiSounds || gameActive) return;
  try {
    actx = actx || new AudioContext();
    const [f1, f2, vol, dur] = { move: [620, 760, .035, .05], game: [392, 588, .11, .17], select: [520, 1040, .06, .12], back: [520, 330, .05, .1], notify: [784, 1175, .07, .32] }[kind];
    const o = actx.createOscillator(), g = actx.createGain(), t = actx.currentTime;
    o.type = kind === 'game' ? 'triangle' : 'sine';
    o.frequency.setValueAtTime(f1, t);
    o.frequency.exponentialRampToValueAtTime(f2, t + dur);
    g.gain.setValueAtTime(vol, t);
    g.gain.exponentialRampToValueAtTime(.0001, t + dur);
    o.connect(g).connect(actx.destination);
    o.start(t); o.stop(t + dur + .02);
  } catch { /* audio not available */ }
}

// Notification chime: two soft bell notes, like a console's message sound.
// Plays even when interface sounds are off, but never during a game.
function chime() {
  if (gameActive) return;
  try {
    actx = actx || new AudioContext();
    if (actx.state === 'suspended') actx.resume();
    const t0 = actx.currentTime + .02, out = actx.createGain();
    out.gain.value = .32;
    out.connect(actx.destination);
    [[987.8, 0], [1318.5, .13]].forEach(([f, at]) => {
      [[1, .7], [2, .18], [3, .06]].forEach(([h, v]) => {
        const o = actx.createOscillator(), g = actx.createGain(), t = t0 + at;
        o.type = 'sine'; o.frequency.value = f * h;
        g.gain.setValueAtTime(0, t);
        g.gain.linearRampToValueAtTime(v, t + .012);
        g.gain.exponentialRampToValueAtTime(.0001, t + (h === 1 ? .9 : .35));
        o.connect(g).connect(out);
        o.start(t); o.stop(t + 1);
      });
    });
  } catch { /* audio not available */ }
}

// ---------------------------------------------------------------- helpers
function hue(s) { let h = 0; for (const c of s) h = (h * 31 + c.charCodeAt(0)) % 360; return h; }
function initials(n) { return n.split(/\s+/).filter(Boolean).slice(0, 2).map(w => w[0].toUpperCase()).join(''); }
function coverStyle(g) {
  if (g.cover) return `background-image:url('${fileURL(g.cover)}')`;
  const h = hue(g.name);
  return `background-image:linear-gradient(135deg,hsl(${h} 55% 40%),hsl(${(h + 45) % 360} 60% 20%))`;
}
function fmtPlay(s) {
  if (!s) return 'None yet';
  const m = Math.round(s / 60);
  if (m < 1) return 'Under a minute';
  if (m < 60) return m + ' min';
  return Math.floor(m / 60) + ' h ' + (m % 60 ? (m % 60) + ' min' : '');
}
function fmtWhen(ts) {
  if (!ts) return 'Never';
  const d = new Date(ts * 1000), now = new Date();
  const days = Math.round((new Date(now.getFullYear(), now.getMonth(), now.getDate()) - new Date(d.getFullYear(), d.getMonth(), d.getDate())) / 864e5);
  if (days <= 0) return 'Today';
  if (days === 1) return 'Yesterday';
  if (days < 7) return days + ' days ago';
  return d.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
}
function fmtTime(s) {
  if (!isFinite(s)) return '0:00';
  s = Math.floor(s);
  const h = Math.floor(s / 3600), m = Math.floor((s % 3600) / 60), x = String(s % 60).padStart(2, '0');
  return h ? `${h}:${String(m).padStart(2, '0')}:${x}` : `${m}:${x}`;
}
const byRecent = (a, b) => (b.lastPlayed || 0) - (a.lastPlayed || 0) || (b.added || 0) - (a.added || 0) || a.name.localeCompare(b.name);
// The home row's order, from Settings › General › Games row.
function view() {
  const o = cfg.settings.rowOrder;
  const list = [...cfg.games];
  if (o === 'name') return list.sort((a, b) => a.name.localeCompare(b.name));
  if (o === 'favorites') return list.sort((a, b) => (b.favorite ? 1 : 0) - (a.favorite ? 1 : 0) || byRecent(a, b));
  return list.sort(byRecent);
}
function animate(el, frames, ms = 350) {
  if (!cfg.settings.reduceMotion) el.animate(frames, { duration: ms, easing: 'cubic-bezier(.2,.8,.2,1)' });
}

// -------------------------------------------------------------- background
let bgTimer, bgCur = '', bgFlip = false;
function setBg(path, blur) {
  clearTimeout(bgTimer);
  bgTimer = setTimeout(() => {
    const key = path + '|' + blur;
    if (key === bgCur) return;
    bgCur = key;
    const [a, b] = bgFlip ? [$('#bgA'), $('#bgB')] : [$('#bgB'), $('#bgA')];
    bgFlip = !bgFlip;
    if (!path) { a.classList.remove('on'); b.classList.remove('on'); return; }
    const img = new Image();
    img.onload = () => {
      if (bgCur !== key) return;
      a.style.backgroundImage = `url('${img.src}')`;
      a.classList.toggle('blur', !!blur);
      a.classList.add('on');
      b.classList.remove('on');
      if (!cfg.settings.reduceMotion) a.animate([{ transform: 'scale(1.035)' }, { transform: 'scale(1)' }], { duration: 1600, easing: 'cubic-bezier(.2,.8,.2,1)', composite: 'add' });
      setAccent(img);
    };
    img.onerror = () => { a.classList.remove('on'); b.classList.remove('on'); };
    img.src = fileURL(path);
  }, 220);
}
// The focus glow takes on the main colour of the current artwork.
function setAccent(img) {
  try {
    const c = document.createElement('canvas');
    c.width = 32; c.height = 18;
    const x = c.getContext('2d', { willReadFrequently: true });
    x.drawImage(img, 0, 0, 32, 18);
    const d = x.getImageData(0, 0, 32, 18).data;
    let r = 0, g = 0, b = 0, w = 0;
    for (let i = 0; i < d.length; i += 4) {
      const mx = Math.max(d[i], d[i + 1], d[i + 2]), mn = Math.min(d[i], d[i + 1], d[i + 2]);
      const wt = (mx - mn) * (mx / 255) + 1; // favour colourful, bright pixels
      r += d[i] * wt; g += d[i + 1] * wt; b += d[i + 2] * wt; w += wt;
    }
    [r, g, b] = [r / w, g / w, b / w];
    // keep it vivid and light enough to glow
    const mx = Math.max(r, g, b, 1), k = Math.min(3, 235 / mx);
    [r, g, b] = [r * k, g * k, b * k].map(v => Math.round(v * .8 + 255 * .2 * (v / 255)));
    if (!cfg.settings.adaptiveColor) [r, g, b] = [196, 208, 228];
    const st = document.documentElement.style;
    st.setProperty('--ar', r); st.setProperty('--ag', g); st.setProperty('--ab', b);
  } catch { /* picture not readable: keep the current colour */ }
}
function updateBg() {
  const g = screen === 'games' ? currentGame() : null;
  if (g && g.background) setBg(g.background, false);
  else if (cfg.settings.background) setBg(cfg.settings.background, false);
  else if (g && g.cover) setBg(g.cover, true);
  else setBg('', false);
}

// ---------------------------------------------------------------- game row
// The home row shows the most recent games, then the Library and Add tiles.
const ROW_MAX = 14;
let pinId = null; // a game picked in the library is brought to the front of the row
function rowItems() {
  const v = view();
  let games = v.slice(0, ROW_MAX);
  const pin = pinId && v.find(g => g.id === pinId);
  if (pin && !games.includes(pin)) games = [pin, ...games.slice(0, ROW_MAX - 1)];
  const items = games.map(g => ({ g }));
  if (cfg.games.length) items.push({ lib: true });
  items.push({ add: true });
  return items;
}
const itemId = it => (it.g ? it.g.id : it.lib ? 'lib' : '+');
function renderRow() {
  const items = rowItems();
  const hadFocus = $('#track').contains(document.activeElement);
  $('#track').innerHTML = items.map((it, i) => it.g
    ? `<button class="tile f" data-i="${i}" data-id="${it.g.id}" style="${coverStyle(it.g)}">${it.g.cover ? '' : `<span class="ini">${esc(initials(it.g.name))}</span>`}</button>`
    : `<button class="tile ${it.lib ? 'lib' : 'add'} f" data-i="${i}" data-id="${itemId(it)}">${it.lib ? I.grid : I.plus}</button>`).join('');
  let i = items.findIndex(it => itemId(it) === selId);
  if (i < 0) i = Math.min(sel, items.length - 1);
  if (selId === null) i = 0;
  select(i);
  if (hadFocus && !overlays.length) focusEl($('#track .tile.sel'));
}
function select(i) {
  const items = rowItems();
  i = Math.max(0, Math.min(i, items.length - 1));
  const it = items[i], g = it.g;
  const changed = i !== sel || itemId(it) !== selId;
  sel = i;
  selId = itemId(it);
  $$('#track .tile').forEach((t, n) => t.classList.toggle('sel', n === sel));
  const vh = innerHeight / 100;
  $('#track').style.transform = `translate3d(${-sel * 12.3 * vh}px,0,0)`;
  $('#tileName').textContent = g ? g.name : it.lib ? 'Game Library' : 'Add games';
  $('#actGame').hidden = !g;
  $('#actLib').hidden = !it.lib;
  $('#actAdd').hidden = !it.add;
  const logo = $('#heroLogo'), title = $('#heroTitle'), desc = $('#heroDesc');
  if (g && g.logo) {
    if (logo.dataset.path !== g.logo) { logo.dataset.path = g.logo; logo.src = fileURL(g.logo); }
    logo.hidden = false; title.hidden = true;
  } else { logo.hidden = true; logo.dataset.path = ''; logo.removeAttribute('src'); title.hidden = false; }
  desc.textContent = (g && g.description) || '';
  desc.classList.toggle('dimmed', false);
  if (g && !g.description && g.infoFetched && cfg.settings.onlineInfo) {
    desc.textContent = 'No details were found online. Press O (or Y) and choose Find game details to search by another name.';
    desc.classList.add('dimmed');
  }
  desc.hidden = !desc.textContent;
  $('#more').hidden = true;
  if (g) {
    title.textContent = g.name;
    $('#heroMeta').innerHTML = gameFacts(g).map(esc).join('<i class="sep"></i>');
    $('#heroPills').innerHTML = heroPills(g);
    $('#cards').innerHTML = homeCards(g);
    fillHomeCards(g);
  } else if (it.lib) {
    title.textContent = 'Game Library';
    const fav = cfg.games.filter(x => x.favorite).length;
    $('#heroMeta').innerHTML = [`${cfg.games.length} game${cfg.games.length === 1 ? '' : 's'}`, fav ? `${fav} favourite${fav === 1 ? '' : 's'}` : 'Sort and filter by genre'].map(esc).join('<i class="sep"></i>');
    $('#heroPills').innerHTML = '';
    $('#cards').innerHTML = '';
  } else {
    title.textContent = cfg.games.length ? 'Add more games' : 'Welcome to Lumen';
    $('#heroMeta').textContent = 'Pick the folder where your games are installed and Lumen finds them for you.';
    $('#heroPills').innerHTML = '';
    $('#cards').innerHTML = '';
  }
  if (changed) {
    animate($('#hero'), [{ opacity: 0, transform: 'translateY(1.4vh)' }, { opacity: 1, transform: 'none' }], 420);
    animate($('#tileName'), [{ opacity: 0 }, { opacity: 1 }], 300);
  }
  updateBg();
  scheduleInfo(g);
}

// Look up a game's description and missing artwork online, once, a moment
// after it is selected. The result is saved, so this never repeats.
const infoTried = new Set();
let infoTimer;
function scheduleInfo(g) {
  clearTimeout(infoTimer);
  if (!g || !cfg.settings.onlineInfo || g.infoFetched || infoTried.has(g.id)) return;
  infoTimer = setTimeout(async () => {
    if (gameActive) return;
    infoTried.add(g.id);
    try { applyState(await api('/api/games/info', { id: g.id })); bgCur = ''; renderRow(); } catch { /* offline: try again next session */ }
  }, 900);
}

// The full library: every game, alphabetical, with a search box.
// Game Library: every game, filtered (All, Favourites or a genre) and sorted.
const SORTS = [
  ['recent', 'Recently played', byRecent],
  ['name', 'Name (A–Z)', (a, b) => a.name.localeCompare(b.name)],
  ['time', 'Most played', (a, b) => (b.playSeconds || 0) - (a.playSeconds || 0) || a.name.localeCompare(b.name)],
  ['added', 'Recently added', (a, b) => (b.added || 0) - (a.added || 0) || a.name.localeCompare(b.name)],
  ['perf', 'Best performance', (a, b) => ((lastSession(b) || {}).score ?? -1) - ((lastSession(a) || {}).score ?? -1) || a.name.localeCompare(b.name)],
];
const libState = { filter: 'all', sort: 'recent', q: '' };
let libRefresh = null; // re-draws the open library after a change
const genresOf = g => (g.genres || '').split(',').map(x => x.trim()).filter(Boolean);
function openLibrary() {
  // the genres you actually have, most common first
  const count = {};
  cfg.games.forEach(g => genresOf(g).forEach(x => { count[x] = (count[x] || 0) + 1; }));
  const genres = Object.keys(count).sort((a, b) => count[b] - count[a] || a.localeCompare(b)).slice(0, 8);
  if (libState.filter.startsWith('g:') && !genres.includes(libState.filter.slice(2))) libState.filter = 'all';
  const nFav = cfg.games.filter(g => g.favorite).length;
  const chips = [['all', 'All'], ['fav', 'Favourites'], ...genres.map(x => ['g:' + x, x])];
  const o = openOverlay(`<div class="library panel"><div class="lhead"><h2>Game Library</h2><span class="count"></span>
      <input type="text" class="f" placeholder="Search" spellcheck="false" value="${esc(libState.q)}"><button class="btn small f lstats" title="Your stats">${I.stats}<span>Stats</span></button><button class="btn small f ladd" title="Add games">${I.plus}<span>Add games</span></button><button class="btn small f lpick" title="Pick a game for me">${I.dice}<span>Pick for me</span></button><button class="btn small f lsort">${I.sort}<span></span></button></div>
    <div class="lchips">${chips.map(([k, l]) => `<button class="f chip ${k === 'fav' ? 'favchip' : ''}" data-filter="${esc(k)}">${k === 'fav' ? I.heart : ''}${esc(l)}${k === 'fav' ? ` <em>${nFav}</em>` : k.startsWith('g:') ? ` <em>${count[k.slice(2)]}</em>` : ''}</button>`).join('')}</div>
    <div class="lgrid scroll"></div></div>`, { cls: 'center' });
  const grid = $('.lgrid', o.el);
  const render = () => {
    const f = libState.filter, q = libState.q.toLowerCase();
    let list = cfg.games.filter(g => (f === 'all' || (f === 'fav' ? g.favorite : genresOf(g).includes(f.slice(2)))) && g.name.toLowerCase().includes(q));
    list.sort((SORTS.find(x => x[0] === libState.sort) || SORTS[0])[2]);
    $('.count', o.el).textContent = list.length + (list.length === 1 ? ' game' : ' games');
    $('.lsort span', o.el).textContent = (SORTS.find(x => x[0] === libState.sort) || SORTS[0])[1];
    $$('.lchips .chip', o.el).forEach(c => c.classList.toggle('on', c.dataset.filter === f));
    grid.innerHTML = list.map(g => `<button class="lcard f" data-id="${g.id}"><span class="art" style="${coverStyle(g)}">${g.cover ? '' : `<span class="ini">${esc(initials(g.name))}</span>`}${g.favorite ? `<i class="favmark">${I.heartFill}</i>` : ''}</span><b>${esc(g.name)}</b><small>${esc(libSub(g))}</small></button>`).join('')
      || `<p class="lempty">${f === 'fav' ? 'No favourites yet. Press O on a game and choose Add to favourites.' : 'No games match.'}</p>`;
  };
  const libSub = g => {
    if (libState.sort === 'time') return g.playSeconds ? fmtPlay(g.playSeconds) : 'Not played yet';
    if (libState.sort === 'perf') { const ls = lastSession(g); return ls ? ls.score + ' · ' + grade(ls.score) : 'No score yet'; }
    if (libState.sort === 'added') return g.added ? 'Added ' + fmtWhen(g.added).toLowerCase() : '';
    return g.lastPlayed ? fmtWhen(g.lastPlayed) : 'Not played yet';
  };
  $('input', o.el).addEventListener('input', e => { libState.q = e.target.value; render(); });
  $('.lstats', o.el).onclick = () => { o.close(); openStats(); };
  $('.ladd', o.el).onclick = () => menu('Add games', 'Bring more games into your library', [
    { icon: I.store, label: 'Find games from Steam, Epic and GOG', action: () => { o.close(); openStoreImport(); } },
    { icon: I.folder, label: 'Scan a folder', action: () => { o.close(); scanFolder(); } },
    { icon: I.plus, label: 'Add one game', action: () => { o.close(); addOne(); } },
  ]);
  $('.lpick', o.el).onclick = () => {
    const cards = $$('.lcard', grid);
    if (!cards.length) return toast('No games to pick from');
    // Favour games you have not opened for a while.
    const w = cards.map(c => { const g = cfg.games.find(x => x.id === c.dataset.id); const days = g && g.lastPlayed ? (Date.now() / 1000 - g.lastPlayed) / 86400 : 60; return 1 + Math.min(days, 60); });
    let r = Math.random() * w.reduce((a, b) => a + b, 0), i = 0;
    while (i < cards.length - 1 && (r -= w[i]) > 0) i++;
    const c = cards[i];
    cards.forEach(x => x.classList.remove('picked'));
    c.classList.add('picked'); c.scrollIntoView({ block: 'center', behavior: cfg.settings.reduceMotion ? 'auto' : 'smooth' });
    focusEl(c); sfx('select');
  };
  $('.lchips', o.el).addEventListener('click', e => { const c = e.target.closest('[data-filter]'); if (c) { libState.filter = c.dataset.filter; render(); } });
  $('.lsort', o.el).onclick = () => {
    const m = menu('Sort by', '', SORTS.map(([k, l]) => ({ icon: k === libState.sort ? I.check : '', label: l, action: () => { libState.sort = k; render(); focusEl($('.lsort', o.el)); } })));
    focusEl($$('.item', m.el)[SORTS.findIndex(x => x[0] === libState.sort)] || $('.item', m.el));
  };
  grid.addEventListener('click', e => {
    const c = e.target.closest('.lcard');
    if (!c) return;
    pinId = selId = c.dataset.id;
    o.close();
    renderRow();
    focusEl($('#track .tile.sel'));
  });
  // O / Y on a card: that game's options (favourite it from here)
  o.el.addEventListener('keydown', e => {
    const c = document.activeElement.closest && document.activeElement.closest('.lcard');
    if (c && (e.key === 'o' || e.key === 'O')) { e.preventDefault(); e.stopPropagation(); gameMenu(cfg.games.find(g => g.id === c.dataset.id)); }
  }, true);
  libRefresh = () => { const f = document.activeElement && document.activeElement.dataset.id; render(); if (f) focusEl($(`.lcard[data-id="${f}"]`, grid)); };
  o.onClose = () => { libRefresh = null; };
  render();
  focusEl($('.lcard', grid) || $('.chip.on', o.el));
}

// ------------------------------------------------------------------- focus
function scopeRoot() { return overlays.length ? overlays[overlays.length - 1].el : $('#app'); }
function focusables() {
  const hub = document.body.classList.contains('hub');
  return $$('.f', scopeRoot()).filter(e => !e.disabled && e.offsetParent !== null && (hub || !e.closest('#hub')));
}
function focusEl(el) {
  if (!el) return;
  el.focus({ preventScroll: true });
  if (el.closest('.scroll')) el.scrollIntoView({ block: 'nearest' });
}
function defaultFocus() {
  const root = scopeRoot();
  focusEl($('[data-auto]', root) || (root.id === 'app' && screen === 'games' ? $('#track .tile.sel') : null) || focusables()[0]);
}
function move(dir) {
  const cur = document.activeElement;
  if (dir === 'up' && document.body.classList.contains('hub') && cur.closest('.hub-head')) { sfx('back'); return closeHub(); }
  const all = focusables();
  if (!all.includes(cur)) return defaultFocus();
  const isTile = cur.classList.contains('tile');
  if (isTile && (dir === 'left' || dir === 'right')) {
    const n = sel + (dir === 'right' ? 1 : -1);
    const t = $$('#track .tile')[n];
    if (t) focusEl(t);
    return;
  }
  const a = cur.getBoundingClientRect();
  const acx = (a.left + a.right) / 2, acy = (a.top + a.bottom) / 2;
  let best = null, bestScore = Infinity;
  for (const el of all) {
    if (el === cur || (el.classList.contains('tile') && !el.classList.contains('sel'))) continue;
    const b = el.getBoundingClientRect();
    const bcx = (b.left + b.right) / 2, bcy = (b.top + b.bottom) / 2;
    let prim, orth;
    const gapX = Math.max(0, b.left - a.right, a.left - b.right), gapY = Math.max(0, b.top - a.bottom, a.top - b.bottom);
    if (dir === 'right') { if (bcx <= acx + 1) continue; prim = Math.max(0, b.left - a.right); orth = gapY; }
    else if (dir === 'left') { if (bcx >= acx - 1) continue; prim = Math.max(0, a.left - b.right); orth = gapY; }
    else if (dir === 'down') { if (bcy <= acy + 1) continue; prim = Math.max(0, b.top - a.bottom); orth = gapX; }
    else { if (bcy >= acy - 1) continue; prim = Math.max(0, a.top - b.bottom); orth = gapX; }
    if ((dir === 'left' || dir === 'right') && orth > 0 && prim === 0) continue;
    if ((dir === 'up' || dir === 'down') && orth > 0 && prim === 0) continue;
    const score = prim + orth * 3 + Math.hypot(bcx - acx, bcy - acy) * .02 - (el.classList.contains('on') ? 40 : 0);
    if (score < bestScore) { bestScore = score; best = el; }
  }
  // Leaving a settings page to the left lands on the tab you were on.
  if (best && best.classList.contains('stab') && !cur.classList.contains('stab')) best = $('.stab.on', scopeRoot()) || best;
  // From a tab, Right goes to the top of its page rather than to whatever row is level with it.
  if (best && dir === 'right' && cur.classList.contains('stab')) best = $('.settings .body .f', scopeRoot()) || best;
  if (best) { sfx('move'); focusEl(best); return; }
  if (dir === 'down' && screen === 'games' && !overlays.length && !document.body.classList.contains('hub') && currentGame()) openHub();
}
function back() {
  if (overlays.length) { sfx('back'); return closeTop(); }
  if (document.body.classList.contains('hub')) { sfx('back'); return closeHub(); }
  const cur = document.activeElement;
  if (screen === 'media') return cur.closest('header') ? switchScreen('games') : focusEl($('.tab.on'));
  if (!cur.classList.contains('tile')) { sfx('back'); focusEl($('#track .tile.sel')); }
}

const dirs0 = { ArrowLeft: 1, ArrowRight: 1, ArrowUp: 1, ArrowDown: 1 };
function handleKey(key, ev, pad) {
  if (introActive) { ev && ev.preventDefault(); if (performance.now() - introStart > 900) endIntro(); return; }
  const top = overlays[overlays.length - 1];
  if (top && top.onKey && top.onKey(key, ev) === true) { ev && ev.preventDefault(); return; }
  const t = ev ? ev.target : document.activeElement;
  const typing = t && t.matches && t.matches('input[type=text], textarea');
  if (t && t.matches && t.matches('textarea') && dirs0[key]) return;
  const range = t && t.matches && t.matches('input[type=range]');
  const dirs = { ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'up', ArrowDown: 'down' };
  if (dirs[key]) {
    if ((typing || range) && (key === 'ArrowLeft' || key === 'ArrowRight')) {
      if (pad && range) { t.value = +t.value + (key === 'ArrowRight' ? 1 : -1) * (+t.step || 1) * 2; t.dispatchEvent(new Event('input', { bubbles: true })); }
      return;
    }
    ev && ev.preventDefault();
    return move(dirs[key]);
  }
  if (key === 'Escape' || (key === 'Backspace' && !typing)) { ev && ev.preventDefault(); return back(); }
  if (key === 'Enter' && pad) { if (document.activeElement && document.activeElement.click) document.activeElement.click(); return; }
  if (typing) return;
  if (key === 'o' || key === 'O' || key === 'ContextMenu') { ev && ev.preventDefault(); return optionsFor(document.activeElement); }
  if (key === 'Tab') { ev && ev.preventDefault(); return switchScreen(screen === 'games' ? 'media' : 'games'); }
  if (key === 'Home' || key === 'F2') { ev && ev.preventDefault(); return toggleCC(); }
  if (key === '/' || key === 'F3') { ev && ev.preventDefault(); return openSearch(); }
}
document.addEventListener('keydown', e => { setHints('kb'); if (!e.ctrlKey && !e.altKey && !e.metaKey) handleKey(e.key, e); });

// White controller button glyphs, PlayStation style. Positions match any
// controller: bottom = Cross (select), right = Circle (back), top = Triangle
// (options), left = Square, bumpers = L1 / R1.
const ring = '<circle cx="12" cy="12" r="10.4"/>';
const PAD = {
  cross: `<svg class="pg" viewBox="0 0 24 24" aria-label="Cross">${ring}<path d="M8.2 8.2l7.6 7.6M15.8 8.2l-7.6 7.6"/></svg>`,
  circle: `<svg class="pg" viewBox="0 0 24 24" aria-label="Circle">${ring}<circle cx="12" cy="12" r="4.4"/></svg>`,
  triangle: `<svg class="pg" viewBox="0 0 24 24" aria-label="Triangle">${ring}<path d="M12 7.3l4.6 8H7.4z"/></svg>`,
  square: `<svg class="pg" viewBox="0 0 24 24" aria-label="Square">${ring}<rect x="8" y="8" width="8" height="8" rx=".6"/></svg>`,
  l1: `<svg class="pg wide" viewBox="0 0 34 24" aria-label="L1"><rect x="1.2" y="3.2" width="31.6" height="17.6" rx="7"/><text x="17" y="16.2">L1</text></svg>`,
  r1: `<svg class="pg wide" viewBox="0 0 34 24" aria-label="R1"><rect x="1.2" y="3.2" width="31.6" height="17.6" rx="7"/><text x="17" y="16.2">R1</text></svg>`,
  dpad: `<svg class="pg" viewBox="0 0 24 24" aria-label="D-pad"><path d="M9.2 2.5h5.6v6.7h6.7v5.6h-6.7v6.7H9.2v-6.7H2.5V9.2h6.7z"/><path class="fill" d="M12 5l1.5 2h-3zM12 19l-1.5-2h3zM5 12l2-1.5v3zM19 12l-2 1.5v-3z"/></svg>`,
  stick: `<svg class="pg" viewBox="0 0 24 24" aria-label="Left stick">${ring}<circle cx="12" cy="12" r="5.6"/><text x="12" y="15" class="sm">L</text></svg>`,
  options: `<svg class="pg wide" viewBox="0 0 34 24" aria-label="Options"><rect x="1.2" y="3.2" width="31.6" height="17.6" rx="7"/><path d="M11 9h12M11 12h12M11 15h12"/></svg>`,
};
// Button hints in the corner follow whichever input was used last.
let hintMode = '';
function setHints(mode) {
  if (mode === hintMode) return;
  hintMode = mode;
  const h = (k, label) => `<span>${k}${label}</span>`;
  $('#hints').innerHTML = mode === 'pad'
    ? h(PAD.cross, 'Select') + h(PAD.circle, 'Back') + h(PAD.triangle, 'Options') + h(PAD.l1 + PAD.r1, 'Games / Media')
    : h('<kbd>Enter</kbd>', 'Select') + h('<kbd>Esc</kbd>', 'Back') + h('<kbd>O</kbd>', 'Options') + h('<kbd>Tab</kbd>', 'Games / Media');
  document.body.classList.toggle('padmode', mode === 'pad');
}
document.addEventListener('click', e => { if (e.target.closest('.f')) sfx('select'); }, true);
document.addEventListener('contextmenu', e => { e.preventDefault(); const f = e.target.closest('.f'); if (f) { f.focus(); optionsFor(f); } });

// ---------------------------------------------------------------- gamepad
// Two sources feed the same navigation: XInput controllers are read natively by
// the Lumen process and arrive as server events; everything else (DualSense,
// DualShock, Switch Pro, generic HID/DirectInput pads) comes from the browser.
let padState = {}, padLoop = false, nativePad = false;
const lastFire = {};
function pollPad() {
  const all = [...navigator.getGamepads()].filter(p => p && p.connected);
  if (!all.length) { padLoop = false; return; }
  requestAnimationFrame(pollPad);
  // Never react while a game owns the controller.
  if (!document.hasFocus()) { padState = {}; return; }
  const pads = all.filter(p => !(nativePad && /xinput/i.test(p.id)));
  const now = performance.now();
  const b = i => pads.some(p => p.buttons[i] && p.buttons[i].pressed);
  const ax = (i, d) => pads.some(p => p.axes[i] * d > .6);
  const want = {
    ArrowLeft: b(14) || ax(0, -1), ArrowRight: b(15) || ax(0, 1),
    ArrowUp: b(12) || ax(1, -1), ArrowDown: b(13) || ax(1, 1),
    Enter: b(0), Escape: b(1), o: b(3), Settings: b(9), Tab: b(4) || b(5), Home: b(16),
  };
  for (const k in want) {
    const st = padState[k] || (padState[k] = { down: false, next: 0 });
    if (!want[k]) { st.down = false; continue; }
    const arrow = k.startsWith('Arrow');
    if (!st.down) { st.down = true; st.next = now + 380; firePad(k, 'web'); }
    else if (arrow && now >= st.next) { st.next = now + 110; firePad(k, 'web'); }
  }
}
function firePad(k, src) {
  setHints('pad');
  const now = performance.now(), last = lastFire[k];
  if (last && last.src !== src && now - last.t < 200) return; // same press seen by both sources
  lastFire[k] = { t: now, src };
  wake();
  if (introActive) { if (now - introStart > 900) endIntro(); return; }
  if (k === 'Settings') { if (!overlays.length) openSettings(); return; }
  if (k === 'Home') { if (ccOverlay || !overlays.length) toggleCC(); return; }
  if (k === 'Enter') sfx('select');
  handleKey(k, null, true);
}
function watchPads() { if (!padLoop && [...navigator.getGamepads()].some(Boolean)) { padLoop = true; pollPad(); } }
addEventListener('gamepadconnected', watchPads);
setInterval(watchPads, 1000);

// ---------------------------------------------------------------- overlays
function openOverlay(html, opt = {}) {
  const el = document.createElement('div');
  el.className = 'overlay ' + (opt.cls || '');
  el.innerHTML = html;
  const o = { el, onKey: opt.onKey, onClose: opt.onClose, prev: document.activeElement, closed: false };
  o.close = () => {
    if (o.closed) return;
    o.closed = true;
    const i = overlays.indexOf(o);
    if (i >= 0) overlays.splice(i, 1);
    el.classList.add('closing');
    setTimeout(() => el.remove(), cfg.settings.reduceMotion ? 0 : 170);
    if (o.onClose) o.onClose();
    if (o.prev && document.contains(o.prev) && o.prev.offsetParent !== null) focusEl(o.prev); else defaultFocus();
  };
  el.addEventListener('mousedown', e => { if (e.target === el && !opt.sticky) o.close(); });
  $('#overlays').append(el);
  overlays.push(o);
  defaultFocus();
  return o;
}
function closeTop() { const o = overlays[overlays.length - 1]; if (o) o.close(); }

function menu(title, sub, items) {
  const list = items.filter(Boolean);
  const o = openOverlay(`<div class="sheet panel"><h2>${esc(title)}</h2><div class="sub">${esc(sub || '')}</div>` +
    list.map((it, i) => `<button class="item f ${it.danger ? 'danger' : ''}" data-n="${i}">${it.icon || ''}<span>${esc(it.label)}</span>${it.note ? `<small>${esc(it.note)}</small>` : ''}</button>`).join('') + '</div>');
  o.el.addEventListener('click', e => {
    const b = e.target.closest('.item');
    if (!b) return;
    o.close();
    list[+b.dataset.n].action();
  });
  return o;
}
function ask(title, text, value, placeholder) {
  return new Promise(res => {
    let done = false;
    const o = openOverlay(`<div class="dialog panel"><h2>${esc(title)}</h2><p>${esc(text || '')}</p>
      <input type="text" class="f" data-auto value="${esc(value || '')}" placeholder="${esc(placeholder || '')}" spellcheck="false">
      <div class="actions"><button class="btn small f" data-x>Cancel</button><button class="btn small f" data-ok>Save</button></div></div>`,
      { cls: 'center', onClose: () => { if (!done) res(null); }, onKey: (k, ev) => { if (k === 'Enter' && ev && ev.target.matches('input')) { ok(); return true; } } });
    const inp = $('input', o.el);
    inp.select();
    function ok() { done = true; res(inp.value); o.close(); }
    $('[data-ok]', o.el).onclick = ok;
    $('[data-x]', o.el).onclick = () => o.close();
  });
}
function confirmBox(title, text, okLabel) {
  return new Promise(res => {
    let done = false;
    const o = openOverlay(`<div class="dialog panel"><h2>${esc(title)}</h2><p>${esc(text)}</p>
      <div class="actions"><button class="btn small f" data-auto data-x>Cancel</button><button class="btn small danger f" data-ok>${esc(okLabel)}</button></div></div>`,
      { cls: 'center', onClose: () => { if (!done) res(false); } });
    $('[data-ok]', o.el).onclick = () => { done = true; res(true); o.close(); };
    $('[data-x]', o.el).onclick = () => o.close();
  });
}

// File and folder picker: works with keyboard, mouse and controller.
function pick(kind, title) {
  return new Promise(res => {
    let done = false, cur = '';
    const o = openOverlay(`<div class="dialog picker panel"><h2>${esc(title)}</h2><div class="path"></div><div class="list scroll"></div></div>`,
      { cls: 'center', onClose: () => { if (!done) res(null); } });
    const list = $('.list', o.el);
    async function go(path, from) {
      let d;
      try { d = await api('/api/fs?kind=' + kind + '&path=' + encodeURIComponent(path)); }
      catch (e) { toast(e.message, true); if (path) return go(''); return; }
      cur = d.path;
      try { localStorage.setItem('dir:' + kind, cur); } catch { }
      $('.path', o.el).innerHTML = '&lrm;' + esc(d.roots ? 'This PC' : d.path);
      let h = '';
      if (kind === 'dir' && !d.roots) h += `<button class="item f" data-choose="${esc(d.path)}">${I.check}<span>Use this folder</span><small>${esc(baseName(d.path) || d.path)}</small></button>`;
      if (!d.roots) h += `<button class="item f" data-dir="${esc(d.parent)}">${I.up}<span>Up one level</span></button>`;
      h += d.dirs.map(x => `<button class="item f" data-dir="${esc(x.path)}">${I.folder}<span>${esc(x.name)}</span></button>`).join('');
      h += d.files.map(x => `<button class="item f" data-choose="${esc(x.path)}">${I.file}<span>${esc(x.name)}</span></button>`).join('');
      if (!d.dirs.length && !d.files.length) h += `<p style="padding:2vh">Nothing to show in this folder.</p>`;
      list.innerHTML = h;
      list.scrollTop = 0;
      focusEl((from && $$('[data-dir]', list).slice(d.roots ? 0 : 1).find(b => b.dataset.dir === from)) || $('.f', list));
    }
    list.addEventListener('click', e => {
      const b = e.target.closest('.item');
      if (!b) return;
      if (b.dataset.choose !== undefined) { done = true; res(b.dataset.choose); o.close(); }
      else go(b.dataset.dir, cur);
    });
    let start = '';
    try { start = localStorage.getItem('dir:' + kind) || ''; } catch { }
    go(start);
  });
}

// ------------------------------------------------------------ game actions
function currentGame() { const it = rowItems()[sel]; return it && it.g; }
async function updateGame(g, patch) {
  try {
    const st = await api('/api/games/update', { game: { ...g, ...patch } });
    if (st) applyState(st);
    const cur = cfg.games.find(x => x.id === g.id);
    if (cur) Object.assign(cur, patch);
    bgCur = ''; renderRow();
  }
  catch (e) { toast(e.message, true); }
}
async function scanFolder() {
  const dir = await pick('dir', 'Choose the folder that holds your games');
  if (!dir) return;
  try {
    const st = await api('/api/games/scan', { dir });
    applyState(st);
    selId = null; renderRow(); defaultFocus();
    toast(st.added ? `Added ${st.added} game${st.added > 1 ? 's' : ''}` : st.found ? 'Those games are already in your library' : 'No games were found in that folder', !st.found);
  } catch (e) { toast(e.message, true); }
}
async function addOne() {
  const path = await pick('exe', 'Choose a game file (.exe or shortcut)');
  if (!path) return;
  try {
    const st = await api('/api/games/add', { path });
    applyState(st);
    const g = cfg.games.find(x => x.path === path);
    if (g) pinId = selId = g.id;
    renderRow(); defaultFocus();
    toast(st.added ? 'Game added' : 'That game is already in your library');
  } catch (e) { toast(e.message, true); }
}
function gameMenu(g) {
  const ls = lastSession(g);
  menu(g.name, gameFacts(g).join('  ·  ') || g.path, [
    { icon: I.play, label: 'Play Game', action: () => launch(g) },
    { icon: g.favorite ? I.heartFill : I.heart, label: g.favorite ? 'Remove from favourites' : 'Add to favourites', action: () => toggleFavorite(g) },
    { icon: I.gauge, label: 'Game details', note: ls ? ls.score + ' · ' + grade(ls.score) : '', action: () => openHub() },
    { icon: I.image, label: 'Artwork…', note: g.cover || g.background || g.logo ? 'Custom' : '', action: () => artworkMenu(g) },
    { icon: I.pen, label: 'Game information…', action: () => infoMenu(g) },
    { icon: I.term, label: 'Launch options', note: g.args || '', action: async () => { const a = await ask('Launch options', 'Extra command-line arguments passed to the game.', g.args, '-windowed -nointro'); if (a !== null) updateGame(g, { args: a }); } },
    { icon: I.folder, label: 'Show in folder', action: () => api('/api/reveal', { path: g.path }) },
    { icon: I.trash, label: 'Remove from library', danger: true, action: async () => {
      if (await confirmBox('Remove ' + g.name + '?', 'This only removes it from Lumen. The game stays installed.', 'Remove')) {
        applyState(await api('/api/games/remove', { id: g.id })); renderRow(); defaultFocus();
      } } },
  ]);
}
function artworkMenu(g) {
  menu('Artwork', g.name, [
    { icon: I.image, label: 'Choose background art…', note: 'up to 4K', action: () => chooseBackground(g) },
    { icon: I.image, label: 'Background from a file', note: g.background ? 'Custom' : '', action: async () => { const p = await pick('image', 'Choose background art'); if (p) updateGame(g, { background: p }); } },
    { icon: I.image, label: 'Cover image', note: g.cover ? 'Custom' : '', action: async () => { const p = await pick('image', 'Choose a cover image'); if (p) updateGame(g, { cover: p }); } },
    { icon: I.image, label: 'Logo (PNG)', note: g.logo ? 'Custom' : '', action: async () => { const p = await pick('image', 'Choose a logo image (a transparent PNG works best)'); if (p) updateGame(g, { logo: p }); } },
    (g.cover || g.background || g.logo) && { icon: I.x, label: 'Clear custom artwork', action: () => updateGame(g, { cover: '', background: '', logo: '' }) },
  ]);
}
function infoMenu(g) {
  menu('Game information', g.name, [
    { icon: I.grid, label: 'Find game details…', note: g.searchName ? 'as ' + g.searchName : '', action: () => findGameDetails(g) },
    { icon: I.grid, label: 'Refresh details online', action: async () => {
      toast('Looking up ' + g.name + '…');
      try { const st = await api('/api/games/info', { id: g.id, force: true }); applyState(st); bgCur = ''; renderRow(); toast(st.found ? 'Details updated' : 'No match was found online', !st.found); }
      catch (e) { toast(e.message, true); }
    } },
    { icon: I.pen, label: 'Edit description', action: async () => { const d = await ask('Description', 'Shown under the game title.', g.description); if (d !== null) updateGame(g, { description: d }); } },
    { icon: I.pen, label: 'Rename', action: async () => { const n = await ask('Rename game', '', g.name); if (n) updateGame(g, { name: n }); } },
    { icon: I.file, label: 'Change game file', action: async () => { const p = await pick('exe', 'Choose the game file'); if (p) updateGame(g, { path: p }); } },
  ]);
}
// Search results the user can pick from (games, songs, films).
function chooseResult(title, results) {
  return new Promise(res => {
    let done = false;
    const o = openOverlay(`<div class="dialog picker panel"><h2>${esc(title)}</h2><div class="list scroll">${results.map((r, n) =>
      `<button class="item result f" data-n="${n}"><span class="rimg" style="${r.image ? `background-image:url('${esc(r.image)}')` : ''}">${r.image ? '' : I.image}</span><span class="rtxt"><b>${esc(r.title)}</b><small>${esc(r.sub || '')}</small></span></button>`).join('') ||
      '<p style="padding:2vh">Nothing was found. Try a shorter or differently spelled name.</p>'}</div></div>`,
      { cls: 'center', onClose: () => { if (!done) res(null); } });
    $('.list', o.el).addEventListener('click', e => { const b = e.target.closest('.result'); if (!b) return; done = true; res(results[+b.dataset.n]); o.close(); });
  });
}
// Pick a background from the game's official art and screenshots, sharpest first.
async function chooseBackground(g) {
  toast('Finding the sharpest backgrounds…');
  let r;
  try { r = await api('/api/games/backgrounds', { id: g.id }); } catch (e) { return toast(e.message, true); }
  if (!r.choices.length) return toast('No backgrounds were found for this game', true);
  // Rated by how sharp it looks filling a 16:9 screen (a wide banner has to be enlarged).
  const fill = c => Math.min(c.w, c.h * 16 / 9);
  const label = c => (fill(c) >= 3800 ? '4K' : fill(c) >= 2500 ? 'QHD' : fill(c) >= 1900 ? 'Full HD' : 'Low res') + ` · ${c.w}×${c.h}` + (c.kind === 'hero' ? ' · Key art' : '');
  const o = openOverlay(`<div class="dialog panel bgpick"><h2>Choose background art</h2><p>Sharpest first. Key art has no game interface on it.</p><div class="bggrid scroll">${r.choices.map((c, n) =>
    `<button class="bgopt f" data-n="${n}"><span class="bgimg" style="background-image:url('${esc(c.thumb)}')"></span><small class="${fill(c) >= 3800 ? 'k4' : fill(c) < 1900 ? 'low' : ''}">${label(c)}</small></button>`).join('')}</div></div>`, { cls: 'center' });
  $('.bggrid', o.el).addEventListener('click', async e => {
    const b = e.target.closest('.bgopt');
    if (!b) return;
    o.close();
    toast('Downloading…');
    try { applyState(await api('/api/games/background', { id: g.id, url: r.choices[+b.dataset.n].url })); bgCur = ''; renderRow(); toast('Background updated'); }
    catch (err) { toast(err.message, true); }
  });
}
async function findGameDetails(g) {
  const term = await ask('Find game details', 'Type the game\'s name the way stores spell it. Lumen remembers it for this game.', g.searchName || g.name);
  if (!term || !term.trim()) return;
  toast('Searching…');
  let r;
  try { r = await api('/api/games/search', { term }); } catch (e) { return toast(e.message, true); }
  const c = await chooseResult('Pick the right game', r.results);
  if (!c) return;
  toast('Loading details…');
  try { applyState(await api('/api/games/pick', { id: g.id, candidate: c, term })); bgCur = ''; renderRow(); toast('Details updated'); }
  catch (e) { toast(e.message, true); }
}
function optionsFor(el) {
  if (overlays.length) return;
  if (el && el.dataset && el.dataset.cap) return captureMenu(JSON.parse(el.dataset.cap));
  if (el && el.dataset && el.dataset.meta) return mediaMenu(el);
  if (screen === 'games') { const g = currentGame(); if (g) gameMenu(g); }
}

let launchOverlay = null, overlayTimer;
// The launch screen doubles as the in-game overlay (Ctrl+F10, or the Xbox
// button / View + Menu on a controller, while a game is running).
function showLaunch(g, already) {
  launchOverlay = openOverlay(`<div class="cover" style="${coverStyle(g)}">${g.cover ? '' : `<span class="ini">${esc(initials(g.name))}</span>`}</div>
    <h2>${esc(g.name)}</h2><p id="launchMsg">Starting…</p>
    <div class="gactions" hidden>
      <button class="btn f" data-g="return" data-auto>${I.play} Return to game</button>
      <button class="btn f" data-g="shot">${I.cam} Screenshot</button>
      <button class="btn f" data-g="rec">${I.rec} <span>${info.recording ? 'Stop recording' : 'Record'}</span></button>
      <button class="btn danger f" data-g="close">${I.x} Close game</button>
      ${cfg.settings.showWhatsApp ? `<button class="btn f" data-g="chat">${I.chat} WhatsApp</button>` : ''}
      <button class="btn f" data-g="library">${I.grid} Library</button>
    </div>
    <p class="ohint" hidden>Open this screen during play with <kbd>Ctrl</kbd> <kbd>F10</kbd>, or the Xbox button / <kbd>View</kbd> + <kbd>Menu</kbd> on a controller</p>`,
    { cls: 'launching', sticky: true,
      onKey: k => { if ((k === 'Escape' || k === 'Backspace') && !$('.gactions', launchOverlay.el).hidden) { gameAction('return'); return true; } },
      onClose: () => {
        clearInterval(overlayTimer);
        launchOverlay = null;
        document.body.classList.remove('suspended');
        gameActive = !!(info.running || info.stub);
        renderRow();
        audioUpdate();
      } });
  $('.gactions', launchOverlay.el).addEventListener('click', e => { const b = e.target.closest('[data-g]'); if (b) gameAction(b.dataset.g); });
  const playing = () => {
    if (!launchOverlay) return;
    document.body.classList.add('suspended');
    $('.gactions', launchOverlay.el).hidden = false;
    $('.ohint', launchOverlay.el).hidden = false;
    const tick = () => {
      if (!launchOverlay) return;
      const mins = info.launchedAt ? Math.floor((Date.now() / 1000 - info.launchedAt) / 60) : 0;
      $('#launchMsg', launchOverlay.el).textContent = info.stub && !info.running
        ? 'The game was started through its own launcher.'
        : 'Now playing' + (mins > 0 ? ' · ' + fmtPlay(mins * 60) : '');
    };
    tick();
    clearInterval(overlayTimer);
    overlayTimer = setInterval(tick, 20000);
    if (!$('.gactions', launchOverlay.el).contains(document.activeElement)) focusEl($('[data-g="return"]', launchOverlay.el));
  };
  if (already) playing(); else setTimeout(playing, 1700);
}
async function gameAction(a) {
  if (a === 'return') return api('/api/game/return', {});
  if (a === 'chat') return openWhatsApp();
  if (a === 'shot') return api('/api/game/return', { then: 'screenshot' });
  if (a === 'rec') return api('/api/game/return', { then: 'record' });
  if (a === 'library') {
    if (info.stub && !info.running) await api('/api/game/dismiss', {}).catch(() => { });
    if (launchOverlay) launchOverlay.close();
    return;
  }
  if (a === 'close') {
    const g = cfg.games.find(x => x.id === (info.running || info.stub));
    if (!await confirmBox('Close ' + (g ? g.name : 'the game') + '?', 'Anything you have not saved in the game will be lost.', 'Close game')) return;
    toast('Closing the game…');
    try { await api('/api/game/close', {}); } catch (e) { toast(e.message, true); }
  }
}
async function onOverlayRequest() {
  try { applyState(await api('/api/state')); } catch { return; }
  const id = info.running || info.stub;
  const g = cfg.games.find(x => x.id === id);
  if (!g) return;
  endIntro();
  gameActive = true;
  if (!launchOverlay) showLaunch(g, true);
  else focusEl($('[data-g="return"]', launchOverlay.el));
}
async function launch(g) {
  if (launchOverlay || gameActive && info.running) return toast('A game is already running', true);
  gameActive = true;
  stopMusic();
  audioUpdate();
  showLaunch(g);
  try {
    applyState(await api('/api/launch', { id: g.id }));
    renderRow(); // play order changed: keep the row in step with the data
  } catch (e) {
    gameActive = false; info.running = '';
    if (launchOverlay) launchOverlay.close();
    toast(e.message, true);
  }
}
async function onGameExit(ev) {
  info.running = '';
  if (ev.quick) {
    // The file we started was only a stub (for example a store launcher).
    info.stub = ev.id;
    if (launchOverlay) $('#launchMsg', launchOverlay.el).textContent = 'The game was started through its own launcher.';
    return;
  }
  info.stub = '';
  gameActive = false;
  if (launchOverlay) launchOverlay.close();
  await refresh();
  audioUpdate();
  if (ev.seconds > 60) toast('Session: ' + fmtPlay(ev.seconds));
}

// -------------------------------------------------------- ambience / music
const amb = $('#ambience'), music = $('#music');
let fadeTimer, booting = true, ambPaused = false, ambSeen = '';
function fadeAmb(target, then) {
  clearInterval(fadeTimer);
  fadeTimer = setInterval(() => {
    const d = target - amb.volume;
    if (Math.abs(d) < .03) { amb.volume = target; clearInterval(fadeTimer); if (then) then(); }
    else amb.volume = Math.max(0, Math.min(1, amb.volume + Math.sign(d) * .03));
  }, 40);
}
const previewAudio = $('#preview');
function audioUpdate() {
  const s = cfg.settings;
  if (ambSeen !== s.ambience) { ambSeen = s.ambience; ambPaused = false; if (amb.dataset.path && amb.dataset.path !== s.ambience) { amb.pause(); amb.dataset.path = ''; } }
  // A song loaded in the music player owns the sound; background music waits until it is stopped.
  const want = !!s.ambience && !gameActive && !playerOpen && mq.i < 0 && !booting && !ambPaused && previewAudio.paused;
  if (want) {
    if (amb.dataset.path !== s.ambience) { amb.dataset.path = s.ambience; amb.src = fileURL(s.ambience); amb.volume = 0; }
    amb.play().catch(() => { });
    fadeAmb(s.ambienceVolume / 100);
  } else if (!amb.paused) {
    fadeAmb(0, () => amb.pause());
  }
  if (!s.ambience) { amb.removeAttribute('src'); amb.dataset.path = ''; }
  nowPlayingUpdate();
}
// A file name without its extension or the catalogue id Lumen adds to saved tracks.
const songName = p => baseName(p).replace(/\.[^.]+$/, '').replace(/ - [0-9a-f]{8}$/i, '');
// The background playlist plays in order and starts again at the top.
function ambStep(step) {
  const s = cfg.settings, L = s.ambienceList;
  if (!L.length) return;
  const i = L.indexOf(s.ambience);
  s.ambience = L[((i < 0 ? 0 : i) + step + L.length) % L.length];
  ambPaused = false;
  api('/api/settings', { settings: s }).catch(() => { });
  audioUpdate();
}
amb.addEventListener('ended', () => {
  if (cfg.settings.ambienceList.length > 1) ambStep(1);
  else { amb.currentTime = 0; amb.play().catch(() => { }); }
});
amb.addEventListener('error', () => { if (amb.dataset.path && cfg.settings.ambienceList.length > 1) setTimeout(() => ambStep(1), 800); });
// Autoplay can be blocked until the first key press when run in a normal browser.
addEventListener('keydown', () => { if (amb.paused) audioUpdate(); }, { once: true });

const mq = { list: [], i: -1, shuffle: false, repeat: false };
const curTrack = () => mq.list[mq.i];
function trackTitle(t) { const m = metaCache.get(t.path); return (m && m.title) || t.name; }
function trackArtist(t) { const m = metaCache.get(t.path); return (m && m.artist) || t.folder || ''; }
function artStyle(m, name) {
  if (m && m.art) return `background-image:url('${fileURL(m.art)}')`;
  const h = hue(name || '');
  return `background-image:linear-gradient(135deg,hsl(${h} 50% 40%),hsl(${(h + 60) % 360} 55% 18%))`;
}
function playTrack(list, i) {
  mq.list = list; mq.i = i;
  music.src = fileURL(list[i].path);
  music.play().catch(() => toast('This audio format is not supported', true));
  renderMusicBar(); renderNP(); markTrack();
  getMeta(list[i].path, 'audio', true); // fills in cover, album and artist info if missing
}
function nextTrack(step) {
  if (!mq.list.length) return;
  let i = mq.i + step;
  if (mq.shuffle && step > 0 && mq.list.length > 1) { do { i = Math.floor(Math.random() * mq.list.length); } while (i === mq.i); }
  if (i < 0) i = mq.list.length - 1;
  if (i >= mq.list.length) { if (!mq.repeat && step > 0 && !mq.shuffle) { stopMusic(); return; } i = 0; }
  playTrack(mq.list, i);
}
function markTrack() { const t = curTrack(); $$('#mediaBody .track').forEach(r => r.classList.toggle('on', !!t && r.dataset.path === t.path)); }
function renderMusicBar() {
  const bar = $('#musicBar'), t = curTrack();
  const show = !!t && !(screen === 'media' && mediaTab === 'music');
  bar.hidden = !show;
  $('#screen-media').classList.toggle('has-bar', show);
  if (!t) return;
  const keep = bar.contains(document.activeElement) && document.activeElement.dataset.m;
  bar.innerHTML = `<span class="bart" style="${artStyle(metaCache.get(t.path), t.name)}"></span><div class="t"><b>${esc(trackTitle(t))}</b><small>${esc(trackArtist(t))}</small></div>
    <button class="icon f" data-m="prev">${I.prev}</button>
    <button class="icon f" data-m="play">${music.paused ? I.play : I.pause}</button>
    <button class="icon f" data-m="next">${I.next}</button>
    <input type="range" class="f" data-m="seek" min="0" max="1000" value="0">
    <span class="time">0:00 / 0:00</span>
    <button class="icon f ${mq.shuffle ? 'on' : ''}" data-m="shuffle" title="Shuffle">${I.shuffle}</button>
    <button class="icon f ${mq.repeat ? 'on' : ''}" data-m="repeat" title="Repeat">${I.repeat}</button>
    <button class="icon f" data-m="stop" title="Stop">${I.x}</button>`;
  if (keep) focusEl($(`[data-m="${keep}"]`, bar));
  updateTimes();
}
// The big now-playing panel on the Music tab, with the spinning record.
function npHTML() {
  return `<section class="np" id="np"><div class="np-bg"></div>
    <div class="vinyl-wrap"><div class="vinyl"><div class="label"></div><i class="hole"></i></div><div class="arm"><i></i></div></div>
    <div class="np-info"><small>Now playing</small><h2 class="np-title"></h2><p class="np-artist"></p></div>
    <div class="np-seek"><span class="mtime cur">0:00</span><input type="range" class="f" data-m="seek" min="0" max="1000" value="0"><span class="mtime dur">0:00</span></div>
    <div class="np-ctl"><button class="icon f" data-m="shuffle" title="Shuffle">${I.shuffle}</button><button class="icon f" data-m="prev">${I.prev}</button>
      <button class="playbig f" data-m="play"></button><button class="icon f" data-m="next">${I.next}</button><button class="icon f" data-m="repeat" title="Repeat">${I.repeat}</button></div>
    <div class="np-about" hidden><small></small><p></p></div></section>`;
}
function renderNP() {
  const np = $('#np');
  if (!np) return;
  const t = curTrack(), m = t && metaCache.get(t.path);
  np.classList.toggle('idle', !t);
  $('.np-title', np).textContent = t ? trackTitle(t) : 'Nothing playing';
  $('.np-artist', np).textContent = t ? [trackArtist(t), m && m.album].filter(Boolean).join('  ·  ') : 'Pick a song from the list to start';
  $('.label', np).style.cssText = t ? artStyle(m, t.name) : '';
  $('.np-bg', np).style.cssText = m && m.art ? artStyle(m) : '';
  const about = m && m.description;
  $('.np-about', np).hidden = !about;
  updateTimes();
  if (about) { $('.np-about small', np).textContent = 'About ' + (m.artist || 'the artist'); $('.np-about p', np).textContent = about; }
  updatePlayState();
}
function updatePlayState() {
  const playing = mq.i >= 0 && !music.paused;
  $$('[data-m="play"]').forEach(b => { b.innerHTML = playing ? I.pause : I.play; });
  $$('[data-m="shuffle"]').forEach(b => b.classList.toggle('on', mq.shuffle));
  $$('[data-m="repeat"]').forEach(b => b.classList.toggle('on', mq.repeat));
  const np = $('#np');
  if (np) np.classList.toggle('playing', playing);
}
$('#screen-media').addEventListener('click', e => {
  const b = e.target.closest('button[data-m]');
  if (!b) return;
  const m = b.dataset.m;
  if (m === 'prev') nextTrack(-1);
  else if (m === 'next') nextTrack(1);
  else if (m === 'play') { if (mq.i < 0) { if (mediaTab === 'music' && mediaItems.length) playTrack(mediaItems, 0); } else music.paused ? music.play() : music.pause(); }
  else if (m === 'shuffle') { mq.shuffle = !mq.shuffle; updatePlayState(); }
  else if (m === 'repeat') { mq.repeat = !mq.repeat; updatePlayState(); }
  else if (m === 'stop') { stopMusic(); defaultFocus(); }
});
$('#screen-media').addEventListener('input', e => { if (e.target.dataset.m === 'seek' && music.duration) music.currentTime = e.target.value / 1000 * music.duration; });
music.addEventListener('timeupdate', updateTimes);
function updateTimes() {
  const f = music.duration ? music.currentTime / music.duration * 1000 : 0;
  $$('[data-m="seek"]').forEach(r => { if (document.activeElement !== r) r.value = f; });
  const cur = fmtTime(music.currentTime), dur = fmtTime(music.duration);
  $$('#musicBar .time').forEach(t => { t.textContent = cur + ' / ' + dur; });
  $$('#np .mtime.cur').forEach(t => { t.textContent = cur; });
  $$('#np .mtime.dur').forEach(t => { t.textContent = dur; });
}
music.addEventListener('ended', () => nextTrack(1));
['play', 'pause'].forEach(ev => music.addEventListener(ev, () => { updatePlayState(); audioUpdate(); }));
music.addEventListener('error', () => { if (mq.i >= 0) toast('This audio file could not be played', true); });
function stopMusic() { music.pause(); music.removeAttribute('src'); mq.i = -1; mq.list = []; renderMusicBar(); renderNP(); markTrack(); audioUpdate(); }
// Clicking the now-playing pill pauses or resumes whatever is playing.
$('#musicChip').onclick = e => {
  if (e.detail) $('#musicChip').blur(); // mouse click: go back to showing the song name
  if (mq.i >= 0) music.paused ? music.play() : music.pause();
  else { ambPaused = !ambPaused; audioUpdate(); }
};

// Now-playing notification: a pop-up that shrinks into a small pill with a wave.
const WAVES = '<span class="waves"><i></i><i></i><i></i><i></i><i></i></span>';
let npKey = '', npTimer;
function nowPlayingUpdate() {
  let cur = null;
  if (!gameActive && !playerOpen && !booting) {
    if (mq.i >= 0) {
      const t = curTrack(), m = metaCache.get(t.path);
      cur = { key: 'm:' + t.path, name: trackTitle(t), by: (m && m.artist) || '', art: m && m.art, kind: 'Now playing', paused: music.paused };
    } else if (cfg.settings.ambience) {
      cur = { key: 'a:' + cfg.settings.ambience, name: songName(cfg.settings.ambience), by: '', kind: 'Background music', paused: ambPaused };
    }
  }
  const chip = $('#musicChip'), pop = $('#npPop');
  renderUpNext(cur);
  if (!cur) { npKey = ''; clearTimeout(npTimer); chip.hidden = true; pop.hidden = true; return; }
  chip.innerHTML = WAVES + `<span class="nm">${esc(cur.name)}</span><span class="act">${cur.paused ? I.play + ' Play' : I.pause + ' Pause'}</span>`;
  chip.classList.toggle('paused', cur.paused);
  chip.title = cur.paused ? 'Play' : 'Pause';
  const inner = `<div class="disc" style="${cur.art ? `background-image:url('${fileURL(cur.art)}')` : ''}">${cur.art ? '' : I.note}</div><div class="txt"><small>${cur.kind}</small><b>${esc(cur.name)}</b>${cur.by ? `<em>${esc(cur.by)}</em>` : ''}</div>${WAVES}`;
  if (cur.key === npKey) { if (!pop.hidden) pop.innerHTML = inner; return; } // same song, details arrived: update in place
  npKey = cur.key;
  if (cur.paused) { chip.hidden = false; return; }
  chip.hidden = true;
  pop.className = '';
  pop.innerHTML = inner;
  pop.hidden = false;
  void pop.offsetWidth; // restart the entrance animation
  clearTimeout(npTimer);
  npTimer = setTimeout(() => {
    pop.classList.add('out');
    npTimer = setTimeout(() => { pop.hidden = true; if (npKey) chip.hidden = false; }, cfg.settings.reduceMotion ? 0 : 430);
  }, 4200);
}

// Up next: hovering the music pill drops down the songs that play after this one.
let upNextSig = '';
function renderUpNext(cur) {
  const el = $('#upNext');
  let items = [], kind = '';
  if (cur && mq.i >= 0) {
    kind = 'mq';
    for (let k = 1; k <= Math.min(5, mq.list.length - 1); k++) {
      const i = (mq.i + k) % mq.list.length;
      if (!mq.repeat && mq.i + k >= mq.list.length) break;
      items.push({ key: i, name: trackTitle(mq.list[i]) });
    }
  } else if (cur) {
    kind = 'amb';
    const L = cfg.settings.ambienceList, i = Math.max(0, L.indexOf(cfg.settings.ambience));
    for (let k = 1; k < L.length && k <= 6; k++) items.push({ key: L[(i + k) % L.length], name: songName(L[(i + k) % L.length]) });
  }
  const sig = kind + JSON.stringify(items);
  if (sig === upNextSig) return;
  upNextSig = sig;
  if (!cur) { el.innerHTML = ''; return; }
  el.innerHTML = `<div class="dropin"><div class="unh"><small>Up next</small><button class="icon f" data-unskip title="Next song">${I.skip}</button></div>` +
    (items.length ? items.map((t, n) => `<div class="unrow"><button class="f unplay" data-un="${esc(String(t.key))}"><span>${n + 1}</span>${esc(t.name)}</button>${kind === 'amb' ? `<button class="icon f unrm" data-unrm="${esc(t.key)}" title="Remove from playlist">${I.x}</button>` : ''}</div>`).join('')
      : `<p>${kind === 'amb' ? 'Only this song is in your background playlist. Save more from Free music.' : 'This is the last song.'}</p>`) +
    (kind === 'amb' ? `<button class="btn small f unadd" data-unadd>${I.plus} Add songs</button>` : '') + '</div>';
}
$('#upNext').addEventListener('click', e => {
  const b = e.target.closest('button');
  if (!b) return;
  const d = b.dataset, s = cfg.settings;
  if (d.unskip !== undefined) { mq.i >= 0 ? nextTrack(1) : ambStep(1); return; }
  if (d.unadd !== undefined) return openFreeMusic();
  if (d.unrm !== undefined) {
    s.ambienceList = s.ambienceList.filter(p => p !== d.unrm);
    api('/api/settings', { settings: s }).catch(() => { });
    upNextSig = ''; nowPlayingUpdate();
    return;
  }
  if (d.un !== undefined) {
    if (mq.i >= 0) playTrack(mq.list, +d.un);
    else { s.ambience = d.un; ambPaused = false; api('/api/settings', { settings: s }).catch(() => { }); audioUpdate(); }
  }
});

// Start-up sound: the built-in synthesized chime.
function playStartup() {
  const s = cfg.settings;
  if (!s.startupSound) return;
  try {
    actx = actx || new AudioContext();
    const t0 = actx.currentTime + .12, out = actx.createGain(), lp = actx.createBiquadFilter();
    lp.type = 'lowpass'; lp.frequency.setValueAtTime(900, t0); lp.frequency.exponentialRampToValueAtTime(5200, t0 + 1.1);
    out.gain.value = .5; lp.connect(out).connect(actx.destination);
    [[146.83, 0], [220, .05], [293.66, .11], [440, .19], [554.37, .28], [659.25, .38], [880, .5]].forEach(([f, d], n) => {
      const o = actx.createOscillator(), g = actx.createGain(), t = t0 + d;
      o.type = n < 2 ? 'triangle' : 'sine';
      o.frequency.value = f;
      g.gain.setValueAtTime(.0001, t);
      g.gain.exponentialRampToValueAtTime(.085, t + .24);
      g.gain.exponentialRampToValueAtTime(.0001, t0 + 2.6);
      o.connect(g).connect(lp);
      o.start(t); o.stop(t0 + 2.7);
    });
  } catch { /* audio not available */ }
}

// Video thumbnails: grabbed from the file once, one at a time, then cached on disk.
const thumbCache = new Map(), thumbQ = [];
let thumbBusy = false;
const thumbIO = new IntersectionObserver(es => es.forEach(e => { if (e.isIntersecting) { thumbIO.unobserve(e.target); loadThumb(e.target); } }), { root: $('#mediaBody'), rootMargin: '300px' });
function setThumb(card, url) {
  thumbCache.set(card.dataset.thumb, url);
  if (document.contains(card) && !card.dataset.hasArt) card.style.backgroundImage = `url('${url}')`;
}
function watchThumbs() {
  $$('#mediaBody [data-thumb]').forEach(c => thumbCache.has(c.dataset.thumb) ? setThumb(c, thumbCache.get(c.dataset.thumb)) : thumbIO.observe(c));
}
async function loadThumb(card) {
  try {
    const r = await fetch('/api/thumb?path=' + encodeURIComponent(card.dataset.thumb));
    if (r.status === 200) return setThumb(card, URL.createObjectURL(await r.blob()));
  } catch { }
  thumbQ.push(card);
  pumpThumbs();
}
function pumpThumbs() {
  if (thumbBusy || gameActive || playerOpen) return;
  let card;
  do { card = thumbQ.shift(); } while (card && !document.contains(card));
  if (!card) return;
  thumbBusy = true;
  makeThumb(card.dataset.thumb).then(blob => {
    if (!blob) return;
    setThumb(card, URL.createObjectURL(blob));
    fetch('/api/thumb?path=' + encodeURIComponent(card.dataset.thumb), { method: 'POST', body: blob }).catch(() => { });
  }).finally(() => { thumbBusy = false; setTimeout(pumpThumbs, 80); });
}
function makeThumb(path) {
  return new Promise(res => {
    const v = document.createElement('video');
    let over = false;
    const done = b => { if (over) return; over = true; clearTimeout(timer); v.removeAttribute('src'); v.load(); res(b); };
    const timer = setTimeout(() => done(null), 12000);
    v.muted = true; v.preload = 'metadata';
    v.onloadedmetadata = () => { v.currentTime = Math.min((v.duration || 10) * .15, 120); };
    v.onseeked = () => {
      if (!v.videoWidth) return done(null);
      const c = document.createElement('canvas');
      c.width = 480; c.height = Math.round(480 * v.videoHeight / v.videoWidth);
      c.getContext('2d').drawImage(v, 0, 0, c.width, c.height);
      c.toBlob(b => done(b), 'image/jpeg', .8);
    };
    v.onerror = () => done(null);
    v.src = fileURL(path);
  });
}

// ------------------------------------------------------------ media screen
let mediaTab = 'videos';
const mediaCache = {};
let mediaItems = [];

// Details for songs and videos: what the file itself says first, then (once,
// one at a time) an online lookup for covers and descriptions.
const metaCache = new Map(), metaPending = new Map();
let metaEls = new Map();
function getMeta(path, kind, online) {
  const c = metaCache.get(path);
  if (c && (!online || c.online || c.manual || !cfg.settings.onlineInfo)) return Promise.resolve(c);
  const key = path + (online ? '|o' : '');
  if (metaPending.has(key)) return metaPending.get(key);
  const pr = api(`/api/mediainfo?kind=${kind}&online=${online ? 1 : 0}&path=${encodeURIComponent(path)}`)
    .then(m => { metaCache.set(path, m); metaPending.delete(key); applyMeta(path); return m; })
    .catch(() => { metaPending.delete(key); return c || null; });
  metaPending.set(key, pr);
  return pr;
}
function applyMeta(path) {
  const m = metaCache.get(path);
  if (!m) return;
  for (const el of metaEls.get(path) || []) {
    if (!document.contains(el)) continue;
    if (el.classList.contains('track')) {
      $('.tart', el).style.cssText = artStyle(m, el.dataset.name);
      $('.tt b', el).textContent = m.title || el.dataset.name;
      $('.tt small', el).textContent = m.artist || el.dataset.folder;
      $('.talb', el).textContent = m.album || '';
      $('.tgen', el).textContent = [m.genre, m.year].filter(Boolean).join(' · ');
    } else {
      if (m.art) { el.dataset.hasArt = '1'; el.style.backgroundImage = `url('${fileURL(m.art)}')`; }
      $('.cap b', el).textContent = m.title || el.dataset.name;
      $('.cap small', el).textContent = [m.year, m.genre].filter(Boolean).join(' · ') || el.dataset.folder;
    }
  }
  const t = curTrack();
  if (t && t.path === path) { renderNP(); renderMusicBar(); nowPlayingUpdate(); }
}
const onlineQ = [];
let onlineBusy = false;
const metaIO = new IntersectionObserver(es => es.forEach(e => { if (e.isIntersecting) { metaIO.unobserve(e.target); queueMeta(e.target); } }), { rootMargin: '300px' });
function queueMeta(el) {
  const path = el.dataset.meta, kind = el.dataset.kind;
  getMeta(path, kind, false).then(m => {
    if (!m || m.online || m.manual || !cfg.settings.onlineInfo) return;
    if (kind === 'audio' && m.art) return; // songs only go online for a missing cover
    onlineQ.push({ el, path, kind });
    pumpOnline();
  });
}
function pumpOnline() {
  if (onlineBusy || gameActive) return;
  let job;
  do { job = onlineQ.shift(); } while (job && !document.contains(job.el));
  if (!job) return;
  onlineBusy = true;
  getMeta(job.path, job.kind, true).finally(() => { onlineBusy = false; setTimeout(pumpOnline, 50); });
}
function watchMeta() {
  metaEls = new Map();
  $$('#mediaBody [data-meta]').forEach(el => {
    const p = el.dataset.meta;
    if (!metaEls.has(p)) metaEls.set(p, []);
    metaEls.get(p).push(el);
    metaIO.observe(el);
  });
  for (const p of metaEls.keys()) if (metaCache.has(p)) applyMeta(p);
}
async function findMediaDetails(path, kind, name) {
  const term = await ask(kind === 'audio' ? 'Find song details' : 'Find film or series details', kind === 'audio' ? 'Type the artist and song title.' : 'Type the title, and the year if you know it.', name);
  if (!term || !term.trim()) return false;
  toast('Searching…');
  let r;
  try { r = await api('/api/mediainfo/search', { kind, term }); } catch (e) { toast(e.message, true); return false; }
  const c = await chooseResult('Pick the right match', r.results);
  if (!c) return false;
  try { metaCache.set(path, await api('/api/mediainfo/apply', { path, kind, candidate: c })); applyMeta(path); toast('Details updated'); return true; }
  catch (e) { toast(e.message, true); return false; }
}
function form(title, fields) {
  return new Promise(res => {
    let done = false;
    const o = openOverlay(`<div class="dialog panel form"><h2>${esc(title)}</h2>${fields.map(f => `<label>${esc(f.label)}${f.long
      ? `<textarea class="f" data-k="${f.k}" rows="4" spellcheck="false">${esc(f.value || '')}</textarea>`
      : `<input type="text" class="f" data-k="${f.k}" value="${esc(f.value || '')}" spellcheck="false">`}</label>`).join('')}
      <div class="actions"><button class="btn small f" data-x>Cancel</button><button class="btn small f" data-ok>Save</button></div></div>`,
      { cls: 'center', onClose: () => { if (!done) res(null); } });
    $('[data-ok]', o.el).onclick = () => { const v = {}; $$('[data-k]', o.el).forEach(i => { v[i.dataset.k] = i.value; }); done = true; res(v); o.close(); };
    $('[data-x]', o.el).onclick = () => o.close();
  });
}
async function editMediaDetails(path, kind) {
  const m = metaCache.get(path) || await getMeta(path, kind, false) || {};
  const v = await form('Edit details', [
    { k: 'title', label: 'Title', value: m.title },
    { k: 'artist', label: kind === 'audio' ? 'Artist' : 'Director', value: m.artist },
    kind === 'audio' && { k: 'album', label: 'Album', value: m.album },
    { k: 'year', label: 'Year', value: m.year },
    { k: 'description', label: kind === 'audio' ? 'About the artist' : 'Description', value: m.description, long: true },
  ].filter(Boolean));
  if (!v) return false;
  try { metaCache.set(path, await api('/api/mediainfo/edit', { path, kind, info: v })); applyMeta(path); return true; }
  catch (e) { toast(e.message, true); return false; }
}
function mediaMenu(el) {
  const path = el.dataset.meta, kind = el.dataset.kind, m = metaCache.get(path) || {}, i = +el.dataset.n;
  menu(m.title || el.dataset.name, path, [
    { icon: I.play, label: 'Play', action: () => kind === 'audio' ? playTrack(mediaItems, i) : openPlayer(mediaItems, i) },
    kind === 'video' && { icon: I.file, label: 'Details', action: () => openVideoDetails(mediaItems, i) },
    { icon: I.grid, label: kind === 'audio' ? 'Find song details…' : 'Find details…', action: () => findMediaDetails(path, kind, kind === 'audio' ? [m.artist, m.title || el.dataset.name].filter(Boolean).join(' ') : (m.title || el.dataset.name)) },
    { icon: I.pen, label: 'Edit details', action: () => editMediaDetails(path, kind) },
    { icon: I.folder, label: 'Show in folder', action: () => api('/api/reveal', { path }) },
  ]);
}
// A details page for a film or episode, before playing it.
function openVideoDetails(list, i) {
  const v = list[i];
  const o = openOverlay(`<div class="vd-bg"></div><div class="vd-in"><div class="vd-poster"></div><div class="vd-text"><h1></h1><p class="vd-meta"></p><p class="vd-desc"></p><div class="actions"></div></div></div>`, { cls: 'vdetail' });
  const fill = () => {
    if (o.closed) return;
    const m = metaCache.get(v.path) || {};
    const art = m.art ? `url('${fileURL(m.art)}')` : thumbCache.get(v.path) ? `url('${thumbCache.get(v.path)}')` : '';
    $('.vd-poster', o.el).style.backgroundImage = art || `linear-gradient(135deg,hsl(${hue(v.name)} 45% 30%),hsl(${(hue(v.name) + 50) % 360} 55% 14%))`;
    $('.vd-bg', o.el).style.backgroundImage = art;
    $('h1', o.el).textContent = m.title || v.name;
    $('.vd-meta', o.el).textContent = [m.year, m.genre, m.artist && 'Directed by ' + m.artist].filter(Boolean).join('   ·   ');
    $('.vd-desc', o.el).textContent = m.description || (cfg.settings.onlineInfo && !m.online && !m.manual ? 'Looking up details…' : 'No description yet. Choose Find details to search for it, or Edit to write your own.');
    let pos = 0;
    try { pos = +localStorage.getItem('pos:' + v.path) || 0; } catch { }
    const acts = $('.actions', o.el);
    const keep = acts.contains(document.activeElement) ? document.activeElement.dataset.v : 'play';
    acts.innerHTML = `<button class="btn primary f" data-v="play">${I.play} ${pos ? 'Resume · ' + fmtTime(pos) : 'Play'}</button>` +
      (pos ? `<button class="btn f" data-v="start">Play from start</button>` : '') +
      `<button class="btn f" data-v="find">${I.grid} Find details</button><button class="btn f" data-v="edit">${I.pen} Edit</button>`;
    focusEl($(`[data-v="${keep}"]`, acts) || $('[data-v="play"]', acts));
  };
  $('.actions', o.el).addEventListener('click', async e => {
    const b = e.target.closest('[data-v]');
    if (!b) return;
    const a = b.dataset.v, m = metaCache.get(v.path) || {};
    if (a === 'play' || a === 'start') {
      if (a === 'start') try { localStorage.removeItem('pos:' + v.path); } catch { }
      o.close();
      openPlayer(list, i);
    } else if (a === 'find') { if (await findMediaDetails(v.path, 'video', m.title || v.name)) fill(); }
    else if (a === 'edit') { if (await editMediaDetails(v.path, 'video')) fill(); }
  });
  fill();
  getMeta(v.path, 'video', true).then(fill);
}

async function renderMedia(force) {
  $$('#mediaTabs button').forEach(b => b.classList.toggle('on', b.dataset.tab === mediaTab));
  const body = $('#mediaBody'), tools = $('#mediaTools');
  const kind = { videos: 'video', music: 'audio' }[mediaTab];
  body.classList.toggle('music', kind === 'audio');
  renderMusicBar();
  if (mediaTab === 'captures') {
    tools.innerHTML = `<button class="btn small f" data-t="shot">${I.cam} Screenshot</button><button class="btn small f" data-t="rec">${I.rec} ${info.recording ? 'Stop recording' : 'Record'}</button><button class="btn small f" data-t="capdir">${I.folder} Open folder</button>`;
    const items = await api('/api/captures').catch(() => []);
    mediaItems = items;
    body.innerHTML = items.length ? '<div class="grid">' + items.map((c, i) =>
      `<button class="vcard f" data-n="${i}" ${c.kind === 'video' ? `data-thumb="${esc(c.path)}"` : ''} data-cap='${esc(JSON.stringify(c))}'>${c.kind === 'image' ? `<img loading="lazy" decoding="async" src="${fileURL(c.path)}" alt="">` : ''}
        <span class="glyph">${c.kind === 'image' ? I.image : I.play}</span>
        <span class="cap"><b>${esc(c.name)}</b><small>${fmtWhen(c.time)} · ${(c.size / 1048576).toFixed(1)} MB</small></span></button>`).join('') + '</div>'
      : `<div class="empty"><h2>No captures yet</h2><p>Press <kbd>Ctrl</kbd> <kbd>F11</kbd> for a screenshot or <kbd>Ctrl</kbd> <kbd>F12</kbd> to start and stop recording, even while you are in a game.</p></div>`;
    watchThumbs();
    return;
  }
  const dirsKey = kind === 'video' ? 'videoDirs' : 'musicDirs';
  tools.innerHTML = `<button class="btn small f" data-t="open">${I.file} Open file</button><button class="btn small f" data-t="adddir">${I.plus} Add folder</button><button class="btn small f" data-t="reload">Refresh</button>`;
  if (force || !mediaCache[kind]) mediaCache[kind] = await api('/api/media?kind=' + kind).catch(() => []);
  const items = mediaItems = mediaCache[kind];
  if (!items.length) {
    body.innerHTML = `<div class="empty"><h2>${kind === 'video' ? 'Your films and videos live here' : 'Your music lives here'}</h2>
      <p>${cfg.settings[dirsKey].length ? 'No playable files were found in your folders.' : 'Add a folder and everything inside it shows up here, with covers and details.'}</p></div>`;
  } else if (kind === 'video') {
    body.innerHTML = '<div class="grid posters">' + items.map((v, i) => {
      const h = hue(v.name);
      return `<button class="vcard poster f" data-n="${i}" data-thumb="${esc(v.path)}" data-meta="${esc(v.path)}" data-kind="video" data-name="${esc(v.name)}" data-folder="${esc(v.folder)}" style="background-image:linear-gradient(135deg,hsl(${h} 45% 30%),hsl(${(h + 50) % 360} 55% 14%))">
        <span class="glyph">${I.play}</span><span class="cap"><b>${esc(v.name)}</b><small>${esc(v.folder)}</small></span></button>`;
    }).join('') + '</div>';
    watchMeta();
    watchThumbs();
  } else {
    body.innerHTML = `<div class="mplayer">${npHTML()}<section class="tl"><div class="tl-head"><h3>Songs</h3><small>${items.length} song${items.length === 1 ? '' : 's'}</small>
      <button class="btn small f" data-m="play">${I.play}</button><button class="icon f" data-m="shuffle" title="Shuffle">${I.shuffle}</button></div>
      <div class="tl-cols"><i>#</i><span></span><span>Title</span><span>Album</span><span>Genre</span></div><div class="tl-list scroll">` +
      items.map((t, i) => `<button class="track f" data-n="${i}" data-path="${esc(t.path)}" data-meta="${esc(t.path)}" data-kind="audio" data-name="${esc(t.name)}" data-folder="${esc(t.folder)}">
        <i class="no"><span>${i + 1}</span>${WAVES}</i><span class="tart" style="${artStyle(null, t.name)}"></span><span class="tt"><b>${esc(t.name)}</b><small>${esc(t.folder)}</small></span><span class="talb"></span><span class="tgen"></span></button>`).join('') +
      '</div></section></div>';
    watchMeta();
    renderNP();
    markTrack();
  }
}
$('#mediaTabs').addEventListener('click', e => { const b = e.target.closest('button'); if (b) { mediaTab = b.dataset.tab; renderMedia(); } });
$('#mediaBody').addEventListener('click', e => {
  const b = e.target.closest('[data-n]');
  if (!b || e.target.closest('[data-m]')) return;
  const i = +b.dataset.n;
  if (mediaTab === 'music') return playTrack(mediaItems, i);
  if (mediaTab === 'videos') return openVideoDetails(mediaItems, i);
  openCapture(i);
});
$('#mediaTools').addEventListener('click', async e => {
  const b = e.target.closest('button');
  if (!b) return;
  const t = b.dataset.t, kind = mediaTab === 'music' ? 'audio' : 'video', key = kind === 'video' ? 'videoDirs' : 'musicDirs';
  if (t === 'shot') api('/api/capture/screenshot', {});
  else if (t === 'rec') api('/api/capture/record', {});
  else if (t === 'capdir') api('/api/reveal', { path: mediaItems[0] ? mediaItems[0].path : info.captureDir });
  else if (t === 'reload') { await renderMedia(true); toast('Library refreshed'); }
  else if (t === 'open') {
    const p = await pick(kind, kind === 'video' ? 'Choose a video' : 'Choose a song');
    if (!p) return;
    const item = { name: baseName(p).replace(/\.[^.]+$/, ''), path: p, folder: '' };
    kind === 'video' ? openPlayer([item], 0) : playTrack([item], 0);
  } else if (t === 'adddir') {
    const d = await pick('dir', kind === 'video' ? 'Choose a video folder' : 'Choose a music folder');
    if (!d) return;
    if (!cfg.settings[key].includes(d)) cfg.settings[key].push(d);
    await api('/api/settings', { settings: cfg.settings });
    await renderMedia(true);
    focusEl($('#mediaBody .f') || $('#mediaTools .f'));
  }
});
function openCapture(i) {
  const c = mediaItems[i];
  if (c.kind === 'video') return openPlayer([{ name: c.name, path: c.path }], 0);
  const imgs = mediaItems.filter(x => x.kind === 'image');
  let n = imgs.indexOf(c);
  const show = () => { $('img', o.el).src = fileURL(imgs[n].path); $('.top', o.el).textContent = imgs[n].name; };
  const o = openOverlay(`<img class="full" alt=""><div class="top"></div>`, {
    cls: 'player', sticky: true,
    onKey: k => {
      if (k === 'ArrowRight' || k === 'ArrowLeft') { n = (n + (k === 'ArrowRight' ? 1 : -1) + imgs.length) % imgs.length; show(); return true; }
      if (k === 'Enter' || k === ' ') { o.close(); return true; }
    },
  });
  o.el.onclick = () => o.close();
  show();
}
function captureMenu(c) {
  menu(c.name, fmtWhen(c.time), [
    { icon: I.play, label: 'Open', action: () => openCapture(mediaItems.findIndex(x => x.path === c.path)) },
    { icon: I.folder, label: 'Show in folder', action: () => api('/api/reveal', { path: c.path }) },
    { icon: I.trash, label: 'Delete', danger: true, action: async () => {
      if (!await confirmBox('Delete this capture?', c.name + ' will be permanently deleted.', 'Delete')) return;
      try { await api('/api/captures/delete', { path: c.path }); await renderMedia(); defaultFocus(); } catch (e) { toast(e.message, true); }
    } },
  ]);
}

// ------------------------------------------------------------ video player
function openPlayer(list, i) {
  playerOpen = true;
  const resumeMusic = !music.paused;
  music.pause();
  audioUpdate();
  let idle;
  const o = openOverlay(`<video autoplay></video><div class="top"></div><div class="big"></div>
    <div class="hud"><div class="bar"><span class="time cur">0:00</span><input type="range" min="0" max="1000" value="0" tabindex="-1"><span class="time dur" style="text-align:right">0:00</span></div>
    <div class="ctl"><button class="icon" data-p="prev">${I.prev}</button><button class="icon" data-p="play">${I.pause}</button><button class="icon" data-p="next">${I.next}</button><button class="icon" data-p="full">${I.full}</button>
    <span class="hint"><kbd>Enter</kbd> play / pause &nbsp; <kbd>←</kbd> <kbd>→</kbd> skip 10 s &nbsp; <kbd>↑</kbd> <kbd>↓</kbd> volume &nbsp; <kbd>Esc</kbd> close</span></div></div>`, {
    cls: 'player', sticky: true,
    onClose: () => { savePos(); clearTimeout(idle); v.pause(); v.removeAttribute('src'); v.load(); playerOpen = false; if (resumeMusic) music.play(); audioUpdate(); pumpThumbs(); },
    onKey: k => {
      wake();
      if (k === 'Enter' || k === ' ') toggle();
      else if (k === 'ArrowRight') v.currentTime = Math.min(v.duration || 0, v.currentTime + 10);
      else if (k === 'ArrowLeft') v.currentTime = Math.max(0, v.currentTime - 10);
      else if (k === 'ArrowUp') { v.volume = Math.min(1, v.volume + .1); flash(Math.round(v.volume * 100) + '%'); }
      else if (k === 'ArrowDown') { v.volume = Math.max(0, v.volume - .1); flash(Math.round(v.volume * 100) + '%'); }
      else if (k === 'n' || k === 'N') load(i + 1);
      else if (k === 'Escape' || k === 'Backspace') return false;
      return true;
    },
  });
  const v = $('video', o.el), seek = $('input', o.el), big = $('.big', o.el);
  const key = () => 'pos:' + list[i].path;
  function savePos() { try { if (v.duration && v.currentTime > 30 && v.currentTime < v.duration * .95) localStorage.setItem(key(), v.currentTime); else localStorage.removeItem(key()); } catch { } }
  function flash(html) { big.innerHTML = html; big.style.fontSize = html.length > 12 ? '' : '3vh'; if (html.startsWith('<')) big.style.fontSize = ''; big.classList.remove('flash'); void big.offsetWidth; big.classList.add('flash'); }
  function toggle() { if (v.paused) { v.play(); flash(I.play); } else { v.pause(); flash(I.pause); } }
  function wake() { o.el.classList.remove('idle'); clearTimeout(idle); idle = setTimeout(() => { if (!v.paused) o.el.classList.add('idle'); }, 3000); }
  function load(n) {
    if (n < 0 || n >= list.length) return o.close();
    savePos();
    i = n;
    $('.top', o.el).textContent = (metaCache.get(list[i].path) || {}).title || list[i].name;
    v.src = fileURL(list[i].path);
    let pos = 0;
    try { pos = +localStorage.getItem(key()) || 0; } catch { }
    if (pos) v.addEventListener('loadedmetadata', () => { v.currentTime = pos; }, { once: true });
    v.play().catch(() => { });
    wake();
  }
  v.addEventListener('timeupdate', () => { if (v.duration) seek.value = v.currentTime / v.duration * 1000; $('.cur', o.el).textContent = fmtTime(v.currentTime); $('.dur', o.el).textContent = fmtTime(v.duration); });
  v.addEventListener('play', () => { $('[data-p="play"]', o.el).innerHTML = I.pause; });
  v.addEventListener('pause', () => { $('[data-p="play"]', o.el).innerHTML = I.play; o.el.classList.remove('idle'); });
  v.addEventListener('ended', () => load(i + 1));
  v.addEventListener('error', () => { if (v.getAttribute('src')) { toast('This video format is not supported. MP4 (H.264) and WebM work best.', true); o.close(); } });
  v.addEventListener('click', toggle);
  seek.addEventListener('input', () => { if (v.duration) v.currentTime = seek.value / 1000 * v.duration; });
  o.el.addEventListener('mousemove', wake);
  $('.ctl', o.el).addEventListener('click', e => {
    const b = e.target.closest('button');
    if (!b) return;
    const p = b.dataset.p;
    if (p === 'play') toggle(); else if (p === 'prev') load(Math.max(0, i - 1)); else if (p === 'next') load(i + 1); else toggleFull();
  });
  load(i);
}
function toggleFull() { document.fullscreenElement ? document.exitFullscreen() : document.documentElement.requestFullscreen().catch(() => { }); }

// ---------------------------------------------------------------- settings
function applySettings() {
  const s = cfg.settings;
  document.body.dataset.btn = s.buttonStyle;
  $('#btnChat').hidden = !s.showWhatsApp;
  document.body.classList.toggle('reduce', !!s.reduceMotion);
  document.documentElement.style.setProperty('--vig', s.vignette / 100);
  const tag = $('#customCss');
  if (s.buttonStyle === 'custom' && s.customCss) {
    if (tag.dataset.path !== s.customCss) {
      tag.dataset.path = s.customCss;
      fetch(fileURL(s.customCss)).then(r => r.ok ? r.text() : Promise.reject()).then(t => { tag.textContent = t; }).catch(() => toast('The custom style file could not be loaded', true));
    }
  } else { tag.textContent = ''; tag.dataset.path = ''; }
  amb.volume = Math.min(amb.volume, s.ambienceVolume / 100);
  wake();
  tick();
  updateBg();
  audioUpdate();
}
function openSettings() {
  const TABS = [['general', 'General'], ['sound', 'Sound & music'], ['gaming', 'Gaming'], ['capture', 'Capture'], ['folders', 'Media folders'], ['about', 'About']];
  const o = openOverlay(`<div class="settings panel"><h2>Settings</h2><div class="sbody"><nav class="stabs">${TABS.map(([k, l]) => `<button class="f stab ${k === settingsTab ? 'on' : ''}" data-stab="${k}">${l}</button>`).join('')}</nav><div class="body scroll"></div></div><div class="shelp"></div></div>`, { cls: 'center', onClose: saveSettings });
  const body = $('.body', o.el), tabs = $('.stabs', o.el), help = $('.shelp', o.el);
  let helpRow = null;
  const showHelp = row => {
    if (row === helpRow && row) return;
    helpRow = row;
    const i = row && row.dataset.help;
    help.classList.toggle('on', i !== undefined && i !== null);
    if (i !== undefined && i !== null) help.innerHTML = `${I.info || ''}<span><b>${$('.l b', row).innerHTML}</b>${helps[+i]}</span>`;
  };
  body.addEventListener('focusin', e => showHelp(e.target.closest('.set')));
  body.addEventListener('mouseover', e => { const r = e.target.closest('.set'); if (r) showHelp(r); });
  const showTab = k => {
    if (k === settingsTab && body.childElementCount) return;
    settingsTab = k;
    $$('.stab', tabs).forEach(b => b.classList.toggle('on', b.dataset.stab === k));
    render();
    body.scrollTop = 0;
  };
  // Moving onto a tab (arrows, controller or mouse) shows it straight away, as on a console.
  tabs.addEventListener('focusin', e => { const b = e.target.closest('[data-stab]'); if (b) showTab(b.dataset.stab); });
  tabs.addEventListener('click', e => { const b = e.target.closest('[data-stab]'); if (b) showTab(b.dataset.stab); });
  const s = () => cfg.settings;
  const seg = (name, opts) => `<div class="seg">${opts.map(([v, l]) => `<button class="f ${String(s()[name]) === String(v) ? 'on' : ''}" data-k="seg:${name}:${v}" data-seg="${name}" data-val="${v}">${l}</button>`).join('')}</div>`;
  const tog = name => `<button class="toggle f" data-k="tog:${name}" data-toggle="${name}" aria-pressed="${!!s()[name]}"></button>`;
  const rng = name => `<input type="range" class="f" data-k="rng:${name}" data-range="${name}" min="0" max="100" step="5" value="${s()[name]}"><span class="val">${s()[name]}</span>`;
  const path = (name, kind, label) => `${s()[name] ? `<button class="btn small f" data-k="clr:${name}" data-clear="${name}">Clear</button>` : ''}<button class="btn small f" data-k="pick:${name}" data-pick="${name}" data-kind="${kind}">${label}</button>`;
  // Short status lines stay under the title; longer explanations go to the
  // help bar at the bottom, shown for whichever row is focused or hovered.
  let helps = [];
  const set = (title, desc, ctl) => {
    const long = desc && (desc.length > 80 || /\.\s/.test(desc));
    if (long) helps.push(desc);
    return `<div class="set"${long ? ` data-help="${helps.length - 1}"` : ''}><div class="l"><b>${title}</b>${desc && !long ? `<small>${desc}</small>` : ''}</div><div class="c">${ctl}</div></div>`;
  };
  const dirs = (name, label) => s()[name].map((d, i) => set(esc(baseName(d) || d), esc(d), `<button class="btn small f" data-k="rm:${name}:${i}" data-rmdir="${name}" data-idx="${i}">Remove</button>`)).join('') +
    set(label, 'Everything inside the folder is added, including sub-folders.', `<button class="btn small f" data-k="add:${name}" data-adddir="${name}">Add folder</button>`);
  function render(keep) {
    const x = s();
    helps = [];
    const L = x.ambienceList, src = p => /[\\/]Lumen[\\/]Free music[\\/]/i.test(p) ? 'Free music' : baseName(p.replace(/[\\/][^\\/]+$/, '')) || 'Your files';
    const pl = !L.length ? set('No background music yet', 'Save songs from Free music, or add your own audio files. They play in order, loop, and stop when a game starts.', '') :
      set(`Background playlist`, `${L.length} song${L.length > 1 ? 's' : ''}${x.ambience ? ' · Playing: ' + esc(songName(x.ambience)) : ''}`,
        `<button class="btn small f plt ${plOpen ? 'open' : ''}" data-k="pltoggle" data-pltoggle="1">${plOpen ? 'Hide songs' : 'Show songs'}${I.down}</button>`) +
      (plOpen ? `<div class="plist">${L.map((p, i) => { const cur = p === x.ambience; return `<div class="plrow ${cur ? 'cur' : ''}" title="${esc(p)}">
        <span class="pln">${cur ? I.note : i + 1}</span>
        <span class="plname"><b>${esc(songName(p))}</b><small>${esc(src(p))}</small></span>
        ${cur ? '<span class="pltag">Playing</span>' : `<button class="btn small f plplay" data-k="ambplay:${i}" data-ambplay="${i}">Play</button>`}
        ${i ? `<button class="icon f" data-k="ambup:${i}" data-ambup="${i}" title="Move up">${I.up}</button>` : '<span class="plgap"></span>'}
        ${i < L.length - 1 ? `<button class="icon f" data-k="ambdn:${i}" data-ambdn="${i}" title="Move down">${I.adown}</button>` : '<span class="plgap"></span>'}
        <button class="icon f" data-k="ambrm:${i}" data-ambrm="${i}" title="Remove from playlist">${I.x}</button></div>`; }).join('')}</div>` : '');
    const T = {
      general: '<h3>Appearance</h3>' +
        set('Button style', x.buttonStyle === 'custom' ? 'Style file: ' + esc(x.customCss || 'none chosen yet') : 'Console is solid and bright. Liquid Glass is translucent and frosted. Custom loads your own CSS file.',
          seg('buttonStyle', [['console', 'Console'], ['glass', 'Liquid Glass'], ['custom', 'Custom']])) +
        (x.buttonStyle === 'custom' ? set('Custom style file', 'Pick a .css file to restyle the buttons and panels. New to this? Create the starter file, edit it in Notepad, and it is applied straight away.', `<button class="btn small f" data-k="tpl" data-tpl="1">Create starter file</button>` + path('customCss', 'css', 'Choose CSS file')) : '') +
        set('Games row', 'The order of games on the home screen. The Game Library can sort and filter in more ways.', seg('rowOrder', [['recent', 'Recently played'], ['favorites', 'Favourites first'], ['name', 'A–Z']])) +
        set('Background art', x.background ? esc(x.background) : 'Shown everywhere a game has no art of its own.', path('background', 'image', 'Choose image')) +
        set('Vignette', 'How strongly the screen edges are darkened.', rng('vignette')) +
        set('Dim background when idle', 'Darkens the background art after this long without any input. Any button brings it back.', seg('idleDim', [[0, 'Off'], [30, '30 s'], [60, '1 min'], [120, '2 min'], [300, '5 min'], [600, '10 min']])) +
        set('Reduce animations', 'Turns off motion and transitions.', tog('reduceMotion')) +
        set('24-hour clock', '', tog('clock24')) +
        set('Adaptive colour', 'Tints the whole screen with colour from the selected game\'s artwork, the way a console home screen does.', tog('adaptiveColor')) +
        '<h3>Library</h3>' +
        set('Games from your stores', 'Finds games installed with Steam, the Epic Games Launcher and GOG Galaxy, with their official artwork and details.', `<button class="btn small f" data-k="stores" data-stores="1">${I.store} Find games</button>`) +
        set('Add games yourself', 'Scan a folder of games, or add a single .exe or shortcut.', `<button class="btn small f" data-k="scan" data-scan="1">Scan a folder</button><button class="btn small f" data-k="addone" data-addone="1">Add one game</button>`) +
        set('Upgrade artwork', 'Replaces backgrounds Lumen downloaded with the sharpest version available, up to 4K. Pictures you chose yourself are kept.', `<button class="btn small f" data-k="upgrade" data-upgrade="1">Upgrade now</button>`) +
        set('Fetch details online', 'Looks up descriptions and missing covers once, then keeps them saved: games on Steam and Wikipedia, music and films on the iTunes catalogue and Wikipedia. Only names are sent.', tog('onlineInfo')) +
        '<h3>System</h3>' +
        set('Start with Windows', 'Opens Lumen when you sign in to Windows, so the PC starts up like a console.', tog('startWithWindows')) +
        set('Check for updates', 'Looks for a newer Lumen on GitHub once a day and lets you know. Nothing is installed without you.', tog('checkUpdates')) +
        '<h3>Apps</h3>' +
        set('WhatsApp button', info.whatsappApp ? 'Opens the WhatsApp app from the top bar and the game overlay.' : 'Opens WhatsApp Web in its own window from the top bar and the game overlay. Link it once with your phone; it stays signed in.', tog('showWhatsApp')),
      sound: '<h3>Background music</h3>' + pl +
        set('Add songs', 'Hover the music pill in the top bar to see what plays next.', `<button class="btn small f" data-k="freemusic" data-freemusic="1">Browse free music</button><button class="btn small f" data-k="ambadd" data-ambadd="1">${I.plus} Add audio file</button>`) +
        '<h3>Sound</h3>' +
        set('Background music volume', '', rng('ambienceVolume')) +
        set('Interface sounds', 'Soft clicks when you move and select, and a chime for notifications.', tog('uiSounds')) +
        set('Start-up sound', 'The Lumen chime when the app opens.', tog('startupSound')),
      gaming: '<h3>While a game is running</h3>' +
        set('Launcher behaviour', x.gameMode === 'close' ? 'The interface closes completely while you play and returns when the game exits. Only a tiny background helper stays for capture hotkeys.' : 'The interface stays open but freezes: no animations, no background, no music.',
          seg('gameMode', [['suspend', 'Freeze'], ['close', 'Close (max performance)']])) +
        '<h3>FPS counter and performance score</h3>' +
        set('Performance score', 'Measures every play session and gives it a score from 0 to 100, shown on the game\'s page. Uses the same frame-rate reader.', tog('perfScore')) +
        set('FPS counter', 'A small pill over your game showing frames per second, with a green, amber or red dot. It hides while Lumen is in front and is left out of screenshots and recordings.', tog('fpsCounter')) +
        set('Position', 'Where the pill sits on the screen.', seg('fpsPosition', [['left', 'Top left'], ['center', 'Top middle'], ['right', 'Top right']])) +
        set('Frame-rate reader (PresentMon)', info.presentMon ? 'Found: ' + esc(info.presentMon) : 'Not installed yet. The counter and performance scores use Intel PresentMon (free, open source). Lumen can download the official version from Intel\'s GitHub for you.', (info.presentMon ? '' : `<button class="btn small f" data-k="pmdl" data-pmdl="1">Download PresentMon</button>`) + path('presentMon', 'exe', 'Choose file')) +
        set('Allow the FPS counter', 'Windows only lets approved accounts read frame timings. This adds your account to the built-in "Performance Log Users" group; Windows asks once, then sign out and back in. Not needed if you run Lumen as administrator.', `<button class="btn small f" data-k="fpsallow" data-fpsallow="1">Allow</button>`),
      capture: '<h3>Capture</h3>' +
        set('Hotkeys', 'Work everywhere, including inside games. On a controller, the Xbox button or View + Menu opens the game overlay.', '<kbd>Ctrl</kbd> <kbd>F10</kbd> overlay &nbsp; <kbd>Ctrl</kbd> <kbd>F11</kbd> screenshot &nbsp; <kbd>Ctrl</kbd> <kbd>F12</kbd> record') +
        set('Recording engine (ffmpeg)', info.ffmpeg ? 'Found: ' + esc(info.ffmpeg) : 'Not found. Recording needs ffmpeg.exe - put it next to Lumen.exe or choose it here. Screenshots work without it.', path('ffmpeg', 'exe', 'Choose ffmpeg.exe')) +
        set('Recording quality', 'Uses your graphics card to encode when possible, so games keep their frame rate.', seg('quality', [['high', 'High'], ['balanced', 'Balanced'], ['small', 'Small files']])) +
        set('Recording frame rate', '', seg('fps', [[30, '30'], [60, '60'], [120, '120']])) +
        set('Recording audio device', x.audioDevice ? esc(x.audioDevice) : 'Optional. Name of a Windows recording device such as "Stereo Mix". Leave empty to record video only.', `<button class="btn small f" data-k="txt:audioDevice" data-text="audioDevice">${x.audioDevice ? 'Change' : 'Set device'}</button>`) +
        set('Capture folder', esc(x.captureDir || info.captureDir), path('captureDir', 'dir', 'Choose folder')),
      folders: '<h3>Video folders</h3>' + dirs('videoDirs', 'Add a video folder') +
        '<h3>Music folders</h3>' + dirs('musicDirs', 'Add a music folder'),
      about: '<h3>About</h3>' + set(`<img class="abicon" src="favicon.png" alt="">Lumen ${esc(info.version)}`, 'Designed and developed by Wesley Collins', '') +
        set('Updates', updState ? esc(updState) : 'See whether a newer version of Lumen has been published.', `<button class="btn small f" data-k="upcheck" data-upcheck="1">${I.update} Check now</button>${updInfo && updInfo.newer ? `<button class="btn small f" data-k="upopen" data-upopen="1">Download ${esc(updInfo.version)}</button>` : ''}`) +
        set('Source code', 'Lumen is open source under the MIT licence.', `<button class="btn small f" data-k="gh" data-gh="1">Open on GitHub</button>`) +
        set('Controls', 'Arrow keys or a controller to move, Enter to select, Esc to go back, O for options, Tab to switch between Games and Media.', '') +
        set('Logs', 'If something misbehaves, lumen.log and lumen-crash.log in Lumen\'s data folder record what happened.', ''),
    };
    body.innerHTML = T[settingsTab] || T.general;
    // Each section becomes a card under its heading.
    let group = null;
    [...body.children].forEach(el => {
      if (el.tagName === 'H3') { group = document.createElement('section'); group.className = 'sgroup'; el.after(group); return; }
      if (group) group.append(el);
    });
    showHelp(null);
    if (keep !== undefined) focusEl($$('.f', body).find(e => e.dataset.k === keep) || $('.f', body) || $('.stab.on', tabs));
  }
  const changed = async keep => {
    applySettings();
    await api('/api/settings', { settings: cfg.settings }).catch(e => toast(e.message, true));
    applyState(await api('/api/state'));
    mediaCache.video = mediaCache.audio = null;
    render(keep);
  };
  body.addEventListener('click', async e => {
    const b = e.target.closest('button');
    if (!b) return;
    const d = b.dataset, x = s();
    if (d.freemusic) return openFreeMusic();
    if (d.stores) return openStoreImport();
    if (d.scan) return scanFolder();
    if (d.addone) return addOne();
    if (d.gh) return api('/api/open', { url: 'https://github.com/WesleyCollinsOchieng/lumen' }).catch(e => toast(e.message, true));
    if (d.upopen && updInfo) return api('/api/open', { url: updInfo.url }).catch(e => toast(e.message, true));
    if (d.upcheck) {
      updState = 'Checking…'; render(true);
      try {
        const r = await api('/api/update');
        if (r.error) updState = r.error;
        else { updInfo = r.latest; updState = !r.latest.version ? `Lumen ${r.current} · no newer release published` : r.latest.newer ? `Lumen ${r.latest.version} is available · you have ${r.current}` : `Up to date · Lumen ${r.current}`; }
      } catch (err) { updState = err.message; }
      return render(true);
    }
    if (d.ambplay !== undefined) { x.ambience = x.ambienceList[+d.ambplay]; ambPaused = false; return changed(d.k); }
    if (d.ambrm !== undefined) { const p = x.ambienceList.splice(+d.ambrm, 1)[0]; if (p === x.ambience) x.ambience = x.ambienceList[0] || ''; return changed('ambadd'); }
    if (d.pltoggle) { plOpen = !plOpen; return render(d.k); }
    if (d.ambdn !== undefined) { const i = +d.ambdn, L = x.ambienceList; [L[i + 1], L[i]] = [L[i], L[i + 1]]; return changed(i + 1 < L.length - 1 ? 'ambdn:' + (i + 1) : 'ambup:' + (i + 1)); }
    if (d.ambup !== undefined) { const i = +d.ambup, L = x.ambienceList; [L[i - 1], L[i]] = [L[i], L[i - 1]]; return changed('ambup:' + (i > 1 ? i - 1 : i)); }
    if (d.ambadd) { const p = await pick('audio', 'Choose an audio file'); if (p) { if (!x.ambienceList.includes(p)) x.ambienceList.push(p); if (!x.ambience) x.ambience = p; changed(d.k); } return; }
    if (d.pmdl) { toast('Downloading PresentMon from GitHub…'); try { applyState(await api('/api/fps/download', {})); toast('PresentMon is ready. Now press Allow below (once).', false, 7000); changed('fpsallow'); } catch (err) { toast(err.message, true); } return; }
    if (d.upgrade) { try { await api('/api/art/upgrade', {}); toast('Upgrading artwork in the background…'); } catch (err) { toast(err.message, true); } return; }
    if (d.fpsallow) { try { await api('/api/fps/allow', {}); toast('Done. Sign out of Windows and back in for it to take effect.', false, 8000); } catch (err) { toast(err.message, true); } return; }
    if (d.seg === 'fpsPosition') previewPill(d.val);
    if (d.tpl) { try { const r = await api('/api/template', {}); x.customCss = r.path; $('#customCss').dataset.path = ''; toast('Starter style saved to ' + r.path, false, 6000); changed('pick:customCss'); } catch (err) { toast(err.message, true); } return; }
    if (d.seg) { x[d.seg] = d.seg === 'fps' || d.seg === 'idleDim' ? +d.val : d.val; return changed(d.k); }
    if (d.toggle) { x[d.toggle] = !x[d.toggle]; return changed(d.k); }
    if (d.clear) { x[d.clear] = ''; return changed('pick:' + d.clear); }
    if (d.pick) { const p = await pick(d.kind, 'Choose ' + (d.kind === 'dir' ? 'a folder' : 'a file')); if (p) { x[d.pick] = p; bgCur = ''; changed(d.k); } return; }
    if (d.text) { const v = await ask('Recording audio device', 'Type the exact device name shown in Windows sound settings (Recording tab). Leave empty for video only.', x[d.text], 'Stereo Mix (Realtek(R) Audio)'); if (v !== null) { x[d.text] = v.trim(); changed(d.k); } return; }
    if (d.adddir) { const p = await pick('dir', 'Choose a folder'); if (p && !x[d.adddir].includes(p)) { x[d.adddir].push(p); changed(d.k); } return; }
    if (d.rmdir) { x[d.rmdir].splice(+d.idx, 1); return changed('add:' + d.rmdir); }
  });
  body.addEventListener('input', e => {
    const r = e.target.dataset.range;
    if (!r) return;
    s()[r] = +e.target.value;
    e.target.nextElementSibling.textContent = e.target.value;
    applySettings();
    saveSettings();
  });
  render();
  focusEl($('.stab.on', tabs));
}
let settingsTab = 'general', plOpen = false, updState = '', updInfo = null;

// --------------------------------------------------------------- idle dim
let idleTimer;
function wake() {
  document.body.classList.remove('idle');
  clearTimeout(idleTimer);
  const s = cfg.settings.idleDim;
  if (s > 0) idleTimer = setTimeout(() => document.body.classList.add('idle'), s * 1000);
}
['keydown', 'mousemove', 'mousedown', 'wheel'].forEach(ev => addEventListener(ev, wake, { passive: true }));

// ------------------------------------------------------------------- intro
function stopAudio() { try { amb.pause(); music.pause(); if (actx) actx.close(); } catch { } }
// Start-up screen controls, drawn with the same white controller glyphs.
$('#intro .hints').innerHTML =
  `<div class="pad"><span>${PAD.dpad}Move</span><span>${PAD.cross}Select</span><span>${PAD.circle}Back</span><span>${PAD.triangle}Options</span><span>${PAD.l1}${PAD.r1}Games / Media</span></div>` +
  `<div class="keys"><span><kbd>←</kbd><kbd>→</kbd><kbd>↑</kbd><kbd>↓</kbd>Move</span><span><kbd>Enter</kbd>Select</span><span><kbd>Esc</kbd>Back</span><span><kbd>O</kbd>Options</span><span><kbd>Tab</kbd>Games / Media</span></div>`;
function endIntro() {
  if (!introActive) return;
  introActive = false;
  const el = $('#intro');
  el.classList.add('out');
  document.body.classList.add('ready');
  setTimeout(() => el.remove(), cfg.settings.reduceMotion ? 0 : 760);
  booting = false;
  audioUpdate();
  defaultFocus();
}
// Glitter behind the start-up screen: particles ride a set of wave-shaped
// currents that sweep across the screen together. Runs only during the intro.
function startGlitter() {
  const c = $('#glitter');
  if (!c || cfg.settings.reduceMotion) return;
  const W = c.width = innerWidth, H = c.height = innerHeight, x = c.getContext('2d');
  const dot = document.createElement('canvas');
  dot.width = dot.height = 64;
  const dx = dot.getContext('2d'), g = dx.createRadialGradient(32, 32, 0, 32, 32, 32);
  g.addColorStop(0, 'rgba(255,236,196,1)'); g.addColorStop(.25, 'rgba(255,204,128,.55)'); g.addColorStop(1, 'rgba(255,170,80,0)');
  dx.fillStyle = g; dx.fillRect(0, 0, 64, 64);
  const rnd = Math.random, LANES = 6, TAU = Math.PI * 2;
  const ps = [];
  for (let l = 0; l < LANES; l++) {
    for (let n = 0; n < 34; n++) {
      const big = n % 9 === 0;
      ps.push({ l, u: n / 34 + rnd() * .012, off: (rnd() - .5) * (big ? .05 : .022), r: (big ? 1.1 + rnd() * 1.6 : .22 + rnd() * .5) * H / 100, o: big ? .14 + rnd() * .14 : .4 + rnd() * .55, tw: 1 + rnd() * 2.5, a: rnd() * TAU });
    }
  }
  x.globalCompositeOperation = 'lighter';
  const t0 = performance.now();
  (function frame(now) {
    if (!document.contains(c)) return;
    const t = (now - t0) / 1000;
    x.clearRect(0, 0, W, H);
    for (const p of ps) {
      const lane = p.l / (LANES - 1);                       // 0..1 across the band
      const u = (p.u + t * (.035 + lane * .02)) % 1;        // position along the current
      const px = (u * 1.2 - .1) * W;
      const wave = Math.sin(u * TAU * 1.5 + t * .9 + lane * 1.1) * .11 + Math.sin(u * TAU * .6 - t * .5) * .05;
      const py = (.92 - u * .55 + (lane - .5) * .34 + wave + p.off) * H; // rises left to right
      const edge = Math.min(1, u * 6, (1 - u) * 6);          // fade in and out at the ends
      x.globalAlpha = p.o * edge * (.35 + .65 * Math.abs(Math.sin(t * p.tw + p.a)));
      x.drawImage(dot, px - p.r, py - p.r, p.r * 2, p.r * 2);
    }
    requestAnimationFrame(frame);
  })(t0);
}

// ------------------------------------------------------------------- shell
function switchScreen(name) {
  if (overlays.length) return;
  screen = name;
  document.body.classList.remove('hub');
  $$('.tab').forEach(t => t.classList.toggle('on', t.dataset.screen === name));
  $('#screen-games').hidden = name !== 'games';
  $('#screen-media').hidden = name !== 'media';
  updateBg();
  if (name === 'media') renderMedia().then(() => { if (!scopeRoot().contains(document.activeElement) || document.activeElement === document.body) focusEl($('.tab.on')); });
  focusEl($('.tab.on'));
}
function tick() {
  $('#clock').textContent = new Date().toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: !cfg.settings.clock24 });
}
let recStart = 0;
function setRecording(on) {
  info.recording = on;
  recStart = on ? Date.now() : 0;
  $('#recDot').hidden = !on;
  $('#btnRec').classList.toggle('live', on);
  $('#recDot span').textContent = '0:00';
  if (launchOverlay) { const r = $('[data-g="rec"] span', launchOverlay.el); if (r) r.textContent = on ? 'Stop recording' : 'Record'; }
  if (screen === 'media' && mediaTab === 'captures' && !overlays.length) renderMedia();
}
setInterval(() => { tick(); if (recStart) $('#recDot span').textContent = fmtTime((Date.now() - recStart) / 1000); }, 1000);

function wire() {
  $('#btnShot').innerHTML = I.cam; $('#btnRec').innerHTML = I.rec; $('#btnSettings').innerHTML = I.set; $('#btnPower').innerHTML = I.power; $('#btnOptions').innerHTML = I.dots;
  $$('.tab').forEach(t => t.onclick = () => switchScreen(t.dataset.screen));
  $('#btnPlay').onclick = () => { const g = currentGame(); if (g) launch(g); };
  $('#btnOptions').onclick = () => { const g = currentGame(); if (g) gameMenu(g); };
  $('#btnScan').onclick = scanFolder;
  $('#btnStores').onclick = () => openStoreImport();
  $('#btnAddOne').onclick = addOne;
  $('#btnLibrary').onclick = openLibrary;
  $('#cards').addEventListener('click', e => { const c = e.target.closest('.wcard'); if (c) openHub({ perf: 'perf', adv: 'adv', caps: 'caps' }[c.dataset.w]); });
  setHints('kb');
  $('#btnSettings').onclick = openSettings;
  $('#btnSearch').innerHTML = I.search;
  $('#btnSearch').onclick = () => openSearch();
  $('#btnCC').onclick = () => toggleCC();
  pollBattery(); setInterval(pollBattery, 60000);
  $('#btnShot').onclick = () => api('/api/capture/screenshot', {});
  $('#btnChat').innerHTML = I.chat;
  $('#btnChat').onclick = openWhatsApp;
  $('#btnRec').onclick = () => { if (!info.recording) toast('Starting recording…'); api('/api/capture/record', {}); };
  const power = async (act, title, text, ok) => {
    if (title && !await confirmBox(title, text, ok)) return;
    try { await api('/api/power', { action: act }); }
    catch (e) { toast(e.message, true); }
  };
  $('#btnPower').onclick = () => menu('Power', '', [
    { icon: I.moon, label: 'Sleep', action: () => power('sleep') },
    { icon: I.restart, label: 'Restart PC', action: () => power('restart', 'Restart your PC?', 'Save your work in other apps first. Your PC restarts straight away.', 'Restart') },
    { icon: I.power, label: 'Turn off PC', action: () => power('shutdown', 'Turn off your PC?', 'Save your work in other apps first. Your PC shuts down straight away.', 'Turn off') },
    { icon: I.exit, label: 'Exit Lumen', action: () => api('/api/quit', {}).then(() => window.close()) },
    { icon: I.full, label: 'Toggle fullscreen', action: toggleFull },
  ]);
  const track = $('#track');
  let wasSel = false;
  track.addEventListener('focusin', e => {
    const t = e.target.closest('.tile');
    if (!t) return;
    const idx = rowItems().findIndex(it => itemId(it) === t.dataset.id);
    if (idx !== +t.dataset.i) { selId = t.dataset.id; renderRow(); focusEl($('#track .tile.sel')); return; } // row was stale
    if (idx !== sel) { sfx('game'); select(idx); }
  });
  track.addEventListener('pointerdown', e => { const t = e.target.closest('.tile'); wasSel = !!t && t.classList.contains('sel'); });
  track.addEventListener('click', e => {
    const t = e.target.closest('.tile');
    if (!t || (e.detail !== 0 && !wasSel)) return;
    const it = rowItems().find(x => itemId(x) === t.dataset.id), g = it && it.g;
    if (it && it.lib) return openLibrary();
    g ? launch(g) : scanFolder();
  });
  addEventListener('resize', () => select(sel));
  $('#more').innerHTML = `${I.down}<span>Details &amp; performance</span>`;
  $('#more').onclick = openHub;
  // Scrolling down on a game opens its hub; scrolling up at the top closes it.
  $('#screen-games').addEventListener('wheel', e => {
    if (overlays.length || e.target.closest('#row')) return;
    const hub = document.body.classList.contains('hub');
    if (e.deltaY > 30 && !hub && currentGame()) openHub();
    else if (e.deltaY < -30 && hub && $('#hub').scrollTop <= 0) closeHub();
  }, { passive: true });
  document.addEventListener('focusin', e => {
    if (!document.body.classList.contains('hub') || overlays.length) return;
    if (e.target.closest('#screen-games') && !e.target.closest('#hub')) closeHub(true);
  });
  let wheelAt = 0;
  $('#row').addEventListener('wheel', e => {
    if (Date.now() - wheelAt < 140) return;
    wheelAt = Date.now();
    const t = $$('#track .tile')[sel + (e.deltaY + e.deltaX > 0 ? 1 : -1)];
    if (t) focusEl(t);
  }, { passive: true });

  const es = new EventSource('/api/events');
  // If the background service is gone, this window is an orphan: go quiet and close.
  let lost = 0;
  es.onopen = () => { lost = 0; };
  es.onerror = () => { if (++lost >= 3) { stopAudio(); window.close(); } };
  addEventListener('pagehide', stopAudio);
  es.onmessage = m => {
    const ev = JSON.parse(m.data);
    if (ev.type === 'game-exit') onGameExit(ev);
    else if (ev.type === 'overlay') onOverlayRequest();
    else if (ev.type === 'fps-error') {
      const why = { missing: 'FPS counter: PresentMon.exe was not found. See Settings → In-game FPS counter.', permission: 'FPS counter: Windows needs your permission. Open Settings → In-game FPS counter → Allow.' }[ev.reason] || ('FPS counter could not start: ' + (ev.detail || ''));
      toast(why, true);
    }
    else if (ev.type === 'art-progress') { if (ev.done % 5 === 0) toast(`Upgrading artwork… ${ev.done} of ${ev.total}`); }
    else if (ev.type === 'perf') { toast(`Session score ${ev.score} · ${ev.grade}  —  ${Math.round(ev.avg)} FPS average, ${Math.round(ev.low1)} FPS 1% low`, false, 7000); refresh(); }
    else if (ev.type === 'settings') { refresh().then(applySettings); }
    else if (ev.type === 'dl') onDownload(ev.job);
    else if (ev.type === 'games') { refresh().then(() => { bgCur = ''; renderRow(); }); }
    else if (ev.type === 'update') onUpdateAvailable(ev);
    else if (ev.type === 'art-done') { refresh().then(() => { bgCur = ''; updateBg(); }); toast(!ev.total ? 'All backgrounds are already your own pictures' : ev.updated ? `Sharper backgrounds for ${ev.updated} of ${ev.total} games` : 'No sharper backgrounds were found online'); }
    else if (ev.type === 'close-ui') { stopAudio(); window.close(); }
    else if (ev.type === 'pad') { nativePad = true; if (ev.fg || document.hasFocus()) firePad(ev.key, 'native'); }
    else if (ev.type === 'capture') { ev.error ? toast('Screenshot failed: ' + ev.error, true) : toast('Screenshot saved'); if (!ev.error && screen === 'media' && mediaTab === 'captures' && !overlays.length) renderMedia(); }
    else if (ev.type === 'record') {
      if (ev.error) { setRecording(false); toast(ev.error, true); }
      else if (ev.on) { setRecording(true); toast('Recording started · ' + ev.encoder); }
      else { setRecording(false); toast('Recording saved'); }
    }
  };
}

(async function start() {
  wire();
  try { applyState(await api('/api/state')); }
  catch { document.body.innerHTML = '<p style="padding:6vh">Lumen could not reach its background service. Please restart it.</p>'; return; }
  applySettings();
  renderRow();
  if (info.running || info.stub) {
    // Reopened over a running game (overlay): no intro, no chime.
    const g = cfg.games.find(x => x.id === (info.running || info.stub));
    if (g) { endIntro(); gameActive = true; showLaunch(g, true); setRecording(!!info.recording); return; }
  }
  playStartup();
  startGlitter();
  $('#intro').addEventListener('click', () => { if (performance.now() - introStart > 900) endIntro(); });
  setTimeout(endIntro, cfg.settings.reduceMotion ? 1200 : 3000);
  setRecording(!!info.recording);
  defaultFocus();
})();

// ------------------------------------------------------------------ apps
async function openWhatsApp() {
  try { await api('/api/whatsapp', {}); toast('Opening WhatsApp…'); } catch (e) { toast(e.message, true); }
}
// Shows where the FPS pill will sit, using the same look as the real one.
let previewTimer;
function previewPill(pos) {
  const p = $('#fpsPreview');
  p.dataset.pos = pos;
  p.hidden = false;
  p.classList.remove('out');
  document.body.classList.add('previewing');
  clearTimeout(previewTimer);
  previewTimer = setTimeout(() => { p.classList.add('out'); previewTimer = setTimeout(() => { p.hidden = true; document.body.classList.remove('previewing'); }, 400); }, 2600);
}

// ------------------------------------------------------------- game hub
// Below each game: its performance, recommended settings for this PC, details,
// captures and actions. Reached by pressing down past the Play button,
// scrolling, or "Details & performance".
const lastSession = g => (g && g.sessions && g.sessions.length ? g.sessions[g.sessions.length - 1] : null);
const grade = s => s >= 90 ? 'Excellent' : s >= 75 ? 'Great' : s >= 60 ? 'Good' : s >= 40 ? 'Playable' : 'Struggling';
const gradeLevel = s => s >= 75 ? 3 : s >= 60 ? 2 : s >= 40 ? 1 : 0;
let hubFor = '';
function openHub(section) {
  const g = currentGame();
  if (!g || overlays.length) return;
  hubFor = g.id;
  renderHub(g);
  document.body.classList.add('hub');
  sfx('select');
  requestAnimationFrame(() => {
    const t = section && $(`#hub .hcard.${section}`);
    focusEl(t && t.matches('.f') ? t : (t && $('.f', t)) || $('#hub [data-h="play"]'));
  });
}
function closeHub(keepFocus) {
  document.body.classList.remove('hub');
  $('#hub').scrollTop = 0;
  if (!keepFocus) focusEl($('#btnPlay'));
}
// ------------------------------------------------- game page, PS5 style
// Short facts under the title: genre, developer, year.
function gameFacts(g) {
  const genre = (g.genres || '').split(',').map(x => x.trim()).filter(Boolean).slice(0, 2).join(', ');
  const year = (String(g.released || '').match(/\d{4}/) || [''])[0];
  return [genre, g.developer, year].filter(Boolean);
}
const fmtShort = s => { const m = Math.round((s || 0) / 60); return m < 60 ? m + 'm' : Math.floor(m / 60) + 'h' + (m % 60 ? ' ' + (m % 60) + 'm' : ''); };
// Pills beside Play, like "Played 4h" on the PS5.
function heroPills(g) {
  const pill = (icon, label, value, cls = '') => `<span class="hpill ${cls}">${icon}<span>${label}</span>${value !== '' ? `<b>${esc(String(value))}</b>` : ''}</span>`;
  const ls = lastSession(g);
  return (g.favorite ? pill(I.heartFill, 'Favourite', '', 'fav') : '') +
    (ls ? pill(I.gauge, 'Performance', ls.score) : '') +
    pill(I.clock, g.playSeconds ? 'Played' : 'Not played yet', g.playSeconds ? fmtShort(g.playSeconds) : '');
}
// The three cards along the bottom (like Trophies / Friends Who Play / Game Help).
function homeCards(g) {
  const ls = lastSession(g);
  const perf = ls
    ? `<span class="wsub">${Math.round(ls.avgFps)} FPS average · ${Math.round(ls.low1)} FPS 1% low</span><span class="wbar g${gradeLevel(ls.score)}"><i style="width:${ls.score}%"></i></span><span class="wfoot"><span>${esc(grade(ls.score))}</span><span>${ls.score}/100</span></span>`
    : `<span class="wsub">${cfg.settings.perfScore ? 'Play for a minute to get a score' : 'Scores are off in Settings'}</span>`;
  return `<button class="wcard f" data-w="perf"><span class="wicon">${I.gauge}</span><b>Performance</b>${perf}</button>
    <button class="wcard f" data-w="adv"><span class="wicon">${I.sliders}</span><b>Recommended settings</b><span class="wsub" data-fill="adv">Checking your PC…</span></button>
    <button class="wcard f" data-w="caps"><span class="wicon wthumbs" data-fill="thumbs">${I.gallery}</span><b>Captures</b><span class="wsub" data-fill="caps">Screenshots and clips from this game</span></button>`;
}
const advCache = new Map();
function getAdvice(g) {
  if (!advCache.has(g.id)) advCache.set(g.id, api('/api/games/advice', { id: g.id }).catch(e => { advCache.delete(g.id); throw e; }));
  return advCache.get(g.id);
}
let capCache = null, capCacheAt = 0;
function getCaptures() {
  if (!capCache || Date.now() - capCacheAt > 15000) { capCache = api('/api/captures').catch(() => []); capCacheAt = Date.now(); }
  return capCache;
}
function fillHomeCards(g) {
  const still = () => currentGame() && currentGame().id === g.id && !document.body.classList.contains('hub');
  getAdvice(g).then(adv => {
    const el = $('#cards [data-fill="adv"]');
    if (!still() || !el) return;
    el.innerHTML = `<i class="sdot g${Math.max(0, adv.level - 1)}"></i>${esc([adv.preset, adv.resolution, adv.upscaling].filter(Boolean).join(' · ') || adv.verdict)}`;
  }).catch(() => { const el = $('#cards [data-fill="adv"]'); if (el) el.textContent = 'Tuned for your PC'; });
  getCaptures().then(list => {
    const mine = list.filter(c => c.name.startsWith(hubCaptureName(g)));
    const sub = $('#cards [data-fill="caps"]'), th = $('#cards [data-fill="thumbs"]');
    if (!still() || !sub) return;
    const shots = mine.filter(c => c.kind === 'image').length, clips = mine.length - shots;
    sub.textContent = mine.length ? [shots && `${shots} screenshot${shots === 1 ? '' : 's'}`, clips && `${clips} clip${clips === 1 ? '' : 's'}`].filter(Boolean).join(' · ') : 'None yet. Ctrl+F11 takes a screenshot';
    const pics = mine.filter(c => c.kind === 'image').slice(0, 4);
    if (pics.length) { th.classList.add('has'); th.innerHTML = pics.map(c => `<img loading="lazy" src="${fileURL(c.path)}" alt="">`).join('') + (mine.length > 4 ? `<em>+${mine.length - 4}</em>` : ''); }
  });
}
function hubCaptureName(g) { return g.name.replace(/[\\/:*?"<>|]/g, '').trim() + ' - '; }
function renderHub(g) {
  const hub = $('#hub');
  const sess = g.sessions || [];
  const ls = lastSession(g);
  const ring = sc => { const c = 2 * Math.PI * 44; return `<svg class="ring g${gradeLevel(sc)}" viewBox="0 0 100 100"><circle cx="50" cy="50" r="44" class="bg"/><circle cx="50" cy="50" r="44" class="fg" stroke-dasharray="${c * sc / 100} ${c}"/></svg>`; };
  const head = (icon, title, right = '') => `<div class="hc-head">${icon}<h3>${title}</h3>${right ? `<span class="hc-right">${right}</span>` : ''}</div>`;
  const rows = list => `<div class="kv">${list.filter(r => r && r[1]).map(([k, v]) => `<div><span>${k}</span><b>${esc(String(v))}</b></div>`).join('')}</div>`;
  const perf = ls ? `
      <div class="perfhead"><div class="gauge">${ring(ls.score)}<b>${ls.score}</b></div>
        ${rows([['Average', Math.round(ls.avgFps) + ' FPS'], ['1% low', Math.round(ls.low1) + ' FPS'], ['Last session', ls.minutes + ' min · ' + fmtWhen(ls.at).toLowerCase()]])}</div>
      <div class="sessions">${sess.slice(-3).reverse().map(x => `<div><span>${esc(fmtWhen(x.at))}</span><span>${x.minutes} min</span><span>${Math.round(x.avgFps)} FPS</span><b class="g${gradeLevel(x.score)}">${x.score}</b></div>`).join('')}</div>`
    : `<p class="hc-empty">${!cfg.settings.perfScore ? 'Performance scores are off. Turn them on in Settings › Gaming.' : !info.presentMon ? 'To score your sessions, set up the frame-rate reader in Settings › Gaming, then play for at least a minute.' : 'Play for at least a minute and your session gets a score here.'}</p>`;
  hub.innerHTML = `
    <div class="hub-head"><span class="hub-cover" style="${coverStyle(g)}">${g.cover ? '' : `<span class="ini">${esc(initials(g.name))}</span>`}</span>
      <div class="ht"><h2>${esc(g.name)}</h2><p>${gameFacts(g).map(esc).join('<i class="sep"></i>') || 'Game'}</p></div>
      <div class="hub-acts"><button class="btn primary f" data-h="play">Play Game</button><button class="btn round f" data-h="fav" title="${g.favorite ? 'Remove from favourites' : 'Add to favourites'}">${g.favorite ? I.heartFill : I.heart}</button><button class="btn round f" data-h="more" title="Options">${I.dots}</button></div></div>
    <div class="hub-grid">
      <div class="hcol">
        <div class="hcard about f" tabindex="0">${head(I.info, 'About this game')}<p class="desc">${esc(g.description || 'No description yet. Choose Find game details in the options to search for it.')}</p>
          ${rows([['Genre', g.genres], ['Developer', g.developer], ['Released', g.released]])}</div>
        <div class="hcard activity f" tabindex="0">${head(I.clock, 'Your activity')}
          ${weekTotal(g) ? rows([['Play time', fmtPlay(g.playSeconds)], ['This week', fmtPlay(weekTotal(g))], ['Last played', fmtWhen(g.lastPlayed)]]) + weekBars(g) : rows([['Play time', fmtPlay(g.playSeconds)], ['Last played', fmtWhen(g.lastPlayed)], ['Sessions measured', sess.length || ''], ['Added', g.added ? fmtWhen(g.added) : '']])}</div>
      </div>
      <div class="hcol">
        <div class="hcard adv f" tabindex="0">${head(I.sliders, 'Recommended settings', '<span data-fill="verdict"></span>')}<div class="advbody"><p class="hc-empty">Checking your PC and the game's requirements…</p></div></div>
      </div>
      <div class="hcol">
        <div class="hcard perf f" tabindex="0">${head(I.gauge, 'Performance', ls ? `${ls.score} · ${esc(grade(ls.score))}` : '')}${perf}</div>
        <div class="hcard caps">${head(I.gallery, 'Captures', '<span data-fill="capcount"></span>')}<div class="capstrip"><p class="hc-empty">Loading…</p></div></div>
      </div>
    </div>`;
  hub.onclick = e => {
    const b = e.target.closest('[data-h]');
    if (!b) return;
    const a = b.dataset.h;
    if (a === 'play') { closeHub(); launch(g); }
    else if (a === 'more') gameMenu(g);
    else if (a === 'fav') toggleFavorite(g).then(ng => { if (ng && hubFor === g.id) { renderHub(ng); focusEl($('#hub [data-h="fav"]')); } });
    else if (a === 'open') api('/api/open', { url: b.dataset.url }).catch(err => toast(err.message, true));
    else if (a === 'cap') openCaptureFile(JSON.parse(b.dataset.cap));
  };
  // recommended settings
  getAdvice(g).then(adv => {
    if (hubFor !== g.id) return;
    const pc = adv.pc || {}, gpu = (pc.gpu && pc.gpu.name) || 'Unknown graphics';
    const links = adv.steamId ? `<div class="links"><button class="btn small f" data-h="open" data-url="https://www.pcgamingwiki.com/api/appid.php?appid=${adv.steamId}">${I.globe} PCGamingWiki</button><button class="btn small f" data-h="open" data-url="https://store.steampowered.com/app/${adv.steamId}">${I.globe} Steam page</button></div>` : '';
    $('[data-fill="verdict"]', hub).innerHTML = `<i class="sdot g${Math.max(0, adv.level - 1)}"></i>${esc(adv.verdict)}`;
    $('.adv .advbody', hub).innerHTML = rows([['Preset', adv.preset], ['Resolution', adv.resolution], ['Upscaling', adv.upscaling], ['Frame rate', adv.frameRate], ['Textures', adv.textures]]) +
      ((adv.notes || []).length ? `<div class="tips">${adv.notes.slice(0, 2).map(n => `<p>${I.info}<span>${esc(n)}</span></p>`).join('')}</div>` : '') +
      `<p class="hc-foot">Your PC: ${esc([gpu, pc.cpu, pc.ramGB ? pc.ramGB + ' GB RAM' : '', pc.screenW ? `${pc.screenW}×${pc.screenH}${pc.refreshHz ? ' ' + pc.refreshHz + ' Hz' : ''}` : ''].filter(Boolean).join(' · '))}${adv.recGPU || adv.minGPU ? `<br>The game asks for ${esc([adv.minGPU && adv.minGPU + ' (minimum)', adv.recGPU && adv.recGPU + ' (recommended)'].filter(Boolean).join(', '))}` : ''}<br>An estimate based on ${esc(adv.basis)}.</p>${links}`;
  }).catch(err => { if (hubFor === g.id) $('.adv .advbody', hub).innerHTML = `<p class="hc-empty">${esc(err.message)}</p>`; });
  // captures taken while playing this game
  getCaptures().then(list => {
    if (hubFor !== g.id) return;
    const all = list.filter(c => c.name.startsWith(hubCaptureName(g))), mine = all.slice(0, 4);
    $('[data-fill="capcount"]', hub).textContent = all.length ? String(all.length) : '';
    $('.caps .capstrip', hub).innerHTML = mine.length ? mine.map(c => `<button class="capthumb f" data-h="cap" data-cap='${esc(JSON.stringify(c))}'>${c.kind === 'image' ? `<img loading="lazy" src="${fileURL(c.path)}" alt="">` : `<span class="vid">${I.play}</span>`}<small>${fmtWhen(c.time)}</small></button>`).join('')
      : '<p class="hc-empty">Screenshots and recordings you take while playing (Ctrl+F11 / Ctrl+F12, or from the in-game overlay) show up here.</p>';
  });
}
// Adds or removes a game from favourites; resolves to the updated game.
async function toggleFavorite(g) {
  const on = !g.favorite;
  await updateGame(g, { favorite: on });
  toast(on ? `${g.name} added to favourites` : `${g.name} removed from favourites`);
  if (libRefresh) libRefresh();
  return cfg.games.find(x => x.id === g.id);
}
function openCaptureFile(c) {
  if (c.kind === 'video') return openPlayer([{ name: c.name, path: c.path }], 0);
  const o = openOverlay(`<img class="full" alt="" src="${fileURL(c.path)}"><div class="top">${esc(c.name)}</div>`, { cls: 'player', sticky: true, onKey: k => { if (k === 'Enter' || k === ' ') { o.close(); return true; } } });
  o.el.onclick = () => o.close();
}

// ----------------------------------------------------------- free music
// Public-domain music only (CC0 and Public Domain Mark), from Openverse.
const MOODS = [['Ambient', 'ambient'], ['Chill', 'chill'], ['Piano', 'piano'], ['Synth', 'synth'], ['Space', 'space ambient'], ['Lo-fi', 'lofi'], ['Orchestral', 'orchestral'], ['Calm', 'relaxing']];
let freeMusicHook = null; // set while the browser is open, so download progress shows in its rows
function openFreeMusic() {
  let results = [], playing = -1;
  const o = openOverlay(`<div class="dialog panel freemusic"><h2>Free background music</h2>
    <p>Only public-domain music is shown (CC0 and Public Domain Mark), from the Openverse catalogue, so nothing here is copyrighted. Covers and remixes of other people's songs are filtered out. Saving carries on in the background if you close this.</p>
    <div class="seg moods">${MOODS.map(([l, q], i) => `<button class="f ${i ? '' : 'on'}" data-q="${q}">${l}</button>`).join('')}</div>
    <div class="list scroll fmlist"></div></div>`, { cls: 'center', onClose: () => { freeMusicHook = null; previewAudio.pause(); previewAudio.removeAttribute('src'); audioUpdate(); } });
  const list = $('.fmlist', o.el);
  const stopPreview = () => { previewAudio.pause(); playing = -1; $$('[data-p]', list).forEach(b => { b.innerHTML = I.play; }); audioUpdate(); };
  // The buttons of one row: Save music → (saving…) → Use music / Delete music.
  function actions(t, i) {
    const j = dls.get(t.id);
    const path = t.saved || (j && j.state === 'done' && j.path);
    if (path) {
      const cur = cfg.settings.ambience === path, inList = cfg.settings.ambienceList.includes(path);
      return `<button class="btn small f ${cur ? 'on' : ''}" data-use="${i}">${cur ? I.note + ' Playing' : inList ? 'Play now' : 'Use music'}</button><button class="btn small f" data-del="${i}">Delete music</button>`;
    }
    if (j && j.state === 'downloading') {
      const pc = j.total > 0 ? Math.round(j.done / j.total * 100) : 0;
      return `<span class="saving" style="--p:${pc}%"><i></i><b>${j.total > 0 ? 'Saving ' + pc + '%' : 'Saving… ' + mb(j.done)}</b></span>`;
    }
    return `<button class="btn small f" data-save="${i}">${j && j.state === 'failed' ? 'Retry save' : I.plus + ' Save music'}</button>`;
  }
  function paintRow(i) {
    const row = $(`.fmrow[data-i="${i}"] .fmact`, list);
    if (!row) return;
    const had = row.contains(document.activeElement) ? document.activeElement.dataset : null;
    row.innerHTML = actions(results[i], i);
    if (had) focusEl($('.f', row) || $(`.fmrow[data-i="${i}"] [data-p]`, list));
  }
  freeMusicHook = job => { results.forEach((t, i) => { if (t.id === job.id) { if (job.state === 'done') t.saved = job.path; paintRow(i); } }); };
  let seq = 0;
  async function search(q) {
    const my = ++seq;
    $$('.moods button', o.el).forEach(b => b.classList.toggle('on', b.dataset.q === q));
    stopPreview();
    list.innerHTML = '<p class="muted" style="padding:2vh">Searching…</p>';
    let found;
    try { found = (await api('/api/music/free/search', { q })).results; }
    catch (e) {
      if (my !== seq) return;
      list.innerHTML = `<p class="muted" style="padding:2vh">${esc(e.message)}</p><button class="btn small f" data-retry="${esc(q)}">Try again</button>`;
      return;
    }
    if (my !== seq) return; // a newer search has started
    results = found;
    list.innerHTML = results.length ? results.map((t, i) => `<div class="fmrow" data-i="${i}"><button class="icon f" data-p="${i}" title="Preview">${I.play}</button>
      <span class="fmt"><b>${esc(t.title)}</b><small>${esc(t.creator || 'Unknown artist')}${t.seconds ? ' · ' + fmtTime(t.seconds) : ''} · <em>${esc(t.license)}</em>${t.source ? ' · ' + esc(t.source) : ''}</small></span>
      <span class="fmact">${actions(t, i)}</span></div>`).join('')
      : '<p class="muted" style="padding:2vh">Nothing public-domain was found for this mood. Try another.</p>';
  }
  $('.moods', o.el).addEventListener('click', e => { const b = e.target.closest('[data-q]'); if (b) search(b.dataset.q); });
  list.addEventListener('click', async e => {
    const b = e.target.closest('button');
    if (!b) return;
    const d = b.dataset;
    if (d.p !== undefined) {
      const i = +d.p;
      if (playing === i) return stopPreview();
      stopPreview();
      playing = i;
      b.innerHTML = I.pause;
      previewAudio.src = results[i].url;
      amb.pause();
      previewAudio.play().catch(() => { toast('This track could not be previewed', true); stopPreview(); });
      return;
    }
    if (d.retry !== undefined) return search(d.retry);
    if (d.save !== undefined) {
      const i = +d.save;
      try { const r = await api('/api/music/free/get', { id: results[i].id }); if (!dls.has(r.job.id) || dls.get(r.job.id).state !== 'downloading' || r.job.state !== 'downloading') onDownload(r.job); }
      catch (err) { toast(err.message, true); }
      return;
    }
    if (d.use !== undefined) {
      const i = +d.use, t = results[i], path = t.saved || dls.get(t.id)?.path;
      stopPreview();
      await useAmbience(path);
      results.forEach((_, k) => paintRow(k));
      return;
    }
    if (d.del !== undefined) {
      const i = +d.del, t = results[i];
      if (!await confirmBox('Delete “' + t.title + '”?', 'The file is removed from your PC and from your background playlist.', 'Delete')) return;
      try {
        applyState(await api('/api/music/free/delete', { id: t.id }));
        t.saved = ''; dls.delete(t.id); renderDl();
        mediaCache.audio = null;
        applySettings(); audioUpdate();
        paintRow(i);
        toast('Deleted “' + t.title + '”');
      } catch (err) { toast(err.message, true); }
    }
  });
  previewAudio.onended = stopPreview;
  search(MOODS[0][1]);
}
const mb = n => n < 1048576 ? Math.max(1, Math.round(n / 1024)) + ' KB' : (n / 1048576).toFixed(n < 10485760 ? 1 : 0) + ' MB';

// ------------------------------------------------------ background downloads
// Downloads run in Lumen itself, so they carry on when the browser is closed.
const dls = new Map();
function onDownload(job) {
  const prev = dls.get(job.id);
  // A late "started" answer must not undo a download that has already finished.
  if (prev && prev.state !== 'downloading' && job.state === 'downloading' && job.done <= prev.done && prev.state === 'done') return;
  dls.set(job.id, job);
  if (job.state === 'done' && (!prev || prev.state !== 'done')) {
    mediaCache.audio = null;
    refresh().catch(() => { }); // Lumen added the Free music folder to the music library
    notify('Download complete', job.title, I.note);
  } else if (job.state === 'failed' && (!prev || prev.state !== 'failed')) {
    notify('Download failed', job.title, I.note, job.error || '', true);
  }
  renderDl();
  if (freeMusicHook) freeMusicHook(job);
}
function renderDl() {
  const all = [...dls.values()], active = all.filter(j => j.state === 'downloading');
  const chip = $('#dlChip'), pop = $('#dlPop');
  if (!all.length) { chip.hidden = true; pop.innerHTML = ''; return; }
  const done = active.reduce((a, j) => a + j.done, 0), total = active.reduce((a, j) => a + (j.total > 0 ? j.total : 0), 0);
  const pc = active.length ? (total ? Math.round(done / total * 100) : 0) : 100;
  chip.hidden = false;
  chip.classList.toggle('idle', !active.length);
  chip.innerHTML = `<span class="dlring" style="--p:${pc}"><i>${I.dl}</i></span><span>${active.length ? (active.length > 1 ? active.length + ' downloads · ' : '') + pc + '%' : 'Downloads'}</span>`;
  chip.title = active.length ? 'Downloading' : 'Downloads';
  pop.innerHTML = '<div class="dropin"><h4>Downloads</h4>' + all.slice(0, 6).map(j => {
    const p = j.state === 'done' ? 100 : j.total > 0 ? Math.round(j.done / j.total * 100) : 0;
    const st = j.state === 'done' ? 'Saved' : j.state === 'failed' ? 'Failed' : j.total > 0 ? `${mb(j.done)} of ${mb(j.total)}` : mb(j.done);
    return `<div class="dlrow ${j.state}"><b>${esc(j.title)}</b><small>${esc(st)}</small><div class="bar"><i style="width:${p}%"></i></div></div>`;
  }).join('') + (active.length ? '' : '<button class="btn small f" id="dlClear">Clear list</button>') + '</div>';
}
$('#dlChip').onclick = () => openFreeMusic();
$('#dlPop').addEventListener('click', e => {
  if (e.target.id !== 'dlClear') return;
  const chip = $('#dlChip');
  // The pill shrinks into a small dot and sinks away, like a phone's camera island folding shut.
  chip.blur();
  chip.style.setProperty('--w', chip.offsetWidth + 'px');
  chip.classList.add('folding');
  const done = () => { chip.classList.remove('folding'); dls.clear(); renderDl(); };
  if (cfg.settings.reduceMotion) done(); else setTimeout(done, 720);
});
api('/api/downloads').then(r => r.jobs.forEach(j => dls.set(j.id, j))).then(renderDl).catch(() => { });

// PS5-style notification: a card that slides in at the top right.
function notify(title, sub, icon, detail, err) {
  if (gameActive) return;
  const n = document.createElement('div');
  n.className = 'note' + (err ? ' err' : '');
  n.innerHTML = `<div class="ic">${icon || I.note}</div><div class="tx"><b>${esc(sub)}</b><small>${esc(title)}</small></div>`;
  if (detail && err) n.title = detail;
  $('#notes').append(n);
  chime();
  setTimeout(() => { n.classList.add('out'); setTimeout(() => n.remove(), 450); }, err ? 8000 : 5500);
}

// Adds a track to the background playlist and plays it now.
async function useAmbience(path) {
  if (!path) return;
  try { applyState(await api('/api/state')); } catch { } // start from Lumen's latest settings
  const s = cfg.settings;
  if (!s.ambienceList.includes(path)) s.ambienceList.push(path);
  s.ambience = path;
  ambPaused = false;
  api('/api/settings', { settings: s }).catch(e => toast(e.message, true));
  applySettings(); audioUpdate();
  toast(s.ambienceList.length > 1 ? `Playing now · ${s.ambienceList.length} songs in your background playlist` : 'Now your background music');
}


// ---------------------------------------------------------------- play time this week
const dayKey = d => d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0');
function lastDays(n) { const out = []; for (let k = n - 1; k >= 0; k--) { const d = new Date(); d.setDate(d.getDate() - k); out.push(d); } return out; }
function weekTotal(g) { const pd = g.playDays || {}; return lastDays(7).reduce((a, d) => a + (pd[dayKey(d)] || 0), 0); }
function weekBars(g) {
  const pd = g.playDays || {}, days = lastDays(7), v = days.map(d => pd[dayKey(d)] || 0), max = Math.max(...v);
  if (!max) return '';
  return `<div class="week" title="Play time over the last 7 days">${days.map((d, i) => `<div><i style="height:${(Math.max(.08, v[i] / max) * 3.4).toFixed(2)}vh" class="${v[i] ? '' : 'none'}" title="${esc(fmtPlay(v[i]))}"></i><span>${d.toLocaleDateString([], { weekday: 'narrow' })}</span></div>`).join('')}</div>`;
}

// ---------------------------------------------------------------- battery
let batt = { pc: { has: false }, pads: [] };
const warnedPads = new Set();
let warnedPc = false;
async function pollBattery() {
  try { batt = await api('/api/battery'); } catch { return; }
  const el = $('#batt'), pc = batt.pc;
  el.hidden = !pc.has || (pc.charging && pc.percent >= 100);
  if (pc.has) {
    el.className = (pc.charging ? 'chg ' : '') + (pc.percent <= 15 && !pc.charging ? 'low' : '');
    el.innerHTML = battGlyph(pc.percent, pc.charging) + `<span>${pc.percent}%</span>`;
    el.parentElement.title = `Battery ${pc.percent}%${pc.charging ? ', charging' : ''} · Control Center`;
    if (pc.percent <= 15 && !pc.charging && !warnedPc) { warnedPc = true; notify('Battery', `Battery low · ${pc.percent}%`, battGlyph(pc.percent)); }
    if (pc.charging || pc.percent > 20) warnedPc = false;
  }
  for (const p of batt.pads) {
    const low = !p.wired && !p.unknown && p.level <= 1;
    if (low && !warnedPads.has(p.slot)) { warnedPads.add(p.slot); notify('Controller', `Controller ${p.slot} battery ${p.level ? 'low' : 'almost empty'}`, I.gamepad); }
    if (!low) warnedPads.delete(p.slot);
  }
  if (ccOverlay) renderCC();
}
function battGlyph(pct, chg) {
  const w = Math.max(1.5, Math.min(100, pct) / 100 * 13);
  return `<svg class="bg" viewBox="0 0 24 24"><rect x="3" y="7.5" width="16" height="9" rx="2"/><path d="M21 10.5v3"/><rect x="4.5" y="9" width="${w}" height="6" rx="1" fill="currentColor" stroke="none"/>${chg ? '<path d="M12.5 8.5 9.5 12.5h3l-1 3" stroke="#0b0d12" stroke-width="1.6"/>' : ''}</svg>`;
}
const padLevel = p => p.wired ? 'Wired' : p.unknown ? 'Connected' : ['Empty', 'Low', 'Medium', 'Full'][p.level] || '';

// ---------------------------------------------------------------- Control Center
// The PS button (or F2, or the clock) brings up a strip of quick controls along the bottom.
let ccOverlay = null;
function toggleCC() {
  if (ccOverlay) { ccOverlay.close(); return; }
  if (overlays.length) return; // something else is open; finish that first
  sfx('select');
  ccOverlay = openOverlay('<div class="cc"><div class="cc-cards"></div><div class="cc-acts"></div></div>', {
    cls: 'ccwrap',
    onKey: k => { if (k === 'Home' || k === 'F2') { ccOverlay && ccOverlay.close(); return true; } },
    onClose: () => { ccOverlay = null; },
  });
  renderCC(true);
  pollBattery();
}
function renderCC(first) {
  const o = ccOverlay;
  if (!o) return;
  const focusedKey = document.activeElement && document.activeElement.dataset ? document.activeElement.dataset.cc : '';
  // Now playing
  let np = null;
  if (mq.i >= 0) { const t = curTrack(), m = metaCache.get(t.path); np = { name: trackTitle(t), by: (m && m.artist) || 'Music', art: m && m.art, paused: music.paused, kind: 'Now playing' }; }
  else if (cfg.settings.ambience) np = { name: songName(cfg.settings.ambience), by: cfg.settings.ambienceList.length > 1 ? `Playlist · ${cfg.settings.ambienceList.length} songs` : '', paused: ambPaused || amb.paused, kind: 'Background music' };
  const npCard = np
    ? `<div class="cc-card ccnp"><div class="disc" style="${np.art ? `background-image:url('${fileURL(np.art)}')` : ''}">${np.art ? '' : I.note}</div>
        <div class="txt"><small>${esc(np.kind)}</small><b>${esc(np.name)}</b>${np.by ? `<em>${esc(np.by)}</em>` : ''}</div>
        <div class="ctl"><button class="btn round f" data-cc="prev" title="Previous">${I.prev}</button><button class="btn round f" data-cc="pp" title="${np.paused ? 'Play' : 'Pause'}">${np.paused ? I.play : I.pause}</button><button class="btn round f" data-cc="next" title="Next">${I.next}</button></div></div>`
    : `<div class="cc-card ccnp empty"><div class="disc">${I.note}</div><div class="txt"><small>Music</small><b>Nothing playing</b><em>Pick a song or a background track</em></div><div class="ctl"><button class="btn small f" data-cc="music">Open music</button></div></div>`;
  // Accessories and battery
  const pads = batt.pads.map(p => `<div class="acc"><span class="ai">${I.gamepad}</span><span class="an">Controller ${p.slot}</span><span class="lv l${p.wired || p.unknown ? 3 : p.level}">${p.wired || p.unknown ? '' : '<i></i><i></i><i></i>'}<small>${padLevel(p)}</small></span></div>`).join('');
  const pc = batt.pc.has ? `<div class="acc"><span class="ai">${I.laptop}</span><span class="an">This PC</span><span class="pct ${batt.pc.percent <= 15 && !batt.pc.charging ? 'low' : ''}">${battGlyph(batt.pc.percent, batt.pc.charging)}<small>${batt.pc.percent}%${batt.pc.charging ? ' · charging' : ''}</small></span></div>` : '';
  const accCard = `<div class="cc-card ccacc"><h4>Accessories</h4>${pads || pc ? pads + pc : '<p class="hc-empty">No controller connected</p>'}</div>`;
  // Downloads
  const all = [...dls.values()], active = all.filter(j => j.state === 'downloading');
  let dlCard = '';
  if (all.length) {
    const done = active.reduce((a, j) => a + j.done, 0), total = active.reduce((a, j) => a + (j.total > 0 ? j.total : 0), 0);
    const pc2 = active.length ? (total ? Math.round(done / total * 100) : 0) : 100;
    dlCard = `<button class="cc-card ccdl f" data-cc="dl"><h4>Downloads</h4><b>${active.length ? `${active.length} downloading · ${pc2}%` : `${all.filter(j => j.state === 'done').length} saved`}</b><div class="bar"><i style="width:${pc2}%"></i></div></button>`;
  }
  $('.cc-cards', o.el).innerHTML = npCard + accCard + dlCard;
  const acts = [
    ['search', I.search, 'Search'], ['shot', I.cam, 'Screenshot'], ['rec', I.rec, info.recording ? 'Stop recording' : 'Record'],
    ['media', I.film, 'Media'], ['lib', I.grid || I.gallery, 'Game Library'], ['stats', I.stats, 'Stats'], ['set', I.set, 'Settings'], ['power', I.power, 'Power'],
  ];
  $('.cc-acts', o.el).innerHTML = acts.map(([k, ic, l]) => `<button class="cc-act f ${k === 'rec' && info.recording ? 'live' : ''}" data-cc="${k}"><span>${ic}</span><small>${esc(l)}</small></button>`).join('');
  o.el.onclick = e => {
    if (e.target === o.el) return o.close();
    const b = e.target.closest('[data-cc]');
    if (b) ccAction(b.dataset.cc);
  };
  const keep = focusedKey && $(`[data-cc="${focusedKey}"]`, o.el);
  if (first || !keep) focusEl(first && np ? $('[data-cc="pp"]', o.el) : keep || $('.cc-act', o.el)); else focusEl(keep);
}
function ccAction(k) {
  const close = () => ccOverlay && ccOverlay.close();
  if (k === 'pp') { if (mq.i >= 0) music.paused ? music.play() : music.pause(); else { ambPaused = !ambPaused; audioUpdate(); } return setTimeout(renderCC, 60); }
  if (k === 'next' || k === 'prev') { if (mq.i >= 0) nextTrack(k === 'next' ? 1 : -1); else ambStep(k === 'next' ? 1 : -1); return setTimeout(renderCC, 120); }
  close();
  if (k === 'music') { switchScreen('media'); }
  else if (k === 'dl') openFreeMusic();
  else if (k === 'search') openSearch();
  else if (k === 'shot') setTimeout(() => api('/api/capture/screenshot', {}), 250); // let the strip close first
  else if (k === 'rec') $('#btnRec').click();
  else if (k === 'media') switchScreen('media');
  else if (k === 'lib') { switchScreen('games'); openLibrary(); }
  else if (k === 'stats') openStats();
  else if (k === 'set') openSettings();
  else if (k === 'power') $('#btnPower').click();
}

// ---------------------------------------------------------------- search
// One box for everything: games, songs and videos, plus a few handy places.
async function openSearch() {
  if (ccOverlay) ccOverlay.close();
  const o = openOverlay(`<div class="search panel"><div class="sbox">${I.search}<input type="text" class="f" data-auto placeholder="Search games, music and videos" spellcheck="false"></div><div class="sres scroll"></div></div>`, { cls: 'center top' });
  const input = $('input', o.el), res = $('.sres', o.el);
  let audio = mediaCache.audio, video = mediaCache.video;
  const places = [
    ['Settings', 'settings options preferences', I.set, () => openSettings()],
    ['Game Library', 'library all games favourites favorites genre', I.gallery, () => { switchScreen('games'); openLibrary(); }],
    ['Free music', 'free music download songs browse', I.dl, () => openFreeMusic()],
    ['Captures', 'captures screenshots recordings clips', I.cam, () => { mediaTab = 'captures'; switchScreen('media'); }],
    ['Control Center', 'control center battery controller quick', I.gamepad, () => toggleCC()],
    ['Your stats', 'stats statistics play time hours most played year', I.stats, () => openStats()],
    ['Find store games', 'steam epic gog import store install add games', I.store, () => openStoreImport()],
  ];
  const norm = x => (x || '').toLowerCase();
  const score = (name, q) => { const n = norm(name); if (n.startsWith(q)) return 3; if (n.split(/[\s\-_.]+/).some(w => w.startsWith(q))) return 2; return n.includes(q) ? 1 : 0; };
  let actions = [];
  const render = () => {
    const q = norm(input.value.trim());
    actions = [];
    const group = (title, items) => {
      if (!items.length) return '';
      return `<h4>${esc(title)}</h4>` + items.map(it => { actions.push(it.go); return `<button class="sitem f" data-a="${actions.length - 1}"><span class="sart" style="${it.style || ''}">${it.style && it.cover ? '' : it.icon}</span><span class="st"><b>${esc(it.name)}</b><small>${esc(it.sub || '')}</small></span></button>`; }).join('');
    };
    let html = '';
    if (!q) {
      const recent = cfg.games.filter(g => g.lastPlayed).sort(byRecent).slice(0, 5);
      html += group('Recently played', recent.map(g => ({ name: g.name, sub: fmtWhen(g.lastPlayed), style: coverStyle(g), cover: !!g.cover, icon: `<span class="ini">${esc(initials(g.name))}</span>`, go: () => showGame(g) })));
      html += group('Go to', places.map(([n, , ic, go]) => ({ name: n, icon: ic, go })));
    } else {
      const rank = (list, key) => list.map(x => [x, score(key(x), q)]).filter(x => x[1]).sort((a, b) => b[1] - a[1]).map(x => x[0]);
      html += group('Games', rank(cfg.games, g => g.name + ' ' + (g.genres || '') + ' ' + (g.developer || '')).slice(0, 6).map(g => ({ name: g.name, sub: [g.genres, g.playSeconds ? fmtPlay(g.playSeconds) + ' played' : ''].filter(Boolean).join(' · '), style: coverStyle(g), cover: !!g.cover, icon: `<span class="ini">${esc(initials(g.name))}</span>`, go: () => showGame(g) })));
      html += group('Music', rank(audio || [], t => trackTitle(t) + ' ' + trackArtist(t)).slice(0, 6).map(t => ({ name: trackTitle(t), sub: trackArtist(t), icon: I.note, go: () => playTrack([t], 0) })));
      html += group('Videos', rank(video || [], v => v.name).slice(0, 4).map(v => ({ name: v.name, sub: v.folder, icon: I.film, go: () => openPlayer([v], 0) })));
      html += group('Go to', places.filter(p => score(p[0] + ' ' + p[1], q)).map(([n, , ic, go]) => ({ name: n, icon: ic, go })));
      if (!html) html = `<p class="lempty">Nothing matches “${esc(input.value.trim())}”.</p>`;
    }
    res.innerHTML = html;
  };
  input.addEventListener('input', render);
  input.addEventListener('keydown', e => { if (e.key === 'Enter') { const f = $('.sitem', res); if (f) { e.preventDefault(); f.click(); } } });
  res.addEventListener('click', e => { const b = e.target.closest('.sitem'); if (!b) return; const go = actions[+b.dataset.a]; o.close(); go(); });
  render();
  focusEl(input);
  // Songs and videos load in the background the first time.
  if (!audio || !video) {
    [audio, video] = await Promise.all([audio || api('/api/media?kind=audio').catch(() => []), video || api('/api/media?kind=video').catch(() => [])]);
    mediaCache.audio = mediaCache.audio || audio; mediaCache.video = mediaCache.video || video;
    if (!o.closed && input.value.trim()) render();
  }
}
function showGame(g) {
  switchScreen('games');
  pinId = selId = g.id;
  renderRow();
  const t = $('#track .tile.sel');
  if (t) focusEl(t);
}

// ---------------------------------------------------------------- 2.0: store import
// Steam, Epic Games and GOG games already on this PC, ready to bring in.
const STORE_NAMES = { steam: 'Steam', epic: 'Epic Games', gog: 'GOG' };
async function openStoreImport() {
  if (ccOverlay) ccOverlay.close();
  const o = openOverlay(`<div class="dialog panel stores"><h2>Games from your stores</h2>
    <p class="sub">Looking for games installed with Steam, Epic Games and GOG…</p>
    <div class="slist scroll"><div class="spin"></div></div>
    <div class="row end"><button class="btn f sall" hidden>Select all</button><button class="btn primary f simport" disabled>Add to library</button></div></div>`, { cls: 'center' });
  const list = $('.slist', o.el), sub = $('.sub', o.el), btn = $('.simport', o.el), all = $('.sall', o.el);
  let games = [];
  try { games = (await api('/api/stores')).games || []; } catch (e) { sub.textContent = e.message; list.innerHTML = ''; return; }
  if (o.closed) return;
  const fresh = games.filter(g => !g.inLibrary);
  const chosen = new Set(fresh.map(g => g.store + ':' + g.storeId));
  if (!games.length) {
    sub.textContent = 'No games from Steam, Epic Games or GOG were found on this PC.';
    list.innerHTML = `<p class="lempty">If your games live somewhere else, use <b>Scan a folder</b> in Settings to add them.</p>`;
    focusEl($('.btn', o.el)); return;
  }
  sub.textContent = fresh.length ? `Found ${games.length} game${games.length > 1 ? 's' : ''}. ${fresh.length} ${fresh.length > 1 ? 'are' : 'is'} not in your library yet.` : 'Every game Lumen found is already in your library.';
  const render = () => {
    const by = {};
    games.forEach(g => (by[g.store] = by[g.store] || []).push(g));
    list.innerHTML = Object.keys(STORE_NAMES).filter(k => by[k]).map(k => `<h4>${STORE_NAMES[k]} <em>${by[k].length}</em></h4>` +
      by[k].map(g => {
        const key = g.store + ':' + g.storeId, on = chosen.has(key);
        return `<button class="sgame f ${g.inLibrary ? 'have' : on ? 'on' : ''}" data-key="${esc(key)}" ${g.inLibrary ? 'aria-disabled="true"' : ''}>
          <span class="box">${g.inLibrary ? '' : on ? I.check : ''}</span>
          <span class="st"><b>${esc(g.name)}</b><small>${esc(g.inLibrary ? 'Already in your library' : g.dir)}</small></span>
          <span class="badge ${g.store}">${STORE_NAMES[g.store]}</span></button>`;
      }).join('')).join('');
    btn.disabled = !chosen.size;
    btn.textContent = chosen.size ? `Add ${chosen.size} game${chosen.size > 1 ? 's' : ''}` : 'Add to library';
    all.hidden = !fresh.length;
    all.textContent = chosen.size === fresh.length ? 'Select none' : 'Select all';
  };
  render();
  focusEl($('.sgame:not(.have)', list) || btn);
  list.addEventListener('click', e => {
    const b = e.target.closest('.sgame');
    if (!b || b.classList.contains('have')) return;
    const k = b.dataset.key;
    chosen.has(k) ? chosen.delete(k) : chosen.add(k);
    render(); sfx('select');
    focusEl($(`.sgame[data-key="${CSS.escape(k)}"]`, list));
  });
  all.onclick = () => { if (chosen.size === fresh.length) chosen.clear(); else fresh.forEach(g => chosen.add(g.store + ':' + g.storeId)); render(); };
  btn.onclick = async () => {
    btn.disabled = true; btn.textContent = 'Adding…';
    try {
      const st = await api('/api/stores/import', { keys: [...chosen] });
      applyState(st); selId = null; renderRow();
      o.close();
      notify('Game Library', `Added ${st.added} game${st.added === 1 ? '' : 's'}`, I.store);
      if (st.added && cfg.settings.onlineInfo) toast('Fetching artwork and details in the background…');
      defaultFocus();
    } catch (e) { toast(e.message, true); render(); }
  };
}

// ---------------------------------------------------------------- 2.0: stats
// Your play time across the whole library, the way a console's profile shows it.
function openStats() {
  if (ccOverlay) ccOverlay.close();
  const games = cfg.games.slice();
  const total = games.reduce((a, g) => a + (g.playSeconds || 0), 0);
  const played = games.filter(g => g.playSeconds > 0);
  const now = new Date();
  const monthKey = d => d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0');
  const months = [];
  for (let k = 11; k >= 0; k--) { const d = new Date(now.getFullYear(), now.getMonth() - k, 1); months.push({ key: monthKey(d), label: d.toLocaleDateString([], { month: 'short' }), secs: 0 }); }
  const mi = Object.fromEntries(months.map((m, i) => [m.key, i]));
  const dayTotals = {};
  games.forEach(g => Object.entries(g.playDays || {}).forEach(([day, s]) => {
    const i = mi[day.slice(0, 7)]; if (i !== undefined) months[i].secs += s;
    dayTotals[day] = (dayTotals[day] || 0) + s;
  }));
  const thisMonth = months[11].secs;
  const week = lastDays(7).reduce((a, d) => a + (dayTotals[dayKey(d)] || 0), 0);
  // longest run of days with any play
  let streak = 0, run = 0;
  for (let k = 365; k >= 0; k--) { const d = new Date(); d.setDate(d.getDate() - k); if (dayTotals[dayKey(d)]) { run++; streak = Math.max(streak, run); } else run = 0; }
  const top = played.sort((a, b) => b.playSeconds - a.playSeconds).slice(0, 5);
  const topMax = top.length ? top[0].playSeconds : 1;
  const genres = {};
  games.forEach(g => { if (!g.playSeconds) return; (g.genres || '').split(',').map(x => x.trim()).filter(Boolean).slice(0, 2).forEach(x => genres[x] = (genres[x] || 0) + g.playSeconds); });
  const gtop = Object.entries(genres).sort((a, b) => b[1] - a[1]).slice(0, 5), gmax = gtop.length ? gtop[0][1] : 1;
  const sessions = games.flatMap(g => g.sessions || []);
  const avgScore = sessions.length ? Math.round(sessions.reduce((a, s) => a + s.score, 0) / sessions.length) : 0;
  const mmax = Math.max(1, ...months.map(m => m.secs));
  const hours = s => s >= 3600 ? (s / 3600).toFixed(s >= 36000 ? 0 : 1) + ' h' : Math.round(s / 60) + ' min';
  const o = openOverlay(`<div class="statsp panel"><div class="sh"><h2>Your stats</h2><span>${games.length} game${games.length === 1 ? '' : 's'} in your library</span></div>
    <div class="kpis">
      <div class="kpi"><small>Total play time</small><b>${total ? hours(total) : '0 h'}</b><em>across ${played.length} game${played.length === 1 ? '' : 's'}</em></div>
      <div class="kpi"><small>This month</small><b>${hours(thisMonth)}</b><em>${hours(week)} in the last 7 days</em></div>
      <div class="kpi"><small>Longest streak</small><b>${streak} day${streak === 1 ? '' : 's'}</b><em>playing every day</em></div>
      <div class="kpi"><small>Average performance</small><b>${avgScore || '–'}</b><em>${sessions.length ? `over ${sessions.length} measured session${sessions.length === 1 ? '' : 's'}` : 'play a game to measure'}</em></div>
    </div>
    <div class="sgrid">
      <div class="hcard f scard" tabindex="0"><div class="hc-head"><span>Play time by month</span></div>
        <div class="months">${months.map(m => `<div title="${esc(m.label)}: ${esc(m.secs ? hours(m.secs) : 'no play')}"><i style="height:${m.secs ? Math.max(4, m.secs / mmax * 100) : 2}%" class="${m.secs ? '' : 'none'}"></i><span>${esc(m.label)}</span></div>`).join('')}</div>
        ${months.every(m => !m.secs) ? '<p class="hc-empty">Monthly play time starts filling in as you play.</p>' : ''}</div>
      <div class="hcard f scard" tabindex="0"><div class="hc-head"><span>Most played</span></div>
        ${top.length ? `<div class="topg">${top.map((g, i) => `<button class="tg f" data-id="${esc(g.id)}"><span class="tn">${i + 1}</span><span class="tc" style="${coverStyle(g)}">${g.cover ? '' : esc(initials(g.name))}</span><span class="tt"><b>${esc(g.name)}</b><span class="tb"><i style="width:${Math.max(3, g.playSeconds / topMax * 100)}%"></i></span></span><em>${hours(g.playSeconds)}</em></button>`).join('')}</div>` : '<p class="hc-empty">Play a game and it shows up here.</p>'}</div>
      <div class="hcard f scard" tabindex="0"><div class="hc-head"><span>Favourite genres</span></div>
        ${gtop.length ? `<div class="gen">${gtop.map(([n, s]) => `<div><span>${esc(n)}</span><span class="tb"><i style="width:${Math.max(4, s / gmax * 100)}%"></i></span><em>${hours(s)}</em></div>`).join('')}</div>` : '<p class="hc-empty">Genres appear once games have details and play time.</p>'}</div>
    </div></div>`, { cls: 'center' });
  o.el.addEventListener('click', e => {
    const t = e.target.closest('.tg');
    if (!t) return;
    const g = cfg.games.find(x => x.id === t.dataset.id);
    if (g) { o.close(); showGame(g); }
  });
  focusEl($('.tg', o.el) || $('.scard', o.el));
}

// ---------------------------------------------------------------- 2.0: updates
function onUpdateAvailable(ev) {
  updInfo = { version: ev.version, url: ev.url, newer: true };
  updState = `Lumen ${ev.version} is available · you have ${info.version}`;
  notify('Update available', `Lumen ${ev.version} is out · Settings › About`, I.update);
}
