'use strict';
// LED Control page: strips, colours, effects, finder and settings. No libraries.
const $ = (s, el = document) => el.querySelector(s);
const PALETTE = ['#ffb46b', '#ffffff', '#ff1f1f', '#ff7a00', '#22ff44', '#00e1ff', '#1f4bff', '#8a2cff', '#ff2d9a'];
let S = null;            // last /api/state
const hold = {};         // strip id -> time until which local changes win over polling
const tabs = {};         // strip id -> 'color' | 'effect'
const cards = {};        // strip id -> card element
const lanes = {};        // strip id + kind -> {busy, next}

// ---------- api ----------
async function api(path, body) {
  const opt = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-LED': '1' }, body: JSON.stringify(body) };
  const r = await fetch(path, opt);
  let j = {};
  try { j = await r.json(); } catch (e) { /* not json */ }
  if (r.status === 401 && j.error === 'login') { showLogin(); throw new Error('login'); }
  if (!r.ok) {
    const first = j.errors && Object.values(j.errors)[0];
    throw new Error(j.error || first || 'Something went wrong (' + r.status + ')');
  }
  return j;
}

let toastTimer;
function toast(msg) {
  const t = $('#toast');
  t.textContent = msg;
  t.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove('show'), 3200);
}

// One request in flight per strip and kind; while it runs only the newest value waits.
function send(id, kind, payload) {
  const k = id + '|' + kind;
  const lane = lanes[k] || (lanes[k] = { busy: false, next: null });
  lane.next = payload;
  if (!lane.busy) pump(id, lane);
}
async function pump(id, lane) {
  lane.busy = true;
  while (lane.next) {
    const p = lane.next;
    lane.next = null;
    try { await api('/api/strips/' + id + '/set', p); }
    catch (e) { if (e.message !== 'login') toast(e.message); }
  }
  lane.busy = false;
  load();
}

function strip(id) { return S && S.strips.find(s => s.id === id); }

// Change the look at once, send in the background.
function change(id, kind, payload) {
  const ids = id === 'all' ? S.strips.map(s => s.id) : [id];
  for (const sid of ids) {
    const st = strip(sid);
    if (!st) continue;
    const s = st.state;
    if (payload.color) { s.color = payload.color; s.mode = 'color'; }
    if (payload.effect !== undefined) { s.effect = payload.effect; s.mode = 'effect'; }
    if (payload.speed !== undefined) s.speed = payload.speed;
    if (payload.brightness !== undefined) s.brightness = payload.brightness;
    if (payload.on !== undefined) s.on = payload.on;
    else if (payload.color || payload.effect !== undefined || payload.brightness !== undefined) s.on = true;
    hold[sid] = Date.now() + 2500;
    updateCard(st);
  }
  glow();
  send(id, kind, payload);
}

// ---------- state ----------
let loading = false;
async function load() {
  if (loading) return;
  loading = true;
  try {
    const next = await api('/api/state');
    if (S) { // keep what the user just changed
      for (const st of next.strips) {
        const old = strip(st.id);
        if (old && hold[st.id] > Date.now()) st.state = old.state;
      }
    }
    S = next;
    render();
  } catch (e) {
    if (e.message !== 'login' && S) notice('Lost contact with LED Control on the PC. Is it still running?');
  } finally { loading = false; }
}

function notice(msg) {
  const n = $('#notice');
  n.hidden = !msg;
  n.textContent = msg || '';
}

function render() {
  $('#loginView').hidden = true;
  $('#app').hidden = false;
  notice(S.bluetooth.ok ? '' : 'Bluetooth: ' + S.bluetooth.error + '. Check that Bluetooth is switched on in Windows settings.');
  const n = S.strips.length;
  $('#emptyCard').hidden = n > 0;
  $('#allCard').hidden = n < 2;
  const box = $('#strips');
  const seen = new Set();
  for (const st of S.strips) {
    seen.add(st.id);
    if (!cards[st.id]) { cards[st.id] = makeCard(st.id); }
    box.appendChild(cards[st.id]); // keeps order
    updateCard(st);
  }
  for (const id of Object.keys(cards)) if (!seen.has(id)) { cards[id].remove(); delete cards[id]; }
  glow();
  if ($('#finder').open) renderFinder();
  if ($('#settings').open) renderSettings(false);
}

