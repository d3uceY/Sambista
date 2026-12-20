# UI and demo mode

Code: `internal/web/web/`. Visual rules: DESIGN.md.

## Embedding

Embedded with `go:embed`: one HTML file, one CSS file, one JS file, three small PNGs (hat mark, favicon, touch icon), 42 SVG distro marks with their CC0 licence (`internal/web/web/distros/LICENSE.txt`, source copy at `dev-docs/licenses/simple-icons.txt`), the Latin Inter WOFF2 and the SIL OFL licence (`internal/web/web/Inter-OFL.txt`, with a repository copy at `dev-docs/licenses/Inter-OFL.txt`). No framework, network fonts or browser-side external requests.

Inline SVG icons at 15-20px with 1.75-1.9 stroke; the chart and overview markup are built from DOM APIs. Spacing uses a 4px grid and the type scale is 12/13/14/16/18/20/24/28px with 400/500/600 weights.

## Layout

The app fills the viewport: no presentation stage, outer frame or floating margins. A charcoal rail (clamp 204-240px) sits flush to the left edge; a full-width white header (64px) tops the #f3f3f3 canvas with 16px-radius white cards. The rail and header always fill their areas, while `.view` gains side padding past 1200px so the content column caps and centres. The accent is ochre, drawn from the original orange hat, which sits in a 40px cream disc at the top of the rail beside the two-line wordmark.

At 1024x768 the built Overview rows are title 88, cards 138, Host load section head 275 with its panel at 311, Storage section head 437 with its panel at 473, insight cards 601 and Recent Activity 835. The view scrolls vertically; there is no horizontal overflow. The chart is a DOM/CSS grid that fills its card; labels and ticks stay fixed while the bar tracks stretch.

## Views

- **Overview**: Host load strip between the summary cards and insight cards. Polls `/api/resources?summary=1` every 4 seconds while visible; shows CPU (cores and threads), Memory, Load average and Temperature. A compact Storage strip below it shows a used/free donut with used, free and total figures, fetched once from `/api/disk` per view, with a link to Monitor.
- **Monitor**: four metric cards, a Storage card, a temperature sensor grid and an all-process table. `/api/resources` polls every 4 seconds while the route is visible; the Storage card's donut shows folders, other use and free space and is fetched only on entry and on Refresh. Its header and the Settings OS row use the matched distro mark; demo mode marks the meta as demo data.
- **Distro marks**: `/etc/os-release`, then `/usr/lib/os-release`, then `/etc/lsb-release`. The pretty name fills `host.os`. Matching normalizes the display fields, picks the longest supported slug, then checks the normalized ID map; unmatched or empty releases use `linux`. `host.distro_id` and `host.distro_logo` ride on the host object; the UI falls back to `linux.svg` if an image fails.
- **Share form**: A 700px two-column dialog. Path has a folder-icon Browse folders button that opens the picker. Allowed users and Write list are searchable checkbox popovers from `/api/users` and `/api/groups`; chosen values sit as removable chips inside the field. Typed names still work: Enter adds an entry, `@name` adds a group. Folder owner, Folder group and Force group use native datalist suggestions but remain editable. Create mask, Directory mask and Folder mode keep direct octal entry and add a live Owner/Group/Other readout plus a Permissions popover with Read, Write and Execute rows. Browseable, Read only, Guest access, Create folder and Apply owner and mode are checkbox rows with one-line descriptions. Write list, Folder owner, Folder group, Force group, Create mask and Directory mask carry a small info button; its popover says when the setting applies or what it overrides, without repeating the field hint. The dialog header has a hairline below it and the long body fades at its bottom edge to signal more fields.
- **Folder picker and backups**: Path fields open a 960px two-pane picker: mounted disks (name, path, free/total, meter, read-only state) and the current folder's immediate child directories. New folder is inline. The picker is a second native dialog above the share form. Shares gains a Backup column: one running job shows a row progress control, disables other rows, and adds a banner; complete and failed rows offer Back up again / Try again. A top-bar chip reports the current/last job on every route; at ≤1000px it becomes a strip under the header. Details, cancel confirmation, failure and completion use dialogs. See [FILE-MANAGER.md](FILE-MANAGER.md).

## Behaviour

Native `<dialog>` for forms and confirmations. At <=1000px the rail becomes a drawer with the page behind it inert, and all tables keep their columns by scrolling inside their card. Desktop controls use 32-44px hit areas; coarse/mobile controls use 44px.

`app.css` and `app.js` are served `no-cache`; the logo, favicon and touch icon URLs carry `?v=2` to bust cached artwork; distro marks are served as `image/svg+xml`; images, font and licence cache for an hour.

User data goes through `textContent`; there is no HTML interpolation. Loading uses static skeletons.

## Demo mode

`--demo` uses four shares, three users, two sessions, two backups and both daemons, plus 2 CPU cores / 4 threads and 7.6 GiB memory, four simulated mounts, an in-memory folder tree and a 12-second backup job. Nothing touches the system. Web password: `demo`.
