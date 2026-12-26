# Roadmap

Sharkoxy is a free, open-source (GPL-3.0) proxy client built on sing-box, with an 8-bit shark look.
Windows is the priority. Android comes later, once the desktop release is solid.

## Now: Windows 2.0
- [x] New window (Wails v2 + Svelte), themes, first-run setup, animation on/off
- [x] Fast connect, calm server switching, slow-server safety net
- [x] Signed self-update, per-user installer, diagnostics export with redaction
- [ ] Wider testing on real machines (display scaling, long sessions, different networks)
- [ ] Code signing, to remove the SmartScreen "unknown publisher" warning

## Next
- Better server choice from real usage data
- More translations
- Crash and log viewer in the app

## Later
- Android app
- Rule-set updates, per-day traffic stats, QR-code import

## Risks
- sing-box is GPL-3.0, so this project stays GPL-3.0 and releases link to its source.
- Unsigned Windows installers trigger SmartScreen until a signing certificate is in place.
- Store policies may refuse proxy apps, so GitHub Releases is the main channel.
