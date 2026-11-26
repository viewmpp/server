(function () {
  'use strict';

  var root = document.documentElement;
  if (!root.classList.contains('motion')) { return; }
  window.__motion = true;

  if (!('IntersectionObserver' in window)) {
    root.classList.remove('motion');
    return;
  }

  var STEP = 80;
  var MAX_STEPS = 5;
  var FIRST_SCREEN = 280;

  document.querySelectorAll('.home .prose__answer').forEach(function (answer) {
    if (!answer.closest('[data-rise]') && !answer.hasAttribute('data-appear')) {
      answer.setAttribute('data-appear', '');
    }
  });

  var first = true;

  var observer = new IntersectionObserver(function (entries) {
    var shown = entries
      .filter(function (entry) { return entry.isIntersecting; })
      .map(function (entry) { return entry.target; })
      .sort(function (a, b) {
        var ra = a.getBoundingClientRect();
        var rb = b.getBoundingClientRect();
        return (ra.top - rb.top) || (ra.left - rb.left);
      });

    var offset = first ? FIRST_SCREEN : 0;
    first = false;

    shown.forEach(function (element, index) {
      element.style.setProperty('--reveal-delay', (offset + Math.min(index, MAX_STEPS) * STEP) + 'ms');
      element.classList.add('is-in');
      observer.unobserve(element);
    });
  }, { rootMargin: '0px 0px -8% 0px', threshold: 0.12 });

  document.querySelectorAll('[data-appear]').forEach(function (element) {
    observer.observe(element);
  });
})();
