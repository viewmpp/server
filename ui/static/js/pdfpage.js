(function () {
  'use strict';

  var panel = document.getElementById('pdf-ready');
  if (!panel) { return; }

  var button = document.getElementById('pdf-ready-download');

  var toolbarOffer = document.getElementById('save-cta');
  if (toolbarOffer) { toolbarOffer.remove(); }

  document.addEventListener('mpp:loaded', function () {
    panel.classList.remove('is-hidden');
  });

  button.addEventListener('click', function () {
    var open = document.getElementById('export-pdf');
    if (open) { open.click(); }
  });
})();
