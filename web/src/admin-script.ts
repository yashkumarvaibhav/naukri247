/** Browser behaviour for the admin suite. The exchange function is the step-up and degrade contract. */
export const ADMIN_SCRIPT = String.raw`(function(){
  function reasonOk(value){
    var text=String(value==null?"":value).trim();
    return text.length>=10&&text.length<=500;
  }
  function expiryKind(idle, absolute, now){
    var abs=Date.parse(absolute||"");
    var idl=Date.parse(idle||"");
    if(Number.isFinite(abs)&&abs<=now)return "absolute";
    if(Number.isFinite(idl)&&idl<=now)return "idle";
    return "";
  }
  function codeOf(sent){return sent&&sent.body&&typeof sent.body.code==="string"?sent.body.code:"";}
  function retryText(sent){
    var seconds=sent&&sent.body&&typeof sent.body.retryAfter==="number"?sent.body.retryAfter:0;
    if(seconds>=120)return "Too many tries. Please wait "+Math.ceil(seconds/60)+" minutes before trying again.";
    if(seconds>0)return "Too many tries. Please wait "+Math.round(seconds)+" seconds before trying again.";
    return "Too many tries. Please wait 15 minutes before trying again.";
  }
  function finish(sent, steppedUp){
    var code=codeOf(sent);
    if(sent.status>=200&&sent.status<300)return {kind:"ok", message:"Saved.", status:sent.status, body:sent.body, steppedUp:steppedUp};
    if(sent.status===401&&code==="signed_out")return {kind:"locked", message:"Sign in again to continue.", steppedUp:steppedUp};
    if(sent.status===401)return {kind:"locked", message:"Admin mode has ended. Enter a fresh authenticator code to continue.", steppedUp:steppedUp};
    if(sent.status===403&&code==="csrf")return {kind:"rejected", message:"That request was blocked. Nothing else on the page was changed.", steppedUp:steppedUp};
    if(sent.status===403)return {kind:"rejected", message:"This action isn't available for this account.", steppedUp:steppedUp};
    if(sent.status===409&&code==="conflict")return {kind:"degraded", message:"That changed while this page was open. What you were looking at is still here.", steppedUp:steppedUp};
    if(sent.status===409)return {kind:"degraded", message:"That changed while this page was open. What you were looking at is still here.", steppedUp:steppedUp};
    if(sent.status===429)return {kind:"rejected", message:retryText(sent), steppedUp:steppedUp};
    if(sent.status===422)return {kind:"rejected", message:"Check the details and try again. Nothing else was changed.", steppedUp:steppedUp};
    return {kind:"degraded", message:"We couldn't save that. Nothing else on the page was changed.", steppedUp:steppedUp};
  }
  async function exchange(req, io){
    if(req.reasonRequired&&!reasonOk(req.reason))return {kind:"rejected", message:"Enter a reason of 10–500 characters.", steppedUp:false};
    if(req.destructive&&!req.confirmed)return {kind:"rejected", message:"Confirm this action to continue.", steppedUp:false};
    var headers={"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"};
    var sent;
    try{sent=await io.fetch(req.url,{method:req.method,body:JSON.stringify(req.body),headers:headers});}
    catch(e){return {kind:"degraded", message:"We couldn't save that. Nothing else on the page was changed.", steppedUp:false};}
    if(!sent||sent.status!==428)return finish(sent||{status:0}, false);
    var code="";
    try{code=String(await io.askCode()||"").trim();}catch(e){code="";}
    if(!code)return {kind:"rejected", message:"Verify it's you", steppedUp:false};
    var up;
    try{up=await io.fetch("/api/admin/session/step-up",{method:"POST",body:JSON.stringify({code:code}),headers:headers});}
    catch(e){return {kind:"degraded", message:"We couldn't confirm that code. Nothing else on the page was changed.", steppedUp:true};}
    if(!up||up.status<200||up.status>=300)return {kind:"rejected", message:"That code doesn't match. Try again.", steppedUp:true};
    var again;
    try{again=await io.fetch(req.url,{method:req.method,body:JSON.stringify(req.body),headers:headers});}
    catch(e){return {kind:"degraded", message:"We couldn't save that. Nothing else on the page was changed.", steppedUp:true};}
    if(again&&again.status===428)return {kind:"rejected", message:"Verify it's you again to continue.", steppedUp:true};
    return finish(again||{status:0}, true);
  }
  if(globalThis.NAUKRI247_ADMIN_TEST==="1")globalThis.naukri247Admin={reasonOk:reasonOk,expiryKind:expiryKind,exchange:exchange};
  var csrf="";
  var root=typeof document==="undefined"?null:document.querySelector("[data-admin-suite]");
  if(!root)return;
  var panel=document.getElementById("admin-panel");
  var status=document.getElementById("admin-status");
  var confirmWait=null;
  var codeWait=null;
  function say(text){if(status)status.textContent=text;}
  function showDialog(id){var box=document.getElementById(id);if(!box)return null;if(box.showModal)box.showModal();else box.setAttribute("open","");return box;}
  function closeDialog(id){var box=document.getElementById(id);if(!box)return;if(box.close)box.close();else box.removeAttribute("open");}
  function askConfirm(message){
    return new Promise(function(resolve){
      var text=document.getElementById("admin-confirm-text");
      if(!text||!showDialog("admin-confirm")){resolve(false);return;}
      text.textContent=message;
      confirmWait=resolve;
      var yes=document.getElementById("admin-confirm-yes");
      if(yes)yes.focus();
    });
  }
  function askCode(){
    return new Promise(function(resolve){
      var field=document.getElementById("admin-step-up-code");
      var note=document.getElementById("admin-step-up-status");
      if(note)note.textContent="";
      if(field)field.value="";
      if(!showDialog("admin-step-up")){resolve("");return;}
      codeWait=resolve;
      if(field)field.focus();
    });
  }
  function lock(kind){
    if(root.getAttribute("data-admin-locked")==="1")return;
    root.setAttribute("data-admin-locked","1");
    var message=kind==="absolute"?"Admin mode ended after 8 hours. Enter a fresh authenticator code to continue.":"Admin mode paused after 15 minutes without activity. Enter a fresh authenticator code to continue.";
    if(!panel)return;
    panel.replaceChildren();
    var heading=document.createElement("h1");
    heading.className="page-title";
    heading.textContent="Admin mode is locked";
    var copy=document.createElement("p");
    copy.textContent=message;
    var form=document.createElement("form");
    form.setAttribute("data-admin-unlock","");
    var label=document.createElement("label");
    label.htmlFor="admin-relock-code";
    label.textContent="Authenticator or recovery code";
    var field=document.createElement("input");
    field.id="admin-relock-code";
    field.name="code";
    field.autocomplete="one-time-code";
    field.required=true;
    field.maxLength=80;
    var button=document.createElement("button");
    button.className="btn primary";
    button.type="submit";
    button.textContent="Unlock admin mode";
    var note=document.createElement("p");
    note.setAttribute("data-admin-unlock-status","");
    note.setAttribute("role","status");
    form.append(label,field,button,note);
    panel.append(heading,copy,form);
    heading.tabIndex=-1;
    heading.focus();
  }
  function tick(){
    if(root.getAttribute("data-admin-state")!=="open")return;
    var kind=expiryKind(root.getAttribute("data-idle"), root.getAttribute("data-expires"), Date.now());
    if(kind)lock(kind);
  }
  setInterval(tick,15000);
  async function load(id, query){
    if(!/^[a-z0-9-]{1,40}$/.test(id||""))return;
    var kind=expiryKind(root.getAttribute("data-idle"), root.getAttribute("data-expires"), Date.now());
    if(kind){lock(kind);return;}
    if(root.getAttribute("data-admin-locked")==="1"||!panel)return;
    try{
      var response=await fetch("/admin/sections/"+encodeURIComponent(id)+(query?"?"+query:""),{headers:{"x-naukri247-admin-fragment":"1",accept:"text/html"},credentials:"same-origin",cache:"no-store"});
      if(response.status===401){lock(expiryKind(root.getAttribute("data-idle"), root.getAttribute("data-expires"), Date.now())||"idle");return;}
      if(!response.ok){say("This section is temporarily unavailable. What you were looking at is still here.");return;}
      var html=await response.text();
      if(html.indexOf("<script")!==-1){say("This section is temporarily unavailable. What you were looking at is still here.");return;}
      panel.innerHTML=html;
      var deadlines=panel.querySelector("[data-admin-deadlines]");
      if(deadlines){
        root.setAttribute("data-idle", deadlines.getAttribute("data-idle")||"");
        root.setAttribute("data-expires", deadlines.getAttribute("data-expires")||"");
      }
      if(history.replaceState)history.replaceState(null,"","/admin#"+id);
      root.querySelectorAll("a[data-admin-section]").forEach(function(link){
        if(link.getAttribute("data-admin-section")===id&&!link.hasAttribute("data-admin-query"))link.setAttribute("aria-current","page");
        else link.removeAttribute("aria-current");
      });
      var heading=panel.querySelector("h1");
      if(heading){heading.setAttribute("tabindex","-1");heading.focus();}
    }catch(e){say("This section is temporarily unavailable. What you were looking at is still here.");}
  }
  function formRequest(form){
    var data=new FormData(form);
    var action=form.getAttribute("action")||"";
    var body={};
    data.forEach(function(value, key){
      var text=String(value);
      var control=form.querySelector('[name="'+CSS.escape(key)+'"]');
      if(control&&control.hasAttribute("data-path")){action=action.split("{"+key+"}").join(encodeURIComponent(text));return;}
      if(control&&control.getAttribute("data-json")==="boolean"){body[key]=text==="true";return;}
      if(control&&control.getAttribute("data-json")==="number"){body[key]=Number(text);return;}
      if(key==="targets"){body.targets=text.split(/[\s,]+/).filter(Boolean);return;}
      if(text===""&&control&&control.hasAttribute("data-optional"))return;
      if(Object.prototype.hasOwnProperty.call(body,key)){
        if(!Array.isArray(body[key]))body[key]=[body[key]];
        body[key].push(text);
      }else body[key]=text;
    });
    if(typeof body.roles==="string")body.roles=[body.roles];
    return {url:action,method:(form.getAttribute("data-method")||form.getAttribute("method")||"POST").toUpperCase(),body:body,reasonRequired:!!form.querySelector('[name="reason"]'),reason:body.reason||"",destructive:form.hasAttribute("data-confirm"),confirmed:false,confirmText:form.getAttribute("data-confirm")||""};
  }
  async function postJson(url, body){
    return ioFetch(url,{method:"POST",headers:{"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"},body:JSON.stringify(body)});
  }
  async function accountCsrf(){
    if(csrf)return csrf;
    try{
      var me=await fetch("/api/auth/me",{credentials:"same-origin",cache:"no-store",headers:{accept:"application/json"}});
      var data=await me.json();
      if(data&&typeof data.csrf==="string")csrf=data.csrf;
    }catch(e){csrf="";}
    return csrf;
  }
  async function ioFetch(url, init){
    var headers={};
    var supplied=init.headers||{};
    for(var key in supplied)headers[key]=supplied[key];
    if(init.method&&init.method!=="GET"&&init.method!=="HEAD"){
      var token=await accountCsrf();
      if(token)headers["x-csrf-token"]=token;
    }
    var response=await fetch(url,{method:init.method,credentials:"same-origin",cache:"no-store",headers:headers,body:init.body});
    var payload=null;
    try{payload=await response.json();}catch(e){payload=null;}
    return {status:response.status, body:payload};
  }
  function showCodes(codes){
    var box=document.getElementById("admin-codes");
    var list=document.getElementById("admin-codes-list");
    if(!box||!list||!Array.isArray(codes))return false;
    list.replaceChildren();
    codes.slice(0,10).forEach(function(code){
      if(typeof code!=="string"||code.length<4||code.length>80)return;
      var item=document.createElement("li");
      item.textContent=code;
      list.append(item);
    });
    box.hidden=false;
    return true;
  }
  async function beginWrite(form){
    var req=formRequest(form);
    if(req.url.indexOf("{")!==-1){say("Check the details and try again. Nothing else was changed.");return;}
    if(Array.isArray(req.body.targets)&&req.body.targets.length>500){say("A bulk proposal can include at most 500 targets. Nothing was submitted.");return;}
    if(Array.isArray(req.body.targets)&&req.body.targets.length===0){say("Enter at least one target id. Nothing was submitted.");return;}
    if(req.destructive){
      var confirmed=await askConfirm(req.confirmText||"Confirm this action");
      if(!confirmed){say("Nothing was changed.");return;}
      req.confirmed=true;
    }
    var result=await exchange(req,{fetch:ioFetch, askCode:askCode});
    if(result.kind==="locked"){lock("idle");say(result.message);return;}
    if(result.kind==="ok"&&result.body&&showCodes(result.body.backupCodes||result.body.codes)){say("Save these backup codes now. They will not be shown again.");return;}
    if(result.kind==="ok"&&result.body&&typeof result.body.token==="string"&&result.body.token.length>=8&&result.body.token.length<=200){say("Save this token now. It is shown once: "+result.body.token);return;}
    if(result.kind==="ok"&&result.body&&typeof result.body.approvalId==="string"){say("Submitted for approval. The approval id is shown once: "+result.body.approvalId);return;}
    if(result.kind==="ok"&&result.body&&result.body.status==="pending"&&typeof result.body.id==="string"){say("Submitted for approval. The approval id is shown once: "+result.body.id);return;}
    say(result.message);
    if(result.kind==="ok"){
      var current=(location.hash||"").replace(/^#/,"");
      if(/^[a-z0-9-]{1,40}$/.test(current))load(current,"");
    }
  }
  async function unlock(form){
    var note=form.querySelector("[data-admin-unlock-status]");
    var field=form.querySelector('[name="code"]');
    var code=field?String(field.value||"").trim():"";
    if(field)field.value="";
    if(!code){if(note)note.textContent="Enter a current authenticator code or one unused recovery code.";return;}
    try{
      var result=await postJson("/api/admin/session",{code:code});
      if(result.status===429){if(note)note.textContent=retryText(result);return;}
      if(result.status>=200&&result.status<300){location.reload();return;}
      if(result.body&&result.body.code==="admin_mode_required"){if(note)note.textContent="Admin mode is still locked. Try the code again.";return;}
      if(note)note.textContent=result.status===0?"We couldn't unlock admin mode. Try again in a moment.":result.status===403?"This action isn't available for this account.":"That code doesn't match. Try again.";
    }catch(e){if(note)note.textContent="We couldn't unlock admin mode. Try again in a moment.";}
  }
  async function acceptInvite(form){
    var note=form.querySelector("[data-admin-accept-status]");
    var field=form.querySelector('[name="token"]');
    var token=field?String(field.value||"").trim():"";
    if(field)field.value="";
    if(token.length<8||token.length>200){if(note)note.textContent="Paste the invite token from the email.";return;}
    try{
      var result=await postJson("/api/admin/staff/invites/accept",{token:token});
      if(note)note.textContent=result.status>=200&&result.status<300?"Invite accepted. Unlock admin mode to continue.":(result.status===422?"Two-step verification has to be on before an invite can be accepted.":"We couldn't accept that invite. Nothing else was changed.");
    }catch(e){if(note)note.textContent="We couldn't accept that invite. Nothing else was changed.";}
  }
  async function downloadCsv(button){
    var query=button.getAttribute("data-admin-query")||"";
    async function pull(){
      var response=await fetch("/api/admin/audit/export.csv"+(query?"?"+query:""),{headers:{"x-naukri247-admin":"1",accept:"text/csv"},credentials:"same-origin",cache:"no-store"});
      return response;
    }
    try{
      var response=await pull();
      if(response.status===428){
        var code=String(await askCode()||"").trim();
        if(!code){say("Verify it's you");return;}
        var up=await postJson("/api/admin/session/step-up",{code:code});
        if(up.status<200||up.status>=300){say("That code doesn't match. Try again.");return;}
        response=await pull();
        if(response.status===428){say("Verify it's you again to continue.");return;}
      }
      if(!response.ok){say("The audit export is temporarily unavailable. The trail on this page is unchanged.");return;}
      var blob=await response.blob();
      var url=URL.createObjectURL(blob);
      var link=document.createElement("a");
      link.href=url;
      link.download="naukri247-audit.csv";
      link.click();
      URL.revokeObjectURL(url);
      say("Audit export downloaded.");
    }catch(e){say("The audit export is temporarily unavailable. The trail on this page is unchanged.");}
  }
  root.addEventListener("click",function(event){
    var confirmYes=event.target.closest&&event.target.closest("#admin-confirm-yes");
    var confirmNo=event.target.closest&&event.target.closest("#admin-confirm-no");
    if(confirmYes||confirmNo){
      closeDialog("admin-confirm");
      if(confirmWait){var fn=confirmWait;confirmWait=null;fn(!!confirmYes);} 
      return;
    }
    var cancel=event.target.closest&&event.target.closest("[data-step-up-cancel]");
    if(cancel){closeDialog("admin-step-up");if(codeWait){var stop=codeWait;codeWait=null;stop("");}return;}
    var exporter=event.target.closest&&event.target.closest("[data-admin-export]");
    if(exporter){event.preventDefault();downloadCsv(exporter);return;}
    var link=event.target.closest&&event.target.closest("a[data-admin-section]");
    if(!link||!root.contains(link))return;
    event.preventDefault();
    load(link.getAttribute("data-admin-section"), link.getAttribute("data-admin-query")||"");
  });
  root.addEventListener("submit",function(event){
    var form=event.target;
    if(!form||!form.getAttribute)return;
    if(form.id==="admin-step-up-form"){
      event.preventDefault();
      var field=document.getElementById("admin-step-up-code");
      var code=field?String(field.value||"").trim():"";
      if(field)field.value="";
      closeDialog("admin-step-up");
      if(codeWait){var resume=codeWait;codeWait=null;resume(code);} 
      return;
    }
    if(form.hasAttribute("data-admin-unlock")){event.preventDefault();unlock(form);return;}
    if(form.hasAttribute("data-admin-accept")){event.preventDefault();acceptInvite(form);return;}
    if(form.hasAttribute("data-admin-filter")){
      event.preventDefault();
      var params=new URLSearchParams(new FormData(form));
      load(form.getAttribute("data-admin-section"), params.toString());
      return;
    }
    if(!form.hasAttribute("data-admin-write"))return;
    event.preventDefault();
    beginWrite(form);
  });
  var hash=(location.hash||"").replace(/^#/,"");
  if(/^[a-z0-9-]{1,40}$/.test(hash)&&root.querySelector('a[data-admin-section="'+hash+'"]'))load(hash,"");
  tick();
})();`;

