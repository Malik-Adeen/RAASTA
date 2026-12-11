# Prompt for rider photos (ChatGPT image / Gemini)

Used on the rider details page and shown to the customer as "your rider" for verification.
One prompt gives a **3×3 grid of 9 riders**. Run it once (twice if some faces look off) and save the result in `Generated-Images/riders/`. `loadtest/fixtures/split-grids.ps1 -Size 3` cuts it into 9 photos.

---

> Create one square image laid out as an exact 3×3 grid of 9 separate ID-style portrait photos, tiles touching edge to edge, no borders, no gaps, no captions, no text, no watermark.
> Each tile is a head-and-shoulders photo of a different delivery rider from Pakistan (Islamabad / Rawalpindi), looking at the camera with a calm, friendly expression, like a staff ID or courier app profile photo.
> All nine wear the same plain uniform: an orange (#D93D04) zip jacket or polo with no logo and no lettering. Some may have a helmet held under the arm or pushed up on the head, a cap, or a reflective strap — keep it simple.
> Vary the people: ages 20 to 45, different face shapes, beards and clean-shaven, glasses on one or two, mostly men with two or three women wearing a headscarf (dupatta or hijab), different skin tones found in Pakistan.
> Plain light-grey background in every tile, soft even daylight, sharp focus on the face, realistic phone-camera quality, centred face at the same size in every tile.
> These are fictional people: do not make anyone resemble a real or famous person.

---

If the model adds names, logos or borders, reply: "Same again, no text, no logos, no borders, tiles touch edge to edge."

Seed rider names (match the order of the tiles, left to right, top to bottom):
1 Imran Qureshi · 2 Usman Tariq · 3 Hira Javed · 4 Faisal Mehmood · 5 Zainab Raza · 6 Kamran Akhtar · 7 Ali Haider · 8 Nadia Shah · 9 Saad Iqbal
(If a tile's look doesn't fit the name, e.g. tile 3 shows a man, just tell me and I'll swap names.)
