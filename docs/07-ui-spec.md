# 07 — UI spec

**Approved design:** "Dispatch dashboard v2 (light)" on the Claude Design canvas
https://claude.ai/artifact/Cc1s8VGgXCePcNpC5iPCTF#artboard-Dashboard
(The other artboards on that canvas — dark v1 dashboard, tracking page, simulation lab, CSS Map3D — are **rejected**. Do not copy them.)
Visual references: Dribbble "Parcel Delivery CRM Dashboard" (shots/27354170) and "Curer Admin Delivery Dashboard" (shots/24862247).

## Tokens
| Token | Value | Use |
|---|---|---|
| canvas | #E9E7E3 | page background around the app shell |
| surface | #FFFFFF | app shell, panels |
| subtle | #F4F3F0 | inner wells (photo well, hub card) |
| ink | #15171A | text, active nav, icon tiles |
| muted | #6B6F76 | secondary text (passes AA on white) |
| line | #ECEAE6 / #E6E4E0 | borders, dividers |
| accent | #FF5A1F | route line, rider marker, dots |
| accent-strong | #D93D04 | primary button bg (white text passes AA) |
| status out-for-delivery | bg #FFF0E8 / fg #B83A0A | |
| status in-transit | bg #EAF0FF / fg #2257E6 | |
| status delivered | bg #E7F5EC / fg #17824A | |
| status pending | bg #FFF4DB / fg #8A5A00 | |
| status failed | bg #FDECEC / fg #C42F35 | |
| status cancelled | bg #EFEEEB / fg #5A5E65 | |

Type: **Geist** (400/500/600/700), tabular numbers. Sentence case. No all-caps labels, no monospace labels.
Radii: shell 28, panels 22, inner wells 16–18, pills 999. Borders instead of drop shadows.

## Dashboard layout
```
┌ nav (236) ┬ header: Dispatch · date · search · bell · avatar ───────────────┐
│ raasta    │ KPI strip (5 cells, one bordered row, black icon tiles)        │
│ Dashboard │ ┌ Order card ┐ ┌ Map (Google) ─────────────┐ ┌ Needs attention┐│
│ Orders    │ │ parcel pic │ │ route polyline, markers   │ │ alerts list    ││
│ Shipments │ │ from/to/ETA│ │ chips: route, distance    │ │ Create order   ││
│ Riders    │ │ rider + ☎ ✉│ │ live status chip          │ │ Auto-assign nxt││
│ ...       │ │ timeline   │ └───────────────────────────┘ └────────────────┘│
│ Hub card  │ Recent orders table (click row → selects order everywhere)     │
└───────────┴────────────────────────────────────────────────────────────────┘
```
Responsive: nav stacks above content under ~800px; table scrolls horizontally.

## Map (Google Maps, Demo Key)
- Library: `@vis.gl/react-google-maps`. Use `mapId="DEMO_MAP_ID"` (or a styled map ID) with a light, low-saturation style matching the tokens.
- Draw: route polyline (travelled = solid accent, remaining = dotted accent), start marker (ink circle), destination pin (ink), rider marker (accent with halo).
- **Demo Key limits:** no Directions/Routes API, daily quota, personal Gmail account only. Route geometry comes from `/orders/{id}` → `route_points`.

## Live rider map (`/areas`, nav "Areas", page title "Live map & areas")
- Left: areas table (uncovered with waiting orders first, then other uncovered, then covered): area, rider avatars, waiting, active; an "Uncovered" pill (amber, red when orders wait). Right: a Google map with a segmented control **Areas | Riders** and a small legend.
- **Areas layer:** one round marker per area showing its rider count; covered = accent, uncovered = muted, uncovered with waiting orders = danger. Click selects the area (table row and map stay in sync). Admin sees add/remove rider controls for the selected area; dispatcher sees them read-only.
- **Riders layer:** every active rider at their last known position as a **droplet pin** (rotated square with three round corners) whose head is the rider's round photo (initials if none). Ring colour = state: free = success green, on delivery = accent orange, offline (no ping for 10 min) = muted grey and faded. With an area selected, riders who do not cover it fade.
- **Hover card:** hover, keyboard focus or a tap expands the pin into a card (photo, name, bike/van, status pill, last seen, home area + area chips, current task, assigned-not-picked-up tasks). Each task links to `/dispatch/orders?order=<id>`. Scale and opacity over 150 ms, no motion under `prefers-reduced-motion`; the open pin gets the highest z-index; Esc closes.
- Positions move on `rider.location` WebSocket events; order events refetch task lists; status is re-evaluated every 30 s. Colours come from tokens only (dark map via `colorScheme`). Without a Maps key an SVG preview shows the same markers.