function glow() {
  const lit = S.strips.filter(s => s.state.on).map(s => s.state.mode === 'effect' ? '#9a7bff' : s.state.color);
  const g = $('#glow').style;
  g.setProperty('--g1', lit[0] ? hexA(lit[0], .24) : 'rgba(80,110,255,.12)');
  g.setProperty('--g2', lit[1] || lit[0] ? hexA(lit[1] || lit[0], .14) : 'rgba(255,80,160,.06)');
}
function hexA(h, a) {
  const n = parseInt(h.slice(1), 16);
  return 'rgba(' + (n >> 16 & 255) + ',' + (n >> 8 & 255) + ',' + (n & 255) + ',' + a + ')';
}
function shown(h) { return h.toLowerCase() === '#000000' ? '#333' : h; }

// ---------- strip cards ----------
function swatches(box, onPick) {
  for (const c of PALETTE) {
    const b = document.createElement('button');
    b.className = 'sw';
    b.style.setProperty('--s', c);
    b.dataset.c = c;
    b.setAttribute('aria-label', 'Colour ' + c);
    b.addEventListener('click', () => onPick(c));
    box.appendChild(b);
  }
  const cu = document.createElement('label');
  cu.className = 'sw custom';
  cu.setAttribute('aria-label', 'Pick any colour');
  cu.innerHTML = '<span></span><input type="color" value="#ff8800">';
  const inp = cu.querySelector('input');
  inp.addEventListener('input', () => { cu.style.setProperty('--s', inp.value); onPick(inp.value); });
  box.appendChild(cu);
}

function fillRange(r) { r.style.setProperty('--p', ((r.value - r.min) / (r.max - r.min) * 100) + '%'); }

function makeCard(id) {
  const el = $('#stripTpl').content.firstElementChild.cloneNode(true);
  el.dataset.id = id;
  tabs[id] = tabs[id] || null;
  el.querySelector('.power-btn').addEventListener('click', () => {
    const st = strip(id);
    if (st) change(id, 'power', { on: !st.state.on });
  });
  el.querySelector('.status').addEventListener('click', () => retry(id));
  el.querySelector('.fix').addEventListener('click', () => openWizard(id));
  const br = el.querySelector('.bright');
  br.addEventListener('input', () => {
    fillRange(br);
    el.querySelector('.bright-val').textContent = br.value + '%';
    change(id, 'bright', { brightness: +br.value });
  });
  const sp = el.querySelector('.speed');
  sp.addEventListener('input', () => {
    fillRange(sp);
    el.querySelector('.speed-val').textContent = sp.value + '%';
    change(id, 'speed', { speed: +sp.value });
  });
  for (const b of el.querySelectorAll('.seg-btn')) {
    b.addEventListener('click', () => { tabs[id] = b.dataset.tab; updateCard(strip(id)); });
  }
  swatches(el.querySelector('.tab-color .swatches'), c => change(id, 'color', { color: c }));
  return el;
}

