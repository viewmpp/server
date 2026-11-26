(() => {
  const box = document.querySelector('[data-copy-box]');
  if (box) {
    const button = box.querySelector('[data-copy]');
    const status = box.querySelector('[data-copy-status]');
    let timer = 0;
    const done = (text) => {
      status.textContent = text;
      box.classList.add('is-copied');
      clearTimeout(timer);
      timer = setTimeout(() => box.classList.remove('is-copied'), 1800);
    };
    button.addEventListener('click', async () => {
      const url = location.origin + button.dataset.copy;
      try {
        await navigator.clipboard.writeText(url);
        done('Link copied');
      } catch (e) {
        const field = document.createElement('textarea');
        field.value = url;
        field.setAttribute('readonly', '');
        field.style.position = 'fixed';
        field.style.opacity = '0';
        document.body.appendChild(field);
        field.select();
        const ok = document.execCommand && document.execCommand('copy');
        field.remove();
        done(ok ? 'Link copied' : url);
      }
    });
  }

  const panel = document.querySelector('[data-access]');
  if (panel) {
    const toggle = panel.querySelector('[data-access-toggle]');
    const note = panel.querySelector('[data-access-note]');
    const apply = () => {
      const open = toggle.checked;
      panel.classList.toggle('is-public', open);
      panel.classList.toggle('is-private', !open);
      note.textContent = open ? 'Anyone with the link can view' : 'The link no longer opens, for anyone';
    };
    toggle.addEventListener('change', apply);
    apply();
  }
})();
