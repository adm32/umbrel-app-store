const $ = id => document.getElementById(id)
const root = document.documentElement
const options = { speed: 5, natural: true, lefty: false, ...JSON.parse(localStorage.getItem('remote') || '{}') }
function keep() { localStorage.setItem('remote', JSON.stringify(options)); root.classList.toggle('lefty', options.lefty) }
keep()

// ---- The connection. It only stays open while the page is visible.

let socket, wait = 300, retry, pc = '', name = 'PC', heard = 0, waking = 0, connecting = false
const ready = () => pc === 'ready' && socket?.readyState === 1
function send(message) { if (ready()) socket.send(JSON.stringify(message)) }

async function connect() {
  clearTimeout(retry)
  if (document.hidden || connecting || socket) return
  connecting = true
  try {
    const answer = await fetch('api/remote', { method: 'POST', headers: { 'X-Hub': '1' }, redirect: 'manual' })
    if (answer.type === 'opaqueredirect' || answer.status === 401) return location.reload() // Umbrel wants a login
    if (!answer.ok) throw answer.status
    const { ticket } = await answer.json()
    const s = socket = new WebSocket(new URL('api/remote/' + ticket, location.href.replace(/^http/, 'ws')))
    s.onopen = () => { heard = Date.now(); wait = 300 }
    s.onmessage = event => { heard = Date.now(); hear(JSON.parse(event.data)) }
    s.onclose = () => { if (socket === s) lost() }
  } catch { lost() } finally { connecting = false }
}
function lost() {
  const old = socket
  socket = null
  old?.close()
  show('lost')
  clearTimeout(retry)
  if (!document.hidden) retry = setTimeout(connect, wait)
  wait = Math.min(wait * 2, 4000)
}
let covering
function show(state) {
  pc = state
  root.classList.toggle('ready', state === 'ready')
  document.querySelector('#status b').textContent = name
  document.querySelector('#status small').textContent = state === 'ready' ? '' : state === 'off' ? waking ? 'Starting…' : 'Off' : state === 'closed' ? 'Not allowed' : 'Connecting…'
  if (state === 'ready') waking = 0
  clearTimeout(covering)
  if (state === 'lost') { covering = setTimeout(() => cover('Connecting…', "If this takes long, check that this device is on your Wi-Fi or Tailscale."), 1500); return }
  if (state === 'off') cover(waking ? 'Starting…' : name + ' is off', waking ? 'This takes about a minute.' : '', waking ? '' : 'Turn on', async () => {
    try {
      const answer = await fetch('api/wake', { method: 'POST', headers: { 'X-Hub': '1' }, body: '{}' })
      if (!answer.ok) throw new Error(await answer.text())
      waking = Date.now()
      show('off')
    } catch (error) { toast(error.message) }
  })
  else if (state === 'closed') cover('Not allowed yet', `On ${name}, open Hub from the Start menu and turn on Remote there.`)
  else $('cover').hidden = true
}
function cover(title, text, button, press) {
  const box = $('cover').firstElementChild
  box.children[0].textContent = title
  box.children[1].textContent = text
  box.children[2].hidden = !button
  box.children[2].textContent = button
  box.children[2].onclick = press
  $('cover').hidden = false
}
function hear(message) {
  if (message.pc) {
    name = message.name || 'PC'
    if (waking && Date.now() - waking > 180e3) waking = 0
    if (message.pc !== pc || message.pc === 'off') show(message.pc)
  }
  if (message.p === pinged && ready()) document.querySelector('#status small').textContent = Math.round(performance.now() - message.p / 1000) + ' ms'
  if (message.f) front?.(message.f)
  if (message.e) toast(message.e)
}
let pinged = 0
setInterval(() => {
  if (document.hidden) return
  if (socket?.readyState === 1) {
    if (Date.now() - heard > 9000) return lost()
    socket.send('?')
    pinged = Math.round(performance.now() * 1000)
    send({ p: pinged })
  }
}, 3000)
document.addEventListener('visibilitychange', () => {
  letGo()
  if (!document.hidden) { wait = 300; connect() } else { const old = socket; socket = null; old?.close() }
})
addEventListener('online', connect)

