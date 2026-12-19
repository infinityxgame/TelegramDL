(function () {
  var app = document.getElementById('app'), rows = {}, parts = null, samples = [], lastAt = 0;
  var MAX = 60;

  function build() {
    parts = { top: el('div', 'top'), list: el('div', 'list'), foot: el('div', 'foot dim') };
    var sp = el('div', 'speed');
    parts.value = sp.appendChild(el('b'));
    parts.unit = sp.appendChild(el('span', 'dim'));
    parts.graph = el('canvas', 'graph');
    parts.top.appendChild(sp);
    parts.top.appendChild(parts.graph);
    app.replaceChildren(parts.top, parts.list, parts.foot);
    rows = {};
  }

  function name(d) { return phonebox.options.names === false || !d.name ? t('file') : String(d.name); }

  function row(d) {
    var big = d.status === 'downloading' || d.status === 'paused', r = rows[d.id];
    if (!r || r.big !== big) {
      r = { big: big, box: el('div') };
      if (big) {
        var line = el('div', 'line'), bar = el('div', 'bar'), sub = el('div', 'sub dim');
        r.name = line.appendChild(el('span', 'name cut'));
        r.pct = line.appendChild(el('span', 'pct'));
        r.fill = bar.appendChild(el('i'));
        r.size = sub.appendChild(el('span', 'left cut'));
        r.eta = sub.appendChild(el('span', 'eta'));
        r.speed = sub.appendChild(el('span'));
        r.box.append(line, bar, sub);
      } else {
        r.box.appendChild(el('i', 'dot'));
        r.name = r.box.appendChild(el('span', 'name cut'));
        r.name.style.flex = '1';
        r.what = r.box.appendChild(el('span', 'what'));
      }
    }
    var s = state(d.status);
    r.box.className = 'row s-' + s + (big ? '' : ' small');
    r.name.textContent = name(d);
    r.name.dir = 'auto';
    if (big) {
      var p = clamp(d.progress);
      r.pct.textContent = Math.floor(p) + '%';
      r.fill.style.width = p + '%';
      r.size.textContent = num(d.total) > 0 ? bytes(d.current) + ' / ' + bytes(d.total) : bytes(d.current);
      r.eta.textContent = s === 'downloading' && d.eta ? String(d.eta) : '';
      r.speed.textContent = s === 'downloading' ? String(d.speed || '') : t(s);
    } else r.what.textContent = (s === 'queued' || s === 'pending') && num(d.total) > 0 ? bytes(d.total) : t(s);
    return r;
  }

  function graph() {
    var c = parts.graph, show = phonebox.options.graph !== false && samples.length > 1;
    c.style.visibility = show ? '' : 'hidden';
    if (!show) return;
    var k = window.devicePixelRatio || 1, w = c.clientWidth, h = c.clientHeight;
    if (!w || !h) return;
    c.width = Math.round(w * k);
    c.height = Math.round(h * k);
    var g = c.getContext('2d'), top = Math.max.apply(null, samples) || 1, color = phonebox.options.accent || '#42adfa';
    var x = function (i) { return w - (samples.length - 1 - i) * w / (MAX - 1); };
    var y = function (v) { return h - 2 - v / top * (h - 4); };
    g.scale(k, k);
    g.beginPath();
    samples.forEach(function (v, i) { if (i) g.lineTo(x(i), y(v)); else g.moveTo(x(i), y(v)); });
    g.strokeStyle = color;
    g.lineWidth = 2;
    g.lineJoin = 'round';
    g.stroke();
    g.lineTo(w, h);
    g.lineTo(x(0), h);
    g.closePath();
    g.globalAlpha = .18;
    g.fillStyle = color;
    g.fill();
  }

  function count(list, n, key, optional) {
    if (!n) return;
    var s = el('span', optional ? 'opt' : '');
    s.appendChild(el('b', '', n));
    s.append(' ' + t(key));
    list.push(s);
  }

  listen(function (st, at) {
    if (!st) { parts = null; samples = []; return; }
    document.documentElement.classList.toggle('narrow', innerWidth < 330);
    document.documentElement.classList.toggle('short', innerHeight < 190);
    if (at !== lastAt) {
      lastAt = at;
      samples.push(num(st.speed_bytes));
      if (samples.length > MAX) samples.shift();
    }
    var items = st.items.filter(function (d) {
      return d && typeof d === 'object' && (pending(d.status) || phonebox.options.history !== false);
    });
    if (!items.length) {
      parts = null;
      app.replaceChildren(message(t(num(st.completed) ? 'done' : 'idle'), t('idleHint')));
      return;
    }
    if (!parts) build();
    var speed = bytes(st.speed_bytes).split(' ');
    parts.value.textContent = speed[0];
    parts.unit.textContent = speed[1] + '/s';

    var next = {}, boxes = items.map(function (d) { var r = row(d); next[d.id] = r; return r.box; });
    rows = next;
    // solo se recoloca lo que cambió de sitio: así la lista no pierde el desplazamiento
    boxes.forEach(function (b, i) { if (parts.list.children[i] !== b) parts.list.insertBefore(b, parts.list.children[i] || null); });
    while (parts.list.children.length > boxes.length) parts.list.lastChild.remove();

    var f = [];
    count(f, num(st.active), 'nActive');
    count(f, num(st.queued), 'nQueued');
    count(f, num(st.paused), 'nPaused', true);
    count(f, num(st.completed), 'nDone', true);
    count(f, num(st.failed), 'nFailed');
    if (num(st.disk_total) > 0) {
      var low = st.disk_free / st.disk_total < .1, disk = el('span', 'disk' + (low ? ' low' : ''));
      disk.appendChild(el('b', '', bytes(st.disk_free)));
      disk.append(' ' + t('free'));
      f.push(disk);
    }
    parts.foot.replaceChildren.apply(parts.foot, f);
    graph();
  });
})();
