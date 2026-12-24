# Adam's Apps – Umbrel community app store

This repository is an [Umbrel](https://umbrel.com) community app store (store id `adam`). Umbrel
installs the `adam-*` folders. The program code lives in `src/`. Each Go program is built into
the matching app folder's `bin/`.

```
adam-admcore/              Zala Studio website (zalastudio.hu)              ← built from src/zalastudio-weboldal
adam-core-iranyitopult/    Zala Studio Irányítópult (leads, payments, tax)  ← built from src/zalastudio-iranyitopult
adam-csaszko/              Csaszko Barbershop website                       ← built from src/csaszko-weboldal
adam-csaszko-foglalasok/   Csaszko Foglalások (bookings back office + API)  ← built from src/csaszko-foglalasok
adam-alma713/              Apartman Alma 713 website (Zalakaros, demo)      ← built from src/alma713-weboldal
adam-bemutatok/            Zala Studio Bemutatók (demo sites for prospects)  ← built from src/zalastudio-bemutatok
adam-tukor/                Tükör (standby server, failover)                 ← built from src/tukor
adam-szikra/               Szikra (érettségi study app, profiles)           ← built from src/szikra
adam-hub/                  Hub (home screen for everything: PC, games, batteries, lights) ← built from src/hub
adam-router/               Router (opens the home router's admin page; nginx, no own code)
adam-tv-remote/            TV Remote (single Node.js file: adam-tv-remote/server.js)
adam-vitals/               Vitals (image built from the adm32/umbrel_apps repository)
adam-voice/                Voice (speech for Home Assistant; ready-made Whisper and Piper images, no own code)
src/                       source code of the Go programs, one folder per program
check.sh                   builds and tests every program without touching bin/
```

The app folder names (`adam-admcore`, `adam-core-iranyitopult`) date from when the business was
called "core". Umbrel uses the folder name as the app id, so they can't be renamed without
reinstalling the apps.

## What's in an app folder

| File | Purpose |
|---|---|
| `umbrel-app.yml` | Name, version, port and release notes. Umbrel offers an update when `version` changes. |
| `docker-compose.yml` | How Umbrel runs the app: ports, data folder, `APP_VERSION`. |
| `Dockerfile` | `FROM scratch` plus the prebuilt program from `bin/`. It builds on the Umbrel with no internet. |
| `hooks/pre-start` | Copies the fresh `bin/` and `Dockerfile` from the store before every start, so an update really runs the new program. |
| `bin/` | The compiled programs (amd64 and arm64). **Never edit by hand.** Run `src/<app>/build.sh` instead. |
| `data/` | Only placeholders are in git. The real data (orders, passwords, Stripe keys) stays on the Umbrel. |

## Making a change (every Go app)

1. `git pull --rebase` first. Other sessions push to this repo too.
2. Edit the source in `src/<app>/`.
3. Run `sh src/<app>/build.sh`. It vets, tests and writes `adam-<app>/bin/`. Use a current Go (`go version`: 1.27.4 or newer; the last two main versions get security fixes). `./check.sh` lists programs built with an old one.
4. Raise `version` in `adam-<app>/umbrel-app.yml`. Raise `APP_VERSION` in its `docker-compose.yml` too, if it has one (Zala Studio, Tükör). Also raise `const version` in `main.go` for the Irányítópult. Add a short Hungarian release note at the top of `releaseNotes`.
5. Run `./check.sh`, then commit and push. On **both** Umbrels (main and standby), press Update.

## Where to look

### Zala Studio website – `src/zalastudio-weboldal` → `adam-admcore` (port 4760, zalastudio.hu)

| File | What it does |
|---|---|
| `main.go` | Settings from the environment, the two servers (public :8080, internal :9095), routing (`public()`, `internal()`), redirects from old addresses |
| `files.go` | Serving `www/`, which is compiled in: gzip, cache headers, 404 |
| `helpers.go` | JSON files in DATA_DIR, client IP, text cleaning, security headers, rate limiter |
| `leads.go` | Planner and short form requests (`POST /api/ajanlatkeres`; the short form has one field `elerhetoseg` for phone or e-mail, and a link in `vallalkozas` is saved as the link), the outbox, handing over to the Irányítópult, ntfy fallback |
| `guard.go` | Flood protection like Vadvirág's: per-guest limits (phone, e-mail, browser, IP hash), duplicate requests saved once, hourly total cap, blocked senders (list comes from the Irányítópult in `POST /config`), flood alert. Forwarded IPs only trusted from inside the Umbrel. The `/elallas` form is never blocked. |
| `stats.go` | Page statistics (`POST /api/e`) and the settings the Irányítópult pushes (`POST /config`) |
| `cookies.go` | Cookie consent (`POST /api/consent`) and the per-visitor record that is kept only with consent |
| `pay.go` | Payment pages `/fizetes/{kod}` and `/elofizetes`, consumer withdrawal `/elallas`, and the Stripe webhook relay (the Irányítópult holds the keys) |
| `www/index.html` | The whole home page: hero, work, perks, process, **packages and prices** (`#arak`), the short request form (`#rovid`, also works without JavaScript), FAQ (`#kerdesek`) and the planner dialog (`#planner`) |
| `www/assets/js/preview.js` | **Package data** (`PLANS`: prices, setup fees: `setup` full, `now` launch price, `nowY` launch price when paying a year ahead; the same three are `setupPrices` in the Irányítópult's `pay.go`), planner choices (`FEATURES`, `TYPES`, `STYLES`) and the phone preview. If you change a price, change it here **and** in `index.html`. |
| `www/assets/js/site.js` | Page behaviour: menu, monthly/yearly price switch, launch-discount counter, the planner steps and sending the request. `/?tipus=szallas#tervezo` opens the planner with the type chosen |
| `www/assets/js/rovid.js` | Shared by the home page and `szallas.html`, loads before `site.js`: statistics ping (`ZS.track`), tidying of typed phone numbers and names, sending the short request form (`#quickForm`) |
| `www/szallas.html`, `www/assets/js/szallas.js`, `www/assets/css/szallas.css` | `/szallas`, the page for accommodation owners: commission calculator, how a booking request arrives, prices, short form. Numbers can come from the link: `/szallas?ej=60&ar=34000&j=15&k=3` (nights, average price, commission %, direct out of 10). `pages_test.go` checks that its prices match `PLANS` |
| `www/assets/js/fx.js` | Home page motion: one scroll loop (pinned hero with the river canvas, sideways work gallery, word-by-word manifesto, scroll-drawn process line, CTA iris, footer word), the "Kinek készítünk" index (row on the middle line comes forward), header colour over dark sections, tilt, magnetic buttons, intro curtain, confetti. Also `window.__zsMoveThumb` for site.js. |
| `www/assets/js/consent.js` | Cookie banner |
| `www/assets/js/boot.js` | Before first paint: `js` (script on), `mo` (motion allowed, sections may pin) and `intro-pre` (first visit of the session) |
| `www/assets/js/pay.js` | Payment page button behaviour |
| `www/assets/css/site.css` | Shared styles for every page: tokens, buttons, header, phone frame + preview (between `@preview-start/end`, copied to the Irányítópult), footer, dock, cookie banner, legal and payment pages, planner |
| `www/assets/css/home.css` | Home page only: paper (light) sections with graphite `.dk` sections, brand orange used sparingly; hero river, "Kinek készítünk" index (rows open the planner with `data-type`), work gallery, bento with the Vadvirág demo (uses `fonts/lora-latin.woff2` and `img/vadvirag-logo.webp`), process line, pricing cards, CTA, FAQ, footer word, intro. Driven by CSS variables that fx.js sets. |
| `www/aszf.html`, `www/adatvedelem.html` | Terms (ÁSZF) and privacy notice/impresszum. Legal text: change only when Ádám asks. |
| `www/koszonom.html`, `www/404.html` | Thank-you page after the short form without JavaScript, and the not-found page |
| `brand/` | Logo files that are **not** served (kept for later use) |

### Zala Studio Irányítópult – `src/zalastudio-iranyitopult` → `adam-core-iranyitopult` (port 4761)

| File | What it does |
|---|---|
| `main.go` | Version, settings, the main HTTP handler, `main()` |
| `api.go` | The dashboard API `/api/...`: leads, statuses, notes, statistics, settings, export |
| `ingest.go` | Internal `POST /ingest` (port 9097). The website hands new requests over here, and reports floods on `POST /alert`. |
| `blocks.go` | „Kéretlen – letiltás”: removes the request and the sender's other new ones, blocks phone / e-mail / IP hash / cookie hash for 30 days (`tiltott.json`), list and unblock in Beállítások, flood alert to ntfy |
| `storage.go` | `leads.json`, `settings.json`, `jelszo.json` |
| `followup.go` | The next step of every open request: a new status sets the day (`steps`), the "Teendők" list, the daily ntfy reminder (count only, no names; `emlekezteto.json`), and adding many names at once ("Megkeresném", `POST /api/leads/tobb`) |
| `labels.go` | Planner codes and their Hungarian labels. They must match `preview.js` on the website. |
| `auth.go` | The password, and who is asking (address, internet or home) |
| `gate.go` | Login: password, then a phone code on unknown devices from the internet; signed cookies, limit on wrong tries (known devices and home have their own, so strangers can't lock Ádám out), login alerts, `/api/2fa/...` |
| `totp.go`, `qr.go` | Phone codes and backup codes (TOTP), and the QR code for the setup. Same model as Vadvirág's `src/kozos`. |
| `monitor.go` | Health check of the website, and pushing settings (incl. the block list) to it every 5 minutes and on change |
| `ntfy.go` | Push notifications (no personal data in them) |
| `pay.go` | Stripe: payment links, subscriptions, webhooks, "Kiszámlázandó" list |
| `tax.go` | The "Adó" tab: revenue log, deadlines, estimates |
| `httputil.go`, `static.go`, `certs.go` | HTTP helpers, serving `web/`, built-in root certificates |
| `web/app.js`, `web/index.html` | The dashboard UI |
| `web/preview.js` | **Generated** by `build.sh` from the website's `preview.js`. Don't edit it here. |
| `web/preview.css` | A copy of the preview part of the website's `site.css` |

### Csaszko Barbershop – `src/csaszko-weboldal` → `adam-csaszko` (port 4770)

`main.go` serves the one-page site from `www/` (`index.html`, `app.js`, `styles.css`) and passes `/api/` through to Csaszko Foglalások (`BOOKING_API`).

### Apartman Alma 713 – `src/alma713-weboldal` → `adam-alma713` (port 4800)

Holiday apartment in Zalakaros (Rendelés & Foglalás package, HU/DE/EN). Demo for now: the booking
request goes nowhere and the page has `noindex`. The booking app comes later; then `main.go` passes
`/api/` through to it like the Csaszko website does. The owner sees it at
`bemutato.zalastudio.hu/apartman-alma-713/`: the build of Bemutatók copies `www/` from here, so edit
only here and rebuild both. Facts are from the owner's Webnode page, Facebook and Booking.com listing
(22 December 2026). To ask him: garage price (Booking says free parking), SZÉP card, tourist tax, cancellation.
When it goes live, remove the demo bar, `bk.cal`, `bk.demo`, the `.mail` preview, `DEMO_BUSY` and `noindex`.

| File | What it does |
|---|---|
| `main.go` | Serves `www/` compiled into the program: gzip, ETag, `?v=<hash>` cache busting for every .css/.js |
| `www/index.html` | The one-page site. Hungarian text lives here (formal register, magázás); every translated element has `data-i="key"` |
| `www/assets/js/lang.js` | German (Sie) and English texts for the `data-i` keys, plus the texts the program writes (`js`) |
| `www/assets/js/app.js` | Language switch, header and slow photo parallax (`img[data-par]`), reveals, gallery lightbox, booking calendar, price calculator (`RATE`, `GARAGE`, `DEMO_BUSY`), form, and after a test booking the e-mail the owner would get (`paintMail`, always Hungarian) |
| `www/assets/css/site.css` | All styles: tokens at the top (ivory, forest, brass), then sections in page order, tablet and phone at the end. Quiet luxury look: no pills, eyebrows, italics, gradients or boxed cards |
| `www/assets/img/foto/` | The owner's photos, each as `-800.webp` and `-1600.webp` (`01-nappali` … `08-erkely`). Not used on purpose: the lift photo (shows the Wi-Fi password) and the garage photo (licence plates) |
| `www/assets/fonts/` | Cardo 400 (headings) and Inter 300/400/500 (text), WOFF, subset to Hungarian + German characters |

### Zala Studio Bemutatók – `src/zalastudio-bemutatok` → `adam-bemutatok` (port 4810, 14810 on Tükör)

Demo sites for people who asked for one, all in one app on one public address, so a new demo needs only
an update: no new app and no new Cloudflare hostname. `www/<name>/` is served at `/<name>/`. The bare
address leads to zalastudio.hu and nothing lists the demos. `go test` checks that every demo is
`noindex`, says it is a demo, loads nothing from outside and names only files that exist.

| File | What it does |
|---|---|
| `main.go` | Serves `www/`: gzip, ETag, `?v=<hash>` on every .css/.js, noindex header, 404 page |
| `www/aqua-head-spa-keszthely/` | Head spa salon in Keszthely (tegezés, HU/DE/EN). `index.html` holds the Hungarian text (`data-i` keys), `assets/js/nyelv.js` German and English, `assets/js/app.js` the prices (`T`), the voucher and the hair canvas in the hero. Facts and prices are from the salon's own pages (aquaheadspa.hu/keszthely, Notino) on 22 December 2026. The hero is pinned while you scroll: the hair is two halves (`HA`, `HB`), each its own canvas, that slide apart over the salon's picture. The canvases are painted only at the very top of the page; while scrolling only `transform` and `opacity` change, so keep it that way (repainting or `clip-path` per frame lagged on real devices). With reduced motion it is a plain picture. The pictures in `assets/img/` (`-l` large, `-s` small) are from the salon's Notino gallery and carry Notino's mark on purpose: before the site goes live, swap them for the owner's originals or get permission. |
| `www/apartman-alma-713/` | Copy of `src/alma713-weboldal/www`, made by `build.sh`. Never edit it here |

When somebody orders, move the folder to its own app (like `csaszko-weboldal`), and remove the demo bar and the `noindex`.

### Csaszko Foglalások – `src/csaszko-foglalasok` → `adam-csaszko-foglalasok` (ports 4771, 4773)

| File | What it does |
|---|---|
| `main.go` | The three listeners (public API :3001, admin :8080, remote admin :8082→4773), housekeeping, `main()` |
| `public.go` | Public booking API for the website, and the ntfy notification to the barber |
| `admin.go` | Admin API: bookings, blocks, services, settings |
| `remote.go` | Own-password login on the remote address |
| `availability.go` | Opening hours, blocks and bookings turned into free times |
| `types.go`, `storage.go` | Data types and defaults; `db.json` and `settings.json` |
| `tries.go` | Limit on wrong passwords, and who is really asking. The same file is in `src/szikra`: change both |
| `timeutil.go`, `validation.go`, `ratelimit.go`, `httputil.go` | Helpers |
| `mail.go`, `templates.go` | E-mail sending and texts |
| `stats.go` | Anonymous visitor statistics |
| `instagram.go` | Latest Instagram posts for the website |
| `web/` | The admin app (`admin.js`, `admin.css`, `stats.js`, `login.*`) |

### Tükör – `src/tukor` → `adam-tukor` (port 4790, host network)

| File | What it does |
|---|---|
| `main.go` | Configuration, state, the `Node`, `main()` |
| `apps.go` | Installed apps, their ports and data files, starting and stopping them through Docker |
| `proxy.go` | Per-port proxy (+10000), routing decisions, machine-to-machine API |
| `sync.go` | Health checks, failover, failback with merge, the 15-second sync |
| `backup.go` | Daily backup of every synced app's data on both machines (`data/backups/daily-<date>`, 14 days, unchanged files are hard links) |
| `ui.go`, `tries.go`, `www/index.html` | Admin page and its API; 8 wrong passwords per address in 15 minutes |

### Szikra – `src/szikra` → `adam-szikra` (port 4780 behind Umbrel login, 4781 public with own password)

Study app for the érettségi: 5-minute rounds, spaced repetition, memoriter drills, XP/streak/badges,
profiles (Ádám 🐻 dark "szikra" theme, Hanna 🐰 "pink" theme), each with its own progress and test date.

| File | What it does |
|---|---|
| `content/<subject>/*.json` | **The study material.** `subject.json` + one file per topic (notes, poems, cards). Format: `content/README.md`. New material = new topic file, then build. `go test` checks every card. A unit, or all units of one `group` (the oral exam tételek, `szobeli-*.json`), is a study set: after picking a profile you choose one, and home, the daily round and the review show only that set. |
| `content.go` | Loading the material; generates the „Melyik versből való?” cards and the memoriter drills from poem texts |
| `srs.go` | Spaced repetition: Leitner boxes, intervals capped before the test date, how "known" a card is |
| `session.go` | Putting a round together (smart / topic / unit / poem / memo / review). `unit=a,b,c` mixes several units, taking new cards from each in turn |
| `game.go` | XP, combo, levels, streak, badges |
| `profiles.go`, `store.go` | `DATA_DIR/profiles.json`, `DATA_DIR/profiles/<id>/progress.json` (+ daily backups) |
| `api.go` | JSON API; every call names its profile (`X-Profile` header or `?p=`). Each profile only gets the subjects whose `subject.json` lists it in `for`. |
| `auth.go`, `scrypt.go` | Password of the public port (REMOTE_PORT 8082 → 4781); set only from the Umbrel address |
| `web/app.js`, `web/app.css` | The whole page: views, card types, canvas effects, sounds, themes, avatars |

Every Cloudflare public hostname points to `http://host.docker.internal:1<port>` (Tükör), not to
the app directly. Both Umbrels must run the same versions of every app.

## Rules for every site

- Never put Stripe keys, webhook secrets, tunnel tokens or passwords in git or in chat. They live only in each app's `data/` on the Umbrel.
- Ádám's phone number never appears on any site. His name appears only on the legal pages.
- No site mentions who hosts the standby server, or that the sites run on home servers.
- Motion and UI follow the "20 principles of UX & animation": snappy (<300 ms), eased, big tap targets (≥44 px), few choices.
- Keep sites fast. Don't add libraries or external scripts or fonts. Everything is served from the app itself.

### Hub – `src/hub` → `adam-hub` (port 4840, PC program 4841)

| File | What it does |
|---|---|
| `main.go` | The two servers, the page's API. Everything that changes something needs the `X-Hub` header, so other websites can't call it |
| `remote.go`, `websocket.go`, `stream.go`, `web/remote.*` | The trackpad and keyboard for the PC: a page gets a ticket for one connection (`POST /api/remote`), and what is touched goes to the PC on the PC's own encrypted connection (`POST /remote` on 4841). The PC decides whether it is allowed. `stream.go` is the same file in `adm32/hub` |
| `pc.go` | What the Hub program on the PC (`adm32/hub`) sends and gets back, encrypted with the key from pairing; commands expire after 15 seconds; playing time. `Readings` is what the PC's desktop may see, only while it asks, and `Switch` what was pressed there |
| `home.go` | Home Assistant: batteries, lights and plugs, turning on the PC |
| `machine.go`, `sites.go` | This Umbrel's numbers, and whether the websites answer |
| `store.go` | `hub.json`, icons and the wallpaper in the data folder |
| `web/glass.js` | Liquid glass: a WebGL lens behind every `.glass` element (Safari can't bend a background in CSS) |
| `web/app.js`, `web/style.css` | The home screen, widgets (`widgets`) and sheets (`sheets`) |
