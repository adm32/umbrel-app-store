/* Zala Studio Irányítópult – client. No dependencies; uses preview.js (shared with the Zala Studio website) for the design previews. */
(function () {
  "use strict";
  var P = window.CorePreview || null;
  var $ = function (s, r) { return (r || document).querySelector(s); };
  var $$ = function (s, r) { return Array.prototype.slice.call((r || document).querySelectorAll(s)); };
  var esc = function (s) { return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) { return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]; }); };
  var nf = new Intl.NumberFormat("hu-HU");
  var num = function (n) { return nf.format(Math.round(n || 0)); };
  var ICON = function (d, cls) { return '<svg class="i ' + (cls || "") + '" viewBox="0 0 24 24">' + d + "</svg>"; };
  var I = {
    phone: '<path d="M5.2 4h3.3l1.7 4.3-2.2 1.5a11 11 0 0 0 6.2 6.2l1.5-2.2 4.3 1.7v3.3a1.6 1.6 0 0 1-1.7 1.6A16.5 16.5 0 0 1 3.6 5.7 1.6 1.6 0 0 1 5.2 4z"/>',
    sms: '<path d="M4 5.5h16v10H9l-5 4z"/>',
    mail: '<rect x="3" y="5" width="18" height="14" rx="3"/><path d="M4 7l8 6 8-6"/>',
    copy: '<rect x="8" y="8" width="12" height="12" rx="2.5"/><path d="M16 8V5.5A1.5 1.5 0 0 0 14.5 4h-9A1.5 1.5 0 0 0 4 5.5v9A1.5 1.5 0 0 0 5.5 16H8"/>',
    inbox: '<path d="M4 13l2.5-7.5h11L20 13v5.5a1.5 1.5 0 0 1-1.5 1.5h-13A1.5 1.5 0 0 1 4 18.5z"/><path d="M4 13h4.5l1 2.5h5l1-2.5H20"/>',
    folder: '<path d="M3.5 7.5a2 2 0 0 1 2-2h4l2 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2z"/>',
    coin: '<circle cx="12" cy="12" r="8.5"/><path d="M14.8 9.2c-.5-.9-1.5-1.4-2.8-1.4-1.6 0-2.8.8-2.8 2s1.1 1.7 2.8 2.1 2.9.9 2.9 2.2-1.3 2.1-2.9 2.1c-1.4 0-2.5-.6-3-1.6M12 6.2v1.6M12 16.2v1.6"/>',
    check: '<path d="M5 12.5l4.2 4.2L19 7"/>',
    eye: '<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="3"/>',
    users: '<circle cx="9" cy="8.5" r="3.2"/><path d="M3.5 19.5c.6-3.2 2.8-5 5.5-5s4.9 1.8 5.5 5M15.5 5.6a3.2 3.2 0 0 1 0 5.8M17.5 14.7c1.6.6 2.7 2.2 3 4.8"/>',
    pulse: '<path d="M3 12h4l2.5-6 4 12 2.5-6h5"/>',
    cal: '<rect x="3.5" y="5" width="17" height="15.5" rx="3"/><path d="M3.5 10h17M8 3v4M16 3v4"/>',
    search: '<circle cx="11" cy="11" r="6.5"/><path d="M16 16l4.5 4.5"/>',
    link: '<path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1.2 1.2M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1.2-1.2"/>',
    card: '<rect x="2.5" y="5" width="19" height="14" rx="3"/><path d="M2.5 10h19M6.5 15h4"/>',
    share: '<path d="M12 3.5v11M7.5 8 12 3.5 16.5 8"/><path d="M5 12.5v5.5a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-5.5"/>',
    open: '<path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4"/>',
    receipt: '<path d="M6 3.5h12v17l-3-2-3 2-3-2-3 2z"/><path d="M9 8h6M9 12h6"/>'
  };

  /* ---------- state ---------- */
  var S = { leads: [], L: null, prices: {}, setup: {}, stats: null, status: null, settings: null, stripe: null, tab: "attekintes", filter: "nyitott", q: "", open: null, known: null };
  // Online payment on/off (also paymentsEnabled in pay.go). Off hides every payment part.
  var PAYMENTS = true;
  var PAY_STATE = { pending: "Fizetésre vár", active: "Aktív előfizetés", past_due: "Sikertelen fizetés", canceling: "Lemondva", canceled: "Megszűnt" };
  var PAY_EVENT = { elindult: "Előfizetés elindult", fizetve: "Befizetés", sikertelen: "Sikertelen levonás", lemondva: "Lemondva, az időszak végén megszűnik", visszavonva: "Lemondás visszavonva", megszunt: "Megszűnt" };
  var RUNNING = function (p) { return !!p && (p.state === "active" || p.state === "past_due" || p.state === "canceling"); };
  var OPEN = function (l) { return l.status !== "megrendelte" && l.status !== "elutasitotta" && l.status !== "terv"; };
  var STATUS_ORDER = ["terv", "uj", "hivtam", "bemutato", "elkuldve", "megrendelte", "elutasitotta"];
  var STATUS_COLOR = { terv: "var(--yellow)", uj: "var(--blue)", hivtam: "var(--indigo)", bemutato: "var(--orange)", elkuldve: "var(--teal)", megrendelte: "var(--green)", elutasitotta: "var(--gray)" };

  /* ---------- api ---------- */
  function api(path, opts) {
    opts = opts || {};
    var h = { Accept: "application/json" };
    if (opts.method && opts.method !== "GET") { h["X-Core"] = "1"; h["Content-Type"] = "application/json"; }
    return fetch(path, { method: opts.method || "GET", headers: h, body: opts.body ? JSON.stringify(opts.body) : undefined, credentials: "same-origin" })
      .then(function (r) {
        if (r.status === 401) { location.href = "/login"; throw new Error("auth"); }
        return r.json().catch(function () { return { ok: false }; }).then(function (j) { j._status = r.status; return j; });
      });
  }

  /* ---------- helpers ---------- */
  function ago(iso) {
    var d = new Date(iso), s = (Date.now() - d) / 1000;
    if (s < 60) return "most";
    if (s < 3600) return Math.floor(s / 60) + " perce";
    if (s < 86400) return Math.floor(s / 3600) + " órája";
    var days = Math.floor(s / 86400);
    if (days === 1) return "tegnap";
    if (days < 7) return days + " napja";
    return d.toLocaleDateString("hu-HU", { month: "short", day: "numeric" });
  }
  var fullDate = function (iso) { return new Date(iso).toLocaleString("hu-HU", { year: "numeric", month: "short", day: "numeric", hour: "2-digit", minute: "2-digit" }); };
  /* the next step: a day ("2026-12-26") and what to do on it */
  var isoDay = function (n) { return new Intl.DateTimeFormat("sv-SE", { timeZone: "Europe/Budapest" }).format(new Date(Date.now() + (n || 0) * 864e5)); };
  function dayDiff(d) { return Math.round((new Date(d + "T12:00:00Z") - new Date(isoDay() + "T12:00:00Z")) / 864e5); }
  function dayLabel(d) {
    var n = dayDiff(d), x = new Date(d + "T12:00:00");
    if (n < 0) return -n + " napja késik";
    if (n < 2) return n ? "holnap" : "ma";
    return n < 7 ? x.toLocaleDateString("hu-HU", { weekday: "long" }) : x.toLocaleDateString("hu-HU", { month: "short", day: "numeric" });
  }
  var lab = function (g, k) { return (S.L && S.L[g] && S.L[g][k]) || ""; };
  function avatar(l, big) {
    var color = "var(--tint)", icon = I.users;
    if (P && l.style && P.STYLES[l.style]) color = P.STYLES[l.style].p;
    if (P && l.type && P.TYPES[l.type]) icon = P.IC[P.TYPES[l.type].icon];
    return '<span class="av" style="background:' + color + '">' + ICON(icon) + (!l.seen && !big ? '<i class="new" aria-label="Új"></i>' : "") + "</span>";
  }
  function toast(msg) {
    var t = $("#toast"); t.textContent = msg; t.classList.add("on");
    clearTimeout(toast.t); toast.t = setTimeout(function () { t.classList.remove("on"); }, 2400);
  }
  function confirmBox(title, text, okLabel) {
    return new Promise(function (resolve) {
      var d = document.createElement("div"); d.className = "alert"; d.setAttribute("role", "alertdialog");
      d.innerHTML = "<div><h4>" + esc(title) + "</h4><p>" + esc(text) + '</p><div class="ab"><button data-v="0">Mégse</button><button data-v="1">' + esc(okLabel) + "</button></div></div>";
      document.body.appendChild(d);
      $("[data-v='0']", d).focus();
      d.addEventListener("click", function (e) {
        var b = e.target.closest("button"); if (!b && e.target !== d) return;
        d.remove(); resolve(!!b && b.getAttribute("data-v") === "1");
      });
    });
  }
  function haptic() { try { navigator.vibrate && navigator.vibrate(8); } catch (e) { /* ignore */ } }

  /* ---------- data loading ---------- */
  function loadLeads(silent) {
    return api("/api/leads").then(function (j) {
      if (!j.ok) return;
      var before = S.known;
      S.leads = j.leads;
      var ids = {}; S.leads.forEach(function (l) { ids[l.id] = 1; });
      if (before && silent) {
        var fresh = S.leads.filter(function (l) { return !before[l.id]; });
        if (fresh.length) toast("Új érdeklődő: " + (fresh[0].business || fresh[0].name));
      }
      S.known = ids;
      updateBadge();
      if (S.open) {
        var o = S.leads.find(function (x) { return x.id === S.open; });
        if (!o) closeSheet();
        else {
          // A webhook changed the payment while the sheet is open: redraw it, unless the user is typing.
          var ps = o.pay ? o.pay.state + o.pay.events.length + o.pay.code : "";
          var ae = document.activeElement;
          if (S.openPay !== undefined && ps !== S.openPay && !(ae && /^(INPUT|TEXTAREA|SELECT)$/.test(ae.tagName))) refreshLead(o);
        }
      }
    });
  }
  function loadStats() { return api("/api/stats").then(function (j) { S.stats = j; }); }
  function loadStatus() { return api("/api/status").then(function (j) { S.status = j.status; }); }
  function loadSettings() {
    return Promise.all([
      api("/api/settings").then(function (j) { if (j.ok) { S.settings = j.settings; S.stripe = j.stripe; S.blocks = j.blocks || []; } }),
      api("/api/2fa").then(function (j) { if (j.ok) S.twofa = j; })
    ]);
  }
  function updateBadge() {
    var n = S.leads.filter(function (l) { return l.status === "uj"; }).length;
    ["#badgeNew", "#badgeNew2"].forEach(function (id) { var b = $(id); if (b) { b.textContent = n; b.hidden = !n; } });
    document.title = (n ? "(" + n + ") " : "") + "Zala Studio Irányítópult";
  }
  function subline() {
    var parts = [];
    var st = S.status;
    if (st && st.public && st.public.ok !== null) parts.push('<span><i class="dot ' + (st.public.ok ? "g" : "r") + '"></i>' + (st.public.ok ? "Weboldal elérhető" : "Weboldal nem érhető el") + "</span>");
    else if (st && st.site && st.site.ok !== null) parts.push('<span><i class="dot ' + (st.site.ok ? "g" : "r") + '"></i>' + (st.site.ok ? "Weboldal app fut" : "Weboldal app nem válaszol") + "</span>");
    if (S.stats && S.stats.ok) parts.push('<span><i class="dot ' + (S.stats.live ? "live" : "") + '"></i>' + S.stats.live + " látogató most</span>");
    $("#subline").innerHTML = parts.join("") || '<span><i class="dot"></i>Betöltés…</span>';
  }

  /* ---------- stats math ---------- */
  function dayKeys(n) {
    var out = [], d = new Date();
    for (var i = n - 1; i >= 0; i--) {
      var x = new Date(d.getTime() - i * 864e5);
      out.push(new Intl.DateTimeFormat("sv-SE", { timeZone: "Europe/Budapest" }).format(x));
    }
    return out;
  }
  function sum(n) {
    var days = (S.stats && S.stats.days) || {}, keys = dayKeys(n);
    var r = { pv: 0, uv: 0, ck: 0, ret: 0, dev: {}, ref: {}, ev: {}, src: {} };
    keys.forEach(function (k) {
      var d = days[k]; if (!d) return;
      r.pv += d.pv || 0; r.uv += d.uv || 0; r.ck += d.ck || 0; r.ret += d.ret || 0;
      ["dev", "ref", "ev", "src"].forEach(function (g) { for (var x in (d[g] || {})) r[g][x] = (r[g][x] || 0) + d[g][x]; });
    });
    return r;
  }
  function barsHTML(n) {
    var days = (S.stats && S.stats.days) || {}, keys = dayKeys(n);
    var vals = keys.map(function (k) { return days[k] ? days[k].uv || 0 : 0; });
    var max = Math.max.apply(null, vals.concat([1]));
    var h = '<div class="bars" role="img" aria-label="Napi látogatók, ' + n + ' nap">' + vals.map(function (v, i) {
      var dt = new Date(keys[i] + "T12:00:00").toLocaleDateString("hu-HU", { month: "short", day: "numeric" });
      return '<i style="height:' + Math.max(2, v / max * 100) + "%;animation-delay:" + i * 12 + 'ms" class="' + (i === n - 1 ? "today" : "") + '" data-t="' + esc(dt + ": " + v) + '"></i>';
    }).join("") + "</div>";
    var first = new Date(keys[0] + "T12:00:00").toLocaleDateString("hu-HU", { month: "short", day: "numeric" });
    return h + '<div class="axis"><span>' + first + "</span><span>ma</span></div>";
  }
  function hbars(obj, total, limit, labels) {
    var entries = Object.keys(obj).map(function (k) { return [k, obj[k]]; }).sort(function (a, b) { return b[1] - a[1]; }).slice(0, limit || 6);
    if (!entries.length) return '<p class="note">Még nincs adat.</p>';
    var max = entries[0][1] || 1, tot = total || entries.reduce(function (s, e) { return s + e[1]; }, 0) || 1;
    return entries.map(function (e, i) {
      return '<div class="hbar"><span>' + esc(labels ? labels[e[0]] || e[0] : e[0]) + "</span><b>" + num(e[1]) + "<small>" + Math.round(e[1] / tot * 100) + '%</small></b><u><i style="width:' + (e[1] / max * 100) + "%;animation-delay:" + i * 60 + 'ms"></i></u></div>';
    }).join("");
  }
  var srcLabels = { hero: "Nyitóoldal gomb", fejlec: "Fejléc gomb", telefon: "Telefon alatti gomb", also: "Alsó sáv", dokk: "Mobil alsó gomb", lablec: "Lábléc", link: "Közvetlen link", szallas: "Szállásadós oldal", rovid: "Rövid űrlap", "ar-nevjegy": "Ár: Névjegy", "ar-vallalkozas": "Ár: Vállalkozás", "ar-rendeles": "Ár: Rendelés", "ar-premium": "Ár: Prémium" };
  function cookieHTML(m) {
    var yes = m.ev.consent_yes || 0, no = m.ev.consent_no || 0, asked = yes + no, v = (S.stats && S.stats.visitors) || {};
    var h = '<div class="hbar"><span>Elfogadta a sütit</span><b>' + num(yes) + "<small>" + (asked ? Math.round(yes / asked * 100) : 0) + '%</small></b><u><i style="width:' + (asked ? yes / asked * 100 : 0) + '%"></i></u></div>' +
      '<div class="hbar"><span>Nem kérte</span><b>' + num(no) + "<small>" + (asked ? Math.round(no / asked * 100) : 0) + '%</small></b><u><i style="width:' + (asked ? no / asked * 100 : 0) + '%;background:var(--label3)"></i></u></div>';
    h += '<dl class="kv" style="margin-top:10px"><dt>Egy korábbi nap után visszajött</dt><dd>' + num(m.ret) + "</dd><dt>Ismert látogatók</dt><dd>" + num(v.active30 || 0) + " (" + num(v.returning30 || 0) + " jött vissza)</dd></dl>";
    return h + '<p class="note">Csak azokat látja, akik elfogadták a sütit. Ha ők kérnek bemutatót, az érdeklődőnél látod, hogyan találtak rád.</p>';
  }
  var PAGE_LAB = { "/": "Főoldal", "/index.html": "Főoldal", "/aszf.html": "ÁSZF", "/adatvedelem.html": "Adatvédelem", "/koszonom.html": "Köszönőoldal", "/szallas": "Szállásadóknak" };
  var STEP_LAB = { type: "típus", name: "név és település", features: "funkciók", style: "stílus", situation: "jelenlegi oldal", contact: "elérhetőség", done: "kész" };
  function shortTime(iso) {
    var d = new Date(iso);
    return isNaN(d) ? "" : d.toLocaleDateString("hu-HU", { month: "short", day: "numeric" }) + " " + d.toLocaleTimeString("hu-HU", { hour: "2-digit", minute: "2-digit" });
  }
  function stepText(s) {
    switch (s.t) {
      case "visit": return "<b>Látogatás</b>" + (s.v ? " · " + esc(s.v) : "");
      case "pv": return "Megnézte: " + esc(PAGE_LAB[s.v] || s.v);
      case "cfg_open": return "Megnyitotta a tervezőt" + (s.v ? " (" + esc(srcLabels[s.v] || s.v) + ")" : "");
      case "cfg_step": return "Tervező: " + esc(STEP_LAB[s.v] || s.v);
      case "cfg_preview": return "Megnézte az előnézetet";
      case "cfg_sent": return "Elküldte a tervet";
      case "quick_sent": return "Elküldte a rövid űrlapot";
      case "calc": return "Kiszámolta a jutalékát";
      case "call": return "A hívás gombra koppintott";
      case "mail": return "Az e-mail gombra koppintott";
      case "lead": return "<b>Elküldte a kérést</b>";
    }
    return esc(s.t);
  }
  function journeyHTML(j) {
    if (!j) return "";
    var days = j.first ? Math.floor((Date.now() - new Date(j.first)) / 864e5) : 0;
    var h = '<div class="lbl">Az oldalon</div><div class="card"><dl class="kv">' +
      "<dt>Először</dt><dd>" + (j.first ? fullDate(j.first) + (days > 0 ? " (" + days + " napja)" : "") : "–") + "</dd>" +
      "<dt>Honnan</dt><dd>" + esc(j.source || "–") + "</dd>" +
      "<dt>Látogatás</dt><dd>" + num(j.visits) + "×, " + num(j.views) + " oldalmegtekintés" + (j.device ? " · " + esc({ mobil: "telefon", asztali: "számítógép", tablet: "tablet" }[j.device] || j.device) : "") + "</dd></dl>";
    if (j.trail && j.trail.length) h += '<ul class="timeline jtl">' + j.trail.slice().reverse().map(function (s) {
      return '<li class="jt-' + esc(s.t) + '"><span>' + stepText(s) + "</span><span>" + shortTime(s.at) + "</span></li>";
    }).join("") + "</ul>";
    return h + "</div>";
  }
  function funnelHTML(r) {
    var steps = [
      ["Látogató", r.uv], ["Megnyitotta a tervezőt", r.ev.cfg_open || 0], ["Típust választott", r.ev.step_name || 0],
      ["Funkciókat választott", r.ev.step_features || 0], ["Stílust választott", r.ev.step_style || 0],
      ["Eljutott az ajánlatig", r.ev.step_contact || 0], ["Elküldte", r.ev.cfg_sent || 0]
    ];
    var max = Math.max(steps[0][1], 1);
    return steps.map(function (s, i) {
      var pct = i === 0 ? "" : "<small>" + (steps[i - 1][1] ? Math.min(100, Math.round(s[1] / steps[i - 1][1] * 100)) : 0) + "%</small>";
      return '<div class="hbar"><span>' + s[0] + "</span><b>" + num(s[1]) + pct + '</b><u><i style="width:' + (s[1] / max * 100) + "%;animation-delay:" + i * 60 + 'ms"></i></u></div>';
    }).join("") + '<p class="note">A százalék az előző lépéshez képest. Ahol nagy az esés, ott akadnak el a látogatók.</p>';
  }

  /* ---------- views ---------- */
  function kpi(color, icon, label, value, subText, action) {
    return "<" + (action ? 'button class="kpi" data-go="' + action + '"' : 'div class="kpi"') + '><div class="h"><span class="sq" style="background:' + color + '">' + ICON(icon) + "</span>" + label + '</div><div class="v">' + value + '</div><div class="s">' + (subText || "&nbsp;") + "</div></" + (action ? "button" : "div") + ">";
  }
  function leadRow(l) {
    var who = [l.name, l.city].filter(Boolean).join(" · ");
    return '<button class="row" data-lead="' + l.id + '">' + avatar(l) + '<span class="t"><b>' + esc(l.business || l.name) + "</b><span>" + esc(who || l.phone || l.email) + "</span></span>" +
      '<span class="r"><small>' + ago(l.created) + "</small>" + rowChip(l) + "</span></button>";
  }
  function dueRow(l) {
    var n = dayDiff(l.next);
    return '<button class="row" data-lead="' + l.id + '">' + avatar(l) + '<span class="t"><b>' + esc(l.business || l.name) + "</b><span>" + esc(l.nextWhat || lab("status", l.status)) + '</span></span><span class="r"><span class="chip ' + (n < 0 ? "c-late" : n ? "" : "c-today") + '">' + dayLabel(l.next) + "</span></span></button>";
  }
  function dueHTML() {
    var list = S.leads.filter(function (l) { return l.next; }).sort(function (a, b) { return a.next < b.next ? -1 : a.next > b.next ? 1 : 0; });
    if (!list.length) return "";
    var now = list.filter(function (l) { return dayDiff(l.next) <= 0; }), later = list.slice(now.length, now.length + Math.max(0, 4 - now.length));
    return '<div class="hdr"><h2>Teendők</h2><span class="sp"></span><span class="note" style="margin:0">' + (now.length ? "ma " + now.length : "mára nincs") + '</span></div><div class="list">' + now.concat(later).map(dueRow).join("") + "</div>";
  }
  function rowChip(l) {
    var p = PAYMENTS && l.pay;
    if (p && (p.state === "past_due" || p.state === "pending" || p.state === "canceling")) return '<span class="chip c-pay-' + p.state + '">' + PAY_STATE[p.state] + "</span>";
    return '<span class="chip c-' + l.status + '">' + lab("status", l.status) + "</span>";
  }
  function toBill() {
    var out = [];
    S.leads.forEach(function (l) { ((l.pay && l.pay.events) || []).forEach(function (e) { if (e.kind === "fizetve" && !e.billed) out.push({ l: l, e: e }); }); });
    return out.sort(function (a, b) { return a.e.at < b.e.at ? 1 : -1; });
  }
  function billRow(x) {
    return '<div class="row billrow"><span class="t"><b>' + esc(x.l.business || x.l.name) + "</b><span>" + fullDate(x.e.at) + " · " + num(x.e.amount) + ' Ft</span></span><button class="sbtn small" data-bill="' + x.l.id + "|" + esc(x.e.id) + '">Kiszámlázva</button></div>';
  }
  function viewOverview() {
    var open = S.leads.filter(OPEN), won = S.leads.filter(function (l) { return l.status === "megrendelte"; });
    var nNew = S.leads.filter(function (l) { return l.status === "uj"; }).length;
    var pipe = open.reduce(function (s, l) { return s + (S.prices[l.plan] || 0); }, 0);
    var subs = PAYMENTS ? S.leads.filter(function (l) { return RUNNING(l.pay); }) : [];
    var failing = subs.filter(function (l) { return l.pay.state === "past_due"; });
    var mrr = subs.length ? subs.reduce(function (s, l) { return s + (l.pay.interval === "year" ? Math.round(l.pay.amount / 12) : l.pay.amount); }, 0)
      : won.reduce(function (s, l) { return s + (S.prices[l.plan] || 0); }, 0);
    var r30 = sum(30), r14 = sum(14);
    var conv = r30.uv ? (((r30.ev.cfg_sent || 0) + (r30.ev.quick_sent || 0)) / r30.uv * 100) : 0;
    var h = '<div class="kpis">' +
      kpi("var(--blue)", I.inbox, "Új érdeklődő", num(nNew), nNew ? "Még nem válaszoltál" : "Mindenkinek válaszoltál", "uj") +
      kpi("var(--orange)", I.folder, "Folyamatban", num(open.length), "nyitott ügy", "nyitott") +
      kpi("var(--indigo)", I.coin, "Várható havidíj", num(pipe) + "<small>Ft</small>", "ha mind megrendeli", "nyitott") +
      (subs.length ? kpi(failing.length ? "var(--red)" : "var(--green)", I.card, "Havi bevétel", num(mrr) + "<small>Ft</small>", subs.length + " előfizető" + (failing.length ? " · " + failing.length + " sikertelen" : ""), "megrendelte")
        : kpi("var(--green)", I.check, "Megrendelt havidíj", num(mrr) + "<small>Ft</small>", won.length + " ügyfél", "megrendelte")) + "</div>";
    h += dueHTML();
    if (failing.length) h += '<div class="hdr"><h2>Sikertelen fizetés</h2></div><div class="list">' + failing.map(leadRow).join("") + "</div>";
    var bill = PAYMENTS ? toBill() : [];
    if (bill.length) h += '<div class="hdr"><h2>Kiszámlázandó</h2><span class="sp"></span><a href="https://www.szamlazz.hu/szamla/" target="_blank" rel="noopener">Számlázz.hu</a><a href="/api/payments.csv" download>Táblázat</a></div><div class="list">' + bill.slice(0, 8).map(billRow).join("") + "</div>" + (bill.length > 8 ? '<p class="note" style="margin:8px 4px 0">És még ' + (bill.length - 8) + " befizetés. A táblázatban mind benne van.</p>" : "");
    h += '<div class="hdr"><h2>Legutóbbi érdeklődők</h2><span class="sp"></span><button data-go="osszes">Összes</button></div>';
    h += S.leads.length ? '<div class="list">' + S.leads.slice(0, 5).map(leadRow).join("") + "</div>"
      : '<div class="card empty"><b>Még nincs érdeklődő</b>Ha valaki kitölti a tervezőt a zalastudio.hu-n, itt jelenik meg, és értesítést is kapsz róla.</div>';
    h += '<div class="cols c2" style="margin-top:12px">';
    h += '<div class="card"><div class="hdr" style="margin:0 0 4px"><h2 style="font-size:17px">Látogatók, 14 nap</h2><span class="sp"></span><span class="note" style="margin:0">' + num(r14.uv) + " fő</span></div>" + (S.stats && S.stats.ok === false ? '<p class="note">' + esc(S.stats.error) + "</p>" : barsHTML(14)) + "</div>";
    h += '<div class="card"><div class="hdr" style="margin:0 0 4px"><h2 style="font-size:17px">Tervező, 30 nap</h2><span class="sp"></span><span class="note" style="margin:0">' + conv.toFixed(1).replace(".", ",") + "% konverzió</span></div>" + funnelHTML(r30) + "</div>";
    h += "</div>";
    return h;
  }
  function filtered() {
    var q = S.q.trim().toLowerCase();
    return S.leads.filter(function (l) {
      if (S.filter === "nyitott" && !OPEN(l)) return false;
      if (S.filter !== "nyitott" && S.filter !== "osszes" && l.status !== S.filter) return false;
      if (!q) return true;
      return [l.business, l.name, l.phone, l.email, l.city, l.note].join(" ").toLowerCase().indexOf(q) > -1;
    });
  }
  function viewLeads() {
    var count = function (f) { return S.leads.filter(f).length; };
    var pills = [["nyitott", "Nyitott", count(OPEN)], ["uj", "Új", count(function (l) { return l.status === "uj"; })], ["terv", "Megkeresném", count(function (l) { return l.status === "terv"; })], ["bemutato", "Bemutató készül", count(function (l) { return l.status === "bemutato"; })], ["elkuldve", "Elküldve", count(function (l) { return l.status === "elkuldve"; })], ["megrendelte", "Megrendelte", count(function (l) { return l.status === "megrendelte"; })], ["elutasitotta", "Nem kérte", count(function (l) { return l.status === "elutasitotta"; })], ["osszes", "Összes", S.leads.length]];
    var list = filtered();
    var h = '<div class="tools"><div class="pills" role="toolbar" aria-label="Szűrés">' + pills.map(function (p) {
      return '<button class="pill" data-filter="' + p[0] + '" aria-pressed="' + (S.filter === p[0]) + '">' + p[1] + '<span class="n">' + p[2] + "</span></button>";
    }).join("") + '</div><label class="search">' + ICON(I.search) + '<input id="q" type="search" placeholder="Keresés név, telefon…" value="' + esc(S.q) + '" aria-label="Keresés"></label></div>';
    h += '<div id="leadList">' + (list.length ? '<div class="list">' + list.map(leadRow).join("") + "</div>" : '<div class="card empty"><b>Nincs találat</b>' + (S.leads.length ? "Próbálj másik szűrőt." : "Még nem érkezett érdeklődő.") + "</div>") + "</div>";
    return h;
  }
  function viewVisitors() {
    if (!S.stats) return '<div class="card empty">Betöltés…</div>';
    if (S.stats.ok === false) return '<div class="card empty"><b>Nincs statisztika</b>' + esc(S.stats.error) + "</div>";
    var t = sum(1), w = sum(7), m = sum(30);
    var h = '<div class="kpis">' + kpi("var(--green)", I.pulse, "Most az oldalon", num(S.stats.live), "az elmúlt 5 percben") + kpi("var(--tint)", I.users, "Ma", num(t.uv), num(t.pv) + " oldalmegtekintés") + kpi("var(--orange)", I.cal, "7 nap", num(w.uv), num(w.pv) + " megtekintés") + kpi("var(--indigo)", I.cal, "30 nap", num(m.uv), num(m.pv) + " megtekintés") + "</div>";
    h += '<div class="card" style="margin-top:12px"><div class="hdr" style="margin:0 0 4px"><h2 style="font-size:17px">Napi látogatók, 30 nap</h2></div>' + barsHTML(30) + "</div>";
    var refs = m.ref, devs = m.dev;
    var clicks = { "Tervező megnyitva": m.ev.cfg_open || 0, "Előnézetet nézett": m.ev.cfg_preview || 0, "Hívás gomb": m.ev.call || 0, "E-mail gomb": m.ev.mail || 0, "Elküldött terv": m.ev.cfg_sent || 0, "Rövid kérés": m.ev.quick_sent || 0, "Jutalékot számolt": m.ev.calc || 0 };
    h += '<div class="cols c3" style="margin-top:12px">';
    h += '<div class="card"><h2 style="font-size:17px;margin-bottom:6px">Honnan jöttek</h2>' + hbars(refs, m.uv, 6) + "</div>";
    h += '<div class="card"><h2 style="font-size:17px;margin-bottom:6px">Eszköz</h2>' + hbars(devs, m.uv, 3, { mobil: "Telefon", asztali: "Számítógép", tablet: "Tablet" }) + "</div>";
    h += '<div class="card"><h2 style="font-size:17px;margin-bottom:6px">Kattintások</h2>' + hbars(clicks, 0, 6) + "</div>";
    h += "</div>";
    h += '<div class="cols c2" style="margin-top:12px"><div class="card"><h2 style="font-size:17px;margin-bottom:6px">Tervező tölcsér, 30 nap</h2>' + funnelHTML(m) + "</div>";
    h += '<div class="card"><h2 style="font-size:17px;margin-bottom:6px">Melyik gombbal nyitották meg</h2>' + hbars(m.src, 0, 8, srcLabels) + "</div></div>";
    h += '<div class="card" style="margin-top:12px"><h2 style="font-size:17px;margin-bottom:6px">Sütik és visszatérők, 30 nap</h2>' + cookieHTML(m) + "</div>";
    h += '<p class="note" style="margin:14px 4px 0">A napi számok mindenkit tartalmaznak: a weboldal nem tárol IP-címet, a látogatókat egy naponta cserélődő, visszafejthetetlen kóddal különbözteti meg. Visszatérőt és útvonalat csak annál lát, aki elfogadta a sütit.</p>';
    return h;
  }
  function sw(id, on) { return '<span class="sw"><input type="checkbox" id="' + id + '"' + (on ? " checked" : "") + '><i></i></span>'; }
  function viewSettings() {
    var s = S.settings || {}, st = S.status || { site: {}, public: {} };
    var dotc = function (ok) { return ok === null || ok === undefined ? "" : ok ? "g" : "r"; };
    var h = '<div class="lbl">Értesítések a telefonodra (ntfy)</div><div class="set">' +
      '<label class="stack"><span>Téma címe<small>Ugyanaz, amire az ntfy appban feliratkoztál</small></span><input type="url" id="sNtfy" value="' + esc(s.ntfyUrl) + '" placeholder="https://ntfy.sh/…" inputmode="url" autocomplete="off"></label>' +
      '<label class="stack"><span>Hozzáférési token<small>Csak saját ntfy szerverhez kell</small></span><input type="password" id="sToken" value="' + esc(s.ntfyToken) + '" placeholder="nem kötelező" autocomplete="off"></label>' +
      "<label><span>Új érdeklődő</span>" + sw("sLeads", s.notifyLeads) + "</label>" +
      '<label><span>Napi emlékeztető<small>Ha aznapra van teendőd valakinél</small></span><select class="selr" id="sNext" aria-label="Napi emlékeztető ideje"><option value="0">Nem kérem</option>' + [8, 12, 16, 18].map(function (x) { return '<option value="' + x + '"' + (s.notifyNext && s.nextHour === x ? " selected" : "") + ">" + x + " órakor</option>"; }).join("") + "</select></label>" +
      "<label><span>Ha a weboldal nem érhető el<small>5 percenként ellenőrzi</small></span>" + sw("sDown", s.notifyDown) + "</label>" +
      '</div><div class="btnrow"><button class="btn sec" id="bTest">Próbaértesítés küldése</button></div>';
    var si = S.stripe || {};
    h += '<div class="lbl">Árak</div><div class="set">' +
      '<label><span>Árak a weboldalon<small>' + esc(si.vatNote || "") + '</small></span><select class="selr" id="sVat"><option value="brutto"' + (s.vatMode === "brutto" ? " selected" : "") + '>Bruttó</option><option value="netto"' + (s.vatMode === "netto" ? " selected" : "") + '>Nettó + ÁFA</option><option value="mentes"' + (s.vatMode === "mentes" ? " selected" : "") + ">ÁFA nélkül</option></select></label>" + '</div>';
    if (PAYMENTS) {
    var hk = si.hook || {};
    var site = (s.siteUrl || "https://zalastudio.hu").replace(/\/$/, "");
    h += '<div class="lbl">Fizetés (Stripe)' + (si.keySet ? (si.live ? ' <span class="tag-live">ÉLES</span>' : ' <span class="tag-test">TESZT</span>') : "") + '</div><div class="set">' +
      '<label class="stack"><span>Titkos kulcs<small>Stripe → Fejlesztők → API-kulcsok. Teszteléshez az sk_test_ kezdetűt.</small></span><input type="password" id="sKey" value="' + esc(s.stripeKey) + '" placeholder="sk_test_…" autocomplete="off" spellcheck="false"></label>' +
      '<label class="stack"><span>Webhook aláíró kulcs<small>Webhook végpont: <b class="mono">' + esc(site) + '/stripe/webhook</b></small></span><input type="password" id="sHook" value="' + esc(s.stripeWebhook) + '" placeholder="whsec_…" autocomplete="off" spellcheck="false"></label>' +
      '<label class="stack"><span>Ügyfélportál linkje<small>Stripe → Beállítások → Számlázás → Ügyfélportál. Ide visz a zalastudio.hu/elofizetes.</small></span><input type="url" id="sPortal" value="' + esc(s.portalUrl) + '" placeholder="https://billing.stripe.com/p/login/…" inputmode="url" autocomplete="off"></label>' +
      "<label><span>Értesítés befizetésről és sikertelen fizetésről</span>" + sw("sPay", s.notifyPay) + "</label>" +
      '<div class="stat-li"><i class="dot ' + (hk.at ? (hk.error ? "r" : "g") : "") + '"></i><span>Webhook<small>' + (hk.at ? (hk.error ? esc(hk.error) : "Utoljára: " + esc(hk.type) + " · " + ago(hk.at)) : "Még nem jött üzenet a Stripe-tól") + "</small></span></div>" +
      '</div><div class="btnrow"><button class="btn sec" id="bStripe"' + (si.keySet ? "" : " disabled") + '>Kapcsolat ellenőrzése</button><a class="btn sec" href="/api/payments.csv" download>Befizetések (CSV)</a></div>';
    }
    h += '<div class="lbl">Induló kedvezmény</div><div class="set"><div class="li"><span>Szabad helyek<small>A weboldal ennyit mutat: évente fizetve 0 Ft a beállítás, havonta féláron van. 0-nál eltűnik a kedvezmény.</small></span><span class="stepper" style="flex:none"><button id="spMinus" aria-label="Kevesebb">−</button><b id="spVal">' + (s.spots ?? 5) + '</b><button id="spPlus" aria-label="Több">+</button></span></div></div>';
    h += '<div class="lbl">Címek</div><div class="set">' +
      '<label class="stack"><span>Weboldal<small>Ezt figyeli az Irányítópult</small></span><input type="url" id="sSite" value="' + esc(s.siteUrl) + '" placeholder="https://zalastudio.hu"></label>' +
      '<label class="stack"><span>Irányítópult címe<small>Ha kívülről is eléred, az értesítés ide visz</small></span><input type="url" id="sDash" value="' + esc(s.dashUrl) + '" placeholder="nem kötelező"></label></div>';
    h += '<div class="lbl">Állapot</div><div class="set">' +
      '<div class="stat-li"><i class="dot ' + dotc(st.public.ok) + '"></i><span>Nyilvános elérés' + (s.siteUrl ? " (" + esc(s.siteUrl.replace(/^https?:\/\//, "")) + ")" : "") + "<small>" + (st.public.ok ? "Elérhető, " + st.public.ms + " ms" : st.public.ok === false ? esc(st.public.error) : "Még nem ellenőrizte") + (st.public.at ? " · " + ago(st.public.at) : "") + "</small></span></div>" +
      '<div class="stat-li"><i class="dot ' + dotc(st.site.ok) + '"></i><span>Zala Studio weboldal app<small>' + (st.site.ok ? "Fut" + (st.site.outbox ? ", " + st.site.outbox + " kérés vár továbbításra" : "") : st.site.ok === false ? esc(st.site.error) : "Még nem ellenőrizte") + "</small></span></div>" +
      '</div><div class="btnrow"><button class="btn sec" id="bCheck">Ellenőrzés most</button></div>';
    if (S.blocks && S.blocks.length) {
      h += '<div class="lbl">Letiltott küldők</div><div class="set">' + S.blocks.map(function (b, i) {
        var who = [b.tel ? "…" + b.tel.slice(-4) : "", b.mail || ""].filter(Boolean).join(" · ");
        return '<div class="li"><span>' + esc(b.label) + "<small>" + (who ? esc(who) + " · " : "") + "eddig: " + fullDate(b.until) + '</small></span><button class="sbtn" data-unblock="' + i + '" style="flex:none">Feloldás</button></div>';
      }).join("") + "</div>";
    }
    h += '<div class="lbl">Adatok</div><div class="btnrow" style="margin-top:0"><a class="btn sec" href="/api/export.csv" download>Táblázat letöltése (CSV)</a><a class="btn sec" href="/api/backup.json" download>Biztonsági mentés</a></div>';
    h += '<button class="danger" id="bWipe" style="margin-top:12px">Összes adat törlése…</button>';
    var fa = S.twofa || {};
    h += '<div class="lbl">Belépés</div><div class="set"><div class="stat-li"><i class="dot ' + (fa.on ? "g" : "o") + '"></i><span>Kód a telefonról<small>' +
      (fa.on ? "Bekapcsolva. Idegen eszközön a jelszó után egy kód is kell. " + (fa.codesLeft ? fa.codesLeft + " tartalék kódod van." : "Elfogytak a tartalék kódjaid: kapcsold ki, majd újra be.") : "Kikapcsolva. Most a jelszó egyedül is elég, bárhonnan.") +
      '</small></span></div></div><div class="btnrow"><button class="btn' + (fa.on ? " sec" : "") + '" id="b2fa">' + (fa.on ? "Kód kikapcsolása" : "Kód bekapcsolása") + '</button><button class="btn sec" id="bOthers">Minden más eszköz kiléptetése</button></div>' +
      '<div class="set" style="margin-top:18px"><label><span>Jelenlegi jelszó</span><input type="password" id="pOld" autocomplete="current-password"></label><label><span>Új jelszó<small>Legalább 8 karakter</small></span><input type="password" id="pNew" autocomplete="new-password"></label></div>' +
      '<div class="btnrow"><button class="btn sec" id="bPw">Jelszó módosítása</button></div>';
    h += '<form method="post" action="/logout" style="margin-top:26px"><button class="danger" style="margin-top:0">Kijelentkezés</button></form>';
    h += '<p class="note" style="text-align:center;margin-top:16px">Zala Studio Irányítópult · ' + esc(S.statusVersion || "") + "</p>";
    return h;
  }

  // Signature of what's on screen: polling only redraws when something actually changed.
  function sig() {
    var st = S.stats || {}, ps = (S.status && S.status.public) || {}, ss = (S.status && S.status.site) || {};
    return [S.tab, S.filter, S.leads.map(function (l) { return l.id + l.status + l.updated + (l.seen ? 1 : 0) + (l.pay ? l.pay.state + l.pay.events.length : ""); }).join(","),
      st.live, st.ok, JSON.stringify(st.days || {}).length, ps.ok, ss.ok, ss.outbox].join("|");
  }
  // Quiet redraw from polling: never while the user types, never under an open sheet, no entry animations.
  function softRender() {
    var ae = document.activeElement;
    if (!sheet.hidden || S.tab === "beallitasok" || S.tab === "ado" || (ae && $("#main").contains(ae) && /^(INPUT|TEXTAREA|SELECT)$/.test(ae.tagName)) || sig() === S.lastSig) { subline(); return; }
    render(true);
  }
  function render(quiet) {
    var main = $("#main");
    main.classList.toggle("quiet", !!quiet);
    S.lastSig = sig();
    var titles = { attekintes: "Áttekintés", erdeklodok: "Érdeklődők", latogatok: "Látogatók", ado: "Adó", beallitasok: "Beállítások" };
    $("#title").textContent = titles[S.tab];
    // A view that fails shows an error card instead of leaving the previous tab on screen.
    var html;
    try { html = S.tab === "attekintes" ? viewOverview() : S.tab === "erdeklodok" ? viewLeads() : S.tab === "latogatok" ? viewVisitors() : S.tab === "ado" ? viewTax() : viewSettings(); }
    catch (e) { if (window.console) console.error(e); html = '<div class="card empty"><b>Ezt a fület nem sikerült megjeleníteni.</b><p>Frissítsd az oldalt. Ha nem segít, írd meg ezt a hibát: ' + esc(String(e && e.message || e)) + "</p></div>"; }
    main.innerHTML = '<div class="view">' + html + "</div>";
    subline();
    if (S.tab === "beallitasok") bindSettings();
    if (S.tab === "ado") bindTax();
    if (S.tab === "erdeklodok") {
      var q = $("#q");
      q.addEventListener("input", function () {
        S.q = q.value;
        var list = filtered();
        $("#leadList").innerHTML = list.length ? '<div class="list">' + list.map(leadRow).join("") + "</div>" : '<div class="card empty"><b>Nincs találat</b>Próbálj másik keresést.</div>';
      });
    }
  }

  /* ---------- tabs ---------- */
  function setTab(t, keepScroll) {
    S.tab = t;
    $$("#tabs button, #tabbar button").forEach(function (b) { b.setAttribute("aria-selected", String(b.getAttribute("data-tab") === t)); });
    moveKnob();
    render();
    if (!keepScroll) window.scrollTo({ top: 0 });
    try { localStorage.setItem("core-dash-tab", t); } catch (e) { /* ignore */ }
    if (t === "latogatok" || t === "attekintes") loadStats().then(function () { if (S.tab === t) softRender(); });
    if (t === "beallitasok") Promise.all([loadSettings(), loadStatus()]).then(function () { if (S.tab === t && sheet.hidden) render(true); });
    if (t === "ado") loadTax().then(function () { if (S.tab === t && sheet.hidden) render(true); });
  }
  function moveKnob() {
    var b = $('#tabs button[aria-selected="true"]'), k = $("#knob");
    if (b) { k.style.left = b.offsetLeft + "px"; k.style.width = b.offsetWidth + "px"; }
  }
  ["#tabs", "#tabbar"].forEach(function (id) {
    $(id).addEventListener("click", function (e) { var b = e.target.closest("button[data-tab]"); if (b) { haptic(); if (S.tab === b.getAttribute("data-tab")) window.scrollTo({ top: 0, behavior: "smooth" }); else setTab(b.getAttribute("data-tab")); } });
  });
  window.addEventListener("resize", moveKnob);
  window.addEventListener("scroll", function () { $("#nav").classList.toggle("scrolled", window.scrollY > 4); }, { passive: true });

  /* ---------- main clicks ---------- */
  $("#main").addEventListener("click", function (e) {
    var go = e.target.closest("[data-go]");
    if (go) { var f = go.getAttribute("data-go"); S.filter = f === "osszes" ? "osszes" : f; setTab("erdeklodok"); return; }
    var bl = e.target.closest("[data-bill]");
    if (bl) { var parts = bl.getAttribute("data-bill").split("|"); markBilled(parts[0], parts[1], true); return; }
    var fl = e.target.closest("[data-filter]");
    if (fl) { S.filter = fl.getAttribute("data-filter"); haptic(); render(); return; }
    var row = e.target.closest("[data-lead]");
    if (row) openLead(row.getAttribute("data-lead"));
  });

  /* ---------- delete all data (test data) ---------- */
  function openWipe() {
    openSheet("Összes adat törlése", '<p class="note" style="margin:0 6px 12px">Teszteléshez: törli a kiválasztott adatokat. Előtte az app automatikusan biztonsági mentést készít az adatmappájába, úgyhogy baj esetén visszahozható.</p><div class="set">' +
      "<label><span>Érdeklődők és előfizetések<small>Minden érdeklődő, a fizetési linkek és a teszt-előfizetések</small></span>" + sw("wLeads", true) + "</label>" +
      "<label><span>Adó fül: bevételek<small>A beírt bevételek (a személyek és a beállítások maradnak)</small></span>" + sw("wAdo", true) + "</label>" +
      "<label><span>Stripe-kulcsok<small>A beállított teszt- vagy éles kulcsok és az ügyfélportál linkje</small></span>" + sw("wStripe", true) + "</label>" +
      '</div><p class="note" style="margin:14px 6px 8px">A Stripe-on belüli teszt-előfizetések ott maradnak, de teszt módban nem terhelnek semmit. A látogatottsági statisztika a weboldal appban van, azt ez nem törli.</p>' +
      '<input class="inp" id="wConfirm" placeholder="A megerősítéshez írd be: TÖRLÉS" autocomplete="off" autocapitalize="characters" spellcheck="false">' +
      '<button class="danger" id="wGo" style="margin-top:10px" disabled>Végleges törlés</button>');
    var inp = $("#wConfirm"), go = $("#wGo");
    inp.addEventListener("input", function () { go.disabled = inp.value.trim().toUpperCase() !== "TÖRLÉS"; });
    go.addEventListener("click", function () {
      go.disabled = true;
      api("/api/torles", { method: "POST", body: { leads: $("#wLeads").checked, ado: $("#wAdo").checked, stripe: $("#wStripe").checked, confirm: inp.value } }).then(function (j) {
        if (!j.ok) { go.disabled = false; return toast(j.error || "Nem sikerült törölni."); }
        S.leads = []; S.known = {}; S.tax = null; updateBadge();
        Promise.all([loadSettings(), loadTax()]).then(function () { closeSheet(); toast("Törölve. Mentés: " + j.backup); });
      });
    });
  }

  /* ---------- lead sheet ---------- */
  var sheet = $("#sheet"), scrim = $("#scrim");
  function openSheet(title, html, opts) {
    $("#shTitle").textContent = title;
    $("#shBody").innerHTML = html;
    $("#shBody").scrollTop = 0;
    sheet.hidden = false;
    requestAnimationFrame(function () { sheet.classList.add("on"); scrim.classList.add("on"); });
    document.body.style.overflow = "hidden";
    if (!opts || !opts.noHistory) { try { history.pushState({ sheet: 1 }, "", opts && opts.hash ? opts.hash : "#"); } catch (e) { /* ignore */ } }
    setTimeout(function () { $("#shClose").focus({ preventScroll: true }); }, 60);
  }
  function closeSheet(fromPop) {
    if (sheet.hidden || !sheet.classList.contains("on")) return;
    sheet.classList.remove("on"); scrim.classList.remove("on");
    document.body.style.overflow = "";
    S.open = null;
    setTimeout(function () { if (!sheet.classList.contains("on")) sheet.hidden = true; }, 450);
    if (!fromPop && history.state && history.state.sheet) history.back();
    render(true);
  }
  $("#shClose").addEventListener("click", function () { closeSheet(); });
  scrim.addEventListener("click", function () { closeSheet(); });
  document.addEventListener("keydown", function (e) { if (e.key === "Escape" && !sheet.hidden && !$(".alert")) closeSheet(); });
  window.addEventListener("popstate", function () { if (!sheet.hidden) closeSheet(true); });

  function telHref(p) { return "tel:" + String(p || "").replace(/[^\d+]/g, ""); }
  function firstName(n) { var p = String(n || "").trim().split(/\s+/); return p.length > 1 ? p[p.length - 1] : p[0] || ""; }
  function leadHTML(l) {
    var t = P && P.TYPES[l.type], st = P && P.STYLES[l.style];
    var hi = firstName(l.name) ? "Szia " + firstName(l.name) + "!" : "Szia!";
    var smsBody = l.demoUrl ? hi + " Elkészült a(z) " + (l.business || "vállalkozásod") + " weboldalának bemutatója: " + l.demoUrl + " – Orosz Ádám, Zala Studio" : hi + " Orosz Ádám vagyok a Zala Studiótól, a weboldal miatt írok. Mikor tudnánk pár percet beszélni?";
    var mailSubj = "Weboldal bemutató – " + (l.business || l.name);
    var mailBody = hi + "\n\nKöszönöm az érdeklődésed. " + (l.demoUrl ? "Elkészült a bemutató, itt nézheted meg a telefonodon: " + l.demoUrl : "Hamarosan elkészül a bemutató, és elküldöm a linkjét.") + "\n\nÜdv:\nOrosz Ádám\nZala Studio · zalastudio.hu";
    var h = '<div class="hero2">' + avatar(l, true) + "<div><h3>" + esc(l.business || l.name) + "</h3><p>" + esc([l.name, l.city].filter(Boolean).join(" · ")) + "</p></div></div>";
    h += '<div class="acts">' +
      '<a class="act" href="' + telHref(l.phone) + '" aria-disabled="' + !l.phone + '">' + ICON(I.phone) + "Hívás</a>" +
      '<a class="act" href="sms:' + String(l.phone || "").replace(/[^\d+]/g, "") + "?&body=" + encodeURIComponent(smsBody) + '" aria-disabled="' + !l.phone + '">' + ICON(I.sms) + "SMS</a>" +
      '<a class="act" href="mailto:' + esc(l.email) + "?subject=" + encodeURIComponent(mailSubj) + "&body=" + encodeURIComponent(mailBody) + '" aria-disabled="' + !l.email + '">' + ICON(I.mail) + "E-mail</a>" +
      '<button class="act" id="aCopy" aria-disabled="' + !(l.phone || l.email) + '">' + ICON(I.copy) + "Másolás</button></div>";
    h += '<div class="stpick" role="group" aria-label="Állapot">' + STATUS_ORDER.map(function (k) {
      return '<button data-st="' + k + '" style="--c:' + STATUS_COLOR[k] + '" aria-pressed="' + (l.status === k) + '">' + lab("status", k) + "</button>";
    }).join("") + "</div>";
    h += '<div id="nextBox">' + nextHTML(l) + "</div>";
    if (PAYMENTS && l.status !== "terv") h += payHTML(l);
    if (l.source === "tervezo" && P) {
      var plan = l.plan || l.recommended;
      h += '<div class="card design"><div class="mini"><div class="scr" id="miniScr"></div></div><div class="planbox"><span class="note" style="margin:0">Ezt tervezte</span><b>' + esc(lab("csomag", plan) || "–") + '</b><div class="p">' + (plan ? num(S.prices[plan]) + " Ft / hó" + (l.billing === "y" ? " · éves fizetés" : "") : "") + "</div>" +
        (l.recommended && l.plan && l.recommended !== l.plan ? '<div class="rec">Az oldal a(z) ' + esc(lab("csomag", l.recommended)) + " csomagot ajánlotta.</div>" : "") +
        (st ? '<div class="rec"><span class="swatch" style="background:' + st.p + '"></span>' + esc(st.label) + "</div>" : "") + "</div></div>";
    }
    h += '<div class="lbl">Válaszok</div><div class="card"><dl class="kv">' +
      (l.phone ? "<dt>Telefon</dt><dd><a href=\"" + telHref(l.phone) + '">' + esc(l.phone) + "</a></dd>" : "") +
      (l.email ? "<dt>E-mail</dt><dd><a href=\"mailto:" + esc(l.email) + '">' + esc(l.email) + "</a></dd>" : "") +
      (l.callTime ? "<dt>Hívható</dt><dd>" + esc(lab("hivhato", l.callTime)) + "</dd>" : "") +
      (t ? "<dt>Típus</dt><dd>" + esc(t.label) + "</dd>" : "") +
      (l.features && l.features.length ? '<dt>Funkciók</dt><dd><span class="tags">' + l.features.map(function (f) { return "<span>" + esc(lab("funkciok", f)) + "</span>"; }).join("") + "</span></dd>" : "") +
      (l.situation ? "<dt>Most</dt><dd>" + esc(lab("helyzet", l.situation)) + "</dd>" : "") +
      (l.link ? "<dt>Link</dt><dd><a href=\"" + esc(/^https?:/.test(l.link) ? l.link : "https://" + l.link) + '" target="_blank" rel="noopener noreferrer">' + esc(l.link) + "</a></dd>" : "") +
      (l.timing ? "<dt>Mikorra</dt><dd>" + esc(lab("mikorra", l.timing)) + "</dd>" : "") +
      "<dt>Beérkezett</dt><dd>" + fullDate(l.created) + "</dd>" +
      "<dt>Honnan</dt><dd>" + (l.source === "kezi" ? "Kézzel felvéve" : l.source === "tervezo" ? "Tervező" + (l.device ? ", " + (l.device === "mobil" ? "telefonról" : "számítógépről") : "") : "Rövid űrlap" + (l.entry === "szallas" ? ", szállásadós oldal" : "")) + "</dd></dl></div>";
    if (l.message) h += '<div class="lbl">Üzenet</div><div class="msg">' + esc(l.message) + "</div>";
    h += journeyHTML(l.journey);
    h += '<div class="lbl">Bemutató linkje <em id="demoSaved">Mentve</em></div><div class="inrow"><input class="inp" id="demoUrl" type="url" inputmode="url" placeholder="pl. ' + esc((P ? P.slug(l.business || l.name) : "nev")) + '.admcore.hu" value="' + esc(l.demoUrl) + '"><a class="sbtn" id="demoOpen" style="display:grid;place-items:center" target="_blank" rel="noopener noreferrer" href="' + esc(l.demoUrl ? (/^https?:/.test(l.demoUrl) ? l.demoUrl : "https://" + l.demoUrl) : "#") + '">Megnyitás</a></div>';
    h += '<div class="lbl">Jegyzet <em id="noteSaved">Mentve</em></div><textarea class="inp" id="note" placeholder="Pl. kedden hívni, fotókat küld e-mailben…">' + esc(l.note) + "</textarea>";
    h += '<div class="lbl">Előzmények</div><div class="card"><ul class="timeline">' + (l.history || []).slice().reverse().map(function (x) {
      return '<li><span class="chip c-' + x.status + '">' + lab("status", x.status) + "</span><span>" + fullDate(x.at) + "</span></li>";
    }).join("") + "</ul></div>";
    if (l.source !== "kezi" && !l.pay) h += '<button class="danger" id="bBlock">Kéretlen – letiltás</button>';
    h += '<button class="danger" id="bDel"' + (l.source !== "kezi" && !l.pay ? ' style="margin-top:10px"' : "") + '>Érdeklődő törlése</button>';
    return h;
  }
  function nextHTML(l) {
    if (l.status === "megrendelte" || l.status === "elutasitotta") return "";
    var days = [["Ma", 0], ["Holnap", 1], ["3 nap", 3], ["1 hét", 7]];
    return '<div class="lbl">Következő lépés <em id="nextSaved">Mentve</em></div><div class="card"><input class="inp nextw" id="nextWhat" maxlength="120" placeholder="Mi a teendő?" aria-label="Mi a teendő?" value="' + esc(l.nextWhat) + '">' +
      '<div class="nextd">' + days.map(function (d) { return '<button data-day="' + d[1] + '" aria-pressed="' + (l.next === isoDay(d[1])) + '">' + d[0] + "</button>"; }).join("") +
      '<label class="nextp">Más nap<input type="date" id="nextDay" min="' + isoDay() + '" value="' + esc(l.next) + '" aria-label="Más nap"></label></div>' +
      '<p class="note">' + (l.next ? (dayDiff(l.next) < 0 ? "<b>" + dayLabel(l.next) + "</b>, " : "") + new Date(l.next + "T12:00:00").toLocaleDateString("hu-HU", { month: "long", day: "numeric", weekday: "long" }) + "." + (S.settings && S.settings.notifyNext && S.settings.ntfyUrl ? " Aznap értesítést kapsz." : "") : "Még nincs nap kitűzve.") + "</p></div>";
  }
  function bindNext(l) {
    var box = $("#nextBox"), what = $("#nextWhat", box), day = $("#nextDay", box);
    if (!what) return;
    var save = function (body) {
      patch(l, body).then(function (n) { if (!n) return; box.innerHTML = nextHTML(n); bindNext(n); flash("#nextSaved"); });
    };
    $$("[data-day]", box).forEach(function (b) { b.addEventListener("click", function () { haptic(); save({ next: isoDay(+b.getAttribute("data-day")), nextWhat: what.value }); }); });
    day.addEventListener("change", function () { if (day.value) save({ next: day.value, nextWhat: what.value }); });
    what.addEventListener("change", function () { patch(l, { nextWhat: what.value }).then(function (n) { if (n) flash("#nextSaved"); }); });
  }
  function openLead(id, noHistory) {
    var l = S.leads.find(function (x) { return x.id === id; });
    if (!l) return;
    S.open = id;
    S.openPay = l.pay ? l.pay.state + l.pay.events.length + l.pay.code : "";
    openSheet(l.business || l.name, leadHTML(l), { noHistory: noHistory });
    if (P && l.source === "tervezo") {
      var scr = $("#miniScr");
      P.render(scr, { type: l.type || "etterem", biz: l.business, city: l.city, features: l.features, style: l.style || undefined });
    }
    bindLead(l);
    var on = $(".stpick [aria-pressed=true]"); // the current status is in view on a phone too
    if (on) on.parentNode.scrollLeft = on.offsetLeft - on.parentNode.offsetLeft - 16;
    if (!l.seen) api("/api/leads/" + l.id + "/seen", { method: "POST" }).then(function (j) { if (j.ok) { l.seen = true; updateBadge(); } });
  }
  function patch(l, body) {
    return api("/api/leads/" + l.id, { method: "PATCH", body: body }).then(function (j) {
      if (!j.ok) { toast(j.error || "Nem sikerült menteni."); return null; }
      var i = S.leads.findIndex(function (x) { return x.id === l.id; });
      if (i > -1) S.leads[i] = j.lead;
      updateBadge();
      return j.lead;
    });
  }
  function bindLead(l) {
    var body = $("#shBody");
    $$("[data-st]", body).forEach(function (b) {
      b.addEventListener("click", function () {
        var k = b.getAttribute("data-st"); if (k === l.status) return;
        haptic();
        $$("[data-st]", body).forEach(function (x) { x.setAttribute("aria-pressed", String(x === b)); });
        patch(l, { status: k }).then(function (n) {
          if (!n) return; l = n; toast(lab("status", k) + (n.next ? ". Teendő: " + dayLabel(n.next) : ""));
          $("#nextBox").innerHTML = nextHTML(n); bindNext(n);
          var tl = $(".timeline", body);
          if (tl) tl.innerHTML = (n.history || []).slice().reverse().map(function (x) { return '<li><span class="chip c-' + x.status + '">' + lab("status", x.status) + "</span><span>" + fullDate(x.at) + "</span></li>"; }).join("");
        });
      });
    });
    bindNext(l);
    if (PAYMENTS) bindPay(l);
    var copy = $("#aCopy");
    if (copy) copy.addEventListener("click", function () {
      var txt = [l.name, l.business, l.phone, l.email].filter(Boolean).join("\n");
      (navigator.clipboard ? navigator.clipboard.writeText(txt) : Promise.reject()).then(function () { toast("Kimásolva"); }, function () { toast("A másolás nem támogatott"); });
    });
    var note = $("#note"), nt = null;
    note.addEventListener("input", function () {
      clearTimeout(nt);
      nt = setTimeout(function () { patch(l, { note: note.value }).then(function (n) { if (n) { l = n; flash("#noteSaved"); } }); }, 700);
    });
    var demo = $("#demoUrl");
    demo.addEventListener("change", function () {
      patch(l, { demoUrl: demo.value }).then(function (n) {
        if (!n) return; l = n; flash("#demoSaved");
        var a = $("#demoOpen"); var v = n.demoUrl; a.href = v ? (/^https?:/.test(v) ? v : "https://" + v) : "#";
      });
    });
    $("#demoOpen").addEventListener("click", function (e) { if (!demo.value) { e.preventDefault(); demo.focus(); } });
    var blk = $("#bBlock");
    if (blk) blk.addEventListener("click", function () {
      confirmBox("Kéretlen kérés?", "Ez a kérés és a küldő többi új kérése eltűnik, és 30 napig erről a telefonszámról, e-mail-címről és eszközről nem tud új kérést küldeni a weboldalon. A Beállításokban bármikor feloldhatod.", "Letiltás").then(function (ok) {
        if (!ok) return;
        api("/api/leads/" + l.id + "/block", { method: "POST" }).then(function (j) {
          if (!j.ok) return toast(j.error || "Nem sikerült letiltani.");
          haptic();
          loadLeads().then(function () { updateBadge(); closeSheet(); toast(j.removed > 1 ? "Letiltva, " + j.removed + " kérés eltűnt" : "Letiltva"); });
          loadSettings();
        });
      });
    });
    $("#bDel").addEventListener("click", function () {
      confirmBox("Törlöd az érdeklődőt?", (l.business || l.name) + " minden adata végleg törlődik. Ezt nem lehet visszavonni.", "Törlés").then(function (ok) {
        if (!ok) return;
        api("/api/leads/" + l.id, { method: "DELETE" }).then(function (j) {
          if (!j.ok) return toast(j.error || "Nem sikerült törölni.");
          S.leads = S.leads.filter(function (x) { return x.id !== l.id; });
          updateBadge(); closeSheet(); toast("Törölve");
        });
      });
    });
  }
  /* ---------- payments ---------- */
  function siteBase() { return ((S.settings && S.settings.siteUrl) || "https://zalastudio.hu").replace(/\/$/, ""); }
  function payLink(p) { return siteBase() + "/fizetes/" + p.code; }
  function suggest(plan, iv) {
    var m = S.prices[plan] || 0, st = S.setup[plan] || [0, 0, 0];
    var f = S.settings && S.settings.vatMode === "netto" ? 1.27 : 1;
    var setup = S.settings && S.settings.spots > 0 ? st[iv === "year" ? 2 : 1] : st[0];
    return { amount: Math.round((iv === "year" ? m * 10 : m) * f), setup: Math.round(setup * f) };
  }
  var digits = function (v) { return Number(String(v || "").replace(/[^\d]/g, "")) || 0; };
  function payForm(l) {
    var plan = l.plan || l.recommended || "vallalkozas", iv = l.billing === "y" ? "year" : "month", sg = suggest(plan, iv);
    var opts = ["nevjegy", "vallalkozas", "rendeles", "premium"].map(function (k) { return '<option value="' + k + '"' + (k === plan ? " selected" : "") + ">" + esc(lab("csomag", k)) + "</option>"; }).join("") + '<option value="">Egyedi</option>';
    return '<div class="payform">' +
      '<div class="frow"><label class="fl"><span>Csomag</span><select class="inp sel" id="pyPlan">' + opts + "</select></label>" +
      '<div class="fl"><span>Fizet</span><div class="seg2" role="group" aria-label="Gyakoriság"><button type="button" data-iv="month" aria-pressed="' + (iv === "month") + '">Havonta</button><button type="button" data-iv="year" aria-pressed="' + (iv === "year") + '">Évente</button></div></div></div>' +
      '<div class="frow"><label class="fl"><span id="pyAmtL">Díj (Ft / ' + (iv === "year" ? "év" : "hó") + ')</span><input class="inp" id="pyAmt" inputmode="numeric" autocomplete="off" value="' + num(sg.amount) + '"></label>' +
      '<label class="fl"><span>Egyszeri díj (Ft)</span><input class="inp" id="pySetup" inputmode="numeric" autocomplete="off" value="' + num(sg.setup) + '"></label></div>' +
      '<p class="note" id="pySum"></p>' +
      '<button class="btn" id="pyCreate" style="width:100%">' + ICON(I.link) + "Fizetési link készítése</button></div>";
  }
  function payHTML(l) {
    var p = l.pay, si = S.stripe || {};
    var tag = p ? (p.live ? "" : ' <span class="tag-test">TESZT</span>') : si.keySet && !si.live ? ' <span class="tag-test">TESZT</span>' : "";
    var h = '<div class="lbl">Fizetés' + tag + "</div>";
    if (!p && !si.keySet) return h + '<div class="card"><p class="note" style="margin:0">Add meg a Stripe kulcsot, és itt egy gombnyomással fizetési linket küldhetsz az ügyfélnek. A díjat utána havonta automatikusan levonjuk.</p><div class="btnrow"><button class="btn sec" id="pyGoSet">Beállítások</button></div></div>';
    if (!p || p.state === "canceled") return h + (p ? payStatus(l) : "") + '<div class="card">' + payForm(l) + "</div>";
    return h + payStatus(l);
  }
  function payStatus(l) {
    var p = l.pay, unit = p.interval === "year" ? "év" : "hó";
    var h = '<div class="card paycard"><div class="payhead"><span class="chip c-pay-' + p.state + '">' + PAY_STATE[p.state] + "</span><span class=\"sp\"></span><b>" + num(p.amount) + " Ft</b><small>/ " + unit + "</small></div>";
    if (p.state === "pending") {
      h += '<p class="note">Az ügyfél a linken elfogadja a feltételeket, és megadja a kártyáját. ' + (p.setup ? "Most " + num(p.amount + p.setup) + " Ft-ot fizet (benne " + num(p.setup) + " Ft egyszeri díj), utána " : "Utána ") + (p.interval === "year" ? "évente " : "havonta ") + num(p.amount) + " Ft-ot.</p>" +
        '<div class="paylink"><span>' + esc(payLink(p).replace(/^https?:\/\//, "")) + "</span></div>" +
        '<div class="acts acts4"><button class="act" id="pyCopy">' + ICON(I.copy) + "Másolás</button>" +
        '<a class="act" id="pySms" aria-disabled="' + !l.phone + '">' + ICON(I.sms) + "SMS</a>" +
        '<a class="act" id="pyMail" aria-disabled="' + !l.email + '">' + ICON(I.mail) + "E-mail</a>" +
        '<a class="act" href="' + esc(payLink(p)) + '" target="_blank" rel="noopener">' + ICON(I.open) + "Megnézem</a></div>" +
        '<button class="txtl" id="pyDel">Link visszavonása</button>';
    } else if (p.state !== "canceled") {
      var stripeUrl = "https://dashboard.stripe.com/" + (p.live ? "" : "test/") + "subscriptions/" + encodeURIComponent(p.subscription || "");
      h += '<dl class="kv">' +
        (p.state === "canceling" ? "<dt>Megszűnik</dt><dd>" + (p.cancelAt ? new Date(p.cancelAt).toLocaleDateString("hu-HU") : "az időszak végén") + "</dd>" : p.nextCharge ? "<dt>Következő levonás</dt><dd>" + new Date(p.nextCharge).toLocaleDateString("hu-HU") + "</dd>" : "") +
        "<dt>Eddig befizetve</dt><dd>" + num(p.paid) + " Ft</dd>" +
        (p.consent ? "<dt>Feltételeket elfogadta</dt><dd>" + fullDate(p.consent.split(" · ")[0]) + "</dd>" : "") + "</dl>" +
        '<div class="btnrow">' + (p.subscription ? '<a class="btn sec" href="' + esc(stripeUrl) + '" target="_blank" rel="noopener">' + ICON(I.open) + "Stripe</a>" : "") +
        (p.state === "canceling" ? '<button class="btn sec" id="pyResume">Lemondás visszavonása</button>' : '<button class="btn sec warn" id="pyCancel">Lemondás</button>') + "</div>";
    }
    var ev = (p.events || []).slice().reverse();
    if (ev.length) {
      h += '<ul class="paylog">' + ev.map(function (e) {
        var bill = e.kind === "fizetve" ? '<button class="billchk" data-billed="' + esc(e.id) + '" aria-pressed="' + !!e.billed + '">' + ICON(I.check) + (e.billed ? "Kiszámlázva" : "Számlázandó") + "</button>" : "";
        return '<li class="k-' + e.kind + '"><span><b>' + PAY_EVENT[e.kind] + (e.amount ? " · " + num(e.amount) + " Ft" : "") + "</b><small>" + fullDate(e.at) + (e.url ? ' · <a href="' + esc(e.url) + '" target="_blank" rel="noopener">Nyugta</a>' : "") + "</small></span>" + bill + "</li>";
      }).join("") + "</ul>";
    }
    return h + "</div>";
  }
  function refreshLead(n) {
    var i = S.leads.findIndex(function (x) { return x.id === n.id; });
    if (i > -1) S.leads[i] = n;
    if (S.open === n.id) {
      S.openPay = n.pay ? n.pay.state + n.pay.events.length + n.pay.code : "";
      var top = $("#shBody").scrollTop;
      $("#shBody").innerHTML = leadHTML(n);
      if (P && n.source === "tervezo" && $("#miniScr")) P.render($("#miniScr"), { type: n.type || "etterem", biz: n.business, city: n.city, features: n.features, style: n.style || undefined });
      bindLead(n);
      $("#shBody").scrollTop = top;
    }
  }
  function markBilled(id, evId, billed) {
    api("/api/leads/" + id + "/pay/billed", { method: "POST", body: { id: evId, billed: billed } }).then(function (j) {
      if (!j.ok) return toast("Nem sikerült menteni.");
      refreshLead(j.lead); haptic(); toast(billed ? "Kiszámlázva" : "Visszaállítva");
      if (S.tab === "attekintes" && sheet.hidden) render(true);
    });
  }
  function bindPay(l) {
    var body = $("#shBody"), p = l.pay;
    var go = $("#pyGoSet", body); if (go) go.addEventListener("click", function () { closeSheet(); setTimeout(function () { setTab("beallitasok"); }, 300); });
    var create = $("#pyCreate", body);
    if (create) {
      var iv = l.billing === "y" ? "year" : "month";
      var plan = $("#pyPlan", body), amt = $("#pyAmt", body), setup = $("#pySetup", body), sumEl = $("#pySum", body);
      var paint = function () {
        var a = digits(amt.value), s = digits(setup.value);
        sumEl.textContent = a ? "Az ügyfél most " + num(a + s) + " Ft-ot fizet, utána " + (iv === "year" ? "évente " : "havonta ") + num(a) + " Ft-ot. " + ((S.stripe && S.stripe.vatNote) || "") : "Add meg a díjat.";
      };
      var refill = function () { if (!plan.value) return paint(); var sg = suggest(plan.value, iv); amt.value = num(sg.amount); setup.value = num(sg.setup); paint(); };
      plan.addEventListener("change", refill);
      $$("[data-iv]", body).forEach(function (b) {
        b.addEventListener("click", function () {
          iv = b.getAttribute("data-iv"); haptic();
          $$("[data-iv]", body).forEach(function (x) { x.setAttribute("aria-pressed", String(x === b)); });
          $("#pyAmtL", body).textContent = "Díj (Ft / " + (iv === "year" ? "év" : "hó") + ")";
          refill();
        });
      });
      [amt, setup].forEach(function (i) {
        i.addEventListener("input", paint);
        i.addEventListener("blur", function () { var v = digits(i.value); i.value = v ? num(v) : i === setup ? "0" : ""; });
      });
      paint();
      create.addEventListener("click", function () {
        var a = digits(amt.value), s = digits(setup.value);
        if (a < 175) return toast("A díj legalább 175 Ft legyen.");
        create.disabled = true;
        api("/api/leads/" + l.id + "/pay", { method: "POST", body: { plan: plan.value, amount: a, setup: s, interval: iv } }).then(function (j) {
          create.disabled = false;
          if (!j.ok) return toast(j.error || "Nem sikerült.");
          refreshLead(j.lead); haptic(); toast("Kész a link, küldd el az ügyfélnek");
        });
      });
    }
    if (!p) return;
    var link = p.code ? payLink(p) : "", who = l.business || "a weboldal";
    var hi = firstName(l.name) ? "Szia " + firstName(l.name) + "!" : "Szia!";
    var smsTxt = hi + " Itt tudod elindítani a(z) " + who + " előfizetését (" + num(p.amount) + " Ft/" + (p.interval === "year" ? "év" : "hó") + "): " + link + " – Orosz Ádám, Zala Studio";
    var sms = $("#pySms", body); if (sms) sms.href = "sms:" + String(l.phone || "").replace(/[^\d+]/g, "") + "?&body=" + encodeURIComponent(smsTxt);
    var mail = $("#pyMail", body);
    if (mail) mail.href = "mailto:" + encodeURIComponent(l.email || "") + "?subject=" + encodeURIComponent("Előfizetés indítása – " + who) + "&body=" + encodeURIComponent(hi + "\n\nKöszönöm, hogy minket választottál. Ezen a linken tudod elindítani az előfizetést, bankkártyával, Apple Pay-jel vagy Google Pay-jel:\n" + link + "\n\n" + (p.setup ? "Most " + num(p.amount + p.setup) + " Ft-ot fizetsz (benne az egyszeri beállítás), utána " : "Utána ") + (p.interval === "year" ? "évente " : "havonta ") + num(p.amount) + " Ft-ot vonunk le automatikusan. Minden befizetésről számlát küldünk.\n\nÜdv:\nOrosz Ádám\nZala Studio · zalastudio.hu");
    var cp = $("#pyCopy", body);
    if (cp) cp.addEventListener("click", function () {
      var done = function () { haptic(); toast("Link kimásolva"); };
      if (navigator.share && /Mobi|Android|iPhone/i.test(navigator.userAgent)) navigator.share({ title: "Előfizetés – Zala Studio", text: smsTxt, url: link }).catch(function () { /* closed */ });
      else (navigator.clipboard ? navigator.clipboard.writeText(link) : Promise.reject()).then(done, function () { toast(link); });
    });
    var del = $("#pyDel", body);
    if (del) del.addEventListener("click", function () {
      confirmBox("Visszavonod a linket?", "A link nem fog működni. Később újat készíthetsz.", "Visszavonás").then(function (ok) {
        if (!ok) return;
        api("/api/leads/" + l.id + "/pay", { method: "DELETE" }).then(function (j) { if (!j.ok) return toast(j.error || "Nem sikerült."); refreshLead(j.lead); toast("Visszavonva"); });
      });
    });
    var cancel = $("#pyCancel", body), resume = $("#pyResume", body);
    var subCall = function (path, msg) {
      return api("/api/leads/" + l.id + "/pay/" + path, { method: "POST" }).then(function (j) { if (!j.ok) return toast(j.error || "Nem sikerült."); refreshLead(j.lead); toast(msg); });
    };
    if (cancel) cancel.addEventListener("click", function () {
      confirmBox("Lemondod az előfizetést?", "A fizetett időszak végéig működik, utána nem vonunk le több díjat. Ezt vissza lehet vonni, amíg meg nem szűnik.", "Lemondás").then(function (ok) { if (ok) subCall("cancel", "Lemondva az időszak végére"); });
    });
    if (resume) resume.addEventListener("click", function () { subCall("resume", "Az előfizetés folytatódik"); });
    $$("[data-billed]", body).forEach(function (b) {
      b.addEventListener("click", function () { markBilled(l.id, b.getAttribute("data-billed"), b.getAttribute("aria-pressed") !== "true"); });
    });
  }
  function flash(sel) { var e = $(sel); if (!e) return; e.classList.add("on"); clearTimeout(e._t); e._t = setTimeout(function () { e.classList.remove("on"); }, 1600); }

  /* ---------- manual lead ---------- */
  $("#btnAdd").addEventListener("click", function () {
    var plans = '<option value="">Csomag (nem kötelező)</option>' + ["nevjegy", "vallalkozas", "rendeles", "premium"].map(function (k) { return '<option value="' + k + '">' + esc(lab("csomag", k)) + " – " + num(S.prices[k]) + " Ft/hó</option>"; }).join("");
    openSheet("Új érdeklődő", '<form class="form" id="addForm" autocomplete="off"><div class="seg2" role="group" aria-label="Ki keresett kit" style="margin-bottom:12px"><button type="button" data-who="uj" aria-pressed="true">Ő keresett engem</button><button type="button" data-who="terv" aria-pressed="false">Én keresném meg</button></div>' +
      '<input class="inp" name="business" placeholder="Vállalkozás neve" maxlength="120">' +
      '<input class="inp" name="name" placeholder="Kapcsolattartó neve" maxlength="80">' +
      '<input class="inp" name="phone" type="tel" placeholder="Telefonszám" maxlength="40" inputmode="tel">' +
      '<input class="inp" name="email" type="email" placeholder="E-mail" maxlength="120" inputmode="email">' +
      '<input class="inp" name="city" placeholder="Település" maxlength="60">' +
      '<select class="inp sel" name="plan">' + plans + "</select>" +
      '<textarea class="inp" name="note" placeholder="Jegyzet"></textarea>' +
      '<button class="btn" style="width:100%;margin-top:6px">Mentés</button><button type="button" class="btn sec" id="addMany" style="width:100%;margin-top:10px">Több név egyszerre</button></form>');
    var who = "uj";
    $$("[data-who]").forEach(function (b) { b.addEventListener("click", function () { who = b.getAttribute("data-who"); haptic(); $$("[data-who]").forEach(function (x) { x.setAttribute("aria-pressed", String(x === b)); }); }); });
    $("#addMany").addEventListener("click", openMany);
    $("#addForm").addEventListener("submit", function (e) {
      e.preventDefault();
      var d = {}; new FormData(e.target).forEach(function (v, k) { d[k] = v; });
      d.status = who;
      api("/api/leads", { method: "POST", body: d }).then(function (j) {
        if (!j.ok) return toast(j.error || "Nem sikerült menteni.");
        S.leads.unshift(j.lead); S.known[j.lead.id] = 1; updateBadge();
        closeSheet(); toast("Felvéve");
        setTimeout(function () { openLead(j.lead.id); }, 480);
      });
    });
  });

  function openMany() {
    openSheet("Több név egyszerre", '<form class="form" id="manyForm"><p class="note" style="margin:0 4px 12px">Akiket te keresnél meg. Egy sorba egy vállalkozás, a név után vesszővel jöhet a kapcsolattartó, a település, a telefon vagy az e-mail. Aki már szerepel a listában, azt kihagyja.</p>' +
      '<textarea class="inp" name="text" style="min-height:240px" placeholder="Kiss Pékség, Kiss Anna, Zalaszentgrót, 06 30 123 4567&#10;Zsuzsi Fodrászat"></textarea><button class="btn" style="width:100%;margin-top:6px">Felvétel a listába</button></form>', { noHistory: true });
    var f = $("#manyForm");
    f.text.focus({ preventScroll: true });
    f.addEventListener("submit", function (e) {
      e.preventDefault();
      var b = $("button", f); b.disabled = true;
      api("/api/leads/tobb", { method: "POST", body: { text: f.text.value } }).then(function (j) {
        b.disabled = false;
        if (!j.ok) return toast(j.error || "Nem sikerült menteni.");
        loadLeads().then(function () { S.filter = "terv"; closeSheet(); setTab("erdeklodok"); toast(j.added + " név felvéve" + (j.skipped ? ", " + j.skipped + " már szerepelt" : "")); });
      });
    });
  }

  /* ---------- settings ---------- */
  function saveSetting(body, msg) {
    return api("/api/settings", { method: "PUT", body: body }).then(function (j) {
      if (!j.ok) { toast(j.error || "Nem sikerült menteni."); return; }
      S.settings = j.settings; if (j.stripe) S.stripe = j.stripe;
      toast(j.synced === false ? "Mentve, de a weboldal app most nem érhető el" : msg || "Mentve");
    });
  }
  function bindSettings() {
    var map = { sNtfy: "ntfyUrl", sToken: "ntfyToken", sSite: "siteUrl", sDash: "dashUrl" };
    Object.keys(map).forEach(function (id) {
      var i = $("#" + id); if (!i) return;
      i.addEventListener("change", function () { var b = {}; b[map[id]] = i.value.trim(); saveSetting(b); });
    });
    $("#sLeads").addEventListener("change", function (e) { saveSetting({ notifyLeads: e.target.checked }); });
    $("#sNext").addEventListener("change", function (e) { var h = +e.target.value; saveSetting(h ? { notifyNext: true, nextHour: h } : { notifyNext: false }); });
    var wipe = $("#bWipe"); if (wipe) wipe.addEventListener("click", openWipe);
    if ($("#sPay")) $("#sPay").addEventListener("change", function (e) { saveSetting({ notifyPay: e.target.checked }); });
    [["sKey", "stripeKey"], ["sHook", "stripeWebhook"], ["sPortal", "portalUrl"]].forEach(function (x) {
      var i = $("#" + x[0]); if (!i) return;
      i.addEventListener("change", function () { var b = {}; b[x[1]] = i.value.trim(); saveSetting(b).then(function () { if (S.tab === "beallitasok") render(true); }); });
    });
    $("#sVat").addEventListener("change", function (e) { saveSetting({ vatMode: e.target.value }, "A weboldal árai frissültek").then(function () { if (S.tab === "beallitasok") render(true); }); });
    if ($("#bStripe")) $("#bStripe").addEventListener("click", function () {
      var b = this; b.disabled = true; b.textContent = "Ellenőrzés…";
      api("/api/stripe/test", { method: "POST" }).then(function (j) {
        b.disabled = false; b.textContent = "Kapcsolat ellenőrzése";
        toast(j.ok ? "Kapcsolódva: " + j.name + (j.live ? "" : " (teszt mód)") + (j.live && !j.charges ? " – a fizetés még nincs engedélyezve" : "") : j.error || "Nem sikerült");
      });
    });
    $("#sDown").addEventListener("change", function (e) { saveSetting({ notifyDown: e.target.checked }); });
    var spv = $("#spVal"), spT = null;
    var setSp = function (d) {
      var v = Math.max(0, Math.min(99, Number(spv.textContent) + d)); spv.textContent = v; haptic();
      clearTimeout(spT); spT = setTimeout(function () { saveSetting({ spots: v }, v ? "A weboldalon: még " + v + " hely" : "A kedvezmény eltűnt a weboldalról"); }, 500);
    };
    $("#spMinus").addEventListener("click", function () { setSp(-1); });
    $("#spPlus").addEventListener("click", function () { setSp(1); });
    $("#bTest").addEventListener("click", function () {
      var b = this; b.disabled = true;
      api("/api/test-ntfy", { method: "POST" }).then(function (j) { b.disabled = false; toast(j.ok ? "Elküldve, nézd meg a telefonod" : j.error || "Nem sikerült"); });
    });
    $$("[data-unblock]").forEach(function (b) {
      b.addEventListener("click", function () {
        var x = S.blocks[Number(b.getAttribute("data-unblock"))]; if (!x) return;
        confirmBox("Feloldod a letiltást?", x.label + " újra küldhet kérést a weboldalon.", "Feloldás").then(function (ok) {
          if (!ok) return;
          api("/api/blocks/remove", { method: "POST", body: { label: x.label } }).then(function (j) {
            if (!j.ok) return toast(j.error || "Nem sikerült.");
            S.blocks = j.blocks || []; render(true); toast("Feloldva");
          });
        });
      });
    });
    $("#bCheck").addEventListener("click", function () {
      var b = this; b.disabled = true; b.textContent = "Ellenőrzés…";
      api("/api/check", { method: "POST" }).then(function (j) { S.status = j.status; render(true); });
    });
    $("#b2fa").addEventListener("click", function () { S.twofa && S.twofa.on ? open2faOff() : open2fa(); });
    $("#bOthers").addEventListener("click", function () {
      confirmBox("Kilépteted a többi eszközt?", "Minden más telefonon, tableten és gépen újra be kell lépni. Ez az eszköz bent marad.", "Kiléptetés").then(function (ok) {
        if (ok) api("/api/2fa/logout-others", { method: "POST", body: {} }).then(function (j) { toast(j.ok ? "Minden más eszköz kilépett" : j.error || "Nem sikerült"); });
      });
    });
    $("#bPw").addEventListener("click", function () {
      var o = $("#pOld").value, n = $("#pNew").value;
      if (n.length < 8) return toast("Az új jelszó legalább 8 karakter legyen.");
      api("/api/password", { method: "POST", body: { old: o, new: n } }).then(function (j) {
        toast(j.ok ? "Jelszó módosítva, a többi eszköz kilépett" : j.error || "Nem sikerült");
        if (j.ok) { $("#pOld").value = ""; $("#pNew").value = ""; }
      });
    });
  }

  /* ---------- phone code (2FA): password → QR + first code → backup codes ---------- */
  function step2fa(title, html, path, body, done) {
    if (title) openSheet(title, "");
    $("#shBody").innerHTML = '<form class="form" id="fa" autocomplete="off">' + html + '<p class="faerr" role="alert"></p></form>';
    var f = $("#fa"), first = $("input", f), go = $("button:not([type])", f);
    setTimeout(function () { if (first) first.focus({ preventScroll: true }); }, title ? 320 : 0);
    f.addEventListener("submit", function (e) {
      e.preventDefault(); go.disabled = true;
      api("/api/2fa/" + path, { method: "POST", body: body(f) }).then(function (j) {
        go.disabled = false;
        if (j.ok) { haptic(); return done(j); }
        $(".faerr", f).textContent = j.error || "Nem sikerült.";
        f.classList.remove("shake"); void f.offsetWidth; f.classList.add("shake");
        if (first) first.select();
      });
    });
  }
  function open2fa() {
    step2fa("Kód a telefonról", '<p class="note" style="margin:0 4px 14px">Ezután ha valaki megszerzi a jelszavad, a telefonod nélkül akkor sem tud belépni. Megjegyzett eszközön és otthonról nem kér kódot.</p>' +
      '<div class="set"><label><span>Jelszavad</span><input type="password" name="p" autocomplete="current-password" required></label></div><button class="btn" style="width:100%;margin-top:14px">Tovább</button>',
      "start", function (f) { return { password: f.p.value }; }, function (j) {
        step2fa("", '<div class="qr"><img src="' + esc(j.qr) + '" alt="QR-kód a hitelesítő apphoz" width="220" height="220"></div>' +
          '<a class="btn sec" style="width:100%" href="' + esc(j.uri) + '">Megnyitás a Jelszavak appban</a>' +
          '<p class="note" style="margin:12px 4px 14px">Ezen az eszközön nyomd meg a gombot, másik telefonnal olvasd be a kódot. Kézzel is beírhatod: <b class="mono">' + esc(j.secret.replace(/(.{4})/g, "$1 ").trim()) + "</b></p>" +
          '<div class="set"><label><span>A hatjegyű kód</span><input type="text" name="c" inputmode="numeric" autocomplete="one-time-code" maxlength="8" placeholder="000 000" required></label></div><button class="btn" style="width:100%;margin-top:14px">Bekapcsolás</button>',
          "on", function (f) { return { code: f.c.value }; }, function (k) {
            var txt = "Zala Studio Irányítópult, tartalék kódok (mindegyik egyszer jó):\n" + k.codes.join("\n");
            $("#shTitle").textContent = "Bekapcsolva";
            $("#shBody").innerHTML = '<p class="note" style="margin:0 4px 14px">Mentsd el ezeket a tartalék kódokat, például a Jegyzetekbe. Ha nincs nálad a telefon, ezekkel is beléphetsz. Mindegyik egyszer jó, és többet nem látod őket.</p>' +
              '<div class="card codes">' + k.codes.map(function (c) { return "<b>" + esc(c) + "</b>"; }).join("") + '</div><div class="btnrow"><button class="btn sec" id="faCopy">Másolás</button><button class="btn" id="faDone">Elmentettem</button></div>';
            $("#faCopy").addEventListener("click", function () { (navigator.clipboard ? navigator.clipboard.writeText(txt) : Promise.reject()).then(function () { toast("Kimásolva"); }, function () { toast("Jelöld ki és másold ki kézzel"); }); });
            $("#faDone").addEventListener("click", function () { closeSheet(); });
            loadSettings();
          });
      });
  }
  function open2faOff() {
    var remote = S.twofa && S.twofa.remote;
    step2fa("Kód kikapcsolása", '<p class="note" style="margin:0 4px 14px">Utána a jelszó egyedül is elég a belépéshez, bárhonnan.</p><div class="set"><label><span>Jelszavad</span><input type="password" name="p" autocomplete="current-password" required></label>' +
      (remote ? '<label><span>Kód a telefonról</span><input type="text" name="c" inputmode="numeric" autocomplete="one-time-code" maxlength="14" placeholder="000 000" required></label>' : "") +
      '</div><button class="btn" style="width:100%;margin-top:14px">Kikapcsolás</button>',
      "off", function (f) { return { password: f.p.value, code: f.c ? f.c.value : "" }; }, function () { loadSettings().then(function () { closeSheet(); toast("A telefonos kód kikapcsolva"); }); });
  }

  /* ---------- refresh + polling ---------- */
  function refreshAll(spin) {
    var b = $("#btnRefresh"); if (spin) b.classList.add("spin");
    return Promise.all([loadLeads(true), loadStats(), loadStatus()]).then(function () {
      b.classList.remove("spin");
      softRender();
    }, function () { b.classList.remove("spin"); });
  }
  $("#btnRefresh").addEventListener("click", function () { haptic(); refreshAll(true); });
  setInterval(function () { if (!document.hidden) loadLeads(true).then(softRender); }, 20000);
  setInterval(function () { if (!document.hidden) Promise.all([loadStats(), loadStatus()]).then(softRender); }, 60000);
  document.addEventListener("visibilitychange", function () { if (!document.hidden) refreshAll(); });

  /* =========================================================
     Adó – revenue log, estimates and deadlines for átalányadó.
     The figures are estimates; the people concerned check them with NAV.
     ========================================================= */
  S.tax = null; S.taxYear = new Date().getFullYear(); S.taxWho = "";
  function loadTax() { return api("/api/ado").then(function (j) { if (j.ok) { j.invoices = j.invoices || []; j.people = j.people || []; S.tax = j; } }); }
  function taxParams(year) {
    var ys = (S.tax && S.tax.years) || {}, best = null;
    Object.keys(ys).forEach(function (k) { if (+k <= year && (!best || +k > +best)) best = k; });
    return ys[String(year)] || (best ? ys[best] : { minWage: 322800, guaranteed: 373200, vatLimit: 20000000 });
  }
  function monthsActive(reg, year) {
    if (!reg) return 0;
    var y = +reg.slice(0, 4), m = +reg.slice(5, 7);
    if (y > year) return 0;
    if (y < year) return 12;
    return 12 - m + 1;
  }
  function personName(id) { var p = (S.tax.people || []).filter(function (x) { return x.id === id; })[0]; return p ? p.name : id; }
  function taxCalc(p, year) {
    var Y = taxParams(year), k = (S.tax.costRatio || 45) / 100;
    var inv = S.tax.invoices.filter(function (i) { return i.person === p.id && i.date.slice(0, 4) === String(year); });
    var R = inv.reduce(function (s, i) { return s + i.amount; }, 0);
    var income = R * (1 - k), free = Y.minWage * 6, taxable = Math.max(0, income - free);
    var months = monthsActive(p.registered, year), base = p.skilled ? Y.guaranteed : Y.minWage;
    var jBase = p.side ? taxable : Math.max(taxable, base * months);
    var szja = taxable * 0.15, tb = jBase * 0.185, szocho = jBase * 0.13;
    return { n: inv.length, R: R, income: income, free: free, taxable: taxable, szja: szja, tb: tb, szocho: szocho, total: szja + tb + szocho,
      months: months, minMonthly: p.side ? 0 : base * 0.315, freeRevenue: free / (1 - k), vat: Y.vatLimit, cap: Y.minWage * 120, k: k };
  }
  function bar(label, val, max, right, warnAt) {
    var pct = max ? Math.min(100, val / max * 100) : 0;
    var col = pct >= 100 ? "var(--red)" : pct >= (warnAt || 80) ? "var(--orange)" : "var(--green)";
    return '<div class="hbar"><span>' + label + "</span><b>" + right + "</b><u><i style=\"width:" + pct.toFixed(1) + "%;background:" + col + '"></i></u></div>';
  }
  function viewTax() {
    if (!S.tax) return '<div class="card empty"><b>Betöltés…</b></div>';
    var T = S.tax, year = S.taxYear, h = "";
    var years = {}; years[new Date().getFullYear()] = 1;
    T.invoices.forEach(function (i) { years[+i.date.slice(0, 4)] = 1; });
    var ylist = Object.keys(years).map(Number).sort();
    if (ylist.length > 1) h += '<div class="pills" style="margin:0 0 12px">' + ylist.map(function (y) { return '<button class="pill" aria-pressed="' + (y === year) + '" data-taxyear="' + y + '">' + y + "</button>"; }).join("") + "</div>";
    var calcs = T.people.map(function (p) { return taxCalc(p, year); });
    var totR = calcs.reduce(function (s, c) { return s + c.R; }, 0), totTax = calcs.reduce(function (s, c) { return s + c.total; }, 0);
    var leftFree = calcs.reduce(function (s, c) { return s + Math.max(0, c.freeRevenue - c.R); }, 0);
    var nd = (T.deadlines || [])[0];
    var big = function (n) { return n >= 1e6 ? (n / 1e6).toFixed(1).replace(".", ",") + "<small>M Ft</small>" : num(n) + "<small>Ft</small>"; };
    h += '<div class="kpis taxkpis">' +
      kpi("var(--green)", I.coin, "Bevétel, " + year, big(totR), T.people.length > 1 ? T.people.length + " fő együtt" : "eddig ebben az évben") +
      kpi(totTax > 0 ? "var(--orange)" : "var(--teal)", I.receipt, "Várható adó", big(totTax), totTax > 0 ? "egész évre számolva" : "az adómentes kereten belül") +
      kpi("var(--indigo)", I.check, "Adómentesen még", big(leftFree), "bevétel, összesen") +
      kpi(nd && nd.days <= 7 ? "var(--red)" : "var(--blue)", I.cal, "Következő határidő", nd ? esc(nd.date.slice(5).replace("-", ". ")) + "." : "–", nd ? esc(nd.title) + " · " + (nd.days === 0 ? "ma" : nd.days + " nap") : "") +
      "</div>";
    var notReg = T.people.filter(function (p) { return !p.registered; });
    if (notReg.length) h += '<div class="card warnbox"><b>' + esc(notReg.map(function (p) { return p.name; }).join(" és ")) + (notReg.length > 1 ? " még nincsenek" : " még nincs") + " bejelentve egyéni vállalkozóként.</b>" + (T.people.length > 1 ? "Amíg nincs, ne fogadjatok el pénzt." : "Amíg nincs, ne fogadj el pénzt.") + " Ha megvan, írd be a bejelentés dátumát (koppints a névre).</div>";
    h += T.people.length > 1 ? '<div class="cols c2">' : "<div>";
    T.people.forEach(function (p, pi) {
      var c = calcs[pi];
      var ini = p.name.split(" ").filter(Boolean).map(function (w) { return w.charAt(0); }).join("").slice(0, 2);
      h += '<div class="card taxp"><button class="taxp__head" data-taxperson="' + esc(p.id) + '"><span class="taxp__av" style="background:' + (pi % 2 ? "var(--indigo)" : "var(--tint)") + '">' + esc(ini) + "</span><b>" + esc(p.name) + '</b><span class="chip" style="color:' + (p.side ? "var(--green)" : "var(--orange)") + '">' + (p.side ? "Mellékállású" : "Főállású") + "</span>" + (p.registered ? "" : '<span class="chip">Nincs bejelentve</span>') + '<span class="sp"></span>' + ICON('<path d="M9 6l6 6-6 6"/>', "chev") + "</button>";
      h += '<div class="taxp__big">' + num(c.R) + '<small>Ft bevétel, ' + year + "</small></div>";
      h += '<p class="note" style="margin-top:0">' + c.n + " tétel · jövedelem (" + Math.round((1 - c.k) * 100) + "%): " + num(c.income) + " Ft</p>";
      h += bar("Adómentes jövedelem", Math.min(c.income, c.free), c.free, num(Math.min(c.income, c.free)) + "<small>/ " + num(c.free) + "</small>", 85);
      h += bar("Alanyi ÁFA-mentesség", c.R, c.vat, num(c.R) + "<small>/ " + num(c.vat) + "</small>");
      h += bar("Átalányadó határa", c.R, c.cap, num(c.R) + "<small>/ " + num(c.cap) + "</small>");
      var left = c.freeRevenue - c.R;
      h += '<p class="note">' + (left > 0 ? "Még kb. <b>" + num(left) + " Ft</b> bevételig nem kell SZJA-t fizetni." : "Az adómentes részt már túllépted, a fölötte lévő jövedelem adózik.") + "</p>";
      h += '<div class="taxsum"><span>Várható adó és járulék, ' + year + '</span><b>' + num(c.total) + " Ft</b></div>";
      h += '<p class="note" style="margin-top:4px">SZJA ' + num(c.szja) + " · TB-járulék " + num(c.tb) + " · szocho " + num(c.szocho) + "</p>";
      if (!p.side && p.registered) h += '<p class="note warn">Főállásúként havonta legalább kb. <b>' + num(c.minMonthly) + " Ft</b> járulékot kell fizetni akkor is, ha nincs bevétel (" + c.months + " hónap " + year + "-ben).</p>";
      if (!p.side && !p.registered) h += '<p class="note">Ha főállásúként jelentkezik be, havonta legalább kb. ' + num(c.minMonthly) + " Ft járulék jön. Ha nappali tagozatos diák, vagy heti 36 órás munkája van, csak a tényleges jövedelme után fizet: kérdezd meg a NAV-ot (1819).</p>";
      h += "</div>";
    });
    h += "</div>";
    if (T.people.length > 1) h += '<p class="note" style="margin:10px 6px 0">Átalányadónál nem lehet költséget levonni: ha valaki a bevételéből a másiknak fizet, az nem csökkenti a saját adóját. Ezért egyszerűbb, ha mindenki a saját munkáját számlázza közvetlenül az ügyfélnek.</p>';
    // revenue log
    var list = T.invoices.filter(function (i) { return i.date.slice(0, 4) === String(year) && (!S.taxWho || i.person === S.taxWho); });
    h += '<div class="hdr"><h2>Bevételek</h2><span class="sp"></span><button id="taxAdd">Új bevétel</button></div>';
    if (T.people.length > 1) h += '<div class="pills" style="margin:0 0 10px"><button class="pill' + (!S.taxWho ? " on" : "") + '" data-taxwho="">Mindenki</button>' + T.people.map(function (p) { return '<button class="pill" aria-pressed="' + (S.taxWho === p.id) + '" data-taxwho="' + esc(p.id) + '">' + esc(p.name.split(" ").slice(-1)[0]) + "</button>"; }).join("") + "</div>";
    h += list.length ? '<div class="list">' + list.map(function (i) {
      return '<button class="row" data-taxinv="' + esc(i.id) + '"><span class="av" style="background:var(--green)">' + ICON(I.receipt) + '</span><span class="t"><b>' + esc(i.client || "Bevétel") + "</b><span>" + esc([i.number, T.people.length > 1 ? personName(i.person) : ""].filter(Boolean).join(" · ")) + '</span></span><span class="r"><b class="amt">' + num(i.amount) + " Ft</b><small>" + esc(i.date.replace(/-/g, ". ")) + ".</small></span></button>";
    }).join("") + "</div>" : '<div class="card empty"><b>Még nincs bevétel ' + year + '-ben</b>Minden befizetést írj ide a számla kiállításakor. Ebből lesz a kötelező bevételi nyilvántartás.</div>';
    h += '<div class="btnrow"><a class="btn sec" href="/api/ado/bevetelek.csv?ev=' + year + (S.taxWho ? "&szemely=" + encodeURIComponent(S.taxWho) : "") + '" download>Bevételi nyilvántartás (CSV)</a></div>';
    // deadlines
    h += '<div class="hdr"><h2>Határidők</h2></div><div class="list">' + (T.deadlines || []).map(function (d) {
      var c = d.days <= 7 ? "var(--red)" : d.days <= 30 ? "var(--orange)" : "var(--gray)";
      return '<div class="row"><span class="av" style="background:' + c + '">' + ICON(I.cal) + '</span><span class="t"><b>' + esc(d.title) + '</b><span class="wrap2">' + esc(d.what) + '</span></span><span class="r"><b>' + esc(d.date.slice(5).replace("-", ". ")) + '.</b><small>' + (d.days === 0 ? "ma" : d.days === 1 ? "holnap" : d.days + " nap") + "</small></span></div>";
    }).join("") + "</div>";
    h += '<p class="note" style="margin:8px 6px 0">A határidők a szokásos menetrendet mutatják. A pontos dátumokat és teendőket nézd meg a nav.gov.hu-n és az önkormányzatnál.</p>';
    h += '<div class="btnrow" style="justify-content:center;margin-top:18px"><button class="btn sec" id="taxParams">Számítás beállításai</button></div>';
    h += '<p class="note" style="margin:10px 6px 0;text-align:center">Becslés a beírt adatokból, nem adótanácsadás. Ha bizonytalan vagy, hívd a NAV-ot: 1819.</p>';
    return h;
  }
  function bindTax() {
    var a = $("#taxAdd"); if (a) a.addEventListener("click", function () { openInvoice(null); });
    var pb = $("#taxParams"); if (pb) pb.addEventListener("click", openTaxParams);
  }
  function openTaxParams() {
    var T = S.tax, year = S.taxYear, Y = taxParams(year);
    openSheet("Számítás, " + year, '<p class="note" style="margin:0 6px 12px">Ezekből számolja az Adó fül a becslést. Januárban írd be az új évi minimálbért.</p><div class="set">' +
      '<label><span>Minimálbér<small>havi, Ft</small></span><input type="text" inputmode="numeric" data-taxset="minWage" value="' + num(Y.minWage) + '"></label>' +
      '<label><span>Garantált bérminimum<small>havi, Ft</small></span><input type="text" inputmode="numeric" data-taxset="guaranteed" value="' + num(Y.guaranteed) + '"></label>' +
      '<label><span>ÁFA-mentesség határa<small>éves bevétel, Ft</small></span><input type="text" inputmode="numeric" data-taxset="vatLimit" value="' + num(Y.vatLimit) + '"></label>' +
      '<label><span>Költséghányad<small>átalányadó, %</small></span><input type="text" inputmode="numeric" data-taxset="costRatio" value="' + (T.costRatio || 45) + '"></label>' +
      "<label><span>Emlékeztető a határidők előtt<small>ntfy, egy héttel és egy nappal előtte</small></span>" + sw("taxRemind", T.remind) + "</label></div>");
    $$("#shBody [data-taxset]").forEach(function (i) {
      i.addEventListener("change", function () {
        var k = i.getAttribute("data-taxset"), v = parseInt(i.value.replace(/\D/g, ""), 10) || 0, b = {};
        b[k] = v; if (k !== "costRatio") b.year = String(S.taxYear);
        api("/api/ado/beallitas", { method: "PUT", body: b }).then(function (r) { if (r.ok) { S.tax = r; toast("Mentve"); } else toast(r.error || "Nem sikerült menteni."); });
      });
    });
    $("#taxRemind").addEventListener("change", function (e) { api("/api/ado/beallitas", { method: "PUT", body: { remind: e.target.checked } }).then(function (r) { if (r.ok) { S.tax = r; toast("Mentve"); } }); });
  }
  function openInvoice(id) {
    var T = S.tax, inv = id ? T.invoices.filter(function (i) { return i.id === id; })[0] : null;
    var today = T.today || new Date().toISOString().slice(0, 10);
    var who = inv ? inv.person : (S.taxWho || (T.people[0] && T.people[0].id));
    var opts = T.people.map(function (p) { return '<option value="' + esc(p.id) + '"' + (p.id === who ? " selected" : "") + ">" + esc(p.name) + "</option>"; }).join("");
    openSheet(inv ? "Bevétel" : "Új bevétel", '<form class="form" id="invForm" autocomplete="off">' +
      '<p class="note" style="margin:0 4px 12px">Akkor írd be, amikor a pénz megérkezett, a számla adataival.</p>' +
      (T.people.length > 1 ? '<select class="inp sel" name="person">' + opts + "</select>" : '<input type="hidden" name="person" value="' + esc(who || "") + '">') +
      '<input class="inp" name="amount" inputmode="numeric" placeholder="Összeg (Ft)" value="' + (inv ? num(inv.amount) : "") + '" required>' +
      '<input class="inp" name="date" type="date" value="' + esc(inv ? inv.date : today) + '" required>' +
      '<input class="inp" name="client" placeholder="Ügyfél" maxlength="120" value="' + esc(inv ? inv.client : "") + '">' +
      '<input class="inp" name="number" placeholder="Számla száma" maxlength="60" value="' + esc(inv ? inv.number : "") + '">' +
      '<textarea class="inp" name="note" placeholder="Megjegyzés (pl. havidíj, november)">' + esc(inv ? inv.note : "") + "</textarea>" +
      '<button class="btn" style="width:100%;margin-top:6px">Mentés</button>' +
      (inv ? '<button type="button" class="danger" id="invDel">Törlés</button>' : "") + "</form>");
    $("#invForm").addEventListener("submit", function (e) {
      e.preventDefault();
      var d = {}; new FormData(e.target).forEach(function (v, k) { d[k] = v; });
      api(inv ? "/api/ado/szamla/" + inv.id : "/api/ado/szamla", { method: inv ? "PUT" : "POST", body: d }).then(function (j) {
        if (!j.ok) return toast(j.error || "Nem sikerült menteni.");
        S.tax = j; S.taxYear = +d.date.slice(0, 4); closeSheet(); toast("Mentve");
      });
    });
    var del = $("#invDel");
    if (del) del.addEventListener("click", function () {
      confirmBox("Törlöd ezt a bevételt?", num(inv.amount) + " Ft, " + inv.date, "Törlés").then(function (ok) {
        if (!ok) return;
        api("/api/ado/szamla/" + inv.id, { method: "DELETE" }).then(function (j) { if (j.ok) { S.tax = j; closeSheet(); toast("Törölve"); } });
      });
    });
  }
  function openPerson(id) {
    var p = S.tax.people.filter(function (x) { return x.id === id; })[0]; if (!p) return;
    openSheet(p.name, '<div class="set">' +
      '<label class="stack"><span>Név</span><input type="text" id="tpName" value="' + esc(p.name) + '" maxlength="60"></label>' +
      '<label class="stack"><span>Egyéni vállalkozó bejelentésének napja<small>Üresen hagyva: még nincs bejelentve</small></span><input type="date" id="tpReg" value="' + esc(p.registered) + '"></label>' +
      "<label><span>Mellékállású<small>Nappali tagozatos diák, vagy legalább heti 36 órás munkaviszony mellett: nincs minimum járulék (Tbj. 42. § (2)). Erősítsd meg a NAV-nál.</small></span>" + sw("tpSide", p.side) + "</label>" +
      "<label><span>Garantált bérminimum alapján<small>Főállásnál, ha a munka szakképzettséget igényel</small></span>" + sw("tpSkilled", p.skilled) + "</label>" +
      "</div>");
    var save = function (b) { api("/api/ado/szemely/" + encodeURIComponent(p.id), { method: "PUT", body: b }).then(function (j) { if (j.ok) { S.tax = j; toast("Mentve"); } else toast(j.error || "Nem sikerült menteni."); }); };
    $("#tpName").addEventListener("change", function (e) { save({ name: e.target.value }); });
    $("#tpReg").addEventListener("change", function (e) { save({ registered: e.target.value }); });
    $("#tpSide").addEventListener("change", function (e) { save({ side: e.target.checked }); });
    $("#tpSkilled").addEventListener("change", function (e) { save({ skilled: e.target.checked }); });
  }
  $("#main").addEventListener("click", function (e) {
    var t = e.target.closest("[data-taxyear],[data-taxwho],[data-taxinv],[data-taxperson]");
    if (!t) return;
    haptic();
    if (t.hasAttribute("data-taxyear")) { S.taxYear = +t.getAttribute("data-taxyear"); render(true); }
    else if (t.hasAttribute("data-taxwho")) { S.taxWho = t.getAttribute("data-taxwho"); render(true); }
    else if (t.hasAttribute("data-taxinv")) openInvoice(t.getAttribute("data-taxinv"));
    else openPerson(t.getAttribute("data-taxperson"));
  });

  /* ---------- start ---------- */
  // A notification opens /#teendo (today's list) or /#lead=<id>, also when the app is already open.
  function fromHash() {
    var m = location.hash.match(/lead=([0-9a-f-]{36})/i), due = location.hash === "#teendo";
    if (!m && !due) return;
    try { history.replaceState(null, "", "/"); } catch (e) { /* ignore */ }
    if (due) { closeSheet(true); setTab("attekintes"); } else openLead(m[1].toLowerCase());
  }
  api("/api/me").then(function (j) {
    S.L = j.labels; S.prices = j.prices; S.setup = j.setup || {}; S.statusVersion = j.version;
    var saved = null; try { saved = localStorage.getItem("core-dash-tab"); } catch (e) { /* ignore */ }
    if (saved && ["attekintes", "erdeklodok", "latogatok", "ado", "beallitasok"].indexOf(saved) > -1) S.tab = saved;
    return Promise.all([loadLeads(false), loadStats(), loadStatus(), loadSettings()]);
  }).then(function () {
    setTab(S.tab, true);
    fromHash();
    window.addEventListener("hashchange", fromHash);
  });
  if (document.fonts && document.fonts.ready) document.fonts.ready.then(moveKnob);
})();
