# Sambista design

Mode: Operate. A Samba control panel for one Linux file server, used by its admin at a desk or on a phone on the LAN.

## Authority

- Visual reference: [dev-docs/references/target.png](references/target.png), the 1024×768 "Biztrack" comp. It supplies the card language, type hierarchy, density, pill shapes, chart geometry and table rhythm.
- Product truth: [PRODUCT.md](PRODUCT.md). The comp never supplies content. Never ship Biztrack, revenue, orders, growth percentages, customer names, plan names or portrait photography.
- Client direction (current, overrides the comp and the audits where they conflict):
  - The app is full-screen, not a presentation mockup. There is no stage, outer frame, inset canvas, rounded shell or frame shadow around the app. The rail sits flush to the left edge and full height; the white header spans the main column at the top; the canvas fills the rest.
  - The original orange felt hat is the logo again. It sits at the top of the rail, left of a two-line wordmark, the way it did before the redesign. The original logo, favicon and touch icon files are restored.
  - The product accent is drawn from that logo: a restrained ochre. Page, rail, canvas, card and header backgrounds keep the same neutral stack. Only interactive and data highlights change hue.
  - The current refinement pass applies unslop to spacing and type only: a 4px spacing rhythm (2px micro-nudges inside small controls), the 12/13/14/16/18/20/24/28px type scale, and weights 400/500/600 with 600 reserved for title-level hierarchy and key figures. Colour, icon set, copy, logo, artwork and section order are unchanged by this pass.
  - These decisions supersede the floating-frame, detached-command-bar, violet-accent and tinted-logo parts of the two earlier audits in dev-docs/reviews. Their geometry, data-truth and accessibility findings still stand.
- Real behaviour: existing routes, API, dialogs and safety rules. This redesign replaces the old clerk's-desk world; it does not replace product function.

## Direction

- World: a full-screen, soft-lit product workspace. A charcoal rail holds the orange hat and two-line wordmark; a flush white header holds search and profile; a cool grey canvas holds white rounded cards with warm ochre and sand data accents. Mint, rose and warning amber remain state colours.
- Character: calm, quick, contemporary. The orange hat is the only literal brand ornament; the rest of the task area stays clean.
- Signature: the charcoal rail with the original hat, the ochre icon/chip pair, and one solid-ochre bar among soft-sand bars.
- No ornament in the task area: no illustrations, gradients on cards or controls, glass, noise or decorative rules. Matched distro marks are functional identity and appear only beside an OS name.

## Layout

- Shell: 100vw × 100dvh; two columns, rail width clamp(204px, 16vw, 240px), then the main column. No gaps, padding, radius or shadow.
- Rail: #292929, full height, padding 24px 12px 16px, overflow-y auto. Brand row: 40px cream disc holding the original logo, 12px gap, two-line copy (Sambista 16px/600, Samba control 12px/500 rail-muted). Route links are 36px tall with 17px icons, 14px/500 labels and a 12px gap; the current route is a 12px-radius #4d4d4d row. Five primary routes (Overview, Shares, Users, Activity, Monitor), then the quiet sign-out/version row, then Settings pinned at the bottom. The sign-out/version row never wraps.
- Header: white, full main-column width, 64px tall, border-bottom 1px #ececec, padding 0 24px. It contains search on the left (flex, max-width 860px), then the bell and profile aligned right. It is not a floating bar.
- Canvas: #f3f3f3. View padding is 24px top, 32px bottom and at least 28px sides; the side padding grows once the content would exceed 1200px, centring the content column without constraining the rail or header. Vertical scrolling happens inside the view. The page scrolls under the fixed header; the rail never scrolls with the page.
- Built geometry at 1024×768: rail 204×768; main 820 wide; header 64px; search 553×44; title top 88; summary cards 182×105 at y=138; Host load section head at y=275 with its 94px panel at y=311; Storage section head at y=437 with its 96px panel at y=473; insight cards at y=601; Recent Activity at y=835. No horizontal overflow; the view scrolls vertically. At 1475×878 the rail is 236px and the content column is 1183px. At 1673×839 the rail is 240px, the header 1433px, and the 1200px content column sits centred with 116.5px side padding.
- Overview order: title disclosure → optional notices → four summary cards → Host load strip → Storage summary strip → two insight cards → Recent Activity. Summary cards and the two insight columns stretch to fill the centred 1200px content column, with the title, grids and table aligned to the same edges.
- Breakpoints:
  - ≤1000px: shell becomes a single column; rail becomes a fixed 264px drawer with a scrim; header keeps menu → search → bell → avatar; main is inert while the drawer is open; view padding 16px 16px 24px. Controls are at least 44px.
  - ≤820px: summary cards two columns; insight panels and Settings one column; profile collapses to the avatar; every table column stays present by scrolling inside its card (560px minimum for Recent Activity, 640px for management tables). No fact-bearing column is hidden.
  - ≤640px: header 60px, page padding 16px 12px 24px, page title 24px, login card one column with a compact dark header, form actions fill the row.
  - ≤460px: Settings actions and update facts become one column.
