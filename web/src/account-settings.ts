// Runs inside ACCOUNT_SCRIPT so settings use the same auth, form, and recovery controls as signup.
export const ACCOUNT_SETTINGS_SCRIPT = String.raw`
 function broadcastSignout(){
  if(typeof BroadcastChannel==="undefined")return;
  if(settingsChannel){settingsChannel.postMessage("signed-out");return;}
  var channel=new BroadcastChannel("naukri247-account");channel.postMessage("signed-out");channel.close();
 }
 function settingsFrame(title,step){
  clear(title,"/accounts");
  panel.querySelector("h2").replaceWith(el("h1",title,{tabindex:"-1"}));
  panel.closest(".account-page").classList.add("settings-page");
  panel.classList.toggle("settings-step",!!step);
  accountScreen++;
  var heading=panel.querySelector("h1");heading.focus({preventScroll:true});heading.scrollIntoView({block:"nearest"});
 }
 var accountScreen=0;
 function settingsError(result,live){
  if(result.data.code==="signed_out"){broadcastSignout();location.replace("/signin");return;}
  if(live)live.textContent=message(result.data);else status(message(result.data));
 }
 function settingButton(label,handler,cls){
  return button(label,async function(event){
   var control=event.currentTarget;control.disabled=true;
   try{await handler();}finally{control.disabled=false;}
  },cls||"btn");
 }
 function settingsBack(){panel.append(settingButton("Back to account settings",function(){recoveryCodes=[];return reloadSettings();},"btn"));}
 async function reloadSettings(note){
  var result=await api("/api/auth/me");
  if(!result.ok){settingsError(result);return;}
  state=result.data;account(note);
 }
 function settingsSection(grid,title,classes){
  var section=el("section","",{class:"settings-card"+(classes?" "+classes:"")});
  var id="settings-"+title.toLowerCase().replace(/[^a-z]+/g,"-");
  section.setAttribute("aria-labelledby",id);section.append(el("h2",title,{id:id}));grid.append(section);return section;
 }
 function settingsLine(list,name,value,note){
  var item=el("div"),detail=el("dd");
  detail.append(el("span",value));
  if(note)detail.append(el("small",note,{class:"muted"}));
  item.append(el("dt",name),detail);list.append(item);
 }
 var sessionDate=new Intl.DateTimeFormat("en-IN",{timeZone:"Asia/Kolkata",day:"numeric",month:"short",year:"numeric"});
 var sessionTime=new Intl.DateTimeFormat("en-IN",{timeZone:"Asia/Kolkata",hour:"numeric",minute:"2-digit",hour12:true});
 function formatLastActive(value){
  var date=new Date(value.includes("T")?value:value.replace(" ","T")+"Z");
  if(Number.isNaN(date.valueOf()))return value;
  return sessionDate.format(date)+", "+sessionTime.format(date).toLowerCase().replace(/\s+/g," ");
 }
 function alertSettings(grid,screen){
  var section=settingsSection(grid,"Email alerts","settings-wide");
  var endpoint="/api/account/email-alerts", preference;
  var current=el("p","Loading your email alerts…");
  var requirements=el("div","",{class:"muted"});
  var live=el("p","",{role:"status",class:"account-message"});
  var control=settingButton("Turn on email alerts",async function(){
   var enabled=!preference.enabled;
   var r=await api(endpoint,{enabled:enabled},"PUT");
   if(screen!==accountScreen)return;
   if(typeof r.data.enabled==="boolean"){
    render(r.data);
    live.textContent=r.ok?(r.data.enabled?"Email alerts turned on.":"Email alerts turned off."):"Email alerts couldn't be turned on. Complete the steps above and try again.";
   }else if(r.data.code==="signed_out"||r.data.code==="account_unavailable"){settingsError(r,live);}
   else live.textContent="We couldn't save your email alerts. Try again.";
  });
  control.hidden=true;
  section.append(el("p","Get one daily email with new Strong or Good matches from your default search.",{class:"muted"}),current,requirements,control,live);
  function render(data){
   preference=data;
   current.textContent=data.enabled?"Email alerts are on.":"Email alerts are off.";
   requirements.replaceChildren();
   if(!data.deliveryEnabled&&data.enabled)requirements.append(el("p","Email delivery is currently paused."));
   if(!data.emailVerified)requirements.append(el("p","A verified email is required."),link("Check your account email","#settings-account"));
   if(!data.profileComplete)requirements.append(el("p","Complete your matching profile to get email alerts."),link("Complete your profile","/profile?edit=1"));
   control.textContent=data.enabled?"Turn off email alerts":"Turn on email alerts";
   control.hidden=!data.enabled&&(!data.emailVerified||!data.profileComplete);
  }
  var retry=settingButton("Try again",load);
  retry.hidden=true;section.append(retry);
  async function load(){
   var r=await api(endpoint);if(screen!==accountScreen)return;
   retry.hidden=r.ok||r.data.code==="signed_out";
   if(r.ok){render(r.data);live.textContent="";return;}
   current.textContent="";
   if(r.data.code==="signed_out"||r.data.code==="account_unavailable")settingsError(r,live);
   else live.textContent="We couldn't load your email alerts. Try again.";
  }
  load();
 }
 function usageSettings(grid,screen){
  var section=settingsSection(grid,"Jobs activity","settings-wide");
  var endpoint="/api/account/usage-activity", preference;
  var current=el("p","Loading your Jobs activity choice…");
  var note=el("div","",{class:"muted"});
  var live=el("p","",{role:"status",class:"account-message"});
  var control=settingButton("Turn on Jobs activity",async function(){
   var enabled=!preference.enabled;
   var r=await api(endpoint,{enabled:enabled},"PUT");
   if(screen!==accountScreen)return;
   if(typeof r.data.enabled==="boolean"){
    render(r.data);
    live.textContent=r.ok?(r.data.enabled?"Jobs activity turned on.":"Jobs activity turned off. Saved days were deleted."):"We couldn't save your Jobs activity choice. Try again.";
   }else if(r.data.code==="signed_out"||r.data.code==="account_unavailable"){settingsError(r,live);}
   else live.textContent="We couldn't save your Jobs activity choice. Try again.";
  });
  control.hidden=true;
  section.append(el("p","Off until you turn it on. Opening the Jobs workspace or a signed-in job page then records that your account was active on that IST day. We store only your account and the day.",{class:"muted"}),current,note,control,live);
  function render(data){
   preference=data;
   current.textContent=data.enabled?"Jobs activity is on.":"Jobs activity is off.";
   note.replaceChildren();
   if(data.enabled&&data.collectionEnabled===false)note.append(el("p","Your choice is saved. Recording has not started, so nothing is stored yet."));
   control.textContent=data.enabled?"Turn off Jobs activity":"Turn on Jobs activity";
   control.hidden=false;
  }
  var retry=settingButton("Try again",load);
  retry.hidden=true;section.append(retry);
  async function load(){
   var r=await api(endpoint);if(screen!==accountScreen)return;
   retry.hidden=r.ok||r.data.code==="signed_out";
   if(r.ok){render(r.data);live.textContent="";return;}
   current.textContent="";
   if(r.data.code==="signed_out"||r.data.code==="account_unavailable")settingsError(r,live);
   else live.textContent="We couldn't load your Jobs activity choice. Try again.";
  }
  load();
 }
 function account(note){
  settingsFrame("Account settings");
  var live=el("p",note||"",{role:"status",class:"account-message settings-status"});
  var grid=el("div","",{class:"settings-grid"});panel.append(live,grid);
  var identity=settingsSection(grid,"Account");
  var details=el("dl","",{class:"settings-identity"});
  settingsLine(details,"Email address",state.email,"Changing email comes later.");
  settingsLine(details,"Username","@"+state.username,"Your username can't be changed.");
  settingsLine(details,"Google",state.googleLinked?"Google linked":"Google isn't linked");
  identity.append(details);if(state.adminOnly!==true)identity.append(link("Edit profile","/profile?edit=1"));
  var security=settingsSection(grid,"Sign-in and security");
  var password=el("div","",{class:"settings-action"});
  password.append(el("h3","Password"),el("p",state.hasPassword?"Changing your password signs out your other sessions.":"Set a password to sign in with your email or username.",{class:"muted"}),
   settingButton(state.hasPassword?"Change password":"Set password",function(){prove("password",passwordSettings);}));
  var twoStep=el("div","",{class:"settings-action"});
  twoStep.append(el("h3","Two-step verification"),el("p",state.totpEnabled?"On. Password sign-in needs an authenticator or recovery code.":"Off. Use an authenticator app to add a second step to password sign-in.",{class:"muted"}));
  if(state.totpEnabled){
   twoStep.append(settingButton("Get new recovery codes",function(){prove("recovery",function(){securityConfirm(false);});}),
    settingButton("Turn off two-step verification",function(){prove("two_step_off",function(){securityConfirm(true);});},"btn danger"));
  }else twoStep.append(settingButton("Turn on two-step verification",verifyTotpEnrollment));
  security.append(password,twoStep);
  if(state.adminOnly!==true){alertSettings(grid,accountScreen);usageSettings(grid,accountScreen);}

  var devices=settingsSection(grid,"Signed-in devices","settings-wide");
  var sessionLive=el("p","",{role:"status",class:"account-message"});
  var sessionList=el("div","");var screen=accountScreen;
  var signOutOthers=settingButton("Sign out everywhere else",async function(){
   var r=await api("/api/account/sessions/revoke-others",{});
   if(r.ok){sessionLive.textContent="Your other sessions were signed out.";await loadSessions();}
   else settingsError(r,sessionLive);
  });
  async function loadSessions(){
   var r=await api("/api/account/sessions");if(screen!==accountScreen)return;
   if(!r.ok){settingsError(r,sessionLive);sessionList.replaceChildren(settingButton("Try again",loadSessions));return;}
   sessionList.replaceChildren();
   r.data.sessions.forEach(function(session){
    var row=el("div","",{class:"session-row settings-session"});
    var summary=el("div");
    summary.append(el("strong",session.current?"This session":"Other session"),el("p","Last active: "+formatLastActive(session.lastSeenAt),{class:"muted"}));
    row.append(summary,settingButton(session.current?"Sign out this session":"Sign out session",async function(){
     var r=await api("/api/account/sessions/"+session.id,{},"DELETE");
     if(!r.ok){settingsError(r,sessionLive);return;}
     if(session.current){broadcastSignout();location.replace("/signin");return;}
     sessionLive.textContent="Session signed out.";await loadSessions();signOutOthers.focus();
    },"btn tiny"));sessionList.append(row);
   });
  }
  devices.append(el("p","You can sign out other sessions and keep using this one.",{class:"muted"}),sessionList,signOutOthers,sessionLive);
  loadSessions();
  var remove=settingsSection(grid,"Delete account","settings-wide settings-danger");
  if(state.adminOnly===true)remove.append(el("p","This account runs the site. Deleting it isn't available here. Ownership is moved on the server."));
  else remove.append(el("p","Permanently delete your account, profile, saved searches, Jobs activity days and any private resume copies."),
   settingButton("Delete account",function(){prove("delete",deleteConfirm);},"btn danger"));
 }
 function prove(purpose,continueAction){
  settingsFrame("Verify it's you",true);
  var email=!state.totpEnabled,method=email?"email":"factor";
  panel.append(el("p",email?"Send a fresh code to "+state.email+".":"Enter a current authenticator code or one unused recovery code."));
  var form=el("form");
  var code=input(form,email?"6-digit email code":"Authenticator or recovery code","text","settings-proof","one-time-code");
  code.setAttribute("data-sensitive","");
  code.maxLength=email?6:100;code.inputMode=email?"numeric":"text";code.pattern=email?"[0-9]{6}":".+";
  submit(form,"Verify and continue",async function(){
   var r=await api("/api/account/step-up/verify",{purpose:purpose,method:method,code:code.value});
   code.value="";if(r.ok){await continueAction();return;}settingsError(r);code.focus();
  });
  if(email){
   var send=settingButton("Send email code",async function(){
    var r=await api("/api/account/step-up/email",{purpose:purpose});
    if(!panel.contains(send))return;
    if(r.ok){
     send.textContent="Resend email code";
     status("We sent a 6-digit code to your verified email. It works for 10 minutes.");code.focus();
    }else settingsError(r);
   });
   panel.append(send);
  }
  panel.append(form);settingsBack();
 }
 function passwordSettings(){
  var changing=state.hasPassword,title=changing?"Change password":"Set password";
  settingsFrame(title,true);
  panel.append(el("p","Use at least 10 characters and avoid common passwords.",{class:"muted"}));
  var form=el("form"),current=null;
  if(changing)current=input(form,"Current password","password","settings-current","current-password");
  var password=input(form,"New password","password","settings-password","new-password");
  var confirmation=input(form,"Confirm new password","password","settings-confirmation","new-password");
  password.minLength=10;confirmation.minLength=10;
  submit(form,title,async function(){
   if(password.value!==confirmation.value){status(message({code:"password_mismatch"}));confirmation.focus();return;}
   var r=await api("/api/account/password",{currentPassword:current?current.value:undefined,password:password.value,confirmation:confirmation.value});
   if(current)current.value="";password.value="";confirmation.value="";
   if(r.ok){await reloadSettings(changing?"Password changed. Your other sessions were signed out.":"Password set.");return;}
   if(r.data.code==="step_up_required")prove("password",passwordSettings);
   settingsError(r);
  });
  panel.append(form);settingsBack();
 }
 function verifyTotpEnrollment(){
  recoveryCodes=[];
  prove("two_step_on",async function(){
   var r=await api("/api/account/totp/setup",{});
   if(r.ok)settingsTotp(r.data);else settingsError(r);
  });
 }
 function settingsTotp(setup){
  settingsFrame("Turn on two-step verification",true);
  panel.append(el("p","Scan the QR code with your authenticator app, then enter the code it shows."));
  authenticatorSetup(setup,async function(code){
   var r=await api("/api/account/totp/confirm",{code:code});
   if(r.ok){settingsRecovery(r.data.recoveryCodes,true);return;}
   if(r.data.code==="step_up_required")verifyTotpEnrollment();
   settingsError(r);
  });
  settingsBack();
 }
 function settingsRecovery(codes,setup){
  settingsFrame("Save your recovery codes",true);recoveryCodes=codes;
  panel.append(el("p","Each of these ten codes works once. Keep them somewhere safe for when you can't use your authenticator."));
  recoveryControls("Done",async function(){
   if(setup){
    var r=await api("/api/account/totp/finish",{saved:true});
    if(!r.ok){
     if(r.data.code==="step_up_required")verifyTotpEnrollment();
     settingsError(r);return;
    }
   }
   recoveryCodes=[];await reloadSettings(setup?"Two-step verification is on.":"New recovery codes saved.");
  });
  if(setup)settingsBack();
 }
 function securityConfirm(disable){
  var title=disable?"Turn off two-step verification":"Get new recovery codes",purpose=disable?"two_step_off":"recovery";
  settingsFrame(title,true);
  panel.append(el("p",disable?"Password sign-in will no longer ask for your authenticator. Your recovery codes will stop working.":"Your current recovery codes will stop working as soon as you create new ones."));
  panel.append(settingButton(disable?"Turn off two-step verification":"Create new recovery codes",async function(){
   var r=await api("/api/account/totp/"+(disable?"disable":"recovery"),{});
   if(r.ok){if(disable)await reloadSettings("Two-step verification is off.");else settingsRecovery(r.data.recoveryCodes,false);return;}
   if(r.data.code==="step_up_required")prove(purpose,function(){securityConfirm(disable);});
   settingsError(r);
  },disable?"btn danger":"btn primary"));
  settingsBack();
 }
 function deleteConfirm(){
  settingsFrame("Delete your account",true);
  panel.append(el("p","This permanently deletes your account, profile, saved searches, Jobs activity days and private resume copies. You’ll be signed out everywhere."));
  var prompt=el("p","Type your username to confirm: ");prompt.append(el("strong",state.username,{class:"mono"}));panel.append(prompt);
  var form=el("form"),username=input(form,"Your username","text","delete-username","off");
  username.maxLength=30;username.spellcheck=false;username.autocapitalize="none";
  var control=submit(form,"Delete account permanently",async function(){
   var r=await api("/api/account",{username:username.value},"DELETE");
   if(r.ok){state={};recoveryCodes=[];csrf="";panel.replaceChildren();broadcastSignout();location.replace("/account-deleted");return;}
   if(r.data.code==="step_up_required")prove("delete",deleteConfirm);
   settingsError(r);
  });
  control.className="btn danger";
  panel.append(form);settingsBack();
 }
 if(location.pathname==="/accounts"){
  window.addEventListener("pagehide",function(){
   recoveryCodes=[];csrf="";state={};panel.replaceChildren();
  });
  window.addEventListener("pageshow",function(event){if(event.persisted)location.reload();});
  if(typeof BroadcastChannel!=="undefined"){
   var settingsChannel=new BroadcastChannel("naukri247-account");
   window.addEventListener("naukri247-signout",function(){settingsChannel.close();},{once:true});
   settingsChannel.addEventListener("message",function(event){
    if(event.data==="signed-out"){recoveryCodes=[];state={};panel.replaceChildren();location.replace("/signin");}
   });
  }
 }
`;
