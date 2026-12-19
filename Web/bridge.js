'use strict';
const nativeHost = window.webkit?.messageHandlers?.taskloom;
const shortcut = nativeHost || /Mac/.test(navigator.platform) ? '⌘' : 'Ctrl';
const bridge = (() => {
  if(nativeHost) return (op,props={})=>nativeHost.postMessage({op,...props});
  const key = location.hash.slice(1) || sessionStorage.getItem('session');
  if(key) sessionStorage.setItem('session',key);
  if(location.hash) history.replaceState(null,'',location.pathname);
  document.documentElement.classList.add('portable');
  async function call(op,props={}){
    if(op==='copy'){
      try {await navigator.clipboard.writeText(props.text); return true;} catch {return false;}
    }
    const reply=await fetch('/rpc',{method:'POST',headers:{'Content-Type':'application/json','X-Taskloom':key},
      body:JSON.stringify({op,...props}),credentials:'omit'});
    if(!reply.ok) throw new Error(t('error'));
    const data = await reply.json();
    if(data.error) throw new Error(data.error);
    return data.result;
  }
  setInterval(()=>call('ping').catch(()=>{}),45000);
  // Keep edits in input order, even when several fetches would otherwise race.
  let tail=Promise.resolve();
  return (op,props)=>{
    const current=tail.then(()=>call(op,props));
    tail=current.catch(()=>{});
    return current;
  };
})();