- Spacing: padding, gaps, margins and fixed control heights sit on a 4px grid; 2px nudges are limited to icon alignment and micro-adjustments inside controls. Sibling cards, panels, rows and chips share one padding and one gap. Navigation is the densest part of the app at 36px desktop rows with 4px between them.
- The app does not scale type with viewport width. Desktop type, control heights, radii and row heights are fixed; only columns, cards, tables and chart bars grow. The content column caps at 1200px and centres inside the view. The chart is a DOM/CSS grid that fills its card, so labels and ticks keep fixed type sizes while the bar tracks stretch with it.

## Colour

Neutral backgrounds stay fixed. Ochre is used sparingly for action, selection and data emphasis; state colours are unchanged.

| Token | Value | Use |
|---|---|---|
| canvas | #f3f3f3 | App background, scrolling page |
| card | #ffffff | Header, cards, panels |
| control | #f0f0f0 | Search pill, secondary buttons, quiet chips |
| control-hover | #e8e8e8 | Neutral hover |
| ink | #1b1b1b | Primary text, light-surface icons |
| ink-2 | #4f4f4f | Secondary text, dark-on-light controls |
| muted | #6f6f6f | Meta text on white or canvas |
| placeholder | #5f5f5f | Input placeholders on white |
| hairline | #ededed | Dashed table rules |
| hairline-strong | #e2e2e2 | Input borders |
| header-rule | #ececec | Header bottom edge |
| rail | #292929 | Navigation rail |
| rail-active | #4d4d4d | Current route |
| rail-text | #f3f3f3 | Rail labels and icons |
| rail-muted | #a3a3a3 | Sign-out, version, brand subline |
| accent | #aa640c | Primary buttons, solid bar, data icons, focus on light |
| accent-hover | #965709 | Primary hover |
| accent-soft | #ebd2ac | Soft bars, soft tags |
| accent-wash | #f7eddd | Selected results, soft highlights |
| accent-chip | #f1debf | Rank chip fill |
| accent-ink | #864a06 | Accent text on white and cream |
| brand-cream | #f7efe2 | Logo disc in rail, login and profile |
| brand-logo | #c57c14 | Original hat artwork only; never a text or button-fill colour |
| positive | #157a55 | Positive text on positive wash |
| positive-wash | #e7f6ef | Positive chip fill |
| negative | #d63842 | Error icons and dots |
| negative-ink | #b32630 | Negative text, danger buttons, failure toasts |
| negative-wash | #fdecee | Negative chip fill |
| warning | #96610a | Warning text |
| warning-wash | #fff4e1 | Warning chip fill |

- Body, meta and control text clear 4.5:1 on their actual surface. #6f6f6f is only for white or #f3f3f3; use ink-2 or ink on #f0f0f0 and #e8e8e8. Search text, icon and placeholder are ink.
- White text is legal on #292929, #4d4d4d and #aa640c (4.63:1). Text on #ebd2ac, #f7eddd or #f1debf is ink or ink-2, never white or accent. The logo ochre #c57c14 is artwork, not a text or fill colour: white on it fails 4.5:1.
- Negative text, danger buttons, failure toasts and bad tags use negative-ink.
- Focus is one opaque 2px ring: accent on light surfaces, white on the rail including the active row. Search uses a solid 2px accent ring around its container. No translucent focus token.
- The stage and its lavender bloom appear only behind the login card. The app itself sits on the neutral canvas.

## Type

One family: Inter. The Latin variable subset is embedded at internal/web/web/inter-latin.woff2; the SIL OFL licence is embedded at internal/web/web/Inter-OFL.txt and kept at dev-docs/licenses/Inter-OFL.txt. No network font.

