(function () {
  'use strict';

  var count = document.getElementById('report-count');
  var preview = document.getElementById('report-preview');
  var panel = document.getElementById('past-due');
  var more = panel.querySelector('[data-due-more]');
  var list = panel.querySelector('[data-due-rows]');
  var dates = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
  var late = [];
  var lateIDs = new Set();
  var resourceNames = {};
  var basis = '';
  var asOf;
  var before = [];
  var shown = 0;

  function day(value) {
    var iso = value && value.slice(0, 10);
    if (!iso || !/^\d{4}-\d{2}-\d{2}$/.test(iso)) { return ''; }
    var time = Date.parse(iso);
    return Number.isFinite(time) && new Date(time).toISOString().slice(0, 10) === iso ? iso : '';
  }

  function dateLabel(iso) {
    return iso ? dates.format(Date.parse(iso)) : '—';
  }

  function add(parent, tag, text) {
    var el = document.createElement(tag);
    if (text != null) { el.textContent = text; }
    parent.appendChild(el);
    return el;
  }

  function table(parent, label) {
    var el = add(parent, 'table');
    el.className = 'report-rows';
    el.setAttribute('aria-label', label);
    var head = add(add(el, 'thead'), 'tr');
    [['ID'], ['Task', 'Resource'], ['Finish', 'Delay'], ['Done']].forEach(function (labels) {
      var cell = add(head, 'th', labels[0]);
      cell.scope = 'col';
      if (labels[1]) { add(cell, 'span', labels[1]); }
    });
    return add(el, 'tbody');
  }

  function row(body, item) {
    var task = item.task;
    var tr = add(body, 'tr');
    add(tr, 'td', item.id);
    var name = add(tr, 'td');
    add(name, 'span', task.name || 'Untitled task');
    var people = (task.assignments || []).map(function (a) {
      var person = resourceNames[a.resource_id] || '#' + a.resource_id;
      return a.units == null || a.units === 100 ? person : person + ' (' + Math.round(a.units * 10) / 10 + '%)';
    });
    var info = add(name, 'small');
    if (task.is_critical) { add(info, 'strong', 'Critical '); }
    info.appendChild(document.createTextNode(people.join(', ') || 'Unassigned'));
    var date = add(tr, 'td', dateLabel(item.finish));
    if (lateIDs.has(task.id)) {
      var days = (Date.parse(asOf) - Date.parse(item.finish)) / 86400000;
      add(date, 'small', ' ' + days + (days === 1 ? ' day late' : ' days late'));
    }
    add(tr, 'td', Math.round(task.percent_complete || 0) + '%');
  }

  function total(items) {
    return items.length + (items.length === 1 ? ' task' : ' tasks') + ' past due';
  }

  function critical(items) {
    var n = items.filter(function (item) { return item.task.is_critical; }).length;
    return n ? n + ' critical' : '';
  }

  function load(contract, names) {
    var status = day(contract.project && contract.project.status_date);
    asOf = status || new Date().toISOString().slice(0, 10);
    basis = status ? 'File status date · ' + dateLabel(asOf) : 'Calculated ' + dateLabel(asOf) + ' (UTC)';
    resourceNames = names;
    late = [];
    lateIDs.clear();
    panel.open = false;
    var tasks = contract.tasks || [];
    var offset = tasks.length && tasks[0].id === 0 ? 0 : 1;
    var first = [];
    var ids = new Map();
    tasks.forEach(function (task, i) {
      if (!ids.has(task.id)) { ids.set(task.id, i + offset); }
      if (task.is_summary) { return; }
      var item = { id: ids.get(task.id), task: task, finish: day(task.finish) };
      if (first.length < 3) { first.push(item); }
      if (task.is_milestone || task.percent_complete >= 100 || !item.finish ||
          item.finish >= asOf || lateIDs.has(task.id)) { return; }
      lateIDs.add(task.id);
      late.push(item);
    });
    late.sort(function (a, b) { return a.finish.localeCompare(b.finish); });
    var title = [total(late), critical(late)].filter(Boolean).join(' · ');
    count.classList.toggle('is-hidden', !late.length);
    count.textContent = late.length ? late.length + ' past due' : '';
    count.title = late.length ? title + ' · ' + basis : '';

    if (!preview) { return; }
    preview.replaceChildren();
    var heading = add(preview, 'div');
    heading.className = 'report-preview__heading';
    add(heading, 'strong', late.length ? title : 'Project timeline');
    add(heading, 'span', basis);
    var sample = late.length ? late.slice(0, 3) : first;
    if (sample.length) {
      var body = table(preview, late.length ? 'Past due tasks' : 'Tasks in this plan');
      sample.forEach(function (item) { row(body, item); });
    }
    if (late.length > sample.length) {
      add(preview, 'p', 'Showing the ' + sample.length + ' earliest deadlines.');
    }
  }

  function nextPage() {
    var body = list.querySelector('tbody') || table(list, 'Past due before this period');
    var end = Math.min(shown + 40, before.length);
    for (; shown < end; shown++) { row(body, before[shown]); }
    more.classList.toggle('is-hidden', shown >= before.length);
  }

  function syncWindow(from, empty) {
    before = from ? late.filter(function (item) { return item.finish < from; }) : [];
    list.replaceChildren();
    shown = 0;
    panel.classList.toggle('is-hidden', !before.length);
    if (!before.length) { return; }
    panel.querySelector('[data-due-count]').textContent = total(before) + ' before this period';
    panel.querySelector('[data-due-critical]').textContent = critical(before);
    panel.querySelector('[data-due-date]').textContent = basis;
    if (empty) { panel.open = true; }
    list.parentElement.scrollTop = 0;
    nextPage();
  }

  more.addEventListener('click', nextPage);
  window.MppReport = {
    load: load,
    syncWindow: syncWindow,
    isLate: function (task) { return lateIDs.has(task.id); }
  };
})();
