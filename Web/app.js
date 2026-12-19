'use strict';
const $ = s => document.querySelector(s);
const modal = $('#modal');
const content = $('#content');
const T = TaskMatcher;
const esc = s => String(s ?? '').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const blueprints = ['search','pen','mic','grid','list','route','sliders','test'];
let systemLanguages;
const symbols = {codex:'⌘',claude:'✳',gemini:'✦',cursor:'◩',dsh:'D',qoder:'Q','qoder-cn':'Q',workbuddy:'W','workbuddy-ai':'W'};
let data={skills:[],clients:[],inventory:{}}, page='studio', draft, saved=[], editor, dirty=false;
let query='', filter='all', preview=[], busy=false, timer, assignments=[], showAll=false;
const initial = (prompt,template,targets) => ({
  prompt, template, targets:targets || [data.clients.find(c=>c.detected)?.id || 'codex'],
  ...T.match(prompt,data.skills,template)
});
const client = id => data.clients.find(c=>c.id===id);
const clientName = id => client(id)?.label || (['shared','builtin'].includes(id)?t(id):id);
const skill = name => data.skills.find(s=>s.name===name);
const names = () => Plan.unique(draft.stages.flatMap(s=>s.skills));
const selected = actual => actual ? ' selected' : '';
const disabled = val => val ? ' disabled' : '';
function language(pref){
  I18n.set(pref,systemLanguages);
  if(nativeHost) bridge('menu',{labels:Catalog.ui[I18n.lang]}).catch(fail);
}
const shortPath = path => path?.replace(/^(?:\/(?:Users|home)\/[^/]+|[a-z]:\\Users\\[^\\]+)/i,'~') || '';
function badge(id) { return '<span class="badge '+esc(id)+'">'+(symbols[id] || '·')+'</span>'; }
function btn(action,ico,title,cls='',value='',disable=false) {
  return '<button class="'+cls+'" data-a="'+action+'" data-v="'+esc(value)+'"'+disabled(disable)+'>'+(ico?icon(ico,16):'')+esc(title)+'</button>';
}
function square(action,ico,title,value='',disable=false) {
  return '<button class="square" title="'+esc(title)+'" aria-label="'+esc(title)+'" data-a="'+action+'" data-v="'+esc(value)+'"'+disabled(disable)+'>'+icon(ico,16)+'</button>';
}
function notify(message,error=false) {
  clearTimeout(timer);
  $('#toast').className='show'+(error?' issue':'');
  $('#toast').innerHTML=icon(error?'warn':'check')+'<span>'+esc(message)+'</span>';
  timer=setTimeout(()=>$('#toast').className='',error?6000:3000);
}
function fail(error){
  const msg=I18n.message(error);
  if(modal.open && modal.querySelector('.dialog-error')) {
    const alert=modal.querySelector('.dialog-error');
    alert.textContent=msg;alert.hidden=false;
  } else notify(msg,true);
}
function saveNow() {
  return bridge('save',{state:JSON.parse(JSON.stringify({version:2,draft,saved,dirty,language:I18n.preference}))});
}
function persist() { return saveNow().catch(fail); }
function renderNav(){
  const links = [['studio','layers'],['discover','compass'],['library','grid'],['clients','monitor'],['saved','save']];
  const counts = {library:data.skills.length,clients:data.clients.filter(c=>c.detected).length,saved:saved.length};
  $('#rail').innerHTML = `<div class="brand"><img width="32" src="Mark.svg" alt="">Taskloom</div>
    <div class="side-body"><nav>${links.map(([id,ico])=>`<button class="nav ${page===id?'active':''}" data-a="page" data-v="${id}">${icon(ico,18)}${t(id)}${counts[id]!=null?'<small>'+counts[id]+'</small>':''}</button>`).join('')}</nav>
    <div class="divider"></div><div class="kicker">${t('presets')}</div>
    ${T.templates.map((t,i)=>`<button class="template ${draft.template===t.id && page==='studio'?'current':''}" title="${esc(t.subtitle)}" data-a="template" data-v="${i}"><span class="tone t${i%6}">${icon(blueprints[i],15)}</span><span>${esc(t.title)}</span></button>`).join('')}
    ${saved.length?'<div class="divider"></div><div class="kicker">'+t('recent')+'</div>'+saved.slice(0,4).map((d,i)=>btn('load','history',d.title,'recent',i)).join(''):''}</div>
    <label class="language">${icon('compass',16)}<select id="language" aria-label="${t('language')}">
      ${Object.entries({auto:t('auto'), ...I18n.choices}).map(([id,label])=>`<option value="${id}"${selected(I18n.preference===id)}>${esc(label)}</option>`).join('')}</select></label>
    <button data-a="info"  class="foot"><span class="secure">${icon('lock',16)}</span><span>${t('local')}<small>Taskloom 0.2.0</small></span>${icon('info',15)}</button>`;
}
function renderBar(){
  $('#bar').innerHTML=`<div class="crumb">${icon('home',16)}<span>${t('home')}</span>${icon('right',13)}<b>${t(page)}</b></div>
    <div class="actions">${previous && page==='studio'?square('restore','undo',t('restore')): ''}${square('refresh','refresh',t('refresh'))}<i></i>
      ${page==='studio'?btn('save','save',t('saveFlow'),'ghost','',!draft.stages.length || dirty):''}
      ${btn('new','plus',t('new'),'outline')}</div>`;
}
function render(reset=false) {
  renderNav();renderBar();
  if(page==='studio') studio();
  else if(page==='library') library();
  else if(page==='clients') clients();
  else if(page==='discover') discover();
  else historyPage();
  if(reset) $('#scroll').scrollTop=0;
}
function chip(name) {
  const found=skill(name);
  return `<span title="${esc(name)}" class="chip ${!found||found.conflict?'attention':''}">${icon(found?.conflict||!found?'warn':'box',12)}${esc(T.label(name))}${!found?' · '+t('missing'):''}</span>`;
}
function stageIcon(s,i) {
  const kind = i===draft.stages.length-1?3:i%4;
  return '<span class="phase t'+kind+'">'+icon(['compass','pen','grid','test'][kind],20)+'</span>';
}
function studio(){
  content.innerHTML=`<section class="hero">${weave()}
    <div class="hello"><h1>${t('headline')}</h1><span>${t('prompt')}</span></div>
    <div class="composer"><textarea id="prompt" aria-label="${t('prompt')}" maxlength="3500" rows="2" spellcheck="false" placeholder="${t('prompt')}">${esc(draft.prompt)}</textarea>
    <div class="composer-foot"><span class="match-status" id="match-status"></span>
       <span class="shortcut">${shortcut} ↵</span>${btn('match','stars',t('match'),'primary')}</div></div></section>
    <div class="split">
      <section><div class="section-head"><h2>${t('stages')} <span class="stage-count">${draft.stages.length}</span></h2>
        ${btn('add','plus',t('addStage'),'small-action')}</div>
        <div class="flow">${draft.stages.map((s,i)=>`<article class="step">
          <div class="line"><span>${String(i+1).padStart(2,'0')}</span></div>
          <button class="stage" data-a="edit" data-v="${i}" title="${t('editStage')}">
            ${stageIcon(s,i)}
            <div class="stage-inner"><div class="stage-title"><h3>${esc(s.title)}</h3><em>${esc(s.role)}</em>${s.client?'<b>'+esc(clientName(s.client))+'</b>':''}</div>
              <p>${esc(s.goal)}</p><div class="chips">${s.skills.map(chip).join('')||'<span class="unmatched">＋ '+t('pick')+'</span>'}
              ${s.model?'<span class="chip">'+esc(s.model)+'</span>':''}${s.mcps?.length?'<span class="chip">'+s.mcps.length+' MCP</span>':''}</div></div>
            <span class="pencil">${icon('sliders',16)}</span></button>
        </article>`).join('') || empty('layers',t('blank'),t('manual'))}</div>
      </section>
      <section><div class="section-head"><h2>${t('targets')}</h2>${btn('page','',t('manage'),'small-action','clients')}</div>
        <div class="destinations" id="targets"></div>
        <div class="handoff"><div>${icon('copy',18)}<b>${t('brief')}</b></div>
        <p>${t('handoff')}</p>
        ${btn('instructions','copy',t('viewBrief'),'outline block','',!draft.stages.length||dirty)}</div>
      </section>
    </div>`;
  matchStatus();targets();
}
function matchStatus() {
  $('#match-status').innerHTML = dirty?(draft.stages.length?t('changed')+btn('reuse','',t('reuse'),'reuse'):t('prompt')):
    (draft.stages.length?'<span class="dot"></span>'+t('matched',names().length):icon('grid',13)+t('nSkills',data.skills.length));
}
function targets(){
  const grouped = Plan.groups(draft);
  const items = data.clients.filter(c=>showAll || c.detected || draft.targets.includes(c.id) || grouped.some(g=>g.client===c.id));
  const rows=items.map(c=>{
    const targeted = draft.targets.includes(c.id);
    const fixed=draft.stages.some(s=>s.client===c.id);
    const group=grouped.find(g=>g.client===c.id);
    const missing=group?.names.filter(n=>!c.installed.includes(n)).length||0;
    const status = group && group.names.length ? (missing?t('need',missing):t('ready')) : c.detected ? t('nSkills',c.installed.length):t('absent');
    return `<button class="dest ${targeted?'chosen':''}" data-a="target" data-v="${c.id}" aria-pressed="${targeted}">
        ${badge(c.id)}<span class="dest-label">${esc(c.label)}${fixed?'<small>'+t('assigned')+'</small>':''}</span><small>${status}</small>
        <span class="checkbox">${targeted?icon('check',12):''}</span></button>`;
  }).join('');
  const extra = data.clients.length - items.length;
  $('#targets').innerHTML=rows+(extra||showAll?btn('more',showAll?'rise':'down',showAll?t('collapse'):t('more',extra),'more'):'')+
    `<div class="target-footer"><div class="sync-label">${t('sync')}<span>${t('targetsCount',grouped.length)}</span></div>
    ${btn('preview','sync',t('preview'),'ink block','',dirty||!grouped.length||!names().length)}
    <small>${t('previewNote')}</small></div>`;
}
function empty(ico,title,note) {
  return '<div class="empty">'+icon(ico,30)+'<h3>'+esc(title)+'</h3><p>'+esc(note)+'</p></div>';
}
function heading(title,note,action='') {
  return `<div class="page-head head-flex"><div><h1>${esc(title)}</h1><p>${esc(note)}</p></div>${action}</div>`;
}
function discover(){
  content.innerHTML=heading(t('discover'),t('exploreHelp'))+
  '<div class="client-grid">'+T.templates.map((row,i)=>{
    const count=Plan.unique(row.stages.flatMap(s=>s.skills)).length;
    return `<button class="skill-card workflow" data-a="details" data-v="${i}">
      <div class="head-flex"><span class="phase t${i%6}">${icon(blueprints[i],20)}</span>
        <h2>${esc(row.title)}</h2><small>${icon('right',16)}</small></div>
      <p>${esc(row.subtitle)}</p>
      <div class="source-row"><span dir="ltr">${esc(row.source.repo)}</span><span>${t('nStages',row.stages.length)} · ${t('nSkills',count)}</span></div>
    </button>`;
  }).join('')+'</div>';
}
function templateDetails(i){
  const row=T.templates[i];
  dialog(row.title,`<div class="eyebrow">${t('sample')}</div>
    <p class="sample copyable">${esc(row.prompt)}</p>
    ${row.stages.map((s,j)=>`<div class="template-line"><b>${j+1} · ${esc(s.title)}</b>
      <p>${esc(s.goal)}</p><div class="chips">${s.skills.map(chip).join('')}</div></div>`).join('')}
    <div class="source-item"><b>${t('source')} · <bdi>${esc(row.source.repo)}</bdi> · ${esc(row.source.license)}</b>
      <code dir="ltr">${esc(row.source.url)}</code></div>`,
    btn('copyLink','copy',t('copyLink'),'ghost',i)+'<span class="spacer"></span>'+btn('template','plus',t('useTemplate'),'primary',i),'wide');
}
function library(){
  const conflicts=data.skills.filter(s=>s.conflict).length;
  content.innerHTML=heading(t('library'),t('merged',data.skills.length),btn('refresh','refresh',t('refresh'),'outline'))+
    `<div class="controls"><label class="search">${icon('search',17)}<input id="query" type="search" placeholder="${t('search')}" value="${esc(query)}"></label>
    <select id="filter" aria-label="${t('filter')}">${[['all',t('all')],['picked',t('picked')],['conflict',t('conflict')+' · '+conflicts],['builtin',t('builtin')],['shared',t('shared')],...data.clients.filter(c=>c.detected).map(c=>[c.id,c.label])].map(([id,label])=>`<option value="${id}"${selected(filter===id)}>${esc(label)}</option>`).join('')}</select>
    ${conflicts?btn('conflicts','warn',t('conflict')+' · '+conflicts,'ghost mild'):''}</div><div id="list"></div>`;
  skillList();
}
function searchSkills(q) {
  const needle=q.trim().toLowerCase();
  return data.skills.filter(s=>[s.name,T.label(s.name),T.describe(s)].join(' ').toLowerCase().includes(needle));
}
function skillList() {
  const used=names();
  const items=searchSkills(query).filter(s=>filter==='all'||(filter==='picked'&&used.includes(s.name))||(filter==='conflict'&&s.conflict)||s.sources.includes(filter));
  $('#list').innerHTML=items.length?`<div class="gallery">${items.map(s=>`
    <button class="skill-card" data-a="skill" data-v="${esc(s.name)}"><div class="head-flex">
      <span class="tone t${s.name.length%6}">${icon('box',16)}</span><h3>${esc(T.label(s.name))}</h3>${s.conflict?'<small class="mild">'+t('conflict')+'</small>':used.includes(s.name)?'<small class="accent">'+t('inUse')+'</small>':''}</div>
      <p>${esc(T.describe(s) || s.name)}</p>
      <div class="source-row">${s.sources.map(clientName).map(esc).join(' · ')}</div></button>`).join('')}</div>`:empty('search',t('noMatch'),t('tryAgain'));
}
function clients(){
  const connected=data.clients.filter(c=>c.detected);
  content.innerHTML=heading(t('clients'),t('folders',connected.length),btn('refresh','refresh',t('refresh'),'outline'))+
   '<div class="client-grid">'+[...connected,...data.clients.filter(c=>!c.detected)].map(c=>{
     const x=data.inventory?.[c.id];
     const meta=(heading,list)=>'<div class="meta"><small>'+heading+'</small><div>'+ (list?.map(v=>'<span class="chip">'+esc(v)+'</span>').join('')||'<small>'+t('unknown')+'</small>')+'</div></div>';
     return `<article class="client-card">
       <div class="client-head">${badge(c.id)}<h3>${esc(c.label)}</h3><small>${c.detected?'<span class="dot"></span> '+t('detected'):t('absent')}</small></div>
       <div class="path">${esc(shortPath(c.path))}</div>
       ${c.detected?'<div class="meta"><small>'+t('library')+'</small><span>'+t('managed',c.installed.length,c.managed.length)+'</span></div>'+meta(t('model'),x?.models)+meta('MCP',x?.mcps):'<p>'+t('absentText')+'</p>'}
       <div class="card-actions">${c.managed.length?square('release','trash',t('release'),c.id):''}${c.canUndo?btn('undo','undo',t('undoSync'),'ghost',c.id):''}
       ${c.installed.length?square('reveal','folder',t('reveal'),c.id):''}
       ${btn('useClient',draft.targets.includes(c.id)?'check':'plus',draft.targets.includes(c.id)?t('targeted'):t('use'),'outline',c.id,draft.targets.includes(c.id))}</div></article>`;
   }).join('')+'</div>';
}
function historyPage(){
  content.innerHTML=heading(t('saved'),t('savedHelp'),btn('page','layers',t('back'),'outline','studio'))+
   (saved.length?'<div class="client-grid">'+saved.map((d,i)=>`<article class="saved-card">
   <div class="head-flex"><h3>${esc(d.title)}</h3>${square('delete','trash',t('delete'),i)}</div>
   <p>${esc(d.prompt) || t('custom')}</p><div class="chips">${d.stages.map(s=>'<span class="chip">'+esc(s.title)+'</span>').join('')}</div>
   <div class="card-actions"><small>${t('nStages',d.stages.length)} · ${new Date(d.date).toLocaleDateString(I18n.lang)}</small>${btn('load','arrow',t('load'),'outline',i)}</div></article>`).join('')+'</div>':
    empty('save',t('noneSaved'),t('saveHint')));
}
function dialog(title,body,footer='',cls=''){
  modal.className=cls;
  modal.innerHTML=`<div class="dialog-head"><h2 id="modal-title">${esc(title)}</h2>${square('close','close',t('close'))}</div>
    <div class="dialog-body">${body}</div><div class="dialog-error" role="alert" hidden></div>
    ${footer?'<div class="dialog-footer">'+footer+'</div>':''}`;
  if(!modal.open)modal.showModal();
  modal.querySelector('.dialog-body').scrollTop=0;
}
const cancel=()=>btn('close','',t('cancel'),'outline');
function skillDetail(name){
  const s=skill(name);
  if(!s)return;
  dialog(T.label(name),`<code>${esc(name)}</code><p class="copyable prose">${esc(T.describe(s) || t('noDesc'))}</p>
     ${s.conflict?'<p class="callout warn">'+t('conflictText')+'</p>':''}
     <div class="eyebrow">${t('sources')}</div>
     ${s.sources.map(id=>'<div class="source-item"><b>'+esc(clientName(id))+'</b><code>'+esc(id==='builtin'?shortPath(s.path):(id==='shared'?'~/.agents/skills':shortPath(client(id)?.path))+'/'+name)+'</code></div>').join('')}
     ${draft.stages.length?'<div class="eyebrow">'+t('addTo')+'</div><select id="add-to">'+draft.stages.map((s,i)=>'<option value="'+i+'">'+(i+1)+' · '+esc(s.title)+'</option>').join('')+'</select>':''}`,
     btn('showSkill','folder',t('showSource'),'ghost',name)+btn('addSkill','plus',t('addToStage'),'primary',name,!draft.stages.length));
}
function editStage(index) {
  const added=index===draft.stages.length;
  const s=editor={index,title:'',role:'',goal:'',skills:[],client:'',model:'',mcps:[],...structuredClone(draft.stages[index]||{})};
  const options=data.clients.map(c=>`<option value="${c.id}"${selected(s.client===c.id)}>${esc(c.label)}${c.detected?'':' ('+t('absent')+')'}</option>`).join('');
  dialog(added?t('addStage'):t('editStage')+' '+(index+1),`
    <div class="form-line"><label>${t('nameStage')}<input id="stage-name" maxlength="100" value="${esc(s.title)}" placeholder="${t('nameStage')}"></label>
    <label>${t('role')}<input id="role" maxlength="100" value="${esc(s.role)}" placeholder="${t('role')}"></label></div>
    <label>${t('goal')}<textarea id="goal" maxlength="500" rows="2" placeholder="${t('goal')}">${esc(s.goal)}</textarea></label>
    <label>${t('client')}<select id="assignee"><option value="">${t('inherit')}</option>${options}</select></label>
    <div id="suggestions"></div>
    <div class="head-flex eyebrow"><b>${t('stageSkills')}</b><small id="picked-count"></small></div>
    <div id="picks"></div>
    <label class="search">${icon('search')}<input id="pick-query" type="search" placeholder="${t('search')}"></label>
    <div class="pick-list" id="pick-list"></div>`,
    (added?'':square('removeStage','trash',t('removeStage'),index)+square('moveUp','rise',t('up'),index,!index)+square('moveDown','fall',t('down'),index,index===draft.stages.length-1))+
    '<span class="spacer"></span>'+cancel()+btn('commitStage','check',added?t('addStage'):t('saveChanges'),'primary'),'wide');
  renderHints();renderPicks();
  if(added)$('#stage-name').focus();
}
function renderHints(){
  const ids=editor.client?[editor.client]:draft.targets;
  const models=Plan.unique(ids.flatMap(id=>data.inventory?.[id]?.models || []).concat(editor.model||[])).filter(Boolean);
  const mcps=Plan.unique(ids.flatMap(id=>data.inventory?.[id]?.mcps || []).concat(editor.mcps));
  $('#suggestions').innerHTML=`<details ${editor.model||editor.mcps.length?'open':''}><summary>${t('suggest')}<small>${t('briefOnly')}</small></summary>
    <label>${t('briefModel')}<select id="model"><option value="">${t('defaultModel')}</option>${models.map(m=>'<option'+selected(editor.model===m)+'>'+esc(m)+'</option>').join('')}</select></label>
    <div class="chips">${mcps.map(m=>btn('mcp',editor.mcps.includes(m)?'check':'plus',m,'tag'+(editor.mcps.includes(m)?' on':''),m)).join('')||'<small>'+t('noMCP')+'</small>'}</div>
    <p>${t('modelHelp')}</p></details>`;
}
function renderPicks(){
  const picks=editor.skills;
  $('#picked-count').textContent=t('selectedCount',picks.length);
  $('#picks').innerHTML=picks.map(n=>btn('pick','close',T.label(n),'tag on',n)).join('') || '<small>'+t('noSelection')+'</small>';
  const filtered=searchSkills($('#pick-query').value);
  $('#pick-list').innerHTML=filtered.map(s=>`<button title="${esc(T.describe(s))}" class="pick ${picks.includes(s.name)?'chosen':''}" data-a="pick" data-v="${esc(s.name)}">
    <span class="checkbox">${picks.includes(s.name)?icon('check',12):''}</span><span>${esc(T.label(s.name))}
    ${s.name!==T.label(s.name)?'<small>'+esc(s.name)+'</small>':''}</span>${s.conflict?'<small class="mild">'+t('conflict')+'</small>':''}</button>`).join('') || '<p>'+t('noMatch')+'</p>';
}
function commitStage(shift=0){
  const s={...editor,title:$('#stage-name').value.trim(),role:$('#role').value.trim()||t('worker'),goal:$('#goal').value.trim()};
  if(!s.title || !s.goal) return fail(t('requiredStage'));
  const index=s.index;delete s.index;
  draft.stages.splice(index,1);
  draft.stages.splice(index+shift,0,s);
  if(draft.stages.length===1 && !index)dirty=false;
  modal.close();persist();render();
  if(index===draft.stages.length-1)content.querySelector('.step:last-child')?.scrollIntoView({block:'nearest'});
}
function handoff(){
  assignments=[{title:t('allStages'),stages:draft.stages},...Plan.groups(draft).map(g=>({title:clientName(g.client),stages:g.stages}))];
  dialog(t('brief'),`<p>${t('chooseBrief')}</p>
    <select aria-label="${t('allStages')}" id="assignment">${assignments.map((g,i)=>'<option value="'+i+'">'+esc(g.title)+' · '+t('nStages',g.stages.length)+'</option>').join('')}</select>
    <pre class="copyable" id="instruction"></pre>`,cancel()+btn('copy','copy',t('copy'),'primary'),'wide');
  instruction();
}
function instruction(){
  $('#instruction').textContent=Plan.instruction(draft,clientName,assignments[Number($('#assignment').value)].stages);
}
function diff(label,items,kind='') {
  if(!items.length)return '';
  return `<div class="diff ${kind}"><b>${label} ${items.length}</b><div class="chips">${items.map(chip).join('')}</div></div>`;
}
async function review(){
  const groups=Plan.groups(draft);
  if(dirty || !groups.length || !names().length) return;
  const response=[];
  for(const g of groups){
    if(!g.names.length)continue;
    const plan=await bridge('preview',{client:g.client,names:g.names});
    response.push({...g,...plan});
  }
  preview=response;
  const blocked=response.some(p=>p.blocked.length);
  const count=response.reduce((n,p)=>n+p.add.length+p.remove.length,0);
  dialog(t('preview'),`<p>${t('syncHelp')}</p>
    ${response.map(p=>`<section class="review"><div class="client-head">${badge(p.client)}<h3>${esc(clientName(p.client))}</h3>
        <code>${esc(shortPath(client(p.client).path))}</code></div>
        ${diff(t('add'),p.add,'added')}${diff(t('keep'),p.keep)}${diff(t('remove'),p.remove,'removed')}${diff(t('blocked'),p.blocked,'removed')}
        ${p.warnings.map(w=>'<div class="callout warn">'+esc(I18n.message(w))+'</div>').join('')}</section>`).join('')}
    ${blocked?'<p>'+t('resolve')+'</p>':count?'<p>'+t('undoHelp')+'</p>':'<p class="ok">'+t('noChanges')+'</p>'}`,
    cancel()+(blocked||count?btn('apply','sync',t('confirm',count),'primary','',blocked):btn('instructions','copy',t('viewBrief'),'primary')),'wide');
}
async function apply(){
  const completed=[];
  let failure;
  for(const p of preview) {
    if(!p.add.length&&!p.remove.length)continue;
    try{
      await bridge('apply',{client:p.client,names:p.names});
      completed.push(clientName(p.client));
    } catch(e) {
      failure=clientName(p.client)+' · '+I18n.message(e);break;
    }
  }
  modal.close();
  await refresh(false);
  if(failure){
    dialog(t('partial'),'<p>'+esc(failure)+'</p><p>'+esc(completed.length?t('completed',completed.join(', ')):t('stopped'))+'</p>',btn('close','',t('ok'),'primary'));
  } else notify(t('completed',completed.join(', ')));
}
async function refresh(show=true){
  data=await bridge('scan');render();
  if(show)notify(t('nSkills',data.skills.length));
}
function toggle(arr,value){
  if(arr.includes(value))arr.splice(arr.indexOf(value),1);
  else arr.push(value);
}
function navigate(p){
  page=p;
  if(p==='library'){filter='all';query='';}
  render(true);
}
let previous;
function replace(next){
  previous=structuredClone({draft,dirty});
  draft=T.localize(next);dirty=false;persist();navigate('studio');
}
function saveForm(){
  dialog(t('saveFlow'),'<label>'+t('flowName')+'<input maxlength="100" id="save-name" value="'+esc(draft.title)+'"></label><p>'+t('saveText')+'</p>',cancel()+btn('confirmSave','save',t('save'),'primary'));
  $('#save-name').select();
}
async function action(a,v){
  const i=Number(v);
  switch(a){
    case 'retry': return start();
    case 'page':return navigate(v);
    case 'close':return modal.close();
    case 'refresh':return refresh();
    case 'info':return dialog(t('about'),'<code>Taskloom 0.2.0</code><p>'+t('aboutText')+'</p><p>'+shortcut+' ↵ '+t('match')+' · '+shortcut+' S '+t('saveFlow')+'</p>',btn('close','',t('ok'),'primary'));
    case 'details':return templateDetails(i);
    case 'copyLink':
      if(await bridge('copy',{text:T.templates[i].source.url}))notify(t('linkCopied'));
      else fail(t('clipboard'));
      return;
    case 'template': {
      const preset=T.templates[i];modal.close();return replace(initial(preset.prompt,preset.id,[...draft.targets]));
    }
    case 'new':
      replace({title:t('new'),prompt:'',stages:[],targets:[...draft.targets]});
      $('#prompt').focus();return;
    case 'restore': {
      if(!previous)return;
      const prior=previous;previous=null;draft=T.localize(prior.draft);dirty=prior.dirty;
      persist();render(true);return;
    }
    case 'match':
      if(!draft.prompt.trim()){ $('#prompt').focus();return notify(t('emptyPrompt'),true); }
      replace(initial(draft.prompt.trim(),undefined,[...draft.targets]));
      notify(names().length?t('matched',names().length):t('pickManually'));return;
    case 'reuse':
      dirty=false;persist();render();return;
    case 'save':return saveForm();
    case 'confirmSave':{
      const title=$('#save-name').value.trim();
      if(!title)return fail(t('nameMissing'));
      draft.title=title;
      saved=[structuredClone({...draft,date:Date.now()}),...saved.filter(d=>d.title!==title)];
      await saveNow();modal.close();renderNav();notify(t('savedNotice'));return;
    }
    case 'load':return replace(structuredClone(saved[i]));
    case 'delete':return dialog(t('delete'),'<p>'+esc(t('deleteConfirm',saved[i].title))+'</p>',cancel()+btn('confirmDelete','trash',t('deleteAction'),'danger',i));
    case 'confirmDelete':saved.splice(i,1);await saveNow();modal.close();render();return;
    case 'edit':return editStage(i);
    case 'add':return editStage(draft.stages.length);
    case 'pick':toggle(editor.skills,v);renderPicks();return;
    case 'mcp':{
      toggle(editor.mcps,v);renderHints();$('#suggestions details').open=true;return;
    }
    case 'moveUp':return commitStage(-1);
    case 'moveDown':return commitStage(1);
    case 'commitStage':return commitStage();
    case 'removeStage':return dialog(t('removeStage'),'<p>'+esc(t('removeConfirm',draft.stages[i].title))+'</p>',cancel()+btn('confirmRemove','trash',t('removeStage'),'danger',i));
    case 'confirmRemove':draft.stages.splice(i,1);persist();modal.close();render();return;
    case 'more':showAll=!showAll;targets();return;
    case 'target':
      if(draft.targets.length===1 && draft.targets.includes(v))
        return notify(t('oneTarget'),true);
      toggle(draft.targets,v);persist();targets();return;
    case 'useClient':if(!draft.targets.includes(v))draft.targets.push(v);persist();navigate('studio');return;
    case 'instructions':return handoff();
    case 'copy':
      if(!await bridge('copy',{text:$('#instruction').textContent}))return fail(t('clipboard'));
      modal.close();notify(t('copied'));return;
    case 'preview':return review();
    case 'apply':return apply();
    case 'release':{
      const plan=await bridge('preview',{client:v,names:[]});
      preview=[{client:v,names:[],...plan}];
      dialog(t('release'),'<p>'+esc(t('unlinkText',clientName(v)))+'</p>'+diff(t('remove'),plan.remove,'removed')+'<p>'+t('undoHelp')+'</p>',cancel()+btn('apply','trash',t('remove'),'danger','',!plan.remove.length));
      return;
    }
    case 'undo':return dialog(t('undoSync'),'<p>'+esc(t('undoText',clientName(v)))+'</p>',cancel()+btn('confirmUndo','undo',t('undoSync'),'primary',v));
    case 'confirmUndo':await bridge('undo',{client:v});modal.close();await refresh(false);notify(t('undoNotice'));return;
    case 'reveal':return bridge('reveal',{client:v});
    case 'showSkill':return bridge('reveal',{skill:v});
    case 'conflicts':filter='conflict';query='';library();return;
    case 'skill':return skillDetail(v);
    case 'addSkill':{
      const s=draft.stages[Number($('#add-to').value)];
      if(!s.skills.includes(v))s.skills.push(v);
      modal.close();persist();render();notify(t('added',s.title));return;
    }
  }
}
async function runAction(a,v=''){
  if(busy)return;
  busy=true;
  try{await action(a,v)}catch(e){fail(e)}finally{busy=false}
}
window.refreshWorkspace=()=>!modal.open && runAction('refresh');
document.addEventListener('click',e=>{
  const button=e.target.closest('button[data-a]');
  if(button && !button.disabled)runAction(button.dataset.a,button.dataset.v);
});
modal.addEventListener('cancel',e=>{if(busy)e.preventDefault()});
document.addEventListener('input',e=>{
  if(e.target.id==='prompt'){
    draft.prompt=e.target.value;dirty=true;renderBar();matchStatus();targets();
    const copy=$('[data-a="instructions"]');if(copy)copy.disabled=true;
    persist();
  }else if(e.target.id==='query'){query=e.target.value;skillList();}
  else if(e.target.id==='pick-query')renderPicks();
});
document.addEventListener('change',e=>{
  const id=e.target.id,v=e.target.value;
  if(id==='assignee'){editor.client=v;editor.model='';editor.mcps=[];renderHints();}
  if(id==='model')editor.model=v;
  if(id==='filter'){filter=v;skillList();}
  if(id==='assignment')instruction();
  if(id==='language'){language(v);T.localize(draft);persist();render();}
});
document.addEventListener('keydown',e=>{
  if(e.isComposing)return;
  if(e.key==='Enter'&&e.target.id==='save-name'){e.preventDefault();runAction('confirmSave');return}
  if(!(e.metaKey||e.ctrlKey)||modal.open||page!=='studio')return;
  if(e.key==='Enter'){e.preventDefault();runAction('match');}
  if(e.key==='s' && !dirty && draft.stages.length){e.preventDefault();runAction('save');}
});
async function start(){
  try {
    data=await bridge('start');
    const state=data.state || {};
    systemLanguages=data.systemLanguages;
    language(state.language);
    saved=state.saved || [];
    dirty=!!state.dirty;
    if(state.version===1 && state.draft){
      previous={draft:state.draft,dirty};
      dirty=false;
      draft=initial(T.templates[0].prompt,T.templates[0].id,state.draft.targets);
    } else draft=T.localize(state.draft) || initial(T.templates[0].prompt, T.templates[0].id);
    render(true);
  } catch(e) {
    content.innerHTML=empty('warn',t('startError'),I18n.message(e))+btn('retry','refresh',t('retry'),'outline');
  }
}
start();
