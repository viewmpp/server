(() => {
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
