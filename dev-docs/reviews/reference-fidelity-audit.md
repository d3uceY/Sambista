# Reference fidelity audit — target.png vs DESIGN.md

Scope: [target.png](../references/target.png) measured at 1024×768, compared with [DESIGN.md](../DESIGN.md). No taste judgments: every number below comes from the pinned image (pixel sampling and component bounds; ±1px from antialiasing). Current UI source was read for context only. DESIGN.md was not modified.

Priority order: **blockers** (implementing the spec produces a materially different screen), **important** (visible drift, ambiguous builder decisions), **nice-to-have** (finishing detail or intentional deviation to record).

## Blockers

- [ ] **B1 — The frame is not white and has no white rim.** — severity: blocker
  - **Image:** The outer rounded rectangle (x69–955, y51–716; ≈887×666, radius ≈28) is filled `#f3f3f3` edge to edge. The last pixels before the stage are a 1px light edge (`#f0eff2` on top), not a white band. The rail (x80–213) and all content sit directly on that grey fill. White appears only on the detached top bar, cards, and panels.
  - **DESIGN.md:** “Frame: White … 10–11px white rim” (Reference breakdown); Color role “Shell #ffffff”; Layout “Frame padding is 10px” and “main pane is a rounded, clipped column: white top bar above a scrolling canvas”.
  - **Rule:** Delete the white shell and white-rim rule. Frame fill = Canvas #f3f3f3, radius 28, no inner white gutter. The 11px band between frame edge and rail is canvas. There is no rounded white main-pane container: the top bar is a separate white rounded bar (B2) and the page content sits directly on the canvas, clipped by the frame.

- [ ] **B2 — The top bar is a detached white pill bar; the search field is a full 40px pill.** — severity: blocker
  - **Image:** White bar at x229–915, y65–120: **687×56px, radius ≈20**, inset 14px below the frame top and ending 24px *before* the 939px content edge. Search field x238–713, y74–112: **476×40px, radius 20 (height/2)**, inset ~9px inside the white bar; no border. Search icon ≈16px at x250–265; placeholder begins x280, dark ink, ≈13px. The bar has 9px internal padding.
  - **DESIGN.md:** “Top bar: White, 60px tall; search #f0f0f0, 43px tall, radius 14px, 446px wide”; Layout “62px tall … search fills the left”; Geometry “search field 14px” radius. No detached bar, no bar radius, no insets, no bar-end alignment.
  - **Rule:** Top bar = white rounded bar, 56px tall, radius 20px, padding 8–9px, aligned flush with content-left and ending 24px short of content-right at 1024px. Search = 40px tall, radius 20px, #f0f0f0, no border, 16px leading icon, 13px ink text, ≈13px gap after icon. It is an exception to the “inputs are white with 1px #e2e2e2 stroke / 12px radius” rule (I8).

- [ ] **B3 — Surface radius scale is too large throughout, and card density is too loose.** — severity: blocker
  - **Image:** Summary cards radius ≈15px; insight cards, ranked panel, table and chart card ≈15–16px; rail ≈20px; active nav row ≈12px; search/topbar 20px. Cards have ~10px side padding; summary cards are only 78px tall with label glyphs starting 13px from the top. No card borders or visible shadows.
  - **DESIGN.md:** Geometry “rail and main pane 22px; cards, panels, dialogs and login card 20px (insight cards 16px)”; Components summary/panel cards 16px, breakdown cards 15px. Card padding “12px” breakdown / “14px” Components.
  - **Rule:** Use the measured scale: frame 28; rail 20; active nav row 12; topbar and search 20; cards, panels, table ≈15–16; table tags full-pill; rank chip ≈10; status chip ≈6. Reserve 20px+ for frame/topbar/search only. Canvas/card inset ≈10px, not 14px.

