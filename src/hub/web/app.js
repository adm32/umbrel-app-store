const $ = id => document.getElementById(id)
const esc = text => String(text ?? '').replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`)
const svg = (path, cls = '') => `<svg class="${cls}" viewBox="0 0 24 24" aria-hidden="true">${path}</svg>`
const shapes = {
  phone: '<rect x="7" y="2.5" width="10" height="19" rx="2.6"/><path d="M11 18.6h2"/>',
  tablet: '<rect x="4" y="2.5" width="16" height="19" rx="2.4"/><path d="M10.5 18.6h3"/>',
  laptop: '<rect x="4.5" y="5" width="15" height="10.5" rx="1.8"/><path d="M2 19h20"/>',
  pc: '<rect x="2.5" y="4" width="19" height="12.5" rx="2.2"/><path d="M9 20.5h6M12 16.5v4"/>',
  server: '<rect x="3" y="4" width="18" height="7" rx="2.2"/><rect x="3" y="13" width="18" height="7" rx="2.2"/><path d="M7 7.5h.01M7 16.5h.01"/>',
  battery: '<rect x="2.5" y="7.5" width="16" height="9" rx="2.8"/><path d="M21.5 10.8v2.4M6 10.5v3M9 10.5v3M12 10.5v3"/>',
  watch: '<rect x="6.5" y="6.5" width="11" height="11" rx="3.2"/><path d="M9 6.5 9.6 3h4.8l.6 3.5M9 17.5l.6 3.5h4.8l.6-3.5"/>',
  pad: '<path d="M7.5 7h9a5 5 0 0 1 4.9 4.1l.9 4.6a2.4 2.4 0 0 1-4.2 1.9L15.8 15H8.2l-2.3 2.6a2.4 2.4 0 0 1-4.2-1.9l.9-4.6A5 5 0 0 1 7.5 7ZM7.8 9.8v3M6.3 11.3h3M15.5 11.3h.01M17.8 10.3h.01"/>',
  trackpad: '<rect x="3" y="4" width="18" height="16" rx="4"/><path d="m9.5 8 6.500 6-3 .3-1.700 2.700Z"/>',
  globe: '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3 3.6 6 3.6 9s-.6 6-3.6 9c-3-3-3.6-6-3.6-9S9 6 12 3Z"/>',
  memory: '<rect x="3" y="7" width="18" height="10" rx="2.2"/><path d="M7.5 10.5v3M12 10.5v3M16.5 10.5v3"/>',
  card: '<rect x="3" y="7" width="18" height="10" rx="2.2"/><circle cx="14.5" cy="12" r="2.2"/><path d="M7 10.5v3"/>',
  chip: '<rect x="5" y="5" width="14" height="14" rx="3.4"/>',
  heat: '<path d="M14.5 13.6V5.5a2.5 2.5 0 0 0-5 0v8.1a4.5 4.5 0 1 0 5 0Z"/><path d="M12 9v8"/>',
  drive: '<rect x="4" y="3.5" width="16" height="17" rx="3"/><path d="M4 14.5h16M16.5 17.5h.01"/>',
  gear: '<circle cx="12" cy="12" r="3.1"/><path d="m12 2.8 1.5 2.7 3-.6.6 3 2.7 1.5L18.4 12l1.4 2.6-2.7 1.5-.6 3-3-.6L12 21.2l-1.5-2.7-3 .6-.6-3-2.7-1.5L5.6 12 4.2 9.4l2.7-1.5.6-3 3 .6Z"/>',
  light: '<path d="M9 17.5h6M10 21h4M12 3a6 6 0 0 0-3.6 10.8c.6.5 1 1.2 1 2v.2h5.2v-.2c0-.8.4-1.5 1-2A6 6 0 0 0 12 3Z"/>',
  plug: '<path d="M8 3v5M16 3v5M5.5 8h13v3a6.5 6.5 0 0 1-13 0ZM12 17.5V21"/>',
}
// Devices as macOS draws them in its batteries widget, in the same sizes
const devices = {
  laptop: '<rect class="screen" x="10.8" y="15.7" width="24.2" height="16.2" rx="2"/><path class="solid" d="M19.8 16h6v.6a1 1 0 0 1-1 1h-4a1 1 0 0 1-1-1ZM7.6 31.2h30.7a1.15 1.15 0 0 1 0 2.3H7.6a1.15 1.15 0 0 1 0-2.3Z"/>',
  phone: '<rect class="screen" x="16.6" y="11.7" width="12.8" height="25" rx="3.4"/><path class="solid" d="M21.2 14.2h3.6a.75.75 0 0 1 0 1.5h-3.6a.75.75 0 0 1 0-1.5Z"/>',
  tablet: '<rect class="screen" x="13.2" y="11.7" width="19.6" height="25" rx="2.8"/><path class="solid" d="M20.5 33.2h5a.55.55 0 0 1 0 1.1h-5a.55.55 0 0 1 0-1.1Z"/>',
  watch: '<path class="solid" d="M18.5 17l1-5h7l1 5ZM18.5 31.4l1 5h7l1-5Z"/><rect class="screen" x="16.2" y="16.7" width="13.6" height="15" rx="4"/>',
  case: '<path class="solid" d="M15.9 14.4h14.2a6 6 0 0 1 6 6v.7h-7.3a1.2 1.2 0 0 0-1.2-1.1h-9.2a1.2 1.2 0 0 0-1.2 1.1H9.9v-.7a6 6 0 0 1 6-6ZM9.9 21.9h7.3a1.2 1.2 0 0 0 1.2 1.1h9.2a1.2 1.2 0 0 0 1.2-1.1h7.3v6.7a6 6 0 0 1-6 6H15.9a6 6 0 0 1-6-6ZM23 25a1 1 0 1 0 0 2 1 1 0 0 0 0-2Z"/>',
  buds: '<g><path class="solid" d="M13.9 25.5h3.2v8.3a1.2 1.2 0 0 1-1.2 1.2h-.8a1.2 1.2 0 0 1-1.2-1.2Z"/><ellipse class="solid" cx="15.9" cy="20" rx="5.6" ry="5" transform="rotate(-38 15.9 20)"/><circle class="tip" cx="10.6" cy="23.4" r="4.3"/><path class="cut" d="m9.3 22.2 1.5 1.9M17.2 19.2l1.7-1.3"/></g><g transform="matrix(-1 0 0 1 45.8 0)"><path class="solid" d="M13.9 25.5h3.2v8.3a1.2 1.2 0 0 1-1.2 1.2h-.8a1.2 1.2 0 0 1-1.2-1.2Z"/><ellipse class="solid" cx="15.9" cy="20" rx="5.6" ry="5" transform="rotate(-38 15.9 20)"/><circle class="tip" cx="10.6" cy="23.4" r="4.3"/><path class="cut" d="m9.3 22.2 1.5 1.9M17.2 19.2l1.7-1.3"/></g>',
  mouse: '<path class="solid" d="M23.5 11.5c4.7 0 6.6 2.3 6.8 6.5.2 4.3.2 8.7 0 13-.2 4.2-2.1 6.5-6.8 6.5s-6.6-2.3-6.8-6.5c-.2-4.3-.2-8.7 0-13 .2-4.2 2.1-6.5 6.8-6.5Z"/>',
  battery: '<rect class="screen" x="11" y="18" width="21" height="12.5" rx="3.6"/><path class="solid" d="M34 22.3h1.2a1 1 0 0 1 1 1v2a1 1 0 0 1-1 1H34ZM14 21h9v6.5h-9Z"/>',
}
const deviceIcon = name => `<svg class="gadget" viewBox="0 1.2 46 46" aria-hidden="true">${devices[deviceShape(name)]}</svg>`
let state, editing = false, wanted = {}, shownMessages, paper, opened

// ---- Small helpers

// Changes only what differs, so rings and bars glide to their new value
function morph(from, to) {
  if (from.nodeType !== to.nodeType || from.nodeName !== to.nodeName) return from.replaceWith(to)
  if (from.nodeType === 3) { if (from.data !== to.data) from.data = to.data; return }
  for (const { name } of [...from.attributes]) if (!to.hasAttribute(name)) from.removeAttribute(name)
  for (const { name, value } of to.attributes) if (from.getAttribute(name) !== value) from.setAttribute(name, value)
  const old = [...from.childNodes], fresh = [...to.childNodes]
  fresh.forEach((node, i) => old[i] ? morph(old[i], node) : from.append(node))
  old.slice(fresh.length).forEach(node => node.remove())
}
const last = {}
function put(id, html) {
  if (last[id] === html) return
  last[id] = html
  const next = $(id).cloneNode()
  next.innerHTML = html
  morph($(id), next)
  Glass.redraw(950)
}
let hideToast
function say(text) {
  $('toast').textContent = text
  $('toast').classList.add('shown')
  clearTimeout(hideToast)
  hideToast = setTimeout(() => $('toast').classList.remove('shown'), 3200)
}
async function post(name, body = {}) {
  const response = await fetch('api/' + name, { method: 'POST', headers: { 'X-Hub': '1' }, body: JSON.stringify(body) })
  if (!response.ok) throw new Error((await response.text()).trim() || "That didn't work")
  return response.json()
}
async function attempt(name, body, done) {
  try { await post(name, body); if (done) say(done); refresh(); return true }
  catch (error) { say(error instanceof TypeError ? "Hub can't be reached" : error.message); return false }
}
const gb = bytes => { const g = bytes / 2 ** 30; return g >= 1000 ? (g / 1024).toFixed(1) + ' TB' : (g < 100 ? g.toFixed(1) : Math.round(g)) + ' GB' }
const share = (a, b) => b ? Math.round(100 * a / b) : 0
function span(seconds) {
  const m = Math.round(seconds / 60), h = Math.floor(m / 60)
  return h >= 48 ? Math.floor(h / 24) + ' days' : h ? h + ' h' + (m % 60 ? ` ${m % 60} min` : '') : m + ' min'
}
function ago(date) {
  const s = (Date.now() - new Date(date)) / 1000
  return s < 90 ? 'just now' : span(s) + ' ago'
}
function ring(value, inside, label, color = '#fff', cls = '') {
  const length = 2 * Math.PI * 28.65
  return `<div class="ring ${cls}" style="--color:${color}"><div><svg class="arc" viewBox="0 0 64 64" aria-hidden="true"><circle cx="32" cy="32" r="28.65"/><circle cx="32" cy="32" r="28.65" stroke-dasharray="${length.toFixed(1)}" stroke-dashoffset="${(length * (1 - Math.min(100, Math.max(value, 1)) / 100)).toFixed(1)}"/></svg>${inside}</div>${label ? `<span>${label}</span>` : ''}</div>`
}
const deviceShape = name => /case/i.test(name) ? 'case' : /airpod|buds|headphone/i.test(name) ? 'buds' : /mouse/i.test(name) ? 'mouse' : /ipad|tab/i.test(name) ? 'tablet' : /mac|book|laptop/i.test(name) ? 'laptop' : /watch/i.test(name) ? 'watch' : /phone|mi |xiaomi|11t/i.test(name) ? 'phone' : 'battery'
const face = app => `<div class="face ${app.full ? 'full' : ''} ${app.game ? 'game' : ''}">${app.hash ? `<img src="api/icon/${app.hash}" alt="">` : esc([...app.name][0]?.toUpperCase())}</div>`
const minus = (id, name) => editing ? `<b class="minus" role="button" tabindex="0" data-hide="${esc(id)}" aria-label="Hide ${esc(name)}"></b>` : ''
const title = (shape, name, right = '') => `<div class="title">${shape ? svg(shapes[shape]) : ''}${esc(name)}<i>${right}</i></div>`

// ---- The home screen

const colors = { green: '#2acc4c', amber: '#ff9f0a', red: '#ff3837' }
const gauge = (shape, value, label, name) => `<div class="gauge" title="${name}">${ring(value, svg(shapes[shape], 'device'), '', value >= 90 ? colors.red : value >= 75 ? colors.amber : colors.green)}${label}</div>`
const widgets = {
  batteries: { name: 'Batteries', wide: true, html() {
    const { batteries, problem } = state.home
    if (!batteries.length) return title('battery', 'Batteries') + `<div class="empty">${problem === 'setup' ? 'Connect Home Assistant to see your iPhone, iPad and MacBook.' : problem ? esc(problem) : 'Install the Home Assistant app on your devices.'}</div>`
    return `<div class="gauges">${batteries.toSorted((a, b) => (deviceShape(a.name) === 'battery') - (deviceShape(b.name) === 'battery')).slice(0, 4).map(b => `<div class="gauge ${Date.now() - new Date(b.updated) > 6 * 36e5 ? 'old' : ''}" title="${esc(b.name)}">`
      + ring(b.level, deviceIcon(b.name) + (b.charging ? '<svg class="bolt" viewBox="0 0 24 24"><path d="M13.5 2 5 13.5h5.5L9.5 22 19 9.8h-6Z"/></svg>' : ''), '', b.level < 25 && !b.charging ? colors.red : colors.green) + `${b.level}%</div>`).join('')}</div>`
  } },
  pc: { name: 'PC', wide: true, html() {
    const { pc } = state, s = pc.report.stats, g = s.gpu
    if (!pc.known) return title('pc', 'PC') + '<div class="empty">Open Hub on the PC and connect it in Settings.</div>'
    if (!pc.online) return title('pc', pc.report.name, 'Last on ' + ago(pc.seen)) + '<div class="empty"><span class="action" role="button" tabindex="0" data-do="wake">Turn on</span></div>'
    return title('', pc.report.name) + '<div class="gauges">' + gauge('chip', s.cpu, Math.round(s.cpu) + '%', 'Processor') + (g ? gauge('card', g.load, Math.round(g.load) + '%', 'Graphics card') + gauge('heat', g.temperature, Math.round(g.temperature) + '°', 'Graphics card temperature') : '')
      + gauge('memory', share(s.memoryUsed, s.memoryTotal), share(s.memoryUsed, s.memoryTotal) + '%', 'Memory') + '</div>'
  } },
  umbrel: { name: 'Umbrel', wide: true, html() {
    const m = state.machine, memory = share(m.memoryUsed, m.memoryTotal), disk = share(m.diskUsed, m.diskTotal)
    return title('', 'Umbrel') + '<div class="gauges">' + gauge('chip', m.cpu, Math.round(m.cpu) + '%', 'Processor') + (m.temperature ? gauge('heat', m.temperature, Math.round(m.temperature) + '°', 'Temperature') : '')
      + gauge('memory', memory, memory + '%', 'Memory') + gauge('drive', disk, disk + '%', 'Storage') + '</div>'
  } },
  gaming: { name: 'Gaming', wide: true, html() {
    const { pc, play } = state, app = pc.online && pc.apps.find(a => a.id === pc.report.playing)
    const today = play.days.at(-1).seconds, week = play.days.reduce((sum, d) => sum + d.seconds, 0), most = Math.max(...play.days.map(d => d.seconds), 3600)
    if (app) return title('', 'Playing now') + `<div class="now">${face(app)}<div><b>${esc(app.name)}</b>${span(today)} today</div></div>`
    return title('', 'Gaming', span(week) + ' this week') + `<div class="bars">${play.days.map(d => `<div title="${span(d.seconds)}"><i style="height:${Math.round(100 * d.seconds / most)}%"></i>${new Date(d.day + 'T12:00').toLocaleDateString('en', { weekday: 'narrow' })}</div>`).join('')}</div>`
  } },
  sites: { name: 'Websites', html() {
    return title('', 'Websites') + (state.sites.length ? `<div class="sites">${[...state.sites].sort((a, b) => a.up - b.up).slice(0, 4).map(s =>
      `<span><b class="dot ${s.checked ? s.up ? 'up' : 'down' : ''}"></b><em>${esc(s.name)}</em></span>`).join('')}</div>` : '<div class="empty">Add them in Settings.</div>')
  } },
}

function render() {
  if (drag) return
  const { pc, home } = state
  const item = (attributes, id, name, cls, inside) => `<div class="app ${cls}" data-id="${esc(id)}" role="button" tabindex="0" ${attributes}>${inside}<span>${esc(name)}</span>${id === 'settings' ? '' : minus(id, name)}</div>`
  const app = a => [a.id, item(`data-app="${esc(a.id)}"`, a.id, a.name, 'pcapp' + (pc.online && pc.report.running?.includes(a.id) ? ' running' : ''), face(a))]
  const thing = t => {
    const on = wanted[t.id] ? wanted[t.id].on : t.on, lamp = t.kind === 'light' || /lamp|light/i.test(t.name)
    return [t.id, item(`data-thing="${esc(t.id)}" aria-pressed="${on}"`, t.id, t.name, t.gone ? 'gone' : '', `<div class="face ${on ? 'lit' : 'dark'} ${lamp ? '' : 'plug'}">${svg(shapes[lamp ? 'light' : /tv|monitor/i.test(t.name) ? 'pc' : 'plug'])}</div>`)]
  }
  const all = [...Object.entries(widgets).map(([id, w]) => [id, `<div class="widget glass ${w.wide ? 'wide' : 'small'}" data-id="${id}" id="w-${id}" role="button" tabindex="0" data-open="${id}" aria-label="${w.name}">${w.html()}${minus(id, w.name)}</div>`]),
    ...pc.apps.filter(a => a.game).map(app), ...home.things.map(thing), ...pc.apps.filter(a => !a.game).map(app),
    ...pc.known ? [['remote', item('data-open="remote"', 'remote', 'Remote', '', `<div class="face remote">${svg(shapes.trackpad)}</div>`)]] : [],
    ['settings', item('data-open="settings"', 'settings', 'Settings', '', `<div class="face gear">${svg(shapes.gear)}</div>`)]]
  const order = state.order || [], place = id => order.includes(id) ? order.indexOf(id) : 1e6
  put('home', all.filter(([id]) => !state.hidden.includes(id)).sort((a, b) => place(a[0]) - place(b[0])).map(i => i[1]).join(''))
  document.body.classList.toggle('off', !pc.online)
}

// ---- Dragging: a mouse picks things up right away, a finger after holding still for a moment

let drag = null, press = null, dragged = false
const calm = matchMedia('(prefers-reduced-motion: reduce)').matches
function pickUp({ element, x, y, id }) {
  const main = $('home').getBoundingClientRect()
  drag = { element, id, dx: x - main.left - element.offsetLeft, dy: y - main.top - element.offsetTop, x, y, swapped: 0, over: null }
  press = null; dragged = true
  element.classList.add('held')
  if (element.matches('.glass')) element.prepend(document.createElement('canvas'))
  try { element.setPointerCapture(id) } catch {}
  follow()
}
function follow() {
  const { element, x, y, dx, dy } = drag, main = $('home').getBoundingClientRect(), left = x - main.left, top = y - main.top
  const others = [...$('home').children].filter(o => o !== element)
  const over = others.find(o => left > o.offsetLeft && left < o.offsetLeft + o.offsetWidth && top > o.offsetTop && top < o.offsetTop + o.offsetHeight)
  if (over && over !== drag.over && performance.now() - drag.swapped > 260) {
    const before = others.map(o => [o.offsetLeft, o.offsetTop])
    if (element.compareDocumentPosition(over) & 4) over.after(element); else over.before(element)
    drag.swapped = performance.now()
    if (!calm) others.forEach((o, i) => {
      const a = before[i][0] - o.offsetLeft, b = before[i][1] - o.offsetTop
      if (a || b) o.animate([{ transform: `translate(${a}px, ${b}px)` }, { transform: 'none' }], { duration: 380, easing: 'cubic-bezier(.2, .9, .25, 1)' })
    })
    Glass.redraw(420)
  }
  drag.over = over
  element.style.transform = `translate(${left - dx - element.offsetLeft}px, ${top - dy - element.offsetTop}px)`
  Glass.redraw()
}
async function letGo() {
  const { element } = drag, from = element.style.transform
  const order = [...$('home').children].map(o => o.dataset.id)
  element.style.transform = ''
  await element.animate([{ transform: from }, { transform: 'none' }], { duration: calm ? 1 : 320, easing: 'cubic-bezier(.2, .9, .25, 1)' }).finished.catch(() => {})
  element.classList.remove('held'); element.querySelector(':scope > canvas')?.remove()
  drag = null; last.home = undefined
  if (order.join() !== (state.order || []).join()) { state.order = order; attempt('order', { order }) }
  render()
}
$('home').addEventListener('pointerdown', event => {
  const element = event.target.closest('#home > *')
  dragged = false
  if (!element || drag || event.button || event.target.closest('.minus')) return
  press = { element, x: event.clientX, y: event.clientY, id: event.pointerId, mouse: event.pointerType === 'mouse' }
  if (!press.mouse) press.timer = setTimeout(() => { if (!editing) $('edit').click(); pickUp(press) }, editing ? 160 : 450)
})
addEventListener('pointermove', event => {
  if (drag?.id === event.pointerId) { drag.x = event.clientX; drag.y = event.clientY; if (!drag.dropped) follow(); return }
  if (press?.id !== event.pointerId || Math.hypot(event.clientX - press.x, event.clientY - press.y) < 7) return
  if (press.mouse) { const p = press; pickUp(p); drag.x = event.clientX; drag.y = event.clientY; follow() } else { clearTimeout(press.timer); press = null }
})
for (const kind of ['pointerup', 'pointercancel']) addEventListener(kind, event => {
  if (press) { clearTimeout(press.timer); press = null }
  if (drag?.id === event.pointerId && !drag.dropped) { drag.dropped = true; letGo() }
})
addEventListener('touchmove', event => { if (drag) event.preventDefault() }, { passive: false })
$('home').addEventListener('contextmenu', event => { if (press || drag) event.preventDefault() })
$('home').addEventListener('dragstart', event => event.preventDefault())

async function refresh() {
  try {
    const response = await fetch('api/state')
    if (!response.ok || !response.headers.get('content-type').includes('json')) return location.reload() // Umbrel asks for its password again
    state = await response.json()
  } catch { $('offline').hidden = !state; Glass.redraw(100); return }
  $('offline').hidden = true
  for (const [id, want] of Object.entries(wanted)) if (Date.now() > want.until || state.home.things.find(t => t.id === id)?.on === want.on) delete wanted[id]
  if (paper !== state.paper) { paper = state.paper; Glass.setPaper(paper && 'api/paper?' + paper) }
  if (shownMessages !== undefined && state.pc.messages > shownMessages) say(state.pc.message)
  shownMessages = state.pc.messages
  render()
  if (opened && sheets[opened].live) put('sheetBody', sheets[opened].html())
}

// ---- Sheets

const head = name => `<div class="head"><h2>${esc(name)}</h2><button class="action main" data-do="close">Done</button></div>`
const row = (left, right = '') => `<div class="row"><div>${left}</div>${right}</div>`
const sheets = {
  batteries: { live: true, html: () => head('Devices')
    + (state.home.batteries.length ? '<h3>Batteries</h3><div class="list">' + state.home.batteries.map(b => row(`${esc(b.name)}<small>${b.charging ? 'Charging, u' : 'U'}pdated ${ago(b.updated)}</small>`, `<b>${b.level}%</b>`)).join('') + '</div>' : '')
    + `<p class="note">${state.home.problem === 'setup' ? 'Connect Home Assistant in Settings. ' : esc(state.home.problem)} Batteries come from the Home Assistant app on each device. iPhones and iPads only send theirs now and then to save power.</p>`
    + (state.pc.online && state.pc.report.stats.tailnet ? '<h3>Tailscale</h3><div class="list">' + state.pc.report.stats.tailnet.map(p => row(`${esc(p.name)}<small>${esc(p.os)}</small>`, `<b class="dot ${p.online ? 'up' : ''}"></b>${p.online ? 'Online' : 'Offline'}`)).join('') + '</div>' : '') },
  pc: { live: true, html() {
    const { pc } = state, s = pc.report.stats, g = s.gpu
    if (!pc.known) return sheets.settings.html()
    return head(pc.report.name) + (pc.online ? '<div class="list">' + row('Processor', `<b>${Math.round(s.cpu)}%</b>`) + row('Memory', `<b>${gb(s.memoryUsed)} of ${gb(s.memoryTotal)}</b>`)
      + (g ? row(esc(g.name) + `<small>${Math.round(g.temperature)}°${g.power ? `, ${Math.round(g.power)} W` : ''}</small>`, `<b>${Math.round(g.load)}%</b>`) + row('Graphics memory', `<b>${gb(g.memoryUsed * 2 ** 20)} of ${gb(g.memoryTotal * 2 ** 20)}</b>`) : '')
      + '</div><h3>Drives</h3><div class="list">' + s.drives.map(d => row(`${esc(d.name)}<div class="meter"><i style="width:${share(d.used, d.total)}%"></i></div>`, `<b>${gb(d.total - d.used)} free</b>`)).join('')
      + '</div><div class="buttons"><button class="action danger" data-pc="pc/shut_down">Shut down</button><button class="action" data-pc="pc/cancel_shut_down">Cancel shutdown</button></div><p class="note">You have 10 seconds to cancel. Unsaved work stops the shutdown.</p>'
      : `<p class="note">Off. Last on ${ago(pc.seen)}.</p><div class="buttons"><button class="action main" data-do="wake">Turn on</button></div>`)
  } },
  gaming: { live: true, html() {
    const { play, pc } = state, most = Math.max(...play.days.map(d => d.seconds), 3600)
    return head('Gaming') + `<div class="bars" style="height:150px">${play.days.map(d => `<div><i style="height:${Math.round(100 * d.seconds / most)}%"></i>${new Date(d.day + 'T12:00').toLocaleDateString('en', { weekday: 'short' })}</div>`).join('')}</div>`
      + '<h3>Last 7 days</h3>' + (play.games.length ? '<div class="list">' + play.games.map(g => `<div class="row">${face(pc.apps.find(a => a.name === g.name) || { name: g.name, game: true })}<div>${esc(g.name)}</div><b>${span(g.seconds)}</b></div>`).join('') + '</div>' : '<p class="note">Nothing played yet. Time counts while a game runs on the PC.</p>')
  } },
  umbrel: { live: true, html() {
    const m = state.machine
    return head('Umbrel') + '<div class="list">' + row('Processor' + (m.temperature ? `<small>${Math.round(m.temperature)}°</small>` : ''), `<b>${Math.round(m.cpu)}%</b>`) + row('Memory', `<b>${gb(m.memoryUsed)} of ${gb(m.memoryTotal)}</b>`)
      + row('Storage', `<b>${gb(m.diskTotal - m.diskUsed)} free of ${gb(m.diskTotal)}</b>`) + row('On for', `<b>${span(m.uptime)}</b>`) + `</div><div class="buttons"><a class="action" style="color:inherit;text-decoration:none" href="http://${location.hostname}" target="_blank" rel="noopener">Open Umbrel</a></div>`
  } },
  sites: { live: true, html: () => head('Websites') + '<div class="list">' + state.sites.map(s => row(`${esc(s.name)}<small>${esc(s.url)}</small>`, `<b class="dot ${s.checked ? s.up ? 'up' : 'down' : ''}"></b><a class="action" style="color:inherit;text-decoration:none" href="${esc(s.url)}" target="_blank" rel="noopener">Open</a>`)).join('') + '</div><p class="note">Checked every minute from the Umbrel.</p>' },
  hidden: { html() {
    const all = [...Object.entries(widgets).map(([id, w]) => ({ id, name: w.name })), { id: 'remote', name: 'Remote' }, ...state.home.things, ...state.pc.apps].filter(i => state.hidden.includes(i.id))
    return head('Hidden') + (all.length ? '<div class="list">' + all.map(i => row(esc(i.name), `<button class="action" data-show="${esc(i.id)}">Show</button>`)).join('') + '</div>' : '<p class="note">Nothing is hidden. Tap the minus on something to hide it.</p>')
  } },
  settings: { html() {
    const windows = /Windows/.test(navigator.userAgent)
    return head('Settings') + `<h3>PC</h3><div class="list">${row(state.pc.known ? `${esc(state.pc.report.name)}<small>${state.pc.online ? 'Connected' : 'Off, or Hub is closed'}</small>` : 'Not connected', `<button class="action" data-do="pair" ${windows ? '' : 'disabled'}>Connect this PC</button>`)}</div>
      <p class="note">${windows ? 'Install Hub on this PC first. Connecting again replaces the old connection.' : 'Open this page on the PC to connect it.'}</p>
      <h3>Home Assistant</h3><form id="homeForm"><div class="list"><label>Address<input name="url" value="${esc(state.homeURL)}" inputmode="url" autocapitalize="off" required></label>
      <label>Access token<input name="token" type="password" autocomplete="off" placeholder="${state.homeSet ? 'Saved' : 'Paste it here'}"></label>
      ${state.home.wakers.length ? `<label>Turns on the PC<select name="wake"><option value="">Automatic</option>${state.home.wakers.map(w => `<option value="${esc(w.id)}" ${w.id === state.wake ? 'selected' : ''}>${esc(w.name)} (${esc(w.kind)})</option>`).join('')}</select></label>` : ''}</div>
      <p class="note">In Home Assistant, open your profile, then Security, and create a long-lived access token.</p><div class="buttons"><button class="action main">Save</button></div></form>
      <h3>Websites</h3><div class="list">${state.allSites.map((s, i) => row(`${esc(s.name)}<small>${esc(s.url)}</small>`, `<button class="action" data-site="${i}">Remove</button>`)).join('')}
      <form id="siteForm"><label>Add a website<input name="url" placeholder="example.com" inputmode="url" autocapitalize="off" required></label><label>Name<input name="name" placeholder="Optional"></label><div class="buttons" style="margin:4px 0 14px"><button class="action">Add</button></div></form></div>
      <p class="note">Hub ${esc(state.version)}</p>`
  } },
}
function openSheet(name, from) {
  if (name === 'remote') return location.href = 'remote.html'
  opened = name
  last.sheetBody = undefined
  put('sheetBody', sheets[name].html())
  const sheet = $('sheet')
  if (!sheet.open) {
    sheet.showModal()
    // It grows out of what was tapped
    const a = from?.getBoundingClientRect(), b = sheet.getBoundingClientRect()
    if (a && !calm) sheet.animate([{ transform: `translate(${a.x + a.width / 2 - b.x - b.width / 2}px, ${a.y + a.height / 2 - b.y - b.height / 2}px) scale(${a.width / b.width}, ${a.height / b.height})`, opacity: 0 }, { opacity: 1, offset: .35 }, { transform: 'none', opacity: 1 }], { duration: 420, easing: 'cubic-bezier(.2, .9, .25, 1)' })
  }
  $('sheetBody').scrollTop = 0
}
function closeSheet() {
  const sheet = $('sheet')
  sheet.animate([{}, { transform: 'scale(.94)', opacity: 0 }], { duration: 150, easing: 'ease-in' }).onfinish = () => { sheet.close(); opened = null }
}

// ---- Taps

const setHidden = hidden => { state.hidden = hidden; render(); attempt('hidden', { hidden }) }
const commands = {
  close: closeSheet,
  wake: () => attempt('wake', {}, 'Turning on the PC'),
  async pair() {
    if (state.pc.online && !confirm('Replace the PC that is connected now?')) return
    const tab = open('about:blank') // Before waiting, or the browser blocks it
    try {
      const { key } = await post('pair')
      const link = btoa(JSON.stringify({ server: `http://${location.hostname}:${state.agent}`, key }))
      if (tab) tab.location = 'http://127.0.0.1:47600/#connect=' + link
    } catch (error) { tab?.close(); say(error.message) }
  },
}
function tap(target, event) {
  const hit = target.closest('[data-hide],[data-do],[data-pc],[data-show],[data-site],[data-thing],[data-app],[data-open]')
  if (!hit || !state) return
  const d = hit.dataset
  if (d.hide) return setHidden([...state.hidden, d.hide])
  if (d.do) return commands[d.do]()
  if (d.pc) return attempt('pc', { command: d.pc })
  if (d.show) { setHidden(state.hidden.filter(id => id !== d.show)); return openSheet('hidden') }
  if (d.site) return attempt('sites', { sites: state.allSites.filter((_, i) => i != d.site) }).then(async () => { await refresh(); openSheet('settings') })
  if (editing) return
  if (d.thing) {
    const on = !(wanted[d.thing]?.on ?? state.home.things.find(t => t.id === d.thing).on)
    wanted[d.thing] = { on, until: Date.now() + 6000 } // Shows it right away
    render()
    return attempt('home', { id: d.thing, action: on ? 'turn_on' : 'turn_off' }).then(ok => { if (!ok) { delete wanted[d.thing]; render() } })
  }
  if (d.app) {
    const app = state.pc.apps.find(a => a.id === d.app)
    return state.pc.online ? attempt('pc', { command: 'open/' + d.app }, `Opening ${app.name} on the PC`) : openSheet('pc', hit)
  }
  if (d.open) openSheet(d.open, hit)
}
document.addEventListener('click', event => { if (dragged) { dragged = false; return } tap(event.target, event) })
document.addEventListener('keydown', event => {
  if ((event.key === 'Enter' || event.key === ' ') && event.target.matches('[role=button],[role=switch]')) { event.preventDefault(); tap(event.target, event) }
})
$('sheet').addEventListener('click', event => { if (event.target === $('sheet')) closeSheet() })
$('sheet').addEventListener('close', () => { opened = null })
$('add').onclick = event => openSheet('hidden', event.currentTarget)
$('edit').onclick = () => {
  editing = !editing
  document.body.classList.toggle('editing', editing)
  $('edit').textContent = editing ? 'Done' : 'Edit'
  $('add').hidden = !editing
  if (state) render()
  Glass.redraw(200)
}
document.addEventListener('submit', async event => {
  event.preventDefault()
  const form = event.target, data = Object.fromEntries(new FormData(form)), button = form.querySelector('button')
  button.disabled = true
  const ok = form.id === 'homeForm' ? await attempt('homeassistant', { url: data.url, token: data.token, wake: data.wake || '' }, 'Home Assistant is connected')
    : await attempt('sites', { sites: [...state.allSites, { name: data.name, url: data.url }] }, 'Added')
  button.disabled = false
  if (ok) { await refresh(); openSheet('settings') }
})

// ---- Time

function tick() {
  const now = new Date()
  $('clock').textContent = now.toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
  $('date').children[0].textContent = now.toLocaleDateString('en', { weekday: 'long' })
  $('date').children[1].textContent = now.toLocaleDateString('en', { month: innerWidth < 720 ? 'short' : 'long', day: 'numeric' })
}
tick()
setInterval(tick, 1000)
setInterval(() => { if (!document.hidden) { refresh(); if (editing) Glass.redraw() } }, 3000)
document.addEventListener('visibilitychange', () => { if (!document.hidden) refresh() })
Glass.setPaper('').then(refresh)
