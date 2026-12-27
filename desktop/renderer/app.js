// Talks to the console server (ttyd) over a WebSocket and draws it with xterm.js.
const DEFAULT_SERVER = 'https://so.sm4rt.one';
const $ = (id) => document.getElementById(id);
const enc = new TextEncoder(), dec = new TextDecoder();

const term = new Terminal({
  fontFamily: '"JetBrains Mono", "Fira Code", "DejaVu Sans Mono", monospace', fontSize: 14, cursorBlink: true,
  allowProposedApi: true,
  theme: { background: '#0b0f17', foreground: '#e5e7eb', cursor: '#a78bfa', selectionBackground: '#4c1d9580' },
});
const fit = new FitAddon.FitAddon();
term.loadAddon(fit);
term.open($('term'));
fit.fit();

let ws = null, retry = 0, retryTimer = null;
const server = () => ($('server').value.trim() || DEFAULT_SERVER).replace(/\/+$/, '');

function status(kind, text) { $('status').className = 'status ' + kind; $('status-text').textContent = text; }
function overlay(title, sub) {
  $('overlay').classList.toggle('hidden', !title);
  if (title) { $('overlay-title').textContent = title; $('overlay-sub').textContent = sub || ''; }
}
function send(type, payload) {
  if (!ws || ws.readyState !== WebSocket.OPEN) return;
  const body = enc.encode(payload), msg = new Uint8Array(body.length + 1);
  msg[0] = type.charCodeAt(0); msg.set(body, 1); ws.send(msg);
}
const input = (text) => send('0', text);
const resize = () => send('1', JSON.stringify({ columns: term.cols, rows: term.rows }));

async function connect() {
  clearTimeout(retryTimer);
  if (ws) { ws.onclose = null; ws.close(); ws = null; }
  const base = server();
  localStorage.setItem('server', base);
  status('off', 'connecting'); overlay('Connecting…', base);
  let token = '';
  try { token = await window.win.token(base); }
  catch (e) { return failed('Cannot reach the server', base); }
  ws = new WebSocket(base.replace(/^http/, 'ws') + '/ws', ['tty']);
  ws.binaryType = 'arraybuffer';
  ws.onopen = () => {
    retry = 0; term.reset(); fit.fit();
    ws.send(enc.encode(JSON.stringify({ AuthToken: token, columns: term.cols, rows: term.rows })));
    status('on', new URL(base).host); overlay(null); term.focus();
  };
  ws.onmessage = (ev) => {
    const data = new Uint8Array(ev.data);
    if (data[0] === 48) term.write(data.subarray(1));            // '0': output
    // '1' carries the server's title (process and host name); the window keeps its own name.
  };
  ws.onclose = () => failed('Connection closed', 'Reconnecting…');
}
function failed(title, sub) {
  status('err', 'offline'); overlay(title, sub);
  retryTimer = setTimeout(connect, Math.min(15000, 1500 * 2 ** retry++));
}

term.onData(input);
term.onResize(resize);
new ResizeObserver(() => fit.fit()).observe($('term'));

// Rail buttons type into the console for the visitor.
document.querySelectorAll('[data-keys]').forEach((b) => b.addEventListener('click', () => { input(b.dataset.keys); term.focus(); }));
document.querySelectorAll('[data-ask]').forEach((b) => b.addEventListener('click', () => {
  input('\x1b'); setTimeout(() => input('/'), 120); setTimeout(() => input(b.dataset.ask), 300); term.focus();
}));
const INSTALL = "curl -fsSL https://github.com/mbergo/smooth-operator-demo/releases/latest/download/smooth-$(uname -s | tr A-Z a-z)-$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/') -o smooth && chmod +x smooth && ./smooth demo";
$('copy-install').addEventListener('click', (e) => {
  window.win.copy(INSTALL);
  const b = e.currentTarget, old = b.textContent; b.textContent = 'Copied'; setTimeout(() => { b.textContent = old; }, 1400);
});
$('reconnect').addEventListener('click', connect);
$('overlay-retry').addEventListener('click', () => { retry = 0; connect(); });
$('server').addEventListener('keydown', (e) => { if (e.key === 'Enter') connect(); e.stopPropagation(); });
$('w-min').addEventListener('click', () => window.win.minimize());
$('w-max').addEventListener('click', () => window.win.toggle());
$('w-close').addEventListener('click', () => window.win.close());

$('server').value = localStorage.getItem('server') || DEFAULT_SERVER;
connect();
