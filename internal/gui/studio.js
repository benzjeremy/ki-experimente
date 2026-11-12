(() => {
  'use strict';
  const $ = id => document.getElementById(id);
  const paths = {
    workflow: '<rect x="2" y="9" width="6" height="6" rx="1"/><rect x="16" y="2" width="6" height="6" rx="1"/><rect x="16" y="16" width="6" height="6" rx="1"/><path d="M8 12h4V5h4M12 12v7h4"/>',
    folder: '<path d="M3 7V5a1 1 0 0 1 1-1h5l2 3h9a1 1 0 0 1 1 1v11H3z"/>',
    hash: '<path d="m9 3-2 18M17 3l-2 18M4 9h17M3 15h17"/>',
    voice: '<path d="M11 4 6 8H3v8h3l5 4zM15 8a6 6 0 0 1 0 8M18 4a11 11 0 0 1 0 16"/>',
    shield: '<path d="m12 3 8 3v6c0 4-4 7-8 9-4-2-8-5-8-9V6z"/><path d="m8 12 3 3 5-6"/>',
    server: '<rect x="3" y="3" width="18" height="7" rx="2"/><rect x="3" y="14" width="18" height="7" rx="2"/><path d="M7 6h.01M7 17h.01M11 6h6M11 17h6"/>',
    grid: '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/>',
    settings: '<path d="M4 7h16M4 17h16"/><circle cx="9" cy="7" r="3"/><circle cx="16" cy="17" r="3"/>',
    plus: '<path d="M12 5v14M5 12h14"/>', minus:'<path d="M5 12h14"/>',
    close:'<path d="m6 6 12 12M6 18 18 6"/>',
    eye:'<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12Z"/><circle cx="12" cy="12" r="3"/>',
    save:'<path d="M4 3h13l4 4v14H3V3zM7 3v6h10V3M7 21v-8h10v8"/>',
    refresh:'<path d="M20 7v5h-5M4 17v-5h5M5 7a8 8 0 0 1 14-1l1 3M4 15l1 3a8 8 0 0 0 14-1"/>',
    monitor:'<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M12 17v4M8 21h8"/>',
    menu:'<path d="M4 6h16M4 12h16M4 18h16"/>',
    maximize:'<path d="M8 3H3v5M16 3h5v5M3 16v5h5M21 16v5h-5"/>',
    undo:'<path d="m8 4-5 5 5 5M3 9h11a6 6 0 0 1 0 12"/>',
    redo:'<path d="m16 4 5 5-5 5M21 9H10a6 6 0 0 0 0 12"/>',
    info:'<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7h.01"/>',
    download:'<path d="M12 3v12m-5-5 5 5 5-5M4 17v4h16v-4"/>',
    external:'<path d="M14 3h7v7M10 14 21 3M10 3H3v18h18v-7"/>',
    bot:'<rect x="3" y="6" width="18" height="15" rx="3"/><path d="M12 2v4M7 12h.01M17 12h.01M8 17h8"/>',
    edit:'<path d="m15 4 5 5M4 15 16 3l5 5L9 20l-6 1z"/>',
    lock:'<rect x="5" y="10" width="14" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3M12 14v3"/>',
    arrow:'<path d="M5 12h14m-5-5 5 5-5 5"/>',
    ticket:'<path d="M3 4h18v5a3 3 0 0 0 0 6v5H3v-5a3 3 0 0 0 0-6zM15 4v3M15 10v4M15 17v3"/>',
    users:'<circle cx="9" cy="7" r="3"/><path d="M2 21v-3a7 7 0 0 1 14 0v3M16 4a3 3 0 0 1 0 6M18 14a6 6 0 0 1 4 6"/>',
    coins:'<ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v7c0 4 16 4 16 0V5M4 12v6c0 4 16 4 16 0v-6"/>'
  };
  const icon = name => '<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">' + (paths[name] || paths.folder) + '</svg>';
  const escapeHTML = value => String(value ?? '').replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const uid = () => crypto.randomUUID ? crypto.randomUUID() : Array.from(crypto.getRandomValues(new Uint8Array(16)), b=>b.toString(16).padStart(2,'0')).join('');
  const clone = value => JSON.parse(JSON.stringify(value));
  function fillIcons(root = document) { root.querySelectorAll('[data-icon]').forEach(el => { el.innerHTML = icon(el.dataset.icon); }); }
  function template() {
    const member = uid(), mod = uid(), admin = uid();
    const channel = (name, type = 'text', roleIds = []) => ({id:uid(), name, type, role_ids:roleIds});
    return {version:1, name:'Community-Vorlage', roles:[
      {id:member,name:'Mitglied',color:'#9e95c7'}, {id:mod,name:'Moderation',color:'#85afc1'}, {id:admin,name:'Admin',color:'#c8a58e'}
    ], categories:[
      {id:uid(),name:'Server-Info',x:280,y:40,channels:[channel('regeln'),channel('ankündigungen'),channel('verifizieren'),channel('mod-logs','text',[mod,admin])]},
      {id:uid(),name:'Community',x:600,y:40,channels:[channel('allgemein','text',[member,mod,admin]),channel('medien','text',[member,mod,admin]),channel('bot-befehle','text',[member,mod,admin])]},
      {id:uid(),name:'Support',x:280,y:344,channels:[channel('hilfe'),channel('team-intern','text',[mod,admin])]},
      {id:uid(),name:'Sprachkanäle',x:600,y:304,channels:[channel('Lounge','voice',[member,mod,admin]),channel('Gaming','voice',[member,mod,admin])]}
    ]};
  }
  let draft = template(), revision = 0, dirty = false, saved = false, scope = 'local';
  let selection = null, undoStack = [], redoStack = [], currentView = 'flow', currentPage = 'builder';
  let viewport = {x:24,y:24,scale:1}, guilds = [], setup = {}, generation = 0, busy = false, loaded = false, operation = '', pendingDialogAction = null;
  const native = window.webkit?.messageHandlers?.novacord;
  const pendingNative = new Map(); let nativeSequence = 0;
  window.novacordNativeReply = response => {
    const pending = pendingNative.get(response.id); if(!pending)return;
    pendingNative.delete(response.id);clearTimeout(pending.timer);
    let data;try{data=JSON.parse(response.body);}catch{pending.reject(new Error('Die Engine hat keine gültige Antwort geliefert.'));return;}
    if(response.status>=400)pending.reject(new Error(data.error || data.message || 'Anfrage fehlgeschlagen.'));else pending.resolve(data);
  };
  function nativeCall(method,url,body='') {
    return new Promise((resolve,reject)=>{
      const id=++nativeSequence;
      const timer=setTimeout(()=>{pendingNative.delete(id);reject(new Error('Die Engine antwortet nicht. Den Status prüfen, bevor du den Vorgang wiederholst.'));},120000);
      pendingNative.set(id,{resolve,reject,timer});native.postMessage(JSON.stringify({id,method,url,body}));
    });
  }
  const token = document.querySelector('meta[name="studio-token"]').content;
  async function api(url, options = {}) {
    if(native)return nativeCall(options.method || 'GET',url,options.body || '');
    const response = await fetch(url, {...options, headers:{'Content-Type':'application/json','X-Studio-Token':token,...options.headers}});
    let data; try { data = await response.json(); } catch { throw new Error('Die lokale Engine hat keine gültige Antwort geliefert.'); }
    if (!response.ok) throw new Error(data.message || data.error || 'Anfrage fehlgeschlagen (' + response.status + ').');
    return data;
  }
  function toast(message, error = false) {
    const item = document.createElement('div'); item.className = 'toast' + (error ? ' error' : '');
    const text = document.createElement('span'); text.textContent = message;
    const close = document.createElement('button'); close.className = 'icon-button'; close.setAttribute('aria-label','Benachrichtigung schließen'); close.innerHTML = icon('close'); close.onclick = () => item.remove();
    item.append(text,close); $('toasts').append(item); setTimeout(()=>item.remove(),6500);
  }
  function checkpoint() { undoStack.push(clone(draft)); if (undoStack.length > 50) undoStack.shift(); redoStack = []; }
  function change(fn) { checkpoint(); fn(); dirty = true; render(); }
  function updateStatus() {
    const count = draft.categories.reduce((sum,c)=>sum+c.channels.length,0);
    $('structureSummary').textContent = draft.categories.length + ' Kategorien · ' + count + ' Kanäle · ' + draft.roles.length + ' Rollen';
    $('draftState').textContent = dirty ? 'Geändert' : saved ? 'Entwurf' : 'Vorlage';
    $('saveState').textContent = busy ? operation : !loaded ? 'Entwurf nicht geladen' : dirty ? 'Ungespeicherte Änderungen' : saved ? 'Gespeichert' : 'Vorlage noch nicht gespeichert';
    $('undoButton').disabled = !undoStack.length;
    $('redoButton').disabled = !redoStack.length;
    $('saveDraft').disabled = busy || !loaded;
    $('guildPicker').disabled = busy;
    $('editor').setAttribute('aria-busy',String(busy));
    document.querySelector('.editor-body').inert=busy || !loaded;
    $('draftName').disabled=busy || !loaded;
    $('deployButton').disabled=busy || !loaded || scope==='local' || !setup.online;
  }
  function transform() { $('world').style.transform = 'translate('+viewport.x+'px,'+viewport.y+'px) scale('+viewport.scale+')'; $('zoomValue').textContent = Math.round(viewport.scale*100)+' %'; }
  function nodeHeight(cat) { return 52 + Math.max(cat.channels.length * 40,48) + 32; }
  function rolePosition() { return {x:32,y:424}; }
  function fit() {
    if (currentView !== 'flow' || currentPage !== 'builder') return;
    const rect = $('canvas').getBoundingClientRect();
    if (!rect.width) return;
    const maxX = Math.max(304,...draft.categories.map(c=>c.x+272));
    const roleBottom = rolePosition().y + (document.querySelector('.role-node')?.offsetHeight || 180);
    const maxY = Math.max(roleBottom,...draft.categories.map(c=>c.y+nodeHeight(c)));
    viewport.scale = Math.max(.35,Math.min(1,(rect.width-48)/maxX,(rect.height-80)/maxY));
    viewport.x = Math.max(16,(rect.width-maxX*viewport.scale)/2);
    viewport.y = Math.max(16,(rect.height-48-maxY*viewport.scale)/2);
    transform();
  }
  function wires() {
    const root = {x:216,y:243};
    let html = draft.categories.map(c => {
      const endY = c.y + 27;
      const route = c.x >= 576
        ? 'M 216 243 H 232 Q 248 243 248 227 V 32 Q 248 16 264 16 H '+(c.x-40)+' Q '+(c.x-24)+' 16 '+(c.x-24)+' 32 V '+(endY-16)+' Q '+(c.x-24)+' '+endY+' '+(c.x-8)+' '+endY+' H '+c.x
        : 'M '+root.x+' '+root.y+' C '+(root.x+40)+' '+root.y+', '+(c.x-40)+' '+endY+', '+c.x+' '+endY;
      return '<path d="'+route+'"/>';
    }).join('');
    const p = rolePosition();
    html += '<path stroke-dasharray="4 5" d="M 124 334 V '+p.y+'"/>';
    $('connections').innerHTML = html;
  }
  function channelHTML(c, ch) {
    const selected = selection && selection.kind === 'channel' && selection.id === ch.id;
    return '<button class="node-channel'+(selected?' selected':'')+'" data-select="channel" data-id="'+ch.id+'" data-category="'+c.id+'" draggable="true" aria-label="'+escapeHTML(ch.name)+' bearbeiten">'+icon(ch.type === 'voice'?'voice':'hash')+'<span>'+escapeHTML(ch.name)+'</span>'+(ch.role_ids.length ? icon('lock') : '')+'</button>';
  }
  function render() {
    $('draftName').value = draft.name;
    $('emptyCanvas').hidden = !!draft.categories.length;
    $('world').hidden = !draft.categories.length && !draft.roles.length;
    let nodes = '<article class="flow-node root-node" style="left:32px;top:156px"><span class="root-icon">'+icon('workflow')+'</span><h3>/einrichten</h3><p>Deine Server-Struktur.<br>Ein gemeinsamer Entwurf.</p><footer><span>Lokaler Entwurf</span>'+icon('arrow')+'</footer><i class="node-port"></i></article>';
    nodes += draft.categories.map(c => '<article class="flow-node category-node'+(selection?.id === c.id?' selected':'')+'" data-node="'+c.id+'" style="left:'+c.x+'px;top:'+c.y+'px"><i class="node-port"></i><header class="node-header" data-drag="'+c.id+'" tabindex="0" aria-label="'+escapeHTML(c.name)+' verschieben, Pfeiltasten zum Verschieben">'+icon('folder')+'<div class="node-name"><span>'+escapeHTML(c.name)+'</span></div><button class="icon-button" data-select="category" data-id="'+c.id+'" aria-label="'+escapeHTML(c.name)+' bearbeiten">'+icon('edit')+'</button></header><div data-drop="'+c.id+'">'+(c.channels.length ? c.channels.map(ch=>channelHTML(c,ch)).join(''):'<p class="node-empty">Kanal hinzufügen oder hierher ziehen</p>')+'</div><footer class="node-foot">'+icon('hash')+'<span>'+c.channels.length+' Kanäle</span></footer></article>').join('');
    const rp = rolePosition();
    nodes += '<article class="flow-node role-node" style="left:'+rp.x+'px;top:'+rp.y+'px"><header class="node-header">'+icon('shield')+'<span class="node-name">Rollen & Zugriff</span><button class="icon-button" data-action="add-role" aria-label="Rolle hinzufügen">'+icon('plus')+'</button></header><div class="roles-list">'+draft.roles.map(r=>'<button class="role-chip" data-select="role" data-id="'+r.id+'"><i class="role-dot" style="--role-color:'+r.color+'"></i>'+escapeHTML(r.name)+'</button>').join('')+'</div><footer class="node-foot">Zugriff direkt am Kanal zuweisen</footer></article>';
    $('nodes').innerHTML = nodes;
    $('listView').innerHTML = draft.categories.map(c=>'<section class="list-section"><h3>'+escapeHTML(c.name)+'<button class="icon-button" data-select="category" data-id="'+c.id+'" aria-label="'+escapeHTML(c.name)+' bearbeiten">'+icon('edit')+'</button></h3>'+c.channels.map(ch=>channelHTML(c,ch)).join('')+'</section>').join('')+
      '<section class="list-section"><h3>Rollen & Zugriff<button class="icon-button" data-action="add-role" aria-label="Rolle hinzufügen">'+icon('plus')+'</button></h3><div class="roles-list">'+draft.roles.map(r=>'<button class="role-chip" data-select="role" data-id="'+r.id+'"><i class="role-dot" style="--role-color:'+r.color+'"></i>'+escapeHTML(r.name)+'</button>').join('')+'</div></section>';
    wires(); transform(); updateStatus(); renderInspector();
  }
  function selectedItem() {
    if (!selection) return null;
    if (selection.kind === 'role') return draft.roles.find(r=>r.id===selection.id);
    if (selection.kind === 'category') return draft.categories.find(c=>c.id===selection.id);
    for (const cat of draft.categories) { const ch=cat.channels.find(c=>c.id===selection.id); if(ch) return ch; }
    return null;
  }
  function renderInspector() {
    const item = selectedItem(); const panel = $('inspector'); panel.hidden = !item;
    if (!item) return;
    const kind = selection.kind;
    const cat = kind === 'channel' ? draft.categories.find(c=>c.channels.some(ch=>ch.id===item.id)) : null;
    panel.innerHTML = '<header><h2>'+({channel:'Kanal bearbeiten',category:'Kategorie bearbeiten',role:'Rolle bearbeiten'}[kind])+'</h2><button class="icon-button" data-action="close-inspector" aria-label="Eigenschaften schließen">'+icon('close')+'</button></header><form id="inspectorForm"><label for="itemName">Name</label><input id="itemName" maxlength="100" required value="'+escapeHTML(item.name)+'">'+
      (kind === 'channel' ? '<label for="itemType">Kanaltyp</label><select id="itemType"><option value="text"'+(item.type==='text'?' selected':'')+'>Textkanal</option><option value="voice"'+(item.type==='voice'?' selected':'')+'>Sprachkanal</option></select><label for="itemCategory">Kategorie</label><select id="itemCategory">'+draft.categories.map(c=>'<option value="'+c.id+'"'+(c.id===cat.id?' selected':'')+'>'+escapeHTML(c.name)+'</option>').join('')+'</select><h3>Zugriff auf diesen Kanal</h3><p class="field-hint">Ohne Auswahl erhalten verifizierte Mitglieder Zugriff. Eine Auswahl gibt den angegebenen Rollen Zugriff. Regel- und Verifizierungskanäle bleiben öffentlich lesbar.</p>'+draft.roles.map(r=>'<label class="permission-option"><input type="checkbox" name="role" value="'+r.id+'"'+(item.role_ids.includes(r.id)?' checked':'')+'><i class="role-dot" style="--role-color:'+r.color+'"></i>'+escapeHTML(r.name)+'</label>').join('') : '')+
      (kind === 'role' ? '<label for="roleColor">Rollenfarbe</label><input id="roleColor" type="color" value="'+item.color+'"><p class="field-hint">Kanalzugriffe ordnest du dieser Rolle im jeweiligen Kanal zu.</p>' : '')+
      '<div class="inspector-actions"><button class="button primary" type="submit">Im Entwurf übernehmen</button>'+(kind==='category'?'<button class="button" type="button" data-action="add-text">Textkanal hinzufügen</button>':'')+'<button class="text-button danger-link" type="button" data-action="remove">Aus Entwurf entfernen</button></div><p class="inline-error" id="inspectorError" role="alert" hidden></p></form>';
    $('inspectorForm').addEventListener('submit', saveInspector);
  }
  function saveInspector(event) {
    event.preventDefault(); const item=selectedItem(); if(!item) return;
    const name=$('itemName').value.trim();
    if (!name) { $('inspectorError').hidden=false; $('inspectorError').textContent='Bitte gib einen Namen ein.'; return; }
    const nextType=$('itemType')?.value, nextCat=$('itemCategory')?.value, color=$('roleColor')?.value;
    const roleIds=[...$('inspector').querySelectorAll('input[name=role]:checked')].map(el=>el.value);
    change(()=>{
      item.name=name;
      if(selection.kind==='channel') {
        item.type=nextType; item.role_ids=roleIds;
        const old=draft.categories.find(c=>c.channels.includes(item)), target=draft.categories.find(c=>c.id===nextCat);
        if(old!==target) {old.channels=old.channels.filter(ch=>ch!==item);target.channels.push(item);}
      }
      if(selection.kind==='role') item.color=color;
    });
    toast('Änderung im Entwurf übernommen.');
  }
  function openDialog(title, body, footer, action) {
    $('dialogTitle').textContent=title; $('dialogBody').innerHTML=body; $('dialogFooter').innerHTML=footer;
    pendingDialogAction=action || null; $('dialog').showModal();
  }
  const cancelButton='<button class="button" data-action="close-dialog">Abbrechen</button>';
  function confirmChange(title,message,action) {
    openDialog(title,'<p>'+escapeHTML(message)+'</p>',cancelButton+'<button class="button primary" data-action="confirm-dialog">Bestätigen</button>',action);
  }
  function removeSelected() {
    const item=selectedItem(); if(!item) return;
    confirmChange('„'+item.name+'“ entfernen?',selection.kind==='category'?'Die Kategorie und ihre Kanäle werden aus dem Entwurf entfernt. Das lässt sich rückgängig machen.':'Dieser Baustein wird nur aus dem lokalen Entwurf entfernt. Auf Discord ändert sich nichts.',()=>{
      change(()=>{
        if(selection.kind==='category') draft.categories=draft.categories.filter(c=>c.id!==item.id);
        if(selection.kind==='role') {
          draft.roles=draft.roles.filter(r=>r.id!==item.id);
          draft.categories.forEach(c=>c.channels.forEach(ch=>{ch.role_ids=ch.role_ids.filter(id=>id!==item.id);}));
        }
        if(selection.kind==='channel') draft.categories.forEach(c=>{c.channels=c.channels.filter(ch=>ch.id!==item.id);});
        selection=null;
      });
    });
  }
  function add(kind) {
    $('addMenu').hidden=true; $('addButton').setAttribute('aria-expanded','false');
    change(()=>{
      if(kind==='category') {
        const cat={id:uid(),name:'Neue Kategorie',x:280+(draft.categories.length%2)*320,y:Math.max(40,...draft.categories.map(c=>c.y+nodeHeight(c)+40)),channels:[]};
        draft.categories.push(cat); selection={kind:'category',id:cat.id};
      } else if(kind==='role') {
        const role={id:uid(),name:'Neue Rolle',color:'#9e95c7'};draft.roles.push(role); selection={kind:'role',id:role.id};
      } else {
        let cat=draft.categories.find(c=>c.id===selection?.id || c.channels.some(ch=>ch.id===selection?.id)) || draft.categories.at(-1);
        if(!cat) {cat={id:uid(),name:'Allgemein',x:280,y:40,channels:[]};draft.categories.push(cat);}
        const ch={id:uid(),name:kind==='voice'?'Neuer Sprachkanal':'neuer-kanal',type:kind==='voice'?'voice':'text',role_ids:[]};cat.channels.push(ch);selection={kind:'channel',id:ch.id};
      }
    });
    if(kind==='category') fit();
    $('itemName')?.focus(); $('itemName')?.select();
  }
  function undo(redo=false) {
    const source=redo?redoStack:undoStack, dest=redo?undoStack:redoStack;
    if(!source.length) return; dest.push(clone(draft)); draft=source.pop(); dirty=true; selection=null; render();
  }
  async function loadDraft(nextScope='local') {
    if(busy)return;
    const requestGeneration=++generation;
    busy=true;operation='Entwurf wird geladen …'; updateStatus(); $('builderError').hidden=true;
    try {
      const data=await api('/api/studio/draft?scope='+encodeURIComponent(nextScope));
      if(requestGeneration!==generation) return;
      scope=nextScope;loaded=true;draft=data.draft || template(); revision=data.revision; saved=!!data.draft; dirty=false;
      $('guildPicker').value=scope;
      $('workspaceName').textContent=guilds.find(g=>g.id===scope)?.name || 'Lokaler Entwurf';
      $('builderNote').textContent=scope==='local'?'Änderungen werden als Entwurf auf diesem Gerät gespeichert.':'Entwurf für '+(guilds.find(g=>g.id===scope)?.name || scope)+'. Speichern verändert den Server noch nicht.';
      undoStack=[];redoStack=[];selection=null;render();requestAnimationFrame(fit);
    } catch(e) {
      $('guildPicker').value=scope;
      $('builderError').textContent='Entwurf konnte nicht geladen werden: '+e.message; $('builderError').hidden=false;
    } finally {if(requestGeneration===generation){busy=false;updateStatus();}}
  }
  async function saveDraft() {
    if(busy || !loaded) return;
    busy=true;operation='Entwurf wird gespeichert …'; updateStatus();
    const version=JSON.stringify(draft), savingScope=scope;
    try {
      const data=await api('/api/studio/draft?scope='+encodeURIComponent(savingScope),{method:'PUT',body:JSON.stringify({revision,draft})});
      if(scope!==savingScope) return;
      revision=data.revision;saved=true;dirty=JSON.stringify(draft)!==version;
      toast('Entwurf lokal gespeichert.');
    } catch(e) {toast(e.message,true);}
    finally {busy=false;updateStatus();}
  }
  function preview() {
    openDialog('Vorschau der Server-Struktur',
      '<div class="notice">'+icon('info')+'<p>Vorschau deines Entwurfs. Beim Anwenden werden die bestehenden Serverkanäle gelöscht und neu erstellt. Nachrichten werden nicht übernommen.</p></div>'+
      draft.categories.map(c=>'<section class="preview-category"><h3>'+escapeHTML(c.name)+'</h3>'+c.channels.map(ch=>'<p>'+ (ch.type==='voice'?'Sprachkanal: ':'# ')+escapeHTML(ch.name)+'<br><small>'+(ch.role_ids.length?'Zugriff: '+ch.role_ids.map(id=>escapeHTML(draft.roles.find(r=>r.id===id)?.name || '')).join(', '):'Zugriff: Alle Mitglieder')+'</small></p>').join('')+'</section>').join(''),
      '<button class="button" data-action="close-dialog">Schließen</button><button class="button primary" data-action="export">'+icon('download')+'JSON exportieren</button>');
  }
  async function exportDraft() {
    if(native){
      try{const result=await nativeCall('EXPORT','/app/export',JSON.stringify(draft,null,2));if(result.saved)toast('Entwurf als JSON exportiert.');}
      catch(e){toast(e.message,true);}return;
    }
    const blob=new Blob([JSON.stringify(draft,null,2)],{type:'application/json'});const url=URL.createObjectURL(blob), a=document.createElement('a');
    a.href=url;a.download='novacord-entwurf.json';a.click();setTimeout(()=>URL.revokeObjectURL(url),1000);toast('Entwurf als JSON exportiert.');
  }
  const modules=[
    ['verify','shield','Verifizierung','Mitglieder über einen Discord-Button freischalten.','Im Bot vorhanden · Einrichtung über /einrichten'],
    ['tempvoice','voice','Temporäre Sprachkanäle','Beim Beitritt einen eigenen Sprachkanal erstellen.','Im Bot vorhanden · Einrichtung über /einrichten'],
    ['economy','coins','Economy','Guthaben, tägliche Belohnung und Minispiele.','Im Bot vorhanden · Slash-Befehle'],
    ['moderation','shield','Moderation','Nachrichten verwalten und deine Community schützen.','Teilweise implementiert · /clear vorhanden'],
    ['tickets','ticket','Tickets','Support-Anfragen mit Formular, Claim und Transkript.','Einrichtung über einen Ticket-Kanal'],
    ['welcome','users','Willkommen','Begrüßungen und Rollen für neue Mitglieder.','An den Server-Setup gebunden']
  ];
  function renderModules() {
    $('moduleGrid').innerHTML=modules.map(m=>'<article class="module-card"><header>'+icon(m[1])+'<h2>'+m[2]+'</h2></header><p>'+m[3]+'</p><footer>'+m[4]+'</footer></article>').join('');
  }
  async function refreshStatus(showFeedback=false) {
    try {
      const [status,list]=await Promise.all([api('/api/setup-status'),api('/api/guilds')]);
      setup=status;guilds=list.guilds || [];
      $('connectionDot').classList.toggle('online',!!status.online);
      $('connectionText').textContent=status.online?'Bot verbunden':status.configured?'Bot offline':'Bot nicht verbunden';
      $('connectionSub').textContent=status.online?guilds.length+' Server verfügbar':status.configured?'Verbindung in den Einstellungen starten':'Entwürfe sind offline möglich';
      $('settingsStatus').textContent=status.online?'Mit Discord verbunden.':status.configured?'Zugangsdaten gespeichert. Verbindung jetzt starten.':'Noch keine Zugangsdaten hinterlegt.';
      if(document.activeElement!==$('appId'))$('appId').value=status.app_id || '';
      if(document.activeElement!==$('botStatus'))$('botStatus').value=status.status_text || '';
      $('tokenHint').textContent=status.configured?'Ein Token ist bereits gespeichert. Leer lassen, um es beizubehalten.':'Das Token findest du im Discord Developer Portal unter „Bot“.';
      $('botToken').required=!status.configured;
      $('guildPicker').innerHTML='<option value="local">Lokaler Entwurf</option>'+guilds.map(g=>'<option value="'+escapeHTML(g.id)+'">'+escapeHTML(g.name)+'</option>').join('');
      if(![...$('guildPicker').options].some(o=>o.value===scope)){
        const option=document.createElement('option');option.value=scope;option.textContent=scope+' (nicht verbunden)';$('guildPicker').append(option);
      }
      $('guildPicker').value=scope;updateStatus();
      if(showFeedback) toast(status.online?'Discord-Verbindung bestätigt.':'Status aktualisiert. Der Bot ist offline.');
    } catch(e) {
      $('connectionText').textContent='Engine nicht erreichbar';$('connectionSub').textContent='Status erneut prüfen';$('settingsStatus').textContent=e.message;
      if(showFeedback) toast(e.message,true);
    }
  }
  function navigate(page) {
    page=['builder','modules','settings'].includes(page)?page:'builder';currentPage=page;
    for(const name of ['builder','modules','settings']) $('page-'+name).hidden=name!==page;
    document.querySelectorAll('[data-page]').forEach(a=>{a.classList.toggle('active',a.dataset.page===page);if(a.dataset.page===page)a.setAttribute('aria-current','page');else a.removeAttribute('aria-current');});
    $('breadcrumbTitle').textContent={builder:'Server einrichten',modules:'Module',settings:'Bot-Verbindung'}[page];
    document.querySelector('.app').classList.remove('menu-open');
    if(page==='builder') requestAnimationFrame(fit);
  }
  const actions={
    save:saveDraft,preview,deploy:confirmDeploy,connect:connectBot,export:exportDraft,refresh:()=>refreshStatus(true),
    'add-menu':()=>{$('addMenu').hidden=!$('addMenu').hidden;$('addButton').setAttribute('aria-expanded',String(!$('addMenu').hidden));},
    'close-add':()=>{$('addMenu').hidden=true;$('addButton').setAttribute('aria-expanded','false');$('addButton').focus();},
    'close-inspector':()=>{selection=null;render();},
    'add-category':()=>add('category'),'add-text':()=>add('text'),'add-voice':()=>add('voice'),'add-role':()=>add('role'),
    remove:removeSelected,undo:()=>undo(),redo:()=>undo(true),
    template:()=>confirmChange('Community-Vorlage laden?','Die Vorlage ersetzt den aktuellen Entwurf. Über Rückgängig kannst du deine bisherigen Änderungen wiederherstellen.',()=>{change(()=>{draft=template();selection=null;});$('addMenu').hidden=true;fit();}),
    'zoom-in':()=>zoom(1.15),'zoom-out':()=>zoom(1/1.15),fit,
    flow:()=>setView('flow'),list:()=>setView('list'),
    'close-dialog':()=>{$('dialog').close();pendingDialogAction=null;},
    'confirm-dialog':()=>{const action=pendingDialogAction;$('dialog').close();pendingDialogAction=null;action?.();},
    'show-token':()=>{const input=$('botToken');input.type=input.type==='password'?'text':'password';document.querySelector('[data-action="show-token"]').setAttribute('aria-label',input.type==='password'?'Token anzeigen':'Token verbergen');},
    menu:()=>{const opened=document.querySelector('.app').classList.toggle('menu-open');document.querySelector('[data-action=menu]').setAttribute('aria-expanded',String(opened));}
  };
  function zoom(factor) {
    const old=viewport.scale, next=Math.max(.35,Math.min(1.8,old*factor)), r=$('canvas').getBoundingClientRect();
    viewport.x=r.width/2-(r.width/2-viewport.x)*next/old;viewport.y=r.height/2-(r.height/2-viewport.y)*next/old;viewport.scale=next;transform();
  }
  function setView(view) {
    currentView=view;$('canvas').hidden=view!=='flow';$('canvasControls').hidden=view!=='flow';$('listView').hidden=view!=='list';
    document.querySelectorAll('.segmented button').forEach(b=>{const active=b.dataset.action===view;b.classList.toggle('selected',active);b.setAttribute('aria-pressed',String(active));});
    if(view==='flow') requestAnimationFrame(fit);
  }
  document.addEventListener('click',event=>{
    const selected=event.target.closest('[data-select]');
    if(selected){selection={kind:selected.dataset.select,id:selected.dataset.id};render();return;}
    const button=event.target.closest('[data-action]');
    if(button && !button.disabled) actions[button.dataset.action]?.();
  });
  $('draftName').addEventListener('change',()=>{const name=$('draftName').value.trim();if(!name){$('draftName').value=draft.name;return;}change(()=>{draft.name=name;});});
  $('guildPicker').addEventListener('change',event=>{
    const next=event.target.value;
    if(dirty) {event.target.value=scope;confirmChange('Arbeitsbereich wechseln?','Ungespeicherte Änderungen bleiben beim Wechsel nicht erhalten. Speichere sie vorher, wenn du sie behalten möchtest.',()=>{event.target.value=next;loadDraft(next);});}
    else loadDraft(next);
  });
  $('credentialsForm').addEventListener('submit',async event=>{
    event.preventDefault();$('saveCredentials').disabled=true;$('credentialsError').hidden=true;
    try {
      await api('/api/save-credentials',{method:'POST',body:JSON.stringify({token:$('botToken').value.trim(),app_id:$('appId').value.trim(),status:$('botStatus').value.trim()})});
      $('botToken').value='';await refreshStatus();toast('Zugangsdaten gespeichert. Verbindung jetzt starten.');
    } catch(e){$('credentialsError').textContent=e.message;$('credentialsError').hidden=false;}
    finally{$('saveCredentials').disabled=false;}
  });
  let gesture=null;
  $('canvas').addEventListener('pointerdown',event=>{
    if(event.button!==0 || event.target.closest('button,input,select'))return;
    const handle=event.target.closest('[data-drag]');
    const cat=handle?draft.categories.find(c=>c.id===handle.dataset.drag):null;
    if(!cat && event.target.closest('.flow-node'))return;
    gesture={id:event.pointerId,startX:event.clientX,startY:event.clientY,cat,x:cat?cat.x:viewport.x,y:cat?cat.y:viewport.y,moved:false};
    $('canvas').setPointerCapture(event.pointerId);$('canvas').classList.add('panning');
  });
  $('canvas').addEventListener('pointermove',event=>{
    if(!gesture)return;const dx=event.clientX-gesture.startX,dy=event.clientY-gesture.startY;
    if(!gesture.moved && Math.abs(dx)+Math.abs(dy)>4){gesture.moved=true;if(gesture.cat)checkpoint();}
    if(!gesture.moved)return;
    if(gesture.cat){
      const c=gesture.cat;c.x=Math.max(0,Math.min(2400,Math.round((gesture.x+dx/viewport.scale)/8)*8));c.y=Math.max(0,Math.min(2400,Math.round((gesture.y+dy/viewport.scale)/8)*8));
      const node=document.querySelector('[data-node="'+c.id+'"]');node.style.left=c.x+'px';node.style.top=c.y+'px';wires();
    } else {viewport.x=gesture.x+dx;viewport.y=gesture.y+dy;transform();}
  });
  function endGesture(){if(gesture?.cat && gesture.moved){dirty=true;updateStatus();}gesture=null;$('canvas').classList.remove('panning');}
  $('canvas').addEventListener('pointerup',endGesture);$('canvas').addEventListener('pointercancel',endGesture);
  $('canvas').addEventListener('wheel',event=>{event.preventDefault();if(event.ctrlKey||event.metaKey)zoom(event.deltaY<0?1.08:1/1.08);else{viewport.x-=event.deltaX;viewport.y-=event.deltaY;transform();}},{passive:false});
  document.addEventListener('dragstart',event=>{const ch=event.target.closest('[data-select="channel"]');if(ch){event.dataTransfer.setData('text/plain',ch.dataset.id);event.dataTransfer.effectAllowed='move';}});
  document.addEventListener('dragover',event=>{if(event.target.closest('[data-drop]'))event.preventDefault();});
  document.addEventListener('drop',event=>{
    const target=event.target.closest('[data-drop]');if(!target)return;event.preventDefault();
    const id=event.dataTransfer.getData('text/plain'),from=draft.categories.find(c=>c.channels.some(ch=>ch.id===id)),to=draft.categories.find(c=>c.id===target.dataset.drop);
    if(!from||!to||from===to)return;
    change(()=>{const ch=from.channels.find(ch=>ch.id===id);from.channels=from.channels.filter(ch=>ch.id!==id);to.channels.push(ch);});
  });
  document.addEventListener('keydown',event=>{
    if(event.key==='Escape'){selection=null;$('inspector').hidden=true;$('addMenu').hidden=true;document.querySelector('.app').classList.remove('menu-open');}
    if(event.target.matches('input,select,textarea') || $('dialog').open)return;
    if((event.ctrlKey||event.metaKey)&&event.key.toLowerCase()==='z'){event.preventDefault();undo(event.shiftKey);}
    if((event.ctrlKey||event.metaKey)&&event.key.toLowerCase()==='s'){event.preventDefault();saveDraft();}
    const handle=event.target.closest('[data-drag]');
    if(handle && ['ArrowUp','ArrowDown','ArrowLeft','ArrowRight'].includes(event.key)){
      event.preventDefault();const c=draft.categories.find(c=>c.id===handle.dataset.drag);
      change(()=>{c.x=Math.max(0,Math.min(2400,c.x+(event.key==='ArrowRight'?16:event.key==='ArrowLeft'?-16:0)));c.y=Math.max(0,Math.min(2400,c.y+(event.key==='ArrowDown'?16:event.key==='ArrowUp'?-16:0)));});
      document.querySelector('[data-drag="'+c.id+'"]').focus();
    }
  });
  window.addEventListener('hashchange',()=>navigate(location.hash.slice(1)));
  window.addEventListener('beforeunload',event=>{if(dirty){event.preventDefault();event.returnValue='';}});
  let resizeTimer;window.addEventListener('resize',()=>{clearTimeout(resizeTimer);resizeTimer=setTimeout(fit,150);});
  async function connectBot() {
    $('connectBot').disabled=true;
    $('settingsStatus').textContent='Verbindung mit Discord wird hergestellt …';
    try{await api('/api/bot/connect',{method:'POST'});await refreshStatus();toast('Bot mit Discord verbunden.');}
    catch(e){$('settingsStatus').textContent=e.message;toast(e.message,true);}
    finally{$('connectBot').disabled=false;}
  }
  function confirmDeploy() {
    if(busy || scope==='local' || !setup.online)return;
    const guild=guilds.find(g=>g.id===scope);if(!guild)return;
    openDialog('Server-Struktur ersetzen',
      '<div class="notice destructive">'+icon('info')+'<p>Alle bestehenden Kanäle und ihre Nachrichten auf <strong>'+escapeHTML(guild.name)+'</strong> werden gelöscht. Kategorien, Kanäle und Rollen werden aus diesem Entwurf neu erstellt. Das lässt sich nicht rückgängig machen.</p></div><label for="deployConfirm">Zur Bestätigung den Servernamen eingeben</label><input id="deployConfirm" autocomplete="off" placeholder="'+escapeHTML(guild.name)+'"><p id="deployError" class="inline-error" role="alert" hidden></p>',
      '<button class="button" data-action="close-dialog">Abbrechen</button><button class="button danger" id="confirmDeploy">Server ersetzen</button>');
    const button=$('confirmDeploy');button.disabled=true;
    $('deployConfirm').addEventListener('input',()=>{button.disabled=$('deployConfirm').value!==guild.name;});
    button.onclick=async()=>{
      button.disabled=true;busy=true;operation='Server wird eingerichtet …';updateStatus();
      try{
        const data=await api('/api/guilds/deploy',{method:'POST',body:JSON.stringify({guild_id:scope,server_name_confirm:$('deployConfirm').value,draft:clone(draft)})});
        $('dialog').close();toast(data.message || 'Server-Struktur angewendet.');
      }catch(e){$('deployError').textContent=e.message;$('deployError').hidden=false;button.disabled=false;}
      finally{busy=false;updateStatus();}
    };
  }
  window.novacordRequestClose=()=>{
    if(busy){toast('Bitte den laufenden Vorgang zuerst abschließen.',true);return;}
    const close=()=>nativeCall('CLOSE','/app/close');
    if(dirty)confirmChange('Ungespeicherte Änderungen verwerfen?','Der Entwurf wurde geändert. Speichere ihn vor dem Schließen, wenn du ihn behalten möchtest.',close);else close();
  };
  fillIcons();renderModules();render();navigate(location.hash.slice(1));loadDraft();refreshStatus();
  if(window.innerWidth<900)setView('list');
})();
