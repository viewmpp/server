(() => {
  const toc = document.querySelector('[data-lg-toc]');
  if (!toc) return;
  const links = [...toc.querySelectorAll('a[href^="#"]')];
  const byId = new Map(links.map((a) => [a.getAttribute('href').slice(1), a]));
  const heads = [...byId.keys()].map((id) => document.getElementById(id)).filter(Boolean);
  if (!heads.length) return;

  const scroller = document.querySelector('.main') || document.scrollingElement;
  let current = '';
  const mark = (id) => {
    if (id === current) return;
    current = id;
    links.forEach((a) => {
      if (a === byId.get(id)) a.setAttribute('aria-current', 'true');
      else a.removeAttribute('aria-current');
    });
  };

  let frame = 0;
  const update = () => {
    frame = 0;
    const atEnd = scroller.scrollTop + scroller.clientHeight >= scroller.scrollHeight - 4;
    if (atEnd) { mark(heads[heads.length - 1].id); return; }
    const top = scroller === document.scrollingElement ? 0 : scroller.getBoundingClientRect().top;
    const line = top + scroller.clientHeight * 0.33;
    let id = heads[0].id;
    heads.forEach((h) => { if (h.getBoundingClientRect().top <= line) id = h.id; });
    mark(id);
  };
  const target = scroller === document.scrollingElement ? window : scroller;
  target.addEventListener('scroll', () => { if (!frame) frame = requestAnimationFrame(update); }, { passive: true });
  window.addEventListener('resize', update);
  update();
})();
