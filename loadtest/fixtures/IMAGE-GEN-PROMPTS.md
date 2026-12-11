# Prompts for generating parcel photos (ChatGPT image / Gemini)

Goal: many realistic phone-camera photos of parcels at **pickup** and at **delivery** in Islamabad / Rawalpindi, for the rider photo step and the k6 load test.
Each prompt asks for a **4×4 grid (16 photos)** on one square image. Save the result as `loadtest/fixtures/grids/grid-XX.png`; `split-grids.ps1` (or any image tool) cuts each grid into 16 tiles.

Tips:
- Ask for 1024×1024 or larger. Each tile then is about 256 px; for bigger tiles use 3×3 (9 photos) instead.
- Run each prompt 2–3 times; every run gives different parcels.
- If the model adds text labels or borders inside the grid, reply: "Same again, no captions, no borders, tiles touch edge to edge."

---

## Base prompt (paste first, then add one of the variations below)

> Create one square image laid out as an exact 4×4 grid of 16 separate photographs, tiles touching edge to edge, no borders, no gaps, no captions, no watermark, no text overlays.
> Each tile is a realistic, slightly imperfect smartphone photo taken by a delivery rider in Pakistan (Islamabad / Rawalpindi). Natural daylight or indoor light, handheld angle, a bit of motion blur or grain in some tiles, ordinary everyday settings — not studio shots.
> Every tile shows a different parcel. Vary: size (envelope, small box, shoe box, large carton, sack/poly mailer), wrapping (brown cardboard, brown tape, plastic bag, cloth-wrapped bundle), and background.
> Shipping labels may appear but must have unreadable, blurred or nonsense text — no real brand names, no real logos, no readable addresses or phone numbers. No people's faces.

## Variation A — at pickup (sender side)
> All 16 tiles are taken at pickup from the sender: parcels on a shop counter, on a house doorstep with a green gate, on a tiled floor, in a small market stall, on a car boot, on an office desk, next to a motorbike's delivery box.

## Variation B — at delivery (recipient side)
> All 16 tiles are taken at delivery: parcels left at a front door, held out in a hand (hand only, no face), on a gate ledge, at an apartment entrance, on a marble step, by a boundary wall with a bell, on a guard's desk, inside a doorway.

## Variation C — on the bike / in transit
> All 16 tiles show parcels during delivery: strapped on a motorbike carrier, inside an open delivery top-box, stacked in a rider's bag, in a small van, at a sorting table in a small hub, a pile of labelled boxes on the floor.

## Variation D — damaged / problem parcels (for "failed" demos)
> All 16 tiles show parcels with visible but minor problems: crushed corner, torn tape, wet patch, opened flap, dented box, taped-over hole. Same realistic phone-photo style.

## Variation E — close-ups
> All 16 tiles are close-ups of parcels: tape seam, corner of a box, a blurred label, string-tied bundle, bubble-wrap mailer, stacked small boxes from the top.

---

## Licence note
Generated images are fine for our test data. Do not commit images that show real people, real brands or real addresses.
