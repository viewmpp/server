(function () {
  'use strict';

  var panel = document.getElementById('convert');
  if (!panel) { return; }

  var button = document.getElementById('convert-download');
  var offer = document.getElementById('convert-offer');
  var sample = document.getElementById('convert-sample');
  var sampleLink = sample.querySelector('a');
  var message = document.getElementById('convert-message');
  var preview = document.getElementById('convert-preview');
  var loaded = null;
  var loadedName = '';
  var savedID = '';
  var save = document.createElement('button');
  save.className = 'linkish';
  save.type = 'button';
  save.textContent = 'Save to projects';

  var toolbarExport = document.getElementById('export-xlsx');
  if (toolbarExport) { toolbarExport.remove(); }

  var toolbarOffer = document.getElementById('save-cta');
  if (toolbarOffer) { toolbarOffer.remove(); }

  var reportLine = document.getElementById('report-line');
  if (reportLine) { reportLine.remove(); }

  sampleLink.addEventListener('click', function (event) {
    if (event.isTrusted && sampleLink.hasAttribute('href')) {
      window.MppSignal('report_sample_click');
    }
  });

  function showSample(visible) {
    sample.classList.toggle('is-hidden', !visible);
    if (visible) {
      sampleLink.href = '/api/v1/examples/office-fit-out/report?source=after_excel';
      sampleLink.download = '';
    } else {
      sampleLink.removeAttribute('href');
      sampleLink.removeAttribute('download');
    }
  }

  function reset() {
    offer.classList.add('is-hidden');
    showSample(false);
    preview.classList.add('is-hidden');
    message.replaceChildren();
  }

  document.addEventListener('mpp:loaded', function (event) {
    loaded = event.detail.contract;
    loadedName = event.detail.fileName;
    savedID = event.detail.projectID || '';
    save.disabled = false;
    button.disabled = false;
    panel.classList.remove('is-hidden');
    reset();
  });

  window.addEventListener('popstate', function () {
    loaded = null;
    savedID = '';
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

  function showSaved() {
    var link = document.createElement('a');
    link.href = '/p/' + encodeURIComponent(savedID);
    link.textContent = 'Open it';
    message.replaceChildren('Saved. ', link);
  }

  save.addEventListener('click', function () {
    if (!loaded || savedID || save.disabled) { return; }
    var plan = loaded;
    save.disabled = true;
    window.MppExport.save(plan, loadedName)
      .then(function (result) {
        if (plan !== loaded) { return; }
        savedID = result.id;
        if (save.isConnected) { showSaved(); }
      })
      .catch(function (err) {
        if (plan !== loaded) { return; }
        save.disabled = false;
        if (save.isConnected) { message.textContent = err.message; }
      });
  });

  function showOffer() {
    var guest = !savedID && panel.dataset.signedIn !== '1';
    offer.classList.remove('is-hidden');
    showSample(guest);
    preview.classList.toggle('is-hidden', window.MppPlan.pro);
    if (guest) {
      window.MppSignal('report_card');
    } else if (savedID) {
      showSaved();
    } else {
      message.replaceChildren(save);
    }
  }
})();
