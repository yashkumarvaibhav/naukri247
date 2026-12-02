export const WAIT_DELAY_MS = 300;

declare global {
  interface Window {
    naukri247Wait?: (label: string) => () => void;
  }
}

const MARK = `<svg class="brand-wait-mark" viewBox="0 0 112 48" aria-hidden="true" focusable="false">
  <path pathLength="1" d="M5 14c0-6 5-10 12-10 6 0 11 4 11 10 0 7-6 11-22 23h23"/>
  <path pathLength="1" d="M49 4 34 27h23M49 4v34"/>
  <path pathLength="1" d="m62 20 15 17m0-17L62 37"/>
  <path pathLength="1" d="M83 5h23L91 38"/>
</svg>`;

/** Both labels used by the Worker are fixed copy. Client labels use textContent. */
export function waitMarkup(label: "" | "LOADING JOBS", extra = ""): string {
  return `<div class="brand-wait" ${extra}>${MARK}<p role="status">${label}</p></div>`;
}

export const WAIT_TEMPLATE = `<template id="brand-wait-template">${waitMarkup("")}</template>`;

export const WAIT_SCRIPT = `(function(){
  var template=document.getElementById("brand-wait-template");
  if(!template)return;
  var current;
  window.naukri247Wait=function(label){
    if(current)current();
    var overlay=null;
    var timer=setTimeout(function(){
      overlay=template.content.firstElementChild.cloneNode(true);
      overlay.querySelector("[role=status]").textContent=label;
      (document.querySelector("dialog[open]")||document.body).appendChild(overlay);
    },${WAIT_DELAY_MS});
    function stop(){clearTimeout(timer);if(overlay)overlay.remove();if(current===stop)current=null;}
    current=stop;
    return stop;
  };
  window.addEventListener("pagehide",function(){if(current)current();});
  if(document.querySelector("[data-google-callback]")){
    var callback=location.pathname+location.search;
    history.replaceState(null,"",location.pathname);
    var stop=window.naukri247Wait("SIGNING YOU IN");
    fetch(callback,{headers:{"x-naukri247-google-finish":"1"},credentials:"same-origin",cache:"no-store"}).then(function(response){
      var next=response.headers.get("x-naukri247-next");
      if(!response.ok||!next||!/^\\/(?:accounts|signin|signup)(?:[?]|$)/.test(next))throw Error("callback");
      location.replace(next);
    }).catch(function(){location.replace("/signin?notice=unavailable");}).finally(stop);
  }
})();`;
