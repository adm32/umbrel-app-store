'use strict';
// LED Control page: strips, colours, live effects, scenes, timers, finder and settings. No libraries.
const $ = (s, el = document) => el.querySelector(s);
const PALETTE = ['#ffb46b', '#ffffff', '#ff1f1f', '#ff7a00', '#22ff44', '#00e1ff', '#1f4bff', '#8a2cff', '#ff2d9a'];
const TEST = ['#ffffff', '#ffb46b', '#ff7a00', '#ffd400', '#ff2d9a'];
const PLACES = [['Budapest', 47.4979, 19.0402], ['Debrecen', 47.5316, 21.6273], ['Eger', 47.9025, 20.3772],
  ['Győr', 47.6875, 17.6504], ['Kaposvár', 46.3594, 17.7968], ['Kecskemét', 46.8964, 19.6897], ['Keszthely', 46.7681, 17.2432],
  ['Miskolc', 48.1035, 20.7784], ['Nagykanizsa', 46.459, 16.9897], ['Nyíregyháza', 47.9554, 21.7167], ['Pécs', 46.0727, 18.2323],
  ['Siófok', 46.9041, 18.058], ['Sopron', 47.6817, 16.5845], ['Szeged', 46.253, 20.1414], ['Székesfehérvár', 47.186, 18.4221],
  ['Szombathely', 47.2307, 16.6218], ['Veszprém', 47.0933, 17.9115], ['Zalaegerszeg', 46.8417, 16.8416],
  ['Vienna', 48.2082, 16.3738], ['London', 51.5074, -0.1278]];
let S = null;            // last /api/state
let lastText = '';       // its raw text: nothing is redrawn when it didn't change
let dirty = false;       // redraw on the next poll even if the text is the same
const hold = {};         // strip id -> time until which local changes win over polling
const tabs = {};         // strip id -> 'color' | 'effect'
const cards = {};        // strip id -> card element
const lanes = {};        // strip id + kind -> {busy, next, drag, t}
const wheels = {};       // strip id (or 'all') -> colour wheel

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
const wait = ms => new Promise(r => setTimeout(r, ms));

let toastTimer;
function toast(msg) {
  const t = $('#toast');
  t.textContent = msg.length > 160 ? msg.slice(0, 157) + '…' : msg;
  t.classList.add('show');
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => t.classList.remove('show'), 3200);
}

// One request in flight per strip and kind; while it runs only the newest value waits.
// Drags (sliders, the wheel) don't wait for the strip and go out at most every 45 ms.
function send(id, kind, payload, drag) {
  const k = id + '|' + kind;
  const lane = lanes[k] || (lanes[k] = { busy: false, next: null, drag: false, t: 0 });
  lane.next = payload;
  lane.drag = !!drag;
  if (!lane.busy) pump(id, lane);
}
async function pump(id, lane) {
  lane.busy = true;
  while (lane.next) {
    if (lane.drag) { const w = lane.t + 45 - Date.now(); if (w > 0) await wait(w); }
    const p = lane.next, drag = lane.drag;
    lane.next = null;
    lane.t = Date.now();
    try { await api('/api/strips/' + id + '/set' + (drag ? '?nowait=1' : ''), p); }
    catch (e) { if (e.message !== 'login' && !drag) toast(e.message); }
  }
  lane.busy = false;
  soon();
}
let soonTimer;
function soon(ms = 700) { clearTimeout(soonTimer); soonTimer = setTimeout(load, ms); }

function strip(id) { return S && S.strips.find(s => s.id === id); }

// Change the look at once, send in the background.
function change(id, kind, payload, drag) {
  if (!S) return;
  const ids = id === 'all' ? S.strips.map(s => s.id) : [id];
  for (const sid of ids) {
    const st = strip(sid);
    if (!st) continue;
    const s = st.state;
    if (payload.color) { s.color = payload.color; s.mode = 'color'; s.live = ''; }
    if (payload.effect !== undefined) { s.effect = payload.effect; s.mode = 'effect'; s.live = ''; }
    if (payload.live) { s.live = payload.live; s.mode = 'live'; }
    if (payload.speed !== undefined) s.speed = payload.speed;
    if (payload.brightness !== undefined) s.brightness = payload.brightness;
    if (payload.on !== undefined) s.on = payload.on;
    else if (payload.color || payload.effect !== undefined || payload.live || payload.brightness !== undefined) s.on = true;
    hold[sid] = Date.now() + 2500;
    updateCard(st);
  }
  if (S.timers && S.timers.sleepUntil) { delete S.timers.sleepUntil; renderBadge(); } // touching a light stops the fade
  dirty = true;
  glow();
  send(id, kind, payload, drag);
}

