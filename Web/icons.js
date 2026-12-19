'use strict';
// Compact single-stroke pictograms. All graphics are drawn locally.
const paths = {
  route:'M4 5h5v5H4z M15 14h5v5h-5z M9 7.5h6a3 3 0 0 1 0 6H9a2 2 0 0 0 0 4h6',
  grid:'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',
  monitor:'M5 3h14q2 0 2 2v10q0 2-2 2H5q-2 0-2-2V5q0-2 2-2 M8 21h8 M12 17v4',
  layers:'m12 3 10 5-10 5L2 8z M2 12l10 5 10-5 M2 16l10 5 10-5',
  box:'m12 2 9 5v10l-9 5-9-5V7z M3 7l9 5 9-5 M12 12v10 M7.5 4.5l9 5',
  plus:'M12 5v14M5 12h14', close:'M6 6l12 12M6 18 18 6', right:'m9 6 6 6-6 6', down:'m6 9 6 6 6-6',
  arrow:'M4 12h16M13 5l7 7-7 7', back:'M20 12H4M11 5l-7 7 7 7',
  save:'M6 3h12a1 1 0 0 1 1 1v17l-7-4-7 4V4q0-1 1-1Z',
  trash:'M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7M14 10v7',
  copy:'M11 9h8q2 0 2 2v8q0 2-2 2h-8q-2 0-2-2v-8q0-2 2-2 M15 6V5q0-2-2-2H5Q3 3 3 5v8q0 2 2 2h1',
  search:'M17.5 10.5a7 7 0 1 1-14 0 7 7 0 1 1 14 0 M16 16l5 5',
  edit:'m15 5 4 4M3 21l5-1L21 7q1-1 0-2l-2-2q-1-1-2 0L4 16z',
  refresh:'M20 10a8.2 8.2 0 0 0-14-4L3 9M3 4v5h5 M4 14a8.2 8.2 0 0 0 14 4l3-3M21 20v-5h-5',
  sync:'M3 8h17l-4-4M21 16H4l4 4', undo:'M4 5v6h6M4 11a8 8 0 1 1 2 7',
  check:'M4.5 12.5 10 18 20 6', lock:'M7 10V7a5 5 0 0 1 10 0v3 M5 10h14v11H5zM12 14v3',
  warn:'m12 3 10 18H2z M12 9v5M12 17v.3',
  info:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 11v5m0-9v.3',
  wand:'m4 20 11-11-3-3L1 17z M9 9l3 3 M18 2v4 M16 4h4 M18 14v6M15 17h6M4 2v4M2 4h4',
  stars:'m10 4 2.5 7L19 13.5 12.5 16 10 22l-2.5-6L1 13.5 7.5 11z M19 2v6M16 5h6',
  mic:'M9 6a3 3 0 0 1 6 0v5a3 3 0 0 1-6 0z M5 10v1a7 7 0 0 0 14 0v-1 M12 18v4M8 22h8',
  book:'M6 3h13v18H6a2 2 0 0 1 0-4h13M4 19V5q0-2 2-2 M8 7h7M8 11h4',
  camera:'M4 6h10q2 0 2 2v8q0 2-2 2H4q-2 0-2-2V8q0-2 2-2 M16 10l6-4v12l-6-4',
  compass:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0 M16 8l-2.5 5.5L8 16l2.5-5.5z',
  pen:'M4 20l2-10 10-4 2 2-4 10z M4 20l6-6 M12 12a1 1 0 1 1-2 0 1 1 0 0 1 2 0 M14 4l2-2 6 6-2 2z',
  film:'M4 8h16v12H4z M4 8l-1-4 16-2 1 4zM9 4l2 3m3-4 2 3M10 12l4 2-4 2z',
  test:'m8 12 3 3 5-6 M12 2l8 3v7q0 6-8 10-8-4-8-10V5z',
  folder:'M3 6q0-2 2-2h5l2 3h8q1 0 1 2v9q0 2-2 2H5q-2 0-2-2z M3 10h18',
  sliders:'M4 7h4m4 0h8M4 17h8m4 0h4M8 5h4v4H8zM12 15h4v4h-4z',
  rise:'M12 20V4m-6 6 6-6 6 6',fall:'M12 4v16m-6-6 6 6 6-6',
  history:'M4 11a8 8 0 1 1 2 7 M3 5v6h6 M12 7v5l3 2',
  list:'M9 5h12M9 12h12M9 19h12M3 5h1m-1 7h1m-1 7h1',
  bolt:'M14 2 4 14h7l-1 8 10-12h-7z',
  home:'M2 11 12 3l10 8M5 9v12h14V9 M10 21v-7h4v7'
};
function icon(name,size=17) {
  return '<svg class="icon" aria-hidden="true" width="'+size+'" height="'+size+'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="'+(paths[name]||paths.box)+'"/></svg>';
}

function weave() {
  let out='<svg class="weave" viewBox="0 0 700 230" preserveAspectRatio="none" aria-hidden="true"><defs>'
    +'<linearGradient id="silk"><stop stop-color="#9994ff" stop-opacity="0"/><stop offset=".3" stop-color="#9984ff"/><stop offset=".65" stop-color="#5845e6"/><stop offset="1" stop-color="#7d6aff"/></linearGradient>'
    +'<linearGradient id="mist"><stop stop-color="#ff927a" stop-opacity="0"/><stop offset=".55" stop-color="#ff9790"/><stop offset="1" stop-color="#ffb598"/></linearGradient>'
    +'<linearGradient id="blue"><stop stop-color="#87e6fb" stop-opacity="0"/><stop offset=".55" stop-color="#3e75ee"/><stop offset="1" stop-color="#8bbcff"/></linearGradient></defs>';
  for (let i=0;i<34;i++) {
    let u=i/33;
    out+='<path d="M0 104 C 220 '+(155+100*u)+' 248 '+(-40+30*u)+' 410 '+(40+74*u)+' S 600 '+(18-142*u)+' 740 '+(65-95*u)+'" stroke="url(#mist)" opacity=".77"/>';
  }
  for(let i=0;i<38;i++){
    let u=i/37;
    out+='<path d="M100 '+(137+80*u)+' C 224 '+(34+40*u)+' 348 '+(202-200*u)+' 471 '+(65+19*u)+' S 608 '+(199-180*u)+' 780 '+(-73+100*u)+'" stroke="url(#blue)" opacity=".58"/>';
  }
  for(let i=0;i<60;i++){
    let u=i/59;
    out+='<path d="M0 '+(115+100*u)+' C 230 '+(165-136*u)+' 290 '+(-96+55*u)+' 444 '+(63+44*u)+' S 613 '+(14+128*u)+' 754 '+(-38+158*u)+'" stroke="url(#silk)" opacity=".82"/>';
  }
  return out+'</svg>';
}