let hideToast
function toast(text) {
  let t = $('toast')
  if (!t) { t = document.createElement('div'); t.id = 'toast'; t.role = 'status'; $('app').append(t) }
  t.textContent = text
  t.hidden = false
  clearTimeout(hideToast)
  hideToast = setTimeout(() => t.hidden = true, 3500)
}

// ---- The trackpad

const SLOP = 7, TAP = 260
const fingers = new Map()
let most = 0, began = 0, far = 0, lastTap = 0, mode = '', dragging = false, holdTimer
let restX = 0, restY = 0, wheelX = 0, wheelY = 0, speedX = 0, speedY = 0, glide

function move(dx, dy, ms) {
  const fast = Math.hypot(dx, dy) / Math.max(ms, 4) // Slow is exact, fast goes across the whole screen
  const gain = (.35 + options.speed * .19) * (1 + Math.min(3, Math.max(0, fast - .15) * 1.7))
  restX += dx * gain
  restY += dy * gain
  flush()
}
let flushing
function flush() {
  flushing = 0
  if (!ready()) return restX = restY = wheelX = wheelY = 0
  if (socket.bufferedAmount > 1500) return flushing ||= setTimeout(flush, 15) // A slow network: fewer, bigger steps
  const x = Math.trunc(restX), y = Math.trunc(restY), wx = Math.trunc(wheelX), wy = Math.trunc(wheelY)
  if (x || y) { send({ m: [x, y] }); restX -= x; restY -= y }
  if (wx || wy) { send({ w: [wx, wy] }); wheelX -= wx; wheelY -= wy }
}
function scroll(dx, dy) {
  const way = options.natural ? 1 : -1
  wheelX -= dx * 2.6 * way
  wheelY += dy * 2.6 * way
  flush()
}
function click(button) { send({ b: [button, 1] }); send({ b: [button, 0] }) }
function startDrag() { if (!dragging && mode === 'second') { mode = 'move'; dragging = true; $('pad').classList.add('drag'); send({ b: [0, 1] }) } }
function endDrag() { if (dragging) { dragging = false; $('pad').classList.remove('drag'); send({ b: [0, 0] }) } }
function letGo() { fingers.clear(); mode = ''; endDrag(); clearTimeout(holdTimer); cancelAnimationFrame(glide); send({ r: true }); document.querySelectorAll('.down').forEach(b => b.classList.remove('down')); clearInterval(repeating) }

