/**
 * The page behind "Turn off job alerts" in a mail (AL-5). Mail scanners open links, so drawing it changes
 * nothing. Its script then sends the change once, and without script there is a button.
 */
export const ALERTS_OFF_PATH = "/alerts/off";
export type AlertsState = "ask" | "off" | "on" | "settings" | "invalid" | "failed";

const PANELS: Record<AlertsState, { title: string; text: string; button?: string; sends?: "on" | "off" }> = {
  ask: { title: "Turn off job alerts?", text: "You won’t get job alert mails any more. You can turn them on again here.", button: "Turn off job alerts", sends: "off" },
  off: { title: "Job alerts are off", text: "We won’t send you job alert mails any more.", button: "Turn them on again", sends: "on" },
  on: { title: "Job alerts are on", text: "You get at most one mail a day, only when there are new Strong or Good matches.", button: "Turn them off", sends: "off" },
  settings: { title: "Job alerts are still off", text: "Please turn them on in Account settings. Something there needs a look first." },
  // One text for old, changed and unknown links, so it says nothing about anyone.
  invalid: { title: "This link doesn’t work", text: "It may be old or incomplete. You can turn job alerts on or off in Account settings." },
  failed: { title: "That didn’t go through", text: "Please try again in a moment.", button: "Try again" },
};

/** The key of a link. Null unless there is exactly one of the right shape. */
export function alertsKey(url: URL): string | null {
  const keys = url.searchParams.getAll("key");
  return keys.length === 1 && /^[A-Za-z0-9_-]{60}$/.test(keys[0] ?? "") ? keys[0]! : null;
}

/** What the page, or the mail provider's one-click request (RFC 8058), asks for. Null for anything else. */
export function alertsChoice(form: FormData): "on" | "off" | null {
  const choice = form.get("alerts");
  if (choice === "on" || choice === "off") return choice;
  return form.get("List-Unsubscribe") === "One-Click" ? "off" : null;
}

export function alertsPanel(state: AlertsState, key: string | null, retry: "on" | "off" = "off"): string {
  const panel = PANELS[state];
  const action = panel.button !== undefined && key !== null
    ? `<form method="post" action="${ALERTS_OFF_PATH}?key=${key}"><input type="hidden" name="alerts" value="${panel.sends ?? retry}"><button class="btn" type="submit">${panel.button}</button></form>`
    : `<a class="btn primary" href="/accounts?next=%2Faccounts">Account settings</a>`;
  return `<h1 tabindex="-1">${panel.title}</h1><p>${panel.text}</p><div class="actions">${action}</div>`;
}

export function alertsMain(state: AlertsState, key: string | null, retry: "on" | "off" = "off"): string {
  return `<section class="alerts-off" data-alerts-off${state === "ask" ? " data-ask" : ""} aria-live="polite">${alertsPanel(state, key, retry)}</section>
    <template data-alerts-failed>${alertsPanel("failed", key)}</template>`;
}

export const ALERTS_OFF_SCRIPT = `(function(){
  var box=document.querySelector("[data-alerts-off]"),failed=document.querySelector("[data-alerts-failed]");
  if(!box||!failed)return;
  function send(choice,clicked){
    if(box.getAttribute("aria-busy")==="true")return;
    box.setAttribute("aria-busy","true");
    var button=box.querySelector("button");if(button)button.disabled=true;
    if(!clicked){box.querySelector("h1").textContent="Turning off job alerts";box.querySelector("p").textContent="One moment.";}
    fetch(location.href,{method:"POST",credentials:"omit",cache:"no-store",redirect:"error",headers:{"content-type":"application/x-www-form-urlencoded","x-naukri247-alerts":"1"},body:"alerts="+choice}).then(function(response){
      if(response.headers.get("x-naukri247-alerts")!=="1")throw Error("alerts");
      return response.text();
    }).catch(function(){return "";}).then(function(html){
      box.innerHTML=html||failed.innerHTML;
      var field=box.querySelector('[name="alerts"]');if(!html&&field)field.value=choice;
      box.removeAttribute("aria-busy");
      if(clicked)box.querySelector("h1").focus();
    });
  }
  box.addEventListener("submit",function(event){event.preventDefault();send(event.target.elements.alerts.value,true);});
  // Only a fresh opening sends the change. A reload or a restored tab must not undo "Turn them on again".
  var entry=performance.getEntriesByType&&performance.getEntriesByType("navigation")[0];
  function arrive(){
    if(document.prerendering){document.addEventListener("prerenderingchange",arrive,{once:true});return;}
    if(document.visibilityState==="hidden"){document.addEventListener("visibilitychange",arrive,{once:true});return;}
    send("off",false);
  }
  if(box.hasAttribute("data-ask")&&(!entry||entry.type==="navigate"))arrive();
})();`;