| Role | Size / line height | Weight |
|---|---|---|
| Rail wordmark | 16 / 1.1 | 600 |
| Brand subline | 12 / 1.15 | 500 |
| Rail navigation | 14 | 500 |
| Page title | 24 / 1.25 | 600 |
| Section title | 16 / 1.3 | 600 |
| Summary card label | 13 / 1.1 | 500 |
| Summary card value | 24 / 1.2 | 600 |
| Summary chip / note | 12 / 1 and 12 / 1.45 | 500 and 400 |
| Host load label / value / note | 12, 20, 12 | 500, 600, 400 |
| Body and table | 13–14 / 1.45 | 400–500 |
| Table header | 12 / 1.2 | 500 |
| Top-shares name / subline / value | 14, 12, 18 | 500, 400, 600 |
| Rank chip / access chip | 14 and 12 | 500 |
| Search input and profile name | 14 | 400 and 500 |
| Search results / menu items | 13 (12px sublines) | 500 (sublines 400) |
| Profile role | 12 / 1.2 | 400 |
| Buttons | 14 / 1 | 500 |
| Dialog title / subtitle | 20 / 1.2 and 13 | 600 and 400 |
| Login wordmark / pitch / heading | 18, 24, 28 | 600 |

Type sizes, in pixels: 12, 13, 14, 16, 18, 20, 24, 28. Weights: 400, 500, 600. 600 is reserved for the wordmark, page and section titles, dialog title, login display, summary values, host-load values and top-share values. Body copy is 13px; tables, inputs, navigation and buttons are 14px; meta, labels, chips and ticks are 12px. The information hierarchy comes from size and colour first, weight second.

Tabular numerals for all counts, values and timestamps. No serif, tracked uppercase or display face. Only literal command snippets such as "sambista passwd" use the mono stack; paths, versions, masks, hostnames and hints use Inter with tabular numerals. The chart uses 12px labels and values and 12px ticks. These stay fixed at every width because the chart is DOM/CSS; only the bar tracks stretch.

## Components

