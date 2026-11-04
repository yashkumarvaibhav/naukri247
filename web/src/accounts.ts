export interface AccountEnv { NAUKRI247_API_ORIGIN?: string; NAUKRI247_GATEWAY_KEY?: string }
const routes: Record<string, readonly string[]> = {
  "/api/auth/bootstrap": ["GET"], "/api/auth/me": ["GET"],
  "/api/auth/email/request": ["POST"], "/api/auth/email/verify": ["POST"],
  "/api/auth/google/start": ["POST"], "/api/auth/google/callback": ["GET"],
  "/api/auth/signout": ["POST"], "/api/account/username": ["GET", "POST"],
  "/api/account/sessions": ["GET"],
};
function unavailable(callback = false): Response {
  return new Response(callback ? null : JSON.stringify({ code: "unavailable" }), {
    status: callback ? 303 : 503,
    headers: { "content-type": "application/json", "cache-control": "private, no-store", ...(callback ? { location: "/accounts?notice=unavailable" } : {}) },
  });
}
export async function forwardAccount(request: Request, env: AccountEnv, upstream: typeof fetch = fetch): Promise<Response> {
  const url = new URL(request.url);
  const callback = url.pathname === "/api/auth/google/callback";
  const methods = routes[url.pathname] ?? (/^\/api\/account\/sessions\/[a-f0-9-]{36}$/.test(url.pathname) ? ["DELETE"] : []);
  if (!methods.includes(request.method)) return new Response(JSON.stringify({ code: "not_found" }), { status: 404, headers: { "content-type": "application/json", "cache-control": "private, no-store" } });
  if (!env.NAUKRI247_API_ORIGIN) return unavailable(callback);
  let origin: URL;
  try {
    origin = new URL(env.NAUKRI247_API_ORIGIN);
    if (origin.username || origin.password || origin.pathname !== "/" || origin.search || origin.hash ||
      !(origin.protocol === "https:" || (origin.protocol === "http:" && origin.hostname === "127.0.0.1"))) return unavailable(callback);
  } catch { return unavailable(callback); }
  const headers = new Headers();
  for (const name of ["cookie", "content-type", "origin", "x-csrf-token"]) {
    const value = request.headers.get(name);
    if (value) headers.set(name, value);
  }
  headers.set("accept", "application/json");
  if (env.NAUKRI247_GATEWAY_KEY) {
    headers.set("x-naukri247-gateway", env.NAUKRI247_GATEWAY_KEY);
    // Cloudflare overwrites CF-Connecting-IP at ingress. Never trust client forwarding headers off-platform.
    if (request.cf) {
      const ip = request.headers.get("cf-connecting-ip");
      if (ip) headers.set("x-naukri247-client-ip", ip);
    }
  }
  let body: Uint8Array<ArrayBuffer> | undefined;
  if (request.body) {
    const reader = request.body.getReader(); const chunks: Uint8Array[] = []; let length = 0;
    for (;;) { const part = await reader.read(); if (part.done) break; length += part.value.length;
      if (length > 8192) { await reader.cancel(); return new Response(null, { status: 413, headers: { "cache-control": "private, no-store" } }); }
      chunks.push(part.value);
    }
    body = new Uint8Array(length); let offset = 0;
    for (const chunk of chunks) { body.set(chunk, offset); offset += chunk.length; }
  }
  try {
    const response = await upstream(new URL(url.pathname + url.search, origin), { method: request.method, headers, body, redirect: "manual", signal: AbortSignal.timeout(15000) });
    if (callback && response.status !== 303) return unavailable(true);
    const out = new Headers({ "cache-control": "private, no-store", "x-content-type-options": "nosniff", "referrer-policy": "no-referrer" });
    for (const name of ["content-type", "retry-after"]) { const value = response.headers.get(name); if (value) out.set(name, value); }
    for (const cookie of response.headers.getSetCookie()) out.append("set-cookie", cookie);
    if (response.headers.has("location")) {
      const location = response.headers.get("location")!;
      if (!/^\/accounts(?:\?|$)/.test(location) || location.includes("\\") || /[\r\n]/.test(location)) return unavailable(callback);
      out.set("location", location);
    }
    return new Response(response.body, { status: response.status, headers: out });
  } catch { return unavailable(callback); }
}

export const ACCOUNT_MAIN = `<section class="account-page">
  <div class="account-intro"><p class="kicker">Your next chapter</p><h1>Jobs that<br><span class="serif">fit you.</span></h1>
  <p class="lede">One account, whenever you're ready.<br>Keep exploring tech jobs across India.</p>
  <a href="/jobs">Browse jobs without an account →</a></div>
  <div class="account-panel" id="account-panel" aria-busy="true"><p role="status">Connecting securely…</p></div>
</section>`;

