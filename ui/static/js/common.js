(function () {
  'use strict';

  window.MppText = {
    tooLarge:   function (mb) { return 'File is larger than ' + mb + ' MB'; },
    serverSaid: function (status) { return 'server replied ' + status; }
  };

  function refusal(response) {
    var fallback = window.MppText.serverSaid(response.status);

    return response.json().then(function (message) {
      return typeof message === 'string' && message ? message : fallback;
    }, function () {
      return fallback;
    }).then(function (message) {
      var error = new Error(message);
      error.status = response.status;
      error.pro = response.headers.get('X-Pro-Required') || '';
      throw error;
    });
  }

  window.MppRefusal = refusal;

  var app = document.getElementById('app');
  window.MppPlan = { pro: !!(app && app.dataset.pro) };

  window.MppOffer = (function () {
    var dialog = document.getElementById('pro-offer');
    var COPY = {
      pdf_large: {
        title: 'A3 and Tabloid are part of Pro',
        text: 'Bigger sheets fit more of the plan on each page, and Pro PDFs leave the viewmpp.com mark off the footer. A4 and Letter stay free.'
      },
      lookahead: {
        title: 'The lookahead export is part of Pro',
        text: 'Download the coming weeks as a workbook to hand round at the site meeting. The lookahead on screen stays free, and so does the full plan in Excel.'
      },
      compare: {
        title: 'The change report is part of Pro',
        text: 'Download every change as an Excel workbook to send on: what was added, removed and edited, what moved and by how much, and how the critical path changed.'
      },
      report: {
        title: 'Your Excel report',
        text: 'Pro includes the full timeline, past due tasks, milestones and a project summary in one workbook.'
      }
    };

    var pending = null;
    var checkoutOpened = false;
    var signIn = app && app.querySelector('.bar__signin');
    var pdfDialog = document.getElementById('pdf-export');

    function cancel() {
      if (!pending) { return; }
      clearTimeout(pending.timer);
      if (pending.request) { pending.request.abort(); }
      if (pending.note) { pending.note.classList.add('is-hidden'); }
      pending = null;
    }

    function schedule(attempt) {
      if (pending !== attempt || document.hidden || attempt.request) { return; }
      clearTimeout(attempt.timer);
      if (attempt.tries < 8) {
        attempt.timer = setTimeout(check, 2000);
      } else if (attempt.fromViewer) {
        cancel();
      } else {
        attempt.message.textContent = 'Pro is not confirmed yet. If you paid, check again here.';
      }
    }

    async function check() {
      var attempt = pending;
      if (!attempt || attempt.request || document.hidden || (attempt.owner && !attempt.owner.open)) { return; }
      clearTimeout(attempt.timer);
      attempt.tries++;
      attempt.request = new AbortController();
      if (attempt.button) { attempt.button.disabled = true; }
      var timeout = setTimeout(function () { attempt.request.abort(); }, 6000);
      var me;
      try {
        var response = await fetch('/api/v1/me', {
          headers: { 'X-Requested-With': 'viewmpp' },
          cache: 'no-store',
          signal: attempt.request.signal
        });
        if (response.ok) { me = await response.json(); }
      } catch (err) {
        me = null;
      } finally {
        clearTimeout(timeout);
        attempt.request = null;
      }

      if (pending !== attempt || (attempt.owner && !attempt.owner.open)) { return; }
      if (attempt.button) { attempt.button.disabled = false; }
      if (document.hidden) { return; }
      if (me && (me.signed_in || me.pro) && signIn) {
        signIn.href = '/account';
        signIn.target = '_blank';
        signIn.rel = 'noopener';
        signIn.textContent = 'Account';
        signIn = null;
        document.querySelectorAll('[data-offer-auth]').forEach(function (text) {
          text.classList.add('is-hidden');
        });
        document.dispatchEvent(new CustomEvent('mpp:signed-in', { detail: { fromViewer: !!attempt.fromViewer } }));
      }
      if (me && me.pro) {
        cancel();
        checkoutOpened = false;
        window.MppPlan.pro = true;
        if (attempt.owner === dialog) { dialog.close(); }
        document.dispatchEvent(new CustomEvent('mpp:pro'));
        if (attempt.retry) { attempt.retry(); }
        return;
      }
      if (me && me.signed_in && dialog && dialog.dataset.offerHref === '/signup') {
        dialog.dataset.offerHref = '/account';
        dialog.dataset.offerLabel = 'Turn on Pro';
        var ctaLink = dialog.querySelector('a[data-offer-cta]');
        if (ctaLink) {
          ctaLink.href = '/account';
          ctaLink.textContent = 'Turn on Pro';
        }
      }
      if (attempt.fromViewer) {
        if (me && me.signed_in) { cancel(); }
        else { schedule(attempt); }
        return;
      }
      if (!me) {
        attempt.message.textContent = 'Could not check your access. Retrying…';
      } else if (attempt.manual) {
        attempt.message.textContent = 'Pro is not active yet. We’ll keep checking.';
      }
      schedule(attempt);
    }

    function resume() {
      if (!pending || document.hidden) { return; }
      pending.tries = 0;
      check();
    }

    function reset() {
      cancel();
      if (dialog && dialog.open) { dialog.close(); }
      if (pdfDialog && pdfDialog.open) { pdfDialog.close(); }
    }

    function watchSignIn() {
      if (!signIn) { return; }
      cancel();
      pending = { fromViewer: true, tries: 0 };
      schedule(pending);
    }

    if (signIn && signIn.target === '_blank') {
      signIn.addEventListener('click', watchSignIn);
      var signup = document.getElementById('save-cta-signup');
      if (signup) { signup.addEventListener('click', watchSignIn); }
    }

    window.addEventListener('popstate', reset);
    document.addEventListener('mpp:loaded', reset);
    window.addEventListener('focus', resume);
    document.addEventListener('visibilitychange', function () {
      if (document.hidden && pending) { clearTimeout(pending.timer); }
      else { resume(); }
    });

    [dialog, pdfDialog].forEach(function (owner) {
      if (!owner) { return; }
      owner.addEventListener('close', function () {
        if (!owner.open && pending && pending.owner === owner) { cancel(); }
      });
      owner.querySelector('[data-check-access]').addEventListener('click', function () {
        if (!pending || pending.owner !== owner) { return; }
        pending.manual = true;
        pending.message.textContent = 'Checking Pro access…';
        resume();
      });
    });

    function watch(what, retry) {
      cancel();
      var owner = what === 'pdf_large' ? pdfDialog : dialog;
      var note = owner.querySelector('[data-access-check]');
      pending = {
        owner: owner,
        note: note,
        button: note.querySelector('[data-check-access]'),
        message: note.querySelector('[role="status"]'),
        retry: retry,
        tries: 0
      };
      pending.button.disabled = false;
      pending.message.textContent = 'Finish in the other tab. We’ll check your access here.';
      note.classList.remove('is-hidden');
    }

    function begin(what, retry, source) {
      checkoutOpened = true;
      watch(what, retry);
      window.MppSignal('paywall_click:' + what, source);
      schedule(pending);
    }

    function shown(what, retry, source) {
      window.MppSignal('paywall_shown:' + what, source);
      if (checkoutOpened) {
        watch(what, retry);
        pending.manual = true;
        pending.message.textContent = 'Checking Pro access…';
        check();
      }
    }

    var current = null;

    if (dialog) {
      var alt = dialog.querySelector('[data-offer-alt]');
      var cta = dialog.querySelector('[data-offer-cta]');
      var form = dialog.querySelector('[data-offer-form]');

      dialog.querySelector('[data-offer-close]').addEventListener('click', function () { dialog.close(); });

      alt.addEventListener('click', function () {
        var run = current && current.alt && current.alt.run;
        dialog.close();
        if (run) { run(); }
      });

      var started = function () {
        if (!current) { return; }
        begin(current.what, current.retry, current.source);
      };

      if (form) {
        form.addEventListener('submit', started);
      } else if (cta) {
        cta.addEventListener('click', started);
      }
    }

    function open(what, options) {
      options = options || {};
      if (!dialog || typeof dialog.showModal !== 'function') {
        window.location.assign('/pricing');
        return;
      }

      cancel();
      var copy = COPY[what] || COPY.compare;
      current = { what: what, source: options.source, retry: options.retry || null, alt: options.alt || null };

      dialog.classList.toggle('has-report', what === 'report');
      dialog.querySelector('#report-preview').classList.toggle('is-hidden', what !== 'report');
      dialog.querySelector('[data-offer-title]').textContent = copy.title;
      dialog.querySelector('[data-offer-text]').textContent = copy.text;

      var alt = dialog.querySelector('[data-offer-alt]');
      alt.textContent = options.alt ? options.alt.label : '';
      alt.classList.toggle('is-hidden', !options.alt);

      if (!dialog.open) { dialog.showModal(); }
      shown(what, current.retry, current.source);
    }

    function link() {
      return {
        href: dialog ? dialog.dataset.offerHref : '/pricing',
        label: dialog ? dialog.dataset.offerLabel : 'See Pro'
      };
    }

    return { open: open, begin: begin, cancel: cancel, shown: shown, link: link, copy: COPY };
  })();

  window.MppSignal = function (name, source) {
    var query = '?name=' + encodeURIComponent(name);
    if (source) { query += '&source=' + encodeURIComponent(source); }
    fetch('/api/v1/signals' + query, {
      method: 'POST',
      headers: { 'X-Requested-With': 'viewmpp' },
      keepalive: true
    }).catch(function () {});
  };

  window.MppExport = {
    xlsx: function (contract, fileName, lookahead, source) {
      var base = String(fileName || '').replace(/\.[^.]*$/, '') || 'project';
      var query = '?name=' + encodeURIComponent(fileName || '');
      if (source === 'converter') { query += '&source=converter'; }
      if (lookahead) {
        base += ' - ' + lookahead.weeks + '-week lookahead';
        query += '&lookahead_from=' + encodeURIComponent(lookahead.from) + '&lookahead_weeks=' + lookahead.weeks;
      }

      return fetch('/api/v1/xlsx' + query, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Requested-With': 'viewmpp' },
        body: JSON.stringify(contract)
      }).then(function (response) {
        if (!response.ok) { return refusal(response); }
        return response.blob();
      }).then(function (blob) {
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = base + '.xlsx';
        a.click();
        URL.revokeObjectURL(a.href);
        document.dispatchEvent(new CustomEvent('mpp:exported', { detail: 'xlsx' }));
      });
    },

    report: function (contract, fileName, sample, resume) {
      var base = String(fileName || '').replace(/\.[^.]*$/, '') || 'project';
      var request = sample
        ? fetch('/api/v1/examples/' + encodeURIComponent(sample) + '/report', { headers: { 'X-Requested-With': 'viewmpp' } })
        : fetch('/api/v1/report?name=' + encodeURIComponent(fileName || '') + (resume ? '&resume=1' : ''), {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'X-Requested-With': 'viewmpp' },
          body: JSON.stringify(contract)
        });

      return request.then(function (response) {
        if (!response.ok) { return refusal(response); }
        return response.blob();
      }).then(function (blob) {
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = base + ' - report.xlsx';
        a.click();
        URL.revokeObjectURL(a.href);
        document.dispatchEvent(new CustomEvent('mpp:exported'));
      });
    },

    pdf: function (contract, fileName, paper) {
      var base = String(fileName || '').replace(/\.[^.]*$/, '') || 'project';
      var query = '?name=' + encodeURIComponent(fileName || '') + '&paper=' + encodeURIComponent(paper || 'a4');

      return fetch('/api/v1/pdf' + query, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Requested-With': 'viewmpp' },
        body: JSON.stringify(contract)
      }).then(function (response) {
        if (!response.ok) { return refusal(response); }
        return response.blob();
      }).then(function (blob) {
        var a = document.createElement('a');
        a.href = URL.createObjectURL(blob);
        a.download = base + '.pdf';
        a.click();
        URL.revokeObjectURL(a.href);
      });
    },

    save: function (contract, fileName) {
      return fetch('/api/v1/projects?name=' + encodeURIComponent(fileName || ''), {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Requested-With': 'viewmpp' },
        body: JSON.stringify(contract)
      }).then(function (response) {
        if (!response.ok) { return refusal(response); }
        return response.json();
      });
    }
  };

  window.MppUpload = {
    bind: function (opts) {
      var drop = opts.drop;
      var input = opts.file;

      if (!drop) { return; }

      drop.addEventListener('dragover', function (e) {
        e.preventDefault();
        drop.classList.add('is-over');
      });

      drop.addEventListener('dragleave', function () {
        drop.classList.remove('is-over');
      });

      drop.addEventListener('drop', function (e) {
        e.preventDefault();
        drop.classList.remove('is-over');
        send(e.dataTransfer.files[0]);
      });

      if (input) {
        input.addEventListener('change', function () { send(input.files[0]); });
      }

      function send(file) {
        if (!file) { return; }

        var limit = Number(drop.dataset.maxUpload);
        if (limit && file.size > limit) {
          opts.onError(window.MppText.tooLarge(Math.round(limit / 1048576)));
          return;
        }

        opts.onStart();
        drop.classList.add('is-busy');

        var res = null;

        fetch('/api/v1/upload?name=' + encodeURIComponent(file.name), {
          method: 'POST',
          headers: { 'Content-Type': 'application/octet-stream', 'X-Requested-With': 'viewmpp' },
          body: file
        })
          .then(function (response) {
            res = response;
            return response.json().then(function (payload) {
              if (!response.ok) { throw new Error(payload || window.MppText.serverSaid(response.status)); }
              return payload;
            });
          })
          .then(function (contract) {
            return opts.onDone(contract, file, res && res.headers.get('X-Project-Id'), res && res.headers.get('X-Save-Refused'));
          })
          .catch(function (err) {
            var text = String(err.message || '').trim();
            if (text) {
              text = text.charAt(0).toUpperCase() + text.slice(1);
              if (!/[.!?]$/.test(text)) { text += '.'; }
            }
            opts.onError(text);
          })
          .then(function () {
            drop.classList.remove('is-busy');
            if (input) { input.value = ''; }
          });
      }
    }
  };

  document.addEventListener('dragover', function (e) { e.preventDefault(); });
  document.addEventListener('drop', function (e) { e.preventDefault(); });

  document.addEventListener('submit', function (event) {
    var form = event.target;

    var message = form.getAttribute('data-confirm');
    if (message && !window.confirm(message)) {
      event.preventDefault();
      return;
    }

    if (!form.hasAttribute('data-busy')) { return; }

    var button = form.querySelector('button[type="submit"]');
    if (!button) { return; }

    if (button.getAttribute('aria-busy') === 'true') {
      event.preventDefault();
      return;
    }

    button.setAttribute('aria-busy', 'true');
  });

  coolDownResend();

  function coolDownResend() {
    document.querySelectorAll('[data-cooldown]').forEach(function (form) {
      var button = form.querySelector('button[type="submit"]');
      if (!button) { return; }

      var left = Number(form.dataset.cooldown);
      if (!left) { return; }

      var label = button.textContent;

      tick();

      function tick() {
        if (left <= 0) {
          button.disabled = false;
          button.textContent = label;
          return;
        }

        button.disabled = true;
        button.textContent = label + ' (' + left + ')';
        left--;

        window.setTimeout(tick, 1000);
      }
    });
  }

  window.addEventListener('pageshow', function () {
    document.querySelectorAll('[aria-busy="true"]').forEach(function (element) {
      element.removeAttribute('aria-busy');
    });
  });

  document.addEventListener('click', function (event) {
    var button = event.target.closest('#copy-link');
    if (!button) { return; }

    var link = location.origin + button.getAttribute('data-link');
    var label = button.querySelector('[data-label]') || button;

    navigator.clipboard.writeText(link).then(function () {
      label.textContent = 'Link copied';
      setTimeout(function () { label.textContent = 'Copy link'; }, 2000);
    }, function () {
      window.prompt('Copy link', link);
    });
  });

  function closeMenus(except) {
    document.querySelectorAll('[data-menu]').forEach(function (menu) {
      if (menu === except) { return; }
      menu.querySelector('[data-menu-panel]').classList.add('is-hidden');
      menu.querySelector('[data-menu-toggle]').setAttribute('aria-expanded', 'false');
    });
  }

  document.addEventListener('click', function (event) {
    var toggle = event.target.closest('[data-menu-toggle]');

    if (!toggle) {
      if (!event.target.closest('[data-menu-panel]')) { closeMenus(null); }
      return;
    }

    var menu = toggle.closest('[data-menu]');
    var panel = menu.querySelector('[data-menu-panel]');
    var open = panel.classList.contains('is-hidden');

    closeMenus(menu);
    panel.classList.toggle('is-hidden', !open);
    toggle.setAttribute('aria-expanded', String(open));

    if (open) { keepInside(menu, panel); }
  });

  function keepInside(menu, panel) {
    panel.style.left = '';
    panel.style.right = '';

    if (getComputedStyle(menu).position === 'static') { return; }

    if (menu.getBoundingClientRect().right - panel.offsetWidth < 0) {
      panel.style.left = '0';
      panel.style.right = 'auto';
    }
  }

  document.addEventListener('keydown', function (event) {
    if (event.key === 'Escape') { closeMenus(null); }
  });

  document.querySelectorAll('[data-share-form]').forEach(function (form) {
    var saved = form.getAttribute('data-share-current') || 'private';
    var access = form.querySelector('[data-share-access]');
    var submit = form.querySelector('[data-share-submit]');

    var protect = form.querySelector('[data-share-protect]');
    var box = form.querySelector('[data-share-pass]');
    var edit = box && box.querySelector('[data-share-edit]');
    var field = edit && edit.querySelector('input');
    var change = box && box.querySelector('[data-share-change]');
    var cancel = box && box.querySelector('[data-share-cancel]');
    var changeRow = change && (change.closest('.item') || change);

    function changed() {
      if (saved === 'private') { return true; }
      if (access && access.value !== saved) { return true; }
      return !!(field && field.value);
    }

    function refresh() {
      if (submit) { submit.classList.toggle('is-hidden', !changed()); }
    }

    function editing(on, focus) {
      if (!edit || !field) { return; }

      edit.classList.toggle('is-collapsed', !on);
      edit.inert = !on;

      if (changeRow) { changeRow.classList.toggle('is-hidden', on); }

      if (on) {
        field.setAttribute('required', 'required');
        if (focus) { field.focus(); }
      } else {
        field.removeAttribute('required');
        field.value = '';
      }
    }

    function sync(focus) {
      if (protect && box) {
        var on = protect.checked;

        box.classList.toggle('is-collapsed', !on);
        box.inert = !on;
        if (access) { access.value = on ? 'protected' : 'public'; }

        editing(on && !change, focus);
      }
      refresh();
    }

    if (protect) { protect.addEventListener('change', function () { sync(true); }); }
    if (change) { change.addEventListener('click', function () { editing(true, true); refresh(); }); }
    if (cancel) { cancel.addEventListener('click', function () { editing(false, false); refresh(); }); }
    if (field) { field.addEventListener('input', refresh); }

    sync(false);
  });

  document.querySelectorAll('[data-share-url]').forEach(function (input) {
    input.value = location.origin + input.value;
    input.addEventListener('focus', function () { input.select(); });
  });

  document.addEventListener('click', function (event) {
    var close = event.target.closest('[data-toast-close]');
    if (close) { (close.closest('.toast') || close.parentNode).classList.add('is-hidden'); }
  });

  document.querySelectorAll('[data-reveal]').forEach(function (form) {
    var body = form.querySelector('[data-reveal-body]');
    var fields = body.querySelectorAll('input');
    var toggle = form.querySelector('[data-reveal-toggle]');
    var cancel = form.querySelector('[data-reveal-cancel]');
    var submit = form.querySelector('[data-reveal-submit]');

    function open(on) {
      body.classList.toggle('is-collapsed', !on);
      body.inert = !on;
      toggle.classList.toggle('is-hidden', on);
      cancel.classList.toggle('is-hidden', !on);
      submit.classList.toggle('is-hidden', !on);

      if (on) {
        fields.forEach(function (input) { input.setAttribute('required', 'required'); });
        fields[0].focus();
      } else {
        fields.forEach(function (input) {
          input.removeAttribute('required');
          input.value = '';
        });
      }
    }

    toggle.addEventListener('click', function () { open(true); });
    cancel.addEventListener('click', function () { open(false); });

    body.inert = body.classList.contains('is-collapsed');
  });

  bindHeader();

  function bindHeader() {
    var header = document.querySelector('[data-header]');
    if (!header) { return; }

    var inner = header.querySelector('.side__inner');
    var scroller = document.querySelector('.main');
    var scrolled = false;
    var raf = 0;

    function scrollTop() {
      return Math.max(scroller ? scroller.scrollTop : 0, window.scrollY || 0);
    }

    function update() {
      raf = 0;
      var y = scrollTop();
      var next = scrolled ? y > 14 : y > 28;
      if (next !== scrolled) {
        scrolled = next;
        header.classList.toggle('is-scrolled', scrolled);
      }
    }

    function onScroll() {
      if (!raf) { raf = requestAnimationFrame(update); }
    }

    if (scroller) { scroller.addEventListener('scroll', onScroll, { passive: true }); }
    window.addEventListener('scroll', onScroll, { passive: true });
    update();
    requestAnimationFrame(function () {
      requestAnimationFrame(function () {
        header.classList.add('is-ready');
      });
    });

    var burger = header.querySelector('[data-nav-toggle]');
    if (burger) {
      function setOpen(open) {
        header.classList.toggle('is-open', open);
        burger.setAttribute('aria-expanded', String(open));
      }

      burger.addEventListener('click', function () {
        setOpen(!header.classList.contains('is-open'));
      });

      document.addEventListener('click', function (event) {
        if (header.classList.contains('is-open') && !header.contains(event.target)) {
          setOpen(false);
        }
      });

      document.addEventListener('keydown', function (event) {
        if (event.key === 'Escape' && header.classList.contains('is-open')) {
          setOpen(false);
          burger.focus();
        }
      });

      window.addEventListener('resize', function () {
        if (window.innerWidth > 760 && header.classList.contains('is-open')) {
          setOpen(false);
        }
      });
    }

    if (inner && window.matchMedia('(hover: hover) and (pointer: fine)').matches && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
      inner.addEventListener('pointermove', function (event) {
        var r = inner.getBoundingClientRect();
        if (!r.width) { return; }
        var x = ((event.clientX - r.left) / r.width) * 100;
        inner.style.setProperty('--hx', x.toFixed(1) + '%');
      }, { passive: true });

      inner.addEventListener('pointerleave', function () {
        inner.style.removeProperty('--hx');
      });
    }
  }
})();
