(() => {
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;

  const compare = document.querySelector('[data-wp-compare]');
  if (compare) {
    const stage = compare.querySelector('.wp-compare__stage');
    const range = compare.querySelector('[data-wp-range]');
    const set = (v) => stage.style.setProperty('--pos', `${v}%`);
    let touched = false;
    range.addEventListener('input', () => { touched = true; set(range.value); });
    set(range.value);

    if (!reduce) {
      const from = 94;
      const to = Number(range.value);
      set(from);
      const start = performance.now() + 900;
      const length = 1700;
      const ease = (t) => 1 - Math.pow(1 - t, 4);
      const step = (now) => {
        if (touched) return;
        const t = Math.min(1, Math.max(0, (now - start) / length));
        const v = from + (to - from) * ease(t);
        set(v.toFixed(2));
        if (t < 1) requestAnimationFrame(step);
      };
      requestAnimationFrame(step);
    }
  }

  const rename = document.querySelector('[data-wp-rename]');
  if (rename) {
    const ext = rename.querySelector('[data-wp-ext]');
    const buttons = [...rename.querySelectorAll('[data-ext]')];
    const outs = [...rename.querySelectorAll('[data-out]')];
    buttons.forEach((b) => b.addEventListener('click', () => {
      const on = b.getAttribute('aria-pressed') !== 'true';
      const value = on ? b.dataset.ext : '';
      buttons.forEach((x) => x.setAttribute('aria-pressed', String(on && x === b)));
      ext.textContent = value || '.mpp';
      rename.classList.toggle('is-broken', Boolean(value));
      outs.forEach((o) => o.classList.toggle('is-shown', o.dataset.out === value));
    }));
  }
})();