- Logo and rail. The original orange hat sits in a 40px brand-cream disc at the top of the rail, left of the two-line wordmark. Login uses a 44px cream disc; the profile avatar uses a 40px cream disc. The favicon and touch icon are the original files. The logo is never tinted with the accent or placed directly on charcoal without its cream disc.
- Distro mark. The OS name in Settings carries an 18px Simple Icons mark; the Monitor header carries a 22px mark. Marks keep their brand colour on white and are never tinted to the ochre accent. Matching uses the release display fields and ID and falls back to the Linux Tux mark when unknown.
- Rail navigation. 36px rows (44px at touch breakpoints), 17px outline icons, 14px labels; current route #4d4d4d with white content and active icon; hover adds a subtle white veil; focus ring is white. Settings is the last row.
- Header search. 44px tall, radius 22, #f0f0f0, 17px icon, ink 14px/400 text; result names are 13px/500 with 12px/400 hints. Opens a grouped combobox over pages, actions and configured shares. Empty query keeps it closed; typing shows Pages, Actions and Shares groups; no result says "No matches"; a failed share read says "Share search unavailable". Share data retries after a failure and after route changes. Up/Down moves, Enter runs the active option, Escape closes and keeps focus, outside pointer-down closes. A page result navigates; a share result navigates to Shares. ARIA: combobox with aria-expanded, aria-controls, aria-autocomplete=list and aria-activedescendant; options are role=option with stable ids.
- Bell. 44px hit area in the header, 20px outline bell, aria-haspopup=dialog, 9px #ff2e39 dot only while alerts exist, accessible name includes the count. Opens a native modal dialog; Escape and its close button close it and focus returns. Alerts cover smbd not active (unknown is "could not be checked"), invalid config, one row per config warning, each Overview notice, and an available update after a successful non-demo check. Rows are deduplicated. Still-checking or failed update status is a footnote, not an alert count. It refreshes after Overview reload and after the update check.
- Profile. Disclosure, not a menu: trigger has aria-expanded/controls and an "Account menu" name; opening focuses the first item; Tab passes through Settings, Refresh and Sign out; Escape closes and returns focus; outside pointer-down closes. The popover shows server host and address/state, Settings, Refresh, Sign out, the version link and the demo note. On narrow screens only the 44px avatar remains; its accessible name still says Account menu for Admin.
- Overview heading. Native details/summary. The summary holds the 24px title and a 16px chevron; opening reveals host, address, Samba, config status and the checked-at time. It pushes the cards down.
- Summary card. White, radius 16px, padding 16px 12px, 12px gaps. Label 13px/500, value 24px/600, 18px ochre outline icon at top 16px right 12px, footer 22px chip with radius 6 plus a 12px muted qualifier and an 8px gap. Each card is one link: Total shares → Shares, Active users → Users, Connections → Activity, Service → Settings. Accessible name contains label, value, chip and qualifier. Data is real or explicitly unavailable; cards never invent a value.
- Host load. The full-width panel under the summary cards uses the section-head and white-card pattern. Four cells: CPU (host average), Memory (used), Load average (1m), Temperature (hottest). Labels 12/500, values 20/600, notes 12/400; values are tabular. CPU note names physical cores and logical threads; Memory note is percent of total; Load note is the 5m and 15m values; Temperature note is the sensor device and name. The panel polls the summary resource response every 4 seconds while Overview is visible and stops on navigation. Until ready it shows dashes with Collecting…; a notice shows Unavailable; demo mode marks the strip Demo data. It is not a link.
- Section head and panel. Section title above the white 16px-radius card; no in-card header. Tables are wrapped in a labelled, focusable scroll region.
- Server totals chart. DOM/CSS grid that fills the card inset 12px 16px. Labels are right-aligned in a max-content gutter at 12px/500; tracks stretch to the remaining width. Bars are 20px tall at every width, radius 7, with an 8px row gap; soft bars #ebd2ac, Locks solid #aa640c; values are 12px/500, ink on soft, white on solid, and ticks are 12px/400. A value sits right-aligned inside its bar with an 8px inset when the projected bar width fits its digits, otherwise 8px to the right of the bar in ink-2; zero uses the outside position. Dashed guides #e8e8e8 sit at 25/50/75/100% of the track, with a 1px baseline #f1f1f1 and five ticks at 0/25/50/75/100%. Four equal intervals, max rounded to a useful step, all-zero uses 0–4. No tracks.
- Top shares. Top two configured shares by active connections after case-insensitive join; IPC$, print$, printers and duplicates excluded. Rank chip 32px, #f1debf, radius 10, accent-ink 14px/500 number. Rows are at least 48px; name 14px/500, subline 12px/400, value 18px/600, access chip 22px radius 6. Subline: comment, else path, else allowed users, else "All users". One summary chip: Read only, Guest, Write list or Writable; the Shares page shows every flag. Empty state offers New share; failed reads show a reason-specific unavailable state. Footer "See all" goes to Shares.
- Recent Activity. Up to three sessions sorted by connected time, newest first. User, Machine, Shares, Connected. Shares are filtered to configured shares and shown as 24px full-radius tags (solid ochre, charcoal, neutral). Connected is a time element with datetime and title; invalid/missing values use the dash fallback. Empty only for a successful empty read; read failure shows "Connections unavailable". Activity page carries all rows and totals.
- Resource monitor. Page title Resource monitor; the 13px meta line holds the distro mark, OS name, uptime, every 4s and Demo data in demo; Refresh is the only action. Four summary cards, not links, use the shared white-card language: CPU (host average, physical core and logical thread counts in the note), Memory (used, percent of total in the note), Load average (1m value; 5m and 15m in the note), Temperature (hottest sensor, its device and name in the note). These cards have no chip or icon chrome and no hover lift. Card values are color coded by severity: warning amber (--warning) at CPU ≥70%, memory ≥75%, load ≥0.7 per logical thread (threads, else cores) and temperature ≥70°C; critical red (--negative-ink) at CPU ≥90%, memory ≥90%, load ≥1 per thread and temperature ≥85°C. Normal values stay ink.
- Temperatures panel. A full-width card between the cards and Processes; its section head reads Temperatures with the sensor count as the sub. Inside, a three-column grid (two at 820px, one at 640px) lists each reading hottest first: sensor name, device (or thermal zone) beneath it, and one-decimal °C at the right. Values use the same temperature thresholds as the Temperature card. Rows use a dashed hairline, not cards. Empty sysfs shows "No thermal sensors exposed."; no hover because rows are not actions.
- Processes table. A full-width card below the Temperatures panel; section head Processes with the process count and updated time as its sub. Columns are Process, CPU, Memory, PID. Rows are sorted by CPU, then RSS, then PID; all readable PIDs are present. Rows use the shared 48px ledger row, 12px header, 14px data and 16px inset; CPU and memory are right-aligned shares of total host CPU (0-100). A row gets a faint amber background (--warning-wash) at CPU ≥20% or memory ≥10% of total RAM, and a faint red background (--negative-wash) at CPU ≥50% or memory ≥25% of total RAM; critical wins when both apply. The table is a focusable vertical scroll region capped at min(480px, 55vh), with a sticky header and no row hover because rows are not actions.
- Three chip primitives. Summary/stat chips: 22px, radius 6, 12px/500. Access pills: 22px, radius 6, 12px/500; the rank count badge is a separate 32px tile with a 14px/500 number. Table tags: 24px, full radius, 10px side padding, 12px/500. Do not merge them.
- Buttons. Primary ochre #aa640c with white text; secondary #f0f0f0; quiet transparent; danger negative-wash with negative-ink. 40px tall, radius 12px, 14px/500; small 32px. Disabled uses neutral fill and muted ink, never faded text. Dialog submits swap their label for the busy label and disable. Mobile buttons and icon buttons are 44px minimum.
- Inputs. White, 1px #e2e2e2, radius 12, 40px tall (44px mobile). Search is the filled exception above. Focus uses an opaque ring, no glow. Labels 12px/500, hints 12px muted; dialog labels are 13px/500 ink. Dialog forms use a two-column grid for paired fields and a three-column grid for ownership and mask fields. Invalid fields get a negative border/ring and one inline message; typing clears it. Option chips are 36px single-line checkboxes in a wrapping row; the add-user toggle is a larger tile with a description. Mask fields pair the octal input with a chevron-only Permissions button that opens the existing 288px Owner/Group/Other popover; a readout shows only while the value is invalid. Selected users and groups stay as accent-chip pills. Folder owner, Folder group and Force group use a contained searchable listbox (Search field, up to 12 options, a Current marker, and a Use “…” action for a typed value) instead of a native datalist; it flips above the trigger if it would cross the dialog footer.
- Tables. Header 12px muted labels with a solid header rule; rows 48px with dashed separators including a trailing rule; text cells left-aligned, numeric columns and the action column right-aligned. Cell inset 16px. Action icon buttons 32px desktop, 44px mobile.
- Dialogs. Native dialog, radius 22, no border, backdrop rgba(26,20,34,.38); max 580px by default. The shared `.ndlg` shell uses a 40px tone-tinted icon tile, kicker, 20px/600 title, 13px muted subtitle, 32px close button, 24px side padding and optional footer note beside right-aligned actions. Sizes: confirmations 480px, restore 500px, empty alerts 520px, results 560px, forms 580px and Share 880px; below 560px dialogs inset 16px. Only the body scrolls; the footer stays fixed. Headers and confirmations take accent, negative, warning or positive tone. Forms use numbered 26px section markers with hairline dividers; confirmation consequence rows sit in a quiet rounded panel; the footer Cancel is quiet and destructive actions use danger-wash.
- Toasts. Fixed bottom-right, white, radius 14, pop shadow; failures use negative wash and negative-ink.
- Login. Stage gradient plus white split card, 860px max, 28px radius, 12px inset. Charcoal aside with the cream hat disc, 18px/600 white wordmark, 24px/600 product sentence and a 13px secondary line. Right pane: 28px/600 Sign in, password, primary Sign in, version link. Demo login note reads "Demo mode · password is demo" on every viewport; the aside carries the demo note on wide screens. Login behaviour, rate limiting and busy label are unchanged.
- Notices. Quiet white or tinted rows with a 16px alert icon. Demo and non-root notices on Overview, Settings, Users and Activity; Shares adds a read-only notice. Update notice only when available.
- Empty, loading, error. Empty: 40px cream icon disc, 16px/500 title, 13px muted line, real action only. Loading: static skeletons with 16px bars, aria-busy, not focusable. Errors: message plus Retry, never blank.

