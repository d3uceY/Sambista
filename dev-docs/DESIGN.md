# Sambista design

Mode: Operate. The interface is a tool, not a landing page.

## Direction

- **Product.** A Samba control panel for one Linux file server, reached from its terminal or the LAN.
- **Character.** Exact, tactile, unhurried.
- **World.** A clerk's desk: cream paper, black ink, ruled ledgers, manila tabs, one rubber stamp.
- **Moments.** The service seal on Overview, and the share ledger with ruled rows.
- **Signature.** A vermillion stamp: in the brand mark, the service seal, and the active nav icon.

## Color

One warm neutral ramp. Accent is stamp red, used for the primary action, the active nav icon, the seal, and destructive emphasis. Semantic green and amber are toned to the paper.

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
| Positive | #3f6b4a |
| Warning | #7d5a18 |
| Negative | #9c3125 |

No gradients, glows, blobs, glass, or colored shadows. Depth is a hairline and one soft shadow on floating layers only.

## Type

System fonts for offline speed.

- Display: Iowan Old Style, Palatino, Georgia, serif. Page titles, panel figures, empty-state titles.
- Interface: system-ui / Segoe UI / Roboto. Body, labels, buttons, tables.
- Data: ui-monospace / Cascadia Code / Consolas. Paths, counts, timestamps, masks.
- Scale: 32 / 22 / 18 / 15 / 14 / 13 / 12 / 11. Weights 400, 500. No uppercase tracked labels.
- Numbers use tabular figures.

## Layout

- Rail 248px: brand, five sections, host and sign out.
- Content max 1280px, page padding 32px, panels gap 24px.
- Page header: serif title, mono meta, actions right.
- Overview: server seal and facts, both daemon states, then share ledger and connections.
- Tables rule the rows; no cards inside cards.
- Service state is a compact daemon row: name, dot, state, boot.
- Backups are ruled rows with a quiet Restore action.
- Mobile: rail becomes a drawer; tables hide path and protocol columns; actions stay reachable.

## Components

- Panels: 12px radius, hairline, paper card. No shadow.
- Buttons: 36px, 8px radius. Primary is stamp red with white text. Secondary is paper with a hairline. Quiet is text only.
- Inputs: 36px, 8px radius, white paper, hairline, visible focus ring.
- Tags: 20px, 4px radius, mono 11px. Read only, Guest, Disabled.
- Dialogs: native dialog element, 560px, paper card, soft backdrop.
- Icons: inline lucide paths, 16px, 1.5 stroke, muted or secondary. Empty states use 18px.
- Empty states: one line, one action, no illustration.

## Copy

Short labels. No periods on labels or buttons. No exclamation marks, no greeting, no hype. Errors name the problem and the next step. Counts as '3 shares / 2 users', not stat cards.

## States

Default, hover, focus, active, disabled, loading skeleton, empty, error. Every mutation reports success or the exact failure in a toast. Destructive actions require a confirm dialog that names the item.

## Motion

One curve, 150-200ms for feedback, 300ms for a dialog. Fade and 6px rise on dialog open. No looping motion, no page-load choreography, no hover scale. Respect reduced motion.

## Performance

One HTML file, one CSS file, one JS file. No framework, no web fonts, no images. SVG sprite and CSS only. API responses are JSON. Static assets cache for an hour.

## Accessibility

4.5:1 text contrast, visible focus, skip link, labels on every input, aria-current nav, native dialog focus handling, 44px rows on touch, reduced-motion support.