- [ ] **B4 — Scale behavior is undefined and the frame proportions change at the stated cap.** — severity: blocker
  - **Image:** 1024×768 frame is 887×666 (4:3, 86.6% of width, 86.7% of height). Rail is 134px (15.1% of frame width). All measurements above are at that 1× artboard.
  - **DESIGN.md:** “frame centred at 87% of the viewport in each direction, capped at 1320×900”; fixed px sizes for rail, type, gaps and cards; “Proportions matter more than raw pixels when the frame scales”; Verification compares 1440×900 to the comp. At 1440×900, 87% gives 1253×783 (1.60 ratio, not 4:3) with a 16% rail ≈200px; no rule says whether type, radii, cards, gaps or icons scale.
  - **Rule:** Add one explicit model. Either (a) scale the whole desktop composition by `s = frameWidth / 887` (with min/max clamps for legibility), or (b) declare which dimensions stay fixed and which stretch. Specify expected frame, rail, card height, type and icon sizes at 1024×768 and 1440×900. Do not let “87% × 87%” silently change the 4:3 artboard while leaving the 1024px px values fixed.

- [ ] **B5 — Layout rhythm: no page padding, 16px rail gutter, different section spacing.** — severity: blocker
  - **Image:** Rail ends x213; topbar, page title, summary cards and tables all start x229 (**16px gutter**, not 20px added page padding). Content-right is x939 (16px from frame); topbar ends x915. Topbar bottom 120 → title glyph top 151 (31px); title glyph bottom 162 → summary cards top 181 (19px). Summary row bottom 259 → section title glyph top 290 (31px); title glyph bottom 301 → insight cards top 320 (19px). Insight row bottom 468 → “Recent Activity” glyph top 500 (32px); title bottom 514 → table card top 530 (16px). Summary cards are 5–6px apart; insight cards are 12px apart.
  - **DESIGN.md:** “Page content starts below it with 20px horizontal padding and 20px top padding”; “four summary cards, 10px gap”; “Section titles sit 8px above their cards with 18px of air above the title”; breakdown says insight cards 10px apart.
  - **Rule:** Delete the 20px page inset. Use content-left flush with topbar-left, 16px rail gutter, 16px right margin. Vertical rhythm: ~30px from previous row (or topbar) to section-head block; 14–18px from section head to card (glyph-to-card ≈16–19px). Summary card gap ≈6px; insight gap 12px. Do not apply 18/8.

- [ ] **B6 — Summary cards are 78px, not 82px, and use a 6px-radius status tag, not a pill.** — severity: blocker
  - **Image:** Cards y181–259 (**78px tall**); pure-white widths 175/169/169/169px with 5–6px gaps; row ends x925, 14px short of the insight/table right edge. Label glyphs ~11.5–12px at top y194; value ~18–19px/700 with ~4px gap; violet line icon is **14–16px**, top-right with ~9–12px inset; footer chip is **≈37–40×18–20px, radius ≈6px**, ~10px/600 green text, ~6px side padding, ≈6px before the qualifier. Footer chip 7px above card bottom. Qualifier ≈10.5–11px muted.
  - **DESIGN.md:** “~173×82px, 10px gaps, 12px inset”; “one 20px violet line icon”; Components “14px padding: 11.5px label, 19px value, 18px icon … one status pill (11px/600) … 6px gap”.
  - **Rule:** Summary card height 78px; padding top 13 / sides 10 / bottom 7; label 11.5–12px, value 18–19px/700, icon 15–16px stroke icon (not 20), footer tag = 20px tall, radius 6px, 10px/600, 6px horizontal padding; qualifier 11px/500. Gap ≈6px at 1024. Either reproduce the comp’s 14px right-edge discrepancy or explicitly align all Overview rows; the spec currently ignores it.

- [ ] **B7 — Table row density is 47px, not 52–56px.** — severity: blocker
  - **Image:** Table card x228–939, y530–715; header band ≈33px; separator pitch 47/47/46px (rules y562–563, 609–610, 656–657, 702–705). Header labels ≈10.5–11px muted, y547–553. Row names 12.5px/600. All cells — including Amount values — are left-aligned under their headers. Pills are 24px tall (39×24, 54×~24, 68×~24), fully rounded, ~10px side padding, 11–12px/600. Header rule solid `#f6f6f6` x244–925 (16px inset); row rules dashed, same inset, ~#ededed, dash ≈4–6px on/5–9px off. No vertical rules. A trailing dashed rule also appears after row 3. Table card is clipped by the frame bottom (flush, no bottom gutter).
  - **DESIGN.md:** Breakdown “rows ~47px tall; pills 24px”; Layout “header labels 12px … first cell inset 18px … Row height 52–56px”; Components table pills 22px and rows not specified.
  - **Rule:** Rows 47px; header 33px; header labels 11px; content/rule inset 16px; solid header rule #f6f6f6; dashed row rules ~#ededed with 16px inset including a final rule; pills 24px tall. All header/data cells left-aligned unless a numeric column is deliberately right-aligned (then document the deviation).

