/* Zala Studio – shared by the home page and szallas.html: statistics ping, tidying of typed
   phone numbers / names / e-mails, and the short request form (#quickForm). Load before site.js. */
(function () {
  "use strict";
  var $ = function (s, r) { return (r || document).querySelector(s); };

  /* ---------- Statistics (counts; per visitor only with cookie consent, see consent.js and adatvedelem.html) ---------- */
  function track(t, extra) {
    try {
      var d = { t: t, p: location.pathname };
      if (extra) for (var k in extra) d[k] = extra[k];
      var body = JSON.stringify(d);
      if (navigator.sendBeacon) navigator.sendBeacon("/api/e", new Blob([body], { type: "text/plain" }));
      else fetch("/api/e", { method: "POST", body: body, keepalive: true, headers: { "Content-Type": "text/plain" } });
    } catch (e) { /* statistics must never break the page */ }
  }
  var ref = "";
  try { if (document.referrer) { var ru = new URL(document.referrer); if (ru.host !== location.host) ref = ru.host; } } catch (e) { /* ignore */ }
  track("pv", { r: ref, w: window.innerWidth });
  document.addEventListener("click", function (e) {
    var a = e.target.closest && e.target.closest('a[href^="tel:"], a[href^="mailto:"]');
    if (a) track(a.getAttribute("href").indexOf("tel:") === 0 ? "call" : "mail");
  });
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  function haptic() { try { if (navigator.vibrate && !reduced) navigator.vibrate(8); } catch (e) { /* ignore */ } }

  /* ---------- Postel's law: take whatever people type, give back a tidy version ---------- */
  // Hungarian numbers in any common form (06 30…, +36 30…, 0036…, 30/123-4567) become "+36 30 123 4567";
  // anything else (a foreign number) stays as it was typed.
  function cleanPhone(v) {
    var t = v.trim(), d = t.replace(/\D/g, ""), n = null;
    if (!t) return t;
    if (/^00/.test(d)) d = d.slice(2);
    if (/^(36|06)/.test(d) && (d.length === 10 || d.length === 11)) n = d.slice(2);
    else if ((d.length === 8 || d.length === 9) && t.charAt(0) !== "+") n = d;
    if (!n) return t.replace(/\s+/g, " ");
    if (n.charAt(0) === "1" && n.length === 8) return "+36 1 " + n.slice(1, 4) + " " + n.slice(4); // Budapest
    return "+36 " + n.slice(0, 2) + " " + n.slice(2, 5) + " " + n.slice(5);                         // Miller: in chunks
  }
  var cleanText = function (v) { return v.replace(/\s+/g, " ").trim(); };
  var cleanMail = function (v) { return v.replace(/\s+/g, "").toLowerCase(); };

  window.ZS = { track: track, haptic: haptic, cleanPhone: cleanPhone, cleanText: cleanText, cleanMail: cleanMail };

  /* ---------- Short request: name + phone or e-mail + business ---------- */
  var qf = $("#quickForm");
  if (!qf) return;
  var box = qf.parentNode, qErr = $(".err", qf), qBtn = $("button", qf), qAt = Date.now(), qBusy = false;
  qf.noValidate = true;
  var qBad = function (f, msg) {
    var lb = f.closest("label"); lb.classList.remove("is-bad"); void lb.offsetWidth; lb.classList.add("is-bad");
    qErr.textContent = msg; f.focus(); haptic();
  };
  var isMail = function (v) { return v.indexOf("@") > -1; };
  var cleanContact = function (v) { return isMail(v) ? cleanMail(v) : cleanPhone(v); };
  var val = function (n) { return qf.elements[n] ? qf.elements[n].value : ""; };
  qf.addEventListener("input", function (e) { var lb = e.target.closest("label"); if (lb) lb.classList.remove("is-bad"); qErr.textContent = ""; });
  qf.elerhetoseg.addEventListener("blur", function () { this.value = cleanContact(this.value); });
  qf.addEventListener("submit", function (e) {
    e.preventDefault();
    if (qBusy) return;
    var nev = cleanText(qf.nev.value), hol = cleanContact(qf.elerhetoseg.value), biz = cleanText(qf.vallalkozas.value);
    if (nev.length < 2) return qBad(qf.nev, "Add meg a neved.");
    if (isMail(hol) ? !/^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(hol) : hol.replace(/\D/g, "").length < 8) return qBad(qf.elerhetoseg, "Adj meg egy telefonszámot vagy e-mail-címet, ahol elérünk.");
    if (biz.length < 2) return qBad(qf.vallalkozas, "Írd be a vállalkozás nevét vagy a Facebook-oldala linkjét.");
    if (!qf.adatkezeles.checked) return qBad(qf.adatkezeles, "Fogadd el az adatkezelési tájékoztatót.");
    qBusy = true; qBtn.disabled = true; qBtn.classList.add("is-loading");
    var done = function (msg) { qBusy = false; qBtn.disabled = false; qBtn.classList.remove("is-loading"); qErr.textContent = msg || ""; };
    fetch("/api/ajanlatkeres", { method: "POST", headers: { "Content-Type": "application/json", Accept: "application/json" }, body: JSON.stringify({ forras: "urlap", src: val("src"), tipus: val("tipus"), uzenet: val("uzenet"), nev: nev, elerhetoseg: hol, vallalkozas: biz, adatkezeles: "igen", weboldal: val("weboldal"), t: qAt }) })
      .then(function (r) { return r.json().catch(function () { return {}; }).then(function (j) { return { ok: r.ok && j.ok, msg: j.message }; }); })
      .then(function (res) {
        if (!res.ok) return done((res.msg || "Most nem sikerült elküldeni.") + " Írj nekünk: info@zalastudio.hu.");
        done(); track("quick_sent"); haptic();
        var ok = $(".quick__ok", box);
        ok.textContent = "Köszönjük, " + nev.split(" ").pop() + "! Megkaptuk, egy munkanapon belül jelentkezünk.";
        qf.hidden = true; ok.hidden = false; ok.focus({ preventScroll: true });
      })
      .catch(function () { done("Nem sikerült elküldeni. Ellenőrizd az internetkapcsolatot, vagy írj nekünk: info@zalastudio.hu."); });
  });
})();