## Data contract

### Source availability

Overview returns sources { shares, users, activity }. A false source means zero counts from that source are unknown.

| False source | Summary card | Panels |
|---|---|---|
| shares | Total shares shows a dash, chip "Unavailable", note "Check config" | Top shares and Shares bar show the read error, never "No shares yet" |
| users | Active users shows a dash, chip "Unavailable", note Needs root or Check users | Users page keeps its notice |
| activity | Connections shows a dash, chip "Unavailable", note Needs root or Check activity | Server totals hides activity rows; Top shares and Recent Activity show connection unavailable |

- Active users comes from /api/users (active = not disabled). If that detail read fails while counts.users succeeds, the card falls back to "Samba users" with the total; if sources.users is false it shows a dash. Users page uses the same per-user source.
- Daemon state is allow-listed: active → Running, inactive → Stopped, failed → Failed, activating/reloading → Starting, deactivating → Stopping, anything else → Unknown. Raw systemctl output is never printed.
- Service chip: invalid config → "config invalid" (warn); otherwise boot label from both daemons (enabled/partial/disabled), warn unless enabled; if smbd is down → "smbd stopped/failed" or "could not check" (warn). Qualifier: warning count first, then "config valid"/"config invalid".
- The Overview title is "Overview for today" as display copy; every value is a live current-state read, not a daily aggregate. The checked-at time is visible in the disclosure and refreshes with data.

