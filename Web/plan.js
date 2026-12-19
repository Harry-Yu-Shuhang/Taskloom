'use strict';
(() => {
  const unique = list => [...new Set(list)];
  function groups(draft) {
    const result = new Map();
    for (const stage of draft.stages) {
      for (const client of stage.client ? [stage.client] : draft.targets) {
        if (!result.has(client)) result.set(client,[]);
        result.get(client).push(stage);
      }
    }
    return Array.from(result, ([client, stages]) => ({client, stages, names:unique(stages.flatMap(x=>x.skills))}));
  }
  function instruction(draft, label, subset) {
    const stages = subset || draft.stages;
    const cn=I18n.lang==='zh';
    const sep=cn?'、':I18n.lang==='ar'?'، ':', ';
    const text = [t('briefGoal'),draft.prompt.trim() || draft.title,'',t('briefPlan')];
    const field=(key,value)=>text.push(t(key)+(cn?'：':': ')+value);
    for (const stage of stages) {
      const role=cn?'（'+stage.role+'）':' ('+stage.role+')';
      text.push('',t('stage',draft.stages.indexOf(stage)+1)+' · '+stage.title+role,stage.goal);
      if (stage.client) field('briefClient',label(stage.client));
      if (stage.skills.length) field('briefSkills',stage.skills.join(sep));
      if (stage.mcps?.length) field('briefMCP',stage.mcps.join(sep));
      if (stage.model) field('briefModel',stage.model);
    }
    text.push('',t('briefEnd'));
    return text.join('\n');
  }
  globalThis.Plan = {unique,groups,instruction};
})();
