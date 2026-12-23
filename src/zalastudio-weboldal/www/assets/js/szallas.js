/* Zala Studio – commission calculator (szallas.html).
   The starting numbers can also come from the address, for a link made for one owner:
   /szallas?ej=60&ar=34000&j=15&k=3  (nights, average price, commission %, direct out of 10). */
(function () {
  "use strict";
  var $ = function (id) { return document.getElementById(id); };
  var n = $("cN"), p = $("cP"), c = $("cC"), s = $("cS"), slip = $("slip");
  var YEAR = Number(slip.getAttribute("data-year"));
  var NB = "\u00a0", used = false;
  var fmt = function (v) { return String(Math.round(v)).replace(/\B(?=(\d{3})+(?!\d))/g, NB); };
  var ft = function (v) { return fmt(v) + NB + "Ft"; };
  var hu = function (v) { return String(v).replace(".", ","); };

  // "30.000 Ft", "30 000", "30e", "30 ezer" → 30000
  function whole(v, max) {
    var t = String(v).toLowerCase(), k = /\d\s*(e|ezer)\b/.test(t);
    var x = k ? parseFloat(t.replace(/\s/g, "").replace(",", ".")) * 1000 : parseInt(t.replace(/\D/g, ""), 10);
    return Math.min(max, Math.max(0, Math.round(x) || 0));
  }
  function percent(v) { return Math.min(50, Math.max(0, Math.round((parseFloat(String(v).replace(",", ".").replace(/[^\d.]/g, "")) || 0) * 10) / 10)); }
  var read = function () { return { n: whole(n.value, 20000), p: whole(p.value, 2000000), c: percent(c.value), s: Number(s.value) }; };

  function why(d, per, keep) {
    var plan = "A Vállalkozás csomag egy évre " + ft(YEAR) + ". ";
    if (!d.n || !per) return "Írd be mindhárom számot, és itt látod az eredményt.";
    var need = Math.ceil(YEAR / per), have = Math.round(d.n * d.s / 10);
    if (need > d.n) return plan + "Ennyi éjszakánál a jutalék magában nem fedezi, akkor sem, ha mindenki közvetlenül foglal.";
    if (keep >= YEAR) return plan + "Ezt " + fmt(need) + " közvetlenül foglalt éjszaka jutaléka fedezi, nálad " + fmt(have) + " ilyen lenne.";
    return plan + "Ehhez " + fmt(need) + " közvetlenül foglalt éjszaka kellene, nálad most " + fmt(have) + " jön ki.";
  }
  function paint() {
    var d = read(), rev = d.n * d.p, per = d.p * d.c / 100, com = d.n * per, keep = com * d.s / 10;
    $("rRev").textContent = ft(rev);
    $("rPct").textContent = hu(d.c);
    $("rCom").textContent = (com ? "−" : "") + ft(com);
    $("rNet").textContent = ft(rev - com);
    $("rShare").textContent = $("cSo").textContent = String(d.s);
    $("rKeep").textContent = ft(keep);
    $("rWhy").textContent = why(d, per, keep);
    s.style.setProperty("--p", d.s * 10 + "%");
    $("bCom").style.transform = "scaleX(" + (rev ? d.c / 100 : 0) + ")";
    $("bKeep").style.transform = "scaleX(" + (rev ? d.c / 100 * d.s / 10 : 0) + ")";
    if (!used) return;
    var own = fmt(d.n) + " éjszaka, " + ft(d.p) + " átlagár, " + hu(d.c) + "% jutalék";
    $("calcMsg").value = "Kalkulátor: " + own + ", 10 foglalásból " + d.s + " közvetlen. Egy évben " + ft(com) + " jutalék.";
    $("calcNote").textContent = "A kalkulátorba írt számaidat is elküldjük: " + own + ".";
    $("calcNote").hidden = false;
  }
  function touched() { if (!used) { used = true; window.ZS.track("calc"); } paint(); }

  [n, p, c, s].forEach(function (el) { el.addEventListener("input", touched); });
  n.addEventListener("blur", function () { n.value = fmt(read().n); });
  p.addEventListener("blur", function () { p.value = fmt(read().p); });
  c.addEventListener("blur", function () { c.value = hu(read().c); });
  // Tapping a field selects the number, so typing replaces it (again after the tap ends, for iPhones).
  [n, p, c].forEach(function (el) { el.addEventListener("focus", function () { var v = el.value; el.select(); setTimeout(function () { if (el.value === v && document.activeElement === el) el.select(); }, 60); }); });
  // Enter goes to the next field, after the last one the result comes into view.
  $("calcForm").addEventListener("keydown", function (e) {
    if (e.key !== "Enter" || e.target === s) return;
    e.preventDefault();
    var next = e.target === n ? p : e.target === p ? c : null;
    if (next) return next.focus();
    e.target.blur();
    slip.scrollIntoView({ behavior: window.matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "nearest" });
  });

  var q = new URLSearchParams(location.search);
  if (q.get("ej")) n.value = fmt(whole(q.get("ej"), 20000));
  if (q.get("ar")) p.value = fmt(whole(q.get("ar"), 2000000));
  if (q.get("j")) c.value = hu(percent(q.get("j")));
  if (/^(10|\d)$/.test(q.get("k") || "")) s.value = q.get("k");
  paint();

  fetch("/api/info", { headers: { Accept: "application/json" } }).then(function (r) { return r.ok ? r.json() : null; }).then(function (j) {
    if (!j || typeof j.spots !== "number") return;
    if (j.spots < 1) $("promo").hidden = true;
    else document.querySelector("[data-spots-n]").textContent = String(j.spots);
  }).catch(function () { /* the written offer stays */ });
})();
