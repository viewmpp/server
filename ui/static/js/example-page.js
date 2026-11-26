(() => {
  const buttons = [...document.querySelectorAll('[data-tour]')];
  if (!buttons.length) return;
  const app = document.getElementById('app');
  const reset = document.querySelector('[data-tour-reset]');
  const range = document.getElementById('scale-range');
  const search = document.getElementById('search');
  const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const initialScale = range ? range.value : null;

  const fire = (el, type) => el.dispatchEvent(new Event(type, { bubbles: true }));
  const filter = (name) => {
    const item = document.querySelector(`[data-filter="${name}"]`);
    if (item) item.click();
  };
  const find = (text) => {
    if (!search) return;
    search.value = text;
    fire(search, 'input');
  };
  const zoom = (value) => {
    if (!range || value == null) return;
    range.value = value;
    fire(range, 'input');
  };

  const clear = () => {
    filter('all');
    find('');
    zoom(initialScale);
  };

  const mark = (active) => {
    buttons.forEach((b) => {
      const on = b === active;
      b.setAttribute('aria-pressed', String(on));
      const chapter = b.closest('.xs-chapter');
      if (chapter) chapter.classList.toggle('is-active', on);
    });
    if (reset) reset.classList.toggle('is-hidden', !active);
  };

  const run = (action) => {
    const [kind, value] = action.split(':');
    clear();
    if (kind === 'filter') filter(value);
    if (kind === 'search') find(value);
    if (kind === 'scale') zoom(value);
  };

  buttons.forEach((b) => {
    b.setAttribute('aria-pressed', 'false');
    b.addEventListener('click', () => {
      if (b.getAttribute('aria-pressed') === 'true') { clear(); mark(null); return; }
      run(b.dataset.tour);
      mark(b);
      if (app) app.scrollIntoView({ behavior: reduce ? 'instant' : 'smooth', block: 'start' });
    });
  });

  if (reset) {
    reset.querySelector('button').addEventListener('click', () => { clear(); mark(null); });
  }
})();