// Kept as plain browser JavaScript inside the CSP nonce-bearing script. No identity comes from cookies/URL parameters.
export const ACCOUNT_SCRIPT = String.raw`(function(){
  var panel=document.getElementById("account-panel"); if(!panel)return;
  var csrf="", state=null, email="", resendAt=0, interval=null;
  function el(tag,text,attrs){var n=document.createElement(tag);if(text)n.textContent=text;Object.entries(attrs||{}).forEach(function(p){n.setAttribute(p[0],p[1]);});return n;}
  function button(text,handler,cls){var b=el("button",text,{type:"button",class:cls||"btn primary"});b.addEventListener("click",handler);return b;}
  function clear(title){if(interval)clearInterval(interval);var heading=el("h2",title,{tabindex:"-1"});panel.replaceChildren(heading);heading.focus({preventScroll:true});panel.setAttribute("aria-busy","false");}
  function status(text){var node=panel.querySelector("[role=status]");if(!node){node=el("p","",{role:"status",class:"account-message"});panel.append(node);}node.textContent=text;}
  function message(data){
    if(data.code==="invalid_code")return "That code doesn't match. You have "+(data.triesLeft||0)+" tries left.";
    if(data.code==="rate_limited"){var s=data.retryAfter||120;return "Too many tries. Please wait "+(s>=120?Math.ceil(s/60)+" minutes":s+" seconds")+" before trying again.";}
    return ({username_taken:"That username is taken. Try another suggestion below.",invalid_username:"Use 3–30 lowercase letters, numbers, dots, underscores or hyphens.",username_immutable:"Your username is already set and can't be changed.",google_email_unverified:"Your Google account's email isn't verified, so we can't use it. Continue with email instead.",google_failed:"Google sign-in didn't finish. Try again, or continue with email.",code_expired:"This code has expired. Request a new one below.",account_unavailable:"This account isn't available. Browse jobs while we sort this out.",signed_out:"Your session has ended. Sign in again.",csrf:"This page has expired. Refresh it before trying again.",email_unavailable:"We couldn't send a code right now. Wait a minute and try again.",google_unavailable:"Google sign-in isn't available right now. Continue with email instead."})[data.code]||"We can't reach our servers right now. You can still browse jobs.";
  }
  async function api(path,data,method){try{var r=await fetch(path,{method:method||(data?"POST":"GET"),credentials:"same-origin",cache:"no-store",headers:data?{"Content-Type":"application/json","X-CSRF-Token":csrf}:{},body:data?JSON.stringify(data):undefined});var result=await r.json();return {ok:r.ok,data:result};}catch(e){return {ok:false,data:{code:"unavailable"}};}}
  function formInput(form,label,type,name){var id="account-"+name;form.append(el("label",label,{for:id}));var input=el("input","",{id:id,name:name,type:type,required:"",autocomplete:type==="email"?"email":"off"});form.append(input);return input;}
  function signIn(){clear("Sign up or sign in");
    panel.append(el("p","No password needed. Choose how you'd like to continue.",{class:"muted"}));
    panel.append(button("Continue with Google",async function(e){e.target.disabled=true;var r=await api("/api/auth/google/start",{});if(r.ok&&r.data.url){location.assign(r.data.url);return;}status(message(r.data));e.target.disabled=false;},"btn google"));
    panel.append(el("p","or continue with email",{class:"account-divider"}));
    var form=el("form");var input=formInput(form,"Email address","email","email");input.value=email;
    var submit=el("button","Continue with email",{class:"btn primary",type:"submit"});form.append(submit);panel.append(form);
    form.addEventListener("submit",async function(e){e.preventDefault();email=input.value.trim();submit.disabled=true;var r=await api("/api/auth/email/request",{email:email});if(r.ok){resendAt=Date.now()+60000;codeScreen();}else{status(message(r.data));submit.disabled=false;}});
    panel.append(el("p","By continuing, you agree to use naukri247 responsibly. We'll use your email to verify your account.",{class:"muted consent"}));
  }
  function codeScreen(){clear("Check your email");panel.append(el("p","If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes."));panel.append(el("p",email,{class:"mono account-email"}));
    var form=el("form");var label=el("label","6-digit code",{id:"code-label"});form.append(label);var boxes=el("div","",{class:"code-boxes",role:"group","aria-labelledby":"code-label"});var inputs=[];
    for(var i=0;i<6;i++){(function(index){var input=el("input","",{type:"text",inputmode:"numeric",pattern:"[0-9]",maxlength:"1",required:"","aria-label":"Digit "+(index+1),autocomplete:index===0?"one-time-code":"off"});inputs.push(input);boxes.append(input);input.addEventListener("input",function(){input.value=input.value.replace(/[^0-9]/g,"").slice(-1);if(input.value&&index<5)inputs[index+1].focus();});input.addEventListener("keydown",function(e){if(e.key==="Backspace"&&!input.value&&index>0)inputs[index-1].focus();});input.addEventListener("paste",function(e){var value=e.clipboardData.getData("text").trim();if(/^[0-9]{6}$/.test(value)){e.preventDefault();value.split("").forEach(function(v,j){inputs[j].value=v;});inputs[5].focus();}});})(i);}
    form.append(boxes);var submit=el("button","Verify and continue",{class:"btn primary",type:"submit"});form.append(submit);panel.append(form);
    var resend=button("",async function(){resend.disabled=true;var r=await api("/api/auth/email/request",{email:email});if(r.ok){resendAt=Date.now()+60000;status("If this email can be used, we've sent a 6-digit code to it. It works for 10 minutes.");inputs.forEach(function(input){input.value="";});inputs[0].focus();}else{resendAt=Date.now()+(r.data.retryAfter||60)*1000;status(message(r.data));}},"btn");panel.append(resend);
    function tick(){var s=Math.max(0,Math.ceil((resendAt-Date.now())/1000));resend.disabled=s>0;resend.textContent=s?"Resend in "+Math.floor(s/60)+":"+String(s%60).padStart(2,"0"):"Resend code";}tick();interval=setInterval(tick,1000);
    panel.append(button("Wrong email?",signIn,"text-button"));
    form.addEventListener("submit",async function(e){e.preventDefault();submit.disabled=true;var r=await api("/api/auth/email/verify",{email:email,code:inputs.map(function(input){return input.value;}).join("")});if(r.ok){state=r.data;csrf=state.csrf;showState();}else{status(message(r.data));submit.disabled=false;if(r.data.code==="code_expired"){var renewed=await api("/api/auth/email/request",{email:email});if(renewed.ok){resendAt=Date.now()+60000;status("This code has expired. We've sent you a new one.");}else status(message(renewed.data));}}});inputs[0].focus();
  }
  function username(){clear("Choose your username");panel.append(el("p","Your public name on naukri247. Your email stays private."));var form=el("form");var input=formInput(form,"Username","text","username");input.setAttribute("minlength","3");input.setAttribute("maxlength","30");input.setAttribute("pattern","[a-z0-9._-]{3,30}");input.setAttribute("autocomplete","username");input.value=(state.suggestions||[])[0]||"";
    form.append(el("p","3–30 lowercase letters, numbers, dots, underscores or hyphens. It can't be changed later.",{class:"muted",id:"username-help"}));input.setAttribute("aria-describedby","username-help");
    var available=el("p","",{role:"status"});form.append(available);var suggestions=el("div","",{class:"username-suggestions"});form.append(suggestions);
    var submit=el("button","Choose username",{class:"btn primary",type:"submit"});form.append(submit);panel.append(form);var sequence=0,timer;
    async function check(){var seq=++sequence;var r=await api("/api/account/username?name="+encodeURIComponent(input.value));if(seq!==sequence)return;available.textContent=r.ok?(r.data.available?"Available ✓":(/^[a-z0-9._-]{3,30}$/.test(input.value)?"That username is taken. Try "+((r.data.suggestions||[])[0]||"another username")+" or another one.":"Use 3–30 lowercase letters, numbers, dots, underscores or hyphens.")):message(r.data);suggestions.replaceChildren();if(r.ok)(r.data.suggestions||[]).forEach(function(name){suggestions.append(button(name,function(){input.value=name;check();},"btn tiny"));});}
    input.addEventListener("input",function(){clearTimeout(timer);timer=setTimeout(check,250);});check();
    form.addEventListener("submit",async function(e){e.preventDefault();submit.disabled=true;var r=await api("/api/account/username",{username:input.value});if(r.ok){state=r.data;showState();}else{available.textContent=message(r.data);submit.disabled=false;check();}});panel.append(button("Sign out",signout,"text-button"));
  }
  async function signout(){var r=await api("/api/auth/signout",{});if(r.ok)boot();else status(message(r.data));}
  async function account(){clear("Account & sessions");panel.append(el("p","@"+state.username,{class:"account-handle"}));panel.append(el("p",state.email,{class:"account-email"}));panel.append(el("p",state.googleLinked?"Google linked · Email-code sign-in":"Email-code sign-in",{class:"muted"}));panel.append(el("p","Your username can't be changed later.",{class:"muted"}));
    panel.append(el("h3","Signed-in devices"));var r=await api("/api/account/sessions");if(r.ok){r.data.sessions.forEach(function(s){var row=el("div","",{class:"session-row"});row.append(el("strong",s.current?"This session":"Other session"));row.append(el("p","Last active: "+s.lastSeenAt,{class:"muted"}));row.append(button(s.current?"Sign out this session":"Sign out session",async function(){var result=await api("/api/account/sessions/"+s.id,{},"DELETE");if(result.ok){if(s.current)boot();else account();}else status(message(result.data));},"btn tiny"));panel.append(row);});}else status(message(r.data));
    panel.append(button("Sign out",signout,"btn"));panel.append(el("p","Profiles, saved searches and additional security settings are coming in a later release.",{class:"muted consent"}));
  }
  function showState(){if(state.onboarding)username();else account();}
  async function boot(){panel.setAttribute("aria-busy","true");var r=await api("/api/auth/bootstrap");if(!r.ok){clear("Sign-in is taking a break");status(message(r.data));panel.append(button("Try again",boot,"btn"));return;}csrf=r.data.csrf;state=r.data;if(state.authenticated){showState();return;}signIn();var notice=new URL(location.href).searchParams.get("notice");if(notice)status(message({code:notice}));}
  boot();
})();`;
