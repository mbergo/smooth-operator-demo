// Smooth Operator desktop: one frameless window with the terminal console inside.
const { app, BrowserWindow, ipcMain, shell, net, clipboard } = require('electron');
const path = require('path');

function createWindow() {
  const win = new BrowserWindow({
    width: 1440, height: 900, minWidth: 980, minHeight: 600,
    frame: false, backgroundColor: '#0b0f17', show: false,
    title: 'Smooth Operator', icon: path.join(__dirname, 'build', 'icon.png'),
    webPreferences: { preload: path.join(__dirname, 'preload.js'), contextIsolation: true, nodeIntegration: false },
  });
  win.once('ready-to-show', () => win.show());
  win.loadFile(path.join(__dirname, 'renderer', 'index.html'));
  // Links open in the visitor's browser, never inside the app.
  win.webContents.setWindowOpenHandler(({ url }) => { if (/^https:\/\//.test(url)) shell.openExternal(url); return { action: 'deny' }; });
  win.webContents.on('will-navigate', (e) => e.preventDefault());
  win.on('maximize', () => win.webContents.send('win:state', true));
  win.on('unmaximize', () => win.webContents.send('win:state', false));
}

// The console's token endpoint sends no cross-origin header, so the page cannot fetch it itself.
ipcMain.handle('console:token', async (_e, base) => {
  if (!/^https?:\/\//.test(base)) throw new Error('bad server address');
  const res = await net.fetch(base + '/token', { cache: 'no-store' });
  if (!res.ok) throw new Error('server answered ' + res.status);
  return (await res.json()).token || '';
});

ipcMain.on('clip', (_e, text) => clipboard.writeText(String(text).slice(0, 2000)));
ipcMain.on('win:minimize', (e) => BrowserWindow.fromWebContents(e.sender)?.minimize());
ipcMain.on('win:toggle', (e) => { const w = BrowserWindow.fromWebContents(e.sender); if (w) w.isMaximized() ? w.unmaximize() : w.maximize(); });
ipcMain.on('win:close', (e) => BrowserWindow.fromWebContents(e.sender)?.close());

app.whenReady().then(createWindow);
app.on('window-all-closed', () => app.quit());
