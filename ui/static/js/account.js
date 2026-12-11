(() => {
  const pass = document.querySelector('[data-acc-pass]');
  if (pass && window.matchMedia('(hover: hover) and (prefers-reduced-motion: no-preference)').matches) {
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
  }

  const pending = document.querySelector('[data-checkout-pending]');
  if (!pending) return;

  let tries = 0;
  const poll = () => {
    if (tries >= 15) return;
    tries++;
    fetch('/api/v1/me', { headers: { 'X-Requested-With': 'viewmpp' }, cache: 'no-store' })
      .then((res) => (res.ok ? res.json() : null))
      .then((me) => {
        if (me && me.pro) {
          window.location.reload();
          return;
        }
        setTimeout(poll, 2000);
      })
      .catch(() => {
        setTimeout(poll, 2500);
      });
  };
  setTimeout(poll, 1500);
})();
