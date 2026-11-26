(function () {
  'use strict';

  document.querySelectorAll('.auth-page__reveal').forEach(function (button) {
    var input = document.getElementById(button.getAttribute('aria-controls'));
    if (!input) { return; }

    button.hidden = false;
    button.addEventListener('click', function () {
      var shown = input.type === 'text';
      input.type = shown ? 'password' : 'text';
      button.setAttribute('aria-label', shown ? 'Show password' : 'Hide password');
      button.setAttribute('aria-pressed', shown ? 'false' : 'true');
      input.focus();
    });

    if (input.form) {
      input.form.addEventListener('submit', function () {
        input.type = 'password';
        button.setAttribute('aria-label', 'Show password');
        button.setAttribute('aria-pressed', 'false');
      });
    }
  });

  var DOMAINS = [
    'gmail.com', 'googlemail.com', 'outlook.com', 'hotmail.com', 'live.com', 'msn.com',
    'yahoo.com', 'icloud.com', 'me.com', 'proton.me', 'protonmail.com', 'aol.com',
    'gmx.com', 'gmx.de', 'mail.ru', 'yandex.ru', 'yandex.com', 'zoho.com'
  ];

  function distance(a, b) {
    var row = [];
    for (var j = 0; j <= b.length; j++) { row.push(j); }

    for (var i = 1; i <= a.length; i++) {
      var prev = row[0];
      row[0] = i;
      for (var k = 1; k <= b.length; k++) {
        var keep = row[k];
        row[k] = Math.min(row[k] + 1, row[k - 1] + 1, prev + (a[i - 1] === b[k - 1] ? 0 : 1));
        prev = keep;
      }
    }

    return row[b.length];
  }

  function suggestion(value) {
    var at = value.lastIndexOf('@');
    if (at < 1 || at === value.length - 1) { return ''; }

    var domain = value.slice(at + 1).toLowerCase();
    if (DOMAINS.indexOf(domain) !== -1) { return ''; }

    var best = '';
    var bestScore = Infinity;
    DOMAINS.forEach(function (known) {
      var score = distance(domain, known);
      var allowed = known.length >= 9 ? 2 : 1;
      if (score <= allowed && score < bestScore) {
        best = known;
        bestScore = score;
      }
    });

    return best ? value.slice(0, at + 1) + best : '';
  }

  document.querySelectorAll('input[data-mailcheck]').forEach(function (input) {
    var hint = document.getElementById('email-suggest');
    if (!hint) { return; }

    var shown = '';

    function clear() {
      shown = '';
      hint.hidden = true;
      hint.textContent = '';
    }

    function check() {
      var fixed = suggestion(input.value.trim());
      if (!fixed) { clear(); return; }
      if (fixed === shown) { return; }
      shown = fixed;

      hint.textContent = 'Did you mean ';
      var pick = document.createElement('button');
      pick.type = 'button';
      pick.className = 'linkish';
      pick.textContent = fixed;
      pick.addEventListener('click', function () {
        input.value = fixed;
        clear();
        input.focus();
      });
      hint.appendChild(pick);
      hint.appendChild(document.createTextNode('?'));
      hint.hidden = false;
    }

    input.addEventListener('blur', check);
    input.addEventListener('input', function () {
      if (!hint.hidden) { check(); }
    });
  });

  var scene = document.querySelector('.auth-scene');
  var card = document.querySelector('.auth-page__body');
  var pointer = window.matchMedia('(hover: hover) and (pointer: fine)');
  var calm = window.matchMedia('(prefers-reduced-motion: reduce)');

  if (scene && pointer.matches && !calm.matches) {
    var SHIFT_X = 22;
    var SHIFT_Y = 14;
    var EASE = 0.055;
    var SHEEN_REST = { x: 14, y: -8 };

    var layers = Array.prototype.map.call(scene.querySelectorAll('[data-depth]'), function (element) {
      return { element: element, depth: parseFloat(element.getAttribute('data-depth')) || 1 };
    });

    var target = { x: 0, y: 0, sx: SHEEN_REST.x, sy: SHEEN_REST.y };
    var current = { x: 0, y: 0, sx: SHEEN_REST.x, sy: SHEEN_REST.y };
    var frame = 0;
    var last = 0;
    var box = null;

    var measure = function () { box = card ? card.getBoundingClientRect() : null; };
    var clamp = function (value, low, high) { return Math.min(high, Math.max(low, value)); };

    var step = function (time) {
      var dt = last ? Math.min(64, time - last) : 16.7;
      last = time;
      var k = 1 - Math.pow(1 - EASE, dt / 16.7);
      var rest = 0;

      ['x', 'y', 'sx', 'sy'].forEach(function (key) {
        current[key] += (target[key] - current[key]) * k;
        rest += Math.abs(target[key] - current[key]) * (key.length > 1 ? 0.01 : 1);
      });

      layers.forEach(function (layer) {
        var x = (current.x * SHIFT_X * layer.depth).toFixed(2);
        var y = (current.y * SHIFT_Y * layer.depth).toFixed(2);
        layer.element.style.transform = 'translate3d(' + x + 'px, ' + y + 'px, 0)';
      });

      if (card) {
        card.style.setProperty('--sheen-x', current.sx.toFixed(1) + '%');
        card.style.setProperty('--sheen-y', current.sy.toFixed(1) + '%');
      }

      if (rest > 0.0004) {
        frame = window.requestAnimationFrame(step);
      } else {
        frame = 0;
        last = 0;
      }
    };

    var kick = function () {
      if (!frame) { frame = window.requestAnimationFrame(step); }
    };

    window.addEventListener('pointermove', function (event) {
      if (event.pointerType && event.pointerType !== 'mouse') { return; }
      target.x = clamp(event.clientX / window.innerWidth * 2 - 1, -1, 1);
      target.y = clamp(event.clientY / window.innerHeight * 2 - 1, -1, 1);
      if (!box) { measure(); }
      if (box) {
        target.sx = clamp((event.clientX - box.left) / box.width * 100, -10, 110);
        target.sy = clamp((event.clientY - box.top) / box.height * 60 - 24, -24, 18);
      }
      kick();
    }, { passive: true });

    document.documentElement.addEventListener('pointerleave', function () {
      target.x = 0;
      target.y = 0;
      target.sx = SHEEN_REST.x;
      target.sy = SHEEN_REST.y;
      kick();
    });

    window.addEventListener('resize', measure, { passive: true });
    document.addEventListener('scroll', measure, { passive: true, capture: true });
  }
})();
