/* Aqua Head Spa Keszthely – demo. No dependencies. Language, price list, voucher, the hair in the hero. */
(function () {
  "use strict";
  var $ = function (s) { return document.querySelector(s); }, $$ = function (s) { return [].slice.call(document.querySelectorAll(s)); };
  var BOOK = "https://www.notino.hu/szalonok/aqua-head-spa-keszthely/", MAIL = "aquahskeszthely@gmail.com";
  var T = [{ min: 30, ft: 15990 }, { min: 45, ft: 18990 }, { min: 60, ft: 22990 }, { min: 80, ft: 26990 }, { min: 80, ft: 30990 }];
  var calm = matchMedia("(prefers-reduced-motion: reduce)").matches;
  var ft = function (n) { return String(n).replace(/(\d)(?=\d{3}$)/, "$1\u00a0") + "\u00a0Ft"; };
  var lang = "hu", J;

  /* ---------- language: Hungarian is in the page, the rest in nyelv.js ---------- */
  var KEYS = [["data-i", null], ["data-i-aria", "aria-label"], ["data-i-alt", "alt"]], hu = {};
  KEYS.forEach(function (k) { $$("[" + k[0] + "]").forEach(function (e) { hu[e.getAttribute(k[0])] = k[1] ? e.getAttribute(k[1]) : e.textContent; }); });
  function setLang(l) {
    lang = L[l] ? l : "hu"; J = L[lang].js;
    var t = L[lang].t || hu;
    KEYS.forEach(function (k) {
      $$("[" + k[0] + "]").forEach(function (e) {
        var v = t[e.getAttribute(k[0])] || hu[e.getAttribute(k[0])];
        if (k[1]) e.setAttribute(k[1], v); else e.textContent = v;
      });
    });
    document.documentElement.lang = lang;
    $$("[data-lang]").forEach(function (b) { b.setAttribute("aria-pressed", b.getAttribute("data-lang") === lang); });
    list(); picks(); voucher();
    try { localStorage.setItem("nyelv", lang); } catch (e) { /* private mode */ }
  }
  $$("[data-lang]").forEach(function (b) { b.addEventListener("click", function () { setLang(b.getAttribute("data-lang")); lastW = 0; size(); }); }); // other words, other line breaks: lay the hair out again

  /* ---------- price list: the strand is as long as the treatment ---------- */
  function list() {
    $("#list").innerHTML = T.map(function (t, i) {
      return '<article class="tr"><h3>' + J.names[i] + '</h3><p class="tr__ft">' + ft(t.ft) + '</p>' +
        '<div class="tr__line" style="--w:' + t.min / 80 * 100 + '%"><svg viewBox="0 0 300 10" preserveAspectRatio="none" aria-hidden="true"><path d="M0 5C40 0 70 9 120 6S210 1 300 5" vector-effect="non-scaling-stroke"/></svg></div>' +
        '<p class="tr__min">' + t.min + " " + J.min + "</p>" +
        '<p class="tr__plus">' + J.plus[i] + ' <span>' + J.from + J.slot[i] + ".</span></p>" +
        '<a class="tr__go" href="' + BOOK + '" target="_blank" rel="noopener" aria-label="' + J.names[i] + ", " + J.book + '">' + J.book + "</a></article>";
    }).join("");
  }

  /* ---------- voucher ---------- */
  function picks() {
    var s = $("#gPick"), v = s.selectedIndex < 0 ? 2 : s.selectedIndex;
    s.innerHTML = T.map(function (t, i) { return "<option value=" + i + ">" + J.names[i] + ", " + ft(t.ft) + "</option>"; }).join("");
    s.selectedIndex = v;
  }
  function voucher(ev) {
    var n = $("#gName").value.trim().replace(/\s+/g, " "), i = $("#gPick").selectedIndex;
    $("#vName").textContent = n || $("#gName").placeholder;
    $("#vName").classList.toggle("long", n.length > 14);
    $("#vPick").textContent = J.names[i] + ", " + T[i].min + " " + J.min;
    if (ev && !calm) { var c = $("#voucher"); c.classList.remove("nudge"); void c.offsetWidth; c.classList.add("nudge"); }
  }
  $("#gName").addEventListener("input", function () { voucher(); });
  $("#gPick").addEventListener("change", voucher);
  $("#giftForm").addEventListener("submit", function (e) {
    e.preventDefault();
    var i = $("#gPick").selectedIndex, n = $("#gName").value.trim().replace(/\s+/g, " ") || J.who;
    var b = J.mail.replace("{n}", n).replace("{t}", J.names[i]).replace("{p}", ft(T[i].ft).replace(/\u00a0/g, " "));
    location.href = "mailto:" + MAIL + "?subject=" + encodeURIComponent(J.sub + ", " + J.names[i]) + "&body=" + encodeURIComponent(b.replace(/\n/g, "\r\n"));
  });
  (function () { // the strands on the voucher
    var h = "", c = ["#2F7C86", "#1C5F6B", "#5FA3A8", "#D0A24E"];
    for (var i = 0; i < 34; i++) {
      var u = i / 33, x = 250 + u * 190, w = Math.sin(i * 12.9) * 16;
      h += '<path d="M' + x + " -10C" + (x - 6 + w) + " 70 " + (232 + u * 96 + w) + " 110 " + (240 + u * 84) + " 160S" + (170 + u * 210 - w) + " 230 " + (150 + u * 260) + ' 270" stroke="' + (i === 9 || i === 22 ? c[3] : c[i % 3]) + '" stroke-width="' + (i === 9 || i === 22 ? 1.8 : 1 + (i % 4) * .35) + '"/>';
    }
    $("#vHair").innerHTML = h;
  })();

  /* ---------- gallery ---------- */
  var big = $("#big");
  $$("[data-big]").forEach(function (b) {
    b.addEventListener("click", function () {
      if (!big.showModal) return;
      var im = $("#bigImg"), th = b.querySelector("img"); im.src = th.currentSrc || th.src; im.alt = th.alt; big.showModal(); im.src = b.getAttribute("data-big");
    });
  });
  big.addEventListener("click", function () { big.close(); });

  /* ---------- scrolling: the hair opens like a curtain, the gold strand is drawn, the dock comes and goes ----------
     While you scroll nothing is painted: the two halves of the hair are finished pictures and only slide apart. */
  var gold = $("#gold"), dock = $("#dock"), hero = $("#hero"), stage = $("#stage"), head = $("#head"), heroIn = $("#heroIn"), roomT = $("#roomT"), roomI = $("#room img");
  var where = $(".where"), gift = $(".gift"), tick = false, prog = 0, over = 0, goldP = -1, shut = null, sheet = $("#sheet");
  if (!calm) document.documentElement.classList.add("mo");
  var part = function (v, a, b) { return Math.max(0, Math.min(1, (v - a) / (b - a))); }, soft = function (v) { return v * v * (3 - 2 * v); };
  function slide(h, x, y, skew) { h.el.style.transform = "translate3d(" + x.toFixed(1) + "px," + y.toFixed(1) + "px,0) " + (wide ? "skewX(" : "skewY(") + skew.toFixed(2) + "deg)"; }
  function scrolled() {
    tick = false;
    var vh = innerHeight, h = hero.getBoundingClientRect();
    if (!calm) {
      var p0 = prog; prog = part(-h.top, over, h.height - stage.offsetHeight + over);
      if (prog !== p0 || prog === 0) {
        var open = soft(part(prog, .05, .74)), t = part(prog, .02, .2);
        head.style.transform = "translate3d(0," + -102 * soft(part(prog, .03, .2)) + "%,0)";
        heroIn.style.opacity = 1 - t; heroIn.style.transform = "translate3d(0," + -90 * t + "px,0)"; heroIn.style.visibility = t === 1 ? "hidden" : "";
        slide(HA, wide ? -open * W * .94 : 0, wide ? 0 : -open * HA.go, wide ? 13 * open : -9 * open);
        slide(HB, wide ? open * W * .62 : 0, wide ? 0 : open * HB.go, wide ? -13 * open : 9 * open);
        HA.el.style.visibility = HB.el.style.visibility = open === 1 ? "hidden" : "";
        roomT.style.opacity = part(prog, .56, .72); roomT.style.transform = "translate3d(0," + 24 * (1 - soft(part(prog, .56, .76))) + "px,0)";
        roomI.style.transform = "scale(" + (1.1 - .1 * open) + ")";
        if (prog > .02) hint.classList.add("off");
      }
      if (shut !== (prog === 0)) { // at rest a white sheet hides the picture; when you leave the top, the halves get their white backs once
        shut = prog === 0; sheet.style.visibility = shut ? "" : "hidden"; draw(HA); draw(HB);
      }
      if (shut) kick();
    }
    if (h.bottom > vh * 1.1 && goldP === 0) return; // still in the opening: nothing below has to move
    var r = gold.getBoundingClientRect(), p = calm ? 1 : part(vh * .72 - r.top, 0, r.height);
    if (p !== goldP) { goldP = p; gold.style.clipPath = "inset(0 -10px " + (100 - p * 100) + "% -10px)"; }
    var f = gift.getBoundingClientRect(); // not over the voucher form: one button at a time
    dock.classList.toggle("on", h.bottom < vh * .35 && where.getBoundingClientRect().top > vh * .8 && !(f.top < vh * .6 && f.bottom > vh * .7));
  }
  addEventListener("scroll", function () { if (!tick) { tick = true; requestAnimationFrame(scrolled); } }, { passive: true });

  /* ---------- the hair: strands that float, and part around your finger ---------- */
  function half(id) { var e = $(id), c = e.querySelector("canvas"); return { el: e, cv: c, g: c.getContext("2d"), fill: e.querySelector("i"), S: [], edge: [] }; }
  var HA = half("#ha"), HB = half("#hb"), hint = $("#comb"), N = 24, W = 0, H = 0, on = true, raf = 0, wide = true;
  var ptr = { x: -999, y: -999, vx: 0, vy: 0, live: 0 }, even = false, last = 0, time = 0, beat = 16, beats = 0, still = false;
  var TONES = ["#08303A", "#0D4651", "#0D4651", "#15606C", "#2F7C86", "#7DB2B5"], WID = [.6, .9, 1.3, 1.9];
  function rnd(i) { var x = Math.sin(i * 127.1 + 11.7) * 43758.5453; return x - Math.floor(x); }
  function bez(a, b, c, d, t) { var m = 1 - t; return m * m * m * a + 3 * m * m * t * b + 3 * m * t * t * c + t * t * t * d; }
  function strand(P, i, o) {
    var s = { P: P, a: rnd(i + 500) * 6.283, f: .5 + rnd(i + 77) * .6, x: new Float32Array(N), y: new Float32Array(N), ox: new Float32Array(N), oy: new Float32Array(N), vx: new Float32Array(N), vy: new Float32Array(N) };
    for (var k in o) s[k] = o[k];
    return s;
  }
  function place(e, x, y, w, h) { e.style.left = x + "px"; e.style.top = y + "px"; e.style.width = Math.max(0, w) + "px"; e.style.height = Math.max(0, h) + "px"; }
  function build() {
    wide = innerWidth > 860; N = wide ? 22 : 18;
    var sh = heroIn.style.transform; heroIn.style.transform = "none";
    var r = stage.getBoundingClientRect(), hr = heroIn.getBoundingClientRect(), gr = gold.getBoundingClientRect(), gx = gr.left + gr.width / 2 - r.left, h1 = $("#h1").getBoundingClientRect().top - r.top;
    heroIn.style.transform = sh;
    over = calm ? 0 : Math.max(0, -parseFloat(getComputedStyle(stage).top) || 0); // a very low screen scrolls down to the end of the stage first
    var Y0 = head.offsetHeight, up = 0; W = r.width; H = Math.ceil(calm ? hr.bottom - r.top : r.height);
    hint.style.top = wide ? "" : h1 - 50 + "px"; hint.hidden = calm || (!wide && h1 - Y0 < 150); // no room for the hint on the smallest phones
    // on a phone the lower half slides down, so its strands begin well above the screen
    var A = (h1 - Y0) / .46, M = wide ? 40 : Math.round(W * .45), n = wide ? 250 : 150, base = function (u, j, k) {
      return wide ? [W * (.60 + u * .50), -30, W * (.63 + u * .30 + j * .03), H * .36, W * (.60 + u * .15 + j * .05), H * .68, W * (.34 + u * .58 + j * .12), H * (1.12 - .10 * Math.abs(u - .5))]
        : [W * (.62 + u * 1.15), -M, W * (.30 + u * .85 + j * .05), Y0 * .55, W * (.16 + u * .50 + j * .06), Y0 + A * (.23 + u * .07), -W * (.10 + k * .16), Y0 + A * (.26 + u * .15 + j * .03)];
    };
    HA.S = []; HB.S = [];
    for (var i = 0; i < n; i++) {
      var u = (i + rnd(i)) / n, o = { b: Math.floor(Math.pow(rnd(i + 33), 1.6) * WID.length) * TONES.length + Math.floor(rnd(i + 250) * TONES.length) }, P = base(u, rnd(i + 900) - .5, rnd(i + 500));
      if (u < .5) HA.S.push(strand(P, i, o)); // a few strands belong to both, so the edge of each half is hair; at rest they lie exactly on each other
      if (u >= .4) HB.S.push(strand(P, i, o));
    }
    [HA, HB].forEach(function (h) { h.S.sort(function (a, b) { return a.b - b.b; }); }); // same colour and width next to each other: drawn in one go
    // one gold strand leaves the lock and runs on into the next section; on a phone it turns down along the edge
    (wide ? HA : HB).S.push(strand(wide ? [W * .74, -30, W * .78, H * .42, gx, H * .64, gx, H + 6] : [W * 1.24, -M, W * .72, Y0 * .5, W * .02, Y0 + A * .27, gx, Y0 + A * .43], 1, { a: 1, f: .5, b: -1 }));
    var line = function (u) { var Q = base(u, 0, .5), L = []; for (var k = 0; k <= 24; k++) L.push([bez(Q[0], Q[2], Q[4], Q[6], k / 24), bez(Q[1], Q[3], Q[5], Q[7], k / 24)]); return L; };
    // each half is white up to its own edge; the canvas is only as big as the hair, the rest is a plain white block
    var a = line(.46), b = line(.43), y1 = Math.min(H, Math.ceil(Y0 + A * .38 + 24)), y2 = Math.min(H, Math.ceil(Y0 + A * .47 + 24)), x1 = Math.floor(Math.min(gx, W * .27) - 20), x2 = Math.floor(W * .47);
    HA.edge = a.concat(wide ? [[-50, H * 1.2], [-50, -60]] : [[-400, a[24][1]], [-400, -M - 60]]);
    HB.edge = b.concat(wide ? [[W + 60, H * 1.2], [W + 60, -60]] : [[-400, b[24][1]], [-400, y2 + 60], [W + 400, y2 + 60], [W + 400, -M - 60]]);
    var e = calm ? 0 : 4; // a little over the edge of the screen, so no line of the picture shows there while the halves tilt
    HA.box = wide ? [x1, -e, Math.ceil(W * .93) - x1, H + 2 * e] : [-e, -e, W + 2 * e, y1 + e]; HB.box = wide ? [x2, -e, W - x2 + e, H + 2 * e] : [-e, -M, W + 2 * e, y2 + M];
    HA.go = y1 + W * .02 + 20; HB.go = H + M;
    if (wide) { place(HA.fill, -e, -e, x1 + e + 1, H + 2 * e); place(HB.fill, 0, 0, 0, 0); } else { place(HA.fill, 0, 0, 0, 0); place(HB.fill, -e, y2 - 1, W + 2 * e, H - y2 + 1 + e); }
    var gl = $("#hb b"); gl.style.left = gx - 1.1 + "px"; gl.style.top = Y0 + A * .43 - 1 + "px"; gl.style.height = wide ? 0 : Math.max(0, H - Y0 - A * .43 + 1) + "px";
    var dpr = Math.min(devicePixelRatio || 1, wide ? 1.5 : 2);
    [HA, HB].forEach(function (h) {
      var q = h.box; h.el.style.height = H + "px"; place(h.cv, q[0], q[1], q[2], q[3]);
      h.cv.width = Math.round(q[2] * dpr); h.cv.height = Math.round(q[3] * dpr); h.g.setTransform(dpr, 0, 0, dpr, -q[0] * dpr, -q[1] * dpr);
      move(h, 0); if (calm) draw(h);
    });
    shut = null;
  }
  function move(h, dt) {
    var R = wide ? 130 : 88, amp = wide ? 15 : 9, live = ptr.live > .02, t = time;
    for (var i = 0; i < h.S.length; i++) {
      var s = h.S[i], P = s.P, k;
      for (k = 0; k < N; k++) {
        var q = k / (N - 1), e = s.b < 0 ? q * (1 - q) * 3 : q;
        var bx = bez(P[0], P[2], P[4], P[6], q) + (Math.sin(q * 4.2 + t * s.f * .55 + s.a) + Math.sin(q * 9 - t * .35 + s.a * 2) * .28) * amp * e;
        var by = bez(P[1], P[3], P[5], P[7], q) + Math.cos(q * 3.4 + t * s.f * .4 + s.a) * amp * .35 * e;
        if (k < 2 || !dt) { s.x[k] = bx + s.ox[k]; s.y[k] = by + s.oy[k]; continue; }
        if (live) {
          var dx = bx + s.ox[k] - ptr.x, dy = by + s.oy[k] - ptr.y, d = Math.sqrt(dx * dx + dy * dy) || 1;
          if (d < R) { var m = 1 - d / R; m *= m * ptr.live; s.vx[k] += dx / d * m * 11 + ptr.vx * m * .3; s.vy[k] += dy / d * m * 4 + ptr.vy * m * .3; }
        }
        s.vx[k] = (s.vx[k] - s.ox[k] * .02) * .9; s.vy[k] = (s.vy[k] - s.oy[k] * .02) * .9;
        s.ox[k] += s.vx[k]; s.oy[k] += s.vy[k];
        s.x[k] = bx + s.ox[k]; s.y[k] = by + s.oy[k];
      }
      if (dt) for (k = 1; k < N - 1; k++) { // neighbours pull each other, so a strand bends and never breaks
        s.ox[k] += ((s.ox[k - 1] + s.ox[k + 1]) / 2 - s.ox[k]) * .3; s.oy[k] += ((s.oy[k - 1] + s.oy[k + 1]) / 2 - s.oy[k]) * .3;
      }
    }
  }
  function draw(h) {
    var g = h.g, S = h.S, q = h.box, i, k;
    g.clearRect(q[0], q[1], q[2], q[3]);
    if (shut === false) { g.beginPath(); for (i = 0; i < h.edge.length; i++) g.lineTo(h.edge[i][0], h.edge[i][1]); g.fillStyle = "#fff"; g.fill(); }
    g.lineCap = "round"; g.lineJoin = "round";
    for (i = 0; i < S.length;) {
      var b = S[i].b; g.beginPath();
      for (; i < S.length && S[i].b === b; i++) {
        var x = S[i].x, y = S[i].y; g.moveTo(x[0], y[0]);
        for (k = 1; k < N - 1; k++) g.quadraticCurveTo(x[k], y[k], (x[k] + x[k + 1]) / 2, (y[k] + y[k + 1]) / 2);
        g.lineTo(x[N - 1], y[N - 1]);
      }
      g.strokeStyle = b < 0 ? "#C08F35" : TONES[b % TONES.length]; g.lineWidth = b < 0 ? 2.2 : WID[Math.floor(b / TONES.length)]; g.stroke();
    }
  }
  function frame(now) {
    raf = 0;
    if (!on || calm || prog > 0 || (still && ptr.live < .02)) { last = 0; return; } // the hair floats only at the very top; scrolling stops the painting
    raf = requestAnimationFrame(frame);
    var dt = last ? now - last : 16; last = now;
    if (dt < 200) { beat = beat * .95 + dt * .05; if (++beats > 90 && beat > 27) still = true; time += Math.min(dt, 50) / 1000; } // a slow device: the hair rests until you touch it
    even = !even; if (even && ptr.live < .05) return; // floating by itself needs only every second frame
    ptr.live *= .94; ptr.vx *= .86; ptr.vy *= .86;
    move(HA, 1); draw(HA); move(HB, 1); draw(HB);
  }
  function kick() { if (!raf) raf = requestAnimationFrame(frame); }
  function comb(e) {
    if (prog > 0) return;
    var r = stage.getBoundingClientRect(), x = e.clientX - r.left, y = e.clientY - r.top;
    if (ptr.x > -900) { ptr.vx = Math.max(-30, Math.min(30, x - ptr.x)); ptr.vy = Math.max(-30, Math.min(30, y - ptr.y)); }
    ptr.x = x; ptr.y = y; ptr.live = 1; kick();
    if (Math.abs(ptr.vx) + Math.abs(ptr.vy) > 6) hint.classList.add("off");
  }
  hero.addEventListener("pointermove", comb, { passive: true });
  hero.addEventListener("pointerdown", function (e) { ptr.x = -999; comb(e); }, { passive: true });
  hero.addEventListener("pointerleave", function () { ptr.x = -999; });
  if ("IntersectionObserver" in window) new IntersectionObserver(function (es) { on = es[0].isIntersecting; if (on) kick(); }).observe(hero);
  document.addEventListener("visibilitychange", function () { last = 0; if (!document.hidden && on) kick(); });

  var lastW = 0, lastH = 0, rT;
  function size() { if (innerWidth === lastW && Math.abs(stage.offsetHeight - lastH) < 2) return; lastW = innerWidth; lastH = stage.offsetHeight; build(); prog = -1; scrolled(); kick(); } // a phone's address bar changes only the height
  addEventListener("resize", function () { clearTimeout(rT); rT = setTimeout(size, 120); });

  var want; try { want = localStorage.getItem("nyelv"); } catch (e) { /* private mode */ }
  setLang(want || (/^de/i.test(navigator.language) ? "de" : "hu"));
  size();
  if (document.fonts && document.fonts.ready) document.fonts.ready.then(function () { lastW = 0; size(); });
})();
