// Build the offline catalog shared by the desktop clients and the standalone CLI.
import {readFileSync, writeFileSync, mkdirSync, copyFileSync, readdirSync, existsSync, lstatSync} from 'node:fs';
import {resolve, relative as relativePath, join} from 'node:path';
import {fileURLToPath} from 'node:url';
import assert from 'node:assert/strict';

const dest = resolve(process.argv[2] || 'Portable/bundle');
process.chdir(fileURLToPath(new URL('../',import.meta.url)));
const read = path => readFileSync(path,'utf8');
const json = name => JSON.parse(read('Catalog/'+name+'.json'));
const languages = ['en','zh','es','fr','de','pt','ru','ar','ja'];
const titles = ['English','简体中文','Español','Français','Deutsch','Português','Русский','العربية','日本語'];
const locales = Object.fromEntries(languages.map(id=>[id,{templates:{},skills:{}}]));
const ui = Object.fromEntries(languages.map(id=>[id,{}]));
const templates = [];
for(const group of ['work','build']){
  templates.push(...json(group));
  const translations=json(group+'.i18n');
  for(const [lang,parts] of Object.entries(translations)){
    for(const key of ['templates','skills']) Object.assign(locales[lang][key],parts[key]);
  }
}
for(const item of templates){
  const {id,title,subtitle,prompt,keywords,stages}=item;
  locales.zh.templates[id]=[title,subtitle,prompt,keywords,stages.map(s=>[s.title,s.role,s.goal])];
}
const skills = {};
for(const folder of readdirSync('Builtins').filter(n=>!n.startsWith('.'))){
  assert.match(folder,/^tl-[a-z-]+$/);
  const body = read('Builtins/'+folder+'/SKILL.md').replaceAll('\r\n','\n');
  assert.equal(body.match(/^name: (.+)$/m)?.[1],folder);
  locales.zh.skills[folder]=[body.match(/^  display-name: (.+)$/m)?.[1],body.match(/^description: (.+)$/m)?.[1]];
  skills[folder]=body.split('\n---\n')[1].trim();
}
for(const [file,codes] of [['base',languages.slice(0,2)],['extra',languages.slice(2)]]){
  for(const row of read('Catalog/ui.'+file+'.txt').trim().split(/\r?\n/)){
    const [key,...cells]=row.split('|');
    assert.equal(cells.length,codes.length,key);
    codes.forEach((code,i)=>{
      assert.ok(!Object.hasOwn(ui[code],key) && cells[i].trim(),key);
      ui[code][key]=cells[i];
    });
  }
}
const required = [...new Set(templates.flatMap(i=>i.stages.flatMap(s=>s.skills)))].sort();
assert.equal(required.length,17);
assert.equal(new Set(templates.map(i=>i.id)).size,8);
const slots=value=>[...value.matchAll(/\{\d+\}/g)].map(m=>m[0]).sort();
const notBlank = list=>list.flat(Infinity).every(x=>typeof x==='string' && x.trim());
for(const code of languages){
  const dict=locales[code];
  assert.deepEqual(Object.keys(ui[code]).sort(),Object.keys(ui.en).sort());
  for(const key of Object.keys(ui.en))assert.deepEqual(slots(ui[code][key]),slots(ui.en[key]),key);
  assert.deepEqual(Object.keys(dict.skills).sort(),required);
  for(const id of required)assert.ok(dict.skills[id].length===2 && notBlank(dict.skills[id]),code+'/'+id);
  for(const item of templates){
    const row=dict.templates[item.id];
    assert.ok(row?.length===5 && notBlank(row) && row[3].length && row[4].length===item.stages.length && row[4].every(s=>s.length===3),code+'/'+item.id);
  }
}
// Refuse stale generated files so go:embed cannot ship them in a later build.
const webFiles=['index.html','style.css','app.js','bridge.js','icons.js','i18n.js','matcher.js','plan.js'];
const expected = new Set([
  ...webFiles.map(f=>'Web/'+f),'Web/Mark.svg','Web/catalog.js','Web/catalog.json',
  ...required.map(id=>'Builtins/'+id+'/SKILL.md')
]);
for(const root of ['Web','Builtins']){
  const path=dest+'/'+root;
  if(!existsSync(path))continue;
  assert.ok(lstatSync(path).isDirectory(),path);
  for(const entry of readdirSync(path,{recursive:true,withFileTypes:true})){
    const parent=entry.parentPath??entry.path;
    const relative=relativePath(dest,join(parent,entry.name)).replaceAll('\\','/');
    assert.ok(entry.isDirectory() || (entry.isFile() && expected.has(relative)),
      'Unexpected generated file. Check the build directory before continuing: '+relative);
  }
}
mkdirSync(dest+'/Web',{recursive:true});
for(const file of webFiles)copyFileSync('Web/'+file,dest+'/Web/'+file);
copyFileSync('Assets/Mark.svg',dest+'/Web/Mark.svg');
const catalog = JSON.stringify({templates,locales,ui});
writeFileSync(dest+'/Web/catalog.json',catalog);
writeFileSync(dest+'/Web/catalog.js','globalThis.Catalog = '+catalog+';\n');
// One stable SKILL.md per skill. Language changes never invalidate a user's symlinks.
for(const id of required){
  const folder=dest+'/Builtins/'+id;
  mkdirSync(folder,{recursive:true});
  const [name,description]=locales.en.skills[id];
  const lines=['---','name: '+id,'description: '+JSON.stringify(description),'metadata:','  display-name: '+JSON.stringify(name),'---','','# '+name,'',
    'Use the section matching the task language. Respond in the user’s language. Apply only the steps relevant to the current task.',''];
  for(const [index,lang] of languages.entries()){
    const [title,summary]=locales[lang].skills[id];
    lines.push('## '+titles[index]+' · '+title,'',summary,'');
    for(const item of templates){
      const [task,,,,stages]=locales[lang].templates[item.id];
      item.stages.forEach((stage,i)=>{
        if(stage.skills.includes(id)) lines.push('- **'+task+' · '+stages[i][0]+'** — '+stages[i][2]);
      });
    }
    lines.push('');
  }
  lines.push(skills[id].replace(/^# /,'## '),'');
  writeFileSync(folder+'/SKILL.md',lines.join('\n'));
}
console.log('Validated '+languages.length+' languages, '+Object.keys(ui.en).length+' UI strings, '+templates.length+' workflows and '+required.length+' skills.');