const pad = $('pad')
pad.addEventListener('pointerdown', event => {
  event.preventDefault()
  try { pad.setPointerCapture(event.pointerId) } catch {}
  cancelAnimationFrame(glide)
  if (keyboard && visualViewport.height < 420) field.blur() // Else there is hardly any trackpad left
  root.classList.add('used')
  if (!fingers.size) {
    most = far = 0
    began = event.timeStamp
    mode = began - lastTap < 300 ? 'second' : 'move'
    if (mode === 'second') holdTimer = setTimeout(startDrag, 180)
  }
  fingers.set(event.pointerId, { x: event.clientX, y: event.clientY, at: event.timeStamp })
  most = Math.max(most, fingers.size)
  if (fingers.size === 2 && !dragging) { clearTimeout(holdTimer); mode = 'scroll'; speedX = speedY = 0 }
})
pad.addEventListener('pointermove', event => {
  const finger = fingers.get(event.pointerId)
  if (!finger) return
  const dx = event.clientX - finger.x, dy = event.clientY - finger.y, ms = event.timeStamp - finger.at
  if (!dx && !dy) return
  finger.x = event.clientX; finger.y = event.clientY; finger.at = event.timeStamp
  far += Math.hypot(dx, dy)
  if (far < (event.timeStamp - began > TAP ? 2 : SLOP)) return // Else a tap would also move the pointer
  if (mode === 'second') { clearTimeout(holdTimer); startDrag() }
  if (mode === 'move') move(dx, dy, ms)
  else if (mode === 'scroll' && fingers.size >= 2) {
    const n = fingers.size
    scroll(dx / n, dy / n)
    const share = Math.min(1, ms / 60)
    speedX += (dx / Math.max(ms, 4) - speedX) * share
    speedY += (dy / Math.max(ms, 4) - speedY) * share
  }
})
function up(event) {
  if (!fingers.delete(event.pointerId)) return
  if (mode === 'scroll' && fingers.size === 1) {
    mode = 'over' // The finger that is left doesn't move the pointer
    const idle = event.timeStamp - [...fingers.values()][0].at
    if (far >= SLOP && idle < 60 && Math.hypot(speedX, speedY) > .25) coast()
  }
  if (fingers.size) return
  clearTimeout(holdTimer)
  if (dragging) { endDrag(); lastTap = 0 }
  else if (event.type === 'pointerup' && far < SLOP && event.timeStamp - began < TAP) {
    click([0, 1, 2][most - 1] ?? 0)
    lastTap = most === 1 ? event.timeStamp : 0
  } else lastTap = 0
  mode = ''
}
pad.addEventListener('pointerup', up)
pad.addEventListener('pointercancel', up)
pad.addEventListener('wheel', event => { event.preventDefault(); wheelY -= event.deltaY; wheelX += event.deltaX; flush() }, { passive: false })
function coast() {
  let last = 0
  const step = now => {
    const ms = last ? Math.min(now - last, 40) : 16
    last = now
    scroll(speedX * ms, speedY * ms)
    const slower = Math.exp(-ms / 320)
    speedX *= slower; speedY *= slower
    if (Math.hypot(speedX, speedY) > .02) glide = requestAnimationFrame(step)
  }
  glide = requestAnimationFrame(step)
}
for (const type of ['contextmenu', 'gesturestart', 'selectstart', 'dblclick']) document.addEventListener(type, event => { if (event.target !== $('text')) event.preventDefault() })

// ---- Buttons and keys

const holding = new Set()
function press(names) { send({ k: [...new Set([...holding, ...names])] }); clearHolding() }
function clearHolding() { holding.clear(); document.querySelectorAll('[data-hold]').forEach(b => b.setAttribute('aria-pressed', false)) }
$('shortcuts').innerHTML = [['Copy', 'ctrl c'], ['Paste', 'ctrl v'], ['Undo', 'ctrl z'], ['Select all', 'ctrl a'], ['Desktop', 'win d'], ['Alt + Tab', 'alt tab'], ['Close window', 'alt f4'], ['Full screen', 'f11'], ['Screenshot', 'win shift s'], ['Task Manager', 'ctrl shift esc'], ['New tab', 'ctrl t'], ['Close tab', 'ctrl w'], ['Back', 'back'], ['Page up', 'pageup'], ['Page down', 'pagedown']]
  .map(([label, keys]) => `<button data-k="${keys}">${label}</button>`).join('')

let repeating
document.addEventListener('pointerdown', event => {
  const button = event.target.closest('button')
  if (!button) return
  const { button: which, k, hold } = button.dataset
  if (which || k || hold) { button.classList.add('down'); if (document.activeElement === $('text')) event.preventDefault() } // Keeps the keyboard open
  if (which) {
    try { button.setPointerCapture(event.pointerId) } catch {}
    send({ b: [+which, 1] })
    button.onpointerup = button.onpointercancel = () => { button.onpointerup = button.onpointercancel = null; send({ b: [+which, 0] }) }
  } else if (k && 'repeat' in button.dataset) {
    const names = [...holding, k]
    press([k])
    clearInterval(repeating)
    const start = Date.now()
    repeating = setInterval(() => { if (Date.now() - start > 380) send({ k: names }) }, 70)
  }
})
for (const type of ['pointerup', 'pointercancel']) document.addEventListener(type, () => { clearInterval(repeating); document.querySelectorAll('.down').forEach(b => b.classList.remove('down')) })
document.addEventListener('click', event => {
  const button = event.target.closest('button')
  if (!button) return
  const { k, hold, panel } = button.dataset
  if (k && !('repeat' in button.dataset)) press(k.split(' '))
  if (hold) { holding.has(hold) ? holding.delete(hold) : holding.add(hold); button.setAttribute('aria-pressed', holding.has(hold)) }
  if (panel) {
    for (const other of ['media', 'keys']) {
      const open = other === panel && $(other).hidden
      $(other).hidden = !open
      document.querySelector(`[data-panel=${other}]`).setAttribute('aria-pressed', open)
    }
    clearHolding()
    if ($('keys').hidden) field.blur(); else openKeyboard()
  }
})
// With the arrow keys and Enter of a real keyboard
document.addEventListener('keydown', event => {
  const button = event.target.closest?.('button[data-repeat]')
  if (button && (event.key === 'Enter' || event.key === ' ')) press([button.dataset.k])
})

