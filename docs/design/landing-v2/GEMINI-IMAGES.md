# Images to generate with Gemini — landing page v2 (2026-12-12)

Mock: https://claude.ai/artifact/ECBMVZN55zrkgiqjgFasJ9 (files in this folder).
Everything else on the page (3D ring, chip, product window, sign-in wall) is code, so it stays sharp,
light and editable. Images are only used where a picture beats code.

## How to make them

1. Open one Gemini chat and paste **Prompt A** with the first object. Regenerate until you like the style.
2. In the **same chat**, send only the next object line plus "Same style, lighting, background and camera as the
   previous image." Gemini keeps the look consistent within a chat.
3. Download each as PNG at the largest size offered. Name it exactly as listed (`role-backend.png`, …) and put it
   in `docs/design/landing-v2/img/` (or send them in chat). I convert them to WebP (≤150 KB each) for the site.
4. Reject any image with text, logos, people, green PCBs or a busy background.

## 1. Role cards (12 images, aspect 5:4) — the "Search by role" carousel

**Prompt A (style, paste once with the first object):**

> Studio 3D render of {OBJECT}. Matte charcoal-black ceramic and brushed graphite materials with a few glowing
> orange (#FF7438) accents. Soft key light from the top left, warm orange rim light from behind, gentle
> reflections. The object floats in the centre with lots of empty space around it, slightly tilted at a
> three-quarter angle. Plain, near-black background (#101012) with a soft orange glow on the floor under
> the object. Minimal, premium, calm. No text, no letters, no numbers, no logos, no people. Aspect ratio 5:4.

| File | {OBJECT} |
|---|---|
| `role-backend.png` | a stack of three thin server blades with tiny glowing status lights |
| `role-firmware.png` | a small microcontroller board with pin headers and one glowing chip in the middle |
| `role-data.png` | a cluster of polished spheres joined by thin rods like a network graph, one sphere glowing |
| `role-vlsi.png` | a silicon wafer on a stand showing a grid of tiny dies, one die glowing orange |
| `role-frontend.png` | a floating browser window made of frosted glass with simple layout blocks inside |
| `role-mobile.png` | a smartphone standing at an angle, its screen showing abstract stacked cards |
| `role-analog.png` | a glowing sine wave shaped like a neon tube hovering over a small circuit board |
| `role-devops.png` | an infinity loop made of a smooth copper pipe with light flowing through it |
| `role-hardware.png` | a matte black circuit board with copper traces and a few components, traces glowing orange |
| `role-qa.png` | a magnifying glass resting on a card with three tick marks |
| `role-intern.png` | a graduation cap resting on a closed laptop |
| `role-fresher.png` | a small seedling made of copper wire growing out of a chip, with a glowing orange bud |

## 2. Social share background (1 image, aspect 16:9) — used for link previews (Open Graph)

> Studio 3D render of a gentle arc of floating rounded rectangular cards, like job cards, made of matte
> charcoal-black ceramic with thin orange (#FF7438) edges, receding into depth from left to right. Soft
> orange glow under the arc, near-black background (#101012), lots of empty space on the left third.
> Cards are blank: no text, no letters, no logos, no people. Aspect ratio 16:9.

File: `og-plate.png`. The words ("Tech jobs, straight from the source." and the wordmark) are added in code on the
left third, so the text is crisp and always correct. Final size 1200×630.

## Not using Gemini for

- People photos or testimonials: AI faces look fake, and we have no real quotes to show.
- Company logos or real screenshots of employers' sites.
- The hero, the 3D chip and the sign-in wall: these move and react to the mouse, so they stay code.
