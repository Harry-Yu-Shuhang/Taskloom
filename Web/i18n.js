'use strict';
globalThis.I18n = (() => {
  const choices = {en:'English',zh:'简体中文',es:'Español',fr:'Français',de:'Deutsch',pt:'Português',ru:'Русский',ar:'العربية',ja:'日本語'};
  let lang='en', preference='auto';
  function resolve(list){
    for(const name of list || []){
      const code = String(name).toLowerCase().split(/[-_.@]/)[0];
      if(Object.hasOwn(choices,code)) return code;
    }
    return 'en';
  }
  function set(pref,system) {
    preference=Object.hasOwn(choices,pref)?pref:'auto';
    lang=preference==='auto'?resolve(system?.length ? system : globalThis.navigator?.languages):preference;
    if(globalThis.document){
      document.documentElement.lang=lang==='zh'?'zh-CN':lang;
      document.documentElement.dir=lang==='ar'?'rtl':'ltr';
    }
    return lang;
  }
  function translate(key,...args){
    return (Catalog.ui[lang][key] ?? Catalog.ui.en[key] ?? key).replace(/\{(\d+)\}/g,(_,i)=>String(args[i] ?? ''));
  }
  function message(error){
    const msg=error?.message || String(error);
    if(lang==='zh'||!/[\u4e00-\u9fff]/.test(msg))return msg;
    if(/创建技能目录/.test(msg))return translate('newFolder');
    if(/开发者模式/.test(msg))return translate('windowsLink');
    if(/进程正在同步|同步正在进行/.test(msg))return translate('syncBusy');
    if(/不会移除|不会删除/.test(msg))return translate('linkChanged');
    if(/版本/.test(msg))return translate('existing');
    if(/链接|目标|技能|SKILL/.test(msg))return translate('linkError');
    return translate('error');
  }
  return {get lang(){return lang;},get preference(){return preference;},choices,resolve,set,translate,message};
})();
globalThis.t = I18n.translate;
