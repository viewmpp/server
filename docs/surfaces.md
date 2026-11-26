Surfaces, fields and focus
==========================

The materials of the new design and the rules for form controls. Motion is in
[motion.md](motion.md).

Two layers
----------

Following Apple's Liquid Glass guidance: content sits in one layer, and the
controls that act on it float above in a glass layer.

- **Content layer:** the plan, cards, tables, prose. Solid surfaces
  (`--home-surface`, `--bg-secondary`). Never glass.
- **Glass layer:** navigation and sheets that hold a task: the sidebar and the
  sign-in card. Nothing else. Glass never sits on glass.

Glass works only when something is behind it. The sign-in pages put the product
there: a Gantt chart (`auth-plan-light.webp` / `-dark.webp`, 1570 x 1000), so the
card picks up the green and red of the bars through its blur.

The chart must look exactly like the viewer, so it is drawn by the viewer: a
plan written for the purpose is fed to `/example/...` in place of the example
data, rendered at week scale with the task table hidden, and captured. Bars,
colours, percentage labels, summary bars, milestones and links are therefore the
UI's own. Only the plan is designed:

- three phases, each a cascade, plus one long-lead task, so all four sides around
  the card carry something;
- one critical chain running through the middle phases to handover, the rest of
  the work on time;
- realistic progress (phase totals are weighted by duration), dates in the
  future so nothing shows as overdue, no today line;
- tasks spaced so every link is a clean step, never a loop.

The capture is flattened onto the page background colour (`#f8f8f8` light,
`#101113` dark) with a 1.6 px blur baked in, which keeps each file near 12 KB.

The background behind a glass sheet
-----------------------------------

The background must never compete with the sheet in front of it.

- **Depth of field:** the chart image has a 1.8 px blur baked into the file, not
  applied in CSS, so moving it costs nothing.
- **Dimmed:** the chart sits at 34 % opacity in light, 36 % in dark.
- **A clear zone:** a radial mask keeps the chart at 12-16 % strength within
  about 290 px of the card's centre, full strength in a ring around it, and gone
  at the edges. The bars never run up to the card's edge at full strength.
- **A defined edge:** the card has a 1 px outline shadow and a rim that never
  fades to nothing, so its silhouette reads against any part of the chart.

Centring
--------

Like the home page, the sign-in card and its background are centred on the
window, not on the area right of the sidebar: `--scene-x` is
`50% - var(--side-w) / 2`, and the card is shifted left by half the sidebar
width. The shift is capped so the card keeps 24 px clear of the sidebar on
narrow screens.

Following the pointer
---------------------

The background drifts towards the mouse, the way premium landing pages do.

- Up to 22 px across and 14 px down at full reach; a soft green glow behind the
  card moves 1.6 times as far, which reads as depth.
- Each frame closes 5.5 % of the remaining distance, corrected for frame rate,
  so it glides at 60 Hz and 120 Hz alike and settles in about a second. The loop
  stops once it has settled.
- The sheen on the card slides along its top edge with the pointer, like light
  catching the glass.
- Only with a mouse (`hover: hover` and `pointer: fine`) and only without reduced
  motion. On touch screens the chart drifts slowly on its own (44 s) instead.
- When the pointer leaves the window everything glides back to centre.

The glass material
------------------

From `ui/static/css/auth.css`, `.auth-page__body`:

| Property | Light | Dark |
|---|---|---|
| Tint | white 62 % fading to 46 % | graphite 74 % fading to 62 % |
| Backdrop | `blur(24px) saturate(2)` | the same |
| Rim | a 1 px gradient edge, bright at the top-left and bottom-right corners, gone in the middle | the same at lower strength |
| Sheen | a soft radial highlight from the top-left corner | very faint |
| Depth | three shadows: 1 px contact, a 32 px lift and a 100 px ambient | darker and longer |

- Text on glass is regular weight or heavier and at least 12.5 px. Body copy
  uses `--secondary`, never lighter.
- Corner radius 28 px on desktop, 24 px on phones. Controls inside a control are
  concentric: inner radius = outer radius minus the gap. The password button sits
  2 px inside a 12 px field, so it has a 10 px radius.

Accessibility
-------------

- `prefers-reduced-transparency: reduce`: the background plan is removed and the
  card becomes a solid surface.
- `prefers-contrast: more`: solid card with a 1 px outline, stronger field
  borders.
- `prefers-reduced-motion: reduce`: the background stops drifting.

Fields
------

Labels sit above the field, never inside it, and a placeholder never stands in
for a label (Clay, *Form Design Principles*).

| State | Look |
|---|---|
| Rest | 48 px tall, 12 px radius, translucent fill, 1 px hairline border |
| Hover | the border darkens |
| Focus | the border turns `--main`, the fill goes solid and a 4 px halo of `--main` at 20 % grows around the field |
| Invalid | the border turns `--error`; on focus the halo is red |
| Autofilled | the browser's yellow or blue fill is replaced by the field's own colour |

- Font size is 16 px so phones do not zoom in on focus.
- Errors sit right under their field with an icon, in 500 weight. A form-wide
  error (wrong password) is a tinted callout above the fields.
- The password field has an eye button inside it, 44 px square for touch. It
  never shows text in place of the icon.

Focus
-----

- Never an outline with a gap around a field. That ring with an offset is what
  made the old forms look dated.
- Fields: border colour plus halo, as above, on any focus.
- Buttons: a 4 px halo of `--main` at 38 %, shown for keyboard focus only
  (`:focus-visible`).
- Links: a 2 px outline 2 px out, rounded, keyboard only.
- Mouse clicks never draw a ring.

Buttons
-------

The primary button is a gradient from 16 % lighter than `--action-bg` down to
it, with a light inner top edge, a dark 1 px border and a soft shadow tinted
with the button's own colour. Hover lifts it 1 px and brightens it 7 %; a press
scales it to 98.5 % in 80 ms.

The badge
---------

The sign-in card opens with the brand mark in a 52 px rounded square: a green
radial gradient, an inner highlight on top and a coloured shadow, like an app
icon. It links home and settles in with a spring when the card appears.