// ---------- state ----------
let loading = false;
async function load() {
  if (loading) return;
  loading = true;
  try {
    const r = await fetch('/api/state', { cache: 'no-store' });
    if (r.status === 401) { showLogin(); return; }
    if (!r.ok) throw new Error('state ' + r.status);
    const text = await r.text();
    if (text === lastText && !dirty) { notice(S && !S.bluetooth.ok ? btText() : ''); return; }
    const next = JSON.parse(text);
    const now = Date.now();
    let holding = false;
    if (S) { // keep what the user just changed
      for (const st of next.strips) {
        const old = strip(st.id);
        if (old && hold[st.id] > now) { st.state = old.state; holding = true; }
      }
    }
    lastText = text;
    dirty = holding;
    S = next;
    render();
  } catch (e) {
    if (S) notice('Lost contact with LED Control on the PC. Is it still running?');
  } finally { loading = false; }
}

function btText() { return 'Bluetooth: ' + S.bluetooth.error + '. Check that Bluetooth is switched on in Windows settings.'; }
function notice(msg) {
  const n = $('#notice');
  n.hidden = !msg;
  n.textContent = msg || '';
}

function render() {
  $('#loginView').hidden = true;
  $('#app').hidden = false;
  notice(S.bluetooth.ok ? '' : btText());
  const n = S.strips.length;
  $('#emptyCard').hidden = n > 0;
  $('#homeCard').hidden = n === 0;
  $('#allRow').hidden = n < 2;
  renderScenes();
  const box = $('#strips');
  const ids = S.strips.map(s => s.id);
  for (const st of S.strips) {
    if (!cards[st.id]) cards[st.id] = makeCard(st.id);
    updateCard(st);
  }
  for (const id of Object.keys(cards)) if (!ids.includes(id)) { cards[id].remove(); delete cards[id]; delete wheels[id]; }
  // Only touch the page when the order differs: moving a card restarts its animation and drops a drag.
  if ([...box.children].map(c => c.dataset.id).join() !== ids.join()) for (const id of ids) box.appendChild(cards[id]);
  glow();
  renderBadge();
  if ($('#finder').open) renderFinder();
  if ($('#settings').open) renderSettings(false);
  if ($('#timers').open) renderTimers(false);
}

function liveFx(id) { return S.live.find(e => e.id === id); }
function lookColor(s) {
  if (s.mode === 'live') { const e = liveFx(s.live); return e ? e.colors[0] : '#ffb46b'; }
  return s.mode === 'effect' ? '#b9a6ff' : shown(s.color);
}
function glow() {
  const lit = S.strips.filter(s => s.state.on).map(s => lookColor(s.state));
  const g = $('#glow').style;
  g.setProperty('--g1', lit[0] ? hexA(lit[0], .24) : 'rgba(80,110,255,.12)');
  g.setProperty('--g2', lit[1] || lit[0] ? hexA(lit[1] || lit[0], .14) : 'rgba(255,80,160,.06)');
}
function hexA(h, a) {
  const n = parseInt(h.slice(1), 16);
  return 'rgba(' + (n >> 16 & 255) + ',' + (n >> 8 & 255) + ',' + (n & 255) + ',' + a + ')';
}
function shown(h) { return h.toLowerCase() === '#000000' ? '#333333' : h; }
function grad(cols) { return cols.length > 1 ? 'linear-gradient(135deg,' + cols.join(',') + ')' : cols[0]; }

// ---------- colour maths ----------
function hsvHex(h, s, v) {
  const f = n => { const k = (n + h / 60) % 6; return v - v * s * Math.max(0, Math.min(k, 4 - k, 1)); };
  return '#' + [f(5), f(3), f(1)].map(x => Math.round(x * 255).toString(16).padStart(2, '0')).join('');
}
function hexHS(hex) {
  const n = parseInt(hex.slice(1), 16), r = (n >> 16 & 255) / 255, g = (n >> 8 & 255) / 255, b = (n & 255) / 255;
  const mx = Math.max(r, g, b), mn = Math.min(r, g, b), d = mx - mn;
  let h = 0;
  if (d) h = mx === r ? ((g - b) / d) % 6 : mx === g ? (b - r) / d + 2 : (r - g) / d + 4;
  return [(h * 60 + 360) % 360, mx ? d / mx : 0];
}