## Daily report (`/reports`, nav "Daily report", dispatcher and admin)
- Header: date picker (`type=date`, `max` = today in Karachi), previous / next day, "Today", and "Print / Save PDF" (`window.print`; the print stylesheet hides the sidebar, top bar and controls and forces light tokens). The chosen day is kept in `?date=`.
- KPI strip (same tiles as the dashboard): Delivered, Failed, Success rate (delivered / (delivered + failed)), COD collected, Avg delivery time (pickup to delivery).
- Riders table: avatar, name (links to `/riders/:id`), delivered, failed, success rate, COD, avg time. Headers are buttons with `aria-sort`; riders with no activity are greyed.
- Why deliveries failed: horizontal bars with count and %, plain CSS. Deliveries by hour: 24 CSS bars, peak hour in the accent colour, a visually hidden table gives the same numbers to screen readers. By area: compact table.
- A day with no activity shows one empty state. Skeletons while loading. Today's report refetches on `order.status_changed` (no second socket).

## Parcel photos
- Pickup and delivery photos taken by the rider (JPEG, client-resized to ≤1280 px). Tabs "At pickup" / "At delivery" when both exist; the latest is shown first.
- Before the first photo: a themed empty well with "Photos appear when the rider collects the parcel". No 3D model anywhere (removed 2 Dec).

## Other screens (build in the same style)
- Public tracking page: big status + ETA, Google map, timeline, parcel photos, share link.
- Booking form: two-step (addresses with map pin → parcel details + live quote).
- Rider app: see "Rider app" below.
- Login.

## Dark theme
Added on request after the first review: a dark version of the **approved light design** (same layout, radii, type, borders-not-shadows). It does not revive the rejected "dark v1 dashboard" artboard.

Tokens (`src/styles/tokens.css`, under `:root[data-theme='dark']`; every light variable name is kept):
| Token | Light | Dark |
|---|---|---|
| canvas | #E9E7E3 | #121314 |
| surface | #FFFFFF | #1A1C1E |
| subtle | #F4F3F0 | #222528 |
| line / line-strong | #ECEAE6 / #E6E4E0 | #2C3034 / #3A3F44 |
| ink | #15171A | #ECEAE6 |
| muted | #6B6F76 | #A0A4AA |
| accent (marks) | #FF5A1F | #FF6A33 |
| accent-strong (primary button bg) | #D93D04 | #D93D04 (hover #BF3503) |
| on-ink / on-accent (text on ink / accent fills) | #FFFFFF / #FFFFFF | #15171A / #FFFFFF |
| focus ring | #D93D04 | #FF6A33 |

Status pairs (bg / fg, contrast of fg on bg):
| Status | Dark bg | Dark fg | Ratio |
|---|---|---|---|
| out for delivery | #3A1D10 | #FF9A6E | 7.41 |
| in transit | #14233F | #8DB0FF | 7.29 |
| delivered | #13301F | #6FD39B | 7.80 |
| pending | #33260A | #F0BF5C | 8.66 |
| failed | #3A1618 | #FF8A8F | 7.10 |
| cancelled | #26292D | #A9ADB4 | 6.49 |

Other ratios: ink on surface 14.22, muted on surface 6.82 / subtle 6.15, white on #D93D04 4.55 (hover 5.64), focus ring on surface 5.99.

How it works:
- `src/app/theme.ts` holds the mode (`system | light | dark`, localStorage `raasta.theme`, default `system`) and resolves it with `prefers-color-scheme` (listens for changes). It sets `document.documentElement.dataset.theme` and `color-scheme`.
- A tiny inline script in `index.html` applies the saved theme before first paint, so there is no light flash.
- Toggles (`src/app/ThemeToggle.tsx`): desktop pages get a "System / Light / Dark" segmented control (shadcn ToggleGroup, arrow keys move) in the AppShell user card. The rider header, public tracking header, login and register get an icon button (sun, moon, monitor; lucide icons, with a tooltip) that cycles light, dark, system; its `aria-label` states the current mode.
- Google Map gets `colorScheme` DARK/LIGHT from the resolved theme and is remounted on change (the option is init-only). The SVG fallback map and markers use tokens; markers keep a light edge on dark.
- Intentionally fixed colours: the polyline accent. Photos are shown as taken; the well around them is themed.

