# LED Control

Control the two Lotus Lantern LED strips from any phone or computer, at home or (with a
password) from anywhere. One program runs on the Windows PC and uses the PC's Bluetooth to talk
to the strips, the same way the Lotus Lantern app does. Everything else opens it in a browser.

This folder is **not** an Umbrel app. Umbrel ignores it. The source is in `src/led-control/`.

## Set it up on the PC (once)

1. Download `LED-Control.exe` from this folder and put it somewhere it can stay, for example
   `Documents\LED Control\`.
2. Double-click it.
   - Windows may say "Windows protected your PC" (the program isn't signed). Click
     **More info → Run anyway**.
   - When Windows Firewall asks, allow it on **private networks**. Phones at home need this.
3. The browser opens **http://localhost:4820**. Before you search:
   - the strips are switched on at the wall,
   - **Lotus Lantern is closed on your phone** (a strip talks to only one device at a time; turn
     the phone's Bluetooth off for a moment if it still connects),
   - the PC is within about 10 m of both strips.
4. Press **Find strips**, then **Add** next to each `ELK-BLEDOM` (or similar). The strip you just
   added blinks red, green, blue so you know which one it is. Rename them under ⚙ Settings.
5. In ⚙ Settings, switch on **Start with Windows**.

A small black window stays open while it runs. Minimise it; closing it stops LED Control.

## Phones and other computers at home

⚙ Settings → *Open on your phone* lists the address, e.g. `http://192.168.1.23:4820`. Open it on
the phone (same Wi-Fi) and use **Add to Home Screen**: it then opens like an app.
Give the PC a fixed address in the router (DHCP reservation), so the bookmark keeps working.

## From anywhere

1. ⚙ Settings → *From anywhere*: set a password (only possible at home).
2. In the Cloudflare Tunnel on the Umbrel, add a public hostname (e.g. `fenyek.admcore.hu`) that
   points to `http://<PC address>:4821`. Port 4821 always asks for the password.

Or, without Cloudflare: install Tailscale on the PC and the phone and open
`http://<PC name>:4820` (Tailscale addresses count as home).

## Good to know

- The PC has to be on and awake: Windows Settings → System → Power → *Screen and sleep* →
  "When plugged in, put my device to sleep after" **Never**.
- While LED Control holds a strip, the Lotus Lantern app can't connect to it. Close
  LED Control first if you want to use the phone app.
- The strips don't report their state, so the page shows what was last set from here.
- If a strip doesn't react, tap **Not reacting? Find the right protocol** under it. It tries each
  protocol and asks whether the strip blinked. If none works, ⚙ Settings → **Details** → Copy, and
  send that text: it shows what the strip offers over Bluetooth and what happened.
- Settings are in `%AppData%\LED Control` (`strips.json`, `auth.json`).
- Try it without strips: run `LED-Control.exe --demo`.

## How it works

Lotus Lantern strips have a cheap Bluetooth Low Energy controller (usually named `ELK-BLEDOM`).
The phone app writes 9-byte commands to one characteristic (`fff3`), for example
`7e 00 05 03 RR GG BB 00 ef` for a colour. There is no pairing or encryption. The command tables
for each controller family come from the open-source
[elkbledom](https://github.com/dave-code-ruiz/elkbledom) Home Assistant integration.

## For changes

Source: `src/led-control/` (Go). `sh src/led-control/build.sh` tests it and writes
`LED-Control.exe` here. Raise `const version` in `main.go` and add a line below.

## Változások

- 1.1.0 – „Nem reagál?” varázsló: sorban kipróbálja a protokollokat, és megkérdezi, villogott-e a szalag; Részletek oldal (mit kínál a szalag Bluetooth-on, mi történt), másolható; csatlakozás után bekapcsolja a szalag értesítéseit, mint a Lotus Lantern app.
- 1.0.0 – első kiadás: a két Lotus Lantern LED-szalag vezérlése böngészőből, a PC Bluetooth-án át (szín, fényerő, effektek, „Mind” gomb, jelszavas távoli elérés, indítás Windows-zal).