## Important

- [ ] **I1 — Rail geometry is denser than specified.** — severity: important
  - **Image:** Rail x80–213 × y61–705 = **134×645**, radius ≈20, inset 11/10px. Active row x85–209 × y153–195 = **125×43**, radius ≈12, i.e. **4–5px** side inset (not 12). Five primary rows with label centers y≈173.5, 222.5, 271.5, 320, 369.5 (**pitch 49**). Icons **14–15px**, labels **13px**, icon-to-label gap **15–16px**; icons and inactive labels are **white/very light**, not greyer. Wordmark glyph top y87 (26px below rail top), left x100 (20px from rail left), ≈15–16px/700. Settings glyph center y≈680, pinned at the bottom with a ~4px bottom inset.
  - **DESIGN.md:** “five navigation items with 20px line icons and 14px labels, 46px rows”; Color “Rail text #d4d4d4”, “Rail muted #a3a3a3”; Layout “four primary routes … 46px tall with 12px horizontal inset, 13px radius, icon and label gap 12px”; Components 20px icons.
  - **Rule:** Row height 43px, pitch 49px, side inset 4–5px, radius 12px; icons 15px at 1.75–2px stroke; labels 13px/500; gap 15px; inactive labels white (keep `Rail muted` only for sign-out/version). Rail width = 15.1% (134px at 1024). Nav group starts ≈91px below rail top; Settings sits in its own pinned 43px row. The comp has five primary rows + Settings; Sambista’s four routes need an explicit bottom stack for Sign out and version so Settings stays last.

- [ ] **I2 — Heading type is wrong in the Type table and internally inconsistent.** — severity: important
  - **Image:** Page title “Overview for today” cap height 11–12px → **≈17px/700**, tracking tight; chevron ≈8×5px, 4–6px after text. Section titles (“Conversion funnel”, “Top products”, “Recent Activity”) cap height 12px → **≈16px/700**, not semibold. Wordmark ≈15–16px/700. Nav 13px/500. Search “Search...” ≈13px/500, dark. Chart row labels ≈11px/500 dark and right-aligned; axis ticks ≈10–11px muted. Rank values ≈16px/700; rank sublines 11px/500; delta chips ≈10px/600. Stat-chip text ≈10px/600; table tags 11–12px/600. Header labels 11px. Table names 12.5px/600.
  - **DESIGN.md:** Page title “16px semibold” (breakdown) vs “20 / 1.25 / 700” (Type); section title 16/600 (Type, Components) vs “16px bold” (breakdown); wordmark 17/700; missing Type rules for search text, profile name/role, rank value, delta tag, stat chip, table tags, chart labels/ticks (Type says chart ticks and row labels are both 11.5px muted, Components too).
  - **Rule:** Page title 17px/700; section title 16px/700; wordmark 16px/700; rail labels 13px/500; search 13px/500 ink. Add: profile name 13px/600, role 10–11px/500 muted; chart row labels 11px/500 ink, right-aligned; ticks 10–11px muted; chart values 10px/600; ranked value 16px/700; rank subline 11px/500; delta chip 10px/600; stat chip 10px/600; table tags 11px/600. Keep Inter and tabular numerals.