## Rider details page (`/riders/:id`)
- Hero: 112 px photo, name, vehicle + home area, status badge (Free / On delivery / Offline / Inactive), last seen; facts: phone (tel link), active parcels, area count.
- Panels: Areas (chips, home first; admin gets Edit areas) and Tasks (current task, assigned-not-picked-up; each opens the order).
- Linked from the riders table name, the Areas page rider list and the map pin card name.
- Map pin card placement: stays inside the map (sideways shift, flips below the pin, pans the map as a last resort).

## Motion
Motion explains a change or confirms an action; it never delays the user. CSS only (no animation library, see `DECISIONS.md`, 2026-12-02). Tokens and shared keyframes live in `frontend/src/styles/motion.css`; the Tailwind utilities that use them (`animate-dialog-in`, `animate-scale-in`, `animate-sheet-in-left`, ...) are declared in `styles/tailwind.css`.

| Token | Value | Used for |
|---|---|---|
| `--dur-instant` | 80 ms | button press |
| `--dur-fast` | 140 ms | hover and focus colour, popovers, menus, tooltips, hover card, exits |
| `--dur-base` | 220 ms | dialogs, sheets, list rows, badge pop, crossfades |
| `--dur-slow` | 360 ms | page and panel entrance, stepper connector |
| `--ease-out` | `cubic-bezier(0.22, 1, 0.36, 1)` | entrances and hover |
| `--ease-in-out` | `cubic-bezier(0.65, 0, 0.35, 1)` | exits, connector fill |
| `--ease-spring` | `cubic-bezier(0.34, 1.56, 0.64, 1)` | small things only: map pin, badge pop |

Keyframes: `fade-in/out`, `rise-in` (8 px), `scale-in/out` (0.96 to 1), `slide-in/out-left/right/bottom` (sheets), `pop`, `pin-drop`, `ring-pulse`, `grow-y`, `shimmer`.

Rules
- Only `transform` and `opacity` animate; colour, background and border colour may transition for hover and state. Never width, height, top, left or layout shadows.
- Hover and press 80-140 ms, popovers 140 ms, dialogs and sheets 220 ms, page entrance 220-360 ms.
- Nothing loops except loading indicators (spinner, skeleton shimmer) and the live rider halo on the map. The current-step ring on the tracking page plays once.
- Entrances use `backwards` fill, so a collapsed animation still shows the final state. Lists stagger 35 ms per item, only the first 8 (`--i` custom property, `.stagger` / `.stagger-fade` helpers). Rows are keyed, so a refetch does not replay them.
- Exits: Radix sets `data-state="closed"` and waits for the exit animation (`data-[state=closed]:animate-*`). Popovers, dropdown, select, tooltip and hover card grow from the trigger (`origin-(--radix-*-content-transform-origin)`); sheets slide from their side; dialogs scale and fade over a fading overlay. Toasts keep Sonner's own motion.
- Theme switch has no transition (it would animate every element at once).

Where it is used
- Page: `<main>` of `AppShell` rises on every route change (keyed by pathname); login, track, register, book, rider and my-parcels pages ease in. Panels and cards rise with a stagger.
- Controls: buttons (colour 140 ms, press `scale(0.97)` 80 ms, link buttons too), inputs and selects (border and focus ring), segmented pill (bg and colour), nav links (bg, colour, 2 px icon nudge), field errors fade in.
- Data: table rows fade in with stagger and tint on hover; alerts rise in; the alert count pops when it changes; status pill pops when the status changes (not on first render); KPI tiles keep their enter, count-up and flash; order panel crossfades when another order is selected; tracking stepper connector fills (scaleY) and the current dot gets one ring pulse.
- Photos: images fade in on load (`data-loaded` set by `onLoad`), lightbox image scales in, expand icon fades in on hover (always visible on touch), rider avatar fades in.
- Maps: rider and area pins drop in once with a small spring; the rider hover card, route pins and legend use the same tokens.
- Loading: skeletons use a shimmer (transform of a pseudo element) instead of a pulse; empty states rise in.

Reduced motion
`tokens.css` collapses every animation and transition duration under `prefers-reduced-motion: reduce`. `motion.css` adds: entrance keyframes redefined to opacity only (nothing moves or scales), no stagger delay, no press scale, no shimmer or one-time ring, and the pin-drop becomes a fade. Content always ends in its final state.

