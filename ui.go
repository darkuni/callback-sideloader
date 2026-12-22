package main

const indexHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Callback Sideloader</title>
<style>
  :root { --bg:#0b0f1a; --panel:#141a2b; --edge:#263150; --ink:#e8ecf7; --dim:#8591b4;
          --accent:#5ad1ff; --good:#5ff3a6; --bad:#ff6b6b; --warn:#ffd166; }
  * { box-sizing:border-box; }
  body { margin:0; background:var(--bg); color:var(--ink);
         font:15px/1.5 -apple-system,Segoe UI,Roboto,sans-serif; }
  header { padding:18px 22px; border-bottom:1px solid var(--edge);
           display:flex; align-items:center; gap:12px; }
  header .dot { width:12px;height:12px;border-radius:50%;background:var(--bad);box-shadow:0 0 8px var(--bad); }
  header .dot.on { background:var(--good); box-shadow:0 0 8px var(--good); }
  h1 { font-size:17px; margin:0; letter-spacing:.3px; }
  h1 small { color:var(--dim); font-weight:400; letter-spacing:0; }
  main { max-width:860px; margin:0 auto; padding:22px; display:grid; gap:18px; }
  .card { background:var(--panel); border:1px solid var(--edge); border-radius:12px; padding:18px; }
  .row { display:flex; gap:12px; flex-wrap:wrap; align-items:end; }
  label { display:block; font-size:12px; color:var(--dim); margin-bottom:5px; text-transform:uppercase; letter-spacing:.4px; }
  input[type=text],input[type=password] { background:#0c1120; border:1px solid var(--edge); color:var(--ink);
          border-radius:8px; padding:9px 11px; font-size:14px; width:100%; }
  input:focus { outline:none; border-color:var(--accent); }
  .f-host{flex:1 1 150px} .f-user{flex:1 1 150px} .f-pass{flex:2 1 200px} .f-btn{flex:0 0 auto}
  button { background:var(--accent); color:#06121b; border:0; border-radius:8px;
           padding:10px 16px; font-size:14px; font-weight:700; cursor:pointer; }
  button.ghost { background:transparent; color:var(--dim); border:1px solid var(--edge); font-weight:500; }
  button.danger { background:var(--bad); color:#2a0808; }
  button:disabled { opacity:.45; cursor:default; }
  .tabs { display:flex; gap:6px; }
  .tab { background:transparent; color:var(--dim); border:1px solid var(--edge); border-radius:8px 8px 0 0;
         padding:9px 18px; font-weight:600; }
  .tab.active { background:var(--panel); color:var(--ink); border-bottom-color:var(--panel); }
  .pane { display:none; } .pane.active { display:block; }
  #drop { border:2px dashed var(--edge); border-radius:12px; padding:34px 18px; text-align:center;
          color:var(--dim); transition:.15s; cursor:pointer; }
  #drop.hot { border-color:var(--accent); background:#0c1424; color:var(--ink); }
  #drop b { color:var(--ink); }
  .kinds { font-size:12px; color:var(--dim); margin-top:8px; }
  .filelist { margin:12px 0 0; display:grid; gap:6px; }
  .file { display:flex; justify-content:space-between; background:#0c1120; border:1px solid var(--edge);
          border-radius:8px; padding:7px 11px; font-size:13px; }
  .file .x { color:var(--bad); cursor:pointer; }
  .seg { display:inline-flex; border:1px solid var(--edge); border-radius:8px; overflow:hidden; }
  .seg button { background:transparent; color:var(--dim); border:0; border-radius:0; font-weight:600; padding:8px 14px; }
  .seg button.on { background:var(--accent); color:#06121b; }
  .applist { margin-top:12px; max-height:320px; overflow:auto; border:1px solid var(--edge); border-radius:8px; }
  .app { display:flex; align-items:center; gap:10px; padding:8px 12px; border-bottom:1px solid #1b2238; font-size:14px; }
  .app:last-child { border-bottom:0; }
  .app input { width:16px; height:16px; accent-color:var(--accent); }
  .app .ver { color:var(--dim); font-size:12px; margin-left:auto; }
  .app.hidden { display:none; }
  .muted { color:var(--dim); font-size:13px; padding:14px; text-align:center; }
  .chkline { display:flex; align-items:center; gap:8px; color:var(--dim); font-size:13px; }
  #log { background:#070a13; border:1px solid var(--edge); border-radius:10px; padding:12px 14px;
         font:13px/1.45 ui-monospace,SFMono-Regular,Menlo,Consolas,monospace; color:#cdd6f0;
         height:240px; overflow:auto; white-space:pre-wrap; }
  #log .good{color:var(--good)} #log .bad{color:var(--bad)} #log .warn{color:var(--warn)} #log .hdr{color:var(--accent)}
  .foot { display:flex; justify-content:space-between; align-items:center; color:var(--dim); font-size:12px; }
  .spread { display:flex; gap:12px; align-items:center; flex-wrap:wrap; }
  .grow { flex:1 1 auto; }
</style>
</head>
<body>
<header>
  <span class="dot" id="dot"></span>
  <h1>Callback Sideloader <small>&mdash; install and remove apps on the Commodore Callback</small></h1>
</header>
<main>
  <div class="card">
    <div class="row">
      <div class="f-host"><label>Phone IP</label><input id="host" type="text" value="192.168.2.15"></div>
      <div class="f-user"><label>User</label><input id="user" type="text" value="defaultuser"></div>
      <div class="f-pass"><label>Developer password</label><input id="pass" type="password" placeholder="the one you set on the phone"></div>
      <div class="f-btn"><label>&nbsp;</label><button id="connect">Connect</button></div>
    </div>
    <div class="kinds">Plug the Callback in over USB, pick Developer Mode on the phone, then connect. Nothing is stored.</div>
    <div class="kinds"><b>On a Mac?</b> USB won't work - macOS doesn't bring up the phone's USB network. Connect over Wi-Fi instead: turn on SSH over WLAN in the phone's Developer tools and put its WLAN IP (e.g. 192.168.1.x) in the Phone IP box above.</div>
  </div>

  <div class="tabs">
    <button class="tab active" data-tab="install">Install</button>
    <button class="tab" data-tab="uninstall">Uninstall</button>
  </div>

  <!-- INSTALL -->
  <div class="card pane active" id="pane-install">
    <div id="drop">
      <div><b>Drop apps here</b> &mdash; or click to pick files</div>
      <div class="kinds">.apk &nbsp;&middot;&nbsp; .xapk / .apks / .apkm (split sets) &nbsp;&middot;&nbsp; an .apk together with its .obb &nbsp;&middot;&nbsp; Sailfish .rpm</div>
    </div>
    <input id="picker" type="file" multiple style="display:none" accept=".apk,.xapk,.apks,.apkm,.obb,.rpm">
    <div class="filelist" id="filelist"></div>
    <div class="row" style="margin-top:14px; justify-content:flex-end">
      <button class="ghost" id="clear">Clear</button>
      <button id="go" disabled>Install to phone</button>
    </div>
  </div>

  <!-- UNINSTALL -->
  <div class="card pane" id="pane-uninstall">
    <div class="spread">
      <div class="seg" id="source">
        <button data-src="android" class="on">Android apps</button>
        <button data-src="sailfish">Sailfish apps</button>
      </div>
      <button id="getapps">Get Apps</button>
      <input id="filter" type="text" class="grow" placeholder="filter as you type..." style="min-width:160px">
    </div>
    <div class="applist" id="applist"><div class="muted">Hit "Get Apps" to load what's installed.</div></div>
    <div class="spread" style="margin-top:14px">
      <label class="chkline" style="margin:0;text-transform:none;letter-spacing:0">
        <input type="checkbox" id="backup" style="width:16px;height:16px;accent-color:var(--accent)">
        Back up first (pulls APK + OBB to a folder next to the app; Sailfish apps are noted for reinstall)
      </label>
      <span class="grow"></span>
      <button class="ghost" id="selnone">Clear</button>
      <button class="danger" id="uninstall" disabled>Uninstall selected</button>
    </div>
  </div>

  <div class="card">
    <label>Log</label>
    <div id="log"></div>
  </div>

  <div class="foot">
    <span>MonroeWorld LLC</span>
    <button class="ghost" id="quit">Quit</button>
  </div>
</main>
<script>
const token = location.hash.slice(1);
const $ = s => document.querySelector(s);
const $$ = s => Array.from(document.querySelectorAll(s));
let files = [], apps = [], source = 'android', connected = false, busy = false;

function logLine(t){
  const el = $('#log'); const d = document.createElement('div');
  if(/^---/.test(t)) d.className='hdr';
  else if(/FAIL|Error|failed/i.test(t)) d.className='bad';
  else if(/done|installed|removed|Finished|Connected|saved|Found/i.test(t)) d.className='good';
  else if(/^Note|couldn|could not|skipping|backup/i.test(t)) d.className='warn';
  d.textContent = t; el.appendChild(d); el.scrollTop = el.scrollHeight;
}
const es = new EventSource('/api/log?t='+encodeURIComponent(token));
es.onmessage = e => { let v; try{v=JSON.parse(e.data)}catch{ return }
  if(v==='@@DONE@@'){ busy=false; refresh(); return; }
  logLine(v);
};
async function api(path, opt){ opt=opt||{}; opt.headers=Object.assign({'X-Token':token}, opt.headers||{}); return fetch(path,opt); }

// tabs
$$('.tab').forEach(t=>t.onclick=()=>{
  $$('.tab').forEach(x=>x.classList.toggle('active', x===t));
  $$('.pane').forEach(p=>p.classList.toggle('active', p.id==='pane-'+t.dataset.tab));
});

// connect
$('#connect').onclick = async () => {
  const r = await api('/api/connect',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({host:$('#host').value.trim(),user:$('#user').value.trim(),password:$('#pass').value})});
  const j = await r.json();
  connected = !!j.ok; $('#dot').classList.toggle('on', connected); refresh();
};

// ----- install -----
const drop = $('#drop'), picker = $('#picker');
drop.onclick = () => picker.click();
picker.onchange = () => { addFiles(picker.files); picker.value=''; };
['dragenter','dragover'].forEach(ev=>drop.addEventListener(ev,e=>{e.preventDefault();drop.classList.add('hot')}));
['dragleave','drop'].forEach(ev=>drop.addEventListener(ev,e=>{e.preventDefault();drop.classList.remove('hot')}));
drop.addEventListener('drop', e => addFiles(e.dataTransfer.files));
function addFiles(list){ for(const f of list) files.push(f); renderFiles(); refresh(); }
function renderFiles(){
  const fl = $('#filelist'); fl.innerHTML='';
  files.forEach((f,i)=>{ const d=document.createElement('div'); d.className='file';
    d.innerHTML='<span>'+f.name+'</span><span>'+human(f.size)+' <span class="x" data-i="'+i+'">remove</span></span>'; fl.appendChild(d); });
  fl.querySelectorAll('.x').forEach(x=>x.onclick=()=>{files.splice(+x.dataset.i,1);renderFiles();refresh();});
}
function human(n){ const u=['B','KB','MB','GB']; let i=0; while(n>=1024&&i<u.length-1){n/=1024;i++} return n.toFixed(i?1:0)+' '+u[i]; }
$('#clear').onclick = () => { files=[]; renderFiles(); refresh(); };
$('#go').onclick = async () => {
  if(!files.length||!connected||busy) return;
  busy=true; refresh();
  const fd = new FormData(); files.forEach(f=>fd.append('files', f, f.name));
  logLine('Uploading '+files.length+' file(s) to the sideloader ...');
  const r = await api('/api/install',{method:'POST',body:fd}); const j = await r.json();
  if(!j.ok){ logLine('Error: '+(j.error||'upload failed')); busy=false; refresh(); }
};

// ----- uninstall -----
$$('#source button').forEach(b=>b.onclick=()=>{
  source=b.dataset.src; $$('#source button').forEach(x=>x.classList.toggle('on', x===b));
  apps=[]; renderApps(); $('#filter').value='';
});
$('#getapps').onclick = async () => {
  if(!connected){ logLine('Connect to the phone first.'); return; }
  $('#applist').innerHTML='<div class="muted">Loading...</div>';
  const r = await api('/api/apps?source='+source); const j = await r.json();
  if(!j.ok){ $('#applist').innerHTML='<div class="muted">'+(j.error||'could not load')+'</div>'; return; }
  apps = j.apps||[]; renderApps(); applyFilter();
};
function renderApps(){
  const box = $('#applist');
  if(!apps.length){ box.innerHTML='<div class="muted">Nothing found. Try the other tab, or install something first.</div>'; refresh(); return; }
  box.innerHTML='';
  apps.forEach((a,i)=>{
    const row=document.createElement('div'); row.className='app'; row.dataset.id=a.id.toLowerCase();
    row.innerHTML='<input type="checkbox" data-i="'+i+'"><span>'+a.id+'</span>'+(a.version?'<span class="ver">'+a.version+'</span>':'');
    box.appendChild(row);
  });
  box.querySelectorAll('input').forEach(c=>c.onchange=refresh);
  refresh();
}
function applyFilter(){
  const q = $('#filter').value.toLowerCase();
  $$('#applist .app').forEach(r=>r.classList.toggle('hidden', q && !r.dataset.id.includes(q)));
}
$('#filter').oninput = applyFilter;
$('#selnone').onclick = () => { $$('#applist input').forEach(c=>c.checked=false); refresh(); };
function checkedApps(){ return $$('#applist input:checked').map(c=>apps[+c.dataset.i]); }
$('#uninstall').onclick = async () => {
  const sel = checkedApps(); if(!sel.length||busy) return;
  const backup = $('#backup').checked;
  if(!confirm('Remove '+sel.length+' app(s) from the phone?'+(backup?' (backing up first)':''))) return;
  busy=true; refresh();
  logLine('Uninstalling '+sel.length+' app(s)'+(backup?' with backup':'')+' ...');
  const r = await api('/api/uninstall',{method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({apps:sel, backup})});
  const j = await r.json();
  if(!j.ok){ logLine('Error: '+(j.error||'failed')); busy=false; refresh(); }
};

$('#quit').onclick = async () => { await api('/api/quit',{method:'POST'}); logLine('You can close this tab.'); };

function refresh(){
  $('#go').disabled = !(files.length && connected && !busy);
  $('#uninstall').disabled = !(connected && !busy && $$('#applist input:checked').length);
  $('#connect').disabled = busy; $('#getapps').disabled = busy || !connected;
}
refresh();
</script>
</body>
</html>`
