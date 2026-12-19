const test = require('node:test');
const assert = require('node:assert/strict');
require('../Portable/bundle/Web/catalog.js');
require('../Web/i18n.js');
require('../Web/matcher.js');
require('../Web/plan.js');
const T=TaskMatcher;
const skills=Object.keys(Catalog.locales.en.skills).map(name=>({name,sources:['builtin']}));
test('OS language, manual override and English fallback',()=>{
  assert.equal(I18n.set('auto',['pt_BR.UTF-8']),'pt');
  assert.equal(I18n.set('auto',['ko','ja-JP']),'ja');
  assert.equal(I18n.set('auto',['zh-Hans-CN']),'zh');
  assert.equal(I18n.set('fr',['zh']),'fr');
  assert.equal(I18n.set('auto',['fi-FI']),'en');
});
test('Every localized example selects its template and produces a localized brief',()=>{
  for(const lang in I18n.choices){
    I18n.set(lang);
    for(const row of T.templates){
      const d={prompt:row.prompt,...T.match(row.prompt,skills)};
      assert.equal(d.template,row.id);
      assert.ok(d.stages.every(s=>s.skills.length));
      assert.ok(d.stages.flatMap(s=>s.skills).every(n=>T.describe(skills.find(s=>s.name===n))));
      const brief=Plan.instruction(d);
      assert.ok(brief.startsWith(t('briefGoal')) && brief.endsWith(t('briefEnd')));
      assert.ok(brief.includes(row.stages[0].goal));
    }
  }
});
test('Changing language preserves custom edits, assignments, and ordering',()=>{
  I18n.set('es');
  const row=T.templates[0], d={prompt:row.prompt,...T.match(row.prompt,skills)};
  d.stages[0].client='codex';
  d.stages[0].goal='Custom text';
  d.stages.reverse();
  I18n.set('ar');
  T.localize(d);
  assert.equal(d.stages.at(-1).title,T.templates[0].stages[0].title);
  assert.equal(d.stages.at(-1).goal,'Custom text');
  assert.equal(d.stages.at(-1).client,'codex');
  assert.equal(d.prompt,T.templates[0].prompt);
});
test('Detect multilingual tasks and skip missing or conflicting skills',()=>{
  I18n.set('en');
  assert.equal(T.identify('帮我对比这两款产品'),'research');
  assert.equal(T.identify('Please review the current branch'),'review');
  assert.equal(T.identify('PRogramming'),undefined);
  const d=T.match('use custom-tool',[{name:'custom-tool'},{name:'tl-scope',conflict:true}]);
  assert.deepEqual(d.stages.flatMap(s=>s.skills),['custom-tool']);
  assert.deepEqual(T.match('custom-tool',[{name:'custom-tool',conflict:true}]).stages.flatMap(s=>s.skills),[]);
});
test('Template requirements survive conflicts and missing sources for target-side preview',()=>{
  const expected=T.match('',skills,'review').stages.flatMap(s=>s.skills);
  const conflict=skills.map(s=>({...s,conflict:true}));
  for(const list of [conflict,[]]){
    assert.deepEqual(T.match('',list,'review').stages.flatMap(s=>s.skills),expected);
    assert.deepEqual(T.match('code review',list).stages.flatMap(s=>s.skills),expected);
  }
});
