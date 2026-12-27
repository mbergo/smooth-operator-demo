const { contextBridge, ipcRenderer } = require('electron');
contextBridge.exposeInMainWorld('win', {
  minimize: () => ipcRenderer.send('win:minimize'),
  toggle: () => ipcRenderer.send('win:toggle'),
  close: () => ipcRenderer.send('win:close'),
  token: (base) => ipcRenderer.invoke('console:token', base),
  copy: (text) => ipcRenderer.send('clip', text),
  onState: (fn) => ipcRenderer.on('win:state', (_e, max) => fn(max)),
});