// ---- Typing: the field shows what was typed, and every change goes to the PC. The mark at its start
// makes Backspace noticeable in an empty field.

const MARK = '\u200b', field = $('text')
let typed = MARK, composing = false
function restart() { field.value = typed = MARK; if (document.activeElement === field) field.setSelectionRange(1, 1) }
restart()

// An iPhone only shows its keyboard when a tap selects the field. If it is selected already, for
// example because a script did that, a tap does nothing. So it is never left selected without a keyboard.
let keyboard = false
const tallest = {}
field.addEventListener('pointerdown', () => { if (!keyboard && document.activeElement === field) field.blur() })
function openKeyboard() {
  field.focus({ preventScroll: true })
  setTimeout(() => { if (!keyboard && !field.dataset.tapped) field.blur() }, 900)
}
field.addEventListener('click', () => { field.dataset.tapped = 1; if (document.activeElement !== field) field.focus({ preventScroll: true }) })
field.addEventListener('input', () => {
  const now = field.value
  if (!now.startsWith(MARK)) {
    const rest = now.replaceAll(MARK, '')
    if (now.includes(MARK)) { // Typed in front of the mark
      field.value = MARK + rest
      field.setSelectionRange(field.value.length, field.value.length)
      return change(field.value)
    }
    // Backspace took the mark, or everything was replaced
    send({ x: Math.max(1, [...typed].length - 1), t: rest })
    field.value = typed = MARK + rest
    field.setSelectionRange(field.value.length, field.value.length)
    return
  }
  if (now.includes('\n')) {
    change(now.slice(0, now.indexOf('\n')))
    press(['enter'])
    const rest = now.slice(now.indexOf('\n') + 1)
    restart()
    if (rest) { send({ t: rest }); field.value = typed = MARK + rest }
    return
  }
  const added = now.startsWith(typed) ? now.slice(typed.length) : ''
  if (holding.size && /^[a-z0-9]$/i.test(added)) { // Like Ctrl + C
    press([added.toLowerCase()])
    field.value = typed
    return
  }
  change(now)
  if (typed.length > 400) restart()
})
function change(now) {
  const a = [...typed], b = [...now]
  let same = 0
  while (same < a.length && same < b.length && a[same] === b[same]) same++
  const erase = a.length - same, text = b.slice(same).join('')
  if (erase || text) send({ ...(erase ? { x: erase } : {}), ...(text ? { t: text } : {}) })
  typed = now
}
// Nothing moves while the finger is still on the field, so this only follows the keyboard itself
field.addEventListener('focus', () => setTimeout(() => { if (document.activeElement === field && field.selectionStart < 1) field.setSelectionRange(field.value.length, field.value.length) }, 60))
field.addEventListener('blur', () => { delete field.dataset.tapped; restart(); setTimeout(fit, 60) })
function fit() {
  const v = visualViewport
  if (v) {
    tallest[innerWidth] = Math.max(tallest[innerWidth] || 0, v.height)
    keyboard = document.activeElement === field && tallest[innerWidth] - v.height > 120
    root.classList.toggle('typing', keyboard)
  }
  root.style.setProperty('--height', (v ? v.height : innerHeight) + 'px')
  $('app').style.transform = v?.offsetTop ? `translateY(${v.offsetTop}px)` : ''
  scrollTo(0, 0)
}
visualViewport?.addEventListener('resize', fit)
visualViewport?.addEventListener('scroll', fit)
addEventListener('resize', fit)
fit()