// ---------- colour wheel ----------
// Drag across it and the strip follows. Hue goes round, the centre is white.
function makeWheel(box, onPick) {
  box.innerHTML = '<div class="wheel" role="slider" aria-label="Colour wheel"><div class="wknob"></div></div><p class="hint wheel-hint">Drag to paint the light live</p>';
  const w = box.firstElementChild, k = w.firstElementChild;
  let dragging = false;
  const place = (h, s, hex) => {
    const a = h * Math.PI / 180;
    k.style.left = (50 + Math.cos(a) * s * 50) + '%';
    k.style.top = (50 + Math.sin(a) * s * 50) + '%';
    k.style.setProperty('--k', hex);
  };
  const pick = (e, drag) => {
    const r = w.getBoundingClientRect();
    const dx = e.clientX - r.left - r.width / 2, dy = e.clientY - r.top - r.height / 2;
    const s = Math.min(1, Math.hypot(dx, dy) / (r.width / 2));
    const h = (Math.atan2(dy, dx) * 180 / Math.PI + 360) % 360;
    const hex = hsvHex(h, s, 1);
    place(h, s, hex);
    onPick(hex, drag);
  };
  w.addEventListener('pointerdown', e => { dragging = true; w.classList.add('drag'); w.setPointerCapture(e.pointerId); pick(e, true); });
  w.addEventListener('pointermove', e => { if (dragging) pick(e, true); });
  w.addEventListener('pointerup', e => { if (!dragging) return; dragging = false; w.classList.remove('drag'); pick(e, false); });
  w.addEventListener('pointercancel', () => { dragging = false; w.classList.remove('drag'); });
  return { sync(hex) { if (!dragging) { const [h, s] = hexHS(hex); place(h, s, hex); } } };
}

function swatches(box, onPick, onWheel) {
  for (const c of PALETTE) {
    const b = document.createElement('button');
    b.className = 'sw';
    b.style.setProperty('--s', c);
    b.dataset.c = c;
    b.setAttribute('aria-label', 'Colour ' + c);
    b.addEventListener('click', () => onPick(c));
    box.appendChild(b);
  }
  if (!onWheel) return;
  const w = document.createElement('button');
  w.className = 'sw custom';
  w.setAttribute('aria-label', 'Colour wheel');
  w.innerHTML = '<span></span>';
  w.addEventListener('click', () => onWheel(w));
  box.appendChild(w);
}

// ---------- sliders ----------
// While a finger is on a slider, polling never moves it.
function bindSlider(r, val, onMove) {
  const show = () => { fillRange(r); val.textContent = r.value + '%'; };
  const end = () => { r.dataset.until = Date.now() + 900; delete r.dataset.drag; };
  r.addEventListener('pointerdown', () => { r.dataset.drag = '1'; });
  r.addEventListener('pointerup', end);
  r.addEventListener('pointercancel', end);
  r.addEventListener('input', () => { show(); onMove(+r.value, true); });
  r.addEventListener('change', () => { show(); onMove(+r.value, false); end(); });
}
function sliderBusy(r) { return r.dataset.drag === '1' || +(r.dataset.until || 0) > Date.now(); }
function fillRange(r) { r.style.setProperty('--p', ((r.value - r.min) / (r.max - r.min) * 100) + '%'); }

