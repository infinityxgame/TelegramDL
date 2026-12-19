// Lo que comparten los dos widgets. Los datos llegan de TelegramDL y pueden
// traer cualquier nombre de archivo: se escriben siempre con textContent.
var KEY = 'telegramdl.status', SCHEMA = 1;
var t = function (k) { return phonebox.t(k); };

function el(tag, cls, text) {
  var n = document.createElement(tag);
  if (cls) n.className = cls;
  if (text !== undefined) n.textContent = text;
  return n;
}
function num(v) { return typeof v === 'number' && isFinite(v) ? v : 0; }
function clamp(v) { return Math.max(0, Math.min(100, num(v))); }

function bytes(v) {
  var u = ['B', 'KB', 'MB', 'GB', 'TB'], i = 0;
  v = Math.max(0, num(v));
  while (v >= 1024 && i < u.length - 1) { v /= 1024; i++; }
  return v.toLocaleString(phonebox.lang, { maximumFractionDigits: i < 2 || v >= 100 ? 0 : 1 }) + ' ' + u[i];
}

var STATES = ['downloading', 'queued', 'pending', 'paused', 'completed', 'failed', 'cancelled', 'skipped', 'duplicate'];
function state(s) { return STATES.indexOf(s) >= 0 ? s : 'queued'; }
function pending(s) { return s === 'downloading' || s === 'queued' || s === 'pending' || s === 'paused'; }

function accent() {
  document.documentElement.style.setProperty('--accent', phonebox.options.accent || '#42adfa');
}

var ICON = 'M12 3v11m0 0l-4.5-4.5M12 14l4.5-4.5M5 20h14';
function icon() {
  var ns = 'http://www.w3.org/2000/svg', s = document.createElementNS(ns, 'svg'), p = document.createElementNS(ns, 'path');
  s.setAttribute('viewBox', '0 0 24 24');
  p.setAttribute('d', ICON);
  p.setAttribute('fill', 'none');
  p.setAttribute('stroke', 'currentColor');
  p.setAttribute('stroke-width', '2.4');
  p.setAttribute('stroke-linecap', 'round');
  p.setAttribute('stroke-linejoin', 'round');
  s.appendChild(p);
  return s;
}
function message(title, hint) {
  var box = el('div', 'empty');
  box.appendChild(icon());
  box.appendChild(el('b', '', title));
  if (hint) box.appendChild(el('span', 'dim hint', hint));
  return box;
}

// draw(status) recibe un estado válido, o null con el motivo ya pintado.
function listen(draw) {
  var app = document.getElementById('app'), started = false;
  function update() {
    if (!started) return;
    accent();
    var item = (phonebox.data.push || {})[KEY], st = item && item.data;
    if (!st || typeof st !== 'object' || !Array.isArray(st.items)) {
      draw(null, 0);
      app.replaceChildren(message(t('waiting'), t('waitingHint')));
    } else if (num(st.schema) > SCHEMA) {
      draw(null, 0);
      app.replaceChildren(message(t('newer'), t('newerHint')));
    } else draw(st, num(item.at));
  }
  phonebox.on('push', function () { started = true; update(); });
  phonebox.on('options', update);
  phonebox.on('lang', update);
  var timer = 0;
  addEventListener('resize', function () { clearTimeout(timer); timer = setTimeout(update, 80); });
  // sin ningún valor guardado PhoneBox puede tardar en mandar el primero
  setTimeout(function () { if (!started) { started = true; update(); } }, 1500);
}