export const ANNOUNCEMENT_SCRIPT = String.raw`(function(){
  var main=typeof document==="undefined"?null:document.getElementById("content");
  if(!main||!main.parentNode)return;
  fetch("/api/announcements/active",{credentials:"same-origin",cache:"no-store",headers:{accept:"application/json"}})
    .then(function(response){if(!response.ok)return null;return response.json();})
    .then(function(data){
      if(!data)return;
      var source=data.announcement===undefined?data:data.announcement;
      if(!source||typeof source.text!=="string")return;
      var text=source.text.trim();
      if(!text||text.length>280)return;
      var banner=document.createElement("div");
      banner.className="announcement-banner";
      banner.setAttribute("role","status");
      var copy=document.createElement("p");
      copy.append(document.createTextNode(text));
      var href=typeof source.link==="string"?source.link:source.href;
      if(typeof href==="string"&&href.charAt(0)==="/"&&href.charAt(1)!=="/"&&href.indexOf("\\")<0&&href.indexOf("?")<0&&href.length<=200){
        var link=document.createElement("a");
        link.href=href;
        link.textContent="Read more";
        copy.append(document.createTextNode(" "));
        copy.append(link);
      }
      banner.append(copy);
      main.parentNode.insertBefore(banner, main);
    })
    .catch(function(){});
})();`;

