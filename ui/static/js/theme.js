(function () {
  'use strict';

  var KEY = 'mpp-theme';
  var MODES = ['light', 'dark', 'system'];
  var EASING = 'cubic-bezier(0.36, 0.16, 0.22, 1)';
  var POP_MS = 480;
  var FADE_MS = 320;

  var root = document.documentElement;
  var media = window.matchMedia('(prefers-color-scheme: dark)');
  var reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)');

  var transitionSeq = 0;
  var activeTransition = null;
  var fadeTimer = 0;

  function stored() {
    var value;
    try {
      value = localStorage.getItem(KEY);
    } catch (e) {
      value = null;
    }
    return MODES.indexOf(value) === -1 ? 'system' : value;
  }

  function resolve(mode) {
    if (mode === 'system') {
      return media.matches ? 'dark' : 'light';
    }
    return mode;
  }

  function syncThemeColor(theme) {
    if (!document.head) { return; }
    var meta = document.querySelector('meta[name="theme-color"]');
    if (!meta) {
      meta = document.createElement('meta');
      meta.name = 'theme-color';
      document.head.appendChild(meta);
    }
    meta.content = theme === 'dark' ? '#101113' : '#f8f8f8';
  }

  function paint(mode) {
    var theme = resolve(mode);

    root.setAttribute('data-theme', theme);
    root.setAttribute('data-theme-mode', mode);
    root.setAttribute('data-gantt-theme', theme === 'dark' ? 'dark' : 'terrace');
    syncThemeColor(theme);

    try {
      document.dispatchEvent(new CustomEvent('mpp:theme', {
        detail: { mode: mode, theme: theme }
      }));
    } catch (e) {}

    return theme;
  }

  function pulseButton(button) {
    if (!button || reducedMotion.matches) { return; }

    button.classList.remove('is-pop');
    void button.offsetWidth;
    button.classList.add('is-pop');

    clearTimeout(button._popTimer);
    button._popTimer = setTimeout(function () {
      button.classList.remove('is-pop');
    }, POP_MS);
  }

  function mark(mode, trigger) {
    root.setAttribute('data-theme-mode', mode);

    var buttons = document.querySelectorAll('[data-theme-set]');
    for (var i = 0; i < buttons.length; i++) {
      var button = buttons[i];
      var active = button.dataset.themeSet === mode;

      button.classList.toggle('is-active', active);
      button.setAttribute('aria-pressed', active ? 'true' : 'false');
    }

    if (trigger && trigger.nodeType === 1) {
      pulseButton(trigger);
    }
  }

  function originPoint(origin) {
    var vw = window.innerWidth || 1;
    var vh = window.innerHeight || 1;

    if (origin && typeof origin.x === 'number' && typeof origin.y === 'number') {
      return {
        x: Math.max(0, Math.min(vw, origin.x)),
        y: Math.max(0, Math.min(vh, origin.y))
      };
    }

    var el = origin && origin.nodeType === 1 ? origin : null;
    if (!el) {
      var active = document.querySelectorAll('.theme__btn.is-active');
      for (var i = 0; i < active.length; i++) {
        var r = active[i].getBoundingClientRect();
        if (r.width > 0 && r.height > 0 && r.bottom > 0 && r.top < vh && r.right > 0 && r.left < vw) {
          el = active[i];
          break;
        }
      }
    }

    if (el) {
      var rect = el.getBoundingClientRect();
      if (rect.width > 0 && rect.height > 0) {
        return {
          x: Math.round(rect.left + rect.width / 2),
          y: Math.round(rect.top + rect.height / 2)
        };
      }
    }

    return { x: Math.round(vw / 2), y: 28 };
  }

  function fallbackFade(mode, trigger) {
    clearTimeout(fadeTimer);
    root.classList.add('theme-fade');
    void root.offsetWidth;
    paint(mode);
    mark(mode, trigger);

    fadeTimer = setTimeout(function () {
      root.classList.remove('theme-fade');
    }, FADE_MS);
  }

  function apply(mode, origin) {
    var trigger = origin && origin.nodeType === 1 ? origin : null;
    var prevTheme = root.getAttribute('data-theme');
    var nextTheme = resolve(mode);

    if (prevTheme === nextTheme) {
      paint(mode);
      mark(mode, trigger);
      return;
    }

    if (reducedMotion.matches || document.hidden) {
      paint(mode);
      mark(mode, trigger);
      return;
    }

    if (typeof document.startViewTransition !== 'function') {
      fallbackFade(mode, trigger);
      return;
    }

    var seq = ++transitionSeq;
    if (activeTransition && typeof activeTransition.skipTransition === 'function') {
      try {
        activeTransition.skipTransition();
      } catch (e) {}
    }

    var pt = originPoint(origin);
    var maxX = Math.max(pt.x, (window.innerWidth || 1) - pt.x);
    var maxY = Math.max(pt.y, (window.innerHeight || 1) - pt.y);
    var radius = Math.ceil(Math.hypot(maxX, maxY)) + 2;
    var duration = Math.round(Math.min(640, Math.max(460, 370 + radius * 0.13)));

    root.classList.add('theme-transition');
    root.classList.toggle('theme-transition--dark', nextTheme === 'dark');
    root.classList.toggle('theme-transition--light', nextTheme === 'light');

    var transition;
    try {
      transition = document.startViewTransition(function () {
        paint(mode);
        mark(mode, trigger);
      });
    } catch (e) {
      root.classList.remove('theme-transition', 'theme-transition--dark', 'theme-transition--light');
      fallbackFade(mode, trigger);
      return;
    }

    activeTransition = transition;

    var cleanup = function () {
      if (seq !== transitionSeq) { return; }
      activeTransition = null;
      root.classList.remove('theme-transition', 'theme-transition--dark', 'theme-transition--light');
    };

    if (transition.ready && typeof transition.ready.then === 'function') {
      transition.ready.then(function () {
        if (seq !== transitionSeq) { return; }
        try {
          root.animate(
            {
              clipPath: [
                'circle(0px at ' + pt.x + 'px ' + pt.y + 'px)',
                'circle(' + radius + 'px at ' + pt.x + 'px ' + pt.y + 'px)'
              ]
            },
            {
              duration: duration,
              easing: EASING,
              fill: 'both',
              pseudoElement: '::view-transition-new(root)'
            }
          );
        } catch (e) {}
      }, function () {});
    }

    if (transition.finished && typeof transition.finished.then === 'function') {
      transition.finished.then(cleanup, cleanup);
    } else {
      setTimeout(cleanup, duration + 60);
    }
  }

  window.MppTheme = {
    get: stored,
    set: function (mode, origin) {
      if (MODES.indexOf(mode) === -1) { return; }

      var currentMode = stored();
      var currentTheme = root.getAttribute('data-theme');
      if (mode === currentMode && currentTheme === resolve(mode)) { return; }

      try {
        localStorage.setItem(KEY, mode);
      } catch (e) {}

      apply(mode, origin || null);
    }
  };

  media.addEventListener('change', function () {
    if (stored() === 'system') {
      apply('system', null);
    }
  });

  function warmBrandMarks() {
    var marks = document.querySelectorAll('.brand-mark');
    for (var i = 0; i < marks.length; i++) {
      if (typeof marks[i].decode === 'function') {
        try { marks[i].decode().catch(function () {}); } catch (e) {}
      }
    }
  }

  function enableSliderMotion() {
    var groups = document.querySelectorAll('.theme');
    for (var i = 0; i < groups.length; i++) {
      groups[i].classList.add('is-ready');
    }
  }

  document.addEventListener('DOMContentLoaded', function () {
    var mode = stored();
    syncThemeColor(resolve(mode));
    mark(mode, null);
    warmBrandMarks();

    if (typeof requestAnimationFrame === 'function') {
      requestAnimationFrame(function () {
        requestAnimationFrame(enableSliderMotion);
      });
    } else {
      enableSliderMotion();
    }

    document.addEventListener('click', function (event) {
      if (!event.target || !event.target.closest) { return; }

      var button = event.target.closest('[data-theme-set]');
      if (button) {
        window.MppTheme.set(button.dataset.themeSet, button);
      }
    });
  });
})();