// ---- Leaving a game

let front
const esc = text => String(text).replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`)
const ask = () => new Promise(done => {
  const mine = front = w => { if (front === mine) front = null; done(w) }
  send({ f: true })
  setTimeout(mine, 2500, null)
})
const sheet = $('sheet')
function open(html, actions) {
  sheet.innerHTML = html
  for (const [id, act] of Object.entries(actions)) $(id).onclick = act
  if (!sheet.open) sheet.showModal()
}
sheet.addEventListener('click', event => { if (event.target === sheet) sheet.close() })
$('exit').onclick = async () => {
  const w = await ask()
  if (!w) return toast(`${name} didn't answer`)
  if (!w.id) return toast('Nothing is open in front')
  open(`<h2>Close ${esc(w.name)}?</h2><p>It closes like with its own X. Save first if the game doesn't do that by itself.</p><button class="wide danger" id="yes">Close</button><button class="wide" id="desk">Only go to the desktop</button><button class="wide" id="no">Cancel</button>`, {
    no: () => sheet.close(),
    desk: () => { press(['win', 'd']); sheet.close() },
    yes: async () => {
      send({ c: w.id })
      $('yes').disabled = true
      $('yes').textContent = 'Closing…'
      for (let i = 0; i < 6 && sheet.open; i++) {
        await new Promise(done => setTimeout(done, 1000))
        const now = await ask()
        if (now && now.id !== w.id) { sheet.close(); return }
      }
      if (sheet.open) open(`<h2>${esc(w.name)} is still open</h2><p>It may be asking something on the screen. If it hangs, you can end it. What isn't saved is lost then.</p><button class="wide" id="no">Look at the screen</button><button class="wide danger" id="force">End it now</button>`, {
        no: () => sheet.close(), force: () => { send({ q: w.id }); sheet.close() },
      })
    },
  })
}
$('more').onclick = () => open(`<h2>Settings</h2><label>Pointer speed<input type="range" id="speed" min="1" max="10" value="${options.speed}"></label>
  <label>Natural scrolling<input type="checkbox" id="natural" ${options.natural ? 'checked' : ''}></label><label>Left-handed<input type="checkbox" id="lefty" ${options.lefty ? 'checked' : ''}></label>
  <button class="wide" id="hub">Open Hub</button><button class="wide danger" id="shut">Shut down ${esc(name)}</button><button class="wide" id="no">Done</button>`, {
  no: () => sheet.close(),
  hub: () => location.href = './',
  speed: null, natural: null, lefty: null,
  shut: () => open(`<h2>Shut down ${esc(name)}?</h2><p>It waits 10 seconds, so you can still stop it.</p><button class="wide danger" id="yes">Shut down</button><button class="wide" id="no">Cancel</button>`, {
    no: () => sheet.close(),
    yes: async () => {
      if (!await command('pc/shut_down')) return
      open(`<h2>Shutting down…</h2><button class="wide" id="no">Stop it</button>`, { no: () => { command('pc/cancel_shut_down'); sheet.close() } })
      setTimeout(() => sheet.close(), 9000)
    },
  }),
})
sheet.addEventListener('input', event => {
  const { id, type, checked, value } = event.target
  if (id in options) { options[id] = type === 'checkbox' ? checked : +value; keep() }
})
async function command(Command) {
  try {
    const answer = await fetch('api/pc', { method: 'POST', headers: { 'X-Hub': '1' }, body: JSON.stringify({ Command }) })
    if (!answer.ok) throw new Error(await answer.text())
    return true
  } catch (error) { toast(error.message); return false }
}

show('lost')
connect()
