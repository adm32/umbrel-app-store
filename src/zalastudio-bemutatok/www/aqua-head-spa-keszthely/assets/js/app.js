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

  /* ---------- scrolling: the hair opens like a curtain, the gold strand is drawn, the dock comes and goes ---------- */
  var gold = $("#gold"), dock = $("#dock"), hero = $("#hero"), stage = $("#stage"), head = $("#head"), heroIn = $("#heroIn"), room = $("#room"), roomT = $("#roomT"), roomI = room.querySelector("img");
  var where = $(".where"), gift = $(".gift"), tick = false, prog = 0, open = 0, over = 0, moved = true;
  if (!calm) document.documentElement.classList.add("mo");
  var part = function (v, a, b) { return Math.max(0, Math.min(1, (v - a) / (b - a))); }, soft = function (v) { return v * v * (3 - 2 * v); };
  function scrolled() {
    tick = false;
    var vh = innerHeight, h = hero.getBoundingClientRect();
    if (!calm) {
      prog = part(-h.top, over, h.height - stage.offsetHeight + over); open = soft(part(prog, .06, .72)); moved = true;
      head.style.transform = "translateY(" + -102 * soft(part(prog, .03, .2)) + "%)";
      var t = part(prog, .02, .2);
      heroIn.style.opacity = 1 - t; heroIn.style.transform = "translateY(" + -90 * t + "px)"; heroIn.style.visibility = t === 1 ? "hidden" : "";
      if (prog > .02) $("#comb").classList.add("off");
      roomT.style.opacity = part(prog, .5, .68); roomT.style.transform = "translateY(" + 24 * (1 - soft(part(prog, .5, .72))) + "px)";
      roomI.style.transform = "scale(" + (1.1 - .1 * open) + ")";
    }
    var r = gold.getBoundingClientRect(), p = calm ? 1 : part(vh * .72 - r.top, 0, r.height);
    gold.style.clipPath = "inset(0 -10px " + (100 - p * 100) + "% -10px)";
    var f = gift.getBoundingClientRect(); // not over the voucher form: one button at a time
    dock.classList.toggle("on", h.bottom < vh * .35 && where.getBoundingClientRect().top > vh * .8 && !(f.top < vh * .6 && f.bottom > vh * .7));
  }
  addEventListener("scroll", function () { if (!tick) { tick = true; requestAnimationFrame(scrolled); } }, { passive: true });

  /* ---------- the hair: strands that float, and part around your finger ---------- */
  var cv = $("#hair"), g = cv.getContext("2d"), S = [], N = 24, W = 0, H = 0, on = true, raf = 0, wide = true, share = 1;
  var ptr = { x: -999, y: -999, vx: 0, vy: 0, live: 0 }, slow = 0, even = false;
  var TONES = ["#08303A", "#0D4651", "#0D4651", "#15606C", "#2F7C86", "#7DB2B5"], WID = [.6, .9, 1.3, 1.9];
  function rnd(i) { var x = Math.sin(i * 127.1 + 11.7) * 43758.5453; return x - Math.floor(x); }
  function bez(a, b, c, d, t) { var m = 1 - t; return m * m * m * a + 3 * m * m * t * b + 3 * m * t * t * c + t * t * t * d; }
  var CX = [], CY = [], NX = [], NY = [], SPLIT = .4, Y0 = 0; // the line where the hair parts, and its normals
  function strand(P, i, o) {
    var s = { P: P, a: rnd(i + 500) * 6.283, f: .5 + rnd(i + 77) * .6, x: new Float32Array(N), y: new Float32Array(N), ox: new Float32Array(N), oy: new Float32Array(N), vx: new Float32Array(N), vy: new Float32Array(N) };
    for (var k in o) s[k] = o[k];
    return s;
  }
  function build() {
    wide = innerWidth > 860; N = wide ? 22 : 16;
    var r = stage.getBoundingClientRect(), hr = heroIn.getBoundingClientRect(), gr = gold.getBoundingClientRect(), gx = gr.left + gr.width / 2 - r.left, sh = heroIn.style.transform;
    heroIn.style.transform = "none"; hr = heroIn.getBoundingClientRect(); var h1 = $("#h1").getBoundingClientRect().top - r.top; heroIn.style.transform = sh;
    over = calm ? 0 : Math.max(0, -parseFloat(getComputedStyle(stage).top) || 0); // a very low screen scrolls down to the end of the stage first
    $("#comb").style.top = wide ? "" : h1 - 50 + "px"; $("#comb").hidden = calm || (!wide && h1 - head.offsetHeight < 150); // no room for the hint on the smallest phones
    Y0 = head.offsetHeight; W = r.width; H = calm ? hr.bottom - r.top : r.height; cv.style.height = H + "px";
    var dpr = Math.min(devicePixelRatio || 1, wide ? 1.75 : 2);
    cv.width = Math.round(W * dpr); cv.height = Math.round(H * dpr); g.setTransform(dpr, 0, 0, dpr, 0, 0);
    var A = (h1 - Y0) / .46, n = Math.round((wide ? 270 : 150) * share), base = function (u, j, k) {
      return wide ? [W * (.60 + u * .50), -30, W * (.63 + u * .30 + j * .03), H * .36, W * (.60 + u * .15 + j * .05), H * .68, W * (.34 + u * .58 + j * .12), H * (1.12 - .10 * Math.abs(u - .5))]
        : [W * (.30 + u), -30, W * (.52 + u * .62 + j * .05), Y0 + A * (.13 + u * .05), W * (.16 + u * .50 + j * .06), Y0 + A * (.23 + u * .07), -W * (.10 + k * .16), Y0 + A * (.26 + u * .15 + j * .03)];
    };
    S = [];
    for (var i = 0; i < n; i++) {
      var u = (i + rnd(i)) / n;
      S.push(strand(base(u, rnd(i + 900) - .5, rnd(i + 500)), i, { side: u < SPLIT ? -1 : 1, far: 1 + Math.abs(u - SPLIT) * .5, b: Math.floor(Math.pow(rnd(i + 33), 1.6) * WID.length) * TONES.length + Math.floor(rnd(i + 250) * TONES.length) }));
    }
    S.sort(function (a, b) { return a.b - b.b; }); // same colour and width next to each other: drawn in one go
    // one gold strand leaves the lock and runs on into the next section; on a phone it turns down along the edge
    S.push(strand(wide ? [W * .74, -30, W * .78, H * .42, gx, H * .64, gx, H + 6] : [W * .84, -30, W * .80, Y0 + A * .24, W * .02, Y0 + A * .27, gx, Y0 + A * .43], 1, { a: 1, f: .5, b: -1, gold: 1, side: -1, far: 1, knee: wide ? 1 : .56 }));
    // the parting: points along the middle line and the direction in which each half moves away
    var P = base(SPLIT, 0, .5); CX = []; CY = []; NX = []; NY = [];
    for (var k = 0; k < N; k++) { var q = k / (N - 1); CX.push(bez(P[0], P[2], P[4], P[6], q)); CY.push(bez(P[1], P[3], P[5], P[7], q)); }
    for (k = 0; k < N; k++) { var a = Math.max(0, k - 1), b = Math.min(N - 1, k + 1), dx = CX[b] - CX[a], dy = CY[b] - CY[a], d = Math.hypot(dx, dy) || 1; NX.push(dy / d); NY.push(-dx / d); }
    // mostly one common direction, so the two halves don't fold where the lock bends
    var mx = 0, my = 0; for (k = 0; k < N; k++) { mx += NX[k] / N; my += NY[k] / N; } d = Math.hypot(mx, my) || 1; mx /= d; my /= d;
    for (k = 0; k < N; k++) { dx = NX[k] * .3 + mx * .7; dy = NY[k] * .3 + my * .7; d = Math.hypot(dx, dy) || 1; NX[k] = dx / d; NY[k] = dy / d; }
  }
  function gap(q) { return Math.pow(open, 1 + 6 * (q - .5) * (q - .5)) * Math.hypot(W, H) * .74; } // opens in the middle first
  function curtain() { // the picture shows exactly where the hair has moved apart
    if (calm) return;
    if (open <= 0) { room.style.visibility = "hidden"; return; }
    room.style.visibility = "visible";
    if (open >= 1) { room.style.clipPath = "none"; return; }
    var L = [], R = [], k, px = function (x, y) { return x.toFixed(1) + "px " + y.toFixed(1) + "px"; };
    var add = function (x, y, k, w) {
      var e2 = w * (k / (N - 1) - .5) * 1.6; x -= NY[k] * e2; y += NX[k] * e2; w = w && w + Math.min(12, w * .3); L.push(px(x - NX[k] * w, y - NY[k] * w)); R.unshift(px(x + NX[k] * w, y + NY[k] * w)); };
    add(CX[0] + (CX[0] - CX[1]) * 20, CY[0] + (CY[0] - CY[1]) * 20, 0, gap(0));
    for (k = 0; k < N; k++) add(CX[k], CY[k], k, gap(k / (N - 1)));
    k = N - 1; add(CX[k] + (CX[k] - CX[k - 1]) * 20, CY[k] + (CY[k] - CY[k - 1]) * 20, k, gap(1));
    room.style.clipPath = "polygon(" + L.concat(R).join(",") + ")";
  }
  function move(t) {
    var R = wide ? 130 : 88, amp = wide ? 15 : 9, live = ptr.live > .02, G = [];
    if (open > 0) for (var g0 = 0; g0 < N; g0++) G.push(gap(g0 / (N - 1)));
    for (var i = 0; i < S.length; i++) {
      var s = S[i], P = s.P, K = s.knee || 1, k;
      for (k = 0; k < N; k++) {
        var q = k / (N - 1), z = q >= K ? 1 : q / K, e = s.gold ? z * (1 - z) * 3 : q;
        var bx = bez(P[0], P[2], P[4], P[6], z), by = z === 1 && K < 1 ? P[7] + (H + 6 - P[7]) * (q - K) / (1 - K) : bez(P[1], P[3], P[5], P[7], z);
        bx += (Math.sin(q * 4.2 + t * s.f * .55 + s.a) + Math.sin(q * 9 - t * .35 + s.a * 2) * .28) * amp * e;
        by += Math.cos(q * 3.4 + t * s.f * .4 + s.a) * amp * .35 * e;
        if (open > 0) { // aside, and longer at both ends, so no cut end comes into view
          var w = G[k] * s.side * s.far, e2 = G[k] * (q - .5) * 1.6; bx += NX[k] * w - NY[k] * e2; by += NY[k] * w + NX[k] * e2;
        }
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
    g.clearRect(0, 0, W, H); if (open >= 1) return;
    g.lineCap = "round"; g.lineJoin = "round";
    for (var i = 0; i < S.length;) {
      var b = S[i].b; g.beginPath();
      for (; i < S.length && S[i].b === b; i++) {
        var x = S[i].x, y = S[i].y; g.moveTo(x[0], y[0]);
        for (var k = 1; k < N - 1; k++) g.quadraticCurveTo(x[k], y[k], (x[k] + x[k + 1]) / 2, (y[k] + y[k + 1]) / 2);
        g.lineTo(x[N - 1], y[N - 1]);
      }
      g.globalAlpha = b < 0 ? Math.max(0, 1 - open * 2.5) : 1; g.strokeStyle = b < 0 ? "#C08F35" : TONES[b % TONES.length]; g.lineWidth = b < 0 ? 2.2 : WID[Math.floor(b / TONES.length)]; g.stroke();
    }
  }
  function frame(now) {
    raf = 0;
    if (on && !calm) raf = requestAnimationFrame(frame);
    even = !even;
    if (even && !moved && ptr.live < .05 && !calm) return; // floating by itself needs only every second frame
    moved = false;
    var a = performance.now();
    ptr.live *= .94; ptr.vx *= .86; ptr.vy *= .86;
    move(calm ? 0 : now / 1000); draw(); curtain();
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
  if ("IntersectionObserver" in window) new IntersectionObserver(function (es) { on = es[0].isIntersecting; if (on) kick(); }).observe(hero);
  document.addEventListener("visibilitychange", function () { if (!document.hidden && on) kick(); });

  var lastW = 0, lastH = 0, rT;
  function size() { if (innerWidth === lastW && Math.abs(stage.offsetHeight - lastH) < 2) return; lastW = innerWidth; lastH = stage.offsetHeight; build(); scrolled(); kick(); } // a phone's address bar changes only the height
  addEventListener("resize", function () { clearTimeout(rT); rT = setTimeout(size, 120); });

  var want; try { want = localStorage.getItem("nyelv"); } catch (e) { /* private mode */ }
  setLang(want || (/^de/i.test(navigator.language) ? "de" : "hu"));
  size();
  if (document.fonts && document.fonts.ready) document.fonts.ready.then(function () { lastW = 0; size(); });
})();
