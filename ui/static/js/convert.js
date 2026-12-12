(function () {
  'use strict';

  var panel = document.getElementById('convert');
  if (!panel) { return; }

  var button = document.getElementById('convert-download');
  var offer = document.getElementById('convert-offer');
  var sample = document.getElementById('convert-sample');
  var message = document.getElementById('convert-message');
  var preview = document.getElementById('convert-preview');
  var loaded = null;
  var loadedName = '';

  var toolbarExport = document.getElementById('export-xlsx');
  if (toolbarExport) { toolbarExport.remove(); }

  var toolbarOffer = document.getElementById('save-cta');
  if (toolbarOffer) { toolbarOffer.remove(); }

  function reset() {
    offer.classList.add('is-hidden');
    sample.classList.add('is-hidden');
    preview.classList.add('is-hidden');
    message.replaceChildren();
  }

  document.addEventListener('mpp:loaded', function (event) {
    loaded = event.detail.contract;
    loadedName = event.detail.fileName;
    button.disabled = false;
    panel.classList.remove('is-hidden');
    reset();
  });

  window.addEventListener('popstate', function () {
    loaded = null;
    panel.classList.add('is-hidden');
    reset();
  });

  document.addEventListener('mpp:signed-in', function () {
    panel.dataset.signedIn = '1';
    if (!sample.classList.contains('is-hidden')) { showOffer(); }
  });

  document.addEventListener('mpp:pro', function () {
    preview.classList.add('is-hidden');
  });

  button.addEventListener('click', function () {
    if (!loaded) { return; }

    var plan = loaded;
    reset();
    button.disabled = true;
    window.MppExport.xlsx(plan, loadedName, null, 'converter')
      .then(function () {
        if (plan === loaded) { showOffer(); }
      })
      .catch(function (err) {
        if (plan !== loaded) { return; }
        message.textContent = err.message;
        offer.classList.remove('is-hidden');
      })
      .then(function () {
        if (plan === loaded) { button.disabled = false; }
      });
  });

  function showOffer() {
    var plan = loaded;
    offer.classList.remove('is-hidden');
    sample.classList.toggle('is-hidden', panel.dataset.signedIn === '1');
    preview.classList.toggle('is-hidden', window.MppPlan.pro);
    if (panel.dataset.signedIn !== '1') {
      window.MppSignal('report_card');
      return;
    }

    var ask = document.createElement('button');
    ask.className = 'linkish';
    ask.type = 'button';
    ask.textContent = 'Save to projects';

    ask.addEventListener('click', function () {
      ask.disabled = true;

      window.MppExport.save(plan, loadedName)
        .then(function (result) {
          if (plan !== loaded || !ask.isConnected) { return; }
          message.textContent = 'Saved. ';
          var link = document.createElement('a');
          link.href = '/p/' + result.id;
          link.textContent = 'Open it';
          message.appendChild(link);
        })
        .catch(function (err) {
          if (plan === loaded && ask.isConnected) { message.textContent = err.message; }
        });
    });

    message.replaceChildren(ask);
  }
})();