function updateCard(st) {
  const el = cards[st.id];
  if (!el) return;
  const s = st.state;
  const col = s.mode === 'effect' ? '#b9a6ff' : shown(s.color);
  el.style.setProperty('--c', col);
  el.classList.toggle('lit', s.on);
  el.classList.toggle('off', !s.on);
  el.querySelector('.name').textContent = st.name;
  el.querySelector('.power-btn').classList.toggle('lit', s.on);
  el.querySelector('.power-btn').setAttribute('aria-pressed', s.on);
  const dot = el.querySelector('.dot');
  const txt = el.querySelector('.status-text');
  if (st.connecting) { dot.className = 'dot wait'; txt.textContent = 'Connecting…'; }
  else if (st.online) { dot.className = 'dot ok'; txt.textContent = 'Connected'; }
  else if (st.error) { dot.className = 'dot bad'; txt.textContent = short(st.error) + ' · tap to retry'; }
  else { dot.className = 'dot'; txt.textContent = 'Not connected · tap to connect'; }

  const br = el.querySelector('.bright');
  if (document.activeElement !== br) { br.value = s.brightness; fillRange(br); el.querySelector('.bright-val').textContent = s.brightness + '%'; }
  const sp = el.querySelector('.speed');
  if (document.activeElement !== sp) { sp.value = s.speed; fillRange(sp); el.querySelector('.speed-val').textContent = s.speed + '%'; }

  const tab = tabs[st.id] || (s.mode === 'effect' ? 'effect' : 'color');
  for (const b of el.querySelectorAll('.seg-btn')) { b.classList.toggle('on', b.dataset.tab === tab); b.setAttribute('aria-selected', b.dataset.tab === tab); }
  el.querySelector('.tab-color').hidden = tab !== 'color';
  el.querySelector('.tab-effect').hidden = tab !== 'effect';

  for (const b of el.querySelectorAll('.tab-color .sw[data-c]')) b.classList.toggle('sel', s.mode === 'color' && b.dataset.c === s.color.toLowerCase());
  const chips = el.querySelector('.chips');
  const sig = st.effects.map(e => e.code).join(',');
  if (chips.dataset.sig !== sig) {
    chips.dataset.sig = sig;
    chips.textContent = '';
    for (const e of st.effects) {
      const b = document.createElement('button');
      b.className = 'chip';
      b.textContent = e.label;
      b.dataset.code = e.code;
      b.addEventListener('click', () => change(st.id, 'effect', { effect: e.code }));
      chips.appendChild(b);
    }
  }
  for (const b of chips.children) b.classList.toggle('sel', s.mode === 'effect' && +b.dataset.code === s.effect);
}

function short(msg) { return msg.length > 60 ? msg.slice(0, 57) + '…' : msg; }

async function retry(id) {
  const st = strip(id);
  if (!st || st.online) return;
  st.connecting = true;
  updateCard(st);
  try { await api('/api/strips/' + id + '/connect', {}); toast(st.name + ' is connected'); }
  catch (e) { if (e.message !== 'login') toast(e.message); }
  load();
}

// ---------- all lights ----------
function initAll() {
  for (const b of document.querySelectorAll('[data-all-power]')) {
    b.addEventListener('click', () => change('all', 'power', { on: b.dataset.allPower === '1' }));
  }
  swatches($('#allSwatches'), c => change('all', 'color', { color: c }));
}