// ---------- strip cards ----------
function makeCard(id) {
  const el = $('#stripTpl').content.firstElementChild.cloneNode(true);
  el.dataset.id = id;
  el.querySelector('.power-btn').addEventListener('click', () => {
    const st = strip(id);
    if (st) change(id, 'power', { on: !st.state.on });
  });
  el.querySelector('.status').addEventListener('click', () => retry(id));
  el.querySelector('.fix').addEventListener('click', () => openWizard(id));
  bindSlider(el.querySelector('.bright'), el.querySelector('.bright-val'), (v, drag) => change(id, 'bright', { brightness: v }, drag));
  bindSlider(el.querySelector('.speed'), el.querySelector('.speed-val'), (v, drag) => change(id, 'speed', { speed: v }, drag));
  for (const b of el.querySelectorAll('.seg-btn')) {
    b.addEventListener('click', () => { tabs[id] = b.dataset.tab; updateCard(strip(id)); });
  }
  const wbox = el.querySelector('.tab-color .wheel-box');
  swatches(el.querySelector('.tab-color .swatches'), c => change(id, 'color', { color: c }), btn => {
    wbox.hidden = !wbox.hidden;
    btn.classList.toggle('open', !wbox.hidden);
    if (!wheels[id]) wheels[id] = makeWheel(wbox, (hex, drag) => change(id, 'color', { color: hex }, drag));
    const st = strip(id);
    if (st) wheels[id].sync(st.state.color);
  });
  el.querySelector('.rm-notled').addEventListener('click', () => removeStrip(id));
  return el;
}

function updateCard(st) {
  const el = cards[st.id];
  if (!el) return;
  const s = st.state;
  el.style.setProperty('--c', lookColor(s));
  el.classList.toggle('lit', s.on && !st.notStrip);
  el.classList.toggle('off', !s.on);
  el.querySelector('.name').textContent = st.name;
  el.querySelector('.power-btn').classList.toggle('lit', s.on && !st.notStrip);
  el.querySelector('.power-btn').setAttribute('aria-pressed', s.on);
  el.querySelector('.controls').hidden = !!st.notStrip;
  el.querySelector('.notled').hidden = !st.notStrip;
  const dot = el.querySelector('.dot');
  const txt = el.querySelector('.status-text');
  if (st.notStrip) {
    dot.className = 'dot bad'; txt.textContent = 'Not an LED strip';
    el.querySelector('.notled-text').textContent = 'This isn\'t an LED strip: it looks like ' + st.notStrip + ', so it can\'t light up. Remove it, then add your strip with Find strips.';
    return;
  }
  if (st.connecting) { dot.className = 'dot wait'; txt.textContent = 'Connecting…'; }
  else if (st.online) { dot.className = 'dot ok'; txt.textContent = s.mode === 'live' && s.live === 'sunrise' ? 'Wake-up light' : 'Connected'; }
  else if (st.error) { dot.className = 'dot bad'; txt.textContent = short(st.error) + ' · tap to retry'; }
  else { dot.className = 'dot'; txt.textContent = 'Not connected · tap to connect'; }

  const br = el.querySelector('.bright');
  if (!sliderBusy(br)) { br.value = s.brightness; fillRange(br); el.querySelector('.bright-val').textContent = s.brightness + '%'; }
  const sp = el.querySelector('.speed');
  if (!sliderBusy(sp)) { sp.value = s.speed; fillRange(sp); el.querySelector('.speed-val').textContent = s.speed + '%'; }

  const tab = tabs[st.id] || (s.mode === 'color' ? 'color' : 'effect');
  for (const b of el.querySelectorAll('.seg-btn')) { b.classList.toggle('on', b.dataset.tab === tab); b.setAttribute('aria-selected', b.dataset.tab === tab); }
  el.querySelector('.tab-color').hidden = tab !== 'color';
  el.querySelector('.tab-effect').hidden = tab !== 'effect';

  const col = s.color.toLowerCase();
  for (const b of el.querySelectorAll('.tab-color .sw[data-c]')) b.classList.toggle('sel', s.mode === 'color' && b.dataset.c === col);
  if (wheels[st.id] && s.mode === 'color') wheels[st.id].sync(col);

  const lc = el.querySelector('.live-chips');
  if (lc.dataset.sig !== S.live.map(e => e.id).join()) {
    lc.dataset.sig = S.live.map(e => e.id).join();
    lc.textContent = '';
    for (const e of S.live) {
      const b = document.createElement('button');
      b.className = 'chip live';
      b.dataset.live = e.id;
      b.innerHTML = '<i></i><span></span>';
      b.querySelector('i').style.setProperty('--g', grad(e.colors));
      b.querySelector('span').textContent = e.label;
      b.addEventListener('click', () => change(st.id, 'live', { live: e.id }));
      lc.appendChild(b);
    }
  }
  for (const b of lc.children) b.classList.toggle('sel', s.mode === 'live' && b.dataset.live === s.live);
  const hw = el.querySelector('.hw-chips');
  const sig = st.effects.map(e => e.code).join(',');
  if (hw.dataset.sig !== sig) {
    hw.dataset.sig = sig;
    hw.textContent = '';
    for (const e of st.effects) {
      const b = document.createElement('button');
      b.className = 'chip';
      b.textContent = e.label;
      b.dataset.code = e.code;
      b.addEventListener('click', () => change(st.id, 'effect', { effect: e.code }));
      hw.appendChild(b);
    }
  }
  for (const b of hw.children) b.classList.toggle('sel', s.mode === 'effect' && +b.dataset.code === s.effect);
}