- [ ] **I3 — Chart geometry and finish details missing/wrong.** — severity: important
  - **Image:** Card 350×149, radius ≈16. Bars **19px tall**, ~6px radius, pitch 25–26px. No background tracks; empty track area is white. Bars start x307, labels end x296 (~11px gap, ~67px label column; 78px from card left edge). Axis has five labels 0, 2k, 4k, 6k, 8k → four ≈60px intervals (x≈307/367/427/487/547). Dashed guides #e8e8e8, **solid 1px baseline #f1f1f1 at y439–440** from bar origin to ≈x559. Bar value labels ≈10px/600, right inset ≈10px; **accent ink on lavender bars**, white/very light on the violet bar. Bar 1 and 2 fill widths etc. are fake data; do not infer scale from them.
  - **DESIGN.md:** “21px tall, radius 7”; “~50px label gutter”; chart component adds “value inside … otherwise outside”, zero label, four equal steps; no baseline; no value-label colour/size/inset; Type says ticks/row labels 11.5px muted; no explicit plot right padding.
  - **Rule:** Bars 19px high, radius 6px, gap 6–7px; labels 11px ink right-aligned; plot starts 78px from card left and leaves ~19px right padding; keep four intervals / five ticks; dashed guides at all non-zero ticks; solid baseline #f1f1f1; tick labels 10–11px muted; value labels 10px/600, 10px inset, #6d22df (or Accent ink) on #d6b3fe, white on #8e34ff, outside at 6px right when it doesn’t fit. No track fill.

