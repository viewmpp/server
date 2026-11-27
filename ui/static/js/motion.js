(function () {
  'use strict';

  var root = document.documentElement;
  if (!root.classList.contains('motion')) { return; }
  window.__motion = true;

  bindGlow();

  function bindGlow() {
    var cards = document.querySelectorAll('[data-glow]');
    if (!cards.length || !window.matchMedia('(hover: hover) and (pointer: fine)').matches) { return; }

    var FOLLOW = 0.14;

    cards.forEach(function (card) {
      var rest = (card.getAttribute('data-glow-rest') || '0.5 0.3').split(' ').map(Number);
      var light = document.createElement('span');
      light.className = 'glow';
      light.setAttribute('aria-hidden', 'true');
      card.insertBefore(light, card.firstChild);

      var box = card.getBoundingClientRect();
      var x = box.width * rest[0];
      var y = box.height * rest[1];
      var tx = x;
      var ty = y;
      var frame = 0;

      function paint() {
        x += (tx - x) * FOLLOW;
        y += (ty - y) * FOLLOW;
        card.style.setProperty('--gx', x.toFixed(1) + 'px');
        card.style.setProperty('--gy', y.toFixed(1) + 'px');

        frame = Math.abs(tx - x) + Math.abs(ty - y) > 0.5 ? requestAnimationFrame(paint) : 0;
      }

      function aim(nx, ny) {
        tx = nx;
        ty = ny;
        if (!frame) { frame = requestAnimationFrame(paint); }
      }

      card.addEventListener('pointerenter', function (event) {
        box = card.getBoundingClientRect();
        card.classList.add('is-glowing');
        aim(event.clientX - box.left, event.clientY - box.top);
      });

      card.addEventListener('pointermove', function (event) {
        box = card.getBoundingClientRect();
        aim(event.clientX - box.left, event.clientY - box.top);
      });

      card.addEventListener('pointerleave', function () {
        box = card.getBoundingClientRect();
        card.classList.remove('is-glowing');
        aim(box.width * rest[0], box.height * rest[1]);
      });

      card.style.setProperty('--gx', x.toFixed(1) + 'px');
      card.style.setProperty('--gy', y.toFixed(1) + 'px');
    });
  }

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