function short(msg) { return msg.length > 60 ? msg.slice(0, 57) + '…' : msg; }

async function retry(id) {
  const st = strip(id);
  if (!st || st.online || st.notStrip) return;
  st.connecting = true;
  updateCard(st);
  try { await api('/api/strips/' + id + '/connect', {}); toast(st.name + ' is connected'); }
  catch (e) { if (e.message !== 'login') toast(e.message); }
  dirty = true;
  load();
}

async function removeStrip(id) {
  const st = strip(id);
  if (!st || !confirm('Remove ' + st.name + '? You can add it again later.')) return;
  try { await api('/api/strips/' + id + '/remove', {}); dirty = true; await load(); if ($('#settings').open) renderSettings(true); }
  catch (e) { toast(e.message); }
}

// ---------- scenes and all lights ----------
function renderScenes() {
  const box = $('#scenes');
  const sig = JSON.stringify(S.scenes);
  if (box.dataset.sig === sig) return;
  box.dataset.sig = sig;
  box.textContent = '';
  for (const sc of S.scenes) {
    const b = document.createElement('button');
    b.className = 'scene';
    b.innerHTML = '<i></i><span></span>';
    b.querySelector('i').style.setProperty('--s', grad(sc.colors));
    b.querySelector('i').style.setProperty('--s1', sc.colors[0]);
    b.querySelector('span').textContent = sc.name;
    b.addEventListener('click', () => applyScene(sc));
    box.appendChild(b);
  }
  const add = document.createElement('button');
  add.className = 'scene add';
  add.textContent = '+ Save';
  add.setAttribute('aria-label', 'Save the current look as a scene');
  add.addEventListener('click', () => { $('#sceneName').value = ''; $('#saveScene').showModal(); });
  box.appendChild(add);
}
async function applyScene(sc) {
  for (const id of Object.keys(hold)) delete hold[id];
  try { await api('/api/scenes/' + sc.id + '/apply', {}); toast(sc.name); }
  catch (e) { if (e.message !== 'login') toast(e.message); }
  dirty = true;
  load();
}

function initHome() {
  for (const b of document.querySelectorAll('[data-all-power]')) {
    b.addEventListener('click', () => change('all', 'power', { on: b.dataset.allPower === '1' }));
  }
  const wbox = $('#allWheel');
  swatches($('#allSwatches'), c => change('all', 'color', { color: c }), btn => {
    wbox.hidden = !wbox.hidden;
    btn.classList.toggle('open', !wbox.hidden);
    if (!wheels.all) wheels.all = makeWheel(wbox, (hex, drag) => change('all', 'color', { color: hex }, drag));
  });
  $('#sceneForm').addEventListener('submit', async e => {
    e.preventDefault();
    try {
      await api('/api/scenes', { name: $('#sceneName').value });
      $('#saveScene').close();
      toast('Scene saved');
      dirty = true;
      load();
    } catch (err) { if (err.message !== 'login') toast(err.message); }
  });
}

// ---------- timers ----------
function renderBadge() { $('#timerBadge').hidden = !(S.timers && S.timers.sleepUntil); }
function hm(ms) { const d = new Date(ms); return String(d.getHours()).padStart(2, '0') + ':' + String(d.getMinutes()).padStart(2, '0'); }

