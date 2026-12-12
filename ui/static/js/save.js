(function () {
  'use strict';

  var box = document.getElementById('save-cta');
  if (!box) { return; }

  var text = document.getElementById('save-cta-text');
  var signup = document.getElementById('save-cta-signup');
  var save = document.getElementById('save-cta-save');
  var manage = document.getElementById('save-cta-manage');

  var close = document.getElementById('save-cta-close');

  var signedIn = box.dataset.signedIn === '1';

  if (close) {
    close.addEventListener('click', function () { box.classList.add('is-hidden'); });
  }

  var loaded = null;
  var loadedName = '';

  var KEEP = 'Keep this plan to open it later or share a link';
  var BACK = 'Created your account? Now save it';
  var AGAIN = 'Finish creating your account, then save';
  var FULL = 'Not saved - your free account is full. Delete a plan, or go Pro to save without a limit.';
  var UNREADABLE = 'Not saved - this plan could not be stored. You can still read it here.';

  document.addEventListener('mpp:loaded', function (event) {
    loaded = event.detail.contract;
    loadedName = event.detail.fileName;
    save.disabled = false;
    save.removeAttribute('aria-busy');
    manage.href = '/projects';
    manage.textContent = 'Manage plans';

    if (signedIn || event.detail.projectID) {
      if (event.detail.refused === 'limit') {
        only(manage, FULL);
      } else if (event.detail.refused) {
        only(manage, UNREADABLE);
      } else {
        box.classList.add('is-hidden');
      }
      return;
    }

    only(signup, KEEP);
  });

  document.addEventListener('mpp:signed-in', function (event) {
    signedIn = true;
    if (!loaded || save.disabled) { return; }
    if ((event.detail && event.detail.fromViewer) || !box.classList.contains('is-hidden')) {
      only(save, 'Keep a copy in your account');
    }
  });

  signup.addEventListener('click', function () {
    only(save, BACK);
  });

  save.addEventListener('click', function () {
    if (!loaded || save.disabled) { return; }
    var plan = loaded;
    save.disabled = true;
    save.setAttribute('aria-busy', 'true');

    window.MppExport.save(plan, loadedName)
      .then(function (result) {
        if (plan !== loaded) { return; }
        signedIn = true;
        manage.href = '/p/' + encodeURIComponent(result.id);
        manage.textContent = 'Open it';
        only(manage, 'Saved to your projects.');
      })
      .catch(function (err) {
        if (plan !== loaded) { return; }
        save.disabled = false;
        save.removeAttribute('aria-busy');

        if (err.status === 401) {
          only(signup, AGAIN);
          return;
        }

        if (err.status === 409) {
          only(manage, FULL);
          return;
        }

        text.textContent = err.message;
      });
  });

  function only(action, message) {
    text.textContent = message;

    [signup, save, manage].forEach(function (el) {
      el.classList.toggle('is-hidden', el !== action);
    });

    box.classList.remove('is-hidden');
  }
})();
