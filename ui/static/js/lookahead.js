(() => {
  const master = document.querySelector('[data-la-master]');
  if (master) {
    const dataDate = 32;
    const labels = { 2: 'Next 2 weeks · 10 Apr - 23 Apr', 3: 'Next 3 weeks · 10 Apr - 30 Apr', 6: 'Next 6 weeks · 10 Apr - 21 May' };
    const rows = [...master.querySelectorAll('.la-rows li')].map((li) => ({
      li,
      s: parseFloat(li.style.getPropertyValue('--s')),
      d: parseFloat(li.style.getPropertyValue('--d')),
      phase: li.classList.contains('is-phase'),
      ms: li.classList.contains('is-ms'),
      out: li.classList.contains('is-done') || li.classList.contains('is-late'),
    }));
    const lens = master.querySelector('.la-lens');
    const label = master.querySelector('[data-la-label]');
    const count = master.querySelector('[data-la-count]');
    const buttons = [...master.querySelectorAll('[data-weeks]')];
    let weeks = 3;
    let touched = false;

    const apply = (w) => {
      weeks = w;
      const a = dataDate;
      const b = dataDate + w * 7;
      lens.style.setProperty('--b', String(b));
      label.textContent = labels[w];
      buttons.forEach((btn) => btn.setAttribute('aria-pressed', String(Number(btn.dataset.weeks) === w)));
      let n = 0;
      let phase = null;
      let phaseIn = false;
      const close = () => { if (phase) phase.li.classList.toggle('is-in', phaseIn); };
      rows.forEach((r) => {
        if (r.phase) { close(); phase = r; phaseIn = false; return; }
        const hit = !r.out && (r.ms ? r.s >= a && r.s < b : r.s < b && r.s + r.d > a);
        r.li.classList.toggle('is-in', hit);
        if (hit) { n += 1; phaseIn = true; }
      });
      close();
      count.textContent = String(n);
    };

    buttons.forEach((btn) => btn.addEventListener('click', () => { touched = true; apply(Number(btn.dataset.weeks)); }));
    apply(3);

    const calm = window.matchMedia('(prefers-reduced-motion: reduce)');
    if (!calm.matches && 'IntersectionObserver' in window) {
      const cycle = [3, 6, 2];
      let timer = 0;
      const tick = () => {
        if (touched) return;
        apply(cycle[(cycle.indexOf(weeks) + 1) % cycle.length]);
      };
      new IntersectionObserver((entries) => {
        entries.forEach((e) => {
          clearInterval(timer);
          if (e.isIntersecting && !touched) timer = setInterval(tick, 3600);
        });
      }, { threshold: 0.4 }).observe(master);
    }
  }

  const rules = document.querySelector('[data-la-rules]');
  if (rules) {
    const chart = rules.querySelector('.la-chart');
    const bars = [...rules.querySelectorAll('.la-chart__rows li')];
    const show = (kinds) => {
      chart.classList.toggle('is-focus', Boolean(kinds));
      bars.forEach((b) => b.classList.toggle('is-hl', Boolean(kinds) && kinds.includes(b.dataset.k)));
    };
    rules.querySelectorAll('[data-hl]').forEach((el) => {
      const kinds = el.dataset.hl.split(' ');
      el.addEventListener('mouseenter', () => show(kinds));
      el.addEventListener('mouseleave', () => show(null));
      el.addEventListener('focus', () => show(kinds));
      el.addEventListener('blur', () => show(null));
    });
  }

  const book = document.querySelector('[data-la-book]');
  if (book) {
    const tabs = [...book.querySelectorAll('[role="tab"]')];
    const select = (tab, focus) => {
      tabs.forEach((t) => {
        const on = t === tab;
        t.setAttribute('aria-selected', String(on));
        t.tabIndex = on ? 0 : -1;
        document.getElementById(t.getAttribute('aria-controls')).hidden = !on;
      });
      if (focus) tab.focus();
    };
    tabs.forEach((t, i) => {
      t.addEventListener('click', () => select(t, false));
      t.addEventListener('keydown', (e) => {
        if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft') return;
        e.preventDefault();
        select(tabs[(i + (e.key === 'ArrowRight' ? 1 : tabs.length - 1)) % tabs.length], true);
      });
    });
  }
})();