function renderTimers(full) {
  const t = S.timers, sc = t.schedule;
  const until = t.sleepUntil;
  $('#sleepPick').hidden = !!until;
  $('#sleepOn').hidden = !until;
  if (until) {
    const left = Math.max(0, Math.round((until - Date.now()) / 60000));
    $('#sleepLeft').textContent = 'Fading out · off at ' + hm(until) + (left ? ' (' + left + ' min)' : '');
  }
  $('#sunsetToday').textContent = t.sunset ? '· today ' + t.sunset : '';
  if (!full) return;
  $('#wakeOn').checked = sc.wakeOn;
  $('#wakeAt').value = sc.wakeAt;
  $('#wakeMin').value = String(sc.wakeMin);
  const days = $('#wakeDays');
  days.textContent = '';
  ['M', 'T', 'W', 'T', 'F', 'S', 'S'].forEach((d, i) => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'day' + (sc.wakeDays[i] ? ' on' : '');
    b.textContent = d;
    b.setAttribute('aria-label', ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'][i]);
    b.setAttribute('aria-pressed', sc.wakeDays[i]);
    b.addEventListener('click', () => { b.classList.toggle('on'); b.setAttribute('aria-pressed', b.classList.contains('on')); saveTimers(); });
    days.appendChild(b);
  });
  $('#duskOn').checked = sc.duskOn;
  const off = $('#duskOffset');
  if (![...off.options].some(o => +o.value === sc.duskOffset)) off.add(new Option(sc.duskOffset + ' min from sunset', sc.duskOffset));
  off.value = String(sc.duskOffset);
  const ds = $('#duskScene');
  ds.textContent = '';
  for (const s of S.scenes) ds.add(new Option(s.name, s.id));
  ds.value = sc.duskScene;
  $('#offOn').checked = sc.offOn;
  $('#offAt').value = sc.offAt;
  const pl = $('#place');
  pl.textContent = '';
  for (const p of PLACES) pl.add(new Option(p[0], p[0]));
  if (!PLACES.some(p => p[0] === sc.place)) pl.add(new Option(sc.place, sc.place));
  pl.value = sc.place;
  showTimerOpts();
}
function showTimerOpts() {
  $('#wakeOpts').hidden = !$('#wakeOn').checked;
  $('#duskOpts').hidden = !$('#duskOn').checked;
  $('#offOpts').hidden = !$('#offOn').checked;
}
let place = null; // set by "use this device's location"
async function saveTimers() {
  showTimerOpts();
  const sc = S.timers.schedule;
  const p = place || PLACES.find(x => x[0] === $('#place').value) || [sc.place, sc.lat, sc.lon];
  const next = {
    place: p[0], lat: p[1], lon: p[2],
    wakeOn: $('#wakeOn').checked, wakeAt: $('#wakeAt').value || sc.wakeAt, wakeMin: +$('#wakeMin').value,
    wakeDays: [...$('#wakeDays').children].map(b => b.classList.contains('on')),
    duskOn: $('#duskOn').checked, duskOffset: +$('#duskOffset').value, duskScene: $('#duskScene').value,
    offOn: $('#offOn').checked, offAt: $('#offAt').value || sc.offAt,
  };
  place = null;
  try {
    await api('/api/schedule', next);
    Object.assign(sc, next);
    toast('Saved');
    dirty = true;
    load();
  } catch (e) { if (e.message !== 'login') toast(e.message); }
}
function initTimers() {
  $('#timerBtn').addEventListener('click', () => { renderTimers(true); $('#timers').showModal(); });
  for (const b of document.querySelectorAll('[data-sleep]')) {
    b.addEventListener('click', async () => {
      try { await api('/api/sleep', { minutes: +b.dataset.sleep }); toast('Fading out over ' + b.textContent); }
      catch (e) { if (e.message !== 'login') toast(e.message); }
      dirty = true;
      await load();
      renderTimers(false);
    });
  }
  $('#sleepCancel').addEventListener('click', async () => {
    try { await api('/api/sleep', { minutes: 0 }); } catch (e) { /* shown by the next poll */ }
    dirty = true;
    await load();
    renderTimers(false);
  });
  for (const id of ['wakeOn', 'wakeAt', 'wakeMin', 'duskOn', 'duskOffset', 'duskScene', 'offOn', 'offAt', 'place']) {
    $('#' + id).addEventListener('change', saveTimers);
  }
  $('#wakeTry').addEventListener('click', async () => {
    try { await api('/api/sunrise', {}); toast('Watch the lights: a one-minute sunrise'); } catch (e) { if (e.message !== 'login') toast(e.message); }
    dirty = true;
    load();
  });
  $('#useLoc').addEventListener('click', () => {
    if (!navigator.geolocation || !window.isSecureContext) {
      toast('This browser shares its location only on the PC itself (localhost). Pick the nearest city instead.');
      return;
    }
    navigator.geolocation.getCurrentPosition(pos => {
      place = ['My location', +pos.coords.latitude.toFixed(3), +pos.coords.longitude.toFixed(3)];
      saveTimers().then(() => renderTimers(true));
    }, () => toast('No location: pick the nearest city instead.'), { timeout: 10000 });
  });
}

