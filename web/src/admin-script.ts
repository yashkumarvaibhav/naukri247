/** Browser behaviour for the admin suite (AU-1..AU-6). */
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
  function bulkTargetOutcome(action, state, fallbackBefore, targetState){
    if(action==="hide"&&state==="Hidden")return {effect:"Already hidden · no change",noOp:true,noOpKind:"already hidden"};
    if(action==="restore"&&(state==="Live"||state==="Quarantined")){
      return state==="Quarantined"?{effect:"Not hidden · no change",noOp:true,noOpKind:"not hidden"}:{effect:"Already live · no change",noOp:true,noOpKind:"already live"};
    }
    if(action==="quarantine"&&state==="Quarantined")return {effect:"Already quarantined · no change",noOp:true,noOpKind:"already quarantined"};
    if(action==="release"&&(state==="Active"||state==="Disabled")){
      return state==="Disabled"?{effect:"Not quarantined · no change",noOp:true,noOpKind:"not quarantined"}:{effect:"Already active · no change",noOp:true,noOpKind:"already active"};
    }
    return {effect:(state||fallbackBefore)+" → "+targetState,noOp:false,noOpKind:""};
  }
  function bulkPreviewSummary(action, validIds, knownMap){
    var isBoard=action==="quarantine"||action==="release";
    var kind=isBoard?"board":"job";
    var targetState=action==="hide"?"Hidden":action==="restore"?"Live":action==="quarantine"?"Quarantined":"Active";
    var fallbackBefore=action==="hide"?"Live":action==="restore"?"Hidden":action==="quarantine"?"Active":"Quarantined";
    var noOpCount=0, remainingNoOp=0, noOpKinds={};
    var rows=[];
    for(var i=0;i<validIds.length;i++){
      var id=validIds[i];
      var info=knownMap?knownMap[kind+":"+id]:null;
      var out=bulkTargetOutcome(action, info&&info.state?info.state:"", fallbackBefore, targetState);
      if(out.noOp){
        noOpCount++;
        noOpKinds[out.noOpKind]=true;
        if(i>=10)remainingNoOp++;
      }
      if(i<10){
        rows.push({id:id,label:(info&&info.label)?info.label:(isBoard?"Board #"+id:"Job #"+id),effect:out.effect,known:!!info});
      }
    }
    var changeCount=validIds.length-noOpCount;
    var submitLabel=validIds.length===0?"Send changes for approval":changeCount===0?"Send request (no changes)":"Send "+changeCount+" "+(changeCount===1?"change":"changes")+" for approval";
    var kindKeys=Object.keys(noOpKinds);
    var noOpPhrase=kindKeys.length===1?kindKeys[0]:"no change";
    var summaryHint=validIds.length>0&&noOpCount>0
      ?(changeCount+" will change · "+noOpCount+" "+noOpPhrase+". The owner sees this exact list in Approvals.")
      :"The owner sees this exact list in Approvals.";
    return {rows:rows,changeCount:changeCount,noOpCount:noOpCount,remainingNoOp:remainingNoOp,submitLabel:submitLabel,summaryHint:summaryHint};
  }
  if(globalThis.NAUKRI247_ADMIN_TEST==="1")globalThis.naukri247Admin={reasonOk:reasonOk,expiryKind:expiryKind,exchange:exchange,bulkPreviewSummary:bulkPreviewSummary};
  if(typeof document==="undefined")return;

  var csrf="";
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
    var supplied=(init&&init.headers)||{};
    for(var key in supplied)headers[key]=supplied[key];
    if(init&&init.method&&init.method!=="GET"&&init.method!=="HEAD"){
      var token=await accountCsrf();
      if(token)headers["x-csrf-token"]=token;
    }
    var response=await fetch(url,{method:(init&&init.method)||"GET",credentials:"same-origin",cache:"no-store",headers:headers,body:init?init.body:undefined});
    var payload=null;
    try{payload=await response.json();}catch(e){payload=null;}
    return {status:response.status, body:payload};
  }
  async function postJson(url, body){
    return ioFetch(url,{method:"POST",headers:{"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"},body:JSON.stringify(body)});
  }

  // Handle /admin/invite#<token> fragment stripping and invite acceptance outside [data-admin-suite].
  var inviteRoot=document.querySelector("[data-admin-invite]");
  if(inviteRoot){
    var fragmentToken="";
    var h=(location.hash||"").replace(/^#/,"").trim();
    if(/^[A-Za-z0-9_-]{8,200}$/.test(h)){
      fragmentToken=h;
      if(history.replaceState)history.replaceState(null,"","/admin/invite");
    }else{
      var wrap=inviteRoot.querySelector("[data-invite-token-wrap]");
      if(wrap)wrap.hidden=false;
    }
    inviteRoot.addEventListener("click",function(event){
      var decline=event.target.closest&&event.target.closest("[data-invite-decline]");
      if(!decline)return;
      fragmentToken="";
      var tokenField=inviteRoot.querySelector('[name="token"]');
      if(tokenField)tokenField.value="";
      var codeField=inviteRoot.querySelector('[name="code"]');
      if(codeField)codeField.value="";
      var st=inviteRoot.querySelector("[data-admin-accept-status]");
      if(st)st.textContent="Invite declined. Nothing on your account was changed.";
    });
    inviteRoot.addEventListener("submit",async function(event){
      var form=event.target;
      if(!form||!form.hasAttribute("data-admin-accept"))return;
      event.preventDefault();
      var note=form.querySelector("[data-admin-accept-status]");
      var tokenField=form.querySelector('[name="token"]');
      var token=fragmentToken||(tokenField?String(tokenField.value||"").trim():"");
      if(token.length<8||token.length>200){
        if(note)note.textContent="Paste the invite token from your invite email.";
        if(tokenField&&!tokenField.closest("[hidden]"))tokenField.focus();
        return;
      }
      var codeField=form.querySelector('[name="code"]');
      var code=codeField?String(codeField.value||"").trim():"";
      if(!/^[0-9]{6}$/.test(code)){
        if(note)note.textContent="Enter the 6-digit authenticator code.";
        if(codeField)codeField.focus();
        return;
      }
      var btn=form.querySelector('button[type="submit"]');
      if(btn)btn.disabled=true;
      try{
        var acc=await postJson("/api/admin/staff/invites/accept",{token:token});
        if(acc.status<200||acc.status>=300){
          if(note)note.textContent=acc.status===422?"Turn on two-step verification in Account settings or check that your invite is still valid.":"We couldn't accept that invite. Nothing else was changed.";
          return;
        }
        fragmentToken="";
        if(tokenField)tokenField.value="";
        var unlocked=await postJson("/api/admin/session",{code:code});
        if(codeField)codeField.value="";
        if(unlocked.status>=200&&unlocked.status<300){location.assign("/admin");return;}
        if(note)note.textContent="Invite accepted. Opening the unlock screen…";
        location.assign("/admin");
      }catch(e){
        if(note)note.textContent="We couldn't reach our servers right now. Try again in a moment.";
      }finally{
        if(btn)btn.disabled=false;
      }
    });
    return;
  }

  // Global topbar / drawer listeners.
  document.addEventListener("click",async function(event){
    var lockBtn=event.target.closest&&event.target.closest("[data-admin-lock-now]");
    if(lockBtn){
      lockBtn.disabled=true;
      var closed=await ioFetch("/api/admin/session",{method:"DELETE",headers:{"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"}}).catch(function(){return null;});
      if(closed&&closed.status===200){location.assign("/admin");return;}
      lockBtn.disabled=false;
      var warning=lockBtn.parentElement.querySelector("[data-lock-error]");
      if(!warning){
        warning=document.createElement("span");
        warning.setAttribute("data-lock-error","");
        warning.setAttribute("role","alert");
        lockBtn.after(warning);
      }
      warning.textContent="Admin mode is still open. Try again, or sign out.";
      return;
    }
    var menuBtn=event.target.closest&&event.target.closest(".adm-menu-btn[aria-controls='adm-drawer']");
    if(menuBtn){
      var drawer=document.getElementById("adm-drawer");
      if(drawer){
        drawer.hidden=false;
        menuBtn.setAttribute("aria-expanded","true");
        var closeBtn=drawer.querySelector("[data-adm-drawer-close]");
        if(closeBtn&&closeBtn.focus)closeBtn.focus();
      }
      return;
    }
    var closeDrawer=event.target.closest&&event.target.closest("[data-adm-drawer-close]");
    if(closeDrawer){
      var d=document.getElementById("adm-drawer");
      if(d)d.hidden=true;
      var opener=document.querySelector(".adm-menu-btn[aria-controls='adm-drawer']");
      if(opener){opener.setAttribute("aria-expanded","false");opener.focus();}
    }
  });
  document.addEventListener("keydown",function(event){
    if(event.key==="Escape"){
      var d=document.getElementById("adm-drawer");
      if(d&&!d.hidden){
        d.hidden=true;
        var opener=document.querySelector(".adm-menu-btn[aria-controls='adm-drawer']");
        if(opener){opener.setAttribute("aria-expanded","false");opener.focus();}
      }
    }
  });

  var root=document.querySelector("[data-admin-suite]");
  if(!root)return;
  var panel=document.getElementById("admin-panel");
  var status=document.getElementById("admin-status");
  var confirmWait=null, codeWait=null, toastTimer=null, lockoutTimer=null, lastUndo=null;

  function say(text){if(status)status.textContent=text||"";}
  function showToast(text, undoCfg){
    var box=document.getElementById("admin-toast");
    var msg=box&&box.querySelector("[data-toast-text]");
    var btn=box&&box.querySelector("[data-toast-undo]");
    if(!box||!msg){say(text);return;}
    msg.textContent=text;
    lastUndo=undoCfg||null;
    if(btn)btn.hidden=!undoCfg;
    box.hidden=false;
    if(toastTimer)clearTimeout(toastTimer);
    toastTimer=setTimeout(function(){box.hidden=true;lastUndo=null;},8000);
  }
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
  function markHeaderLocked(){
    document.querySelectorAll("[data-adm-header-status]").forEach(function(el){
      var dot=el.querySelector(".adm-dot");
      if(dot)dot.className="adm-dot";
      var txt=el.lastElementChild;
      if(txt)txt.textContent="Admin mode locked";
    });
    document.querySelectorAll("[data-adm-mobile-strip]").forEach(function(el){
      var dot=el.querySelector(".adm-dot");
      if(dot)dot.className="adm-dot";
      var wrap=el.firstElementChild;
      var txt=wrap&&wrap.lastElementChild;
      if(txt)txt.textContent="Admin mode locked";
    });
    document.querySelectorAll("[data-admin-lock-now]").forEach(function(btn){btn.hidden=true;});
  }
  function lock(kind){
    if(root.getAttribute("data-admin-locked")==="1")return;
    root.setAttribute("data-admin-locked","1");
    document.body.setAttribute("data-admin-locked","1");
    markHeaderLocked();
    var drawer=document.getElementById("adm-drawer");
    if(drawer&&!drawer.hidden)drawer.hidden=true;
    var sideNav=document.querySelector(".adm-shell > .adm-nav");
    if(sideNav)sideNav.inert=true;
    if(panel)panel.inert=true;
    var staffBanner=root.querySelector("[data-staff-banner]");
    if(staffBanner)staffBanner.inert=true;
    var message=kind==="absolute"?"Admin mode ended after 8 hours. Enter a fresh authenticator code to continue.":"You were away for 15 minutes. This page stays where it was; enter a code to carry on.";
    var existing=document.getElementById("admin-lock-overlay");
    if(existing)existing.remove();
    var overlay=document.createElement("div");
    overlay.id="admin-lock-overlay";
    overlay.className="adm-lock-overlay";
    overlay.setAttribute("role","dialog");
    overlay.setAttribute("aria-modal","true");
    overlay.setAttribute("aria-labelledby","admin-relock-heading");
    var card=document.createElement("section");
    card.className="adm-card";
    var heading=document.createElement("h2");
    heading.id="admin-relock-heading";
    heading.className="adm-h2";
    heading.textContent="Admin mode locked";
    var copy=document.createElement("p");
    copy.className="adm-lbl";
    copy.style.marginTop="8px";
    copy.textContent=message;
    var form=document.createElement("form");
    form.setAttribute("data-admin-unlock","");
    var label=document.createElement("label");
    label.className="adm-fl";
    label.htmlFor="admin-relock-code";
    label.textContent="Authenticator code";
    var field=document.createElement("input");
    field.className="adm-fld adm-mono";
    field.style.letterSpacing=".3em";
    field.id="admin-relock-code";
    field.name="code";
    field.inputMode="numeric";
    field.autocomplete="one-time-code";
    field.required=true;
    field.maxLength=40;
    field.placeholder="••••••";
    var button=document.createElement("button");
    button.className="adm-btn pri";
    button.style.marginTop="14px";
    button.type="submit";
    button.textContent="Unlock";
    var note=document.createElement("p");
    note.className="adm-hint";
    note.setAttribute("data-admin-unlock-status","");
    note.setAttribute("role","alert");
    note.hidden=true;
    form.append(label,field,button,note);
    card.append(heading,copy,form);
    overlay.append(card);
    root.append(overlay);
    field.focus({preventScroll:true});
  }
  function tick(){
    if(root.getAttribute("data-admin-state")!=="open")return;
    var kind=expiryKind(root.getAttribute("data-idle"), root.getAttribute("data-expires"), Date.now());
    if(kind)lock(kind);
  }
  setInterval(tick,15000);
  window.addEventListener("focus",tick);
  document.addEventListener("visibilitychange",function(){if(!document.hidden)tick();});

  function sectionUrl(id, query){
    var base=id==="dashboard"?"/admin":"/admin/sections/"+encodeURIComponent(id);
    return query?base+"?"+query:base;
  }
  function parseBulkTargets(raw){
    var lines=String(raw||"").split(/\r?\n/).map(function(s){return s.trim();}).filter(Boolean);
    var seen={}, valid=[], dups=0, bad=0;
    lines.forEach(function(line){
      var m=/^[1-9][0-9]{0,17}$/.exec(line)||/\/jobs\/([1-9][0-9]{0,17})(?:[?#].*)?$/.exec(line);
      if(!m){bad++;return;}
      var id=m[1]||m[0];
      if(seen[id]){dups++;return;}
      seen[id]=true;
      valid.push(id);
    });
    return {valid:valid.slice(0,500), over:valid.length>500?valid.length-500:0, dups:dups, bad:bad};
  }
  var bulkKnown={};
  var bulkPending={};
  function syncBulkKnown(){
    var form=document.getElementById("bulk-form");
    if(!form)return;
    var raw=form.getAttribute("data-bulk-known");
    if(!raw)return;
    try{
      var parsed=JSON.parse(raw);
      if(parsed&&typeof parsed==="object")Object.keys(parsed).forEach(function(k){bulkKnown[k]=parsed[k];});
    }catch(e){}
  }
  function fetchBulkTarget(kind,id){
    var key=kind+":"+id;
    if(bulkPending[key]||bulkKnown[key])return;
    bulkPending[key]=true;
    fetch("/api/admin/catalog/"+kind+"s/"+encodeURIComponent(id),{headers:{"x-naukri247-admin":"1",accept:"application/json"},credentials:"same-origin",cache:"no-store"})
      .then(function(r){return r.ok?r.json():null;})
      .then(function(data){
        if(!data||typeof data!=="object"){bulkKnown[key]={label:(kind==="board"?"Board #":"Job #")+id,state:""};return;}
        if(kind==="board"){
          var bl=data.company?(data.platform?data.company+" · "+data.platform:data.company):"Board #"+id;
          var bs=data.state==="quarantined"||data.quarantined===true?"Quarantined":data.state==="disabled"?"Disabled":(data.state==="active"||data.quarantined===false)?"Active":"";
          bulkKnown[key]={label:bl,state:bs};
        }else{
          var jl=data.title?(data.company?data.title+" · "+data.company:data.title):"Job #"+id;
          var js=data.state==="hidden"||data.hidden===true?"Hidden":data.state==="quarantined"?"Quarantined":(data.state==="visible"||data.state==="needs_review"||data.hidden===false)?"Live":"";
          bulkKnown[key]={label:jl,state:js};
        }
      })
      .catch(function(){bulkKnown[key]={label:(kind==="board"?"Board #":"Job #")+id,state:""};})
      .finally(function(){delete bulkPending[key];refreshBulkPreview();});
  }
  function refreshBulkPreview(){
    var input=root.querySelector("[data-bulk-input]");
    if(!input)return;
    syncBulkKnown();
    var actEl=root.querySelector('#bulk-form input[name="action"]:checked');
    var action=actEl?actEl.value:"hide";
    var isBoard=action==="quarantine"||action==="release";
    var kind=isBoard?"board":"job";
    var parsed=parseBulkTargets(input.value);
    var summary=bulkPreviewSummary(action, parsed.valid, bulkKnown);
    var v=root.querySelector("[data-bulk-valid]"), d=root.querySelector("[data-bulk-dup]"), b=root.querySelector("[data-bulk-bad]"), p=root.querySelector("[data-bulk-preview]"), sub=root.querySelector("[data-bulk-submit]"), sumNote=root.querySelector("[data-bulk-summary]");
    if(v)v.textContent=String(parsed.valid.length);
    if(d)d.textContent=String(parsed.dups);
    if(b)b.textContent=String(parsed.bad);
    if(sub)sub.textContent=summary.submitLabel;
    if(sumNote)sumNote.textContent=summary.summaryHint;
    if(p){
      p.replaceChildren();
      if(parsed.valid.length===0){
        var emp=document.createElement("div");
        emp.style.padding="12px 14px";
        emp.style.color="var(--muted)";
        emp.textContent="Paste links or ids on the left to preview the request.";
        p.append(emp);
      }else{
        summary.rows.forEach(function(item,idx){
          if(!item.known)fetchBulkTarget(kind,item.id);
          var row=document.createElement("div");
          row.style.cssText="display:flex;flex-wrap:wrap;justify-content:space-between;align-items:baseline;gap:6px 12px;padding:11px 14px;font-size:14px";
          if(idx>0)row.style.borderTop="1px solid var(--line)";
          var left=document.createElement("span");
          left.textContent=item.label;
          var right=document.createElement("span");
          right.className="adm-mono";
          right.style.cssText="font-size:12px;color:var(--muted)";
          right.textContent=item.effect;
          row.append(left,right);
          p.append(row);
        });
        if(parsed.valid.length>10){
          var remaining=parsed.valid.length-10;
          var remainingChanged=remaining-summary.remainingNoOp;
          var more=document.createElement("div");
          more.style.cssText="padding:11px 14px;border-top:1px solid var(--line);color:var(--muted);font-size:13px";
          more.textContent=remaining+" more queued targets"+(summary.remainingNoOp>0?(remainingChanged===0?" (no change)":" ("+remainingChanged+" will change, "+summary.remainingNoOp+" no change)"):"");
          p.append(more);
        }
      }
    }
  }
  function hydrate(){
    root.querySelectorAll("[data-char-count]").forEach(function(el){
      var target=document.getElementById(el.getAttribute("data-char-count"));
      if(target)target.textContent=String(el.value.length)+" / "+String(el.maxLength||500);
    });
    refreshBulkPreview();
    var annInput=root.querySelector("[data-ann-preview-input]");
    var annBanner=root.querySelector("[data-ann-preview-banner]");
    if(annInput&&annBanner)annBanner.textContent=annInput.value.trim()||"Your announcement text appears here when live on the site.";
  }

  function focusLoadedPanel(id, fromLoad){
    if(!panel)return;
    var isNarrow=window.matchMedia&&window.matchMedia("(max-width: 1023px)").matches;
    var profileReason=id==="profiles"?panel.querySelector("[data-profile-reason-form]"):null;
    var profileDetail=id==="profiles"?panel.querySelector("[data-profile-detail]"):null;
    if(isNarrow&&(profileReason||profileDetail)){
      var target=profileReason||profileDetail;
      if(target&&target.scrollIntoView)target.scrollIntoView({block:"start",behavior:"instant"});
      if(profileReason){
        var kindSel=profileReason.querySelector("[data-profile-reason-kind]");
        if(kindSel)kindSel.focus({preventScroll:true});
      }else if(profileDetail){
        var dh=profileDetail.querySelector("h2");
        if(dh){dh.setAttribute("tabindex","-1");dh.focus({preventScroll:true});}
      }
      return;
    }
    if(!fromLoad)return;
    if(window.scrollTo)window.scrollTo(0,0);
    var heading=panel.querySelector("h1");
    if(heading){heading.setAttribute("tabindex","-1");heading.focus({preventScroll:true});}
  }

  async function load(id, query, push){
    if(!/^[a-z0-9-]{1,40}$/.test(id||""))return;
    var kind=expiryKind(root.getAttribute("data-idle"), root.getAttribute("data-expires"), Date.now());
    if(kind){lock(kind);return;}
    if(root.getAttribute("data-admin-locked")==="1"||!panel)return;
    var skelTimer=setTimeout(function(){
      if(!panel)return;
      panel.setAttribute("aria-busy","true");
      panel.innerHTML='<section class="adm-card" style="padding:22px"><p class="adm-lbl" role="status">Loading…</p><div class="adm-skeleton-row" style="width:80%"></div><div class="adm-skeleton-row" style="width:62%"></div><div class="adm-skeleton-row" style="width:74%"></div></section>';
    },300);
    try{
      var response=await fetch("/admin/sections/"+encodeURIComponent(id)+(query?"?"+query:""),{headers:{"x-naukri247-admin-fragment":"1",accept:"text/html"},credentials:"same-origin",cache:"no-store"});
      clearTimeout(skelTimer);
      panel.removeAttribute("aria-busy");
      if(response.status===401){lock(expiryKind(root.getAttribute("data-idle"), root.getAttribute("data-expires"), Date.now())||"idle");return;}
      var html=await response.text();
      if(html.indexOf("<script")!==-1){say("This section is temporarily unavailable. What you were looking at is still here.");return;}
      // A section that cannot be loaded answers 503 with the delayed card. Show that card.
      // Any other failure keeps the section that was already on screen.
      if(!response.ok && html.indexOf("adm-alert")===-1){say("This section is temporarily unavailable. What you were looking at is still here.");return;}
      panel.innerHTML=html;
      var deadlines=panel.querySelector("[data-admin-deadlines]");
      if(deadlines){
        root.setAttribute("data-idle", deadlines.getAttribute("data-idle")||"");
        root.setAttribute("data-expires", deadlines.getAttribute("data-expires")||"");
      }
      if(push!==false&&history.pushState)history.pushState({section:id,query:query||""},"",sectionUrl(id,query));
      document.querySelectorAll("a[data-admin-section]").forEach(function(link){
        if(link.getAttribute("data-admin-section")===id&&!link.hasAttribute("data-admin-query")&&link.classList.contains("adm-nav-link"))link.setAttribute("aria-current","page");
        else link.removeAttribute("aria-current");
      });
      var d=document.getElementById("adm-drawer");
      if(d&&!d.hidden){d.hidden=true;var m=document.querySelector(".adm-menu-btn[aria-controls='adm-drawer']");if(m)m.setAttribute("aria-expanded","false");}
      hydrate();
      focusLoadedPanel(id, true);
    }catch(e){
      clearTimeout(skelTimer);
      panel.removeAttribute("aria-busy");
      say("This section is temporarily unavailable. What you were looking at is still here.");
    }
  }
  window.addEventListener("popstate",function(){
    var m=/^\/admin\/sections\/([a-z0-9-]{1,40})$/.exec(location.pathname);
    var id=m?m[1]:(location.pathname==="/admin"?"dashboard":"");
    if(id)load(id, location.search.replace(/^\?/,""), false);
  });

  function currentSectionAndQuery(){
    var m=/^\/admin\/sections\/([a-z0-9-]{1,40})$/.exec(location.pathname);
    return {id:m?m[1]:"dashboard", query:location.search.replace(/^\?/,"")};
  }

  function formRequest(form, overrideAction, overrideConfirm){
    var data=new FormData(form);
    var action=overrideAction||form.getAttribute("action")||"";
    var body={}, inlineCode="", roleList=[];
    form.querySelectorAll('input[type="checkbox"][name="roles"]:checked').forEach(function(box){roleList.push(box.value);});
    data.forEach(function(value, key){
      var text=String(value);
      var control=form.querySelector('[name="'+CSS.escape(key)+'"]');
      if(key==="stepUpCode"){inlineCode=text.trim();return;}
      if(key==="roles"){return;}
      if(control&&control.hasAttribute("data-path")){action=action.split("{"+key+"}").join(encodeURIComponent(text));return;}
      if(control&&control.getAttribute("data-json")==="boolean"){body[key]=text==="true";return;}
      if(control&&control.getAttribute("data-json")==="number"){body[key]=Number(text);return;}
      if(key==="targets"){body.targets=parseBulkTargets(text).valid;return;}
      if(text===""&&control&&control.hasAttribute("data-optional"))return;
      if(control&&control.hasAttribute("data-iso-local")&&text){
        var dt=new Date(text+"+05:30");
        if(!Number.isNaN(dt.getTime()))body[key]=dt.toISOString();
        return;
      }
      if(control&&control.hasAttribute("data-iso-date")&&text){
        body[key]=text+"T23:59:59+05:30";
        return;
      }
      body[key]=text;
    });
    if(form.querySelector('input[type="checkbox"][name="roles"]'))body.roles=roleList;
    return {
      url:action,
      method:(form.getAttribute("data-method")||form.getAttribute("method")||"POST").toUpperCase(),
      body:body,
      inlineCode:inlineCode,
      reasonRequired:!!form.querySelector('[name="reason"]'),
      reason:body.reason||"",
      destructive:!!(overrideConfirm||form.hasAttribute("data-confirm")),
      confirmed:false,
      confirmText:overrideConfirm||form.getAttribute("data-confirm")||"",
    };
  }

  function setFormError(form, message){
    var alertBox=form.querySelector("[data-form-alert]");
    if(alertBox){alertBox.textContent=message;alertBox.hidden=false;}else say(message);
    var focusTarget=form.querySelector('[name="reason"], [name="url"], [name="code"], input, textarea');
    if(focusTarget&&focusTarget.focus)focusTarget.focus();
  }
  function clearFormError(form){
    var alertBox=form.querySelector("[data-form-alert]");
    if(alertBox){alertBox.textContent="";alertBox.hidden=true;}
  }
  function showBackupCodes(codes){
    var box=document.getElementById("admin-codes"), list=document.getElementById("admin-codes-list");
    if(!box||!list||!Array.isArray(codes))return false;
    list.replaceChildren();
    codes.slice(0,10).forEach(function(code){
      if(typeof code!=="string"||code.length<4||code.length>80)return;
      var item=document.createElement("div");
      item.className="adm-code-pill";
      item.textContent=code;
      list.append(item);
    });
    var chk=document.getElementById("backup-saved-check"), done=document.getElementById("backup-done-btn");
    if(chk)chk.checked=false;
    if(done)done.disabled=true;
    box.hidden=false;
    box.setAttribute("data-codes-text",codes.join("\n"));
    return true;
  }

  async function beginWrite(form, extra){
    extra=extra||{};
    clearFormError(form);
    var req=formRequest(form, extra.action, extra.confirm);
    if(req.url.indexOf("{")!==-1){setFormError(form,"Check the details and try again. Nothing else was changed.");return;}
    if(Array.isArray(req.body.targets)&&req.body.targets.length>500){setFormError(form,"At most 500 targets allowed. Nothing was sent.");return;}
    if(Array.isArray(req.body.targets)&&req.body.targets.length===0){setFormError(form,"Enter at least one valid job link or numeric id.");return;}
    if(req.reasonRequired&&!reasonOk(req.reason)){setFormError(form,"Enter a reason of 10–500 characters.");return;}
    if(req.destructive){
      var confirmed=await askConfirm(req.confirmText||"Confirm this action");
      if(!confirmed){say("Nothing was changed.");return;}
      req.confirmed=true;
    }
    var btn=form.querySelector('button[type="submit"]');
    if(btn)btn.disabled=true;
    try{
      if(req.inlineCode&&/^[0-9]{6}$/.test(req.inlineCode)){
        var up=await postJson("/api/admin/session/step-up",{code:req.inlineCode}).catch(function(){return null;});
        if(!up){setFormError(form,"Could not verify the code. Try again.");return;}
        if(up.status<200||up.status>=300){setFormError(form,"That authenticator code didn't match. Try again.");return;}
      }
      var result=await exchange(req,{fetch:ioFetch, askCode:askCode});
      if(result.kind==="locked"){lock("idle");say(result.message);return;}
      if(result.kind!=="ok"){setFormError(form,result.message);return;}

      // Follow-up submit when staged/announcement asked for immediate approval submission.
      if(extra.andSubmitUrl&&result.body&&result.body.id!=null){
        var subUrl=extra.andSubmitUrl.replace("{id}",encodeURIComponent(String(result.body.id)));
        var subRes=await ioFetch(subUrl,{method:"POST",headers:{"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"},body:JSON.stringify({reason:req.reason})}).catch(function(){return null;});
        if(!subRes||subRes.status<200||subRes.status>=300){setFormError(form,"Saved draft, but sending for approval failed. You can submit it from the list.");return;}
      }

      if(result.body&&showBackupCodes(result.body.backupCodes||result.body.codes)){showToast("New backup codes created.");return;}
      if(result.body&&typeof result.body.token==="string"){
        var isPilot=req.url==="/api/admin/invites";
        var boxId=isPilot?"pilot-invite-created":"staff-invite-created";
        var box=document.getElementById(boxId);
        if(box){
          var linkText=(location.origin)+(isPilot?"/signup?invite=":"/admin/invite#")+result.body.token;
          var target=box.querySelector("[data-created-link]");
          if(target)target.textContent=linkText;
          box.hidden=false;
          showToast(isPilot?"Pilot invite created. Copy the link below now.":"Staff invite created. Copy the link below now.");
          return;
        }
      }
      var undoUrl=form.getAttribute("data-undo-action");
      var undoCfg=undoUrl?{url:undoUrl, reason:req.reason}:null;
      showToast(extra.toastText||result.message, undoCfg);
      var cur=currentSectionAndQuery();
      if(!undoCfg)load(cur.id, cur.query, false);
      else load(cur.id, cur.query, false);
    }finally{
      if(btn)btn.disabled=false;
    }
  }

  async function unlock(form){
    var note=form.querySelector("[data-admin-unlock-status]");
    var useBackup=form.querySelector("[data-unlock-backup]")&&!form.querySelector("[data-unlock-backup]").hidden;
    var field=useBackup?form.querySelector("#unlock-backup"):form.querySelector('[name="code"]');
    var code=field?String(field.value||"").trim():"";
    if(field)field.value="";
    if(!code){if(note){note.hidden=false;note.textContent="Enter a current code.";}if(field)field.focus();return;}
    try{
      var result=await postJson("/api/admin/session",{code:code});
      if(result.status===429){
        var secs=(result.body&&typeof result.body.retryAfter==="number")?result.body.retryAfter:900;
        var fieldsBox=form.querySelector("[data-unlock-form-fields]");
        var lockBox=form.querySelector("[data-unlock-lockout]");
        if(fieldsBox&&lockBox){
          if(note){note.textContent="";note.hidden=true;}
          fieldsBox.hidden=true;
          lockBox.hidden=false;
          var deadline=Date.now()+secs*1000;
          var hd=lockBox.querySelector("[data-lockout-heading]");
          if(hd){
            var dt=new Date(deadline);
            var istStr=dt.toLocaleTimeString("en-GB",{timeZone:"Asia/Kolkata",hour:"2-digit",minute:"2-digit",hourCycle:"h23"});
            hd.textContent="Unlocking is paused until "+istStr+" IST";
          }
          var timerEl=lockBox.querySelector("[data-lockout-timer]");
          function paintTimer(){
            var left=Math.max(0,Math.ceil((deadline-Date.now())/1000));
            if(timerEl)timerEl.textContent=Math.floor(left/60)+":"+String(left%60).padStart(2,"0");
            if(left===0&&lockoutTimer){clearInterval(lockoutTimer);lockoutTimer=null;}
          }
          paintTimer();
          if(lockoutTimer)clearInterval(lockoutTimer);
          lockoutTimer=setInterval(paintTimer,1000);
          return;
        }
        if(note){note.hidden=false;note.textContent=retryText(result);}
        return;
      }
      if(result.status>=200&&result.status<300){location.reload();return;}
      if(note){note.hidden=false;note.textContent=result.status===0?"We couldn't unlock admin mode. Try again in a moment.":result.status===403?"This action isn't available for this account.":"That code doesn't match. Try again.";}
      if(field)field.focus();
    }catch(e){if(note){note.hidden=false;note.textContent="We couldn't unlock admin mode. Try again in a moment.";}}
  }

  async function downloadCsv(button){
    var query=button.getAttribute("data-admin-query")||"";
    async function pull(){
      return fetch("/api/admin/audit/export.csv"+(query?"?"+query:""),{headers:{"x-naukri247-admin":"1",accept:"text/csv"},credentials:"same-origin",cache:"no-store"});
    }
    try{
      var response=await pull();
      if(response.status===428){
        var code=String(await askCode()||"").trim();
        if(!code){say("Verify it's you");return;}
        var up=await postJson("/api/admin/session/step-up",{code:code});
        if(up.status<200||up.status>=300){say("That code doesn't match. Try again.");return;}
        response=await pull();
      }
      if(!response.ok){say("The audit export is temporarily unavailable. The trail on this page is unchanged.");return;}
      var blob=await response.blob();
      var url=URL.createObjectURL(blob);
      var link=document.createElement("a");
      link.href=url;
      link.download="naukri247-audit.csv";
      link.click();
      URL.revokeObjectURL(url);
      showToast("Audit export downloaded.");
    }catch(e){say("The audit export is temporarily unavailable. The trail on this page is unchanged.");}
  }

  root.addEventListener("input",function(event){
    var el=event.target;
    if(!el)return;
    if(el.hasAttribute("data-char-count")){
      var out=document.getElementById(el.getAttribute("data-char-count"));
      if(out)out.textContent=String(el.value.length)+" / "+String(el.maxLength||500);
    }
    if(el.hasAttribute("data-ann-preview-input")){
      var b=root.querySelector("[data-ann-preview-banner]");
      if(b)b.textContent=el.value.trim()||"Your announcement text appears here when live on the site.";
    }
    if(el.hasAttribute("data-bulk-input"))refreshBulkPreview();
    if(el.hasAttribute("data-board-client-filter")){
      var q=el.value.trim().toLowerCase();
      root.querySelectorAll("[data-board-filter-row]").forEach(function(row){
        row.hidden=q!==""&&(row.getAttribute("data-board-filter-row")||"").indexOf(q)===-1;
      });
    }
    if(el.hasAttribute("data-apply-check-url")||el.hasAttribute("data-apply-check-ev")){
      var u=(root.querySelector("[data-apply-check-url]")||{}).value||"";
      var ev=(root.querySelector("[data-apply-check-ev]")||{}).value||"";
      var chip=root.querySelector("[data-apply-host-chip]");
      if(chip){
        var ok=false;
        try{ok=new URL(u).protocol==="https:"&&new URL(ev).protocol==="https:";}catch(e){ok=false;}
        chip.className="adm-chip "+(ok?"ok":"warn");
        chip.textContent=ok?"Pass":"Check";
      }
    }
  });

  root.addEventListener("change",function(event){
    var el=event.target;
    if(!el)return;
    if(el.name==="action"&&el.closest("#bulk-form"))refreshBulkPreview();
    if(el.hasAttribute("data-bulk-pick")){
      var count=root.querySelectorAll("[data-bulk-pick]:checked").length;
      var btn=root.querySelector("[data-bulk-send]");
      if(btn){btn.hidden=count===0;btn.textContent="Use "+count+" selected in Bulk changes";}
    }
    if(el.hasAttribute("data-crawl-req-type")){
      var wrap=root.querySelector("[data-crawl-board-wrap]");
      if(wrap)wrap.hidden=el.value==="graceful_stop";
    }
    if(el.hasAttribute("data-crawl-board-pick")&&el.value){
      var fld=document.getElementById("rq-board-id");
      if(fld)fld.value=el.value;
    }
    if(el.hasAttribute("data-profile-reason-kind")){
      var pform=el.closest("form");
      var ow=pform&&pform.querySelector("[data-profile-other-wrap]");
      var ot=pform&&pform.querySelector('[name="otherText"]');
      var isOther=el.value==="other";
      if(ow)ow.hidden=!isOther;
      if(ot){ot.required=isOther;ot.disabled=!isOther;}
      if(pform)clearFormError(pform);
    }
    if(el.id==="backup-saved-check"){
      var done=document.getElementById("backup-done-btn");
      if(done)done.disabled=!el.checked;
    }
  });

  root.addEventListener("click",async function(event){
    var t=event.target;
    if(!t||!t.closest)return;

    var confirmYes=t.closest("#admin-confirm-yes"), confirmNo=t.closest("#admin-confirm-no");
    if(confirmYes||confirmNo){closeDialog("admin-confirm");if(confirmWait){var fn=confirmWait;confirmWait=null;fn(!!confirmYes);}return;}
    var cancel=t.closest("[data-step-up-cancel]");
    if(cancel){closeDialog("admin-step-up");if(codeWait){var stop=codeWait;codeWait=null;stop("");}return;}

    var undoBtn=t.closest("[data-toast-undo]");
    if(undoBtn&&lastUndo){
      var cfg=lastUndo; lastUndo=null;
      var box=document.getElementById("admin-toast"); if(box)box.hidden=true;
      var res=await ioFetch(cfg.url,{method:"POST",headers:{"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"},body:JSON.stringify({reason:cfg.reason})}).catch(function(){return null;});
      if(res&&res.status>=200&&res.status<300){showToast("Undone.");var c=currentSectionAndQuery();load(c.id,c.query,false);}
      else say("Could not undo that automatically. Nothing else changed.");
      return;
    }

    var modeToggle=t.closest("[data-unlock-mode-toggle]");
    if(modeToggle){
      var totpWrap=root.querySelector("[data-unlock-totp]"), bakWrap=root.querySelector("[data-unlock-backup]");
      if(totpWrap&&bakWrap){
        var showBak=bakWrap.hidden;
        bakWrap.hidden=!showBak; totpWrap.hidden=showBak;
        var ti=document.getElementById("unlock-code"), bi=document.getElementById("unlock-backup");
        if(ti){ti.disabled=showBak;ti.required=!showBak;}
        if(bi){bi.disabled=!showBak;bi.required=showBak;}
        modeToggle.textContent=showBak?"Use your authenticator code instead":"Use a backup code instead";
        (showBak?bi:ti)?.focus();
      }
      return;
    }

    var permsBtn=t.closest("[data-staff-perms-toggle]");
    if(permsBtn){
      var pbox=document.getElementById("adm-staff-perms");
      if(pbox){var ex=pbox.hidden;pbox.hidden=!ex;permsBtn.setAttribute("aria-expanded",ex?"true":"false");}
      return;
    }

    var openBtn=t.closest("[data-open-form]"), closeBtn=t.closest("[data-close-form]");
    if(openBtn){var f=document.getElementById(openBtn.getAttribute("data-open-form"));if(f){f.hidden=false;f.querySelector("input:not([type=hidden]),textarea")?.focus();}return;}
    if(closeBtn){var cf=document.getElementById(closeBtn.getAttribute("data-close-form"));if(cf)cf.hidden=true;return;}

    var bulkSend=t.closest("[data-bulk-send]");
    if(bulkSend){
      var picked=[];
      root.querySelectorAll("[data-bulk-pick]:checked").forEach(function(b){picked.push(b.value);});
      if(picked.length)load("bulk","action=hide&targets="+encodeURIComponent(picked.join("\n")));
      return;
    }

    var editStaff=t.closest("[data-staff-edit-roles]");
    if(editStaff){
      var ef=document.getElementById("staff-roles-form"), rf=document.getElementById("staff-remove-form");
      if(rf)rf.hidden=true;
      if(ef){
        ef.hidden=false;
        ef.querySelector('[name="accountId"]').value=editStaff.getAttribute("data-account-id")||"";
        var cur=(editStaff.getAttribute("data-roles")||"").split(",");
        ef.querySelectorAll('input[type="checkbox"][name="roles"]').forEach(function(cb){cb.checked=cur.indexOf(cb.value)!==-1;});
        var tgt=ef.querySelector("[data-staff-edit-target]");
        if(tgt)tgt.textContent="Person: "+(editStaff.getAttribute("data-email")||"");
        ef.querySelector("textarea")?.focus();
      }
      return;
    }
    var remStaff=t.closest("[data-staff-remove]");
    if(remStaff){
      var rmf=document.getElementById("staff-remove-form"), edf=document.getElementById("staff-roles-form");
      if(edf)edf.hidden=true;
      if(rmf){
        rmf.hidden=false;
        rmf.querySelector('[name="accountId"]').value=remStaff.getAttribute("data-account-id")||"";
        var rt=rmf.querySelector("[data-staff-remove-target]");
        if(rt)rt.textContent="Person: "+(remStaff.getAttribute("data-email")||"");
        rmf.querySelector("textarea")?.focus();
      }
      return;
    }

    var ctrlPick=t.closest("[data-control-pick]");
    if(ctrlPick){
      var cfrm=document.getElementById("control-toggle-form");
      if(cfrm){
        cfrm.hidden=false;
        var key=ctrlPick.getAttribute("data-control-pick")||"";
        var nextPaused=ctrlPick.getAttribute("data-next-paused")==="true";
        cfrm.querySelector('[name="key"]').value=key;
        cfrm.querySelector('[name="paused"]').value=nextPaused?"true":"false";
        var h2=cfrm.querySelector("h2"), eff=cfrm.querySelector("[data-control-effect]"), sb=cfrm.querySelector('button[type="submit"]');
        var what=key==="crawl_scheduled"?"scheduled crawls":"email digests";
        if(h2)h2.textContent=(nextPaused?"Pause ":"Resume ")+what+"?";
        if(eff)eff.textContent=nextPaused?(key==="crawl_scheduled"?"Scheduled runs and board retries will wait. Active runs finish first.":"No new digest batch will start."):"Scheduled work resumes on its normal cadence.";
        if(sb)sb.textContent=(nextPaused?"Pause ":"Resume ")+what;
        cfrm.querySelector("textarea")?.focus();
      }
      return;
    }

    var setPick=t.closest("[data-setting-pick]");
    if(setPick){
      var sf=document.getElementById("setting-toggle-form");
      if(sf){
        var SETTING_MAP={activity:"jobs_activity.enabled",digest:"digest.enabled","invite-only":"pilot.invite_only_signup",banner:"announcements.enabled","owner-profiles":"owner_profile_view"};
        var pickKey=setPick.getAttribute("data-setting-pick")||"";
        sf.hidden=false;
        sf.querySelector('[name="key"]').value=SETTING_MAP[pickKey]||pickKey;
        sf.querySelector('[name="value"]').value=setPick.getAttribute("data-setting-next")||"false";
        var sh2=sf.querySelector("h2"), sef=sf.querySelector("[data-setting-effect-text]");
        if(sh2)sh2.textContent=setPick.getAttribute("data-setting-label")||"Change setting";
        if(sef)sef.textContent=setPick.getAttribute("data-setting-effect")||"";
        sf.querySelector("textarea")?.focus();
      }
      return;
    }

    var lookupBtn=t.closest("[data-lookup-form]");
    if(lookupBtn){
      var targetId=lookupBtn.getAttribute("data-lookup-form");
      ["lookup-resend","lookup-revoke","lookup-suspend","lookup-restore"].forEach(function(fid){
        var f=document.getElementById(fid);
        if(f)f.hidden=fid!==targetId;
      });
      document.getElementById(targetId)?.querySelector("textarea")?.focus();
      return;
    }

    function openWithId(attrName, formId){
      var btn=t.closest("["+attrName+"]");
      if(!btn)return false;
      var form=document.getElementById(formId);
      if(form){form.hidden=false;form.querySelector('[name="id"]').value=btn.getAttribute(attrName)||"";form.querySelector("textarea")?.focus();}
      return true;
    }
    if(openWithId("data-pilot-revoke-pick","pilot-revoke-form"))return;
    if(openWithId("data-req-cancel-pick","crawl-cancel-form"))return;
    if(openWithId("data-session-revoke-pick","session-revoke-one"))return;
    if(openWithId("data-staged-submit-pick","staged-submit-form"))return;
    if(openWithId("data-ann-end-pick","announcement-end-form"))return;
    if(openWithId("data-ann-submit-pick","announcement-submit-form"))return;

    var altBtn=t.closest("[data-alt-action]");
    if(altBtn){beginWrite(altBtn.closest("form"),{action:altBtn.getAttribute("data-alt-action"),confirm:altBtn.getAttribute("data-alt-confirm")});return;}
    var draftBtn=t.closest("[data-ann-save-draft]");
    if(draftBtn){beginWrite(draftBtn.closest("form"),{toastText:"Announcement draft saved."});return;}
    var stagedDraftBtn=t.closest("[data-staged-save-draft]");
    if(stagedDraftBtn){beginWrite(stagedDraftBtn.closest("form"),{toastText:"Board staged as draft."});return;}

    var copyBtn=t.closest("[data-copy-text]");
    if(copyBtn){
      var box=copyBtn.closest(".adm-subcard");
      var text=box&&box.querySelector("[data-created-link]")?.textContent||"";
      if(text&&navigator.clipboard)navigator.clipboard.writeText(text).then(function(){showToast("Link copied to clipboard.");});
      return;
    }
    var bakCopy=t.closest("[data-backup-copy]"), bakDl=t.closest("[data-backup-download]"), bakDone=t.closest("#backup-done-btn");
    var codesBox=document.getElementById("admin-codes");
    if(bakCopy&&codesBox&&navigator.clipboard){navigator.clipboard.writeText(codesBox.getAttribute("data-codes-text")||"").then(function(){showToast("Backup codes copied.");});return;}
    if(bakDl&&codesBox){
      var blob=new Blob([codesBox.getAttribute("data-codes-text")||""],{type:"text/plain"});
      var u=URL.createObjectURL(blob), a=document.createElement("a");
      a.href=u;a.download="naukri247-backup-codes.txt";a.click();URL.revokeObjectURL(u);return;
    }
    if(bakDone&&codesBox){
      codesBox.hidden=true;codesBox.removeAttribute("data-codes-text");
      var cl=document.getElementById("admin-codes-list");if(cl)cl.replaceChildren();
      showToast("Backup codes saved. This page no longer displays them.");return;
    }

    var exporter=t.closest("[data-admin-export]");
    if(exporter){event.preventDefault();downloadCsv(exporter);return;}
    var link=t.closest("a[data-admin-section]");
    if(link&&document.body.contains(link)){
      event.preventDefault();
      load(link.getAttribute("data-admin-section"), link.getAttribute("data-admin-query")||"");
    }
  });

  // Sidebar and drawer sit beside the main panel, so their links are not inside root.
  var sideNav=document.querySelector(".adm-nav");
  if(sideNav){
    sideNav.addEventListener("click",function(event){
      var link=event.target.closest&&event.target.closest("a[data-admin-section]");
      if(!link||event.metaKey||event.ctrlKey||event.shiftKey||event.altKey||event.button!==0)return;
      event.preventDefault();
      load(link.getAttribute("data-admin-section"), link.getAttribute("data-admin-query")||"");
    });
  }
  var drawerEl=document.getElementById("adm-drawer");
  if(drawerEl){
    drawerEl.addEventListener("click",function(event){
      var link=event.target.closest&&event.target.closest("a[data-admin-section]");
      if(!link)return;
      event.preventDefault();
      load(link.getAttribute("data-admin-section"), link.getAttribute("data-admin-query")||"");
    });
  }

  root.addEventListener("submit",async function(event){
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
    if(form.hasAttribute("data-admin-lookup")){
      event.preventDefault();
      var term=(form.querySelector('[name="term"]')||{}).value||"";
      term=term.trim();
      if(!term)return;
      var q=term.indexOf("@")!==-1?"email="+encodeURIComponent(term):"id="+encodeURIComponent(term);
      load("lookup",q);
      return;
    }
    if(form.hasAttribute("data-admin-filter")){
      event.preventDefault();
      var sec=form.getAttribute("data-admin-section");
      var fd=new FormData(form), params=new URLSearchParams();
      if(sec==="profiles"){
        var pq=String(fd.get("q")||"").trim();
        var perr=document.getElementById("pf-filter-err");
        if(pq.length===1){
          if(perr){perr.textContent="Enter at least 2 characters to search by username, name, or skill.";perr.hidden=false;}
          form.querySelector('[name="q"]')?.focus();
          return;
        }
        if(perr)perr.hidden=true;
        if(pq.length>=2)params.set("q",pq);
        load(sec,params.toString());
        return;
      }
      fd.forEach(function(val,k){
        var s=String(val||"").trim();
        if(!s)return;
        if(sec==="audit"&&k==="from")params.set("from",s+"T00:00:00+05:30");
        else if(sec==="audit"&&k==="to")params.set("to",s+"T23:59:59+05:30");
        else params.set(k,s);
      });
      load(sec,params.toString());
      return;
    }
    if(form.hasAttribute("data-profile-reason-form")){
      event.preventDefault();
      clearFormError(form);
      var pid=(form.querySelector('[name="id"]')||{}).value||"";
      var kind=(form.querySelector('[name="kind"]')||{}).value||"";
      var other=((form.querySelector('[name="otherText"]')||{}).value||"").trim();
      var qv=(form.querySelector('[name="q"]')||{}).value||"";
      var curv=(form.querySelector('[name="cursor"]')||{}).value||"";
      if(["support","safety","matching","other"].indexOf(kind)===-1){
        setFormError(form,"Choose why you are viewing this profile.");
        form.querySelector('[name="kind"]')?.focus();
        return;
      }
      var pReason=kind;
      if(kind==="other"){
        if(other.length<10||other.length>200||/[<>]/.test(other)){
          setFormError(form,"Enter 10–200 characters (without < or >) explaining why.");
          form.querySelector('[name="otherText"]')?.focus();
          return;
        }
        pReason="other:"+other;
      }
      var prParams=new URLSearchParams();
      if(qv)prParams.set("q",qv);
      if(curv)prParams.set("cursor",curv);
      prParams.set("id",pid);
      prParams.set("reason",pReason);
      load("profiles",prParams.toString());
      return;
    }
    if(form.hasAttribute("data-end-other-sessions")){
      event.preventDefault();
      clearFormError(form);
      var reason=((form.querySelector('[name="reason"]')||{}).value||"").trim();
      if(!reasonOk(reason)){setFormError(form,"Enter a reason of 10–500 characters.");return;}
      var ids=(form.getAttribute("data-end-other-sessions")||"").split(",").filter(Boolean);
      if(!ids.length)return;
      var ok=await askConfirm("End "+ids.length+" other admin session(s)?");
      if(!ok)return;
      var count=0;
      for(var i=0;i<ids.length;i++){
        var r=await ioFetch("/api/admin/sessions/"+encodeURIComponent(ids[i]),{method:"DELETE",headers:{"content-type":"application/json","accept":"application/json","x-naukri247-admin":"1"},body:JSON.stringify({reason:reason})}).catch(function(){return null;});
        if(r&&r.status>=200&&r.status<300)count++;
      }
      if(count!==ids.length){setFormError(form,"Could not confirm all sessions ended. Refresh and try again.");return;}
      showToast("Ended "+count+" other admin session(s).");
      load("sessions","",false);
      return;
    }
    if(!form.hasAttribute("data-admin-write"))return;
    event.preventDefault();
    if(form.id==="staged-create-form"){beginWrite(form,{andSubmitUrl:"/api/admin/catalog/staged-sources/{id}/submit",toastText:"Proposed board sent to Approvals."});return;}
    if(form.id==="announcement-form"){beginWrite(form,{andSubmitUrl:"/api/admin/announcements/{id}/submit",toastText:"Announcement submitted for approval."});return;}
    beginWrite(form);
  });

  hydrate();
  focusLoadedPanel(currentSectionAndQuery().id, false);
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