### Overview mapping

| Reference idea | Sambista content |
|---|---|
| Total revenue | Total shares — main-config count; chip N writable; qualifier N read only or all writable. |
| Active users | Active users — non-disabled accounts; chip active; qualifier N disabled or all enabled. |
| New orders | Connections — sessions; chip N open files; qualifier N locks or no locks. |
| Growth rate | Service — Running/Stopped/Failed/Starting/Stopping/Unknown; chip boot/config/daemon; qualifier warnings/config. |
| Health strip | Host load — CPU (cores/threads), Memory, Load average and Temperature; live from the resource cache; not a link. |
| Funnel | Server totals — Open files, Shares, Locks, Connections; descending; Locks solid; dynamic four-step axis; 0–4 fallback. |
| Top products | Top shares — two configured shares ranked by active connections. |
| Recent Activity | Recent Activity — up to three sessions, newest connected first; Activity page carries all. |
| Jasmine / Admin | Admin / Sambista, or Admin / Demo mode in demo; orange hat avatar. |
| Search | Real pages, actions and configured shares only. |
| Bell dot | Real alert count only; hidden at zero. |

No revenue, orders, growth percentages, plan names, customer names, portraits or trend arrows. Writable means not read_only; active means not disabled.

### Resource monitor

GET /api/resources returns one cached snapshot, not historical data. Sampling is demand-driven: both caches sample every 4 seconds and stop after 8 seconds without a poll (Overview's ?summary=1 cache and Monitor's full cache share the interval, with separate loops and CPU baselines). Both take a quick rebaseline sample so the first delta is valid. ready is false until two samples exist; the other fields can already be present. The Monitor page polls the full response every 4 seconds while its route is visible and stops on navigation or sign-in loss. Overview's Host load strip polls ?summary=1, which skips per-process /proc reads and omits the processes array, on a 4-second cadence while Overview is visible. The API is auth-guarded and no-store. A later read error keeps the previous sample; if no sample was ever read, the view carries a notice.

Fields: ready, sampled_at, host, cpu_percent, cpu_cores (physical, 0 if topology is unavailable), cpu_threads (logical), load1, load5, load15, uptime_seconds, memory_total_bytes, memory_used_bytes, memory_available_bytes, swap_total_bytes, swap_used_bytes, temperatures[{name,device,source,celsius}], temperature_count, processes[{pid,name,cpu_percent,memory_bytes}], process_count and notice.

The sampler reads Linux /proc and /sys. Host CPU is the busy tick delta over the total tick delta across CPUThreads. CPUThreads counts the cpuN lines in /proc/stat; CPUCores counts unique package/core pairs for online CPUs from /sys/devices/system/cpu/cpu*/topology. When topology files are missing CPUCores is 0 and the UI shows threads only. Process CPU is the process tick delta over the total host tick delta, so process values are shares of the whole host (0-100), not top-style per-core values. Memory used is MemTotal minus MemAvailable (fallback MemFree + Buffers + Cached); swap used is SwapTotal minus SwapFree. Load is /proc/loadavg; uptime is /proc/uptime. Every readable numeric PID is included with comm, stat (utime, stime, starttime) and statm RSS in bytes. The UI lists all of them, sorted by CPU, then RSS, then PID. Temperatures come from /sys/class/thermal/thermal_zone*/type and temp plus /sys/class/hwmon/hwmon*/name and temp*_label/temp*_input, converted from millidegrees to °C. Hwmon is the detailed view: a thermal zone whose type matches an hwmon device with readings is skipped, and CPU package thermal zones are skipped when a CPU hwmon (coretemp, k10temp, zenpower, cpu_thermal) is present. Readings are sorted hottest first; zero readings are kept, and missing sysfs yields an empty list. A missing or unreadable source gives a notice or skips that process or sensor; no invented values. Non-Linux builds return a notice.

