(function () {
  'use strict';

  var badge = document.getElementById('shared-open-own');
  if (!badge) { return; }

  badge.addEventListener('click', function () {
    if (window.MppSignal) {
      window.MppSignal('shared_open_own');
    }
  });
})();
