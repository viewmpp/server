(() => {
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;

  const inspect = document.querySelector('[data-inspect]');
  if (inspect && 'IntersectionObserver' in window) {
    const sheet = inspect.querySelector('.xl-sheet');
    const view = inspect.querySelector('.xl-inspect__view');
    const ref = inspect.querySelector('[data-inspect-ref]');
    const name = inspect.querySelector('[data-inspect-name]');
    const items = [...inspect.querySelectorAll('.xl-col')];
    const letters = 'ABCDEFGHIJKLM';
    let current = null;

    const place = (cols, smooth) => {
      const head = sheet.querySelectorAll('.xl-letters th');
      const first = head[cols[0]];
      const last = head[cols[cols.length - 1]];
      const gutter = head[0].offsetWidth;
      const middle = (first.offsetLeft + last.offsetLeft + last.offsetWidth) / 2;
      const max = sheet.offsetWidth - view.clientWidth;
      const left = Math.max(0, Math.min(max, middle - gutter - (view.clientWidth - gutter) / 2));
      view.scrollTo({ left, behavior: smooth && !reduce ? 'smooth' : 'instant' });
    };

    const select = (item, smooth) => {
      if (item === current) return;
      current = item;
      items.forEach((i) => i.classList.toggle('is-active', i === item));
      const cols = item.dataset.col.split(' ').map(Number);
      sheet.querySelectorAll('.is-hl').forEach((c) => c.classList.remove('is-hl'));
      cols.forEach((n) => sheet.querySelectorAll(`tr > :nth-child(${n + 1})`).forEach((c) => c.classList.add('is-hl')));
      ref.textContent = `${letters[cols[0] - 1]}:${letters[cols[cols.length - 1] - 1]}`;
      name.textContent = item.dataset.name;
      place(cols, smooth);
    };

    inspect.classList.add('is-live');
    select(items[0], false);

    const watch = new IntersectionObserver((entries) => {
      entries.forEach((e) => { if (e.isIntersecting) select(e.target, true); });
    }, { rootMargin: '-45% 0px -50% 0px' });
    items.forEach((i) => watch.observe(i));

    addEventListener('resize', () => {
      if (current) place(current.dataset.col.split(' ').map(Number), false);
    });
  }

  const sorter = document.querySelector('[data-sorter]');
  if (sorter) {
    const list = sorter.querySelector('[data-sort-rows]');
    const note = sorter.querySelector('[data-sort-note]');
    const buttons = [...sorter.querySelectorAll('[data-sort]')];
    const notes = {
      plan: 'In plan order the indentation shows the shape of the plan.',
      finish: 'Sorted by Finish, the indentation stops meaning anything. The WBS column still says where each row came from.',
    };

    const byFinish = (a, b) => {
      if (a.dataset.finish !== b.dataset.finish) return a.dataset.finish < b.dataset.finish ? -1 : 1;
      return a.dataset.order - b.dataset.order;
    };

    const reorder = (mode) => {
      const rows = [...list.children];
      const before = new Map(rows.map((r) => [r, r.getBoundingClientRect().top]));
      rows.sort(mode === 'finish' ? byFinish : (a, b) => a.dataset.order - b.dataset.order);
      rows.forEach((r) => list.appendChild(r));
      if (reduce) return;
      rows.forEach((r) => {
        const shift = before.get(r) - r.getBoundingClientRect().top;
        r.style.transition = 'none';
        r.style.transform = shift ? `translate3d(0, ${shift}px, 0)` : '';
        r.style.zIndex = shift < 0 ? '2' : '1';
      });
      void list.offsetHeight;
      rows.forEach((r, i) => {
        r.style.transition = `transform .8s cubic-bezier(.16, 1, .3, 1) ${i * 24}ms`;
        r.style.transform = '';
      });
    };

    buttons.forEach((btn) => btn.addEventListener('click', () => {
      if (btn.getAttribute('aria-pressed') === 'true') return;
      const mode = btn.dataset.sort;
      buttons.forEach((b) => b.setAttribute('aria-pressed', String(b === btn)));
      sorter.classList.toggle('is-sorted', mode === 'finish');
      note.textContent = notes[mode];
      reorder(mode);
    }));
  }
})();
