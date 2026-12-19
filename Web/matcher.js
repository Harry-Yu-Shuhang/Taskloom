'use strict';
globalThis.TaskMatcher=(()=>{
  const normalize=value=>String(value).normalize('NFKC').toLowerCase().trim().replace(/\s+/g,' ');
  const entries=new Map();
  function presets(lang){
    if(!entries.has(lang)){
      const locale=Catalog.locales[lang];
      entries.set(lang,Catalog.templates.map(base=>{
        const [title,subtitle,prompt,keywords,rows]=locale.templates[base.id];
        const stages=base.stages.map((s,slot)=>{
          const [name,role,goal]=rows[slot];
          return {...s,title:name,role,goal,slot};
        });
        return {...base,title,subtitle,prompt,keywords,stages};
      }));
    }
    return entries.get(lang);
  }
  const index=Catalog.templates.map(({id})=>{
    const rows = Object.values(Catalog.locales).map(l=>l.templates[id]);
    return {id, samples:new Set(rows.map(row=>normalize(row[2]))),
      keywords:[...new Set(rows.flatMap(row=>[row[0],...row[3]]).map(normalize))]};
  });
  function has(text,term){
    if(!term || !text.includes(term))return false;
    if(/[\u3040-\u30ff\u3400-\u9fff]/.test(term))return true;
    // Keep short abbreviations such as PR from matching inside unrelated words.
    const chunks=text.split(term);
    return chunks.some((part,i)=>i+1<chunks.length && !/[\p{L}\p{N}]$/u.test(part) && !/^[\p{L}\p{N}]/u.test(chunks[i+1]));
  }
  function identify(prompt){
    const text=normalize(prompt);
    let best,highest=0;
    for(const row of index){
      if(row.samples.has(text))return row.id;
      const score=row.keywords.reduce((n,key)=>n+(has(text,key)?Math.min(24,key.length):0),0);
      if(score>highest){best=row.id;highest=score;}
    }
    return best;
  }
  function base(id,lang){
    const ui=Catalog.ui[lang];
    return presets(lang).find(t=>t.id===id) || {
      id:null,title:ui.generic, prompt:'',
      stages:['clarify','execute','check'].map((key,slot)=>({
        title:ui[key],goal:ui[key+'Goal'],role:ui.worker,skills:[],slot
      }))
    };
  }
  function match(prompt,skills,template){
    const lang=I18n.lang, row=base(template||identify(prompt),lang);
    const available=new Set(skills.filter(s=>!s.conflict).map(s=>s.name));
    // Keep every required skill in the preview. The target may already have
    // its own copy. Dropping the name would schedule an unintended unlink.
    const stages=row.stages.map(s=>({...s,skills:[...s.skills],client:'',model:'',mcps:[]}));
    if(!template){
      const text=normalize(prompt);
      const mentioned=[...available].filter(n=>n.length>=3 && has(text,normalize(n)) && !stages.some(s=>s.skills.includes(n)));
      stages[1].skills.push(...mentioned);
    }
    return {title:row.title,template:row.id,stages,lang};
  }
  // Translate only fields that still match the original. Preserve edits and stage order.
  function localize(draft){
    if(!draft?.lang||draft.lang===I18n.lang||!Object.hasOwn(Catalog.ui,draft.lang))return draft;
    const from=base(draft.template,draft.lang), to=base(draft.template,I18n.lang);
    if(draft.title===from.title && !draft.date)draft.title=to.title;
    if(draft.prompt===from.prompt)draft.prompt=to.prompt;
    for(const stage of draft.stages){
      const before=from.stages[stage.slot], after=to.stages[stage.slot];
      if(!before||!after)continue;
      for(const key of ['title','role','goal'])if(stage[key]===before[key])stage[key]=after[key];
    }
    draft.lang=I18n.lang;
    return draft;
  }
  const builtin=name=>Catalog.locales[I18n.lang].skills[name];
  return {get templates(){return presets(I18n.lang);},identify,match,localize,
    label:name=>builtin(name)?.[0] || name,
    describe:skill=>skill.sources.includes('builtin')?builtin(skill.name)?.[1]||skill.description:skill.description};
})();
