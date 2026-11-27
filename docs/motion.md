Motion
======

How pages in the new design move. Every page that moves to the new design
follows this; nothing here needs page-specific CSS. Surfaces, fields and focus
are in [surfaces.md](surfaces.md).

The rule in one line
--------------------

The first screen assembles once, in reading order, in under a second. Below it,
each block appears as it scrolls into view, once. After that nothing moves on
its own: motion only answers the user (hover, focus, press, an error).

Shared timing
-------------

| Token | Value | Use |
|---|---|---|
| `--ease-out` | `cubic-bezier(.16, 1, .3, 1)` | every entrance and reveal: fast start, long soft landing |
| `--ease-spring` | `cubic-bezier(.34, 1.4, .64, 1)` | small UI pieces that settle with a slight overshoot (an icon swap, the badge) |

Never use a linear or `ease-in` curve for something arriving on screen.

First screen
------------

Mark each block of the first screen with `data-rise="N"`, where `N` is its place
in the reading order. The layer in `ui/static/css/home.css` does the rest.

```html
<div class="home-topline" data-rise>...</div>
<p class="home-eyebrow" data-rise="1">...</p>
<h1 data-rise="2">...</h1>
<p class="lead" data-rise="3">...</p>
<div class="drop" data-rise="4" data-rise-visual>...</div>
<p class="home-privacy" data-rise="5">...</p>
```

- Order: top line or logo, eyebrow, h1, lead, the main action, then the secondary
  action, the picture or cards, and small print last.
- Each step is 60 ms (`--rise-step`); `data-rise` without a value is step 0.
  Steps go up to 7. If a page needs more, group blocks instead: the whole first
  screen should be in place in about one second.
- A block rises 10 px, comes out of a 6 px blur and fades in over 0.72 s.
- Large pictures, cards, the drop zone and the sign-in card add
  `data-rise-visual`: 18 px, 0.9 s, no blur. Blurring a big surface looks
  smeared and costs frames.

Scrolling into view
-------------------

Below the first screen, mark blocks with `data-appear`. `ui/static/js/motion.js`
watches them and plays the reveal once, when 12 % of the block is on screen.

| Value | What it does | Use it for |
|---|---|---|
| `data-appear` | rises 28 px out of an 8 px blur, 0.95 s | section heads, paragraphs, a FAQ list, a note |
| `data-appear="card"` | rises 44 px from 96.5 % scale, 1.05 s, no blur | cards, steps, table wrappers, anything with a surface |
| `data-appear="chapter"` | draws the chapter's top rule from the left over 1.3 s, then the heading and the body rise 120 ms apart | `.home-chapter` blocks |

- Blocks that arrive together are staggered 80 ms apart in reading order, at most
  five steps. A grid row therefore fills left to right without any per-item
  markup.
- Blocks already on screen at load wait 280 ms, so they follow the first-screen
  sequence instead of racing it.
- Mark blocks, not words or list items inside a block. One card is one block.
- Do not put `data-appear` on an element that already has `data-rise`.
- `<p class="prose__answer">` gets `data-appear` from the script, so the page's
  search answer keeps its exact markup. Never add attributes to
  `<section class="prose">` or `<p class="prose__answer">` by hand: the tests read
  that markup literally. Wrap it in a `<div>` if it needs `data-rise`.
- `data-reveal` is a different, older attribute: the collapsible forms on the
  account page. Do not reuse that name.

How it fails safely
-------------------

- The head script adds `.motion` to `<html>` only when the browser has
  IntersectionObserver and the user has not asked for reduced motion. Without
  `.motion` nothing is hidden.
- If `motion.js` has not run 2.5 s after load, the head script removes `.motion`
  and everything shows.
- In print everything is visible.
- Every entrance fills `backwards`, never `both` or `forwards`, so hover
  transforms keep working once a block has arrived.

What does not move
------------------

- The viewer and other working screens. A tool opens instantly.
- A page re-rendered with a form error. `main:has([aria-invalid="true"])`
  switches the entrance off, so a failed sign-in does not replay the whole page.
- Nothing parallaxes, nothing tilts, nothing is pinned to the scroll, and nothing
  moves again when you scroll back up.

Answering the user
------------------

| Moment | Motion |
|---|---|
| Field gets focus | border turns accent and a 4 px soft halo grows, 0.35 s (see surfaces.md) |
| Error text appears (`.field__error`) | slides down 4 px and fades in, 0.32 s |
| Field is invalid | a short shake, ±3 px, 0.38 s |
| A hint is shown (`data-note`, unhidden) | same as the error text |
| Password shown or hidden | the eye icon swaps with a blur and a spring scale |
| Linked card | lifts 2 px on hover, settles on press |
| Arrow link | the arrow moves 2 px towards where it points |
| Primary button | lifts 1 px and brightens on hover, presses to 98.5 % on click; a spinner while the form sends (`data-busy`) |
| Glow card (`data-glow`) | a soft light follows the pointer with a short lag and fades out when it leaves; on the Mac page the grid lines open up around it. Mouse only, never on touch, off with reduced motion |

`data-glow` is a seasoning, not a default. It sits on the Mac page's stage and
on the "Convert it here" card of the two converter pages, and nowhere else.
Add it to one card on a new page at most, and never to two neighbouring cards.
`data-glow-rest="0.78 0.3"` sets where the light rests (fractions of the card);
`--glow-size` and `--glow-color` tune it per card.

Reduced motion
--------------

With `prefers-reduced-motion: reduce` nothing animates, nothing is hidden and
everything is visible at once. Keep new motion inside
`@media (prefers-reduced-motion: no-preference)`.

Moving an old page to the new design
------------------------------------

1. Give `main` the `home` class so the page takes the new tokens and the motion
   layer.
2. Add `data-rise` to the blocks of the first screen, in reading order.
3. Add `data-appear` to the blocks below it: heads plain, surfaces `card`,
   chapters `chapter`.
4. Delete any page-specific `animation:` rules the old page had.
5. Check it at 1440 and 390, scrolled to the bottom (no block may stay hidden),
   with reduced motion, and after a form error if the page has a form.
