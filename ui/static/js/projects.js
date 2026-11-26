(() => {
  const seedOf = (text) => {
    let h = 2166136261;
    for (let i = 0; i < text.length; i += 1) {
      h ^= text.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return h >>> 0;
  };
  const rng = (seed) => () => {
    seed = (seed + 0x6d2b79f5) >>> 0;
    let t = seed;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };

  document.querySelectorAll('[data-pj-cover]').forEach((cover) => {
    const name = cover.dataset.pjCover || '';
    const ext = /\.([a-z0-9]{2,4})$/i.exec(name);
    const badge = cover.querySelector('[data-pj-ext]');
    if (ext && badge) badge.textContent = `.${ext[1].toLowerCase()}`;

    const box = cover.querySelector('.pj-cover__bars');
    const next = rng(seedOf(name));
    const rows = 5 + Math.floor(next() * 2);
    let x = next() * 0.12;
    for (let r = 0; r < rows; r += 1) {
      const bar = document.createElement('i');
      const top = (r / (rows - 1)) * 82;
      bar.style.setProperty('--d', String(r));
      if (r === 0) {
        bar.className = 'is-sum';
        bar.style.cssText += `left:${(x * 100).toFixed(1)}%;top:${top + 2}%;width:${(55 + next() * 30).toFixed(1)}%`;
        box.appendChild(bar);
        continue;
      }
      if (next() < 0.16) {
        bar.className = 'is-ms';
        bar.style.cssText += `left:${(Math.min(x, 0.92) * 100).toFixed(1)}%;top:${top}%`;
        box.appendChild(bar);
        x += 0.04;
        continue;
      }
      const w = 0.14 + next() * 0.3;
      const left = Math.min(x, 0.98 - w);
      bar.style.cssText += `left:${(left * 100).toFixed(1)}%;top:${top}%;width:${(w * 100).toFixed(1)}%;opacity:${(0.55 + next() * 0.45).toFixed(2)}`;
      x = left + w * (0.45 + next() * 0.5);
      box.appendChild(bar);
    }
  });

  const tools = document.querySelector('[data-pj-tools]');
  const grid = document.querySelector('[data-pj-grid]');
  if (!tools || !grid) return;
  const cards = [...grid.children];
  if (cards.length <= 6) return;
  tools.hidden = false;
  const input = tools.querySelector('[data-pj-search]');
  const none = document.querySelector('[data-pj-none]');
  input.addEventListener('input', () => {
    const q = input.value.trim().toLowerCase();
    let shown = 0;
    cards.forEach((card) => {
      const hit = !q || (card.dataset.name || '').toLowerCase().includes(q);
      card.hidden = !hit;
      if (hit) shown += 1;
    });
    if (none) none.hidden = shown > 0;
  });
})();