- [ ] **I4 — Ranked panel chip, rows and footer are underspecified.** — severity: important
  - **Image:** Rank chips **31×31px**, fill **#e7d8ff**, radius ≈10, violet number ≈13px/600; 9–10px inset from card left; name starts x645 (16px chip gap), 12.5–13px/600; subline 11px muted; value ≈16px/700 right-aligned; delta tag 18px tall/radius ≈6, 10px/600, right-aligned under the value. No divider between the two rows. Footer divider is **solid #f7f7f7, y439–440, x604–923** (inset 14–16px), not full-card-width; “See all →” 13px/600 ink, centered, ~10px above/below.
  - **DESIGN.md:** “~28px lavender rounded-square”; Geometry “rank chips 9px”; no chip fill (palette has Accent soft #d6b3fe and Accent wash #f1e7fe, neither is #e7d8ff); row internal sizes missing; Panel footer hairline not specified as inset.
  - **Rule:** Chip 31px, #e7d8ff, radius 10, accent-ink number 13/600. Add #e7d8ff to Color as Rank chip. Rows: name 13/600, subline 11/500 muted, value 16/700, delta tag 18px/radius 6/10px. No between-row dividers. Footer hairline solid #f7f7f7 inset 16px; centered 13px/600 link.

- [ ] **I5 — Insight cards and their headers: sizes and spacing.** — severity: important
  - **Image:** Chart and ranked cards are both **350×149**, y320–468, x229–578 and x590–939 → **12px gap**. Section titles sit above the cards (glyph-to-card ≈16–19px) with ≈30px air above. Title glyph left aligns with card left (x227/229). No header inside cards.
  - **DESIGN.md:** Breakdown “~351×149px and ~355×149px, 10px apart”; Layout 12px gap (correct) but 8/18 spacing; section head 16/600.
  - **Rule:** Two equal 1fr columns, 12px gap; 149px card height at 1024; titles 16/700, ~16px above card, ~30px above title. Correct the breakdown’s unequal widths and 10px gap.

- [ ] **I6 — Stage background, lower bloom and frame halo.** — severity: important
  - **Image:** Stage base **#eeeeee** (not #ededed). Top-right bloom reaches **#decff0** at (1023,0) and still #decff2 at (1023,128), fading to #eee near y500. Lower bloom is **violet**: bottom-center edge #decff0, under the frame at (500,725) **#c6b3e0**, (500,740) #d3c1e7; side margins at y384 are #e8e4ef (left) / #e7e1ee (right, 1023) with a stronger halo immediately outside the frame (#d2cae1 at x960, y384). Bottom corners stay #eee. This is not the pink #e5d7e4.
  - **DESIGN.md:** Stage base #ededed; lower haze #e5d7e4; “lavender-pink haze”; frame elevation described as “below” only; frame elevation shadow given but no side/halo measurement.
  - **Rule:** Stage base #eeeeee. Add two large soft radials: top-right (#decff0 at corner, transparent by x≈68%, y≈65%) and bottom-center (#decff0 at bottom edge, deeper #d5c4ea near/under the frame, transparent before the bottom corners). Use the frame’s violet shadow to create the tight edge halo at all four sides, not only below. Remove “pink”; update Color to the measured violet values.

- [ ] **I7 — Top-bar profile cluster measurements and dot colour.** — severity: important
  - **Image:** Bell outline ≈20px at x726–746; red dot **9px, bright red ≈#ff2e39**, overlapped at upper right, no ring. Avatar **≈40–42px** (x771–812, y73–112); name starts x826 (13px gap); name ≈13px/600, role ≈10–11px/500 muted; chevron ≈12–14px dark, near the bar’s right inset; search→bell gap 13px, bell→avatar gap 24px. The bell has no visible fill/ring.
  - **DESIGN.md:** Breakdown “34px circular avatar”; Components bell “8px red dot”, profile “Lavender circular avatar … chevron” with no sizes, no name/role type, no colour for the dot.
  - **Rule:** Avatar 40px; dot 9px #ff2e39 (not the darker Negative #d63842); bell 20px outline in a 40px invisible hit area; name 13/600, role 11/500 muted; chevron 12–14px. Specify avatar fill tint (e.g. Accent wash) and no ring.

- [ ] **I8 — Search/input exception and placeholder colour.** — severity: important
  - **Image:** Search is a filled #f0f0f0 pill, no border, dark near-black placeholder/icon; the comp’s filled control relies on fill contrast only. Generic form inputs are not shown.
  - **DESIGN.md:** Color “Placeholder #6f6f6f”; Inputs “white fill, 1px #e2e2e2 stroke, 12px radius”; Top bar search radius 14 / 42–44px.
  - **Rule:** Add a filled-pill search variant: 40px, radius 20, #f0f0f0, no border, dark placeholder (#1b1b1b or darker than #6f6f6f to match the comp); general inputs can keep the bordered style. If #6f6f6f is a deliberate contrast change, record it; the comp is not a failed lighter grey here.

- [ ] **I9 — Stat chips and table tags are two distinct primitives.** — severity: important
  - **Image:** Card/delta chips: ~20px tall, radius ~6, 6px padding, 10px/600 green or rose text, mint/rose wash. Table tags: 24px tall, full radius, ~10px horizontal padding, 11–12px/600, solid violet/grey/charcoal. The comp uses white text on violet, ink on light grey, white on charcoal.
  - **DESIGN.md:** “Pills and tags. 22px tall … full radius, 8px side padding”; Component summary calls the card footer item a pill (11px/600); Breakdown says 24px.
  - **Rule:** Split definitions: **Status chip** = 20px tall, radius 6, 6px x-padding, 10px/600, wash background + state ink. **Tag pill** = 24px tall, full radius, 10px x-padding, 11px/600, solid/wash variants. Update summary-card, ranked delta and table components to use the correct one. Resolve the 22px rule to 24px for tags.

- [ ] **I10 — Icon sizes and stroke weights are not one 20px scale.** — severity: important
  - **Image:** Nav icons 14–15px; card icons 14–16px; search icon 16px; bell 20px; profile chevron 12–14px; heading chevron ≈8px. All outline, rounded caps/joins; nav and bell strokes read ~1.75–2px; card icons and chevrons ~1.5px.
  - **DESIGN.md:** “20px line icons” (rail), “20px violet line icon” (cards), search “leading 18px search icon”, Components nav 20px. No stroke weights; chevrons unspecified.
  - **Rule:** Icon sizes: rail 15px, card 15–16px, search 16px, bell 20px, chevron 12–14px, title chevron 8px. Use outline symbols with round caps/joins and ~1.75px stroke at 24 viewBox (bell 2px, chevron 1.5px); card icons in Accent. Do not enlarge rail/card icons to 20px.

- [ ] **I11 — Typography/placement of the rail wordmark and nav group.** — severity: important
  - **Image:** Wordmark “Biztrack” at 20px left inset, 26px below rail top, ≈15–16px/700 white; the first nav row begins ≈91px below rail top, leaving a large empty band. Nav group is not centered. Settings is separated from the primary group and pinned to the bottom.
  - **DESIGN.md:** “Wordmark at top left”; Layout defines 4 routes + sign out/version + Settings pinned, but no vertical offsets, order or spacing for the extra bottom items; no wordmark inset; Type wordmark 17px.
  - **Rule:** Wordmark inset 20px left / ≈24px top, 16px/700 white. Nav group top offset ≈90px. Define the bottom stack explicitly (e.g. Sign out and version quiet above the pinned Settings row), with row shape 43px and 49px pitch retained, so the reference’s “big empty middle, Settings on the floor” composition survives.

- [ ] **I12 — Content edges are three different rights in the comp; the spec assumes one.** — severity: important
  - **Image:** Top bar right x915; summary-card row right x925; insight cards and table right x939. Left is consistently x229. The first summary card is 175px wide vs ~169px for the other three.
  - **DESIGN.md:** No acknowledgment; implies uniform full-width rows with 10px gaps.
  - **Rule:** Decide and document. Recommended for a real build: use one content column (x229–939) with consistent gutters (6px for summary cards, 12px for insight row) and equal cards; do not copy the 14px short summary row unless intentionally matching the comp. Record the choice so the verifier is not arguing with an accidental mock misalignment.

## Nice-to-have

- [ ] **N1 — Stage base is #eeeeee, not #ededed.** — severity: nice-to-have
  - **Image:** Flat field samples at (5,5), (512,5), (5,760), (1010,760) = #eeeeee.
  - **DESIGN.md:** Stage base #ededed (also theme-color metadata). 
  - **Rule:** Set stage/base to #eeeeee (or record the 1-level difference as deliberate).

- [ ] **N2 — Top bar sits 4px lower than the rail top.** — severity: nice-to-have
  - **Image:** Rail top y61; white topbar top y65; search top y74. Rail top inset 10; topbar top inset 14.
  - **DESIGN.md:** Rail and main pane placed as peers in one grid, implying equal tops.
  - **Rule:** Either keep the measured 4px offset or deliberately align both at 10px and note the 4px difference.

- [ ] **N3 — Frame has a tight 1px edge/ambient halo, not just a large below shadow.** — severity: nice-to-have
  - **Image:** Top edge y50 #dddddf, then #f0eff2; side edges just outside the frame are strongly violet (#d2cae1 at x960,y384); the halo is visible left/right/top, while bottom bloom is strongest under the frame.
  - **DESIGN.md:** Gap between frame and stage is just “soft violet-grey elevation below”; the specified shadow is downward-biased.
  - **Rule:** Add a tight 1px light edge and a near, violet-tinted ambient shadow with spread; keep any larger down-shadow subtle. Check at 1024×768 against the #c6b3e0 under-frame and #d2cae1 side values.

- [ ] **N4 — Table card runs to the frame bottom, not to a rounded bottom gutter.** — severity: nice-to-have
  - **Image:** Table card y530–715; frame bottom 716. Its lower edge is clipped by the frame; row 3 separator at 702–705, then ~10px of white. No canvas/rounded gutter below it at 768 height.
  - **DESIGN.md:** Overview says table in a white card; frame padding 10; no note on clipping. A builder would add a bottom gutter/rounded card and shorten the table.
  - **Rule:** Treat Overview as vertically scrollable under a clipped frame; at 1024×768 the table card continues to the frame bottom. Do not add a bottom frame padding; the page scrolls. (Relevant if the overview is meant to fit exactly.)

- [ ] **N5 — “Violet summary-card pills” overstates the reference.** — severity: nice-to-have
  - **Image:** Card footer chips are mint (green text) or rose (red text); the violet pills appear only in the activity table (Pro). Card icons are violet.
  - **DESIGN.md:** Direction signature: “violet summary-card icons and pills”; Direction also “violet carries action and the data accent”.
  - **Rule:** Say “violet summary-card icons; state chips use positive/negative washes; violet tag pills appear in tables” so builders do not tint summary status chips violet.

- [ ] **N6 — Avatar tint is undefined.** — severity: nice-to-have
  - **Image:** Profile disc is a photo with a neutral grey background (≈40px), no ring; design replaces it with a felt-hat mark.
  - **DESIGN.md:** “Lavender circular avatar” — no lavender value, ring, or icon size.
  - **Rule:** Specify disc fill (suggest Accent wash #f1e7fe or Accent soft) and the hot/hat mark size; keep 40px diameter and no ring unless deliberately adding one.

- [ ] **N7 — Rail width baseline is 134px, not 137/140.** — severity: nice-to-have
  - **Image:** Rail 134px wide at frame 887 (15.1%). 
  - **DESIGN.md:** Breakdown 137px; Layout clamp minimum 140px, 16%. 
  - **Rule:** Use 15.1% (134px at 1024) with a clamp; the 140px minimum makes the rail 6px too wide at the reference size.

## Spec-internal contradictions to resolve

| Topic | Conflicting values in DESIGN.md | Image / recommended |
|---|---|---|
| Card radius | Breakdown 15; Geometry 20 (insight 16); Components 16 | ≈15–16 everywhere (B3) |
| Summary card padding | Breakdown 12; Components 14 | ≈10 sides, 13 top, 7 bottom (B6) |
| Top bar height | Breakdown 60; Layout 62 | 56, detached (B2) |
| Rail nav rows | Breakdown 46 high, 20px icons, 14px labels; Layout 46 high, 12px inset, 13px radius, 12px gap; Components 20px icons | 43 high, 4–5px inset, 12px radius, 15px icons, 13px labels, 15px gap (I1) |
| Rail item count | Breakdown 5; Layout 4 primary routes | Image has 5 + Settings; product has 4 routes; define bottom stack (I1) |
| Insight gap | Breakdown 10; Layout 12 | 12 (I5) |
| Table rows | Breakdown ~47; Layout 52–56 | 47 (B7) |
| Header labels | Breakdown 11px; Layout 12px | ≈11px (B7) |
| Pill height | Breakdown 24; Components 22 | tags 24; status chips 20 (I9) |
| Search field | Breakdown 43 high, radius 14; Components 42–44 high, radius 14 | 40 high, radius 20 (B2) |
| Dialog radius | Geometry 20; Components 22 | Not in image; resolve to one |
| Avatar | Breakdown 34px; Components no size | ≈40px (I7) |
| Page title | Breakdown 16 semibold; Type 20/700 | 17/700 (I2) |
| Section title | Breakdown 16 bold; Type/Components 16/600 | 16/700 (I2) |
| Rail inactive text | Breakdown #d2d2d2; Color #d4d4d4 | #fff (labels/icons) (I1) |
| Chapter spacing | Layout 8 above card / 18 above title | ≈16–19 above card / ≈30 above title (B5) |

## Already correct — do not churn

- [ ] Reference is 1024×768; frame is ~87% × 87% of the viewport with ~28px radius, ~69px side / ~50px top margins. Margins and overall frame position are right; only the fill/rim claim (B1) is wrong.
- [ ] Use of Inter, one family, tight heading tracking, no uppercase eyebrows, no serif/mono interface voice, tabular numerals.
- [ ] Stage is flat/no texture, with top-right lavender bloom (#decff0) and a bottom-centered lavender glow; the top-right value is exactly the spec’s value.
- [ ] Charcoal rail #292929, active #4d4d4d, white active content, rail-side no headings/badges, Settings pinned at the bottom.
- [ ] Canvas #f3f3f3, card surface #ffffff, search fill #f0f0f0, frame/rail/card elevation is restrained, no hard card borders, no paper texture.
- [ ] Accent #8e34ff and Accent soft #d6b3fe are exact for the violet emphasis bar, table “Pro” tag, summary icons, and lavender bars.
- [ ] Positive/negative/warning wash roles, no white on #d6b3fe, green/amber/red reserved for state.
- [ ] Overview order and content: title row + optional notices → four summary cards → two insight cards (chart left, ranked shares right) → recent activity table. No heading eyebrow, page button, or decorative rule.
- [ ] Section titles sit outside/before the white cards; no in-card headers; the chart rows are sorted largest to smallest; “Locks” emphasis concept; ranked rows show rank chip, name, subline, value, state/access pill, “See all →”; table columns and first-cell inset, solid header rule, dashed row rules, table tag variants; the frame clips the page as a scroll region.
- [ ] Top bar order (search, bell, avatar, name/role, chevron), the red dot only for real alerts, avatar replaced by the felt-hat mark, no fake portrait or “Jasmine” content, no Biztrack/revenue/percentages in Sambista content.
- [ ] Product content mapping, zero-state rules, no decorative charts, existing behaviour/links, a11y contrast floor and focus/motion rules are product decisions, not fidelity defects; keep them.