## Components (shadcn/ui)
shadcn/ui (Radix primitives, new-york style, sources in `src/components/ui/`) on Tailwind v4. Tailwind imports only theme + utilities (no preflight); `src/styles/tailwind.css` maps every shadcn colour and radius onto our tokens with `@theme inline`, so the approved look (Geist, warm grey canvas, black icon tiles, orange `#D93D04` primary, pill buttons, borders not shadows) is unchanged and dark mode follows `data-theme` (`@custom-variant dark`). Layer order is set in `tokens.css`; CSS modules (page layout) are unlayered and always win. Our `src/ui` wrappers keep the old API and sit on the shadcn parts; the Google map components are not touched.

| shadcn component | Where it is used |
|---|---|
| Button | every button via `ui/Button` (primary / secondary / ghost / danger, sm md lg icon, `loading`, `disabledReason`) and `ui/LinkButton` (a real `<Link>` styled as a button) |
| Dialog | Add rider, Edit areas, photo lightbox |
| AlertDialog | `ui/ConfirmDialog`: cancel order (dispatcher and customer), return to sender, mark delivery failed (with required reason), deactivate rider |
| Sheet | `ui/Sheet` (rider task sheet, delivery code, bottom sheet), mobile navigation (left sheet) |
| Tooltip | `ui/Tip`: icon-only buttons, disabled-button reasons, exact times (`RelativeTime`), truncated text (`Truncate`) |
| DropdownMenu | riders table row actions (Edit areas, photo, Activate / Deactivate) |
| Popover + Command | `AreaPicker`: searchable multi-select with removable chips |
| Select | `ui/SelectBox`: zone, rider, strategy, hub, home area, booking area, add rider to area (replaces native `<select>`) |
| ToggleGroup | `ui/Segmented`: Areas / Riders map layer, status filters, photo stage, theme System / Light / Dark, vehicle |
| ScrollArea | app main column, order detail card, Needs attention list, tables (horizontal), dialogs |
| Skeleton | KPI numbers, order card, alerts, orders / riders / areas tables, my parcels, tracking page, rider tasks, quote |
| Sonner | success and error toast after assign, auto-assign, reschedule, dismiss, status changes, add/edit rider, areas saved, photo saved, booking, cancel, copy |
| Badge | `StatusPill`, rider active / status, area chips, Uncovered, Live |
| Input / Label / Textarea | `ui/Field`, `ui/PasswordField` (show / hide), search boxes, date filters |
| Avatar | `RiderAvatar` (authenticated blob in `AvatarImage`, initials in `AvatarFallback`) |
| HoverCard | rider name in the orders table (photo, vehicle, home area, load, phone) |

### App shell
Fixed height (`100dvh`). Left column: brand and nav (with icons) on top, user card (name, role, theme switch, Sign out) pinned at the bottom, always visible. The main column scrolls on its own (ScrollArea); its scroll position is remembered per history entry so Back returns to where the user was. Below 800 px the nav moves into a left Sheet behind a menu button. A "Skip to content" link is the first tab stop. Every page sets `document.title` ("Orders · Raasta").

### Order card (dashboard and Orders page)
Header with tracking ID and status is pinned; the details scroll in a ScrollArea beneath it, so nothing is cut off. Needs attention: pinned header and footer (Create order, Auto-assign next), scrolling list between.

### Rider app (`/rider`, mobile-first)
- **Shell (`RiderShell`)**: layout route, stays mounted between tabs. Compact top bar (avatar, name, live dot with text "Live / Connecting / Offline", theme cycle button). Fixed bottom tab bar with Tasks, History, Profile: each at least 60 px tall, `aria-current="page"` on the active one, count badge on Tasks, bottom padding `env(safe-area-inset-bottom)`. The tab bar is hidden on the task page (a focused flow with its own sticky action bar). Content column max 560 px, centred on desktop. The other tab chunks are prefetched when the browser is idle; a Suspense skeleton sits inside the shell so the bars never blink.
- **Tasks**: stats strip (3 tiles, fixed height), "Share my location" as a shadcn Switch row (48 px high, explains its state), groups "Now" (out for delivery, in transit, picked up) and "To pick up" (assigned). Card = link to the task page (prefetches chunk and order on hover / pointer down) plus two 48 px buttons: Call (sender while assigned, recipient after) and Navigate (Google Maps directions, new tab).
- **Task**: back button (44 px), tracking id, status pill. Horizontal 5-step tracker (Assigned, Picked up, In transit, Out for delivery, Delivered; `aria-current="step"`). Details card. **Photos card with two fixed 4:3 slots** (no layout shift): empty state, thumbnail (opens the lightbox), "Take photo" (camera input) and "Choose from gallery" (plain file input), Retake, "Uploading" overlay, error with Retry. The delivery slot is disabled with the reason "Opens when you are out for delivery" until then. Hand over card: 4-digit code field. Sticky bottom action bar: one primary action per step; disabled buttons explain why (Tooltip + screen-reader text). "Couldn't deliver" opens a sheet with reasons and the warning that it cannot be undone.
- **History**: grouped by day, cards open the task page read-only, "Load more" (30 per page).
- **Profile**: avatar (opens the lightbox), phone, home area and area chips, today's stats, System / Light / Dark control, Sign out.
- Data: `GET /riders/me/tasks` (stale after 30 s, refreshed by WebSocket events), `/riders/me`, `/riders/me/history` (children of the `my-tasks` query key, so the existing order-event invalidation refreshes them), `GET /orders/{id}` (seeded from the task or history cache, no waterfall). Photos are compressed in the browser (max 1280 px JPEG, quality 0.8) before upload; the server cap is 2 MiB.

