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
  var KEYS = [["data-i", null], ["data-i-aria", "aria-label"]], hu = {};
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
  $$("[data-lang]").forEach(function (b) { b.addEventListener("click", function () { setLang(b.getAttribute("data-lang")); }); });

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

  /* ---------- the gold strand is drawn as you scroll; the dock appears after the hero ---------- */
  var gold = $("#gold"), dock = $("#dock"), hero = $(".hero"), where = $(".where"), gift = $(".gift"), tick = false;
  function scrolled() {
    tick = false;
    var r = gold.getBoundingClientRect(), vh = innerHeight;
    var p = calm ? 1 : Math.max(0, Math.min(1, (vh * .72 - r.top) / r.height));
    gold.style.clipPath = "inset(0 -10px " + (100 - p * 100) + "% -10px)";
    var f = gift.getBoundingClientRect(); // not over the voucher form: one button at a time
    dock.classList.toggle("on", hero.getBoundingClientRect().bottom < vh * .35 && where.getBoundingClientRect().top > vh * .8 && !(f.top < vh * .6 && f.bottom > vh * .7));
  }
  addEventListener("scroll", function () { if (!tick) { tick = true; requestAnimationFrame(scrolled); } }, { passive: true });

  /* ---------- the hair: strands that float, and part around your finger ---------- */
  var cv = $("#hair"), g = cv.getContext("2d"), S = [], N = 24, W = 0, H = 0, on = true, raf = 0, wide = true, share = 1;
  var ptr = { x: -999, y: -999, vx: 0, vy: 0, live: 0 }, slow = 0, even = false;
  var TONES = ["#08303A", "#0D4651", "#0D4651", "#15606C", "#2F7C86", "#7DB2B5"], WID = [.6, .9, 1.3, 1.9];
  function rnd(i) { var x = Math.sin(i * 127.1 + 11.7) * 43758.5453; return x - Math.floor(x); }
  function bez(a, b, c, d, t) { var m = 1 - t; return m * m * m * a + 3 * m * m * t * b + 3 * m * t * t * c + t * t * t * d; }
  function strand(P, i, o) {
    var s = { P: P, a: rnd(i + 500) * 6.283, f: .5 + rnd(i + 77) * .6, x: new Float32Array(N), y: new Float32Array(N), ox: new Float32Array(N), oy: new Float32Array(N), vx: new Float32Array(N), vy: new Float32Array(N) };
    for (var k in o) s[k] = o[k];
    return s;
  }
  function build() {
    var r = cv.getBoundingClientRect(), gr = gold.getBoundingClientRect(), gx = gr.left + gr.width / 2 - r.left;
    wide = innerWidth > 860; N = wide ? 22 : 16;
    var dpr = Math.min(devicePixelRatio || 1, wide ? 1.75 : 2);
    W = r.width; H = r.height; cv.width = Math.round(W * dpr); cv.height = Math.round(H * dpr); g.setTransform(dpr, 0, 0, dpr, 0, 0);
    var A = wide ? H : ($(".hero h1").getBoundingClientRect().top - r.top) / .46, n = Math.round((wide ? 270 : 150) * share);
    S = [];
    for (var i = 0; i < n; i++) {
      var u = (i + rnd(i)) / n, k = rnd(i + 500), j = rnd(i + 900) - .5, P;
      if (wide) P = [W * (.60 + u * .50), -30, W * (.63 + u * .30 + j * .03), H * .30, W * (.60 + u * .15 + j * .05), H * .64, W * (.34 + u * .58 + j * .12), H * (1.12 - .10 * Math.abs(u - .5))];
      else P = [W * (.30 + u), -30, W * (.52 + u * .62 + j * .05), A * (.13 + u * .05), W * (.16 + u * .50 + j * .06), A * (.23 + u * .07), -W * (.10 + k * .16), A * (.26 + u * .15 + j * .03)];
      S.push(strand(P, i, { b: Math.floor(Math.pow(rnd(i + 33), 1.6) * WID.length) * TONES.length + Math.floor(rnd(i + 250) * TONES.length) }));
    }
    S.sort(function (a, b) { return a.b - b.b; }); // same colour and width next to each other: drawn in one go
    // one gold strand leaves the lock and runs on into the next section; on a phone it turns down along the edge
    S.push(strand(wide ? [W * .74, -30, W * .78, H * .40, gx, H * .62, gx, H + 6] : [W * .84, -30, W * .80, A * .24, W * .02, A * .27, gx, A * .43], 1, { a: 1, f: .5, b: -1, gold: 1, knee: wide ? 1 : .56 }));
  }
  function move(t) {
    var R = wide ? 130 : 88, amp = wide ? 15 : 9, live = ptr.live > .02;
    for (var i = 0; i < S.length; i++) {
      var s = S[i], P = s.P, K = s.knee || 1, k;
      for (k = 0; k < N; k++) {
        var q = k / (N - 1), z = q >= K ? 1 : q / K, e = s.gold ? z * (1 - z) * 3 : q;
        var bx = bez(P[0], P[2], P[4], P[6], z), by = z === 1 && K < 1 ? P[7] + (H + 6 - P[7]) * (q - K) / (1 - K) : bez(P[1], P[3], P[5], P[7], z);
        bx += (Math.sin(q * 4.2 + t * s.f * .55 + s.a) + Math.sin(q * 9 - t * .35 + s.a * 2) * .28) * amp * e;
        by += Math.cos(q * 3.4 + t * s.f * .4 + s.a) * amp * .35 * e;
        if (k < 2) { s.x[k] = bx; s.y[k] = by; continue; }
        if (live) {
          var dx = bx + s.ox[k] - ptr.x, dy = by + s.oy[k] - ptr.y, d = Math.sqrt(dx * dx + dy * dy) || 1;
          if (d < R) { var m = 1 - d / R; m *= m * ptr.live; s.vx[k] += dx / d * m * 11 + ptr.vx * m * .3; s.vy[k] += dy / d * m * 4 + ptr.vy * m * .3; }
        }
        s.vx[k] = (s.vx[k] - s.ox[k] * .02) * .9; s.vy[k] = (s.vy[k] - s.oy[k] * .02) * .9;
        s.ox[k] += s.vx[k]; s.oy[k] += s.vy[k];
        s.x[k] = bx + s.ox[k]; s.y[k] = by + s.oy[k];
      }
      for (k = 1; k < N - 1; k++) { // neighbours pull each other, so a strand bends and never breaks
        s.ox[k] += ((s.ox[k - 1] + s.ox[k + 1]) / 2 - s.ox[k]) * .3; s.oy[k] += ((s.oy[k - 1] + s.oy[k + 1]) / 2 - s.oy[k]) * .3;
      }
    }
  }
  function draw() {
    g.clearRect(0, 0, W, H); g.lineCap = "round"; g.lineJoin = "round";
    for (var i = 0; i < S.length;) {
      var b = S[i].b; g.beginPath();
      for (; i < S.length && S[i].b === b; i++) {
        var x = S[i].x, y = S[i].y; g.moveTo(x[0], y[0]);
        for (var k = 1; k < N - 1; k++) g.quadraticCurveTo(x[k], y[k], (x[k] + x[k + 1]) / 2, (y[k] + y[k + 1]) / 2);
        g.lineTo(x[N - 1], y[N - 1]);
      }
      g.strokeStyle = b < 0 ? "#C08F35" : TONES[b % TONES.length]; g.lineWidth = b < 0 ? 2.2 : WID[Math.floor(b / TONES.length)]; g.stroke();
    }
  }
  function frame(now) {
    raf = 0;
    if (on && !calm) raf = requestAnimationFrame(frame);
    even = !even;
    if (even && ptr.live < .05 && !calm) return; // floating by itself needs only every second frame
    var a = performance.now();
    ptr.live *= .94; ptr.vx *= .86; ptr.vy *= .86;
    move(calm ? 0 : now / 1000); draw();
    slow = slow * .9 + (performance.now() - a) * .1;
    if (slow > 13 && share > .4) { share *= .7; slow = 0; build(); } // an older phone gets fewer strands
  }
  function kick() { if (!raf) raf = requestAnimationFrame(frame); }
  function comb(e) {
    var r = cv.getBoundingClientRect(), x = e.clientX - r.left, y = e.clientY - r.top;
    if (ptr.x > -900) { ptr.vx = Math.max(-30, Math.min(30, x - ptr.x)); ptr.vy = Math.max(-30, Math.min(30, y - ptr.y)); }
    ptr.x = x; ptr.y = y; ptr.live = 1; kick();
    if (Math.abs(ptr.vx) + Math.abs(ptr.vy) > 6) $("#comb").classList.add("off");
  }
  hero.addEventListener("pointermove", comb, { passive: true });
  hero.addEventListener("pointerdown", function (e) { ptr.x = -999; comb(e); }, { passive: true });
  hero.addEventListener("pointerleave", function () { ptr.x = -999; });
  if (calm) $("#comb").hidden = true;
  if ("IntersectionObserver" in window) new IntersectionObserver(function (es) { on = es[0].isIntersecting; if (on) kick(); }).observe(hero);
  document.addEventListener("visibilitychange", function () { if (!document.hidden && on) kick(); });

  var lastW = 0, rT;
  function size() { if (innerWidth === lastW) return; lastW = innerWidth; build(); kick(); scrolled(); } // a phone's address bar changes only the height
  addEventListener("resize", function () { clearTimeout(rT); rT = setTimeout(size, 120); });

  var want; try { want = localStorage.getItem("nyelv"); } catch (e) { /* private mode */ }
  setLang(want || (/^de/i.test(navigator.language) ? "de" : "hu"));
  size();
  if (document.fonts && document.fonts.ready) document.fonts.ready.then(function () { lastW = 0; size(); });
})();
