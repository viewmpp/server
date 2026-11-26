(() => {
  const show = document.querySelector('[data-show]');
  if (!show) return;
  const track = show.querySelector('[data-track]');
  const slides = [...show.querySelectorAll('[data-slide]')];
  const pills = [...show.querySelectorAll('[data-go]')];
  const arrows = [...show.querySelectorAll('[data-step]')];
  if (!track || !slides.length) return;
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  let active = 0;
  show.classList.add('is-live');

  const offset = (i) => slides[i].offsetLeft - slides[0].offsetLeft;

  const mark = (i) => {
    active = i;
    slides.forEach((s, k) => s.classList.toggle('is-active', k === i));
    pills.forEach((p, k) => p.setAttribute('aria-pressed', String(k === i)));
    arrows.forEach((a) => {
      const step = +a.dataset.step;
      a.disabled = step < 0 ? i === 0 : i === slides.length - 1;
    });
  };

  const nearest = () => {
    const x = track.scrollLeft;
    let best = 0;
    slides.forEach((s, k) => { if (Math.abs(offset(k) - x) < Math.abs(offset(best) - x)) best = k; });
    const end = track.scrollWidth - track.clientWidth;
    if (x >= end - 4) best = slides.length - 1;
    return best;
  };

  const go = (i, smooth = true) => {
    const k = Math.max(0, Math.min(slides.length - 1, i));
    track.scrollTo({ left: offset(k), behavior: smooth && !reduce ? 'smooth' : 'instant' });
    mark(k);
  };

  let ticking = false;
  track.addEventListener('scroll', () => {
    if (ticking) return;
    ticking = true;
    requestAnimationFrame(() => { ticking = false; if (!dragging) mark(nearest()); });
  }, { passive: true });

  pills.forEach((p) => p.addEventListener('click', () => go(+p.dataset.go)));
  arrows.forEach((a) => a.addEventListener('click', () => go(active + +a.dataset.step)));

  let dragging = false;
  let moved = 0;
  let startX = 0;
  let startLeft = 0;
  track.addEventListener('pointerdown', (e) => {
    if (e.pointerType !== 'mouse' || e.button !== 0) return;
    dragging = true;
    moved = 0;
    startX = e.clientX;
    startLeft = track.scrollLeft;
    track.classList.add('is-dragging');
  });
  addEventListener('pointermove', (e) => {
    if (!dragging) return;
    const dx = e.clientX - startX;
    moved = Math.max(moved, Math.abs(dx));
    track.scrollLeft = startLeft - dx;
  });
  addEventListener('pointerup', (e) => {
    if (!dragging) return;
    dragging = false;
    track.classList.remove('is-dragging');
    const dx = e.clientX - startX;
    let target = nearest();
    if (Math.abs(dx) > 60 && target === active) target = active + (dx < 0 ? 1 : -1);
    go(target);
  });
  track.addEventListener('click', (e) => {
    if (moved > 6) { e.preventDefault(); e.stopPropagation(); moved = 0; }
  }, true);

  addEventListener('resize', () => go(active, false));
  mark(0);
})();