export const REPORT_SCRIPT = String.raw`(function(){
  if(typeof document==="undefined")return;
  document.addEventListener("submit",function(event){
    var form=event.target;
    if(!form||!form.hasAttribute||!form.hasAttribute("data-report-job"))return;
    event.preventDefault();
    var status=form.querySelector("[data-report-status]");
    var id=form.getAttribute("data-job-id")||"";
    if(!/^[1-9][0-9]{0,17}$/.test(id)){if(status)status.textContent="We couldn't send that report. The job is still here. Try again in a moment.";return;}
    var data=new FormData(form);
    var reason=String(data.get("reason")||"");
    var note=String(data.get("note")||"");
    if(note.length>500){if(status)status.textContent="Keep the note to 500 characters.";return;}
    if(["scam","duplicate","broken_link","other"].indexOf(reason)<0){if(status)status.textContent="Choose what's wrong with this job.";return;}
    var button=form.querySelector('button[type="submit"]');
    if(button)button.disabled=true;
    var body={reason:reason};
    if(note.trim())body.note=note.trim();
    fetch("/api/jobs/"+encodeURIComponent(id)+"/report",{method:"POST",credentials:"same-origin",cache:"no-store",headers:{"content-type":"application/json","accept":"application/json"},body:JSON.stringify(body)})
      .then(function(response){return response.json().catch(function(){return null;}).then(function(payload){return {ok:response.ok,status:response.status,code:payload&&payload.code};});})
      .then(function(result){
        var message="We couldn't send that report. The job is still here. Try again in a moment.";
        if(result.ok)message="Thanks. We received your report.";
        else if(result.status===429)message="Too many tries. Please wait a minute before trying again.";
        else if(result.status===422)message="Check the reason and try again. The job is still here.";
        else if(result.code==="not_found")message="This job isn't open any more. The page is still here.";
        if(status)status.textContent=message;
        if(result.ok)form.reset();
      })
      .catch(function(){if(status)status.textContent="We couldn't send that report. The job is still here. Try again in a moment.";})
      .finally(function(){if(button)button.disabled=false;});
  });
})();`;
