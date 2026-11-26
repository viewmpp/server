(() => {
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const ns = 'http://www.w3.org/2000/svg';

  const hero = document.querySelector('[data-xr-hero]');
  if (hero) {
    const body = hero.querySelector('.xr-file__body');
    const svg = hero.querySelector('[data-xr-arcs]');
    const links = [...hero.querySelectorAll('.xr-pred[data-link]')];
    let index = 0;
    let visible = true;
    let timer = 0;

    const clear = () => {
      hero.querySelectorAll('.is-lit, .is-pred-lit').forEach((n) => n.classList.remove('is-lit', 'is-pred-lit'));
      hero.querySelectorAll('.is-hit, .is-hit-p').forEach((n) => n.classList.remove('is-hit', 'is-hit-p'));
      while (svg.firstChild) svg.removeChild(svg.firstChild);
    };

    const arc = (from, to, cls) => {
      const box = body.getBoundingClientRect();
      const a = from.getBoundingClientRect();
      const b = to.getBoundingClientRect();
      const x1 = a.left - box.left - 2;
      const y1 = a.top - box.top + a.height / 2;
      const x2 = b.left - box.left - 2;
      const y2 = b.top - box.top + b.height / 2;
      const bend = Math.min(x1, x2) - 18 - Math.abs(y1 - y2) * 0.08;
      const path = document.createElementNS(ns, 'path');
      path.setAttribute('d', `M${x1} ${y1} C${bend} ${y1}, ${bend} ${y2}, ${x2} ${y2}`);
      path.setAttribute('class', cls);
      const dot = document.createElementNS(ns, 'circle');
      dot.setAttribute('cx', x2);
      dot.setAttribute('cy', y2);
      dot.setAttribute('r', 2.5);
      dot.setAttribute('class', cls);
      svg.append(path, dot);
    };

    const show = () => {
      clear();
      const row = links[index % links.length];
      const [succ, pred] = row.dataset.link.split('-');
      const ids = row.querySelectorAll('.xr-id');
      const succRow = hero.querySelector(`.xr-task[data-task="${succ}"]`);
      const predRow = hero.querySelector(`.xr-task[data-task="${pred}"]`);
      row.classList.add('is-lit');
      if (succRow) { succRow.classList.add('is-lit'); succRow.querySelector('.xr-id').classList.add('is-hit'); }
      if (predRow) { predRow.classList.add('is-pred-lit'); predRow.querySelector('.xr-id').classList.add('is-hit-p'); }
      ids[0].classList.add('is-hit');
      ids[1].classList.add('is-hit-p');
      if (succRow) arc(ids[0], succRow.querySelector('.xr-id'), 'is-succ');
      if (predRow) arc(ids[1], predRow.querySelector('.xr-id'), 'is-pred');
    };

    const loop = () => {
      clearTimeout(timer);
      if (!visible || document.hidden) return;
      show();
      index += 1;
      timer = setTimeout(loop, 2600);
    };

    if (reduce) show();
    else {
      if ('IntersectionObserver' in window) {
        new IntersectionObserver((entries) => {
          const was = visible;
          visible = entries[0].isIntersecting;
          if (visible && !was) loop();
        }).observe(hero);
      }
      document.addEventListener('visibilitychange', () => { if (!document.hidden) loop(); });
      setTimeout(loop, 1200);
    }
    addEventListener('resize', () => { if (svg.firstChild) { index = Math.max(0, index - 1); show(); index += 1; } });
  }

  const chain = document.querySelector('[data-xr-chain]');
  if (chain) {
    const route = [['2106', '2105'], ['2105', '2104'], ['2104', '2103'], ['2103', '2102']];
    const names = {};
    chain.querySelectorAll('.xr-task[data-task]').forEach((r) => {
      const cells = r.querySelectorAll('span');
      names[r.dataset.task] = `${cells[2].textContent} ${cells[3].textContent}`;
    });
    const count = chain.querySelector('[data-xr-lookups]');
    const log = chain.querySelector('[data-xr-log]');
    const step = chain.querySelector('[data-xr-step]');
    const reset = chain.querySelector('[data-xr-reset]');
    const start = log.textContent;
    let n = 0;

    const mark = () => {
      chain.querySelectorAll('.is-lit, .is-pred-lit').forEach((x) => x.classList.remove('is-lit', 'is-pred-lit'));
      chain.querySelectorAll('.is-hit, .is-hit-p').forEach((x) => x.classList.remove('is-hit', 'is-hit-p'));
    };

    step.addEventListener('click', () => {
      if (n >= route.length * 2) return;
      const [succ, pred] = route[Math.floor(n / 2)];
      mark();
      if (n % 2 === 0) {
        const row = chain.querySelector(`.xr-pred[data-link="${succ}-${pred}"]`);
        row.classList.add('is-lit');
        const ids = row.querySelectorAll('.xr-id');
        ids[0].classList.add('is-hit');
        ids[1].classList.add('is-hit-p');
        log.textContent = `Lookup ${n + 1}: in TASKPRED, the row with task_id ${succ} gives pred_task_id ${pred}.`;
      } else {
        const row = chain.querySelector(`.xr-task[data-task="${pred}"]`);
        row.classList.add('is-pred-lit');
        row.querySelector('.xr-id').classList.add('is-hit-p');
        log.textContent = `Lookup ${n + 1}: in TASK, ${pred} is ${names[pred]}.`;
      }
      n += 1;
      count.textContent = String(n);
      if (n === route.length * 2) {
        log.textContent += ' Four links back, eight lookups. The chart below shows the same chain at a glance.';
        step.disabled = true;
        reset.hidden = false;
      }
    });

    reset.addEventListener('click', () => {
      n = 0;
      mark();
      count.textContent = '0';
      log.textContent = start;
      step.disabled = false;
      reset.hidden = true;
      step.focus();
    });
  }
})();
