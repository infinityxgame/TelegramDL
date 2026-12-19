(function () {
  var app = document.getElementById('app');
  listen(function (st) {
    document.documentElement.classList.toggle('tiny', innerHeight < 100);
    if (!st) return;
    var left = num(st.active) + num(st.queued) + num(st.paused);
    if (!left) {
      app.replaceChildren(message(t(num(st.completed) ? 'done' : 'idle'), num(st.completed) ? num(st.completed) + ' ' + t('nDone') : ''));
      return;
    }
    // el progreso de lo que se está bajando o en pausa; la cola aún no tiene tamaño fiable
    var current = 0, total = 0, sum = 0, n = 0, first = null;
    st.items.forEach(function (d) {
      if (!d || (d.status !== 'downloading' && d.status !== 'paused')) return;
      if (!first) first = d;
      n++;
      sum += clamp(d.progress);
      if (num(d.total) > 0) { current += Math.min(num(d.current), num(d.total)); total += num(d.total); }
    });
    var p = total > 0 ? clamp(current / total * 100) : n ? sum / n : 0;

    var head = el('div', 'head');
    head.appendChild(icon());
    var label = head.appendChild(el('span', 'cut', first && first.name && phonebox.options.names !== false ? String(first.name) : 'TelegramDL'));
    label.dir = 'auto';
    head.appendChild(el('span', 'speed', num(st.active) ? bytes(st.speed_bytes) + '/s' : t(num(st.paused) ? 'paused' : 'queued')));

    var mid = el('div', 'mid'), pct = el('div', 'pct', Math.floor(p)), side = el('div', 'left dim');
    pct.appendChild(el('small', 'dim', '%'));
    mid.appendChild(pct);
    if (num(st.active)) side.appendChild(el('div', '', num(st.active) + ' ' + t('nActive')));
    if (num(st.queued)) side.appendChild(el('div', '', num(st.queued) + ' ' + t('nQueued')));
    if (num(st.paused) && side.children.length < 2) side.appendChild(el('div', '', num(st.paused) + ' ' + t('nPaused')));
    mid.appendChild(side);

    var bar = el('div', 'bar ' + (num(st.active) ? 's-downloading' : 's-paused')), fill = bar.appendChild(el('i'));
    fill.style.width = p + '%';
    app.replaceChildren(head, mid, bar);
  });
})();
