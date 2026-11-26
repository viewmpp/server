(() => {
  const pass = document.querySelector('[data-acc-pass]');
  if (!pass || !window.matchMedia('(hover: hover) and (prefers-reduced-motion: no-preference)').matches) return;

  let frame = 0;
  pass.addEventListener('pointermove', (e) => {
    if (frame) return;
    frame = requestAnimationFrame(() => {
      frame = 0;
      const r = pass.getBoundingClientRect();
      pass.style.setProperty('--mx', `${((e.clientX - r.left) / r.width) * 100}%`);
      pass.style.setProperty('--my', `${((e.clientY - r.top) / r.height) * 100}%`);
    });
  });
  pass.addEventListener('pointerleave', () => {
    pass.style.removeProperty('--mx');
    pass.style.removeProperty('--my');
  });
})();
