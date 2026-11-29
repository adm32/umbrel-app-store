/* Apartman Alma 713 – nyelvváltás, effektek, galéria, foglalási naptár és árkalkulátor. */
(function () {
  "use strict";
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var $$ = function (s, r) { return Array.prototype.slice.call((r || document).querySelectorAll(s)); };
  var L = window.ALMA_LANG || { js: {} };
  var calm = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var lang = "hu", T = L.js.hu;

  /* ---------- Árak (a jelenlegi oldaluk alapján) ---------- */
  var RATE = { 1: 30000, 2: 32000, 3: 35000, 4: 38000 }; // Ft / éj, felnőttek száma szerint
  var GARAGE = 2000;                                    // Ft / nap
  var MIN_NIGHTS = 2, MAX_ADULTS = 4, MAX_KIDS = 2;
  var giftOf = function (n) { return Math.floor(n / 7); }; // minden 6 után a 7. ajándék

  /* ---------- Foglalt éjszakák ----------
     Bemutató adat a mai naphoz képest. A foglalási program elkészültével innen jönnek
     a valódi foglalások (GET /api/szabad). */
  var DEMO_BUSY = [[2, 3], [9, 4], [16, 2], [24, 9], [38, 5], [47, 3], [55, 6], [70, 4], [84, 5]];

  var DAY = 864e5;
  var idx = function (y, m, d) { return Math.round(Date.UTC(y, m, d) / DAY); };
  var fromIdx = function (i) { var d = new Date(i * DAY); return { y: d.getUTCFullYear(), m: d.getUTCMonth(), d: d.getUTCDate(), w: (d.getUTCDay() + 6) % 7 }; };
  var now = new Date();
  var TODAY = idx(now.getFullYear(), now.getMonth(), now.getDate());
  var busy = {};
  DEMO_BUSY.forEach(function (b) { for (var i = 0; i < b[1]; i++) busy[TODAY + b[0] + i] = true; });
  var nightsFree = function (a, b) { for (var i = a; i < b; i++) if (busy[i]) return false; return true; };

  /* ---------- Formázás ---------- */
  var money = function (n) { return String(Math.round(n)).replace(/\B(?=(\d{3})+(?!\d))/g, " ") + T.ft; };
  var mname = function (m, long) { return new Intl.DateTimeFormat(T.locale, { month: long ? "long" : "short", timeZone: "UTC" }).format(Date.UTC(2026, m, 1)); };
  function fmtDay(i) {
    var p = fromIdx(i), mo = mname(p.m);
    if (lang === "hu") return mo + " " + p.d + ".";
    if (lang === "de") return p.d + ". " + mo;
    return p.d + " " + mo;
  }
  function fmtRange(a, b) {
    var x = fromIdx(a), y = fromIdx(b);
    if (x.m !== y.m) return fmtDay(a) + " – " + fmtDay(b);
    if (lang === "hu") return mname(x.m) + " " + x.d + "–" + y.d + ".";
    if (lang === "de") return x.d + ".–" + y.d + ". " + mname(x.m);
    return x.d + "–" + y.d + " " + mname(x.m);
  }

  /* ---------- Nyelv ---------- */
  function setLang(l, save) {
    if (!L[l] && l !== "hu") l = "hu";
    lang = l; T = L.js[l];
    document.documentElement.lang = l;
    document.title = T.title;
    var dict = L[l] || {};
    var swap = function (attr, apply) {
      $$("[" + attr + "]").forEach(function (el) {
        var k = el.getAttribute(attr);
        if (el["_hu" + attr] === undefined) el["_hu" + attr] = apply(el);
        apply(el, l === "hu" ? el["_hu" + attr] : (dict[k] !== undefined ? dict[k] : el["_hu" + attr]));
      });
    };
    swap("data-i", function (el, v) { if (v === undefined) return el.innerHTML; el.innerHTML = v; });
    swap("data-i-aria", function (el, v) { if (v === undefined) return el.getAttribute("aria-label"); el.setAttribute("aria-label", v); });
    swap("data-i-alt", function (el, v) { if (v === undefined) return el.getAttribute("alt"); el.setAttribute("alt", v); });
    swap("data-i-ph", function (el, v) { if (v === undefined) return el.getAttribute("placeholder"); el.setAttribute("placeholder", v); });
    $$(".langs button").forEach(function (b) { b.setAttribute("aria-pressed", String(b.dataset.lang === l)); });
    if (save) {
      try { localStorage.setItem("alma-lang", l); } catch (e) { /* privát mód */ }
      var u = new URL(location.href);
      if (l === "hu") u.searchParams.delete("lang"); else u.searchParams.set("lang", l);
      history.replaceState(null, "", u.pathname + u.search + u.hash);
    }
    renderCal(); paintSum(); paintNextFree();
  }
  $$(".langs button").forEach(function (b) { b.addEventListener("click", function () { setLang(b.dataset.lang, true); }); });

  /* ---------- Fejléc, menü ---------- */
  var top = $("#top"), nav = $("#nav"), menuBtn = $("#menuBtn");
  menuBtn.addEventListener("click", function () {
    var open = nav.classList.toggle("is-open");
    menuBtn.setAttribute("aria-expanded", String(open));
  });
  nav.addEventListener("click", function (e) { if (e.target.closest("a")) { nav.classList.remove("is-open"); menuBtn.setAttribute("aria-expanded", "false"); } });

  /* ---------- Görgetés: fejléc, parallax, foglalás gomb ---------- */
  var par = $("[data-par] img"), heroEl = $(".hero"), bookbar = $("#bookbar"), bookSec = $("#foglalas");
  var bookVisible = false, ticking = false;
  function onScroll() {
    ticking = false;
    var y = window.scrollY;
    top.classList.toggle("is-scrolled", y > 8);
    if (par && !calm && y < window.innerHeight * 1.2) par.style.transform = "translate3d(0," + (-y * 0.06).toFixed(1) + "px,0)";
    bookbar.classList.toggle("is-on", y > heroEl.offsetTop + heroEl.offsetHeight * 0.6 && !bookVisible);
  }
  window.addEventListener("scroll", function () { if (!ticking) { ticking = true; requestAnimationFrame(onScroll); } }, { passive: true });
  if ("IntersectionObserver" in window) {
    new IntersectionObserver(function (es) { bookVisible = es[0].isIntersecting; onScroll(); }, { threshold: 0.05 }).observe(bookSec);
  }

  /* ---------- Beúszó elemek ---------- */
  var groups = new Map();
  $$(".reveal").forEach(function (el) {
    var p = el.parentElement, n = groups.get(p) || 0;
    groups.set(p, n + 1);
    if (n) el.style.setProperty("--d", Math.min(n * 0.06, 0.36) + "s");
  });
  if ("IntersectionObserver" in window && !calm) {
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (e) { if (e.isIntersecting) { e.target.classList.add("is-in"); io.unobserve(e.target); } });
    }, { rootMargin: "0px 0px -8% 0px", threshold: 0.12 });
    $$(".reveal, .map").forEach(function (el) { io.observe(el); });
  } else {
    $$(".reveal, .map").forEach(function (el) { el.classList.add("is-in"); });
  }

  /* ---------- Termálvíz: hullámzó víz a sötét sávban ---------- */
  (function water() {
    var c = $("#water"); if (!c || !c.getContext) return;
    var ctx = c.getContext("2d"), w = 0, h = 0, dpr = Math.min(window.devicePixelRatio || 1, 1.5), on = false, raf = 0;
    var bubbles = [];
    for (var i = 0; i < 26; i++) bubbles.push({ x: Math.random(), y: Math.random(), s: 0.012 + Math.random() * 0.03, r: 1.5 + Math.random() * 3.5, p: Math.random() * 6 });
    function size() { w = c.width = Math.round(c.clientWidth * dpr); h = c.height = Math.round(c.clientHeight * dpr); }
    function draw(t) {
      ctx.clearRect(0, 0, w, h);
      for (var g = 0; g < 3; g++) {
        var gx = w * (0.18 + 0.32 * g) + Math.sin(t * 0.00021 + g * 2.1) * w * 0.08;
        var gy = h * 0.55 + Math.cos(t * 0.00027 + g * 1.3) * h * 0.22, r = Math.max(w, h) * 0.42;
        var gr = ctx.createRadialGradient(gx, gy, 0, gx, gy, r);
        gr.addColorStop(0, g === 1 ? "rgba(201,154,91,.16)" : "rgba(37,96,224,.32)");
        gr.addColorStop(1, "rgba(13,26,49,0)");
        ctx.fillStyle = gr; ctx.fillRect(0, 0, w, h);
      }
      ctx.lineWidth = 1.2 * dpr;
      for (var j = 0; j < 12; j++) {
        var y0 = h * (0.1 + j * 0.075);
        ctx.strokeStyle = "rgba(141,178,255," + (0.05 + 0.035 * (j % 3)) + ")";
        ctx.beginPath();
        for (var x = -10; x <= w + 12; x += 12 * dpr) {
          var y = y0 + Math.sin(x * 0.005 / dpr + t * 0.0006 + j) * 11 * dpr + Math.sin(x * 0.013 / dpr - t * 0.0009 + j * 1.7) * 4 * dpr;
          if (x < 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
        }
        ctx.stroke();
      }
      ctx.strokeStyle = "rgba(255,255,255,.16)";
      bubbles.forEach(function (b) {
        var by = ((b.y - t * b.s * 0.001) % 1 + 1) % 1;
        ctx.beginPath();
        ctx.arc(b.x * w + Math.sin(t * 0.001 + b.p) * 6 * dpr, by * (h + 20 * dpr) - 10 * dpr, b.r * dpr, 0, 7);
        ctx.stroke();
      });
    }
    function loop(t) { draw(t); if (on) raf = requestAnimationFrame(loop); }
    size(); draw(8000);
    window.addEventListener("resize", function () { size(); draw(performance.now()); });
    if (calm || !("IntersectionObserver" in window)) return;
    new IntersectionObserver(function (es) {
      on = es[0].isIntersecting; cancelAnimationFrame(raf); if (on) raf = requestAnimationFrame(loop);
    }).observe(c);
  })();

  /* ---------- Galéria nagyítva ---------- */
  var shots = $$("#galGrid .ph"), lb = $("#lb"), lbImg = $("#lbImg"), lbCap = $("#lbCap"), cur = 0, lastFocus = null;
  function showShot(n) {
    cur = (n + shots.length) % shots.length;
    var im = $("img", shots[cur]);
    lbImg.src = im.currentSrc || im.src; lbImg.alt = im.alt; lbCap.textContent = im.alt;
  }
  function openLb(n) { lastFocus = document.activeElement; showShot(n); lb.hidden = false; document.body.style.overflow = "hidden"; $("#lbX").focus(); }
  function closeLb() { lb.hidden = true; document.body.style.overflow = ""; if (lastFocus) lastFocus.focus(); }
  shots.forEach(function (b, n) { b.addEventListener("click", function () { openLb(n); }); });
  $("#lbX").addEventListener("click", closeLb);
  $("#lbPrev").addEventListener("click", function () { showShot(cur - 1); });
  $("#lbNext").addEventListener("click", function () { showShot(cur + 1); });
  lb.addEventListener("click", function (e) { if (e.target === lb) closeLb(); });
  document.addEventListener("keydown", function (e) {
    if (lb.hidden) return;
    if (e.key === "Escape") closeLb(); else if (e.key === "ArrowLeft") showShot(cur - 1); else if (e.key === "ArrowRight") showShot(cur + 1);
  });
  var sx = null;
  lb.addEventListener("touchstart", function (e) { sx = e.touches[0].clientX; }, { passive: true });
  lb.addEventListener("touchend", function (e) {
    if (sx === null) return;
    var dx = e.changedTouches[0].clientX - sx; sx = null;
    if (Math.abs(dx) > 50) showShot(cur + (dx < 0 ? 1 : -1));
  });

  /* ---------- Naptár ---------- */
  var S = { start: null, end: null, adults: 2, kids: 0, garage: false, hover: null, view: 0, warn: "" };
  var monthsEl = $("#calMonths"), hint = $("#calHint");
  // ha a hónapból már kevés nap van hátra, a naptár a következő hónappal kezd
  var first = fromIdx(TODAY), left = fromIdx(idx(first.y, first.m + 1, 1) - 1).d - first.d;
  if (left < 6) first = fromIdx(idx(first.y, first.m + 1, 1));

  function monthHTML(y, m) {
    var h = '<div class="month"><h4>' + (lang === "hu" ? y + ". " + mname(m, true) : mname(m, true) + " " + y) + '</h4><div class="dow">';
    T.dow.forEach(function (d) { h += "<span>" + d + "</span>"; });
    h += '</div><div class="days">';
    var start = idx(y, m, 1), lead = fromIdx(start).w, days = fromIdx(idx(y, m + 1, 1) - 1).d;
    for (var k = 0; k < lead; k++) h += "<span></span>";
    for (var d = 1; d <= days; d++) {
      var i = start + d - 1, cls = "day", label = fmtDay(i);
      var asEnd = (S.start !== null && S.end === null && i > S.start && nightsFree(S.start, i)) || i === S.end;
      if (i < TODAY) cls += " is-past";
      else if (busy[i] && !asEnd) cls += " is-busy";
      if (i === TODAY) cls += " is-today";
      if (S.start !== null) {
        var e = S.end !== null ? S.end : null;
        if (i === S.start) cls += " is-start";
        if (e !== null && i === e) cls += " is-end";
        if (e !== null && i > S.start && i < e) cls += " is-in";
        if (e === null && S.hover !== null && i > S.start && i <= S.hover) cls += i === S.hover ? " is-hover is-end-h" : " is-hover";
      }
      var dis = i < TODAY || (busy[i] && !asEnd);
      h += '<button type="button" class="' + cls + '" data-day="' + i + '"' + (dis ? ' aria-disabled="true"' : "") + ' aria-label="' + label + '"><span>' + d + "</span></button>";
    }
    return h + "</div></div>";
  }
  function renderCal() {
    var y = first.y, m = first.m + S.view;
    y += Math.floor(m / 12); m = ((m % 12) + 12) % 12;
    var m2 = m + 1, y2 = y; if (m2 > 11) { m2 = 0; y2++; }
    monthsEl.innerHTML = monthHTML(y, m) + monthHTML(y2, m2);
    $("#calPrev").disabled = S.view <= 0;
    $("#calNext").disabled = S.view >= 11;
    hint.textContent = S.warn || (S.start === null || S.end !== null ? T.pickStart : T.pickEnd);
    hint.classList.toggle("is-warn", !!S.warn);
  }
  function warn(msg) { S.warn = msg; renderCal(); clearTimeout(warn.t); warn.t = setTimeout(function () { S.warn = ""; renderCal(); }, 2600); }
  monthsEl.addEventListener("click", function (e) {
    var b = e.target.closest(".day"); if (!b) return;
    var i = +b.getAttribute("data-day");
    if (i < TODAY) return;
    S.warn = "";
    if (S.start === null || S.end !== null || i <= S.start) {
      if (busy[i]) return warn(T.busy);
      S.start = i; S.end = null;
    } else if (!nightsFree(S.start, i)) {
      if (busy[i]) return warn(T.overlap);
      S.start = i; S.end = null; return warn(T.overlap);
    } else if (i - S.start < MIN_NIGHTS) {
      return warn(T.min2);
    } else {
      S.end = i; S.hover = null;
    }
    renderCal(); paintSum();
  });
  monthsEl.addEventListener("mouseover", function (e) {
    if (S.start === null || S.end !== null) return;
    var b = e.target.closest(".day"), i = b ? +b.getAttribute("data-day") : null;
    var ok = i !== null && i > S.start && nightsFree(S.start, i) ? i : null;
    if (ok !== S.hover) { S.hover = ok; renderCal(); }
  });
  monthsEl.addEventListener("mouseleave", function () { if (S.hover !== null) { S.hover = null; renderCal(); } });
  $("#calPrev").addEventListener("click", function () { if (S.view > 0) { S.view--; renderCal(); } });
  $("#calNext").addEventListener("click", function () { if (S.view < 11) { S.view++; renderCal(); } });

  function paintNextFree() {
    for (var i = TODAY + 1; i < TODAY + 120; i++) {
      if (busy[i]) continue;
      var j = i; while (!busy[j] && j < i + 14) j++;
      if (j - i >= MIN_NIGHTS) { $("#nextFreeTxt").textContent = fmtRange(i, j); $("#nextFree").hidden = false; return; }
      i = j;
    }
  }

  /* ---------- Vendégek, garázs, összesítő ---------- */
  function paintSteppers() {
    $("#adults").textContent = S.adults; $("#kids").textContent = S.kids;
    $$("[data-step]").forEach(function (b) {
      var k = b.dataset.step, d = +b.dataset.d, v = S[k] + d;
      b.disabled = k === "adults" ? (v < 1 || v > MAX_ADULTS) : (v < 0 || v > MAX_KIDS);
    });
  }
  $$("[data-step]").forEach(function (b) {
    b.addEventListener("click", function () {
      var k = b.dataset.step, v = S[k] + +b.dataset.d;
      if (k === "adults" ? (v >= 1 && v <= MAX_ADULTS) : (v >= 0 && v <= MAX_KIDS)) { S[k] = v; paintSteppers(); paintSum(); }
    });
  });
  $("#garage").addEventListener("change", function (e) { S.garage = e.target.checked; paintSum(); });

  var shownTotal = 0, totalRaf = 0;
  function animateTotal(to) {
    var el = $("#sumTotal"), from = shownTotal, t0 = performance.now();
    cancelAnimationFrame(totalRaf);
    if (calm) { shownTotal = to; el.textContent = money(to); return; }
    (function step(t) {
      var k = Math.min((t - t0) / 260, 1), e = 1 - Math.pow(1 - k, 3);
      shownTotal = Math.round(from + (to - from) * e);
      el.textContent = money(shownTotal);
      if (k < 1) totalRaf = requestAnimationFrame(step);
    })(t0);
  }
  function calc() {
    if (S.start === null || S.end === null) return null;
    var n = S.end - S.start, rate = RATE[S.adults], gift = giftOf(n), lines = [];
    lines.push([T.line(n, money(rate)), n * rate]);
    if (gift) lines.push([T.gift(gift), -gift * rate, true]);
    if (S.garage) {
      lines.push([T.garage(n), n * GARAGE]);
      if (giftOf(n)) lines.push([T.garageGift(giftOf(n)), -giftOf(n) * GARAGE, true]);
    }
    var total = lines.reduce(function (s, l) { return s + l[1]; }, 0);
    return { n: n, lines: lines, total: total };
  }
  function guestsText() { return T.adults(S.adults) + (S.kids ? ", " + T.kids(S.kids) : ""); }
  function paintSum() {
    var c = calc();
    $("#sumEmpty").hidden = !!c; $("#sumBody").hidden = !c;
    if (!c) { shownTotal = 0; return; }
    $("#sumDates").textContent = fmtRange(S.start, S.end) + " · " + T.nights(c.n) + " · " + guestsText();
    $("#sumLines").innerHTML = c.lines.map(function (l) {
      return "<li" + (l[2] ? ' class="is-gift"' : "") + "><span>" + l[0] + "</span><span>" + (l[1] < 0 ? "−" + money(-l[1]) : money(l[1])) + "</span></li>";
    }).join("");
    animateTotal(c.total);
  }

  /* ---------- Űrlap: bármit beírhat, mi rendbe tesszük ---------- */
  function cleanPhone(v) {
    var t = v.trim(), d = t.replace(/\D/g, ""), n = null;
    if (!t) return t;
    if (/^00/.test(d)) d = d.slice(2);
    if (/^(36|06)/.test(d) && (d.length === 10 || d.length === 11)) n = d.slice(2);
    else if ((d.length === 8 || d.length === 9) && t.charAt(0) !== "+") n = d;
    if (!n) return t.replace(/\s+/g, " ");
    if (n.charAt(0) === "1" && n.length === 8) return "+36 1 " + n.slice(1, 4) + " " + n.slice(4);
    return "+36 " + n.slice(0, 2) + " " + n.slice(2, 5) + " " + n.slice(5);
  }
  var fName = $("#fName"), fPhone = $("#fPhone"), fEmail = $("#fEmail"), fNote = $("#fNote"), err = $("#err");
  fName.addEventListener("blur", function () { fName.value = fName.value.replace(/\s+/g, " ").trim(); });
  fPhone.addEventListener("blur", function () { fPhone.value = cleanPhone(fPhone.value); });
  fEmail.addEventListener("blur", function () { fEmail.value = fEmail.value.replace(/\s+/g, "").toLowerCase(); });
  [fName, fPhone, fEmail].forEach(function (f) { f.addEventListener("input", function () { f.parentElement.classList.remove("is-bad"); err.textContent = ""; }); });
  function bad(f, msg) { f.parentElement.classList.add("is-bad"); err.textContent = msg; f.focus(); return false; }

  // A foglalási program elkészültével itt megy el a kérés (POST /api/foglalas).
  function sendRequest() { return new Promise(function (ok) { setTimeout(ok, 450); }); }

  $("#bform").addEventListener("submit", function (e) {
    e.preventDefault();
    err.textContent = "";
    fPhone.value = cleanPhone(fPhone.value);
    var c = calc();
    if (!c) { err.textContent = T.needDates; $("#cal").scrollIntoView({ behavior: calm ? "auto" : "smooth", block: "center" }); return; }
    if (!fName.value.trim()) return bad(fName, T.needName);
    if (fPhone.value.replace(/\D/g, "").length < 8) return bad(fPhone, T.needContact);
    if (!fEmail.value.trim()) return bad(fEmail, T.needContact);
    if (!/^[^@\s]+@[^@\s]+\.[a-z]{2,}$/i.test(fEmail.value.trim())) return bad(fEmail, T.badMail);
    var btn = $("#send"), label = btn.innerHTML;
    btn.disabled = true; btn.textContent = T.sending;
    sendRequest({ start: S.start, end: S.end, adults: S.adults, kids: S.kids, garage: S.garage, name: fName.value, phone: fPhone.value, email: fEmail.value, note: fNote.value }).then(function () {
      btn.disabled = false; btn.innerHTML = label;
      $("#doneTxt").textContent = T.done(fmtRange(S.start, S.end) + ", " + T.nights(c.n), money(c.total), fEmail.value.trim());
      $("#bform").hidden = true; var d = $("#done"); d.hidden = false; d.focus();
    });
  });
  $("#again").addEventListener("click", function () {
    S.start = S.end = null; $("#done").hidden = true; $("#bform").hidden = false; renderCal(); paintSum();
  });

  /* ---------- Indulás ---------- */
  var want = new URLSearchParams(location.search).get("lang");
  if (!want) { try { want = localStorage.getItem("alma-lang"); } catch (e) { want = null; } }
  if (!want && /^de\b/i.test(navigator.language || "")) want = "de";
  paintSteppers();
  setLang(want === "de" || want === "en" ? want : "hu", false);
  onScroll();
})();
