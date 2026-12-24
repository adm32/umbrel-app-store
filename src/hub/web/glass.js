// Liquid glass. Every .glass element gets a lens that bends the wallpaper behind it. Safari can't do
// that in CSS, so WebGL draws it. The canvas scrolls with the page, so the glass never lags behind its text.
const Glass = (() => {
  const canvas = document.getElementById('glass'), page = document.getElementById('page'), paper = document.getElementById('paper')
  const gl = canvas.getContext('webgl2', { alpha: true, premultipliedAlpha: true, antialias: false, powerPreference: 'low-power' })
  if (!gl) document.documentElement.classList.add('no-gl')

  const vertex = `#version 300 es
  in vec2 corner; uniform vec4 box; uniform vec2 size; out vec2 at;
  void main() { vec2 p = mix(box.xy, box.zw, corner); at = p; gl_Position = vec4(p / size * vec2(2, -2) + vec2(-1, 1), 0, 1); }`
  const fragment = `#version 300 es
  precision highp float;
  in vec2 at; out vec4 result;
  uniform vec4 rect; uniform float radius, scale, power; uniform vec2 screen, shift, cover; uniform sampler2D paper;
  float shape(vec2 p) {
    vec2 q = abs(p) - rect.zw + radius, m = max(q, 0.);
    return min(max(q.x, q.y), 0.) + pow(pow(m.x, power) + pow(m.y, power), 1. / power) - radius;
  }
  vec3 see(vec2 p) {
    vec2 uv = ((p + shift) / screen - .5) * cover + .5;
    return texture(paper, 1. - abs(1. - mod(uv, 2.))).rgb;
  }
  // Every number here was measured from a recording of a macOS widget being dragged over a wallpaper
  void main() {
    vec2 p = at - rect.xy;
    float d = shape(p), inside = clamp(.5 - d * scale, 0., 1.);
    if (inside <= 0.) { result = vec4(0); return; }
    vec2 e = vec2(.5, 0);
    vec2 n = normalize(vec2(shape(p + e.xy) - shape(p - e.xy), shape(p + e.yx) - shape(p - e.yx)) + 1e-6);
    // The rim is a quarter circle in profile: flat in the middle, steep at the edge, so it shows what is further in
    float bevel = min(20.5, min(rect.z, rect.w)), t = clamp(1. + d / bevel, 0., 1.);
    vec2 from = at - n * (1. - sqrt(1. - t * t)) * bevel * 2.73;
    vec3 c = vec3(0);
    for (int i = 0; i < 16; i++) { float a = float(i) * 2.39996; c += see(from + vec2(cos(a), sin(a)) * sqrt(-2. * log(1. - (float(i) + .5) / 16.))); }
    c = mat3(.415, -.053, -.097, -.101, .262, -.373, -.093, .004, .68) * c / 16. + vec3(.0469, .0509, .0503);
    // Light catches only the edges that face up or down
    float depth = max(-d, 0.);
    c += vec3(.92, 1., 1.14) * n.y * n.y * (.25 * (1. - smoothstep(.2, 1.1, depth)) + .045 * exp(-depth / 2.4));
    result = vec4(clamp(c, 0., 1.) * inside, inside);
  }`

  let program, places, picture = null, until = 0, frame = 0
  function build() {
    program = gl.createProgram()
    for (const [kind, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]]) {
      const shader = gl.createShader(kind)
      gl.shaderSource(shader, source); gl.compileShader(shader)
      if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS) && !gl.isContextLost()) console.error(gl.getShaderInfoLog(shader))
      gl.attachShader(program, shader)
    }
    gl.linkProgram(program); gl.useProgram(program)
    places = Object.fromEntries(['box', 'size', 'rect', 'radius', 'scale', 'power', 'screen', 'shift', 'cover', 'paper'].map(n => [n, gl.getUniformLocation(program, n)]))
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer())
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]), gl.STATIC_DRAW)
    const corner = gl.getAttribLocation(program, 'corner')
    gl.enableVertexAttribArray(corner); gl.vertexAttribPointer(corner, 2, gl.FLOAT, false, 0, 0)
    gl.enable(gl.BLEND); gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA)
    if (picture) upload()
  }
  function upload() {
    gl.bindTexture(gl.TEXTURE_2D, gl.createTexture())
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, picture)
    gl.generateMipmap(gl.TEXTURE_2D)
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR)
    for (const side of [gl.TEXTURE_WRAP_S, gl.TEXTURE_WRAP_T]) gl.texParameteri(gl.TEXTURE_2D, side, gl.CLAMP_TO_EDGE)
  }

  function draw() {
    frame = 0
    if (!gl || !picture || gl.isContextLost()) return
    const at = page.getBoundingClientRect(), screen = paper.getBoundingClientRect(), width = document.documentElement.clientWidth
    const extra = innerHeight * .35, height = innerHeight + 2 * extra, top = -at.top - extra
    let scale = Math.min(devicePixelRatio || 1, 2)
    const w = Math.round(width * scale), h = Math.round(height * scale)
    if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; canvas.style.width = width + 'px'; canvas.style.height = height + 'px' }
    canvas.style.transform = `translate(${-at.left}px, ${top}px)`
    gl.viewport(0, 0, w, h); gl.clearColor(0, 0, 0, 0); gl.clear(gl.COLOR_BUFFER_BIT)
    gl.uniform2f(places.size, width, height); gl.uniform2f(places.screen, screen.width, screen.height); gl.uniform2f(places.shift, 0, -extra)
    gl.uniform1f(places.scale, scale)
    const wanted = screen.width / screen.height, has = picture.width / picture.height
    gl.uniform2f(places.cover, Math.min(1, wanted / has), Math.min(1, has / wanted))
    const held = document.querySelector('.glass.held')
    for (const element of [...document.querySelectorAll('.glass:not(.held)'), ...held ? [held] : []]) {
      const r = element.getBoundingClientRect(), edge = 1
      if (!r.width || r.bottom < -extra || r.top > innerHeight + extra) continue
      const y = r.top + extra
      gl.uniform4f(places.box, r.left - edge, y - edge, r.right + edge, y + r.height + edge)
      gl.uniform4f(places.rect, r.left + r.width / 2, y + r.height / 2, r.width / 2, r.height / 2)
      // Apple's corners start to curve earlier than a circle does; pills and circles stay round
      const half = Math.min(r.width, r.height) / 2, corner = parseFloat(getComputedStyle(element).borderTopLeftRadius), pill = corner >= half - 1
      gl.uniform1f(places.radius, pill ? half : corner * 1.16); gl.uniform1f(places.power, pill ? 2 : 2.4)
      gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4)
    }
    // What is being dragged carries its own copy, because it passes in front of icons and other widgets
    const copy = held?.querySelector('canvas')
    if (copy) {
      const r = held.getBoundingClientRect()
      copy.width = Math.round(r.width * scale); copy.height = Math.round(r.height * scale)
      copy.getContext('2d').drawImage(canvas, -r.left * scale, -(r.top + extra) * scale)
    }
    if (performance.now() < until) redraw()
  }
  function redraw(time = 0) {
    until = Math.max(until, performance.now() + time)
    frame ||= requestAnimationFrame(draw)
  }

  // A calm mountain dusk, until the PC sends its own wallpaper
  function mountains() {
    const c = document.createElement('canvas'), w = c.width = 1600, h = c.height = 1200, x = c.getContext('2d')
    const sky = x.createLinearGradient(0, 0, 0, h)
    for (const [at, color] of [[0, '#3c4f6e'], [.25, '#7d8fb0'], [.42, '#c9bfcb'], [.52, '#e6cdbf']]) sky.addColorStop(at, color)
    x.fillStyle = sky; x.fillRect(0, 0, w, h)
    let seed = 7
    const random = () => (seed = seed * 16807 % 2147483647) / 2147483647
    const layers = [['#a3a9c0', .44, 120], ['#8390ad', .5, 170], ['#5f7294', .58, 210], ['#41557a', .68, 200], ['#293b5c', .8, 180], ['#16243c', .93, 130]]
    for (const [color, base, tall] of layers) {
      let points = [random(), random()], rough = .5
      while (points.length < 1025) {
        points = points.flatMap((p, i) => i + 1 < points.length ? [p, (p + points[i + 1]) / 2 + (random() - .5) * rough] : [p])
        rough *= .52
      }
      x.beginPath(); x.moveTo(0, h)
      points.forEach((p, i) => x.lineTo(i / 1024 * w, base * h - (p - .3) * tall))
      x.lineTo(w, h); x.fillStyle = color; x.fill()
      const mist = x.createLinearGradient(0, base * h - tall * .2, 0, base * h + 190)
      mist.addColorStop(0, 'rgb(200 208 226 / 0)'); mist.addColorStop(1, 'rgb(190 202 224 / .3)')
      x.fillStyle = mist; x.fill()
    }
    return c
  }
  async function setPaper(url) {
    let source = null
    if (url) {
      const image = new Image()
      image.src = url
      try { await image.decode(); source = image } catch {}
    }
    if (source) {
      const c = document.createElement('canvas'), k = Math.min(1, 3840 / Math.max(source.naturalWidth, source.naturalHeight))
      c.width = Math.round(source.naturalWidth * k); c.height = Math.round(source.naturalHeight * k)
      c.getContext('2d').drawImage(source, 0, 0, c.width, c.height)
      picture = c; paper.style.backgroundImage = `url(${url})`
    } else {
      picture = mountains(); paper.style.backgroundImage = `url(${picture.toDataURL('image/jpeg', .9)})`
    }
    if (gl) upload()
    redraw()
  }

  if (gl) {
    build()
    canvas.addEventListener('webglcontextlost', e => e.preventDefault())
    canvas.addEventListener('webglcontextrestored', () => { build(); redraw() })
    addEventListener('scroll', () => redraw(150), { passive: true })
    addEventListener('resize', () => redraw(400))
    new ResizeObserver(() => redraw(100)).observe(page)
    for (const kind of ['transitionrun', 'animationstart', 'pointerdown', 'pointerup']) addEventListener(kind, () => redraw(650), { passive: true })
  }
  return { redraw, setPaper }
})()