// ---------- finder ----------
let scanStarted = 0, scanPoll = null;
async function openFinder() {
  $('#settings').close();
  const d = $('#finder');
  if (!d.open) d.showModal();
  startScan();
}
async function startScan() {
  $('#rescanBtn').hidden = true;
  try { await api('/api/scan', {}); } catch (e) { if (e.message !== 'login') toast(e.message); return; }
  scanStarted = Date.now();
  clearInterval(scanPoll);
  scanPoll = setInterval(() => { if (!$('#finder').open) { clearInterval(scanPoll); return; } load(); }, 800);
  load();
}
function bars(rssi) {
  const n = rssi > -60 ? 4 : rssi > -70 ? 3 : rssi > -80 ? 2 : 1;
  return '<span class="bars" aria-label="Signal ' + n + ' of 4">' + [1, 2, 3, 4].map(i => '<i class="' + (i <= n ? 'on' : '') + '"></i>').join('') + '</span>';
}
function renderFinder() {
  const sc = S.scan;
  const pct = sc.running ? Math.min(100, (Date.now() - scanStarted) / 100) : 100;
  $('#scanFill').style.width = pct + '%';
  const led = sc.devices.filter(d => d.led), other = sc.devices.filter(d => !d.led);
  if (!sc.running) clearInterval(scanPoll);
  $('#rescanBtn').hidden = sc.running;
  $('#scanHint').textContent = sc.error ? 'Bluetooth: ' + sc.error
    : sc.running ? (led.length ? 'Found ' + led.length + ' so far. Still listening…' : 'Listening for Bluetooth devices nearby…')
      : led.length ? 'Tap Add, then watch which strip blinks.'
        : 'No LED strips heard. Check that they have power, close Lotus Lantern on your phone (and turn its Bluetooth off for a moment), then search again.';
  fillDevs($('#foundLed'), led);
  $('#othersBox').hidden = other.length === 0;
  $('#othersCount').textContent = other.length;
  fillDevs($('#foundOther'), other);
}
function fillDevs(box, list) {
  const sig = list.map(d => d.addr + d.added + d.name + Math.round(d.rssi / 6)).join('|');
  if (box.dataset.sig === sig) return;
  box.dataset.sig = sig;
  box.textContent = '';
  for (const d of list) {
    const row = document.createElement('div');
    row.className = 'dev';
    row.innerHTML = '<div class="meta"><b></b><small></small></div>' + bars(d.rssi);
    row.querySelector('b').textContent = d.name || 'Unnamed device';
    row.querySelector('small').textContent = d.addr;
    const b = document.createElement('button');
    if (d.added) { b.className = 'ghost'; b.textContent = 'Added ✓'; b.disabled = true; }
    else {
      b.className = d.led ? 'primary small' : 'ghost';
      b.textContent = 'Add';
      b.addEventListener('click', () => addStrip(d, b));
    }
    row.appendChild(b);
    box.appendChild(row);
  }
}
async function addStrip(d, btn) {
  btn.disabled = true;
  btn.textContent = 'Adding…';
  try {
    const st = await api('/api/strips', { addr: d.addr, advName: d.name, name: '' });
    toast(st.name + ' added. Watch it blink: rename it in Settings.');
    await load();
    api('/api/strips/' + st.id + '/identify', {}).catch(e => toast(e.message));
  } catch (e) {
    if (e.message !== 'login') toast(e.message);
    btn.disabled = false;
    btn.textContent = 'Add';
  }
}

