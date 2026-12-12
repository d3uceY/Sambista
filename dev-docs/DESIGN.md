# Sambista design

Mode: Operate. A tool, not a landing page.

## Direction

- **Product.** Samba control for one Linux file server, from its terminal or the LAN.
- **Character.** Exact, tactile, unhurried.
- **World.** Clerk's desk: cream paper, black ink, ruled ledgers, manila tabs, one rubber stamp, a felt hat on the peg.
- **Moments.** Service seal on Overview; share ledger with ruled rows; release slip in Settings.
- **Signature.** Ochre felt hat for the brand; vermillion stamp for the seal, primary action and active nav.

## Color

Warm neutral ramp. Stamp red carries the primary action, active nav, seal and destructive emphasis. Green and amber are toned to the paper. Logo ochre appears only in the mark.

| Role | Value |
|---|---|
| Page | #f4efe4 |
| Card | #faf7ef |
| Raised / row hover | #ede5d5 |
| Ink | #211e19 |
| Secondary | #5c5549 |
| Muted | #6b6254 |
| Hairline | rgba(33,30,25,.14) |
| Placeholder | #7d7466 |
| Accent | #a63b27 |
| Brand mark | #c57d15 |
| Positive | #3f6b4a |
| Warning | #7d5a18 |
| Negative | #9c3125 |

No gradients, glows, blobs, glass or colored shadows. Depth is a hairline; one soft shadow on floating layers.

## Type

System fonts, offline.

- Display: Iowan Old Style, Palatino, Georgia, serif. Page titles, panel figures, empty-state titles.
- Interface: system-ui / Segoe UI / Roboto. Body, labels, buttons, tables.
- Data: ui-monospace / Cascadia Code / Consolas. Paths, counts, timestamps, masks.
- Scale 32 / 22 / 18 / 15 / 14 / 13 / 12 / 11. Weights 400 and 500. No uppercase tracked labels. Tabular numbers.

## Layout

- Rail 248px: brand, five sections, sign out and version.
- Content max 1280px; 32px page padding; 24px panel gap.
- Page header: serif title, mono meta, actions right.
- Overview: server seal and facts, daemon states, share ledger, connections.
- Tables rule rows; no cards inside cards.
- Service state: daemon row with name, dot, state, boot.
- Backups: ruled rows with a quiet Restore action.
- Updates: a one-line notice on Overview and a ruled release slip in Settings; version labels are quiet links, not badges.
- Mobile: rail becomes a drawer; tables hide path and protocol columns; actions stay reachable.

## Components

- Panels: 12px radius, hairline, paper card, no shadow.
- Buttons: 36px, 8px radius. Primary stamp red with white text. Secondary paper and hairline. Quiet text only.
- Inputs: 36px, 8px radius, white paper, hairline, visible focus ring.
- Tags: 20px, 4px radius, mono 11px. Read only, Guest, Disabled.
- Dialogs: native dialog, 560px, paper card, soft backdrop.
- Icons: inline lucide paths, 16px, 1.5 stroke, muted or secondary. Empty states 18px.
- Brand: transparent felt hat, 52px in rail, 68px on login, beside the wordmark. Decorative; the name labels it.
- Empty states: one line, one action, no illustration.
- Updates: the release slip uses the existing panel, facts, link and button styles. Install is the only primary action in Settings; on Overview it stays secondary so New share remains the primary action.

## Copy

Short labels. No periods on labels or buttons; no exclamation marks, greetings or hype. Errors name the problem and next step. Counts as '3 shares / 2 users', not stat cards.

## States

Default, hover, focus, active, disabled, loading skeleton, empty, error. Every mutation reports success or the exact failure in a toast. Destructive actions confirm and name the item. Updates have checking, up to date, no release, check failed, available, installing and restarting states.

## Motion

One curve. 150-200ms for feedback, 300ms for a dialog. Fade and 6px rise on dialog open. No looping motion, page-load choreography or hover scale. Respect reduced motion.

## Performance

One HTML file, one CSS file, one JS file and three small PNGs (logo, favicon, touch icon). No framework, no web fonts, no browser-side external requests. SVG sprite and CSS for the rest. JSON API. Static assets cache for an hour.

## Accessibility

4.5:1 text contrast, visible focus, skip link, labels on every input, aria-current nav, native dialog focus, 44px touch rows, reduced motion.