The host identity in Overview and resources carries distro_id and distro_logo. Detection reads os-release then lsb-release, matches the release display fields and variant against the supported marks, then the normalized ID; unmatched or missing data uses linux (Tux). The 42 marks and their CC0 licence are embedded under web/distros; the browser makes no request for them.

Demo mode reports 2 cores and 4 threads, 7.6 GiB of memory, 12 sample processes and six temperature sensors, with changing CPU and load values; the host line still reports Linux Mint 22.3 and the Linux Mint mark.

### Update UI matrix

| State | Overview | Updates panel | Bell |
|---|---|---|---|
| Checking | none | "Checking for updates…" | footnote while pending |
| Check failed | none | error + Check again + releases | footnote |
| No releases | none | no releases + installed + Check again | none |
| Up to date | none | facts + note + Release notes/Check again | none |
| Available, installable | notice + Install/Release notes | Install primary + notes/Check again | available row |
| Available, not installable | notice + Details/Release notes | reason + no Install | available row |
| Demo | none | disabled message | none; no update request |

Install only when can_install. No sudo in the browser. Checksum/backup/restart behaviour stays.

### Demo and read-only

- Demo is visible on every authenticated route via the profile role line (Admin / Demo mode), in the profile popover, on login via the login note, and in Settings. Demo skips the update request.
- Non-root shows notices on Overview, Settings, Users and Activity; Shares adds a read-only notice. Buttons stay enabled where the API can reject with a clear error; no fake success states.
- Version labels stay hidden until the session endpoint returns a version. No hard-coded version placeholder.

### Fallbacks

Missing host name → Server; no address → "No LAN address"; no Samba → "Not found"; missing path/date → dash; invalid connected time → dash; full name/machine → dash chain; no backups → "No backups yet. The first save creates one."; missing update metadata → omitted or "unknown". Never render undefined, NaN or an empty chip. Truncated names keep the full value in title and accessible text.

## States and motion

- Default, hover, focus-visible, active, disabled for every control. Dialog submits show their busy label and disable. Skeletons, honest empty states, unavailable states and errors with Retry. A failed read never looks like empty.
- Refresh is one click away in the profile disclosure and the search actions; Activity keeps its Refresh button.
- One curve: cubic-bezier(.22, 1, .36, 1). Feedback 150–180ms; popovers/dialog 160–220ms; drawer 240ms. Opening motion is a fade plus 6px rise. No loop, page-load choreography, hover scale, parallax or chart animation. Reduced motion removes transitions/animations while leaving state transforms in their correct end state.

## Accessibility

- 4.5:1 body/meta/placeholder/chip text; 3:1 meaningful icons. The colour table and rules above are the source. Sand and cream surfaces carry dark ink only.
- Landmarks: header, two nav regions, main, sections with heading order; aria-current="page" on the active route. Native table, dialog, details/summary, form controls and time elements.
- Search keeps focus and uses aria-activedescendant; arrows move, Enter opens, Escape closes and restores focus. Profile moves focus to its first item and returns it on Escape. Bell opens a native modal dialog with focus return. Drawer moves focus to its close button, marks main inert, closes on scrim/Escape/route and returns focus to the menu trigger. Body scroll locks while open.
- Decorative SVGs are aria-hidden; icon-only controls have labels; the chart has a text alternative listing every row; alerts name their count; summary cards name label, value, chip and qualifier.
- Touch targets are at least 44×44px on coarse pointers and at ≤1000px, including menu, bell, avatar trigger, drawer close, dialog close, row actions, check rows, buttons, inputs and small buttons. Tables scroll inside their cards; no page-level horizontal overflow.
- Loading keeps aria-busy; skeletons are not focusable; focus lands on the view after navigation; skip link targets the view. Only the modal dialog and the inert drawer background trap focus intentionally.

## Assets, performance and caching