// ---------- settings ----------
function renderSettings(full) {
  const box = $('#setStrips');
  if (full || box.dataset.sig !== S.strips.map(s => s.id).join()) {
    box.dataset.sig = S.strips.map(s => s.id).join();
    box.textContent = '';
    if (!S.strips.length) box.innerHTML = '<p class="hint">No strips yet.</p>';
    for (const st of S.strips) box.appendChild(settingsRow(st));
  }
  $('#localOnly').hidden = !S.local;
  $('#remoteOnly').hidden = S.local;
  if (S.local) {
    const urls = $('#urls');
    urls.textContent = '';
    for (const u of S.urls || []) {
      const a = document.createElement('a');
      a.href = u; a.textContent = u; a.target = '_blank'; a.rel = 'noopener';
      urls.appendChild(a);
    }
    if (!(S.urls || []).length) urls.innerHTML = '<p class="hint">This PC has no home-network address right now.</p>';
    const ip = (S.urls && S.urls[0] || 'http://<PC address>:4820').replace(/^http:\/\//, '').replace(/:\d+$/, '');
    $('#remoteHint').textContent = !S.remote.port ? 'Remote access is turned off.'
      : (S.remote.password ? 'Password is set. ' : 'Set a password first. ')
      + 'Then point a Cloudflare Tunnel hostname (e.g. on your Umbrel) at http://' + ip + ':' + S.remote.port + ' and open that address from anywhere.';
    $('#autoBox').hidden = !(S.autostart && S.autostart.supported);
    if (S.autostart) $('#autoChk').checked = S.autostart.on;
  }
  $('#foot').textContent = 'LED Control ' + S.version + ' · Bluetooth ' + (S.bluetooth.ok ? 'ready' : 'not available');
}
function settingsRow(st) {
  const row = document.createElement('div');
  row.className = 'set-strip';
  row.innerHTML = '<input type="text" maxlength="40" aria-label="Name"><select aria-label="Protocol"></select>' +
    '<small></small><div class="row four"><button class="ghost find">Find protocol</button><button class="ghost blink">Blink</button>' +
    '<button class="ghost info">Details</button><button class="ghost danger rm">Remove</button></div>';
  row.querySelector('.find').addEventListener('click', () => openWizard(st.id));
  row.querySelector('.info').addEventListener('click', () => openDetails(st.id));
  const name = row.querySelector('input');
  name.value = st.name;
  const saveName = async () => {
    const v = name.value.trim();
    if (!v || v === st.name) return;
    try { await api('/api/strips/' + st.id, { name: v }); toast('Saved'); load(); } catch (e) { toast(e.message); }
  };
  name.addEventListener('change', saveName);
  name.addEventListener('keydown', e => { if (e.key === 'Enter') name.blur(); });
  const sel = row.querySelector('select');
  for (const m of S.models) {
    const o = document.createElement('option');
    o.value = m.id; o.textContent = m.label;
    sel.appendChild(o);
  }
  sel.value = st.model;
  sel.addEventListener('change', async () => {
    try {
      await api('/api/strips/' + st.id, { model: sel.value });
      toast('Protocol changed. Testing: watch for red, green, blue…');
      await api('/api/strips/' + st.id + '/identify', {});
    } catch (e) { toast(e.message); }
    load();
  });
  if (st.guessed) row.querySelector('.find').className = 'primary small find';
  row.querySelector('small').textContent = st.addr + (st.advName ? ' · ' + st.advName : '') +
    (st.guessed ? ' · Unknown model: if it does not react, try another protocol and press Blink.' : '');
  row.querySelector('.blink').addEventListener('click', async e => {
    e.target.disabled = true;
    try { await api('/api/strips/' + st.id + '/identify', {}); } catch (err) { toast(err.message); }
    e.target.disabled = false;
  });
  row.querySelector('.rm').addEventListener('click', async () => {
    if (!confirm('Remove ' + st.name + '? You can add it again later.')) return;
    try { await api('/api/strips/' + st.id + '/remove', {}); load(); renderSettings(true); } catch (e) { toast(e.message); }
  });
  return row;
}

// ---------- find the right protocol ----------
const wiz = { id: null, order: [], i: 0 };
function openWizard(id) {
  const st = strip(id);
  if (!st) return;
  $('#settings').close();
  wiz.id = id;
  wiz.order = [st.model].concat(S.models.map(m => m.id).filter(x => x !== st.model));
  wiz.i = 0;
  if (!$('#wizard').open) $('#wizard').showModal();
  wizTry();
}
async function wizTry() {
  const st = strip(wiz.id);
  const m = S.models.find(x => x.id === wiz.order[wiz.i]);
  if (!st || !m) return;
  $('#wizAsk').hidden = true;
  $('#wizEnd').hidden = true;
  $('#wizFill').style.width = ((wiz.i + 1) / wiz.order.length * 100) + '%';
  $('#wizStep').textContent = (wiz.i + 1) + ' of ' + wiz.order.length + ': ' + m.label;
  $('#wizText').textContent = 'Watch ' + st.name + ': it should blink red, green, blue…';
  try {
    await api('/api/strips/' + wiz.id + '/try', { model: m.id });
    if (!$('#wizard').open) return;
    $('#wizText').textContent = 'Did ' + st.name + ' blink red, green, blue?';
    $('#wizAsk').hidden = false;
  } catch (e) {
    if (e.message === 'login' || !$('#wizard').open) return;
    $('#wizText').textContent = 'The PC could not reach ' + st.name + ': ' + e.message +
      '. Close Lotus Lantern on your phone (or turn the phone\'s Bluetooth off), then start over.';
    $('#wizEnd').hidden = false;
  }
}
function initWizard() {
  $('#wizYes').addEventListener('click', async () => {
    const m = S.models.find(x => x.id === wiz.order[wiz.i]);
    try { await api('/api/strips/' + wiz.id, { model: m.id }); toast('Saved: ' + m.label); } catch (e) { toast(e.message); }
    $('#wizard').close();
    load();
  });
  $('#wizNo').addEventListener('click', () => {
    wiz.i++;
    if (wiz.i < wiz.order.length) { wizTry(); return; }
    $('#wizAsk').hidden = true;
    $('#wizStep').textContent = 'None of them made it blink';
    $('#wizText').textContent = 'The PC is connected but the strip ignores every known protocol. Open the details, copy them and send them over: they show what this strip understands.';
    $('#wizEnd').hidden = false;
  });
  $('#wizAgain').addEventListener('click', wizTry);
  $('#wizRestart').addEventListener('click', () => { wiz.i = 0; wizTry(); });
  $('#wizDetails').addEventListener('click', () => openDetails(wiz.id));
}

// ---------- details ----------
let detailsId = null;
function openDetails(id) {
  detailsId = id;
  $('#wizard').close();
  $('#settings').close();
  $('#details').showModal();
  refreshDetails();
}
async function refreshDetails() {
  $('#reportText').textContent = 'Loading…';
  try { $('#reportText').textContent = (await api('/api/strips/' + detailsId + '/report')).text; }
  catch (e) { $('#reportText').textContent = e.message; }
}
async function copyReport() {
  const text = $('#reportText').textContent;
  try {
    await navigator.clipboard.writeText(text);
  } catch (e) { // plain http on the phone: no clipboard API, select and copy instead
    const r = document.createRange();
    r.selectNodeContents($('#reportText'));
    const s = getSelection();
    s.removeAllRanges();
    s.addRange(r);
    document.execCommand('copy');
  }
  toast('Copied');
}

// ---------- login ----------
async function showLogin() {
  $('#app').hidden = true;
  $('#loginView').hidden = false;
  try {
    const a = await (await fetch('/api/auth')).json();
    if (!a.enabled) {
      $('#loginHint').textContent = 'No password has been set yet. Open LED Control at home and set one in Settings.';
      $('#loginForm').hidden = true;
    }
  } catch (e) { /* offline */ }
}

// ---------- start ----------
function init() {
  initAll();
  initWizard();
  $('#copyReport').addEventListener('click', copyReport);
  $('#refreshReport').addEventListener('click', refreshDetails);
  for (const b of document.querySelectorAll('[data-open-finder]')) b.addEventListener('click', openFinder);
  for (const b of document.querySelectorAll('[data-close]')) b.addEventListener('click', () => b.closest('dialog').close());
  for (const d of document.querySelectorAll('dialog')) d.addEventListener('click', e => { if (e.target === d) d.close(); });
  $('#rescanBtn').addEventListener('click', startScan);
  $('#gearBtn').addEventListener('click', () => { renderSettings(true); $('#settings').showModal(); });
  $('#pwForm').addEventListener('submit', async e => {
    e.preventDefault();
    try { await api('/api/password', { password: $('#newPw').value }); $('#newPw').value = ''; toast('Password saved'); load(); }
    catch (err) { toast(err.message); }
  });
  $('#autoChk').addEventListener('change', async e => {
    try { await api('/api/autostart', { on: e.target.checked }); toast(e.target.checked ? 'Will start when you log in' : 'Won\'t start automatically'); }
    catch (err) { toast(err.message); e.target.checked = !e.target.checked; }
  });
  $('#logoutBtn').addEventListener('click', async () => { await api('/api/logout', {}).catch(() => {}); location.reload(); });
  $('#loginForm').addEventListener('submit', async e => {
    e.preventDefault();
    $('#loginErr').textContent = '';
    try { await api('/api/login', { password: $('#loginPw').value }); $('#loginPw').value = ''; load(); }
    catch (err) { $('#loginErr').textContent = err.message; }
  });
  load();
  setInterval(() => { if (!document.hidden) load(); }, 3000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) load(); });
}
init();