### Rider app: install and offline
- **Install**: `manifest.webmanifest` (name "Raasta Rider", start `/rider`, standalone, dark theme and background colour #121314, 192 / 512 / maskable icons, apple-touch-icon). Profile shows "Install app" when the browser offers it (`beforeinstallprompt`, captured at start); hidden when already installed (standalone); on iOS a short "Share, then Add to Home Screen" hint. `viewport-fit=cover` is not set: only the rider shell handles safe areas, the other pages do not. The single `theme-color` tag is kept because `theme.ts` rewrites it for the chosen theme.
- **Service worker**: app shell cached, `/api` and `/ws` never (see 03). A new version shows the toast "Update available" with a Reload action.
- **Offline photos**: the photo is compressed first; with no network (or a network error on upload) it is stored on the phone and the slot shows the local thumbnail with "Saved on phone — will upload when online" (not an error). Server errors (4xx, 5xx) are real errors and are not queued. A newer photo for the same order and stage replaces the queued one. The queue uploads one by one on app start, on `online`, every 30 s while items wait, or when the rider taps the chip; transient failures back off, a final 4xx drops the photo with a toast.
- **Shell**: "Offline" pill and "N photos waiting" chip in the top bar (chip tap uploads now), announced through an `aria-live="polite"` region.
- **Task page**: a queued photo satisfies "Take the pickup / delivery photo first". The status buttons need the network: offline they are disabled with the reason "You're offline — reconnect to update the parcel".

### Photo lightbox
Clicking any parcel photo (order panel, rider task page, tracking page) or the rider photo on `/riders/:id` opens an in-page Dialog, never a new tab: large image, Pickup / Delivery switch (also Left / Right arrow keys), caption with stage, time and tracking ID, Esc or click outside closes, focus returns to the photo.

### Fallback map
The "Simple map" caption is its own row below the drawing, so it can never cover a marker or the route.

### HCI rules applied (Nielsen, Fitts, Hick, WCAG AA)
- Error prevention: AlertDialog with the consequence in plain words ("cannot be undone") for cancel, return, mark failed, deactivate; the safe button has focus first. Destructive buttons use the danger colour only inside confirmations.
- Feedback: a toast for every action result; inline `role="alert"` for form and load errors; skeletons keep layout stable (no layout shift).
- Disabled buttons explain why in a tooltip (and for screen readers): "Choose a rider first", "Take the pickup photo first".
- Recognition over recall: show / hide password, area picker chips, hub / rider / strategy chosen from lists, `/` hint on search boxes.
- Consistency: one primary button per area (page action top right, form submit bottom right), secondary and ghost for the rest; "New order" is the nav name and the page title; links navigate (`LinkButton`), buttons act; back navigation uses the same ghost "All riders" button.
- Fitts: 44 px minimum targets on touch (`pointer-coarse`), full-width primary actions on the rider view, pinned footers.
- Hick: row actions collapsed into a menu, filters in one bar, pagination only when there are rows.
- Relative times ("5 min ago") show the exact time in a tooltip; long names and addresses truncate with the full text in a tooltip.
- Empty states always offer the next step (Create order, Add rider, Clear filters, Book your first parcel).
- Accessibility: Radix focus trap and return, visible focus ring (`--focus`), `aria-invalid` + `aria-describedby` on fields, `aria-current` on nav and rows, `aria-live` on counts, first invalid field focused on submit, `prefers-reduced-motion` honoured.
- Keyboard: `/` focuses the main search (dashboard, orders, riders); arrows move in segmented controls and the lightbox.