Shipped browser assets: index.html, app.css, app.js, favicon.png, apple-touch-icon.png, logo.png, inter-latin.woff2 and Inter-OFL.txt, plus the inline SVG sprite and 42 Simple Icons SVG distro marks under distros/ with their CC0 licence. Three PNGs, not four. No framework, bundler, CDN or browser-side external request. Assets, the font licence and the Simple Icons licence are embedded in the binary; both licences also live in the repository. Static responses set font/woff2 for the font, text/plain for the licence and image/svg+xml for distro marks.

- index.html: no-store.
- app.css and app.js: no-cache, so an upgrade cannot pair stale CSS/JS with new markup.
- Images, font and licence: public, max-age=3600. The logo, favicon and touch icon URLs carry ?v=2 so the restored orange artwork replaces any browser-cached tinted copy; the distro marks are new standalone SVG assets.
- Inter WOFF2 is about 48KB. No icon library, CSS framework or runtime external image. The 42 distro SVGs are embedded brand marks, not a runtime fetch.

## Migration rules

- Retired: paper/ink/vermillion, serif/mono interface metadata, service seal, old Overview server/service/shares/connections panels, in-card panel heads, red primary buttons, paper textures, the mockup stage around the app, floating rounded frame, detached command bar, frame shadow, and the presentation-only shell measurements. Full-screen shell, flush rail and full-width header replace them.
- Restored: original orange hat logo, original favicon and touch icon, logo lockup in the rail (now a compact cream disc plus two-line wordmark), and the ochre accent family derived from the logo. Violet/lavender accents are retired; the violet-grey stage survives only behind login.
- Kept: all routes, DOM hooks used by smoke tests, native workflows, API security, install/restore safeguards, font license, overview source availability, data-truth states, mobile table scrolling and the 1-hour cache for immutable assets.
- Added: the Monitor route and resources API, the /proc resource sampler, per-process CPU/RSS, thermal sensor readings from /sys, physical-core/logical-thread CPU topology, the Overview Host load strip, and 42 embedded distro marks with their CC0 licence.
- The interface still uses no external requests. Inter remains self-hosted.

## Verification

- Full-screen check at 1440×900, 1673×839 and 1024×768: shell fills viewport; rail full height; header full main-column width; the content column caps at 1200px and centres on wide screens; no page or unexpected horizontal overflow; summary cards, host load strip, insight cards, chart labels and table rows are readable; the chart fills its card; the Monitor page shows four cards, the temperature grid, an all-process table and the distro mark; the original orange logo sits in the rail and the accent is ochre with neutral backgrounds.
- Mobile at 390×844: no page overflow on Overview, Shares, Users, Activity, Monitor or Settings; the host load strip and summary cards drop to two columns; the Monitor temperature grid drops to one column and the process table fits its four columns at 320-390px in demo and scrolls inside its card when a real process name needs more width; drawer opens and closes; tables scroll inside their cards; all targets are touch-sized. Summary-card footers hold one line at 390px and at desktop widths from 1001px up.
- Unslop pass check: paddings, margins, gaps and fixed control heights sit on the 4px grid except 2px icon/micro nudges; only the 12/13/14/16/18/20/24/28px type sizes and 400/500/600 weights remain; 600 is limited to the title-level and key-figure roles listed under Type.
- Go tests, go vet, build, JS syntax check; scripts/smoke.cjs (Overview host load, monitor cards, temperature grid and distro mark, share CRUD with user and permission pickers, user CRUD, config test, backup restore, boot toggle, reload) and scripts/shoot.cjs (overview and monitor captures). The resource sampler, CPU topology reader, summary endpoint and temperature reader are tested against fake /proc and /sys trees; job-level behavior was checked on Linux Mint 22.3 through Wraith: lscpu reported 2 cores and 4 threads, /proc/meminfo 7,993,776 kB (7.6 GiB), /api/resources returned 2 cores and 4 threads, the live process list and 9 hwmon sensor readings (coretemp and acpitz), the sampled time advanced and CPU/top-process values changed on the next tick (temperatures on their 15-second cadence), the host matched linuxmint, and the icon served as image/svg+xml. Run the Impeccable detector once over changed web files; the only expected warning is Inter being a commonly used face, retained because it matches the pinned reference.
- Review snapshots live in dev-docs/reviews/shots, including monitor-1024/1440/390. The two original audits remain in dev-docs/reviews as history; where they call for a floating frame, detached bar, violet accent or tinted logo, this document and the current client direction override them.
