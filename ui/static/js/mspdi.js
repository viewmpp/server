(() => {
  const lab = document.querySelector('[data-ms-lab]');
  if (!lab) return;

  const tabs = [...lab.querySelectorAll('[role="tab"]')];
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
      const next = tabs[(i + (e.key === 'ArrowRight' ? 1 : tabs.length - 1)) % tabs.length];
      select(next, true);
    });
  });

  const duration = lab.querySelector('[data-ms-duration]');
  if (duration) {
    const raw = duration.querySelector('[data-dur-raw]');
    const days = duration.querySelector('[data-dur-days]');
    const note = duration.querySelector('[data-dur-note]');
    const chips = [...duration.querySelectorAll('[data-dur]')];
    const minutesPerDay = 480;
    const show = (chip) => {
      chips.forEach((c) => c.setAttribute('aria-pressed', String(c === chip)));
      const value = chip.dataset.dur;
      const m = /^PT(\d+)H(\d+)M(\d+)S$/.exec(value);
      const hours = m ? Number(m[1]) + Number(m[2]) / 60 + Number(m[3]) / 3600 : 0;
      raw.textContent = value;
      if (hours === 0) {
        days.textContent = 'A milestone';
        note.textContent = `Zero hours: a point in time, not a stretch of work. ${chip.dataset.task}.`;
        return;
      }
      const d = (hours * 60) / minutesPerDay;
      days.textContent = `${Number.isInteger(d) ? d : d.toFixed(1)} working days`;
      note.textContent = `${hours} hours, at ${minutesPerDay} minutes a day. ${chip.dataset.task}.`;
    };
    chips.forEach((c) => c.addEventListener('click', () => show(c)));
  }

  const chase = lab.querySelector('[data-ms-chase]');
  if (chase) {
    const route = [
      { uid: 19, name: 'Bespoke joinery ordered', preds: [13, 18] },
      { uid: 13, name: 'Joinery details - tea point and reception', preds: [10] },
      { uid: 10, name: 'Partition and ceiling drawings', preds: [5] },
      { uid: 5, name: 'Client sign-off on layout', preds: [4] },
      { uid: 4, name: 'Test fits and space plan', preds: [3] },
      { uid: 3, name: 'Measured survey of existing floor', preds: [2] },
      { uid: 2, name: 'Agreement for lease signed', preds: [] },
    ];
    const nameEl = chase.querySelector('[data-chase-name]');
    const linkEl = chase.querySelector('[data-chase-link]');
    const noteEl = chase.querySelector('[data-chase-note]');
    const step = chase.querySelector('[data-chase-step]');
    const reset = chase.querySelector('[data-chase-reset]');
    const count = chase.querySelector('[data-chase-count]');
    const mark = chase.querySelector('[data-map-mark]');
    const tag = (n, v, cls) => `<span class="t">&lt;${n}&gt;</span><span class="${cls}">${v}</span><span class="t">&lt;/${n}&gt;</span>`;
    let at = 0;

    const render = () => {
      const t = route[at];
      nameEl.innerHTML = `${tag('UID', t.uid, 'n')} ${t.name}`;
      linkEl.innerHTML = t.preds.length ? t.preds.map((p) => tag('PredecessorUID', p, 'n')).join(' ') : '<span class="p">no &lt;PredecessorLink&gt;</span>';
      mark.style.top = `${4 + ((t.uid - 1) / 61) * 88}%`;
      count.textContent = String(at);
      if (at === 0) noteEl.textContent = 'Task 19 of 62. It waits for 13 and 18, written as numbers, not names.';
      else if (!t.preds.length) noteEl.textContent = `Task ${t.uid}: no predecessor. ${at} jumps to reach the start of one chain, and task 18 is still waiting to be looked up.`;
      else noteEl.textContent = `Task ${t.uid} of 62, found by searching the file for UID ${t.uid}. It waits for ${t.preds.join(' and ')}.`;
      const next = route[at + 1];
      step.textContent = next ? `Jump to UID ${next.uid}` : 'Start of the chain';
      step.disabled = !next;
      reset.hidden = at === 0;
    };

    step.addEventListener('click', () => { if (at < route.length - 1) { at += 1; render(); } });
    reset.addEventListener('click', () => { at = 0; render(); step.focus(); });
    render();
  }

  const treePane = lab.querySelector('[data-ms-tree]');
  if (treePane) {
    const tree = treePane.querySelector('[data-tree]');
    const toggle = treePane.querySelector('[data-tree-toggle]');
    toggle.addEventListener('click', () => {
      const on = !tree.classList.contains('is-tree');
      tree.classList.toggle('is-tree', on);
      toggle.setAttribute('aria-pressed', String(on));
      toggle.textContent = on ? 'Show it flat again' : 'Rebuild the tree';
    });
  }
})();