// ---------- tune colours ----------
let tuneId = null;
function openTune(id) {
  const st = strip(id);
  if (!st) return;
  tuneId = id;
  $('#settings').close();
  $('#tuneTitle').textContent = 'Tune ' + st.name;
  const t = st.tune || {};
  for (const c of ['r', 'g', 'b']) setTune(c, t[c] || 100);
  $('#tune').showModal();
}
function setTune(c, v) {
  const r = $('#tune' + c.toUpperCase());
  r.value = v;
  fillRange(r);
  $('#tune' + c.toUpperCase() + 'v').textContent = v + '%';
}
const tuneLane = { busy: false, next: null };
async function sendTune() {
  tuneLane.next = { r: +$('#tuneR').value, g: +$('#tuneG').value, b: +$('#tuneB').value };
  if (tuneLane.busy) return;
  tuneLane.busy = true;
  while (tuneLane.next) {
    const t = tuneLane.next;
    tuneLane.next = null;
    try { await api('/api/strips/' + tuneId, { tune: t }); } catch (e) { if (e.message !== 'login') toast(e.message); }
  }
  tuneLane.busy = false;
  dirty = true;
  soon();
}
function initTune() {
  const box = $('#tuneSw');
  box.textContent = '';
  for (const c of TEST) {
    const b = document.createElement('button');
    b.className = 'sw';
    b.style.setProperty('--s', c);
    b.setAttribute('aria-label', 'Show ' + c);
    b.addEventListener('click', () => change(tuneId, 'color', { color: c }));
    box.appendChild(b);
  }
  for (const c of ['R', 'G', 'B']) {
    const r = $('#tune' + c);
    r.addEventListener('input', () => { setTune(c.toLowerCase(), +r.value); sendTune(); });
  }
  $('#tuneReset').addEventListener('click', () => { for (const c of ['r', 'g', 'b']) setTune(c, 100); sendTune(); });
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
  scanPoll = setInterval(() => { if (!$('#finder').open) { clearInterval(scanPoll); return; } dirty = true; load(); }, 800);
  dirty = true;
  load();
}
function bars(rssi) {
  const n = rssi > -60 ? 4 : rssi > -70 ? 3 : rssi > -80 ? 2 : 1;
  return '<span class="bars" aria-label="Signal ' + n + ' of 4">' + [1, 2, 3, 4].map(i => '<i class="' + (i <= n ? 'on' : '') + '"></i>').join('') + '</span>';
}
function renderFinder() {
  const sc = S.scan;
  const pct = sc.running ? Math.min(100, (Date.now() - scanStarted) / (10 * (sc.seconds || 20))) : 100;
  $('#scanFill').style.width = pct + '%';
  const led = sc.devices.filter(d => d.led), other = sc.devices.filter(d => !d.led);
  if (!sc.running) clearInterval(scanPoll);
  $('#rescanBtn').hidden = sc.running;
  $('#scanHint').textContent = sc.error ? 'Bluetooth: ' + sc.error
    : sc.running ? (led.length ? 'Found ' + led.length + ' so far. Still listening…' : 'Listening for Bluetooth devices nearby…')
      : led.length ? 'Tap Add, then watch which strip blinks.'
        : 'No LED strips heard. A strip connected to a phone stays hidden: on an iPhone turn Bluetooth off in Settings (not Control Centre). Also remove the strip from Windows Settings → Bluetooth & devices if it is listed there, then search again.';
  fillDevs($('#foundLed'), led);
  $('#othersBox').hidden = other.length === 0;
  $('#othersCount').textContent = other.length;
  fillDevs($('#foundOther'), other);
}
function fillDevs(box, list) {
  const sig = list.map(d => d.addr + d.added + d.name + d.kind + Math.round(d.rssi / 6)).join('|');
  if (box.dataset.sig === sig) return;
  box.dataset.sig = sig;
  box.textContent = '';
  for (const d of list) {
    const row = document.createElement('div');
    row.className = 'dev';
    row.innerHTML = '<div class="meta"><b></b><small></small></div>' + bars(d.rssi);
    row.querySelector('b').textContent = d.name || (d.led ? 'LED strip (no name)' : d.notStrip ? 'Phone or computer' : 'Unnamed device');
    row.querySelector('small').textContent = d.kind || d.addr;
    if (d.notStrip) { box.appendChild(row); continue; }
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
  btn.textContent = d.led ? 'Adding…' : 'Checking…';
  try {
    const st = await api('/api/strips', { addr: d.addr, advName: d.name, name: '' });
    toast(st.name + ' added. Watch it blink: rename it in Settings.');
    dirty = true;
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
  const saved = S.scenes.filter(s => !s.builtin);
  $('#sceneBox').hidden = saved.length === 0;
  const sb = $('#setScenes');
  if (full || sb.dataset.sig !== saved.map(s => s.id).join()) {
    sb.dataset.sig = saved.map(s => s.id).join();
    sb.textContent = '';
    for (const sc of saved) {
      const row = document.createElement('div');
      row.className = 'scene-row';
      row.innerHTML = '<i></i><b></b><button class="ghost danger">Remove</button>';
      row.querySelector('i').style.setProperty('--s', grad(sc.colors));
      row.querySelector('b').textContent = sc.name;
      row.querySelector('button').addEventListener('click', async () => {
        try { await api('/api/scenes/' + sc.id + '/remove', {}); dirty = true; await load(); renderSettings(true); }
        catch (e) { toast(e.message); }
      });
      sb.appendChild(row);
    }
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
    '<small></small><div class="btns"><button class="ghost find">Find protocol</button><button class="ghost blink">Blink</button>' +
    '<button class="ghost tune">Tune colours</button><button class="ghost info">Details</button><button class="ghost danger rm">Remove</button></div>';
  row.querySelector('.find').addEventListener('click', () => openWizard(st.id));
  row.querySelector('.info').addEventListener('click', () => openDetails(st.id));
  row.querySelector('.tune').addEventListener('click', () => openTune(st.id));
  const name = row.querySelector('input');
  name.value = st.name;
  const saveName = async () => {
    const v = name.value.trim();
    if (!v || v === st.name) return;
    try { await api('/api/strips/' + st.id, { name: v }); toast('Saved'); dirty = true; load(); } catch (e) { toast(e.message); }
  };
  name.addEventListener('change', saveName);
  name.addEventListener('keydown', e => { if (e.key === 'Enter') name.blur(); });
  const sel = row.querySelector('select');
  for (const m of S.models) sel.add(new Option(m.label, m.id));
  sel.value = st.model;
  sel.addEventListener('change', async () => {
    try {
      await api('/api/strips/' + st.id, { model: sel.value });
      toast('Protocol changed. Testing: watch for red, green, blue…');
      await api('/api/strips/' + st.id + '/identify', {});
    } catch (e) { toast(e.message); }
    dirty = true;
    load();
  });
  if (st.guessed) row.querySelector('.find').className = 'primary small find';
  row.querySelector('small').textContent = st.addr + (st.advName ? ' · ' + st.advName : '') +
    (st.guessed ? ' · Unknown model: if it does not react, tap Find protocol.' : '');
  row.querySelector('.blink').addEventListener('click', async e => {
    e.target.disabled = true;
    try { await api('/api/strips/' + st.id + '/identify', {}); } catch (err) { toast(err.message); }
    e.target.disabled = false;
  });
  row.querySelector('.rm').addEventListener('click', () => removeStrip(st.id));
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
  initHome();
  initTimers();
  initTune();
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
    try { await api('/api/password', { password: $('#newPw').value }); $('#newPw').value = ''; toast('Password saved'); dirty = true; load(); }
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
    try { await api('/api/login', { password: $('#loginPw').value }); $('#loginPw').value = ''; dirty = true; load(); }
    catch (err) { $('#loginErr').textContent = err.message; }
  });
  load();
  setInterval(() => { if (!document.hidden) load(); }, 2500);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) load(); });
}
init();
